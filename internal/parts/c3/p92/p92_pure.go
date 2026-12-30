//go:build !arm64 && !amd64

package p92

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p91"
	"unsafe"
)

func Fn291(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 7029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21920
	cx = m.G12
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, ab+104287, b)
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
	Fn269(m, cs+7002, 529, cs+2151)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 7029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21920
	dS = m.G12
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, ae+104287, b+32)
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
	Fn269(m, ci+7002, d, ci+2151)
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
	cB = Fn401(m, l3, aC, b+56, am, b+72, l2, aa, cA+7029, am)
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
	cw = Fn401(m, l3, aC, b+56, aj, b+72, l2, aa, cv+7029, aj)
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
	cL = m.G9
	if e == cL {
		goto t
	}
	cM = m.G10
	if e == cM {
		goto t
	}
	cN = m.G5
	if e != cN {
		goto au
	}
t:
	cO = m.G9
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
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, aZ, cW)
	a = m.M
	if cX == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	a0 = Fn272(m, aq)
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
	cZ = m.G9
	if n == cZ {
		goto G
	}
	c0 = m.G10
	if n == c0 {
		goto G
	}
	c1 = m.G5
	if n != c1 {
		goto aI
	}
G:
	c2 = m.G9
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
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bc, c7)
	a = m.M
	if c8 != 0 {
		goto aK
	}
	d = 533
	goto a
K:
	bd = Fn272(m, as)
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
	dh = m.G16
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
	bt = Fn272(m, au)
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
	dl = m.G9
	if p == dl {
		goto P
	}
	dm = m.G10
	if p == dm {
		goto P
	}
	dn = m.G5
	if p != dn {
		goto aS
	}
P:
	do = m.G9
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
	dw = m.G16
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, bH, dx)
	a = m.M
	if dy == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bI = Fn272(m, ax)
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
		dB = Fn459(m, h, q)
		a = m.M
		k = dB
		goto V
	}
aX:
	dC = Fn460(m, h, q)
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
	dJ = m.G16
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
	bZ = Fn272(m, ay)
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
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b7, dP)
	a = m.M
	if dQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	b8 = Fn272(m, az)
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
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, cw, b, ah, ai, aj, aB, ak, cx, cy, aC, cz, aD, cA, aE, al int32
	var aF, cB, aG, cC, aH, am, aI, cD, aJ, cE, aK, an, aL, cF, aM, cG int32
	var aN, ao, cH, O, cI, cJ, cK, P, aO, aP, ap, aQ, cL, B, cM, aR int32
	var cN, aS, cO, cP, cQ, aT, cR, aU, aq, ar, e, as, at, f, aV, au int32
	var cS, p, Q, cT, cU, cV, R, aW, aX, S, aY, aZ, T, a0, a1, U int32
	var a2, a3, a4, a5, cW, cX, j, a6, a7, a8, a9, ba, bb, cY, cZ, c0 int32
	var bc, c1, bd, be, bf, bg, h, D, g, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, V, bh, bi, bj, bk, av, da, W, bl, bm, bn, i, db, C, bo int32
	var bp, bq, br, bs, dc, bt, bu, bv, dd, X, de, Y, df, dg, c, E int32
	var bw, bx, dh, di, d, by, bz, dj, dk, bA, dl, bB, dm, bC, bD, bE int32
	var dn, bF, bG, do, dp, bH, dq, bI, bJ, dr, bK, bL, ds, bM, dt, bN int32
	var du, bO, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, F, aw, dF, dG int32
	var dH, q, Z, bP, bQ, bR, bS, bT, G, bU, bV, ax, ay, aa, bW, r int32
	var bX, bY, bZ, b0, k, b1, dI, s, b2, dJ, dK, b3, b4, b5, b6, b7 int32
	var l, n, b8, b9, ca, cb, t, u, v, w, x, cc, cd, y, ab, H int32
	var I, ce, cf, cg, az, J, K, L, ch, ci, z, A, cj, ck, o, ac int32
	var cl, cm, ad, cn, co, ae, cp, cq, af, cr, cs, ag, ct, cu, N int32
	var cv, dL, dM, dN int64
	_, _, _ = cK, cV, dD
	aA = 0
	cw = m.G0
	b = cw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cv
	ah = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	if l3 == aA {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto n
	}
	if ai == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 721
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q + 104833
	cT = m.G12
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Q+104287, b+16)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if U == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	a4 = m.G1
	Fn269(m, a4+694, 650, a4+2151)
	a = m.M
	N = 0
h:
	m.G0 = b + 144
	return N
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto v
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ag == 0 {
		N = o
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		N = o
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		N = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = o
	goto h
i:
	if A == 0 {
		o = z
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cj {
		o = z
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ck
	if ck != 0 {
		o = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = z
	goto c
w:
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ch {
		z = J
		A = L
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ci
	if ci != 0 {
		z = J
		A = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = J
	A = L
	goto i
j:
	if y == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cg = m.G1
	Fn269(m, cg+694, ab, cg+2151)
	a = m.M
	az = 0
	if H == az {
		z = az
		A = I
		goto i
	}
	J = az
	K = H
	L = I
	goto w
W:
	cY = m.G5
	cZ = m.G10
	c0 = m.G9
	bc = base.B2i32(e == c0) | (base.B2i32(e == cZ) | base.B2i32(e == cY))
	if bc != 1 {
		goto X
	}
	c1 = m.G9
	bf = base.B2i32(e == c1)
Y:
	if bf == 0 {
		goto Z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bg + 1
	g = e
d:
	c2 = m.G5
	if g != c2 {
		goto aa
	}
	c3 = m.G1
	c4 = m.G12
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetString(m, c5, c3+56954)
	a = m.M
	c6 = m.G5
	bh = c6
ab:
	bi = 0
	t = bh
	u = j
	v = 671
	w = bi
	x = bi
k:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		y = t
		ab = v
		H = w
		I = x
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = t
	ab = v
	H = w
	I = x
	goto j
D:
	bb = 0
	y = ba
	ab = 670
	H = bb
	I = bb
	goto j
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a5 + 1
ad:
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[13])))
	j = m.Env.PyObject_VectorcallMethod(m, cX, b+112, int32(-2147483647), p)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if j != 0 {
		goto W
	}
	ba = 0
	goto D
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
ae:
	au = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	cS = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[14])))
	if p != 0 {
		goto ac
	}
	ba = f
	goto D
B:
	if l2 != 1 {
		goto V
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cL = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(cL)))
	if B < 1073741824 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
ah:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
G:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cP
	cQ = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aT {
		goto ai
	}
	cR = m.G10
	*(*int32)(unsafe.Add(a, uint32(cR))) = aT + 1
ai:
	aU = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	aq = m.G5
	ar = aq
	e = aq
	as = aq
	at = aU
	goto y
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
C:
	ak = 0
	cx = m.G1
	cy = Fn401(m, l3, l1+l2<<2, b+112, ak, b+80, l2, ai, cx+721, ak)
	a = m.M
	if cy < ak {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aC != 0 {
		al = aC
		goto aj
	}
	cz = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aD {
		goto ak
	}
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(cA))) = aD + 1
ak:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	al = aE
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		am = aF
		goto al
	}
	cB = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aG {
		goto am
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aG + 1
am:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	am = aH
al:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 0 {
		an = aI
		goto an
	}
	cD = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aJ {
		goto ao
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ + 1
ao:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	an = aK
an:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aL != 0 {
		ao = aL
		goto ap
	}
	cF = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aM {
		goto aq
	}
	cG = m.G10
	*(*int32)(unsafe.Add(a, uint32(cG))) = aM + 1
aq:
	aN = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	ao = aN
ap:
	if l2 != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cH != 0 {
		ar = al
		e = an
		as = am
		at = ao
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 721
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 104833
	cI = m.G12
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, O+104287, b+48)
	a = m.M
	goto n
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aB + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	goto C
as:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aS
	if 1073741821 < B {
		goto G
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = B + 3
	goto G
ag:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if B != 1073741823 {
		goto as
	}
	goto ah
H:
	cb = 0
	t = cb
	u = j
	v = b9
	w = ca
	x = cb
	goto k
X:
	bd = 0
	be = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bd <= be {
		bf = be
		goto Y
	}
	b9 = 671
	ca = bd
	goto H
Z:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		b9 = 671
		ca = 0
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	if D == 1073741823 {
		g = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = h
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	db = m.G11
	C = m.Env.PyObject_VectorcallDict(m, db, b+116, int32(-2147483647), i)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if C != 0 {
		goto at
	}
	bs = m.G1
	Fn269(m, bs+694, 669, bs+2151)
	a = m.M
	o = 0
	goto c
K:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = bn
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	da = m.G11
	W = Fn255(m, da, b+116, -2147483647, av)
	a = m.M
	if W != 0 {
		goto av
	}
	t = g
	u = j
	v = 669
	w = av
	x = 0
	goto k
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		i = V
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk == 0 {
		bn = V
		goto K
	}
	i = V
	goto b
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c8 = m.G11
	if c7 != c8 {
		goto au
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c9 == 1 {
		i = g
		goto b
	}
	V = m.Env.PyDict_Copy(m, g)
	a = m.M
	if V != 0 {
		goto aw
	}
	bh = g
	goto ab
av:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		i = W
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		i = W
		goto b
	}
	bn = W
	goto K
at:
	if bc == 0 {
		goto ax
	}
	dc = m.G9
	bv = base.B2i32(e == dc)
ay:
	dd = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[15])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bv == 0 {
		goto az
	}
	if Y == 0 {
		goto aA
	}
	df = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	c = df
aB:
	E = 676
	if c != 0 {
		goto aC
	}
	l = 0
	n = E
a:
	b8 = m.G1
	Fn269(m, b8+694, n, b8+2151)
	a = m.M
	J = 0
	K = C
	L = l
	goto w
ax:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bt <= bu {
		bv = bu
		goto ay
	}
	l = bt
	n = 675
	goto a
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b1 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[16])))
	if s == 0 {
		goto aE
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aF:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[17])))
	b3 = m.Env.PyObject_VectorcallMethod(m, dK, b+112, int32(-2147483645), s)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b4 {
		goto L
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	if b5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto M
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if b3 != 0 {
		J = b3
		K = C
		L = k
		goto w
	}
	l = k
	n = 680
	goto a
N:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	k = b0
	goto e
f:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		k = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		k = r
		goto e
	}
	bZ = d
	b0 = r
	goto N
O:
	if 1073741823 < ay {
		r = aa
		goto f
	}
	bW = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		r = aa
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = aa
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
	aa = c
	goto O
z:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	G = 0
	if d == G {
		l = G
		n = E
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		l = G
		n = E
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		l = G
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = G
	n = E
	goto a
az:
	if Y == 0 {
		goto aG
	}
	dG = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, f, X)
	a = m.M
	q = dG
aH:
	if q != 0 {
		goto aI
	}
	l = 0
	n = 678
	goto a
aA:
	dg = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	c = dg
	goto aB
aC:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
aJ:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483647), bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if d == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G28
	if dj != dk {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = m.G28
	if bA != dl {
		goto A
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bB) {
		goto aL
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = dm * (1 - bB&3)
	if bC != 0 {
		goto aM
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		aw = d
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bD + 1
	aw = d
S:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = dF
	aa = aw
	goto O
l:
	if F == 0 {
		goto z
	}
	aw = F
	goto S
aK:
	dE = m.Env.PyNumber_Or(m, c, d)
	a = m.M
	F = dE
	goto l
A:
	bK = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if bK == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+60))
	if bL == 0 {
		goto m
	}
	ds = m.G37
	bM = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if ds != bM {
		F = bM
		goto l
	}
	dt = m.G37
	bN = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < bN {
		goto m
	}
	du = m.G37
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = bO
	if bO != 0 {
		goto m
	}
	dv = m.G37
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 124
	dw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 112
	dB = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, dA+104678, b)
	a = m.M
	goto z
T:
	dq = m.G28
	bI = *(*int32)(unsafe.Add(a, uint32(dq)+48))
	if bI == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+60))
	if bJ == 0 {
		goto A
	}
	dr = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	F = dr
	goto l
aL:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dp&1 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto aN
	}
	r = c
	goto f
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bE) {
		goto T
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = dn * (1 - bE&3)
	if bF != 0 {
		goto aO
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG <= 1073741823 {
		goto aP
	}
	r = c
	goto f
aO:
	do = m.Env.PyLong_FromSsize_t(m, bF|bC)
	a = m.M
	F = do
	goto l
aP:
	ax = bG + 1
	goto P
aN:
	ax = bH + 1
	goto P
aG:
	dH = m.Env.PyObject_GetAttr(m, f, X)
	a = m.M
	q = dH
	goto aH
aI:
	Z = m.Env.PySet_New(m, q)
	a = m.M
	if Z == 0 {
		bP = 0
		t = bP
		u = q
		v = 678
		w = C
		x = bP
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		k = Z
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		k = Z
		goto e
	}
	bZ = q
	b0 = Z
	goto N
aE:
	t = 0
	u = f
	v = 680
	w = C
	x = k
	goto k
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, b, a0, c7, W, a1, au, a2, av, a3, c8, c9, aw, a4, ax, a5 int32
	var X, da, db, dc, dd, de, a6, ay, az, a7, df, a8, a9, aA, x, y int32
	var dg, dh, di, dj, ba, bb, z, H, dk, aB, dl, I, bc, bd, dm, dn int32
	var do, be, i, bf, dp, dq, bg, bh, bi, bj, bk, Y, bl, dr, bm, ds int32
	var aC, Z, aa, ab, bn, ac, c, J, bo, f, k, g, dt, du, bp, dv int32
	var aD, bq, aE, br, aF, bs, aG, bt, bu, dw, dx, dy, aH, bv, bw, K int32
	var d, bx, dz, dA, by, bz, ad, bA, dB, bB, aI, bC, bD, L, dC, dD int32
	var dE, dF, bE, bF, bG, dG, dH, dI, ae, bH, aJ, bI, bJ, aK, bK, N int32
	var O, bL, bM, j, bN, bO, dJ, aL, p, P, dK, dL, bP, bQ, bR, bS int32
	var bT, e, h, bU, bV, bW, bX, bY, dM, aM, dN, Q, bZ, b0, dO, dP int32
	var dQ, b1, n, dR, dS, aN, aO, b2, b3, b4, b5, R, b6, A, b7, l int32
	var b8, b9, ca, cb, aP, af, dT, dU, dV, dW, cc, cd, ce, cf, cg, dX int32
	var aQ, dY, S, ch, ci, cj, dZ, d0, d1, aR, d2, aS, T, ck, cl, d3 int32
	var d4, ag, cm, cn, co, cp, cq, cr, cs, ct, B, C, cu, cv, cw, cx int32
	var cy, cz, d5, cA, cB, d6, d7, d8, q, o, r, s, t, cC, cD, aT int32
	var aU, aV, aW, cE, cF, cG, cH, ah, ai, aj, ak, al, cI, am, u, v int32
	var an, D, ao, w, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aX, aY, aZ int32
	var cS, E, F, G, cT, cU, cV, cW, ap, cX, cY, aq, cZ, c0, U, ar int32
	var d9, ea, eb, as, c1, c2, at, c3, c4, c5, V int32
	var ec int64
	_, _, _, _, _ = dc, dF, dI, d8, eb
	c6 = m.G0
	b = c6 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	ec = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ec
	if l3 == 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto z
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 71392
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X + 21920
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, X+104287, b+48)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c3 {
		goto k
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	if c4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	c5 = m.G1
	Fn868(m, c5+71373, 804, c5+2649)
	a = m.M
	V = 0
f:
	m.G0 = b + 128
	return V
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar + 71392
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar + 21920
	d9 = m.G12
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ar+104287, b+80)
	a = m.M
	goto d
af:
	U = x + 2
	goto b
ag:
	U = x + 3
	goto b
g:
	bb = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[20])))
	aB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dk, aB, dl)
	a = m.M
	if I == 0 {
		goto ah
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		i = I
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	i = I
A:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dp = m.G32
	if bf == dp {
		goto ai
	}
	dq = m.G31
	if bf != dq {
		goto aj
	}
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg <= 1073741823 {
		goto ak
	}
	ac = 0
	c = i
	J = 0
l:
	bo = 0
	f = bo
	k = ac
	g = bo
h:
	if J != 0 {
		goto al
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G32
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt != du {
		goto am
	}
	if bp <= k {
		goto i
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dv+k<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bq < 1073741824 {
		aF = aD
		bs = bq
		goto B
	}
	aG = aD
C:
	K = k + 1
	d = aG
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dz = m.G31
	if bx == dz {
		goto ao
	}
	dA = m.G32
	if bx != dA {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		L = by
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bA + 1
	dB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = dB
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bC <= 1073741823 {
		bJ = ad
		aK = aI
		bK = bC
		goto E
	}
	N = ad
	O = aI
F:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		e = N
		h = O
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM == 0 {
		bR = d
		bS = N
		bT = O
		goto G
	}
	e = N
	h = O
j:
	if f == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bY = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[20])))
	aM = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[22])))
	dN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aM, dN)
	a = m.M
	if Q == 0 {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		n = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
	n = Q
H:
	dR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dS = m.G21
	if dR == dS {
		goto as
	}
	R = n
	b6 = -2147483646
	A = 0
	b7 = b + 116
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	l = Fn878(m, R, b7, b6)
	a = m.M
	if A == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto I
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	aP = 813
	af = 0
	if l == af {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	dT = m.G9
	if l == dT {
		goto J
	}
	dU = m.G10
	if l == dU {
		goto J
	}
	dV = m.G5
	if l != dV {
		goto au
	}
J:
	dW = m.G9
	cd = base.B2i32(l == dW)
av:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if cd != 0 {
		goto q
	}
	if H != e {
		f = e
		k = K
		g = h
		goto h
	}
	cg = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[20])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[23])))
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aQ, dY)
	a = m.M
	if S == 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(S)))
	if ch < 1073741824 {
		goto ax
	}
	if H != S {
		f = e
		k = K
		g = h
		goto h
	}
q:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	ag = m.Env.PyObject_VectorcallMethod(m, d4, b+112, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if ag != 0 {
		goto az
	}
	aT = e
	aU = c
	aV = h
	aW = 814
aA:
	if aU == 0 {
		aX = aT
		aY = aV
		aZ = aW
		goto M
	}
	cE = aT
	cF = aU
	cG = aV
	cH = aW
aB:
	ah = cE
	ai = cF
	aj = cG
	ak = cH
	al = 0
p:
	cI = 0
	am = ah
	u = cI
	v = cI
	an = aj
	D = ai
	ao = ak
	w = al
r:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cJ {
		goto N
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cK
	if cK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if u == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cN {
		goto t
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cO
	if cO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cP {
		goto u
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cQ
	if cQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	aX = am
	aY = an
	aZ = ao
M:
	cS = m.G1
	Fn868(m, cS+71373, aZ, cS+2649)
	a = m.M
	E = 0
	F = aX
	G = aY
O:
	if F == 0 {
		goto v
	}
	cT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cT {
		goto v
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cU
	if cU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	if G == 0 {
		goto w
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		goto w
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cW
	if cW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		goto x
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		V = E
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		V = E
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		V = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	V = E
	goto f
P:
	a6 = (2 - l2) & 3
	if a6 == 0 {
		aA = l2
		goto aC
	}
	ay = l2
	az = b + 104 + l2<<2
	a7 = a6
aD:
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	if df == 0 {
		U = ay
		goto b
	}
	a8 = ay + 1
	a9 = a7 + -1
	if a9 != 0 {
		ay = a8
		az = az + 4
		a7 = a9
		goto aD
	}
	aA = a8
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = aA
	y = b + 104 + aA<<2
aE:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if dg == 0 {
		U = x
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dh != 0 {
		goto aF
	}
	U = x + 1
	goto b
ac:
	dd = m.G1
	de = Fn1009(m, l3, a1, b+112, b+104, l2, W, dd+71392)
	a = m.M
	if de < 0 {
		goto d
	}
	goto P
y:
	if l2 != 2 {
		goto ae
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a4 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	goto g
z:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	c8 = m.G1
	c9 = Fn1009(m, l3, a1, b+112, b+104, l2, W, c8+71392)
	a = m.M
	if c9 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto P
ad:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	goto z
aF:
	di = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if di == 0 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dj == 0 {
		goto ag
	}
	ba = x + 4
	if ba != 2 {
		x = ba
		y = y + 16
		goto aE
	}
	goto g
Q:
	cR = 0
	aX = cR
	aY = cR
	aZ = 811
	goto M
ah:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto aK
	}
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bd, dn)
	a = m.M
	if do == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	be = Fn871(m, aB)
	a = m.M
	if be == 0 {
		goto Q
	}
	i = be
	goto A
a:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aT = q
	aU = s
	aV = r
	aW = t
	goto aA
S:
	if 1073741823 < aC {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	bn = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		ac = Z
		c = aa
		J = ab
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	ac = Z
	c = aa
	J = ab
	goto l
aj:
	bj = 811
	bk = 0
	Y = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if Y != 0 {
		goto aL
	}
	bl = 0
	q = bk
	o = i
	r = bl
	s = bl
	t = bj
	goto a
ak:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	bi = 0
	aC = bh
	Z = bi
	aa = i
	ab = bi
	goto S
aL:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	if bm == 0 {
		q = bk
		o = i
		r = 0
		s = Y
		t = bj
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = ds
	Z = -1
	aa = Y
	ab = bm
	goto S
T:
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		goto U
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	d5 = Fn1018(m)
	a = m.M
	if d5 != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cx
	cA = m.G1
	if p != 0 {
		goto aN
	}
	cB = 21920
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA + cB
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cA+45284, b+32)
	a = m.M
aM:
	am = f
	u = p
	v = 0
	an = g
	D = c
	ao = 811
	w = 0
	goto r
V:
	cE = e
	cF = c
	cG = h
	cH = 813
	goto aB
c:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		E = cu
		F = B
		G = C
		goto O
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	E = cw
	F = B
	G = C
	goto O
W:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = cs
	C = ct
	goto c
i:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv <= 1073741823 {
		goto aP
	}
	B = f
	C = g
	goto c
al:
	bt = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bt != 0 {
		K = k
		d = bt
		goto an
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto i
	}
	dw = m.G23
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn893(m, bu, dx)
	a = m.M
	if dy != 0 {
		goto aQ
	}
	aH = 0
	am = f
	u = aH
	v = aH
	an = g
	D = c
	ao = 811
	w = aH
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
	aG = aF
	goto C
am:
	if bp <= k {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < br {
		aG = aE
		goto C
	}
	aF = aE
	bs = br
	goto B
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aP:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		B = f
		C = g
		goto c
	}
	cs = f
	ct = g
	goto W
G:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = bS
	h = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aR
	}
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bK + 1
	N = bJ
	O = aK
	goto F
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
aT:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bI {
		N = ae
		O = aJ
		goto F
	}
	bJ = ae
	aK = aJ
	bK = bI
	goto E
D:
	if L < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dC = m.G1
	dD = m.G22
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+104371, b)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = 811
	goto a
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aS
	}
	L = bD
	goto D
aU:
	bE = 811
	if L < 0 {
		q = f
		o = d
		r = g
		s = c
		t = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	bF = m.G1
	if L == 1 {
		goto aV
	}
	bG = 21920
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF + bG
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bF+45284, b+16)
	a = m.M
	q = f
	o = d
	r = g
	s = c
	t = bE
	goto a
aV:
	bG = 104833
	goto aW
aR:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto X
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	if bO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if p == 0 {
		cx = 0
		goto T
	}
	P = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P == 0 {
		cx = 1
		goto T
	}
	dK = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dL = Fn1016(m, dK, 2)
	a = m.M
	if !(0 <= dL) {
		am = f
		u = p
		v = P
		an = g
		D = c
		ao = 811
		w = j
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		e = p
		h = P
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		e = p
		h = P
		goto j
	}
	bR = j
	bS = p
	bT = P
	goto G
ar:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b0, dP)
	a = m.M
	if dQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn871(m, aM)
	a = m.M
	if b1 == 0 {
		goto V
	}
	n = b1
	goto H
as:
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b2 + 1
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto Y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	R = aN
	b6 = 3
	A = aO
	b7 = b + 112
	goto at
au:
	cc = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto av
	}
	q = e
	o = l
	r = h
	s = c
	t = 813
	goto a
Z:
	if 1073741823 < aS {
		goto aa
	}
	ck = aS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
aw:
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj == 0 {
		goto a0
	}
	dZ = m.G16
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, cj, d0)
	a = m.M
	if d1 == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	aR = Fn871(m, aQ)
	a = m.M
	if aR == 0 {
		ah = e
		ai = c
		aj = h
		ak = aP
		al = af
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = d2
	T = aR
	goto Z
ax:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = ci
	aS = ci
	T = S
	goto Z
aa:
	if H != T {
		f = e
		k = K
		g = h
		goto h
	}
	goto q
az:
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto ab
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		B = e
		C = h
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		B = e
		C = h
		goto c
	}
	cs = e
	ct = h
	goto W
aN:
	cB = 104833
	goto aO
}
func Fn2844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, V, cW, am, an, aM, ao, cX, cY, aN, cZ, aO, c0, aP, v int32
	var aQ, c1, aR, c2, aS, w, aT, c3, aU, c4, aV, x, aW, c5, aX, c6 int32
	var aY, y, aZ, c7, a0, c8, a1, z, c9, W, da, db, dc, X, a2, a3 int32
	var ap, a4, dd, p, de, a5, a6, df, a7, dg, dh, a8, aq, di, dj, a9 int32
	var Y, dk, dl, dm, Z, ba, bb, aa, bc, bd, ab, be, bf, ac, bg, bh int32
	var ad, bi, bj, bk, bl, ae, g, bm, dn, ar, do, A, bn, bo, dp, dq int32
	var dr, bp, d, ds, bq, dt, br, du, dv, e, bs, bt, dw, dx, as, at int32
	var bu, bv, bw, bx, i, by, q, bz, dy, dz, au, dA, dB, j, bA, af int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, dC, dD, av, dE, dF int32
	var r, dG, bM, B, C, D, E, F, G, H, I, bN, dH, aw, dI, J int32
	var bO, bP, dJ, dK, dL, bQ, c, bR, dM, ax, dN, K, bS, bT, dO, dP int32
	var dQ, bU, f, dR, dS, ay, az, bV, bW, bX, bY, bZ, s, k, b0, b1 int32
	var dT, l, b2, t, b3, b4, b5, b6, b7, b8, b9, ca, cb, dU, dV, aA int32
	var aB, cc, cd, ce, cf, cg, u, n, ch, ci, dW, o, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, aC, ct, cu, cv, L, aD, aE, aF, cw, cx int32
	var N, cy, cz, aG, aH, O, aI, aJ, aK, cA, cB, P, Q, R, S, cC int32
	var cD, cE, cF, cG, cH, h, cI, T, ag, cJ, cK, ah, cL, cM, ai, cN int32
	var cO, aj, cP, cQ, ak, cR, cS, al, cT, cU, U int32
	var aL, dX, dY, dZ int64
	_, _ = dc, dm
	cV = m.G0
	b = cV - 128
	m.G0 = b
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	V = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	dX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	if l3 == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto e
	}
	if am == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 104833
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+104287, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bk = m.G1
	Fn2648(m, bk+38584, 2987, bk+2613)
	a = m.M
	U = 0
d:
	m.G0 = b + 128
	return U
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto k
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto l
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		U = T
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		U = T
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		U = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = T
	goto d
a:
	cI = m.G1
	Fn2648(m, cI+38584, h, cI+2613)
	a = m.M
	T = 0
	goto y
z:
	if R == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cD
	if cD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if Q == 0 {
		h = S
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		h = S
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		h = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	h = S
	goto a
r:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	P = aJ
	Q = aH
	R = aI
	S = aK
	goto z
B:
	aG = 0
	aH = aG
	O = cy
	aI = aG
	aJ = aG
	aK = cz
	goto r
C:
	cy = c
	cz = 3028
	goto B
D:
	if L == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	N = 0
	if aD == N {
		P = N
		Q = N
		R = aE
		S = aF
		goto z
	}
	aH = N
	O = aD
	aI = aE
	aJ = N
	aK = aF
	goto r
b:
	bN = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[29])))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[30])))
	dI = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aw, dI)
	a = m.M
	if J == 0 {
		goto Z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		c = J
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
	c = J
E:
	bR = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	ax = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if K == 0 {
		goto aa
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		f = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
	f = K
F:
	dR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G21
	if dR == dS {
		goto ab
	}
	bZ = -2147483648
	s = f
	k = 0
	b0 = H
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	b1 = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dT
	l = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[32])))
	if l == 0 {
		ca = s
		cb = k
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b2 + 1
ae:
	t = m.Env.PyObject_Vectorcall(m, s, b0, bZ, l)
	a = m.M
	if k == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t != 0 {
		goto af
	}
	b9 = 0
	ca = b9
	cb = b9
ad:
	aH = ca
	O = c
	aI = 0
	aJ = cb
	aK = 3028
	goto r
I:
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dE
	if 1073741823 < av {
		goto ag
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = av + 1
ag:
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	dG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = b + 96 | 4
	B = r
	C = r
	D = r
	E = r
	F = r
	G = dG
	H = bM
	I = bM
	goto b
J:
	dC = m.G5
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	av = dD
	goto I
K:
	bl = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = b + 96 | 4
	if v != bl {
		goto ah
	}
	B = bl
	C = w
	D = x
	E = y
	F = z
	G = ae
	H = g
	I = g
	goto b
w:
	if l2 != 1 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	dd = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(dd)))
	if p < 1073741824 {
		goto aj
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
ak:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	aq = df
al:
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = di
	if 1073741823 < aq {
		goto J
	}
	dj = m.G5
	a9 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = a9
	av = a9
	goto I
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
x:
	ao = 0
	cX = m.G1
	cY = Fn2754(m, l3, l1+l2<<2, b+96, ao, b+64, l2, am, cX+38610, ao)
	a = m.M
	if cY < ao {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aN != 0 {
		v = aN
		goto am
	}
	cZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	v = aP
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ != 0 {
		w = aQ
		goto ao
	}
	c1 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aR {
		goto ap
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR + 1
ap:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	w = aS
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT != 0 {
		x = aT
		goto aq
	}
	c3 = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aU {
		goto ar
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = aU + 1
ar:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	x = aV
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aW != 0 {
		y = aW
		goto as
	}
	c5 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aX {
		goto at
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aX + 1
at:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	y = aY
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ != 0 {
		z = aZ
		goto au
	}
	c7 = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < a0 {
		goto av
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = a0 + 1
av:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	z = a1
au:
	if l2 != 0 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c9 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 38610
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 104833
	da = m.G12
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, W+104287, b+32)
	a = m.M
	goto e
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto x
ax:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	if p < 1073741822 {
		goto ay
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	goto J
aj:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	if p != 1073741823 {
		goto ax
	}
	goto ak
ay:
	dh = m.G5
	a8 = p + 3
	*(*int32)(unsafe.Add(a, uint32(dh))) = a8
	aq = a8
	goto al
ah:
	bm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[29])))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[33])))
	do = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dn, ar, do)
	a = m.M
	if A == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		d = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	d = A
L:
	ds = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[34])))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if br == 0 {
		goto aA
	}
	du = m.T0[br].(func(*base.Module, int32, int32) int32)(m, d, bq)
	a = m.M
	e = du
aB:
	if e != 0 {
		goto aC
	}
	cy = d
	cz = 3020
	goto B
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto M
	}
	dp = m.G16
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bo, dq)
	a = m.M
	if dr != 0 {
		goto aD
	}
	h = 3020
	goto a
M:
	bp = Fn2664(m, ar)
	a = m.M
	if bp != 0 {
		d = bp
		goto L
	}
	h = 3020
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dv = m.Env.PyObject_GetAttr(m, d, bq)
	a = m.M
	e = dv
	goto aB
aC:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dx = m.G21
	if dw == dx {
		goto aE
	}
	i = 0
	by = b + 96 | 4
	q = e
	bz = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dy = m.G42
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	au = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dB
	j = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[37])))
	if j == 0 {
		bI = i
		bJ = q
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bA + 1
aH:
	af = m.Env.PyObject_Vectorcall(m, q, by, bz, j)
	a = m.M
	if i == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto O
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto P
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if af != 0 {
		goto aI
	}
	bH = 0
	bI = bH
	bJ = bH
aG:
	L = bI
	aD = 0
	aE = bJ
	aF = 3020
	goto D
aE:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	i = at
	by = b + 96
	q = as
	bz = 3
	goto aF
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bK {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = ae
		H = g
		I = g
		goto b
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	if bL != 0 {
		B = v
		C = w
		D = x
		E = y
		F = z
		G = ae
		H = g
		I = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	B = v
	C = w
	D = x
	E = y
	F = z
	G = ae
	H = g
	I = g
	goto b
Z:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto R
	}
	dJ = m.G16
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bP, dK)
	a = m.M
	if dL != 0 {
		goto aL
	}
	h = 3026
	goto a
R:
	bQ = Fn2664(m, aw)
	a = m.M
	if bQ != 0 {
		c = bQ
		goto E
	}
	h = 3026
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aa:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aM
	}
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bT, dP)
	a = m.M
	if dQ == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bU = Fn2664(m, ax)
	a = m.M
	if bU == 0 {
		goto C
	}
	f = bU
	goto F
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bW {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW + 1
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	bZ = 1
	s = ay
	k = az
	b0 = b + 96
	goto ac
af:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = m.G21
	if dU == dV {
		goto aP
	}
	cg = -2147483648
	u = c
	n = 0
	ch = I
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	ci = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dW
	o = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	if o == 0 {
		ct = t
		cu = u
		cv = n
		goto aR
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cj + 1
aS:
	ck = m.Env.PyObject_Vectorcall(m, u, ch, cg, o)
	a = m.M
	if n == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto v
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto T
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	cp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	if ck != 0 {
		T = ck
		goto y
	}
	aC = 0
	ct = aC
	cu = aC
	cv = aC
aR:
	L = ct
	aD = cu
	aE = cv
	aF = 3026
	goto D
aP:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cc {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cc + 1
aT:
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd + 1
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	cg = 1
	u = aA
	n = aB
	ch = b + 96
	goto aQ
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, b, ar, cu, J, as, Z, at, aa, au, cv, cw, ab, av, ac, aw int32
	var K, cx, cy, cz, cA, cB, ax, ad, ae, ay, cC, az, aA, af, z, A int32
	var cD, cE, cF, cG, aB, cH, aC, ag, c, cI, aD, cJ, cK, i, aE, cL int32
	var cM, d, aF, ah, aG, aH, aI, aJ, aK, aL, h, cN, cO, aM, cP, cQ int32
	var cR, L, ai, aN, aO, aP, aQ, aR, C, aS, aT, aj, ak, al, cS, cT int32
	var am, aU, cU, cV, an, aV, cW, cX, ao, q, aW, aX, cY, N, cZ, aY int32
	var c0, c1, g, aZ, a0, a1, a2, D, a3, c2, c3, O, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, c4, be, c5, c6, r, s, bf, bg, c7, bh int32
	var c8, bi, c9, da, bj, bk, bl, bm, db, bn, dc, bo, dd, de, j, bp int32
	var bq, br, df, dg, bs, k, bt, ap, bu, bv, bw, dh, bx, di, by, dj int32
	var dk, l, bz, dl, dm, dn, do, bA, bB, bC, bD, bE, dp, dq, bF, dr int32
	var bG, ds, dt, t, bH, bI, bJ, bK, du, bL, dv, bM, dw, dx, n, bN int32
	var bO, bP, dy, dz, P, bQ, aq, bR, bS, bT, bU, bV, bW, bX, dA, dB int32
	var Q, bY, bZ, b0, b1, b2, b3, b4, b5, u, v, w, B, b6, b7, b8 int32
	var b9, R, S, ca, cb, cc, cd, ce, cf, e, f, cg, dC, T, E, F int32
	var ch, x, y, ci, cj, o, p, U, ck, cl, V, cm, cn, G, W, dD int32
	var dE, dF, X, co, cp, Y, cq, cr, cs, H, I int32
	var dG int64
	_, _ = cz, dF
	ct = m.G0
	b = ct - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	dG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dG
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
		goto r
	}
	as = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto s
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 69383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21920
	cx = m.G12
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+104287, b)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto k
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
k:
	cs = m.G1
	Fn3081(m, cs+69255, 605, cs+843)
	a = m.M
	H = b
	I = 0
h:
	m.G0 = H + 80
	return I
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < co {
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cp
	if cp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 69383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21920
	dD = m.G12
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, W+104287, b+32)
	a = m.M
	goto f
R:
	G = z + 2
	goto d
S:
	G = z + 3
	goto d
i:
	cH = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[42])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aD == 0 {
		goto T
	}
	cJ = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cJ
U:
	if i == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aE + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	d = m.Env.PyObject_VectorcallMethod(m, cM, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto l
	}
	ah = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		aH = ah
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG
W:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if d == 0 {
		goto t
	}
	aJ = 618
	aK = m.Env.PyObject_Size(m, ag)
	a = m.M
	if aK != -1 {
		goto X
	}
	e = 0
	f = aJ
a:
	cg = m.G1
	Fn3081(m, cg+69255, f, cg+843)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	T = dC
	E = e
	F = 0
u:
	if 1073741823 < T {
		x = E
		y = F
		goto m
	}
	ch = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		x = E
		y = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = E
	y = F
m:
	if x == 0 {
		o = b
		p = y
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		o = b
		p = y
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		o = b
		p = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = b
	p = y
e:
	U = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if U == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	V = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if V == 0 {
		H = o
		I = p
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		H = o
		I = p
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		H = o
		I = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = o
	I = p
	goto h
v:
	ax = (2 - l2) & 3
	if ax == 0 {
		af = l2
		goto Y
	}
	ad = l2
	ae = b + 56 + l2<<2
	ay = ax
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cC == 0 {
		G = ad
		goto d
	}
	az = ad + 1
	aA = ay + -1
	if aA != 0 {
		ad = az
		ae = ae + 4
		ay = aA
		goto Z
	}
	af = az
Y:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = af
	A = b + 56 + af<<2
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if cD == 0 {
		G = z
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cE != 0 {
		goto ab
	}
	G = z + 1
	goto d
O:
	cA = m.G1
	cB = Fn3189(m, l3, as, b+64, b+56, l2, J, cA+69383)
	a = m.M
	if cB < 0 {
		goto f
	}
	goto v
r:
	if l2 != 2 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cv = m.G1
	cw = Fn3189(m, l3, as, b+64, b+56, l2, J, cv+69383)
	a = m.M
	if cw < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto s
ab:
	cF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cF == 0 {
		goto R
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cG == 0 {
		goto S
	}
	aB = z + 4
	if aB != 2 {
		z = aB
		A = A + 16
		goto aa
	}
	goto i
T:
	cK = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cK
	goto U
w:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	e = ce
	f = cf
	goto a
x:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if ca <= 1073741823 {
		goto ag
	}
	e = 0
	f = S
	goto a
b:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if q == 0 {
		goto ah
	}
	cZ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[44])))
	if N == 0 {
		goto ai
	}
	c0 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, aY)
	a = m.M
	g = c0
aj:
	if g != 0 {
		goto ak
	}
	e = 0
	f = 619
	goto a
o:
	q = base.B2i32(ao != 0)
	goto b
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ao = cW - cX
	goto o
t:
	aV = m.G1
	Fn3081(m, aV+69255, 615, aV+843)
	a = m.M
	o = b
	p = 0
	goto e
X:
	aL = 0
	h = m.Env.PyLong_FromSsize_t(m, aK)
	a = m.M
	if h == aL {
		e = aL
		f = aJ
		goto a
	}
	cN = m.G5
	if h != cN {
		goto am
	}
	cO = m.G5
	if d != cO {
		goto z
	}
	q = 0
	goto b
A:
	if 0 <= an {
		q = an
		goto b
	}
	R = h
	S = 618
	goto x
z:
	cU = m.Env.PyObject_RichCompare(m, d, h, int32(3))
	a = m.M
	cV = Fn3205(m, cU)
	a = m.M
	an = cV
	goto A
am:
	if d == h {
		q = 0
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G29
	if aM == cP {
		cQ = Fn3250(m, d, h)
		a = m.M
		an = cQ
		goto A
	}
	cR = m.G28
	if aM != cR {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if L != ai {
		goto an
	}
	C = int32(uint32(L) >> 3)
ao:
	aS = 0
	if C == aS {
		q = aS
		goto b
	}
	if C == 1 {
		goto al
	}
	aT = C<<2 + 8
	aj = C
	ak = d + aT
	al = h + aT
ap:
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	am = cS - cT
	if uint32(aj) < 2 {
		ao = am
		goto o
	}
	aU = -4
	if am == 0 {
		aj = aj + -1
		ak = ak + aU
		al = al + aU
		goto ap
	}
	ao = am
	goto o
an:
	aN = 3
	aO = L & aN
	if aO != ai&aN {
		q = 1
		goto b
	}
	aP = 1
	aQ = 3
	aR = int32(uint32(L) >> (uint(aQ) % 32))
	if base.B2i32(aR-int32(uint32(ai)>>(uint(aQ)%32)) != 0)&base.B2i32(aO != aP) != 0 {
		q = aP
		goto b
	}
	C = aR
	goto ao
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if u == 0 {
		e = v
		f = w
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		e = v
		f = w
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		cd = u
		ce = v
		cf = w
		goto w
	}
	e = v
	f = w
	goto a
ah:
	c4 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[45])))
	if N == 0 {
		goto aq
	}
	c5 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	r = c5
ar:
	if r != 0 {
		goto as
	}
	e = 0
	f = 623
	goto a
ai:
	c1 = m.Env.PyObject_GetAttr(m, c, aY)
	a = m.M
	g = c1
	goto aj
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ + 1
at:
	a0 = 619
	a1 = 0
	a2 = m.Env.PyObject_Size(m, ag)
	a = m.M
	if a2 == -1 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	D = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if D == 0 {
		u = g
		v = a1
		w = a0
		B = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	a3 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483644), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if O == 0 {
		e = 0
		f = 619
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bc <= 1073741823) {
		o = b
		p = d
		goto e
	}
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	T = bd
	E = 0
	F = d
	goto u
aq:
	c6 = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	r = c6
	goto ar
as:
	s = Fn3203(m, r, d, 1)
	a = m.M
	if s == 0 {
		R = r
		S = 623
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	c7 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[45])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bi == 0 {
		goto au
	}
	c9 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, s)
	a = m.M
	bj = c9
av:
	bk = 0
	if bk <= bj {
		goto aw
	}
	u = 0
	v = bk
	w = 623
	B = s
	goto j
au:
	da = m.Env.PyObject_SetAttr(m, c, bh, s)
	a = m.M
	bj = da
	goto av
aw:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	db = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bo == 0 {
		goto ax
	}
	dd = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = dd
ay:
	bp = 626
	if j != 0 {
		goto az
	}
	e = 0
	f = bp
	goto a
ax:
	de = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = de
	goto ay
az:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + 1
aA:
	br = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = 0
	k = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483646), bs)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto p
	}
	ap = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		bv = ap
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto p
	}
	bv = bu
aB:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if k == 0 {
		e = bs
		f = bp
		goto a
	}
	dh = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[51])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if by == 0 {
		goto aC
	}
	dj = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	l = dj
aD:
	bz = 627
	if l != 0 {
		goto aE
	}
	e = k
	f = bz
	goto a
aC:
	dk = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	l = dk
	goto aD
aE:
	dl = m.G9
	if l == dl {
		goto I
	}
	dm = m.G10
	if l == dm {
		goto I
	}
	dn = m.G5
	if l != dn {
		goto aF
	}
I:
	do = m.G9
	bC = base.B2i32(l == do)
aG:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bC == 0 {
		goto c
	}
	dp = m.G5
	if k == dp {
		goto c
	}
	dq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[45])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if bG == 0 {
		goto aH
	}
	ds = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	t = ds
aI:
	if t != 0 {
		goto aJ
	}
	e = k
	f = bz
	goto a
K:
	u = b4
	v = k
	w = 627
	B = b5
	goto j
aF:
	bA = 0
	bB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bB < bA {
		b4 = bA
		b5 = l
		goto K
	}
	bC = bB
	goto aG
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2 <= 1073741823 {
		goto aK
	}
	x = k
	y = d
	goto m
aH:
	dt = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	t = dt
	goto aI
aJ:
	bH = 0
	bI = Fn3251(m, t, k)
	a = m.M
	if bI < bH {
		b4 = bH
		b5 = t
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if bI == 0 {
		goto c
	}
	du = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[44])))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bM == 0 {
		goto aL
	}
	dw = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	n = dw
aM:
	bN = 628
	if n != 0 {
		goto aN
	}
	e = k
	f = bN
	goto a
aL:
	dx = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	n = dx
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bO + 1
aO:
	bP = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	P = m.Env.PyObject_VectorcallMethod(m, dz, b+64, int32(-2147483646), int32(0))
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto q
	}
	aq = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		bS = aq
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR
aP:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if P == 0 {
		e = k
		f = bN
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bU {
		goto M
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bV
	if bV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aQ:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if Q == 0 {
		e = k
		f = 629
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto c
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
aK:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	T = b3
	E = k
	F = d
	goto u
ag:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	cc = 0
	if cb != 0 {
		e = cc
		f = S
		goto a
	}
	cd = R
	ce = cc
	cf = S
	goto w
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, cH, b, aL, aM, aq, ar, aN, as, aO, at, aP, cI, cJ, aQ, N int32
	var aR, au, aS, cK, O, aT, av, cL, P, cM, cN, cO, Q, aU, aV, R int32
	var aW, aX, S, aY, aw, ax, ay, aZ, T, a0, az, cP, U, a1, c, n int32
	var cQ, d, cR, cS, cT, o, cU, a2, a3, a4, cV, cW, cX, V, a5, a6 int32
	var W, a7, a8, a9, ba, bb, bc, bd, be, cY, cZ, c0, c1, c2, X, c3 int32
	var c4, i, c5, c6, bf, Y, bg, bh, aA, bi, bj, aB, bk, aC, c7, c8 int32
	var g, bl, c9, aD, da, z, bm, bn, db, dc, dd, bo, f, aE, bp, bq int32
	var de, df, A, dg, dh, aF, aG, br, bs, bt, bu, bv, B, p, bw, q int32
	var bx, by, bz, bA, bB, bC, r, bD, bE, bF, bG, C, bH, bI, di, dj int32
	var Z, bJ, bK, bL, bM, bN, bO, dk, dl, bP, aa, bQ, dm, aH, dn, D int32
	var bR, bS, do, dp, dq, bT, h, dr, ds, aI, aJ, bU, bV, bW, bX, s int32
	var E, bY, bZ, t, b0, b1, b2, b3, F, b4, b5, b6, dt, du, ab, b7 int32
	var b8, b9, ca, cb, cc, G, cd, dv, dw, ac, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, cn, co, cp, cq, cr, ad, ae, af, dx, dy, dz, dA int32
	var dB, u, v, j, w, x, cs, ct, ag, ah, ai, aj, cu, cv, H, I int32
	var J, ak, al, am, cw, cx, k, l, cy, cz, e, cA, y, an, cB, cC int32
	var ao, cD, cE, ap, cF, cG, K int32
	var dC, dD int64
	_, _, _, _, _ = cO, cU, cX, c2, dB
	L = 0
	cH = m.G0
	b = cH - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	aL = m.G1
	dC = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dD
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == L {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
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
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51423
	cU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	a2 = o + 5130
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto ae
	}
	a3 = 3
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto ag
	}
	a4 = o + 21920
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	cV = m.G12
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, o+104287, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	a9 = m.G1
	Fn3496(m, a9+51348, 57, a9+2259)
	a = m.M
	K = 0
e:
	m.G0 = b + 128
	return K
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cD {
		goto o
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		K = y
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cF {
		K = y
		goto e
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cG
	if cG != 0 {
		K = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = y
	goto e
a:
	cA = m.G1
	Fn3496(m, cA+51348, e, cA+2259)
	a = m.M
	y = 0
	goto m
y:
	if bb == 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if bd == 0 {
		goto ai
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be != 0 {
		goto aj
	}
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = m.G1
	c0 = m.G12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+61493, b+32)
	a = m.M
	e = 60
	goto a
ak:
	ba = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto y
	}
	e = 60
	goto a
f:
	cQ = m.G9
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cQ == d {
		goto A
	}
	cR = m.G10
	if d == cR {
		goto A
	}
	cS = m.G5
	if d != cS {
		goto ak
	}
A:
	cT = m.G9
	bb = base.B2i32(d == cT)
	goto y
u:
	switch l2 + -1 {
	case 0:
		aw = 0
		ax = L
		goto B
	case 1:
		aX = L
		goto C
	case 2:
		goto al
	default:
		goto ab
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
v:
	cI = m.G1
	cJ = Fn3552(m, l3, l1+l2<<2, b+96, b+112, l2, aq, cI+51423)
	a = m.M
	if cJ < 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ != 0 {
		au = aQ
		goto am
	}
	N = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	au = N
am:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS != 0 {
		av = aS
		goto ao
	}
	cK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[57])))
	aT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	av = O
ao:
	if l2 != 0 {
		c = au
		n = av
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL != 0 {
		c = au
		n = av
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P + 104833
	cM = m.G12
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, P+104287, b+64)
	a = m.M
	goto j
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	goto v
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aO + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto w
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto x
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	if aw != 0 {
		az = aw
		goto au
	}
	T = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	az = T
au:
	if ax != 0 {
		c = az
		n = ax
		goto f
	}
	cP = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[57])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a1 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = U
	c = az
	n = U
	goto f
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	aw = S
	ax = aX
	goto B
al:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aW + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	aX = R
	goto C
ac:
	a2 = o + 5883
	goto ad
ae:
	a3 = 1
	goto af
ag:
	a4 = o + 104833
	goto ah
g:
	if k == 0 {
		e = l
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		e = l
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto a
D:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		k = al
		l = am
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		k = al
		l = am
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	k = al
	l = am
	goto g
h:
	if H == 0 {
		k = I
		l = J
		goto g
	}
	ak = H
	al = I
	am = J
	goto D
E:
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		H = ag
		I = ah
		J = ai
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		H = ag
		I = ah
		J = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	H = ag
	I = ah
	J = ai
	goto h
c:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if x == 0 {
		H = u
		I = v
		J = w
		goto h
	}
	ag = u
	ah = v
	ai = w
	aj = x
	goto E
i:
	dx = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dx
	dy = m.G1
	dz = m.G12
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, dy+61493, b+48)
	a = m.M
	u = 0
	v = ad
	j = c
	w = 61
	x = ae
	goto c
G:
	cr = 0
	u = cr
	v = cr
	j = c
	w = aC
	x = cq
	goto c
p:
	cq = g
	goto G
H:
	u = 0
	v = co
	j = c
	w = aC
	x = cp
	goto c
q:
	ak = c
	al = 0
	am = 63
	goto D
az:
	if 1073741823 < Y {
		e = X
		goto a
	}
	cn = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		e = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = X
	goto a
b:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		goto m
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	goto m
r:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto b
z:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	bP = Fn3554(m, d, dl)
	a = m.M
	if 0 <= bP {
		goto aA
	}
	e = 62
	goto a
aj:
	X = 60
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[60])))
	i = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, c4)
	a = m.M
	if i == 0 {
		e = X
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[61])))
	bf = m.Env.PySequence_Contains(m, c6, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf < 0 {
		goto az
	}
	if 1073741823 < Y {
		goto I
	}
	bg = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bf != 1 {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
aB:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	if bi == 0 {
		bj = 0
		ad = bj
		ae = bj
		af = aA
		goto i
	}
	aB = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bk == aB {
		ad = aB
		ae = aB
		af = aA
		goto i
	}
	aC = 61
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[62])))
	g = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, c8)
	a = m.M
	if g == 0 {
		cq = 0
		goto G
	}
	bl = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[63])))
	aD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	da = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aD, da)
	a = m.M
	if z == 0 {
		goto aC
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bm + 1
	f = z
J:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if bp == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		ad = f
		ae = g
		af = aE
		goto i
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[60])))
	A = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, df)
	a = m.M
	if A == 0 {
		co = f
		cp = g
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dh = m.G21
	if dg == dh {
		goto aD
	}
	bv = b + 100
	B = f
	p = 0
	bw = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	q = Fn3502(m, B, bv, bw)
	a = m.M
	if p == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	bB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if q == 0 {
		goto p
	}
	r = Fn3578(m, g, q)
	a = m.M
	if r != 0 {
		goto aF
	}
	u = q
	v = 0
	j = c
	w = aC
	x = g
	goto c
aC:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	db = m.G16
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bn, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn3510(m, aD)
	a = m.M
	if bo == 0 {
		goto p
	}
	f = bo
	goto J
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	bv = b + 96
	B = aF
	p = aG
	bw = 2
	goto aE
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	C = Fn3578(m, r, n)
	a = m.M
	if C == 0 {
		co = r
		cp = 0
		goto H
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, dj, b+96, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto Q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto R
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if Z == 0 {
		e = 61
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO == 0 {
		aK = Z
		goto r
	}
	goto b
aA:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP == 0 {
		goto aJ
	}
	if 1073741823 < aa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aK:
	bQ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[63])))
	aH = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64])))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dm, aH, dn)
	a = m.M
	if D == 0 {
		goto aL
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		h = D
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
	h = D
S:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ds = m.G21
	if dr == ds {
		goto aM
	}
	s = 0
	E = h
	bY = b + 100
	bZ = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	t = Fn3502(m, E, bY, bZ)
	a = m.M
	if s == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if t == 0 {
		goto q
	}
	F = Fn3578(m, t, n)
	a = m.M
	if F != 0 {
		goto aO
	}
	b4 = 0
	u = c
	v = b4
	j = t
	w = 63
	x = b4
	goto c
aJ:
	if 1073741823 < aa {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
aP:
	G = Fn3578(m, d, n)
	a = m.M
	if G != 0 {
		goto aQ
	}
	cd = 0
	ag = cd
	ah = cd
	ai = 65
	aj = c
	goto E
aL:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aR
	}
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_GivenExceptionMatches(m, bS, dp)
	a = m.M
	if dq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bT = Fn3510(m, aH)
	a = m.M
	if bT == 0 {
		goto q
	}
	h = bT
	goto S
aM:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		goto U
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	s = aJ
	E = aI
	bY = b + 96
	bZ = 2
	goto aN
aO:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, du, b+96, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto W
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	if ab == 0 {
		e = 63
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cc
	if cc == 0 {
		aK = ab
		goto r
	}
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ac = m.Env.PyObject_VectorcallMethod(m, dw, b+96, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto Z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	if ac == 0 {
		e = 65
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cj
	if cj != 0 {
		goto b
	}
	aK = ac
	goto r
}
func Fn3579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, cv, b, az, ac, ad, aA, ae, aB, af, aC, cw, cx, aD, cy, aE int32
	var cz, aF, ag, aG, cA, aH, cB, aI, ah, cC, N, cD, cE, cF, O, aJ int32
	var aK, P, aL, aM, Q, aN, ai, aj, ak, aO, cG, aP, cH, aQ, al, cI int32
	var aR, cJ, aS, w, x, aT, aU, cK, am, cL, y, aV, cM, q, cN, aW int32
	var aX, aY, cO, cP, cQ, R, aZ, a0, S, a1, a2, a3, a4, a5, cR, cS int32
	var cT, an, cU, ao, z, a6, cV, cW, a7, cX, ap, cY, A, a8, a9, cZ int32
	var c0, c1, ba, g, c2, c3, aq, ar, bb, bc, bd, be, bf, i, e, bg int32
	var c4, n, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var c5, c6, j, T, bv, c7, c8, c, B, bw, bx, by, c9, da, C, D int32
	var bz, bA, as, at, bB, bC, o, k, U, V, r, bD, bE, bF, bG, bH int32
	var db, dc, E, F, bI, bJ, au, av, bK, bL, W, l, p, X, bM, d int32
	var bN, bO, bP, bQ, bR, dd, aw, de, G, bS, bT, df, dg, dh, bU, bV int32
	var bW, bX, bY, bZ, s, b0, h, di, dj, ax, ay, b1, b2, b3, b4, H int32
	var t, b5, b6, Y, b7, b8, b9, ca, cb, cc, cd, ce, dk, dl, cf, cg int32
	var ch, u, v, ci, I, J, cj, ck, cl, cm, cn, co, f, Z, cp, cq int32
	var aa, cr, cs, ab, ct, cu, K int32
	var dm, dn int64
	_, _, _ = cF, cN, cQ
	L = 0
	cv = m.G0
	b = cv - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == L {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto h
	}
	if ac == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 46779
	cN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Z
	}
	aW = q + 5130
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 1 {
		goto ab
	}
	aX = 3
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	if l2 < 1 {
		goto ad
	}
	aY = q + 21920
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	cO = m.G12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, q+104287, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	a3 = m.G1
	Fn3496(m, a3+46772, 101, a3+2259)
	a = m.M
	K = 0
e:
	m.G0 = b + 112
	return K
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto k
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		K = f
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ct {
		K = f
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cu
	if cu != 0 {
		K = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = f
	goto e
C:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto D
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if r == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if J == 0 {
		f = I
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		f = I
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		f = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = I
	goto a
b:
	ci = m.G1
	Fn3496(m, ci+46772, v, ci+2259)
	a = m.M
	I = 0
	J = u
	goto C
n:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G21
	if di == dj {
		goto af
	}
	H = h
	t = 0
	b5 = b + 80 | 4
	b6 = -2147483644
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	Y = Fn3502(m, H, b5, b6)
	a = m.M
	if t == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	if ca != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if Y != 0 {
		goto ah
	}
	u = d
	v = 107
	goto b
c:
	b0 = m.G1
	Fn3496(m, b0+46772, s, b0+2259)
	a = m.M
	f = 0
	goto a
F:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	s = bZ
	goto c
ai:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
	c = Fn3494(m, j, c8)
	a = m.M
	if c == 0 {
		goto aj
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	if B == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto G
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
ak:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = m.G21
	if c9 == da {
		goto al
	}
	o = c
	k = 0
	U = b + 84
	V = -2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	r = Fn3502(m, o, U, V)
	a = m.M
	if k == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if r != 0 {
		goto am
	}
	u = 0
	v = 105
	goto b
f:
	bv = m.G1
	Fn3496(m, bv+46772, T, bv+2259)
	a = m.M
	f = 0
	goto a
s:
	bu = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[69])))
	j = Fn3493(m, c6, b+80, 1)
	a = m.M
	if j != 0 {
		goto ai
	}
	T = 104
	goto f
I:
	T = 102
	goto f
t:
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[63])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[67])))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cX, ap, cY)
	a = m.M
	if A == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		g = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a8 + 1
	g = A
J:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G21
	if c2 == c3 {
		goto ao
	}
	bf = b + 80 | 4
	i = g
	e = 0
	bg = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	c4 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[72])))
	if n == 0 {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bh + 1
ar:
	bi = m.Env.PyObject_Vectorcall(m, i, bf, bg, n)
	a = m.M
	if e == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto u
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if bi != 0 {
		f = bi
		goto a
	}
	s = 103
	goto c
M:
	if 1073741823 < ao {
		goto N
	}
	a6 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	cV = m.G5
	if z == cV {
		goto s
	}
	goto t
as:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto at
	}
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	an = Fn3510(m, am)
	a = m.M
	if an == 0 {
		goto I
	}
	cU = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = cU
	z = an
	goto M
au:
	a4 = aV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	ao = a4
	z = y
	goto M
g:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[63])))
	am = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cK, am, cL)
	a = m.M
	if y == 0 {
		goto as
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if aV < 1073741824 {
		goto au
	}
	cM = m.G5
	if y != cM {
		goto t
	}
	goto s
y:
	switch l2 + -1 {
	case 0:
		ai = 0
		aj = L
		goto O
	case 1:
		aM = L
		goto P
	case 2:
		goto av
	default:
		goto Y
	}
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
z:
	cw = m.G1
	cx = Fn3552(m, l3, l1+l2<<2, b+80, b+64, l2, ac, cw+46779)
	a = m.M
	if cx < 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD != 0 {
		ag = aD
		goto aw
	}
	cy = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto ax
	}
	cz = m.G10
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
ax:
	aF = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	ag = aF
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		ah = aG
		goto ay
	}
	cA = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aH {
		goto az
	}
	cB = m.G10
	*(*int32)(unsafe.Add(a, uint32(cB))) = aH + 1
az:
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	ah = aI
ay:
	if l2 != 0 {
		w = ag
		x = ah
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cC != 0 {
		w = ag
		x = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 46779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 104833
	cD = m.G12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, N+104287, b+32)
	a = m.M
	goto h
A:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	goto z
B:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto A
X:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto B
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	if ai != 0 {
		al = ai
		goto aE
	}
	cG = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto aF
	}
	cH = m.G10
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
aF:
	aQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	al = aQ
aE:
	if aj != 0 {
		w = al
		x = aj
		goto g
	}
	cI = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aR {
		goto aG
	}
	cJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aR + 1
aG:
	aS = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	w = al
	x = aS
	goto g
P:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	ai = Q
	aj = aM
	goto O
av:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	aM = P
	goto P
Z:
	aW = q + 5883
	goto aa
ab:
	aX = 1
	goto ac
ad:
	aY = q + 104833
	goto ae
N:
	cW = m.G5
	if z == cW {
		goto s
	}
	goto t
an:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto Q
	}
	cZ = m.G16
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, a9, c0)
	a = m.M
	if c1 != 0 {
		goto aJ
	}
	T = 103
	goto f
Q:
	ba = Fn3510(m, ap)
	a = m.M
	if ba != 0 {
		g = ba
		goto J
	}
	T = 103
	goto f
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bb + 1
aK:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto R
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	bf = b + 80
	i = aq
	e = ar
	bg = 2
	goto ap
aq:
	if e == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(br <= 1073741823) {
		s = 103
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	bt = 103
	if bs != 0 {
		s = bt
		goto c
	}
	bY = i
	bZ = bt
	goto F
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if bV <= 1073741823 {
		goto aM
	}
	s = 104
	goto c
al:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
aO:
	as = 2
	at = b + 80
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		o = C
		k = D
		U = at
		V = as
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		o = C
		k = D
		U = at
		V = as
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = C
	k = D
	U = at
	V = as
	goto q
am:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aP:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = m.G21
	if db == dc {
		goto aQ
	}
	W = b + 84
	l = 0
	p = c
	X = -2147483648
w:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	d = Fn3502(m, p, W, X)
	a = m.M
	if l == bM {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto x
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if d != 0 {
		goto aR
	}
	u = 0
	v = 106
	goto b
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bI + 1
aS:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ + 1
aT:
	au = 1
	av = b + 80
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		W = av
		l = F
		p = E
		X = au
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		W = av
		l = F
		p = E
		X = au
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = av
	l = F
	p = E
	X = au
	goto w
aR:
	bR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[63])))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[70])))
	de = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, aw, de)
	a = m.M
	if G == 0 {
		goto aU
	}
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		h = G
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bS + 1
	h = G
	goto n
aU:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto T
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bT, dg)
	a = m.M
	if dh != 0 {
		goto aV
	}
	u = d
	v = 107
	goto b
T:
	bU = Fn3510(m, aw)
	a = m.M
	if bU != 0 {
		h = bU
		goto n
	}
	u = d
	v = 107
	goto b
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aM:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	bX = 104
	if bW != 0 {
		s = bX
		goto c
	}
	bY = j
	bZ = bX
	goto F
af:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b1 + 1
aW:
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b2 + 1
aX:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	H = ax
	t = ay
	b5 = b + 80
	b6 = 5
	goto ag
ah:
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cd + 1
aY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	cf = m.Env.PyObject_VectorcallMethod(m, dl, b+80, int32(-2147483647), ce)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cf != 0 {
		I = cf
		J = d
		goto C
	}
	u = d
	v = 108
	goto b
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cQ, b, cR, ao, ap, aE, cS, cT, w, X, cU, cV, cW, Y, aF int32
	var c, cX, aG, cY, aH, cZ, Z, c0, c1, c2, aI, aJ, c3, j, aK, aL int32
	var aM, c4, c5, aa, aN, aq, aO, aP, aQ, aR, aS, c6, aT, c7, aU, c8 int32
	var c9, k, aV, aW, aX, da, db, d, aY, ar, aZ, a0, a1, a2, dc, dd int32
	var a3, a4, ab, a5, de, as, ac, a6, df, a7, at, a8, a9, K, dg, dh int32
	var di, dj, ba, bb, bc, dk, dl, dm, ad, bd, ae, be, au, bf, bg, bh int32
	var bi, av, L, N, O, bj, bk, g, bl, bm, dn, do, af, x, bn, dp int32
	var D, dq, P, dr, ds, bo, bp, bq, br, bs, bt, l, p, i, dt, bu int32
	var du, bv, dv, dw, bw, bx, by, bz, dx, bA, dy, bB, dz, dA, bC, bD int32
	var bE, bF, dB, bG, dC, bH, dD, dE, bI, bJ, bK, bL, dF, bM, dG, bN int32
	var dH, dI, n, dJ, dK, dL, dM, bO, bP, bQ, bR, dN, bS, dO, bT, dP int32
	var dQ, u, dR, bU, bV, ag, dS, dT, dU, bW, h, bX, bY, dV, bZ, dW int32
	var b0, dX, dY, e, Q, E, b1, b2, dZ, b3, b4, b5, ah, d0, d1, b6 int32
	var d2, d3, d4, d5, y, d6, d7, v, b7, b8, b9, ca, cb, d8, d9, cc int32
	var ea, eb, aw, cd, ce, cf, cg, R, ch, ci, cj, ck, ec, ed, ai, cl int32
	var cm, cn, co, cp, cq, cr, ee, cs, ef, eg, ct, cu, cv, cw, aj, ax int32
	var ay, cx, cy, eh, ei, ej, ek, el, cz, S, q, r, o, s, t, cA int32
	var cB, az, aA, aB, aC, F, G, H, I, cC, cD, T, U, V, ak, al int32
	var am, cE, cF, z, A, cG, cH, B, C, cI, cJ, cK, cL, f, cM, J int32
	var an, cN, cO, cP, W int32
	var em int64
	_, _, _, _, _ = cW, c2, dj, dm, el
	aD = 0
	cQ = m.G0
	b = cQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	cR = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	if l3 == aD {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 63295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z + 104833
	c0 = m.G12
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, Z+104287, b+48)
	a = m.M
c:
	cP = m.G1
	Fn4200(m, cP+63283, 90, cP+784)
	a = m.M
	W = 0
e:
	m.G0 = b + 128
	return W
s:
	aK = 92
	if j == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aL + 1
R:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	aa = m.Env.PyObject_VectorcallMethod(m, c5, b+112, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto h
	}
	aq = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		aP = aq
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
S:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if aa == 0 {
		f = aK
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	c6 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[76])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if aU == 0 {
		goto T
	}
	c8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	k = c8
U:
	aV = 93
	if k == 0 {
		f = aV
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aW + 1
V:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	d = m.Env.PyObject_VectorcallMethod(m, db, b+112, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto i
	}
	ar = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		a0 = ar
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ
W:
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if d == 0 {
		f = aV
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = m.G31
	if a2 == dc {
		goto X
	}
	dd = m.G32
	if a2 != dd {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a3 != 3 {
		K = a3
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a5 {
		as = a4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5 + 1
	de = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = de
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(as)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a6 {
		a7 = as
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a6 + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a7 = df
aa:
	at = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a8 <= 1073741823 {
		bg = ac
		bh = a8
		bi = ab
		av = at
		goto v
	}
	L = ac
	N = ab
	O = at
w:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		l = L
		p = N
		i = O
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		bq = L
		br = d
		bs = N
		bt = O
		goto x
	}
	l = L
	p = N
	i = O
f:
	dt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[78])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(du)+76))
	if bv == 0 {
		goto ab
	}
	dv = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, p)
	a = m.M
	bw = dv
ac:
	bx = 0
	if bx <= bw {
		goto ad
	}
	q = l
	r = 93
	o = p
	s = i
	t = bx
b:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	az = q
	aA = t
	aB = r
	aC = s
ae:
	if az == 0 {
		T = aA
		U = aB
		V = aC
		goto j
	}
	F = az
	G = aA
	H = aB
	I = aC
k:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		T = G
		U = H
		V = I
		goto j
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		T = G
		U = H
		V = I
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	T = G
	U = H
	V = I
j:
	if V == 0 {
		z = T
		A = U
		goto l
	}
	ak = T
	al = U
	am = V
af:
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cE {
		z = ak
		A = al
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		z = ak
		A = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	z = ak
	A = al
l:
	if z == 0 {
		f = A
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cG {
		f = A
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cH
	if cH == 0 {
		cK = z
		cL = A
		goto z
	}
	f = A
a:
	cM = m.G1
	Fn4200(m, cM+63283, f, cM+784)
	a = m.M
	J = 0
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if an == 0 {
		W = J
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		W = J
		goto e
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		W = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	W = J
	goto e
ag:
	c3 = m.Env.PyObject_GetAttr(m, c, aG)
	a = m.M
	j = c3
	goto s
ah:
	if w == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	cX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[74])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aH == 0 {
		goto ag
	}
	cZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, c, aG)
	a = m.M
	j = cZ
	goto s
q:
	if l2 != 1 {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	c = Y
	goto m
r:
	cS = m.G1
	cT = Fn4280(m, l3, l1+l2<<2, b+112, b+100, l2, ao, cS+63295)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cT < 0 {
		goto ah
	}
	if l2 != 0 {
		c = w
		goto m
	}
	if w != 0 {
		c = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X + 63295
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X + 104833
	cU = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, X+104287, b+80)
	a = m.M
	goto c
P:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	goto r
T:
	c9 = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	k = c9
	goto U
z:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = cL
	goto a
d:
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cI {
		f = C
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cJ
	if cJ != 0 {
		f = C
		goto a
	}
	cK = B
	cL = C
	goto z
n:
	cx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	eh = Fn4295(m)
	a = m.M
	if eh != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	ei = m.G1
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+45284, b+32)
	a = m.M
ak:
	cz = 93
	S = 0
	if x == S {
		az = aj
		aA = S
		aB = cz
		aC = S
		goto ae
	}
	q = aj
	r = cz
	o = x
	s = S
	t = S
	goto b
x:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	l = bq
	p = bs
	i = bt
	goto f
Y:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto al
	}
	B = d
	C = 93
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh + 1
	L = bg
	N = bi
	O = av
	goto w
am:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd + 1
an:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ao:
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= bf {
		L = ae
		N = ad
		O = au
		goto w
	}
	bg = ae
	bh = bf
	bi = ad
	av = au
	goto v
u:
	if K < 4 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	dg = m.G1
	dh = m.G22
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+104371, b)
	a = m.M
	B = d
	C = 93
	goto d
X:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a9 == 3 {
		goto am
	}
	K = a9
	goto u
ap:
	ba = 93
	if K < 0 {
		B = d
		C = ba
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	bb = m.G1
	if K == 1 {
		goto aq
	}
	bc = 21920
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + bc
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, bb+45284, b+16)
	a = m.M
	B = d
	C = ba
	goto d
aq:
	bc = 104833
	goto ar
al:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(do)+112))
	x = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if x == 0 {
		bn = 0
		aj = bn
		ax = dn + 21920
		ay = bn
		goto n
	}
	dp = m.G1
	D = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if D == 0 {
		aj = 0
		ax = dp + 104833
		ay = 1
		goto n
	}
	dq = m.G1
	P = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if P == 0 {
		aj = D
		ax = dq + 21920
		ay = 2
		goto n
	}
	dr = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ds = Fn4292(m, dr, 3)
	a = m.M
	if !(0 <= ds) {
		q = D
		r = 93
		o = x
		s = P
		t = g
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		l = D
		p = x
		i = P
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		l = D
		p = x
		i = P
		goto f
	}
	bq = D
	br = g
	bs = x
	bt = P
	goto x
ab:
	dw = m.Env.PyObject_SetAttr(m, c, bu, p)
	a = m.M
	bw = dw
	goto ac
ad:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	dx = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[74])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bB == 0 {
		goto as
	}
	dz = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, l)
	a = m.M
	bC = dz
at:
	bD = 0
	if bD <= bC {
		goto au
	}
	F = l
	G = bD
	H = 93
	I = i
	goto k
as:
	dA = m.Env.PyObject_SetAttr(m, c, bA, l)
	a = m.M
	bC = dA
	goto at
au:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	dB = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[79])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+76))
	if bH == 0 {
		goto av
	}
	dD = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, i)
	a = m.M
	bI = dD
aw:
	bJ = 0
	if bJ <= bI {
		goto ax
	}
	ak = bJ
	al = 93
	am = i
	goto af
av:
	dE = m.Env.PyObject_SetAttr(m, c, bG, i)
	a = m.M
	bI = dE
	goto aw
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	dF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[80])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bN == 0 {
		goto ay
	}
	dH = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	n = dH
az:
	if n != 0 {
		goto aA
	}
	f = 94
	goto a
ay:
	dI = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	n = dI
	goto az
aA:
	dJ = m.G9
	if n == dJ {
		goto G
	}
	dK = m.G10
	if n == dK {
		goto G
	}
	dL = m.G5
	if n != dL {
		goto aB
	}
G:
	dM = m.G9
	bP = base.B2i32(n == dM)
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	if bP == 0 {
		goto g
	}
	dN = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[74])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bT == 0 {
		goto aD
	}
	dP = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	u = dP
aE:
	if u != 0 {
		goto aF
	}
	f = 96
	goto a
aB:
	bO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bO {
		bP = bO
		goto aC
	}
	B = n
	C = 94
	goto d
g:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[81])))
	cr = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[82])))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(ee)+76))
	if cs == 0 {
		goto aG
	}
	ef = m.T0[cs].(func(*base.Module, int32, int32, int32) int32)(m, c, cr, cq)
	a = m.M
	ct = ef
aH:
	if 0 <= ct {
		goto aI
	}
	f = 97
	goto a
aD:
	dQ = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	u = dQ
	goto aE
aF:
	dR = m.G1
	bU = 0
	bV = 96
	ag = m.Env.PyObject_Str(m, u)
	a = m.M
	if ag == 0 {
		F = u
		G = bU
		H = bV
		I = 0
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[83])))
	dT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dU = m.G27
	if dT == dU {
		h = ag
		goto I
	}
	bW = Fn4290(m, ag, dS)
	a = m.M
	if bW != 0 {
		h = bW
		goto I
	}
	F = u
	G = bU
	H = bV
	I = 0
	goto k
I:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto J
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dV = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[79])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b0 == 0 {
		goto aJ
	}
	dX = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	e = dX
aK:
	Q = 96
	E = 0
	if e != 0 {
		goto aL
	}
	b1 = 0
	q = b1
	r = Q
	o = h
	s = E
	t = b1
	goto b
aJ:
	dY = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	e = dY
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if dZ&1 == 0 {
		goto aM
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		y = e
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
	y = e
o:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[84])))
	v = m.Env.PyObject_Format(m, y, d7)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b7 {
		goto K
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b8
	if b8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if v != 0 {
		goto aN
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aM:
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)+48))
	if b4 == 0 {
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	if b5 == 0 {
		goto p
	}
	ah = m.T0[b5].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if ah == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d1 = m.G28
	if d0 == d1 {
		y = ah
		goto o
	}
	b6 = Fn4293(m, ah)
	a = m.M
	if b6 != 0 {
		y = b6
		goto o
	}
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
p:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		q = e
		r = Q
		o = h
		s = E
		t = 0
		goto b
	}
	d3 = m.G1
	d4 = m.G12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetString(m, d5, d3+67229)
	a = m.M
	q = e
	r = Q
	o = h
	s = E
	t = 0
	goto b
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	cb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	ea = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = 25
	cd = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ce = 31
	cf = 2
	cg = 7
	R = Fn4294(m, b+112, 4, ea+eb+aw, cd<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cd)>>(uint(cf)%32))&cg|(cc<<(uint(aw)%32)>>(uint(ce)%32)+int32(uint32(cc)>>(uint(cf)%32))&cg))
	a = m.M
	if R == 0 {
		q = 0
		r = 95
		o = h
		s = E
		t = v
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ch {
		goto M
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	if ci != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ai = Fn4192(m, ed, b+108, -2147483647)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	if ai == 0 {
		f = 95
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto g
aG:
	eg = m.Env.PyObject_SetAttr(m, c, cr, cq)
	a = m.M
	ct = eg
	goto aH
aI:
	cu = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < cv {
		J = cu
		goto A
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv + 1
	J = cw
	goto A
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ap, cR, T, aP, aq, aQ, ar, aR, as, aS, at, aT, cS, cT int32
	var au, aU, av, aV, aw, aW, ax, aX, U, cU, cV, cW, cX, cY, aY, aZ int32
	var ay, a0, az, cZ, a1, a2, aA, y, z, c0, c1, c2, c3, a3, a4, c4 int32
	var a5, a6, a7, a8, c, c5, a9, c6, c7, j, aB, ba, A, bb, r, bc int32
	var bd, be, bf, c8, bg, c9, bh, da, db, bi, aC, bj, bk, dc, bl, dd int32
	var bm, de, df, k, dg, bn, dh, bo, di, dj, s, bp, bq, br, bs, bt int32
	var bu, dk, dl, e, dm, bv, dn, bw, do, dp, t, G, B, dq, dr, f int32
	var bx, by, ds, dt, bz, bA, bB, du, aD, V, bC, d, aE, dv, bD, bE int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, W, dH, aF, X, bF int32
	var h, bG, dI, dJ, dK, bH, H, bI, bJ, dL, dM, aG, aH, bK, bL, bM int32
	var bN, I, bO, aI, bP, J, bQ, bR, bS, bT, bU, aJ, bV, bW, bX, dN int32
	var bY, dO, bZ, dP, dQ, l, b0, aK, dR, b1, aL, dS, K, dT, C, b2 int32
	var b3, u, b4, b5, b6, b7, dU, b8, dV, b9, dW, dX, ca, cb, cc, cd int32
	var dY, ce, dZ, d0, d1, d2, d3, d4, d5, aM, aN, cf, cg, ch, ci, cj int32
	var i, n, o, p, q, ck, cl, Y, L, Z, aa, ab, cm, cn, N, O int32
	var P, Q, co, cp, D, E, F, ac, ad, ae, cq, cr, v, w, cs, ct int32
	var cu, cv, g, cw, aO, cx, af, ag, cy, cz, x, ah, cA, cB, ai, cC int32
	var cD, aj, cE, cF, R, ak, d6, d7, d8, al, cG, cH, am, cI, cJ, an int32
	var cK, cL, ao, cM, cN, cO, S int32
	var cP, d9, ea int64
	_, _, _ = cW, d5, d8
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ap = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	d9 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto s
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 58889
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U + 21920
	cU = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, U+104287, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cO = m.G1
	Fn6260(m, cO+58795, 97, cO+1307)
	a = m.M
	S = 0
f:
	m.G0 = b + 144
	return S
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 58889
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21920
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+104287, b+48)
	a = m.M
	goto d
X:
	R = z + 2
	goto c
Y:
	R = z + 3
	goto c
g:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto Z
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = c6
aa:
	aB = 98
	if j == 0 {
		g = aB
		goto a
	}
	ba = 0
	A = Fn6374(m, a6, a7)
	a = m.M
	if A != 0 {
		goto ab
	}
	bb = 0
	i = j
	n = bb
	o = ba
	p = bb
	q = aB
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if n == 0 {
		D = o
		E = p
		F = q
		goto h
	}
	Y = 0
	L = n
	Z = o
	aa = p
	ab = q
x:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if Y == 0 {
		D = Z
		E = aa
		F = ab
		goto h
	}
	N = Y
	O = Z
	P = aa
	Q = ab
z:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		D = O
		E = P
		F = Q
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		D = O
		E = P
		F = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = O
	E = P
	F = Q
h:
	if D == 0 {
		v = E
		w = F
		goto l
	}
	ac = D
	ad = E
	ae = F
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		v = ad
		w = ae
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		v = ad
		w = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	v = ad
	w = ae
l:
	if v == 0 {
		g = w
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		g = w
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		g = w
		goto a
	}
	cu = v
	cv = w
ad:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	g = cv
a:
	cw = m.G1
	Fn6260(m, cw+58795, g, cw+1307)
	a = m.M
	aO = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx == aO {
		x = aO
		goto m
	}
	af = cx
	ag = aO
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		x = ag
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		x = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		S = x
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		S = x
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		S = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	S = x
	goto f
A:
	aY = 0
	aZ = (aY - l2) & 3
	if aZ == aY {
		aA = l2
		goto af
	}
	ay = b + 112 + l2<<2
	a0 = aZ
	az = l2
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ == 0 {
		R = az
		goto c
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ag
	}
	aA = a1
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	y = b + 112 + aA<<2
	z = aA
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == 0 {
		R = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if c1 != 0 {
		goto ai
	}
	R = z + 1
	goto c
U:
	cX = m.G1
	cY = Fn6365(m, l3, aP, b+80, b+112, l2, T, cX+58889)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto A
s:
	if l2 != 4 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto g
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	cS = m.G1
	cT = Fn6365(m, l3, aP, b+80, b+112, l2, T, cS+58889)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto u
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto v
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if c2 == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if c3 == 0 {
		goto Y
	}
	a3 = 4
	a4 = z + a3
	if a4 != a3 {
		y = y + 16
		z = a4
		goto ah
	}
	goto g
Z:
	c7 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = c7
	goto aa
ab:
	r = Fn6375(m, j, A)
	a = m.M
	if r == 0 {
		i = j
		n = A
		o = ba
		p = 0
		q = aB
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	c8 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bh == 0 {
		goto ar
	}
	da = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, r)
	a = m.M
	bi = da
as:
	aC = 0
	if aC <= bi {
		goto at
	}
	N = r
	O = 0
	P = aC
	Q = 98
	goto z
ar:
	db = m.Env.PyObject_SetAttr(m, c, bg, r)
	a = m.M
	bi = db
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dc = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[91])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bm == 0 {
		goto au
	}
	de = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	k = de
av:
	if k != 0 {
		goto aw
	}
	g = 99
	goto a
au:
	df = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	k = df
	goto av
aw:
	dg = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[92])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bo == 0 {
		goto ax
	}
	di = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	s = di
ay:
	if s != 0 {
		goto az
	}
	N = k
	O = 0
	P = aC
	Q = 99
	goto z
ax:
	dj = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	s = dj
	goto ay
az:
	bp = 0
	bq = Fn6376(m, k, s)
	a = m.M
	if !(bp <= bq) {
		Y = k
		L = s
		Z = bp
		aa = 0
		ab = 99
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bq == 0 {
		goto aA
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93])))
	e = Fn6256(m, dl)
	a = m.M
	if e != 0 {
		goto aB
	}
	g = 100
	goto a
G:
	cj = 0
	i = cg
	n = ch
	o = cj
	p = cj
	q = ci
	goto b
aA:
	dN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[94])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bZ == 0 {
		goto aC
	}
	dP = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	l = dP
aD:
	if l != 0 {
		goto aE
	}
	g = 101
	goto a
aB:
	dm = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bw == 0 {
		goto aF
	}
	do = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	t = do
aG:
	G = 100
	B = 0
	if t == B {
		cg = e
		ch = B
		ci = G
		goto G
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[95])))
	f = Fn6377(m, t, dr)
	a = m.M
	if f != 0 {
		goto aH
	}
	i = e
	n = B
	o = t
	p = 0
	q = G
	goto b
aF:
	dp = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	t = dp
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G28
	if ds != dt {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz <= 1073741823 {
		goto aJ
	}
	d = f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G27
	if aE != dv {
		goto aK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aL
	}
	h = d
q:
	bG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = Fn6378(m, b+80, dK+34, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if H != 0 {
		goto aM
	}
	i = e
	n = B
	o = 0
	p = h
	q = G
	goto b
I:
	if 1073741823 < aD {
		d = V
		goto p
	}
	bC = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = V
	goto p
aI:
	bB = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bB != 0 {
		goto aN
	}
	i = e
	n = B
	o = 0
	p = f
	q = G
	goto b
aJ:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	aD = bA
	V = f
	goto I
aN:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = du
	V = bB
	goto I
J:
	if 1073741823 < aF {
		h = X
		goto q
	}
	bF = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		h = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = X
	goto q
aK:
	dw = m.G28
	if aE != dw {
		goto aO
	}
	dx = m.G28
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = dz
K:
	if W != 0 {
		goto aP
	}
	i = e
	n = B
	o = d
	p = 0
	q = G
	goto b
aL:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	aF = bE
	X = d
	goto J
aO:
	dA = m.G29
	if aE == dA {
		dB = m.G29
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = dD
		goto K
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[98])))
	dG = m.Env.PyObject_Format(m, d, dF)
	a = m.M
	W = dG
	goto K
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dH
	X = W
	goto J
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = m.G21
	if dL == dM {
		goto aQ
	}
	I = e
	bO = b + 140
	aI = 0
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	J = Fn6267(m, I, bO, bP)
	a = m.M
	Fn6246(m, aI)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bU = 100
	if J == 0 {
		g = bU
		goto a
	}
	aJ = 0
	Fn6301(m, J, aJ, aJ, aJ)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		g = bU
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	bX = 100
	if bW != 0 {
		g = bX
		goto a
	}
	cu = J
	cv = bX
	goto ad
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	I = aG
	bO = b + 136
	aI = aH
	bP = 2
	goto aR
aC:
	dQ = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	l = dQ
	goto aD
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aK == 0 {
		goto P
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dR == 0 {
		goto P
	}
	b1 = 101
	aL = 0
	dS = m.G5
	K = m.Env.PySlice_New(m, a7, a6, dS)
	a = m.M
	if K == aL {
		aM = aL
		aN = b1
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, a8, K)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	if C == 0 {
		aM = aL
		aN = b1
		goto r
	}
	u = Fn6375(m, l, C)
	a = m.M
	if u != 0 {
		goto aU
	}
	cg = C
	ch = l
	ci = 101
	goto G
r:
	cf = 0
	Y = cf
	L = l
	Z = aM
	aa = cf
	ab = aN
	goto x
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = m.G1
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+61493, b)
	a = m.M
	aM = 0
	aN = 101
	goto r
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dU = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[94])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if b9 == 0 {
		goto aV
	}
	dW = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, u)
	a = m.M
	ca = dW
aW:
	cb = 0
	if cb <= ca {
		goto aX
	}
	ac = u
	ad = cb
	ae = 101
	goto ac
aV:
	dX = m.Env.PyObject_SetAttr(m, c, b8, u)
	a = m.M
	ca = dX
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	dY = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ce {
		goto aY
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ce + 1
aY:
	d0 = m.G5
	af = c
	ag = d0
	goto ae
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, b, ap, cR, T, aP, aq, aQ, ar, aR, as, aS, at, aT, cS, cT int32
	var au, aU, av, aV, aw, aW, ax, aX, U, cU, cV, cW, cX, cY, aY, aZ int32
	var ay, a0, az, cZ, a1, a2, aA, y, z, c0, c1, c2, c3, a3, a4, c4 int32
	var a5, a6, a7, a8, c, c5, a9, c6, c7, j, aB, ba, A, bb, r, bc int32
	var bd, be, bf, c8, bg, c9, bh, da, db, bi, aC, bj, bk, dc, bl, dd int32
	var bm, de, df, k, dg, bn, dh, bo, di, dj, s, bp, bq, br, bs, bt int32
	var bu, dk, dl, e, dm, bv, dn, bw, do, dp, t, G, B, dq, dr, f int32
	var bx, by, ds, dt, bz, bA, bB, du, aD, V, bC, d, aE, dv, bD, bE int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, W, dH, aF, X, bF int32
	var h, bG, dI, dJ, dK, bH, H, bI, bJ, dL, dM, aG, aH, bK, bL, bM int32
	var bN, I, bO, aI, bP, J, bQ, bR, bS, bT, bU, aJ, bV, bW, bX, dN int32
	var bY, dO, bZ, dP, dQ, l, b0, aK, dR, b1, aL, dS, K, dT, C, b2 int32
	var b3, u, b4, b5, b6, b7, dU, b8, dV, b9, dW, dX, ca, cb, cc, cd int32
	var dY, ce, dZ, d0, d1, d2, d3, d4, d5, aM, aN, cf, cg, ch, ci, cj int32
	var i, n, o, p, q, ck, cl, Y, L, Z, aa, ab, cm, cn, N, O int32
	var P, Q, co, cp, D, E, F, ac, ad, ae, cq, cr, v, w, cs, ct int32
	var cu, cv, g, cw, aO, cx, af, ag, cy, cz, x, ah, cA, cB, ai, cC int32
	var cD, aj, cE, cF, R, ak, d6, d7, d8, al, cG, cH, am, cI, cJ, an int32
	var cK, cL, ao, cM, cN, cO, S int32
	var cP, d9, ea int64
	_, _, _ = cW, d5, d8
	cQ = m.G0
	b = cQ - 144
	m.G0 = b
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	ap = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	d9 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ea
	if l3 == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto d
	}
	if T == 0 {
		goto s
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U + 69485
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U + 21920
	cU = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, U+104287, b+16)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cO = m.G1
	Fn6260(m, cO+69391, 103, cO+1307)
	a = m.M
	S = 0
f:
	m.G0 = b + 144
	return S
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if al == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 69485
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 21920
	d6 = m.G12
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, ak+104287, b+48)
	a = m.M
	goto d
X:
	R = z + 2
	goto c
Y:
	R = z + 3
	goto c
g:
	c4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[91])))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto Z
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	j = c6
aa:
	aB = 104
	if j == 0 {
		g = aB
		goto a
	}
	ba = 0
	A = Fn6374(m, a6, a7)
	a = m.M
	if A != 0 {
		goto ab
	}
	bb = 0
	i = j
	n = bb
	o = ba
	p = bb
	q = aB
b:
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		goto w
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cl
	if cl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if n == 0 {
		D = o
		E = p
		F = q
		goto h
	}
	Y = 0
	L = n
	Z = o
	aa = p
	ab = q
x:
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		goto y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if Y == 0 {
		D = Z
		E = aa
		F = ab
		goto h
	}
	N = Y
	O = Z
	P = aa
	Q = ab
z:
	co = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < co {
		D = O
		E = P
		F = Q
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cp
	if cp != 0 {
		D = O
		E = P
		F = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	D = O
	E = P
	F = Q
h:
	if D == 0 {
		v = E
		w = F
		goto l
	}
	ac = D
	ad = E
	ae = F
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		v = ad
		w = ae
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		v = ad
		w = ae
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	v = ad
	w = ae
l:
	if v == 0 {
		g = w
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cs {
		g = w
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		g = w
		goto a
	}
	cu = v
	cv = w
ad:
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	g = cv
a:
	cw = m.G1
	Fn6260(m, cw+69391, g, cw+1307)
	a = m.M
	aO = 0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cx == aO {
		x = aO
		goto m
	}
	af = cx
	ag = aO
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cy {
		x = ag
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cz
	if cz != 0 {
		x = ag
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ah == 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto n
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ai == 0 {
		goto o
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto o
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		S = x
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cE {
		S = x
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cF
	if cF != 0 {
		S = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	S = x
	goto f
A:
	aY = 0
	aZ = (aY - l2) & 3
	if aZ == aY {
		aA = l2
		goto af
	}
	ay = b + 112 + l2<<2
	a0 = aZ
	az = l2
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ == 0 {
		R = az
		goto c
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ag
	}
	aA = a1
af:
	if uint32(l2+-1) < 3 {
		goto g
	}
	y = b + 112 + aA<<2
	z = aA
ah:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c0 == 0 {
		R = z
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if c1 != 0 {
		goto ai
	}
	R = z + 1
	goto c
U:
	cX = m.G1
	cY = Fn6365(m, l3, aP, b+80, b+112, l2, T, cX+69485)
	a = m.M
	if cY < 0 {
		goto d
	}
	goto A
s:
	if l2 != 4 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	goto g
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	cS = m.G1
	cT = Fn6365(m, l3, aP, b+80, b+112, l2, T, cS+69485)
	a = m.M
	if cT < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto A
u:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	goto t
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	goto u
V:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto v
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if c2 == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if c3 == 0 {
		goto Y
	}
	a3 = 4
	a4 = z + a3
	if a4 != a3 {
		y = y + 16
		z = a4
		goto ah
	}
	goto g
Z:
	c7 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	j = c7
	goto aa
ab:
	r = Fn6375(m, j, A)
	a = m.M
	if r == 0 {
		i = j
		n = A
		o = ba
		p = 0
		q = aB
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto B
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	c8 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[91])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bh == 0 {
		goto ar
	}
	da = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, r)
	a = m.M
	bi = da
as:
	aC = 0
	if aC <= bi {
		goto at
	}
	N = r
	O = 0
	P = aC
	Q = 104
	goto z
ar:
	db = m.Env.PyObject_SetAttr(m, c, bg, r)
	a = m.M
	bi = db
	goto as
at:
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	dc = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[91])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bm == 0 {
		goto au
	}
	de = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, c, bl)
	a = m.M
	k = de
av:
	if k != 0 {
		goto aw
	}
	g = 105
	goto a
au:
	df = m.Env.PyObject_GetAttr(m, c, bl)
	a = m.M
	k = df
	goto av
aw:
	dg = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[92])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bo == 0 {
		goto ax
	}
	di = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	s = di
ay:
	if s != 0 {
		goto az
	}
	N = k
	O = 0
	P = aC
	Q = 105
	goto z
ax:
	dj = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	s = dj
	goto ay
az:
	bp = 0
	bq = Fn6376(m, k, s)
	a = m.M
	if !(bp <= bq) {
		Y = k
		L = s
		Z = bp
		aa = 0
		ab = 105
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto F
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if bq == 0 {
		goto aA
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[93])))
	e = Fn6256(m, dl)
	a = m.M
	if e != 0 {
		goto aB
	}
	g = 106
	goto a
G:
	cj = 0
	i = cg
	n = ch
	o = cj
	p = cj
	q = ci
	goto b
aA:
	dN = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bZ == 0 {
		goto aC
	}
	dP = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	l = dP
aD:
	if l != 0 {
		goto aE
	}
	g = 107
	goto a
aB:
	dm = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bw == 0 {
		goto aF
	}
	do = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	t = do
aG:
	G = 106
	B = 0
	if t == B {
		cg = e
		ch = B
		ci = G
		goto G
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[95])))
	f = Fn6377(m, t, dr)
	a = m.M
	if f != 0 {
		goto aH
	}
	i = e
	n = B
	o = t
	p = 0
	q = G
	goto b
aF:
	dp = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	t = dp
	goto aG
aH:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dt = m.G28
	if ds != dt {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if bz <= 1073741823 {
		goto aJ
	}
	d = f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = m.G27
	if aE != dv {
		goto aK
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aL
	}
	h = d
q:
	bG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	dK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	H = Fn6378(m, b+80, dK+34, bH<<25>>31+int32(uint32(bH)>>2)&7)
	a = m.M
	if H != 0 {
		goto aM
	}
	i = e
	n = B
	o = 0
	p = h
	q = G
	goto b
I:
	if 1073741823 < aD {
		d = V
		goto p
	}
	bC = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		d = V
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = V
	goto p
aI:
	bB = m.Env.PyNumber_Long(m, f)
	a = m.M
	if bB != 0 {
		goto aN
	}
	i = e
	n = B
	o = 0
	p = f
	q = G
	goto b
aJ:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	aD = bA
	V = f
	goto I
aN:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = du
	V = bB
	goto I
J:
	if 1073741823 < aF {
		h = X
		goto q
	}
	bF = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		h = X
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = X
	goto q
aK:
	dw = m.G28
	if aE != dw {
		goto aO
	}
	dx = m.G28
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = dz
K:
	if W != 0 {
		goto aP
	}
	i = e
	n = B
	o = d
	p = 0
	q = G
	goto b
aL:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	aF = bE
	X = d
	goto J
aO:
	dA = m.G29
	if aE == dA {
		dB = m.G29
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = dD
		goto K
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[98])))
	dG = m.Env.PyObject_Format(m, d, dF)
	a = m.M
	W = dG
	goto K
aP:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dH
	X = W
	goto J
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto L
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dM = m.G21
	if dL == dM {
		goto aQ
	}
	I = e
	bO = b + 140
	aI = 0
	bP = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	J = Fn6267(m, I, bO, bP)
	a = m.M
	Fn6246(m, aI)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	bU = 106
	if J == 0 {
		g = bU
		goto a
	}
	aJ = 0
	Fn6301(m, J, aJ, aJ, aJ)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		g = bU
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	bX = 106
	if bW != 0 {
		g = bX
		goto a
	}
	cu = J
	cv = bX
	goto ad
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bK + 1
aS:
	bL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bL {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bL + 1
aT:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	I = aG
	bO = b + 136
	aI = aH
	bP = 2
	goto aR
aC:
	dQ = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	l = dQ
	goto aD
aE:
	b0 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if aK == 0 {
		goto P
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if dR == 0 {
		goto P
	}
	b1 = 107
	aL = 0
	dS = m.G5
	K = m.Env.PySlice_New(m, a7, a6, dS)
	a = m.M
	if K == aL {
		aM = aL
		aN = b1
		goto r
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	C = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, a8, K)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	if C == 0 {
		aM = aL
		aN = b1
		goto r
	}
	u = Fn6375(m, l, C)
	a = m.M
	if u != 0 {
		goto aU
	}
	cg = C
	ch = l
	ci = 107
	goto G
r:
	cf = 0
	Y = cf
	L = l
	Z = aM
	aa = cf
	ab = aN
	goto x
P:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = m.G1
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, d2+61493, b)
	a = m.M
	aM = 0
	aN = 107
	goto r
aU:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
R:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto S
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	dU = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[99])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if b9 == 0 {
		goto aV
	}
	dW = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, u)
	a = m.M
	ca = dW
aW:
	cb = 0
	if cb <= ca {
		goto aX
	}
	ac = u
	ad = cb
	ae = 107
	goto ac
aV:
	dX = m.Env.PyObject_SetAttr(m, c, b8, u)
	a = m.M
	ca = dX
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	dY = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ce {
		goto aY
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ce + 1
aY:
	d0 = m.G5
	af = c
	ag = d0
	goto ae
}
func Fn9574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, av, bX, D, aw, Y, ax, Z, ay, bY, bZ, aa, az, ab, aA int32
	var E, b0, b1, b2, b3, b4, aB, ac, ad, aC, b5, aD, aE, ae, q, r int32
	var b6, b7, b8, b9, aF, F, s, e, t, ca, af, l, cb, aG, ag, aH int32
	var ah, aI, cc, G, n, o, cd, aJ, ce, aK, cf, cg, f, aL, ch, ci int32
	var cj, ck, cl, cm, ai, aj, cn, ak, h, co, aM, cp, aN, cq, cr, aO int32
	var cs, ct, cu, cv, al, x, aP, aQ, aR, aS, aT, H, aU, aV, aW, aX int32
	var aY, aZ, u, am, cw, cx, cy, cz, a0, c, a1, y, cA, a2, cB, a3 int32
	var cC, cD, i, a4, a5, cE, cF, j, cG, a6, cH, a7, cI, cJ, d, a8 int32
	var a9, cK, cL, cM, cN, cO, cP, cQ, z, ba, bb, bc, an, cR, ao, bd int32
	var be, k, ap, cS, cT, aq, bf, bg, bh, bi, ar, bj, bk, bl, bm, as int32
	var bn, bo, cU, cV, cW, bp, bq, p, at, cX, cY, cZ, c0, c1, br, au int32
	var c2, bs, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, I, v, de int32
	var df, A, bt, bu, J, dg, bv, bw, w, dh, di, dj, K, L, dk, dl int32
	var dm, bx, by, dn, do, dp, dq, dr, ds, bz, N, bA, bB, O, bC, bD int32
	var P, bE, bF, Q, bG, bH, R, bI, bJ, S, bK, bL, bM, g, T, bN int32
	var bO, U, bP, bQ, B, V, dt, du, dv, W, bR, bS, X, bT, bU, bV int32
	var C int32
	var dw int64
	_, _ = b2, dv
	bW = m.G0
	b = bW - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	dw = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	if l3 == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto u
	}
	aw = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 15205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21920
	b0 = m.G12
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, E+104287, b)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	bV = m.G1
	Fn9503(m, bV+15195, 243, bV+2801)
	a = m.M
	C = 0
h:
	m.G0 = b + 128
	return C
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 15205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21920
	dt = m.G12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, V+104287, b+32)
	a = m.M
	goto f
R:
	B = q + 2
	goto b
S:
	B = q + 3
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(t)+92))
	af = ca
T:
	l = *(*int32)(unsafe.Add(a, uint32(af)))
	if l == 0 {
		goto U
	}
	cb = m.G5
	if l != cb {
		goto V
	}
U:
	aG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aG != 0 {
		af = aG
		goto T
	}
	ag = 0
	G = ag
	n = ag
	o = ag
W:
	cd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[102])))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aK == 0 {
		goto X
	}
	cf = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cf
Y:
	aL = 0
	if f == aL {
		u = aL
		goto c
	}
	ch = m.G5
	if F != ch {
		goto Z
	}
	ci = m.G1
	cj = m.G12
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	m.Env.PyErr_SetString(m, ck, ci+56954)
	a = m.M
	u = 0
c:
	Fn9480(m, f)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn9480(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9480(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	cx = m.G34
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = Fn9566(m, t, cy)
	a = m.M
	if cz != 0 {
		goto aa
	}
	bz = 245
ab:
	Fn9569(m, t, n, G, o)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if P == 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		goto n
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	bM = m.G1
	Fn9503(m, bM+15195, bz, bM+2801)
	a = m.M
	g = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		C = g
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		C = g
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bQ
	if bQ != 0 {
		C = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	C = g
	goto h
w:
	aB = (2 - l2) & 3
	if aB == 0 {
		ae = l2
		goto ac
	}
	ac = l2
	ad = b + 72 + l2<<2
	aC = aB
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b5 == 0 {
		B = ac
		goto b
	}
	aD = ac + 1
	aE = aC + -1
	if aE != 0 {
		ac = aD
		ad = ad + 4
		aC = aE
		goto ad
	}
	ae = aD
ac:
	if uint32(l2+1) < 3 {
		goto i
	}
	q = ae
	r = b + 72 + ae<<2
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b6 == 0 {
		B = q
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b7 != 0 {
		goto af
	}
	B = q + 1
	goto b
O:
	b3 = m.G1
	b4 = Fn9559(m, l3, aw, b+56, b+72, l2, D, b3+15205)
	a = m.M
	if b4 < 0 {
		goto f
	}
	goto w
u:
	if l2 != 2 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto i
v:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ay + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	bY = m.G1
	bZ = Fn9559(m, l3, aw, b+56, b+72, l2, D, bY+15205)
	a = m.M
	if bZ < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
P:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto v
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b8 == 0 {
		goto R
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b9 == 0 {
		goto S
	}
	aF = q + 4
	if aF != 2 {
		q = aF
		r = r + 16
		goto ae
	}
	goto i
V:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
al:
	cc = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	G = l
	n = ah
	o = cc
	goto W
X:
	cg = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = cg
	goto Y
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cm = m.G11
	if cl != cm {
		goto am
	}
	ai = m.Env.PyDict_Copy(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if ai != 0 {
		h = ai
		goto x
	}
	u = 0
	goto c
x:
	co = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[103])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cp)+64))
	if aN == 0 {
		goto an
	}
	cq = m.G1
	cr = m.Env.Py_EnterRecursiveCall(m, cq+11065)
	a = m.M
	if cr != 0 {
		goto y
	}
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, f, aM, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aO != 0 {
		x = aO
		goto z
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs != 0 {
		goto y
	}
	ct = m.G1
	cu = m.G19
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	m.Env.PyErr_SetString(m, cv, ct+43629)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	u = h
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cn = m.G11
	ak = Fn9495(m, cn, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	if ak == aj {
		u = aj
		goto c
	}
	h = ak
	goto x
z:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(t)+92))
	H = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = G
	if H == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		g = x
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		g = x
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		g = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = x
	goto d
an:
	al = m.Env.PyObject_Call(m, f, aM, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	if al != 0 {
		x = al
		goto z
	}
	u = h
	goto c
aa:
	a0 = m.G1
	Fn9503(m, a0+15195, 245, a0+2801)
	a = m.M
	Fn9575(m, t, b+116, b+120, b+124)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
ao:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9565(m, y, b+112, b+108, b+104)
	a = m.M
	cA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[102])))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if a3 == 0 {
		goto ap
	}
	cC = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, a2)
	a = m.M
	i = cC
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	a4 = 0
	if i == a4 {
		p = a4
		goto a
	}
	a5 = 0
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[104])))
	j = Fn9491(m, cF)
	a = m.M
	if j == a5 {
		p = a5
		goto a
	}
	cG = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[105])))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a7 == 0 {
		goto ar
	}
	cI = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	d = cI
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	if d != 0 {
		goto at
	}
	p = j
a:
	Fn9480(m, i)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	cX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9480(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9480(m, p)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9480(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	cZ = m.G34
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = Fn9566(m, y, c0)
	a = m.M
	if c1 != 0 {
		goto au
	}
	w = 248
e:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9569(m, y, dh, di, dj)
	a = m.M
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9480(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9480(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9480(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn9577(m, K, b+88, b+84, b+80)
	a = m.M
	Fn9575(m, K, b+104, b+108, b+112)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	do = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9569(m, K, dn, do, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9568(m, K, dq, dr, ds)
	a = m.M
	bz = w
	goto ab
ap:
	cD = m.Env.PyObject_GetAttr(m, s, a2)
	a = m.M
	i = cD
	goto aq
ar:
	cJ = m.Env.PyObject_GetAttr(m, j, a6)
	a = m.M
	d = cJ
	goto as
at:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	cK = m.G5
	if d == cK {
		cL = m.G1
		cM = m.G12
		cN = *(*int32)(unsafe.Add(a, uint32(cM)))
		m.Env.PyErr_SetString(m, cN, cL+56954)
		a = m.M
		p = 0
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G11
	if cO != cP {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cQ != 1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	k = d
j:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[103])))
	aq = Fn9555(m, i, cT, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == ap {
		p = ap
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto F
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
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
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9569(m, y, cU, cV, cW)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	Fn9569(m, t, n, G, o)
	a = m.M
	g = aq
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	cR = m.G11
	ao = Fn9495(m, cR, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if ao == an {
		p = an
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto K
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	k = ao
	goto j
aw:
	z = m.Env.PyDict_Copy(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	ba = 0
	if z == ba {
		p = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bb <= 1073741823) {
		k = z
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		k = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = z
	goto j
au:
	br = m.G1
	Fn9503(m, br+15195, 248, br+2801)
	a = m.M
	Fn9575(m, y, b+92, b+96, b+100)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G27
	if au != c2 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		v = c
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	v = c
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	A = Fn9495(m, df, b+60, -2147483647)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		goto M
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bu
	if bu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	J = 250
	if A == 0 {
		w = J
		goto e
	}
	dg = m.G5
	Fn9576(m, A, dg)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		w = J
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		w = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = J
	goto e
ax:
	c3 = m.G28
	if au != c3 {
		goto ay
	}
	c4 = m.G28
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	I = c6
N:
	if I != 0 {
		v = I
		goto L
	}
	w = 250
	goto e
ay:
	c7 = m.G29
	if au == c7 {
		c8 = m.G29
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		I = da
		goto N
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[106])))
	dd = m.Env.PyObject_Format(m, c, dc)
	a = m.M
	I = dd
	goto N
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, cF, b, aL, an, ao, aM, ap, aN, aq, aO, ar, cG, cH, aP, cI int32
	var aQ, cJ, aR, S, cK, as, cL, T, aS, at, au, aT, av, aU, cM, aV int32
	var cN, aW, I, cO, aX, aY, cP, cQ, cR, f, q, j, aZ, c, a0, cS int32
	var U, cT, cU, cV, a1, g, a2, a3, a4, cW, cX, a5, a6, a7, a8, a9 int32
	var V, cY, ba, cZ, aw, W, X, Y, bb, e, Z, J, r, l, c0, c1 int32
	var bc, c2, ax, bd, ay, be, az, bf, aA, bg, bh, c3, c4, c5, bi, bj int32
	var d, aB, bk, bl, bm, bn, c6, c7, n, bo, bp, c8, c9, da, db, bq int32
	var br, bs, bt, K, bu, bv, bw, dc, dd, de, F, bx, by, df, dg, dh int32
	var di, dj, bz, h, bA, bB, bC, dk, dl, bD, bE, bF, aa, dm, bG, dn int32
	var aC, bH, bI, bJ, bK, k, bL, aD, o, s, do, dp, bM, dq, aE, bN int32
	var aF, bO, bP, aG, aH, bQ, bR, dr, ds, dt, bS, bT, i, aI, bU, bV int32
	var bW, du, dv, L, N, bX, bY, aJ, aK, bZ, b0, ab, t, ac, z, p int32
	var b1, b2, b3, b4, b5, dw, dx, dy, dz, b6, b7, b8, b9, O, ca, cb int32
	var cc, dA, dB, dC, G, cd, ce, dD, dE, cf, cg, H, dF, dG, ch, ad int32
	var ae, A, B, u, C, ci, cj, v, w, x, ck, cl, D, E, cm, P int32
	var Q, cn, co, cp, cq, y, af, cr, cs, ag, ct, cu, ah, cv, cw, cx int32
	var ai, dH, dI, dJ, aj, cy, cz, ak, cA, cB, al, cC, cD, cE, R int32
	var dK, dL int64
	_, _, _ = cO, cR, dJ
	am = 0
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	if l3 == am {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto l
	}
	if an == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 7817
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21920
	cO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	aX = I + 5130
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	if l2 < 2 {
		goto ag
	}
	aY = 3
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	cP = m.G12
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, I+104287, b)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto m
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto m
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto n
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cE = m.G1
	Fn9920(m, cE+7808, 447, cE+1941)
	a = m.M
	R = 0
g:
	m.G0 = b + 96
	return R
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 7817
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 21920
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ai+104287, b+32)
	a = m.M
	goto l
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto ai
	}
	a0 = m.G1
	Fn9920(m, a0+7808, 455, a0+1941)
	a = m.M
	y = aZ
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		R = y
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		R = y
		goto g
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		R = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = y
	goto g
v:
	switch l2 + -2 {
	case 0:
		at = am
		goto A
	case 1:
		goto aj
	default:
		goto ad
	}
w:
	ar = 0
	cG = m.G1
	cH = Fn9995(m, l3, l1+l2<<2, b+64, ar, b+80, l2, an, cG+7817, ar)
	a = m.M
	if cH < ar {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		S = aP
		goto ak
	}
	cI = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aQ {
		goto al
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aQ + 1
al:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	S = aR
ak:
	if 1 < uint32(l2) {
		f = S
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cK == 0 {
		cx = l2
		goto z
	}
	as = l2 + 1
	if as == 2 {
		f = S
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+as<<2)))
	if cL == 0 {
		cx = as
		goto z
	}
	f = S
	goto d
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aO + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	goto w
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto x
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto y
A:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aU + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if at != 0 {
		f = at
		goto d
	}
	cM = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aV {
		goto ar
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aV + 1
ar:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	f = aW
	goto d
aj:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	at = T
	goto A
ae:
	aX = I + 5883
	goto af
ag:
	aY = 2
	goto ah
ai:
	cS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if f != cS {
		goto at
	}
	if 1073741823 < U {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
au:
	cT = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	a1 = 0
	g = m.Env.PyObject_VectorcallMethod(m, cV, b+64, int32(-2147483646), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if g != 0 {
		goto av
	}
	D = a1
	E = 460
a:
	cm = m.G1
	Fn9920(m, cm+7808, E, cm+1941)
	a = m.M
	P = 0
	Q = D
aw:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto C
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if Q == 0 {
		y = P
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		y = P
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		y = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = P
	goto h
b:
	ck = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ck {
		D = w
		E = x
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cl
	if cl != 0 {
		D = w
		E = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	D = w
	E = x
	goto a
c:
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cj
	if cj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	if A == 0 {
		D = B
		E = C
		goto a
	}
	v = A
	w = B
	x = C
	goto b
i:
	A = 0
	B = ad
	u = k
	C = ae
	goto c
e:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[110])))
	ch = m.Env.PyUnicode_Join(m, dG, c)
	a = m.M
	if ch != 0 {
		P = ch
		Q = H
		goto aw
	}
	D = H
	E = 469
	goto a
E:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	H = cg
	goto e
at:
	if 1073741823 < U {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
ax:
	dh = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dh
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bz = 0
	h = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if h != 0 {
		goto ay
	}
	D = bz
	E = 465
	goto a
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = m.G32
	if a4 == cW {
		goto az
	}
	cX = m.G31
	if a4 != cX {
		goto aA
	}
az:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a5 <= 1073741823 {
		goto aB
	}
	e = g
	Z = 0
	J = 0
q:
	r = Z
	l = 0
G:
	if J != 0 {
		goto aC
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c1 = m.G32
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c0 != c1 {
		goto aD
	}
	if bc <= r {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c2+r<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bd < 1073741824 {
		az = ax
		bf = bd
		goto H
	}
	aA = ax
I:
	d = aA
	aB = r + 1
aE:
	if l == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bm + 1
aF:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483647), bn)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if n != 0 {
		goto aG
	}
	v = e
	w = d
	x = 461
	goto b
K:
	if 1073741823 < aw {
		e = W
		Z = X
		J = Y
		goto q
	}
	bb = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		e = W
		Z = X
		J = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = W
	Z = X
	J = Y
	goto q
aA:
	a8 = 460
	a9 = 0
	V = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if V != 0 {
		goto aH
	}
	A = 0
	B = a9
	u = g
	C = a8
	goto c
aB:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	a7 = 0
	aw = a6
	W = g
	X = a7
	Y = a7
	goto K
aH:
	cY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cY)+112))
	if ba == 0 {
		A = V
		B = a9
		u = g
		C = a8
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = cZ
	W = V
	X = -1
	Y = ba
	goto K
aI:
	v = e
	w = d
	x = 463
	goto b
j:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		H = l
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		cf = e
		cg = l
		goto E
	}
	H = l
	goto e
aC:
	bg = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		d = bg
		aB = r
		goto aE
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto j
	}
	c3 = m.G23
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = Fn9940(m, bh, c4)
	a = m.M
	if c5 != 0 {
		goto aJ
	}
	v = e
	w = l
	x = 460
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(az))) = bf + 1
	aA = az
	goto I
aD:
	if bc <= r {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+16+r<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < be {
		aA = ay
		goto I
	}
	az = ay
	bf = be
	goto H
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aG:
	c8 = m.G9
	if n == c8 {
		goto L
	}
	c9 = m.G10
	if n == c9 {
		goto L
	}
	da = m.G5
	if n != da {
		goto aK
	}
L:
	db = m.G9
	br = base.B2i32(n == db)
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br == 0 {
		goto aM
	}
	F = K
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx <= F {
		goto O
	}
	if F <= bx>>1 {
		goto O
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+F<<2))) = d
	r = aB
	l = d
	goto G
aK:
	bq = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aL
	}
	A = e
	B = d
	u = n
	C = 461
	goto c
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bu <= K {
		goto P
	}
	if K <= bu>>1 {
		goto P
	}
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
aO:
	bw = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dc+K<<2))) = q
	F = bw
	goto N
P:
	dd = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dd == -1 {
		v = e
		w = d
		x = 462
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = de
	goto N
O:
	dg = m.Env.PyList_Append(m, c, d)
	a = m.M
	if dg != -1 {
		r = aB
		l = d
		goto G
	}
	goto aI
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G32
	if bC == dk {
		goto aP
	}
	dl = m.G31
	if bC != dl {
		goto aQ
	}
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if bD <= 1073741823 {
		goto aR
	}
	k = h
	bL = 0
	aD = 0
aS:
	o = 0
	s = bL
Q:
	if aD != 0 {
		goto aT
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dp = m.G32
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if do != dp {
		goto aU
	}
	if bM <= s {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(dq+s<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN < 1073741824 {
		bP = bN
		aG = aE
		goto R
	}
	aH = aE
S:
	i = aH
	aI = s + 1
aV:
	if o == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
aW:
	du = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G21
	if du == dv {
		goto aX
	}
	ab = -2147483647
	t = 0
	ac = b + 68
	z = f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	p = Fn9916(m, z, ac, ab)
	a = m.M
	if t == 0 {
		goto u
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	b5 = 466
	if p != 0 {
		goto aY
	}
	ad = i
	ae = b5
	goto i
U:
	if 1073741823 < aC {
		goto V
	}
	bK = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	k = bH
	bL = bI
	aD = bJ
	goto aS
aQ:
	aa = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if aa != 0 {
		goto aZ
	}
	v = h
	w = 0
	x = 465
	goto b
aR:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	bF = 0
	aC = bE
	bH = h
	bI = bF
	bJ = bF
	goto U
aZ:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	if bG == 0 {
		A = h
		B = 0
		u = aa
		C = 465
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = dn
	bH = aa
	bI = -1
	bJ = bG
	goto U
W:
	ad = i
	ae = 468
	goto i
k:
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		H = o
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		H = o
		goto e
	}
	cf = k
	cg = o
	goto E
aT:
	bQ = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bQ != 0 {
		i = bQ
		aI = s
		goto aV
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto k
	}
	dr = m.G23
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = Fn9940(m, bR, ds)
	a = m.M
	if dt != 0 {
		goto a0
	}
	ad = o
	ae = 465
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bP + 1
	aH = aG
	goto S
aU:
	if bM <= s {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16+s<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bO {
		aH = aF
		goto S
	}
	bP = bO
	aG = aF
	goto R
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
aX:
	L = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bX + 1
a1:
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bY + 1
a2:
	aJ = 2
	aK = b + 64
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		ab = aJ
		t = N
		ac = aK
		z = L
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = aJ
	t = N
	ac = aK
	z = L
	goto t
aY:
	dw = m.G9
	if p == dw {
		goto X
	}
	dx = m.G10
	if p == dx {
		goto X
	}
	dy = m.G5
	if p != dy {
		goto a3
	}
X:
	dz = m.G9
	b7 = base.B2i32(p == dz)
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b7 != 0 {
		goto a5
	}
	G = O
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cd <= G {
		goto aa
	}
	if G <= cd>>1 {
		goto aa
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ce + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dD+G<<2))) = i
	o = i
	s = aI
	goto Q
a3:
	b6 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto a4
	}
	A = p
	B = i
	u = k
	C = b5
	goto c
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ca <= O {
		goto ab
	}
	if O <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cb + 1
a7:
	cc = O + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dA+O<<2))) = q
	G = cc
	goto Z
ab:
	dB = m.Env.PyList_Append(m, c, q)
	a = m.M
	if dB == -1 {
		ad = i
		ae = 467
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = dC
	goto Z
aa:
	dE = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dE != -1 {
		o = i
		s = aI
		goto Q
	}
	goto W
	goto W
}
func Fn10857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 63089
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 5130
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 21920
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G12
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+104287, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn10711(m, a7+63046, 148, a7+2414)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn10711(m, cu+63046, aF, cu+2414)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[114])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 149
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 148
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[115])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[116])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[116]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+967204+aZ<<2)+2976))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10842(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+63089, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[117])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[118])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 63089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 104833
	cK = m.G12
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+104287, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5883
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 104833
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[119])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[120])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[120]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+967204+bk<<2)+3012))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[124])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	i = Fn10851(m, c4, c3+6007, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G31
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+11065)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn10711(m, ct+63046, 149, ct+2414)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn10711(m, bu+25891, 149, bu+2414)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[126])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[126])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+43629)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn10711(m, cj+63046, 153, cj+2414)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10859(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G18
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn10863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, cE, b, aG, ah, ai, aH, aj, aI, ak, aJ, al, cF, cG, aK, cH int32
	var I, aL, am, aM, cI, J, aN, an, cJ, K, cK, cL, cM, L, aO, aP int32
	var N, aQ, aR, O, aS, ao, ap, aq, aT, cN, P, aU, ar, cO, Q, aV int32
	var y, z, aW, R, k, aX, cP, aY, aZ, B, cQ, A, cR, a0, a1, a2 int32
	var cS, cT, cU, S, a3, a4, T, a5, a6, a7, cV, a8, a9, ba, bb, bc int32
	var d, bd, be, cW, bf, cX, bg, cY, cZ, h, bh, U, bi, c0, bj, bk int32
	var t, c1, c2, bl, bm, bn, bo, o, bp, bq, c3, C, c4, c5, c6, c7 int32
	var c8, i, br, bs, c9, da, bt, D, bu, as, bv, bw, bx, by, db, V int32
	var at, bz, e, dc, bA, dd, de, au, bB, df, dg, dh, di, av, bC, j int32
	var bD, bE, bF, bG, u, dj, aw, v, dk, bH, ax, bI, ay, bJ, dl, w int32
	var c, f, dm, bK, dn, bL, do, dp, l, dq, bM, dr, bN, ds, dt, bO int32
	var W, bP, bQ, bR, bS, bT, bU, bV, bW, E, du, x, p, dv, bX, dw int32
	var dx, dy, dz, dA, az, bY, bZ, aA, dB, b0, aB, b1, dC, dD, aC, dE int32
	var X, b2, Y, b3, b4, b5, Z, b6, b7, b8, b9, ca, cb, cc, aa, cd int32
	var ce, cf, cg, ch, ci, cj, dF, ck, cl, ab, aD, cm, ac, q, r, cn int32
	var co, cp, cq, cr, cs, ct, aE, aF, cu, s, n, g, cv, cw, ad, cx int32
	var cy, ae, cz, cA, af, cB, cC, F, G int32
	var dG, dH, cD, ag int64
	_, _, _, _, _ = cM, cQ, cR, cU, c1
	H = 0
	cE = m.G0
	b = cE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aG = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	if l3 == H {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto k
	}
	if ah == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 63222
	cR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a0 = A + 5130
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 1 {
		goto aa
	}
	a1 = 3
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	if l2 < 1 {
		goto ac
	}
	a2 = A + 21920
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	cS = m.G12
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, A+104287, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	a7 = m.G1
	Fn10711(m, a7+63177, 163, a7+2414)
	a = m.M
	F = 0
	G = b
d:
	m.G0 = G + 96
	return F
a:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto G
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+80))
	if ad == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if ae == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if af == 0 {
		F = n
		G = g
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		F = n
		G = g
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		F = n
		G = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	F = n
	G = g
	goto d
p:
	cu = m.G1
	Fn10711(m, cu+63177, aF, cu+2414)
	a = m.M
	s = aE
	n = 0
	g = b
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bd + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
af:
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[127])))
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bg == 0 {
		goto ag
	}
	cY = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, k, bf)
	a = m.M
	h = cY
ah:
	if h != 0 {
		goto ai
	}
	aE = d
	aF = 164
	goto p
I:
	cV = *(*int32)(unsafe.Add(a, uint32(R)+152))
	a8 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if a8 != 0 {
		d = a8
		goto H
	}
	a9 = 163
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		aE = ba
		aF = a9
		goto p
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	aE = bc
	aF = a9
	goto p
e:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[128])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[129])))
	if aX < 1 {
		goto I
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if cP != 16 {
		goto I
	}
	aY = m.G1
	aZ = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[129]))) = aZ
	B = *(*int32)(unsafe.Add(a, uint32(aY+967204+aZ<<2)+3048))
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	cQ = m.Env.PyObject_Init(m, B, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	d = B
	goto H
C:
	switch l2 + -1 {
	case 0:
		ao = 0
		ap = H
		goto J
	case 1:
		aR = H
		goto K
	case 2:
		goto aj
	default:
		goto X
	}
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
D:
	al = 0
	cF = m.G1
	cG = Fn10842(m, l3, l1+l2<<2, b+64, al, b+80, l2, ah, cF+63222, al)
	a = m.M
	if cG < al {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK != 0 {
		am = aK
		goto ak
	}
	cH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[117])))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	am = I
ak:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM != 0 {
		an = aM
		goto am
	}
	cI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[118])))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	an = J
am:
	if l2 != 0 {
		y = am
		z = an
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ != 0 {
		y = am
		z = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 63222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 104833
	cK = m.G12
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, K+104287, b+32)
	a = m.M
	goto k
E:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	goto D
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto E
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	goto F
J:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		ar = ao
		goto as
	}
	cN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[117])))
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	ar = P
as:
	if ap != 0 {
		y = ar
		z = ap
		goto e
	}
	cO = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	y = ar
	z = Q
	goto e
K:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	ao = O
	ap = aR
	goto J
aj:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	aR = N
	goto K
Y:
	a0 = A + 5883
	goto Z
aa:
	a1 = 1
	goto ab
ac:
	a2 = A + 104833
	goto ad
ag:
	cZ = m.Env.PyObject_GetAttr(m, k, bf)
	a = m.M
	h = cZ
	goto ah
ai:
	bh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[130])))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[131])))
	if bi < 1 {
		goto L
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c0 != 32 {
		goto L
	}
	bj = m.G1
	bk = bi + -1
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[131]))) = bk
	t = *(*int32)(unsafe.Add(a, uint32(bj+967204+bk<<2)+3084))
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(t))) = ag
	c1 = m.Env.PyObject_Init(m, t, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	o = t
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
az:
	c3 = m.G2
	C = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	c5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[132])))
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[125])))
	i = Fn10851(m, c4, c3+6008, c5, o, c6, c7, c8)
	a = m.M
	if i == 0 {
		D = o
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G31
	if c9 != da {
		goto aA
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if bt <= 1073741823 {
		goto aB
	}
	e = i
r:
	dc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dc)+64))
	if bA == 0 {
		goto aC
	}
	dd = m.G1
	de = m.Env.Py_EnterRecursiveCall(m, dd+11065)
	a = m.M
	if de == 0 {
		goto aD
	}
	q = e
	r = 0
f:
	cn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cn {
		goto N
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = co
	if co != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if r == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	ct = m.G1
	Fn10711(m, ct+63177, 164, ct+2414)
	a = m.M
	s = d
	n = 0
	g = b
	goto a
g:
	q = 0
	r = ac
	goto f
O:
	if 1073741823 < at {
		e = V
		goto r
	}
	bz = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		e = V
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = V
	goto r
aA:
	by = m.Env.PySequence_Tuple(m, i)
	a = m.M
	if by == 0 {
		ac = i
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	V = by
	at = db
	goto O
aB:
	bx = bt + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	V = i
	at = bx
	goto O
q:
	bu = m.G1
	Fn10711(m, bu+25935, 164, bu+2414)
	a = m.M
	as = 0
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		ac = as
		goto g
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		ac = as
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ac = as
	goto g
L:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	bl = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if bl != 0 {
		o = bl
		goto ax
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		D = bm
		goto q
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	D = bo
	goto q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto Q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aw = dj
aE:
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	if v == 0 {
		goto aF
	}
	dk = m.G5
	if v != dk {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bH != 0 {
		aw = bH
		goto aE
	}
	ax = 0
	w = ax
	c = ax
	f = ax
aH:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[126])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bL == 0 {
		goto aI
	}
	do = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, k, bK)
	a = m.M
	l = do
aJ:
	if l == 0 {
		goto h
	}
	dq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[126])))
	dr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if bN == 0 {
		goto aK
	}
	ds = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, j, bM, l)
	a = m.M
	bO = ds
aL:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if bO < 0 {
		goto aM
	}
	if 1073741823 < W {
		goto S
	}
	bP = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	if c == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if f == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto b
	}
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if ck <= 1073741823 {
		goto aO
	}
	s = d
	n = j
	g = b
	goto a
aC:
	av = 0
	bC = m.Env.PyObject_Call(m, h, e, av)
	a = m.M
	if bC == av {
		q = e
		r = av
		goto f
	}
	j = bC
	goto P
aD:
	au = 0
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, h, e, au)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bB != 0 {
		j = bB
		goto P
	}
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		q = e
		r = au
		goto f
	}
	dg = m.G1
	dh = m.G19
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+43629)
	a = m.M
	q = e
	r = au
	goto f
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bI + 1
aP:
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	w = v
	c = ay
	f = dl
	goto aH
aI:
	dp = m.Env.PyObject_GetAttr(m, k, bK)
	a = m.M
	l = dp
	goto aJ
T:
	if 1073741823 < aD {
		s = d
		n = ab
		g = b
		goto a
	}
	cm = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		s = d
		n = ab
		g = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = d
	n = ab
	g = b
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(u)+88))
	du = m.G4
	if E == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int32)(unsafe.Add(a, uint32(du)))
	if x != p {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	Y = E
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto w
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = w
	if Z == 0 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if f == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto b
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb == 0 {
		goto aN
	}
	goto b
aK:
	dt = m.Env.PyObject_SetAttr(m, j, bM, l)
	a = m.M
	bO = dt
	goto aL
aM:
	if 1073741823 < W {
		goto h
	}
	bW = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto h
i:
	cc = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = w
	if aa == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto z
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if c == 0 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto B
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cj = m.G1
	Fn10711(m, cj+63177, 168, cj+2414)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = 0
	aD = dF
	goto T
aR:
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dv)+84))
	if bX&67108864 == 0 {
		goto aT
	}
	dw = Fn10859(m, x, p)
	a = m.M
	aC = dw
U:
	if aC == 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(u)+88))
	X = dE
V:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = b2
	if X == b2 {
		goto w
	}
	Y = X
	goto aS
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+84))
	if -1 < dy {
		goto j
	}
	if -1 < bX {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if dz&1073741824 == 0 {
		goto j
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dA&64 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if az == 0 {
		goto aU
	}
	bY = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bY < 1 {
		goto i
	}
	bZ = bY
	aA = az + 16
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dB == p {
		X = E
		goto V
	}
	b0 = bZ + -1
	if b0 == 0 {
		goto i
	}
	bZ = b0
	aA = aA + 4
	goto aV
j:
	dD = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aC = dD
	goto U
aU:
	aB = x
aW:
	if aB == 0 {
		goto aX
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if b1 != p {
		aB = b1
		goto aW
	}
	X = E
	goto V
aX:
	dC = m.G18
	aC = base.B2i32(p == dC)
	goto U
aO:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	ab = j
	aD = cl
	goto T
}
func Fn11968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, cr, b, ap, aa, ab, aq, ac, ar, ad, as, cs, ct, at, cu, au int32
	var cv, av, F, cw, ae, cx, G, aw, af, ag, ax, ah, ay, cy, az, cz int32
	var aA, A, cA, aB, aC, cB, cC, cD, B, cE, n, aD, aE, cF, cG, h int32
	var aF, aG, ai, cH, aH, aI, o, cI, aJ, aK, aL, d, cJ, aM, aN, p int32
	var aO, aP, aQ, H, cK, aR, q, cL, I, aj, aS, aT, aU, aV, C, v int32
	var aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, D, cM, ak, r, cN int32
	var a6, al, a7, am, a8, cO, J, e, f, a9, ba, cP, cQ, K, bb, bc int32
	var bd, be, L, bf, bg, bh, bi, bj, bk, bl, cR, bm, cS, bn, cT, bo int32
	var i, w, x, y, cU, bp, cV, cW, cX, bq, cY, cZ, c0, c1, g, br int32
	var bs, bt, bu, c2, c3, c4, c5, c6, an, bv, bw, c7, N, s, bx, O int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, P int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c8, c9, bX, da, db, dc int32
	var dd, z, bY, bZ, b0, b1, de, df, b2, b3, dg, dh, t, j, Q, b4 int32
	var b5, R, b6, b7, b8, b9, ca, ao, k, l, cb, cc, u, S, cd, ce int32
	var T, cf, cg, U, ch, ci, cj, V, di, dj, dk, W, ck, cl, X, cm int32
	var cn, Y, co, cp, cq, E int32
	var dl, dm int64
	_, _, _ = cA, cD, dk
	Z = 0
	cr = m.G0
	b = cr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dm
	if l3 == Z {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21920
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aB = A + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 2 {
		goto ac
	}
	aC = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, A+104287, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto h
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto i
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	if cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	cq = m.G1
	Fn11626(m, cq+68211, 1712, cq+2932)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 68338
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21920
	di = m.G12
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, V+104287, b+32)
	a = m.M
	goto g
b:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aD + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = m.Env.PyObject_VectorcallMethod(m, cG, b+80, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto I
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	if h == ai {
		goto a
	}
	cH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[138])))
	o = m.Env.X_PyType_Lookup(m, aH, aI)
	a = m.M
	if o == 0 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)+136))
	if aJ != 0 {
		goto ag
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		d = o
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
	d = o
J:
	cJ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[139])))
	p = m.Env.X_PyType_Lookup(m, aM, aN)
	a = m.M
	if p == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+136))
	if aP != 0 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	aR = aO
	q = p
ak:
	cL = m.G21
	if aR == cL {
		goto al
	}
	C = q
	v = 0
	aW = b + 84
	aX = -2147483648
am:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	c = Fn11635(m, C, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if v == aY {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	if c == a3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ak = cM
an:
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	if r == 0 {
		goto ao
	}
	cN = m.G5
	if r != cN {
		goto ap
	}
ao:
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if a6 != 0 {
		ak = a6
		goto an
	}
	al = 0
	J = al
	e = al
	f = al
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
ar:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cQ, b+80, int32(-2147483647), ba)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if K == bd {
		goto as
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)+92))
	L = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if L == bf {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[141])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+64))
	if bn != 0 {
		goto at
	}
	cT = m.Env.PyObject_Call(m, d, bm, int32(0))
	a = m.M
	z = cT
N:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if z != 0 {
		goto au
	}
	t = c
	j = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ca = m.G1
	Fn11626(m, ca+68211, 1715, ca+2932)
	a = m.M
	ao = 0
	if t == ao {
		u = ao
		goto r
	}
	k = t
	l = ao
d:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		u = l
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		u = l
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	u = l
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		E = u
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		E = u
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		E = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = u
	goto f
D:
	switch l2 + -2 {
	case 0:
		af = Z
		goto P
	case 1:
		goto av
	default:
		goto Z
	}
E:
	cs = m.G1
	ct = Fn11780(m, l3, l1+l2<<2, b+80, b+64, l2, aa, cs+68338)
	a = m.M
	if ct < 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto aw
	}
	cu = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < au {
		goto ax
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = au + 1
ax:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	F = av
aw:
	if 1 < uint32(l2) {
		B = F
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cw == 0 {
		cj = l2
		goto H
	}
	ae = l2 + 1
	if ae == 2 {
		B = F
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+64+ae<<2)))
	if cx == 0 {
		cj = ae
		goto H
	}
	B = F
	goto b
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < as {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = as + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto E
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ar {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ar + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto F
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aq + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto G
P:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	if af != 0 {
		B = af
		goto b
	}
	cy = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < az {
		goto aD
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = az + 1
aD:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	B = aA
	goto b
av:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aw {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aw + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	af = G
	goto P
aa:
	aB = A + 5883
	goto ab
ac:
	aC = 2
	goto ad
a:
	t = 0
	j = ai
	goto c
af:
	dg = m.G4
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, aI)
	a = m.M
	goto a
ag:
	aL = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aH)
	a = m.M
	if aL == 0 {
		goto a
	}
	d = aL
	goto J
k:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ah:
	de = m.G4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetObject(m, df, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto k
ai:
	H = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, p, h, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aR = cK
	q = H
	goto ak
al:
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
aF:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto Q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	C = I
	v = aj
	aW = b + 80
	aX = 1
	goto am
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a7 + 1
aH:
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
aI:
	cO = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	J = r
	e = am
	f = cO
	goto aq
at:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+11065)
	a = m.M
	if c9 != 0 {
		goto R
	}
	bX = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bX != 0 {
		z = bX
		goto N
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto R
	}
	db = m.G1
	dc = m.G19
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+43629)
	a = m.M
R:
	z = 0
	goto N
as:
	bo = m.G1
	Fn11626(m, bo+68211, 1716, bo+2932)
	a = m.M
	Fn11627(m, D, b+100, b+108, b+104)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if y == 0 {
		s = i
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	if bp != 0 {
		goto aJ
	}
	cV = m.Env.PyObject_Call(m, d, y, int32(0))
	a = m.M
	g = cV
S:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto T
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto U
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	if g == 0 {
		s = i
		goto u
	}
	c2 = m.G9
	if g == c2 {
		goto V
	}
	c3 = m.G10
	if g == c3 {
		goto V
	}
	c4 = m.G5
	if g != c4 {
		goto aK
	}
V:
	c5 = m.G9
	an = base.B2i32(g == c5)
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto W
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	if an < 0 {
		s = i
		goto u
	}
	if an != 0 {
		goto aM
	}
	c7 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, c7, i, w, x)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	s = N
u:
	bx = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = J
	if O == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		t = c
		j = s
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		t = c
		j = s
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		t = c
		j = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = c
	j = s
	goto c
aM:
	if i == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if w == bG {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	if x == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = J
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if P == bN {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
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
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		k = c
		l = bU
		goto d
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	k = c
	l = bW
	goto d
aJ:
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+11065)
	a = m.M
	if cX != 0 {
		goto X
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		g = bq
		goto S
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto X
	}
	cZ = m.G1
	c0 = m.G19
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+43629)
	a = m.M
X:
	g = 0
	goto S
aK:
	c6 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	an = c6
	goto aL
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		k = c
		l = K
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		k = c
		l = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = K
	goto d
}
func Fn12364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aB, cE, N, aC, ak, aD, al, aE, cF, cG, am, aF, an, aG int32
	var O, cH, cI, cJ, cK, cL, aH, ao, ap, aI, cM, aJ, aK, aq, u, v int32
	var cN, cO, cP, cQ, aL, aM, cR, ar, cS, as, cT, C, aN, aO, cU, cV int32
	var cW, aP, h, cX, aQ, cY, aR, cZ, c0, l, aS, aT, c1, aU, c2, aV int32
	var c3, c4, o, aW, e, aX, aY, aZ, a0, at, c5, a1, a2, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, P, a3, dh, Q, au, a4, g, a5 int32
	var di, dj, dk, a6, p, a7, a8, a9, dl, av, dm, D, ba, bb, dn, do int32
	var dp, bc, i, dq, bd, dr, be, ds, dt, j, bf, bg, du, dv, aw, ax int32
	var bh, bi, bj, bk, bl, w, E, bm, d, bn, bo, bp, bq, br, R, bs int32
	var dw, bt, bu, F, dx, dy, bv, bw, bx, by, k, bz, G, S, T, U int32
	var V, dz, c, dA, bA, W, bB, bC, bD, bE, bF, bG, dB, dC, bH, dD int32
	var dE, dF, H, bI, bJ, bK, bL, bM, dG, dH, bN, f, bO, bP, dI, dJ int32
	var dK, dL, bQ, bR, bS, bT, bU, dM, dN, bV, dO, dP, I, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, q, r, b8, b9, X, Y, Z int32
	var aa, ca, cb, cc, ab, ay, cd, ce, cf, ac, ad, ae, cg, ch, az, ci int32
	var cj, ck, cl, cm, x, y, J, cn, aA, z, A, B, co, cp, s, t int32
	var cq, cr, n, af, cs, ct, ag, cu, cv, K, ah, dQ, dR, dS, ai, cw int32
	var cx, aj, cy, cz, cA, L int32
	var dT, cB, cC int64
	_, _, _, _ = cJ, dx, dH, dS
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	dT = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	if l3 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto r
	}
	aC = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto s
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 68916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 21920
	cH = m.G12
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+104287, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i:
	cA = m.G1
	Fn12266(m, cA+68886, 77, cA+2566)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 68916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 21920
	dQ = m.G12
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ah+104287, b+32)
	a = m.M
	goto c
aa:
	K = u + 2
	goto b
ab:
	K = u + 3
	goto b
f:
	aM = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[144])))
	as = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[145])))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cS, as, cT)
	a = m.M
	if C == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		h = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aN + 1
	h = C
t:
	cX = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[146])))
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if aR == 0 {
		goto ad
	}
	cZ = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	l = cZ
ae:
	if l == 0 {
		cc = h
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	c1 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[147])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aV == 0 {
		goto af
	}
	c3 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ar, aU)
	a = m.M
	o = c3
ag:
	if o == 0 {
		cf = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	e = Fn12291(m, l, b+84, -2147483647)
	a = m.M
	if e == aW {
		ab = o
		ay = l
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c5 = m.G27
	if at != c5 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1 <= 1073741823 {
		goto ai
	}
	g = e
j:
	a5 = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	dk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = Fn12360(m, b+80, dk+3, a6<<25>>31+int32(uint32(a6)>>2)&7)
	a = m.M
	if p == 0 {
		cc = g
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a9 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[144])))
	av = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[145])))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dl, av, dm)
	a = m.M
	if D == 0 {
		goto aj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		i = D
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
	i = D
B:
	dq = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[150])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if be == 0 {
		goto ak
	}
	ds = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	j = ds
al:
	if j != 0 {
		goto am
	}
	ac = p
	ad = i
	ae = 87
an:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		x = 0
		y = ac
		J = ae
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ch
	az = 0
	if ch == az {
		cj = az
		ck = ac
		cl = ad
		cm = ae
		goto C
	}
	x = az
	y = ac
	J = ae
g:
	cn = m.G1
	Fn12266(m, cn+68886, J, cn+2566)
	a = m.M
	aA = 0
	if y == aA {
		s = x
		t = aA
		goto k
	}
	z = x
	A = y
	B = aA
l:
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < co {
		s = z
		t = B
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cp
	if cp != 0 {
		s = z
		t = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
	t = B
k:
	if s == 0 {
		n = t
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cq {
		n = t
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	if cr != 0 {
		n = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		L = n
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		L = n
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		L = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	L = n
	goto e
D:
	aH = (2 - l2) & 3
	if aH == 0 {
		aq = l2
		goto ao
	}
	ao = l2
	ap = b + 56 + l2<<2
	aI = aH
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cM == 0 {
		K = ao
		goto b
	}
	aJ = ao + 1
	aK = aI + -1
	if aK != 0 {
		ao = aJ
		ap = ap + 4
		aI = aK
		goto ap
	}
	aq = aJ
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aq
	v = b + 56 + aq<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(v)))
	if cN == 0 {
		K = u
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cO != 0 {
		goto ar
	}
	K = u + 1
	goto b
X:
	cK = m.G1
	cL = Fn12352(m, l3, aC, b+80, b+56, l2, N, cK+68916)
	a = m.M
	if cL < 0 {
		goto c
	}
	goto D
r:
	if l2 != 2 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aF + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cF = m.G1
	cG = Fn12352(m, l3, aC, b+80, b+56, l2, N, cF+68916)
	a = m.M
	if cG < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
Y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto s
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cP == 0 {
		goto aa
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cQ == 0 {
		goto ab
	}
	aL = u + 4
	if aL != 2 {
		u = aL
		v = v + 16
		goto aq
	}
	goto f
C:
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	x = cj
	y = ck
	J = cm
	goto g
n:
	ci = m.G1
	Fn12266(m, ci+68886, 86, ci+2566)
	a = m.M
	n = 0
	goto h
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aw
	}
	cU = m.G16
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, aO, cV)
	a = m.M
	if cW == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aP = Fn12269(m, as)
	a = m.M
	if aP == 0 {
		goto n
	}
	h = aP
	goto t
ad:
	c0 = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	l = c0
	goto ae
w:
	ac = 0
	ad = cf
	ae = 86
	goto an
x:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto E
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	if ay == 0 {
		goto n
	}
	cf = ay
	goto w
u:
	ab = cc
	ay = 0
	goto x
af:
	c4 = m.Env.PyObject_GetAttr(m, ar, aU)
	a = m.M
	o = c4
	goto ag
F:
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		x = X
		y = Y
		J = aa
		goto g
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		x = X
		y = Y
		J = aa
		goto g
	}
	cj = X
	ck = Y
	cl = Z
	cm = aa
	goto C
G:
	if 1073741823 < au {
		g = Q
		goto j
	}
	a4 = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		g = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = Q
	goto j
ah:
	c6 = m.G28
	if at != c6 {
		goto ax
	}
	c7 = m.G28
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = c9
H:
	if P != 0 {
		goto ay
	}
	a3 = 0
	X = a3
	Y = a3
	Z = e
	aa = 86
	goto F
ai:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	Q = e
	au = a2
	goto G
ax:
	da = m.G29
	if at == da {
		db = m.G29
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dd
		goto H
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[151])))
	dg = m.Env.PyObject_Format(m, e, df)
	a = m.M
	P = dg
	goto H
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P
	au = dh
	goto G
I:
	z = b9
	A = p
	B = 0
	goto l
a:
	b8 = m.G1
	Fn12266(m, b8+68886, r, b8+2566)
	a = m.M
	b9 = q
	goto I
o:
	q = 0
	r = 87
	goto a
aj:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto az
	}
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bb, do)
	a = m.M
	if dp == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bc = Fn12269(m, av)
	a = m.M
	if bc == 0 {
		goto o
	}
	i = bc
	goto B
ak:
	dt = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	j = dt
	goto al
am:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G21
	if du == dv {
		goto aA
	}
	bl = b + 72
	w = 0
	E = j
	bm = -2147483646
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	d = Fn12291(m, E, bl, bm)
	a = m.M
	if w == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	if d == 0 {
		goto o
	}
	br = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[153])))
	if bs < 1 {
		goto L
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if dw != 16 {
		goto L
	}
	bt = m.G1
	bu = bs + -1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[153]))) = bu
	F = *(*int32)(unsafe.Add(a, uint32(bt+983252+bu<<2)+608))
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cB
	*(*int64)(unsafe.Add(a, uint32(F))) = cB
	dx = m.Env.PyObject_Init(m, F, R)
	a = m.M
	m.Env.PyObject_GC_Track(m, F)
	a = m.M
	k = F
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aD:
	G = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	T = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	U = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	V = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	dz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[158])))
	c = m.Env.X_PyObject_GC_New(m, dz)
	a = m.M
	if c == 0 {
		H = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	dA = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dA + 6884
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA + 1
aE:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = W
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(W)
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cC
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	if T == W {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bB + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	if U == 0 {
		goto N
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bC + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = U
	if S == 0 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bD + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = S
	if V == 0 {
		goto P
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(dC)
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	if dB == bH {
		goto aF
	}
	dD = m.G1
	dE = m.G22
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	m.Env.PyErr_SetString(m, dF, dD+46668)
	a = m.M
aG:
	X = d
	Y = p
	Z = c
	aa = 88
	goto F
aA:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bh {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bh + 1
aH:
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	bl = b + 68
	w = ax
	E = aw
	bm = 3
	goto aB
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	b7 = m.G1
	Fn12266(m, b7+68886, 88, b7+2566)
	a = m.M
	b9 = d
	goto I
aK:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		z = d
		A = p
		B = b2
		goto l
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	z = d
	A = p
	B = b4
	goto l
T:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	q = d
	r = b0
	goto a
aF:
	dG = m.G5
	dH = Fn12282(m, c, dG, b+68)
	a = m.M
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(bN)
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == bN {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	dI = m.G9
	if f == dI {
		goto V
	}
	dJ = m.G10
	if f == dJ {
		goto V
	}
	dK = m.G5
	if f != dK {
		goto aL
	}
V:
	dL = m.G9
	bR = base.B2i32(f == dL)
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto W
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	if bR == 0 {
		goto aK
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	bV = 89
	dO = m.G22
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	I = Fn12291(m, dP, b+72, -2147483647)
	a = m.M
	if I == bU {
		q = d
		r = bV
		goto a
	}
	bW = 0
	Fn12300(m, I, bW, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bX {
		q = d
		r = bV
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bY
	bZ = 89
	if bY != 0 {
		q = d
		r = bZ
		goto a
	}
	b0 = bZ
	b1 = I
	goto T
q:
	bI = 88
	bJ = m.G1
	Fn12266(m, bJ+26052, bI, bJ+2566)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bK {
		q = d
		r = bI
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bL
	bM = 88
	if bL == 0 {
		b0 = bM
		b1 = H
		goto T
	}
	q = d
	r = bM
	goto a
L:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+152))
	bv = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if bv != 0 {
		k = bv
		goto aC
	}
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		H = bw
		goto q
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	H = by
	goto q
aL:
	bQ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bQ < 0 {
		goto aJ
	}
	bR = bQ
	goto aM
}
