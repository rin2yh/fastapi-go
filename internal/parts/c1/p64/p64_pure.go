//go:build !arm64 && !amd64

package p64

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p63"
	"unsafe"
)

func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aJ, c5, S, aK, ah, aL, ai, aM, c6, c7, aj, aN, ak, aO int32
	var T, c8, c9, da, db, dc, aP, al, am, aQ, dd, aR, aS, an, t, u int32
	var de, df, dg, dh, aT, di, aU, c, ao, dj, aV, dk, dl, k, aW, dm int32
	var aX, dn, aY, do, dp, d, aZ, a0, a1, dq, ap, dr, A, a2, a3, ds int32
	var dt, du, a4, f, a5, dv, aq, dw, B, a6, a7, dx, dy, dz, a8, v int32
	var dA, dB, ar, as, a9, ba, bb, bc, C, bd, w, be, bf, g, bg, bh int32
	var bi, bj, bk, bl, dC, dD, dE, dF, bm, bn, bo, bp, bq, U, dG, dH int32
	var V, br, bs, bt, bu, bv, dI, at, dJ, D, bw, bx, dK, dL, dM, by int32
	var bz, dN, au, dO, E, bA, bB, dP, dQ, dR, bC, h, bD, dS, av, dT int32
	var F, bE, bF, dU, dV, dW, bG, x, dX, dY, aw, ax, bH, bI, bJ, bK int32
	var G, bL, y, bM, bN, i, bO, bP, bQ, bR, bS, bT, dZ, d0, d1, d2 int32
	var bU, bV, bW, bX, bY, d3, d4, W, bZ, b0, b1, b2, b3, d5, ay, d6 int32
	var H, b4, b5, d7, d8, d9, b6, j, ea, eb, X, I, b7, b8, b9, ca int32
	var ec, cb, az, ed, cc, J, cd, p, K, ce, cf, Y, cg, ch, ci, cj int32
	var ck, cl, cm, cn, L, aA, aB, co, cp, l, ee, ef, aC, aD, cq, cr int32
	var cs, ct, q, cu, cv, z, eg, r, cw, Z, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aE, cI, aF, aG, aH, cJ, aa, cK, cL, cM, N int32
	var O, P, cN, cO, ab, s, cP, cQ, cR, aI, e, cS, n, cT, cU, o int32
	var ac, cV, cW, ad, cX, cY, Q, ae, eh, ei, ej, af, cZ, c0, ag, c1 int32
	var c2, c3, R int32
	var ek int64
	_, _ = da, ej
	c4 = m.G0
	b = c4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ek = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
	if l3 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto u
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto v
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 62872
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+94797, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	c3 = m.G1
	Fn969(m, c3+62853, 525, c3+4316)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 62872
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 24961
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+94797, b+32)
	a = m.M
	goto e
aj:
	Q = t + 2
	goto d
ak:
	Q = t + 3
	goto d
h:
	di = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aV == 0 {
		goto al
	}
	dk = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ao, aU)
	a = m.M
	k = dk
am:
	if k != 0 {
		goto an
	}
	aW = m.G1
	Fn969(m, aW+62853, 528, aW+4316)
	a = m.M
	o = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		R = o
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		R = o
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		R = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	R = o
	goto g
w:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto ao
	}
	al = l2
	am = b + 56 + l2<<2
	aQ = aP
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		Q = al
		goto d
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto ap
	}
	an = aR
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 56 + an<<2
aq:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if de == 0 {
		Q = t
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if df != 0 {
		goto ar
	}
	Q = t + 1
	goto d
ag:
	db = m.G1
	dc = Fn1066(m, l3, aK, b+64, b+56, l2, S, db+62872)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto w
u:
	if l2 != 2 {
		goto ai
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	c6 = m.G1
	c7 = Fn1066(m, l3, aK, b+64, b+56, l2, S, c6+62872)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto v
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if dg == 0 {
		goto aj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dh == 0 {
		goto ak
	}
	aT = t + 4
	if aT != 2 {
		t = aT
		u = u + 16
		goto aq
	}
	goto h
al:
	dl = m.Env.PyObject_GetAttr(m, ao, aU)
	a = m.M
	k = dl
	goto am
an:
	dm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[3])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aY == 0 {
		goto aw
	}
	do = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = do
ax:
	if d != 0 {
		goto ay
	}
	L = k
	aA = 528
	aB = 0
x:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	aF = aB
	aG = aA
	aH = 0
az:
	if aF == 0 {
		ab = aG
		s = aH
		goto l
	}
	N = aF
	O = aG
	P = aH
z:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		ab = O
		s = P
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		ab = O
		s = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ab = O
	s = P
l:
	if s == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cR = m.G1
	Fn969(m, cR+62853, ab, cR+4316)
	a = m.M
	aI = 0
	if d == aI {
		o = aI
		goto i
	}
	n = aI
c:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		o = n
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = n
	goto i
aw:
	dp = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = dp
	goto ax
a:
	cS = m.G1
	Fn969(m, cS+62853, e, cS+4316)
	a = m.M
	n = 0
	goto c
n:
	e = 529
	goto a
A:
	N = f
	O = 529
	P = 0
	goto z
B:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	cM = m.G1
	Fn969(m, cM+62853, cJ, cM+4316)
	a = m.M
	n = 0
	goto c
b:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	n = c
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto b
p:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ef = m.G21
	if ee == ef {
		goto aA
	}
	q = 0
	cu = b + 68
	cv = -2147483647
	z = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	eg = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[4])))
	if r == 0 {
		cE = q
		cF = z
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
aD:
	Z = m.Env.PyObject_Vectorcall(m, z, cu, cv, r)
	a = m.M
	if q == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if Z != 0 {
		goto aE
	}
	cD = 0
	cE = cD
	cF = cD
aC:
	aF = cE
	aG = 533
	aH = cF
	goto az
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a1 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ap, dr)
	a = m.M
	if A == 0 {
		goto aF
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		f = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	f = A
G:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	aq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aq, dw)
	a = m.M
	if B == 0 {
		goto aG
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		v = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
	v = B
H:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G21
	if dA == dB {
		goto aH
	}
	C = f
	bd = b + 68
	w = 0
	be = -2147483646
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bf = 0
	g = Fn965(m, C, bd, be, bf)
	a = m.M
	if w == bf {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if g == 0 {
		goto n
	}
	dC = m.G12
	if g == dC {
		goto K
	}
	dD = m.G11
	if g == dD {
		goto K
	}
	dE = m.G5
	if g != dE {
		goto aJ
	}
K:
	dF = m.G12
	bn = base.B2i32(g == dF)
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bn == 0 {
		goto aL
	}
	bq = m.Env.PySequence_Contains(m, c, d)
	a = m.M
	if 0 <= bq {
		goto aM
	}
	e = 530
	goto a
aF:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aN
	}
	ds = m.G15
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a3, dt)
	a = m.M
	if du == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	a4 = Fn972(m, ap)
	a = m.M
	if a4 == 0 {
		goto n
	}
	f = a4
	goto G
aG:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aO
	}
	dx = m.G15
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a8 = Fn972(m, aq)
	a = m.M
	if a8 == 0 {
		goto A
	}
	v = a8
	goto H
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a9 + 1
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aQ:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	C = ar
	bd = b + 64
	w = as
	be = 3
	goto aI
aJ:
	bm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto aK
	}
	cJ = 529
	aa = g
	goto B
aL:
	bz = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[6])))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dN, au, dO)
	a = m.M
	if E == 0 {
		goto aR
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		h = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bA + 1
	h = E
N:
	bD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	av = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[8])))
	dT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dS, av, dT)
	a = m.M
	if F == 0 {
		goto aS
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		x = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
	x = F
O:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = m.G21
	if dX == dY {
		goto aT
	}
	G = h
	bL = b + 68
	y = 0
	bM = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	bN = 0
	i = Fn965(m, G, bL, bM, bN)
	a = m.M
	if y == bN {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if i != 0 {
		goto aV
	}
	e = 534
	goto a
aM:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq != 1 {
		goto aW
	}
	if 1073741823 < U {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	n = c
	goto c
aW:
	if 1073741823 < U {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if V == 0 {
		e = 532
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	bv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[5])))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[10])))
	dJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dI, at, dJ)
	a = m.M
	if D == 0 {
		goto aY
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		l = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	l = D
	goto p
aY:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	dK = m.G15
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bx, dL)
	a = m.M
	if dM != 0 {
		goto aZ
	}
	e = 533
	goto a
T:
	by = Fn972(m, at)
	a = m.M
	if by != 0 {
		l = by
		goto p
	}
	e = 533
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aR:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto U
	}
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bB, dQ)
	a = m.M
	if dR != 0 {
		goto a0
	}
	e = 534
	goto a
U:
	bC = Fn972(m, au)
	a = m.M
	if bC != 0 {
		h = bC
		goto N
	}
	e = 534
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
V:
	L = h
	aA = 534
	aB = 0
	goto x
aS:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto a1
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bF, dV)
	a = m.M
	if dW == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bG = Fn972(m, av)
	a = m.M
	if bG == 0 {
		goto V
	}
	x = bG
	goto O
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
a2:
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	G = aw
	bL = b + 64
	y = ax
	bM = 3
	goto aU
aV:
	dZ = m.G12
	if i == dZ {
		goto X
	}
	d0 = m.G11
	if i == d0 {
		goto X
	}
	d1 = m.G5
	if i != d1 {
		goto a4
	}
X:
	d2 = m.G12
	bV = base.B2i32(i == d2)
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if bV == 0 {
		goto a6
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if W != 0 {
		goto a8
	}
	e = 535
	goto a
a4:
	bU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto a5
	}
	cJ = 534
	aa = i
	goto B
a6:
	b3 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[5])))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d5, ay, d6)
	a = m.M
	if H == 0 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		j = H
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b4 + 1
	j = H
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eb = m.G21
	if ea != eb {
		goto ba
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ab
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ec = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[4])))
	if cb == 0 {
		goto bd
	}
	J = I
	cd = b + 64
	p = cb
	K = X
	ce = 2
be:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bf:
	Y = m.Env.PyObject_Vectorcall(m, K, cd, ce, p)
	a = m.M
	if J == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if Y != 0 {
		goto bg
	}
	e = 537
	goto a
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 == 0 {
		aE = W
		goto o
	}
	goto b
a9:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ae
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b5, d8)
	a = m.M
	if d9 != 0 {
		goto bh
	}
	e = 537
	goto a
ae:
	b6 = Fn972(m, ay)
	a = m.M
	if b6 != 0 {
		j = b6
		goto aa
	}
	e = 537
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bi:
	N = j
	O = 537
	P = 0
	goto z
bd:
	L = I
	aA = 537
	aB = X
	goto x
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ed = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[4])))
	if cc == az {
		goto bi
	}
	J = az
	cd = b + 68
	p = cc
	K = j
	ce = -2147483647
	goto be
bg:
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto b
	}
	aE = Y
	goto o
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bj:
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	q = aD
	cu = b + 64
	cv = 2
	z = aC
	goto aB
aE:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cH
	if cH != 0 {
		goto b
	}
	aE = Z
	goto o
}
func Fn1332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, e, A, ag, B, j, C, D, E, F, ah, ai, G, H, aj int32
	var o, I, J, ak, f, b, al, d, am, an, ao, h, p, q, K, L int32
	var r, s, N, t, ap, u, O, aq, P, v, Q, w, x, R, S, y int32
	var T, ar, c, k, as, at, U, l, i, V, W, X, au, Y, av, n int32
	var Z, aa, z, aw, ab, ax, ay, az, ac, ad, aA, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	Fn1334(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
l:
	ag = Fn1349(m, e)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ag != 0 {
		goto m
	}
k:
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetNone(m, ai)
	a = m.M
m:
	G = 0
	H = 1
	aj = Fn1337(m, l0, G, l1, H)
	a = m.M
	switch aj + H {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = av
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	z = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ab == aw {
		goto q
	}
	ac = 10302
r:
	if ab == ax {
		goto s
	}
	ad = ac
t:
	m.Env.PyErr_SetString(m, az, z+ad)
	a = m.M
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	goto j
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = m.G5
	if X != au {
		n = X
		goto p
	}
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Y)
	return Y
n:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if J == I {
		g = G
		goto b
	}
	ak = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ak)))
	b = *(*int32)(unsafe.Add(a, uint32(J)+4))
	al = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	if b == d {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if -1 < an {
		goto h
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if ao&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if K != f {
		q = K
		goto w
	}
	c = h
a:
	k = c
e:
	U = k
y:
	if U == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		g = i
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	as = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if as != 0 {
		goto d
	}
	at = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	U = at
	goto y
u:
	P = 1
	if b == d {
		c = P
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= Q {
		goto A
	}
	k = 0
	goto e
x:
	ap = m.G18
	if f == ap {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto B
	}
	c = h
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= L) {
		k = 0
		goto e
	}
	r = p + 16
	s = L + -1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(N == f) | base.B2i32(N == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	aq = m.G18
	k = base.B2i32(d == aq)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if T != d {
		y = T
		goto E
	}
	c = P
	goto a
A:
	w = v + 16
	x = Q + -1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	S = base.B2i32(R == d)
	if R == d {
		c = S
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = S
	goto a
F:
	ar = m.G18
	c = base.B2i32(d == ar)
	goto a
q:
	ac = 10296
	goto r
s:
	ad = 10334
	goto t
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aW, b, aX, aY, c, R, aZ, d, a0, a1, a2, a3, S, a4, T, C int32
	var U, D, E, V, W, F, X, a5, l, Y, G, H, Z, a6, aa, I int32
	var g, a7, a8, a9, t, J, ab, K, ac, ba, ad, L, ae, bb, af, n int32
	var N, bc, u, bd, ag, ah, ai, v, aj, ak, be, al, bf, am, bg, bh int32
	var bi, an, bj, bk, bl, e, ao, ap, bm, aq, bn, ar, bo, bp, bq, as int32
	var br, bs, bt, bu, at, bv, f, au, av, h, aw, ax, bw, O, w, ay int32
	var az, bx, by, o, aA, bz, aB, aC, bA, i, bB, bC, bD, aD, aE, aF int32
	var bE, aG, bF, bG, bH, bI, bJ, x, bK, P, aH, aI, bL, bM, bN, bO int32
	var y, aJ, aK, bP, bQ, bR, bS, aL, aM, bT, Q, j, p, aN, aO, aP int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, q, r, z, b2, A, aQ, aR, B int32
	var b3, k, b4, b5, b6, aS, aT, aU, aV, s int32
	_, _, _, _ = bl, by, bY, b2
	aW = m.G0
	b = aW - 64
	m.G0 = b
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aY)
	if aX == 0 {
		goto D
	}
	Fn1334(m, l0)
	a = m.M
b:
	s = 0
f:
	m.G0 = b + 64
	return s
D:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
E:
	aZ = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		u = 1
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto r
	}
	T = 1
	if l1 == d {
		l = T
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if C == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 <= U {
		goto G
	}
	Y = 0
H:
	u = Y
i:
	if l5 == 0 {
		goto s
	}
	if u == 0 {
		goto s
	}
	bd = Fn1349(m, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == ai {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if 0 <= bd {
		goto h
	}
a:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	b3 = Fn1337(m, l0, B, b+32, B)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch b3 {
	case 0:
		goto I
	case 1:
		s = k
		goto f
	default:
		goto b
	}
u:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto b
h:
	bE = m.G5
	if l3 == bE {
		x = 0
		goto l
	}
	aG = 0
	if l3 == aG {
		x = aG
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bG = m.G27
	if bF == bG {
		x = l3
		goto l
	}
	bH = m.G1
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	m.Env.PyErr_SetString(m, bJ, bH+56043)
	a = m.M
	goto a
j:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	u = bc
	goto i
r:
	if S&67108864 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= G {
		goto J
	}
	N = 0
v:
	u = N
	goto i
c:
	Y = l
	goto H
F:
	F = l1
K:
	if F == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if X != d {
		F = X
		goto K
	}
	l = T
	goto c
G:
	D = C + 16
	E = U + -1
M:
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	W = base.B2i32(V == d)
	if V == d {
		l = W
		goto c
	}
	if E != 0 {
		D = D + 4
		E = E + -1
		goto M
	}
	l = W
	goto c
L:
	a5 = m.G18
	l = base.B2i32(d == a5)
	goto c
J:
	H = d + 16
	Z = G
N:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if l1 == a6 {
		goto O
	}
	aa = Z + -1
	if aa != 0 {
		H = H + 4
		Z = aa
		goto N
	}
	I = 0
P:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+I<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a9&64 == 0 {
		goto d
	}
	t = 1
	if l1 == g {
		n = t
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if J == 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ab < 1 {
		goto d
	}
	K = J + 16
	ac = ab
R:
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if ba == g {
		n = t
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	K = K + 4
	ac = ad
	goto R
O:
	N = 1
	goto v
e:
	N = n
	goto v
S:
	n = 0
	goto e
d:
	af = I + 1
	if af != G {
		I = af
		goto P
	}
	goto S
Q:
	L = l1
T:
	if L == 0 {
		goto U
	}
	ae = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if ae != g {
		L = ae
		goto T
	}
	n = t
	goto e
U:
	bb = m.G18
	if g == bb {
		n = t
		goto e
	}
	goto d
s:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[13])))
	if al != bf {
		goto V
	}
	am = Fn1343(m, c, l1, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	h = am
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if h == 0 {
		goto W
	}
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bw)
	s = h
	goto f
X:
	Fn1338(m, l0)
	a = m.M
	goto h
V:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[14])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn1343(m, bi, l1, l2, l3, l4, l5)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		h = an
		goto g
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[15])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e != 0 {
		goto Y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto X
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	s = aq
	goto f
Y:
	if l4 == 0 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+64))
	if ar != 0 {
		goto aa
	}
	bo = m.Env.PyObject_Call(m, e, l4, int32(0))
	a = m.M
	f = bo
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		h = f
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		h = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
	goto g
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto ab
	}
	at = 1
ac:
	bv = Fn1313(m, e, b+32|4, at+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	f = bv
	goto m
aa:
	bp = m.G1
	bq = m.Env.Py_EnterRecursiveCall(m, bp+12646)
	a = m.M
	if bq != 0 {
		goto y
	}
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, e, l4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if as != 0 {
		f = as
		goto m
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br != 0 {
		goto y
	}
	bs = m.G1
	bt = m.G14
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+45831)
	a = m.M
y:
	f = 0
	goto m
ab:
	at = 2
	goto ac
W:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	by = Fn1350(m, bx, b+32)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aA = 0
	bz = Fn1337(m, l0, o, b+60, aA)
	a = m.M
	if o == aA {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bA)
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch bz {
	case 0:
	case 1:
		s = i
		goto f
	default:
		goto b
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[12])))
	aD = 0
	Fn1341(m, i, base.B2i32(bC == bD), aD)
	a = m.M
	if i == aD {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF == 0 {
		aV = i
		goto u
	}
	goto b
l:
	bK = m.G5
	if l2 == bK {
		goto ad
	}
	P = l2
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if aI&1073741824 == 0 {
		goto af
	}
	if P != 0 {
		goto ag
	}
	q = l1
	r = 0
	z = aH
p:
	m.Env.PyErr_SetObject(m, z, q)
	a = m.M
	if x == 0 {
		goto ah
	}
	b2 = m.Env.PyException_SetTraceback(m, q, x)
	a = m.M
ah:
	if r == 0 {
		goto a
	}
	A = r
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
ad:
	P = 0
	goto ae
af:
	if -1 < aI {
		goto z
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bO&64 == 0 {
		goto z
	}
	if P == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if aJ&1073741824 == 0 {
		aL = aJ
		goto A
	}
	aK = 0
	if y != l1 {
		goto ak
	}
	q = l2
	r = aK
	z = l1
	goto p
ag:
	bL = m.G1
	bM = m.G10
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+52588)
	a = m.M
	goto a
z:
	bZ = m.G1
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+41824)
	a = m.M
	goto a
q:
	p = m.Env.PyObject_Call(m, l1, j, int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if p == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if bU&64 == 0 {
		goto al
	}
	q = p
	r = p
	z = l1
	goto p
C:
	if Q == 0 {
		goto a
	}
	j = Q
	goto q
A:
	if aL&67108864 == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aM {
		j = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aM + 1
	j = l2
	goto q
an:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	aL = bS
	goto A
aj:
	bQ = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	Q = bQ
	goto C
ak:
	bP = m.Env.PyObject_IsSubclass(m, y, l1)
	a = m.M
	switch bP + 1 {
	case 0:
		goto a
	case 1:
		goto an
	default:
		q = l2
		r = aK
		z = y
		goto p
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bT = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	Q = bT
	goto C
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	bV = m.G1
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, bV+84572, b)
	a = m.M
	A = p
	goto ai
I:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[12])))
	aS = 0
	Fn1341(m, k, base.B2i32(b5 == b6), aS)
	a = m.M
	if k == aS {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto b
	}
	aV = k
	goto u
}
func Fn1349(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, h, A, B, C, D, E, e, F, i, j, o, p, G int32
	var H, I, J, K, L, N, O, P, f, k, Q, q, l, r, s, c int32
	var d, t, u, n, v, g, w, x int32
	_ = P
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	z = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[13])))
	if h != A {
		goto e
	}
	B = Fn1332(m, l0, b+4)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = B
	d = C
a:
	t = -1
	if c == t {
		goto f
	}
	u = 0
g:
	v = u
	g = d
h:
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	m.G0 = b + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	v = 0
	g = n
	goto h
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	if h != E {
		goto i
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = Fn1332(m, F, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == e {
		c = i
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		c = i
		d = e
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		c = i
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = i
	d = e
	goto a
i:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	if h == H {
		I = Fn1352(m, l0, b)
		a = m.M
		n = I
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	if h == K {
		L = Fn1353(m, l0, b)
		a = m.M
		n = L
		goto c
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	P = m.Env.PyObject_GetOptionalAttr(m, l0, O, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	k = 0
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == k {
		c = k
		d = k
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	q = 0
	c = q
	d = q
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1313(m, f, b+8|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if l != 0 {
		c = 0
		d = l
		goto a
	}
	c = -1
	d = 0
	goto a
f:
	u = t
	goto g
}
func Fn1352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G26
	k = Fn1357(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G25
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G26
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G52
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+10334)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, ap, k, aq, b, f, ar, e, as, at, au, h, o, p, L int32
	var N, q, r, O, s, av, t, P, aw, Q, u, R, v, w, S, T int32
	var x, U, ax, c, l, ay, az, V, aA, d, aB, aC, aD, aE, W, aF int32
	var X, y, Y, z, A, Z, aa, B, ab, aG, i, ac, C, D, ad, aH int32
	var ae, E, g, aI, aJ, aK, n, F, af, G, ag, aL, ah, H, ai, aM int32
	var aj, j, I, aN, J, ak, aO, al, am, aP, aQ, aR, K int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = m.G5
	if an == 2 {
		K = ao
		goto f
	}
	ap = m.G26
	k = Fn1358(m, l0, ap, 1)
	a = m.M
	if k != 0 {
		goto n
	}
	aq = m.G25
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = m.G26
	if b == f {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if -1 < at {
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if au&64 == 0 {
		goto i
	}
	if f == 0 {
		goto o
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == e {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto p
	}
	p = b
q:
	if p == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if L != f {
		p = L
		goto q
	}
	c = h
a:
	l = c
g:
	V = l
s:
	if V != 0 {
		goto c
	}
	aA = m.G52
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	if b == d {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+84))
	if -1 < aC {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aD&64 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < W {
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aF&64 == 0 {
		goto j
	}
	X = 1
	if b == d {
		i = X
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= Y {
		goto u
	}
	ac = 0
v:
	J = ac
k:
	ak = 0
	if J == ak {
		K = ak
		goto f
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aO = m.G5
	return aO
f:
	return K
n:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+10334)
	a = m.M
	K = 0
	goto f
i:
	ay = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if ay != 0 {
		goto c
	}
	az = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	V = az
	goto s
o:
	Q = 1
	if b == e {
		c = Q
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= R {
		goto x
	}
	l = 0
	goto g
r:
	av = m.G18
	if f == av {
		c = h
		goto a
	}
	t = b
y:
	if t == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if P != e {
		t = P
		goto y
	}
	c = h
	goto a
p:
	N = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= N) {
		l = 0
		goto g
	}
	q = o + 16
	r = N + -1
A:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(O == f) | base.B2i32(O == e)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto A
	}
	c = s
	goto a
z:
	aw = m.G18
	l = base.B2i32(e == aw)
	goto g
w:
	x = b
B:
	if x == 0 {
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if U != e {
		x = U
		goto B
	}
	c = Q
	goto a
x:
	v = u + 16
	w = R + -1
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	T = base.B2i32(S == e)
	if S == e {
		c = T
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto D
	}
	c = T
	goto a
C:
	ax = m.G18
	c = base.B2i32(e == ax)
	goto a
h:
	aN = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	J = aN
	goto k
j:
	if W&67108864 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= C {
		goto E
	}
	I = 0
m:
	J = I
	goto k
d:
	ac = i
	goto v
t:
	B = b
F:
	if B == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)+128))
	if ab != d {
		B = ab
		goto F
	}
	i = X
	goto d
u:
	z = y + 16
	A = Y + -1
H:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aa = base.B2i32(Z == d)
	if Z == d {
		i = aa
		goto d
	}
	if A != 0 {
		z = z + 4
		A = A + -1
		goto H
	}
	i = aa
	goto d
G:
	aG = m.G18
	i = base.B2i32(d == aG)
	goto d
E:
	D = d + 16
	ad = C
I:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if b == aH {
		goto J
	}
	ae = ad + -1
	if ae != 0 {
		D = D + 4
		ad = ae
		goto I
	}
	E = 0
K:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < aJ {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aK&64 == 0 {
		goto b
	}
	n = 1
	if b == g {
		j = n
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F == 0 {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if af < 1 {
		goto b
	}
	G = F + 16
	ag = af
M:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == g {
		j = n
		goto e
	}
	ah = ag + -1
	if ah == 0 {
		goto b
	}
	G = G + 4
	ag = ah
	goto M
J:
	I = 1
	goto m
e:
	I = j
	goto m
N:
	j = 0
	goto e
b:
	aj = E + 1
	if aj != C {
		E = aj
		goto K
	}
	goto N
L:
	H = b
O:
	if H == 0 {
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(H)+128))
	if ai != g {
		H = ai
		goto O
	}
	j = n
	goto e
P:
	aM = m.G18
	if g == aM {
		j = n
		goto e
	}
	goto b
	goto b
}
func Fn1357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, q, r, s, t, c, u, e, v, w, x, f, g, d int32
	var y, h, z, i, j, A, B, C, D, E, k, F, l, n int32
	_ = x
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	default:
	case 2:
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = q
f:
	d = 0
	switch l2 + -1 {
	case 0:
		i = d
		j = d
		goto a
	case 1:
		h = d
		goto b
	case 2:
		goto g
	default:
	}
	C = m.G1
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	m.Env.PyErr_SetString(m, E, C+14408)
	a = m.M
	k = 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn1359(m, F, k, 0)
	a = m.M
	if l != 0 {
		n = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
c:
	n = 0
i:
	m.G0 = b + 16
	return n
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+70)))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6926
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, e+50497, b)
	a = m.M
	goto c
e:
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+94969)
	a = m.M
	goto c
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	g = c
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = Fn1343(m, g, A, i, j, 0, 1)
	a = m.M
	k = B
	goto h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = z
	j = h
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = y
	goto b
}
func Fn1358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, i, Z, aa, ab, ac, ad, l, ae, af, y, z, ag, ah, ai, A int32
	var B, n, aj, C, ak, D, E, al, f, am, an, ao, ap, aq, ar, as int32
	var F, at, G, au, H, av, I, J, aw, K, L, ax, ay, az, N, aA int32
	var j, b, aB, g, aC, d, aD, aE, aF, h, o, p, O, P, q, r int32
	var Q, s, aG, t, R, aH, S, u, T, v, w, U, V, x, W, aI int32
	var c, k, aJ, aK, X, aL, aM, e int32
	_ = ai
	Y = m.G0
	i = Y - 16
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch Z {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = aa
m:
	n = 0
	switch l2 + -1 {
	case 0:
		D = n
		E = n
		goto e
	case 1:
		C = n
		goto f
	case 2:
		goto n
	default:
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+14408)
	a = m.M
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if at == F {
		goto g
	}
	G = F
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn1359(m, au, G, 0)
	a = m.M
	if H != 0 {
		e = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+70)) = uint8(I)
	e = I
b:
	m.G0 = i + 16
	return e
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+70)))
	if ae == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = m.G1
	if af != 0 {
		goto q
	}
	z = 54238
r:
	*(*int32)(unsafe.Add(a, uint32(i))) = y + z
	ag = m.G6
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, y+50497, i)
	a = m.M
	e = 0
	goto b
l:
	ab = m.G1
	ac = m.G6
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.Env.PyErr_SetString(m, ad, ab+94922)
	a = m.M
	e = 0
	goto b
p:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+70)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	B = l
	goto m
q:
	z = 5770
	goto r
h:
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	if b == 0 {
		e = j
		goto b
	}
	aB = m.G52
	g = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = m.G26
	if b == g {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == d {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aF&64 == 0 {
		goto i
	}
	if g == 0 {
		goto s
	}
	h = 1
	if b == g {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != 0 {
		goto t
	}
	p = b
u:
	if p == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if O != g {
		p = O
		goto u
	}
	c = h
a:
	k = c
d:
	X = k
w:
	if X == 0 {
		e = j
		goto b
	}
c:
	m.Env.PyErr_Clear(m)
	a = m.M
	aL = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetNone(m, aM)
	a = m.M
	e = j
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	N = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA)+70)) = uint8(N)
	j = N
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	J = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw)+70)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ax = m.G1
	ay = m.G6
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.Env.PyErr_SetString(m, az, ax+10296)
	a = m.M
	e = J
	goto b
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn1343(m, B, al, D, E, 0, 1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am != 0 {
		G = f
		goto o
	}
	if f == 0 {
		goto g
	}
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	if ao == ap {
		goto x
	}
	j = f
	goto h
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = ak
	E = C
	goto e
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = aj
	goto f
i:
	aJ = m.Env.PyErr_GivenExceptionMatches(m, b, g)
	a = m.M
	if aJ != 0 {
		goto c
	}
	aK = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	X = aK
	goto w
s:
	S = 1
	if b == d {
		c = S
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= T {
		goto z
	}
	k = 0
	goto d
v:
	aG = m.G18
	if g == aG {
		c = h
		goto a
	}
	t = b
A:
	if t == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if R != d {
		t = R
		goto A
	}
	c = h
	goto a
t:
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(1 <= P) {
		k = 0
		goto d
	}
	q = o + 16
	r = P + -1
C:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	s = base.B2i32(Q == g) | base.B2i32(Q == d)
	if s != 0 {
		c = s
		goto a
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	c = s
	goto a
B:
	aH = m.G18
	k = base.B2i32(d == aH)
	goto d
y:
	x = b
D:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if W != d {
		x = W
		goto D
	}
	c = S
	goto a
z:
	v = u + 16
	w = T + -1
F:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	V = base.B2i32(U == d)
	if U == d {
		c = V
		goto a
	}
	if w != 0 {
		v = v + 4
		w = w + -1
		goto F
	}
	c = V
	goto a
E:
	aI = m.G18
	c = base.B2i32(d == aI)
	goto a
}
func Fn2148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dk, b, aF, dl, aG, aY, dm, dn, d, c, aZ, aH, am, a0, do, dp int32
	var dq, dr, ds, a1, a2, aI, dt, du, dv, dw, a3, a4, dx, dy, dz, a5 int32
	var dA, a6, dB, dC, g, a7, dD, aJ, dE, V, a8, a9, dF, dG, dH, ba int32
	var n, dI, bb, dJ, bc, dK, dL, o, an, bd, be, bf, dM, aK, dN, W int32
	var bg, bh, dO, dP, dQ, bi, ao, dR, dS, dT, p, dU, bj, dV, bk, dW int32
	var dX, A, bl, bm, bn, dY, ap, bo, bp, bq, br, bs, bt, aq, bu, dZ int32
	var aL, d0, X, bv, bw, bx, d1, d2, d3, aM, d4, aN, Y, by, d5, bz int32
	var d6, bA, d7, d8, h, bB, bC, bD, d9, ea, k, bE, aO, bF, bG, bH int32
	var eb, ec, ed, ee, bI, bJ, bK, bL, bM, ef, bN, eg, aP, eh, Z, bO int32
	var bP, ei, ej, ek, bQ, el, aQ, em, aa, bR, bS, en, eo, ep, bT, l int32
	var eq, bU, er, bV, es, et, B, bW, eu, ev, aR, aS, bX, bY, bZ, b0 int32
	var ab, b1, C, b2, b3, i, b4, b5, b6, b7, b8, b9, ca, cb, ew, cc int32
	var ex, cd, ey, ez, q, eA, ce, eB, cf, eC, eD, j, cg, ch, eE, eF int32
	var eG, eH, ci, cj, ck, cl, cm, D, cn, eI, eJ, s, co, eK, t, cp int32
	var aT, ar, cq, cr, eL, eM, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var r, eN, eO, aU, aV, cC, cD, cE, cF, cG, cH, u, E, eP, v, cI int32
	var aW, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, as, eQ, at, eR, cS, eS int32
	var eT, ac, ad, ae, af, F, G, H, I, J, aX, cT, cU, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, cV, cW, Q, R, S, T, au, av, aw int32
	var ax, cX, cY, w, x, y, cZ, c0, e, f, c1, U, z, c2, c3, ay int32
	var c4, c5, az, c6, c7, aA, c8, c9, aB, da, db, aC, dc, dd, aD, de int32
	var df, aE, dg, dh, di, al int32
	var dj, eU, eV int64
	_, _, _ = ds, dw, dT
	dk = m.G0
	b = dk - 112
	m.G0 = b
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	aF = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl
	eU = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	if l3 == 0 {
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto b
	}
	if aG == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aY = 0
	dm = m.G1
	dn = Fn2072(m, l3, l1+l2<<2, b+80, b+64, aY, aG, dm+62973)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dn < aY {
		goto af
	}
	if d != 0 {
		goto ag
	}
	am = b + 80
k:
	a0 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0 + 62973
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dp
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, a0+84514, b+48)
	a = m.M
af:
	if d == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dc {
		goto l
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dd
	if dd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aD == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		goto n
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	di = m.G1
	Fn1806(m, di+62946, 925, di+2056)
	a = m.M
	al = 0
f:
	m.G0 = b + 112
	return al
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto p
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c6 {
		goto p
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c7
	if c7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aA == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c9
	if c9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB == 0 {
		al = z
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		al = z
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = db
	if db != 0 {
		al = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	al = z
	goto f
a:
	c1 = m.G1
	Fn1806(m, c1+62946, f, c1+2056)
	a = m.M
	U = e
	z = 0
	goto g
h:
	if x == 0 {
		e = w
		f = y
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		e = w
		f = y
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		e = w
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = w
	f = y
	goto a
C:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		w = au
		x = av
		y = aw
		goto h
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cY
	if cY != 0 {
		w = au
		x = av
		y = aw
		goto h
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	w = au
	x = av
	y = aw
	goto h
c:
	if T == 0 {
		w = Q
		x = R
		y = S
		goto h
	}
	au = Q
	av = R
	aw = S
	ax = T
	goto C
r:
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		Q = ag
		R = ai
		S = aj
		T = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ag
	R = ai
	S = aj
	T = ak
	goto c
d:
	if L == 0 {
		Q = K
		R = N
		S = O
		T = P
		goto c
	}
	ag = K
	ah = L
	ai = N
	aj = O
	ak = P
	goto r
i:
	aX = 0
	cT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cT {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cU
	if cU != 0 {
		K = F
		L = G
		N = aX
		O = I
		P = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	K = F
	L = G
	N = aX
	O = I
	P = J
	goto d
e:
	F = ac
	G = ad
	H = ae
	I = af
	J = 0
	goto i
D:
	ac = c
	ad = 0
	ae = g
	af = 929
	goto e
j:
	bu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[24])))
	aL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aL, d0)
	a = m.M
	if X == 0 {
		goto ah
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if bv < 1073741824 {
		goto ai
	}
	if c == X {
		goto s
	}
	D = c
t:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cn + 1
aj:
	eI = m.G11
	eJ = m.G12
	if aq != 0 {
		goto ak
	}
	s = eI
al:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = co + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	eK = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[26])))
	if t != 0 {
		goto an
	}
	cA = d
	cB = s
ao:
	K = D
	L = cA
	N = cB
	O = 937
	P = 0
	goto d
u:
	dU = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[27])))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bk == 0 {
		goto ap
	}
	dW = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, p, bj)
	a = m.M
	A = dW
aq:
	if A == 0 {
		F = c
		G = p
		H = g
		I = an
		J = o
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bn != 0 {
		ap = bn
		goto ar
	}
	dY = m.Env.PyObject_IsInstance(m, g, A)
	a = m.M
	ap = dY
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		aq = ap
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		aq = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aq = ap
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao + 62973
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao + 24961
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ao+94797, b+16)
	a = m.M
	goto b
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
at:
	a4 = 0
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&16 == a4 {
		aq = a4
		goto j
	}
	dz = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[28])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if a6 == 0 {
		goto au
	}
	dB = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	g = dB
av:
	if g != 0 {
		goto aw
	}
	e = c
	f = 929
	goto a
z:
	if l2 != 0 {
		goto A
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 62973
	dt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, aI+84514, b)
	a = m.M
	goto b
ag:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c == 0 {
		am = b + 80 | 4
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ == 0 {
		am = b + 80 | 8
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aH != 0 {
		goto as
	}
	am = b + 80 | 12
	goto k
au:
	dC = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	g = dC
	goto av
aw:
	a7 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[24])))
	aJ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[29])))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dD, aJ, dE)
	a = m.M
	if V == 0 {
		goto ax
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a8 {
		n = V
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a8 + 1
	n = V
H:
	dI = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[30])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bc == 0 {
		goto ay
	}
	dK = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	o = dK
az:
	an = 929
	if o == 0 {
		ac = c
		ad = n
		ae = g
		af = an
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto I
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bf = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	aK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aK, dN)
	a = m.M
	if W == 0 {
		goto aA
	}
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		p = W
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	p = W
	goto u
ax:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto aB
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, a9, dG)
	a = m.M
	if dH == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	ba = Fn1813(m, aJ)
	a = m.M
	if ba == 0 {
		goto D
	}
	n = ba
	goto H
ay:
	dL = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	o = dL
	goto az
aA:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto J
	}
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bh, dP)
	a = m.M
	if dQ != 0 {
		goto aC
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
J:
	bi = Fn1813(m, aK)
	a = m.M
	if bi != 0 {
		p = bi
		goto u
	}
	F = c
	G = 0
	H = g
	I = an
	J = o
	goto i
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ap:
	dX = m.Env.PyObject_GetAttr(m, p, bj)
	a = m.M
	A = dX
	goto aq
v:
	eN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eO = m.G21
	if eN == eO {
		goto aD
	}
	cG = -2147483648
	cH = b + 84
	u = 0
	E = r
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	eP = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[31])))
	if v == 0 {
		cQ = u
		cR = E
		goto aF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cI + 1
aG:
	aW = m.Env.PyObject_Vectorcall(m, E, cH, cG, v)
	a = m.M
	if u == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto K
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cM
	if cM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if aW != 0 {
		goto aH
	}
	cP = 0
	cQ = cP
	cR = cP
aF:
	Q = c
	R = cQ
	S = 933
	T = cR
	goto c
an:
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cr + 1
aI:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[32])))
	cs = m.Env.PyObject_VectorcallMethod(m, eM, b+80, int32(-2147483645), t)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto N
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cy
	if cy != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if cs != 0 {
		U = D
		z = cs
		goto g
	}
	cz = 0
	cA = cz
	cB = cz
	goto ao
aJ:
	cp = 0
	aT = m.Env.PyList_New(m, cp)
	a = m.M
	if aT != 0 {
		goto aK
	}
	e = i
	f = 936
	goto a
s:
	d5 = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[28])))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bA == 0 {
		goto aL
	}
	d7 = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	h = d7
aM:
	bB = 932
	if h == 0 {
		e = c
		f = bB
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bC + 1
aN:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	k = m.Env.PyObject_VectorcallMethod(m, ea, b+80, int32(-2147483647), bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto x
	}
	aO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		bG = aO
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF
aO:
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if k == 0 {
		e = c
		f = bB
		goto a
	}
	eb = m.G12
	if k == eb {
		goto P
	}
	ec = m.G11
	if k == ec {
		goto P
	}
	ed = m.G5
	if k != ed {
		goto aP
	}
P:
	ee = m.G12
	bK = base.B2i32(k == ee)
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	ef = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[24])))
	if bK == 0 {
		goto aR
	}
	eg = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[34])))
	eh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aP, eh)
	a = m.M
	if Z == 0 {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		r = Z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	r = Z
	goto v
R:
	if 1073741823 < aN {
		goto S
	}
	by = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	if c == Y {
		goto s
	}
	D = c
	goto t
ah:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bx, d2)
	a = m.M
	if d3 != 0 {
		goto aT
	}
	e = c
	f = 931
	goto a
ai:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	aN = bw
	Y = X
	goto R
T:
	aM = Fn1813(m, aL)
	a = m.M
	if aM != 0 {
		goto aU
	}
	e = c
	f = 931
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aU:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = d4
	Y = aM
	goto R
S:
	if c != Y {
		D = c
		goto t
	}
	goto s
aL:
	d8 = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	h = d8
	goto aM
aP:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto aQ
	}
	ac = c
	ad = bI
	ae = k
	af = 932
	goto e
aR:
	el = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[35])))
	em = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, bN, aQ, em)
	a = m.M
	if aa == 0 {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		l = aa
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	l = aa
U:
	eq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[36])))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bV == 0 {
		goto aW
	}
	es = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, d, bU)
	a = m.M
	B = es
aX:
	if B != 0 {
		goto aY
	}
	bW = 0
	ag = c
	ah = l
	ai = bW
	aj = 934
	ak = bW
	goto r
aS:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto V
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, bP, ej)
	a = m.M
	if ek != 0 {
		goto aZ
	}
	e = c
	f = 933
	goto a
V:
	bQ = Fn1813(m, aP)
	a = m.M
	if bQ != 0 {
		r = bQ
		goto v
	}
	e = c
	f = 933
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aV:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto W
	}
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bS, eo)
	a = m.M
	if ep != 0 {
		goto a0
	}
	e = c
	f = 934
	goto a
W:
	bT = Fn1813(m, aQ)
	a = m.M
	if bT != 0 {
		l = bT
		goto U
	}
	e = c
	f = 934
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aW:
	et = m.Env.PyObject_GetAttr(m, d, bU)
	a = m.M
	B = et
	goto aX
aY:
	eu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ev = m.G21
	if eu == ev {
		goto a1
	}
	ab = l
	b1 = -2147483647
	C = 0
	b2 = b + 84
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	b3 = 0
	i = Fn1802(m, ab, b2, b1, b3)
	a = m.M
	if C == b3 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	if i != 0 {
		goto a3
	}
	e = c
	f = 934
	goto a
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ab = aR
	b1 = 2
	C = aS
	b2 = b + 80
	goto a2
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	ew = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[28])))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cd == 0 {
		goto a6
	}
	ey = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, d, cc)
	a = m.M
	q = ey
a7:
	if q != 0 {
		goto a8
	}
	e = i
	f = 935
	goto a
a6:
	ez = m.Env.PyObject_GetAttr(m, d, cc)
	a = m.M
	q = ez
	goto a7
a8:
	eA = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[37])))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cf == 0 {
		goto a9
	}
	eC = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, q, ce)
	a = m.M
	j = eC
ba:
	if j != 0 {
		goto bb
	}
	ac = i
	ad = 0
	ae = q
	af = 935
	goto e
a9:
	eD = m.Env.PyObject_GetAttr(m, q, ce)
	a = m.M
	j = eD
	goto ba
bb:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		goto ab
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	if ch != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	eE = m.G12
	if j == eE {
		goto ac
	}
	eF = m.G11
	if j == eF {
		goto ac
	}
	eG = m.G5
	if j != eG {
		goto bc
	}
ac:
	eH = m.G12
	ck = base.B2i32(j == eH)
bd:
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	if ck == 0 {
		goto aJ
	}
	D = i
	goto t
bc:
	ci = 0
	cj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ci <= cj {
		ck = cj
		goto bd
	}
	K = i
	L = j
	N = 0
	O = 935
	P = ci
	goto d
ak:
	s = eJ
	goto al
aK:
	ar = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ar == 0 {
		ag = i
		ah = aT
		ai = cp
		aj = 936
		ak = 0
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cq + 1
be:
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = i
	U = i
	z = ar
	goto g
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cC + 1
bf:
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cD {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cD + 1
bg:
	cE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cE {
		goto ae
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cF
	if cF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	cG = 1
	cH = b + 80
	u = aV
	E = aU
	goto aE
aH:
	as = m.Env.PyList_New(m, int32(1))
	a = m.M
	if as == 0 {
		ac = c
		ad = 0
		ae = aW
		af = 933
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = aW
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = c
		av = 0
		aw = 933
		ax = as
		goto C
	}
	eR = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < cS {
		goto bh
	}
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(eS))) = cS + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = eT
	U = c
	z = at
	goto g
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&15, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, da, b, aw, an, db, dc, dd, ax, de, ay, df, az, E, p, d int32
	var aA, aB, dg, dh, di, dj, dk, O, aC, aD, ao, dl, dm, dn, do, aE int32
	var aF, aG, dp, dq, c, aH, aI, aJ, dr, ap, ds, P, aK, aL, dt, du int32
	var dv, aM, Y, dw, dx, dy, aN, s, aO, aP, aQ, aR, aS, dz, aT, aU int32
	var aV, dA, dB, dC, dD, aW, aX, aY, aZ, dE, dF, o, a0, a1, a2, a3 int32
	var dG, a4, dH, a5, dI, dJ, t, u, a6, a7, dK, a8, dL, a9, dM, dN int32
	var ba, bb, bc, dO, bd, dP, be, dQ, dR, v, dS, dT, w, bf, bg, dU int32
	var bh, dV, bi, dW, dX, bj, bk, bl, bm, bn, bo, bp, bq, dY, br, dZ int32
	var bs, d0, d1, x, bt, y, bu, bv, bw, d2, bx, d3, by, d4, d5, bz int32
	var bA, bB, bC, bD, h, d6, bE, d7, bF, d8, d9, F, bG, bH, ea, eb int32
	var bI, ec, bJ, ed, ee, i, bK, ef, bL, eg, bM, eh, ei, G, bN, ej int32
	var ek, Z, bO, bP, bQ, bR, bS, bT, bU, bV, el, bW, em, bX, en, eo int32
	var e, bY, bZ, ep, b0, eq, b1, er, es, f, b2, b3, aq, et, b4, b5 int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, aa, eF, ar, ab, b6 int32
	var j, eG, b7, eH, b8, eI, eJ, g, as, eK, b9, ca, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, ac, cb, cc, cd, eW, at, ad, ce, k int32
	var eX, eY, cf, eZ, e0, cg, ch, ci, cj, ck, Q, cl, cm, cn, co, e1 int32
	var e2, ae, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, af, cE, cF, cG, cH, cI, l, n, cJ, H, I, z, J, K, L int32
	var cK, cL, au, R, S, T, U, V, W, cM, cN, ag, A, ah, B, C int32
	var cO, cP, cQ, cR, cS, cT, cU, q, r, cV, cW, N, D, cX, cY, ai int32
	var cZ, c0, aj, c1, c2, ak, c3, c4, al, c5, c6, am, c7, c8, c9, X int32
	var e3, e4 int64
	_, _, _ = dk, do, dy
	av = 0
	da = m.G0
	b = da - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aw = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == av {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto b
	}
	if an == 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	db = m.G1
	dc = Fn4094(m, l3, l1+l2<<2, b+64, b+88, 0, an, db+63839)
	a = m.M
	if -1 < dc {
		goto ad
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	O = dd
ae:
	if O == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c5 {
		goto j
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
k:
	c9 = m.G1
	Fn4018(m, c9+63816, 254, c9+2956)
	a = m.M
	X = 0
f:
	m.G0 = b + 112
	return X
g:
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cX {
		goto w
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cY
	if cY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cZ {
		goto l
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c0
	if c0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		goto m
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c2
	if c2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak == 0 {
		X = D
		goto f
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c3 {
		X = D
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c4
	if c4 != 0 {
		X = D
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	X = D
	goto f
c:
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		N = q
		D = r
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		N = q
		D = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = q
	D = r
	goto g
h:
	if A == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cO {
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	if cP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	if B == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	cU = m.G1
	Fn4018(m, cU+63816, ah, cU+2956)
	a = m.M
	q = ag
	r = 0
	goto c
q:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cM {
		ag = S
		A = T
		ah = U
		B = V
		C = W
		goto h
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cN
	if cN != 0 {
		ag = S
		A = T
		ah = U
		B = V
		C = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ag = S
	A = T
	ah = U
	B = V
	C = W
	goto h
d:
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	au = 0
	if H == au {
		ag = I
		A = J
		ah = K
		B = L
		C = au
		goto h
	}
	R = H
	S = I
	T = J
	U = K
	V = L
	W = au
	goto q
a:
	cJ = m.G1
	Fn4018(m, cJ+63816, n, cJ+2956)
	a = m.M
	q = l
	r = 0
	goto c
r:
	aO = 0
	aP = m.Env.PyObject_IsInstance(m, c, s)
	a = m.M
	if aP != -1 {
		goto af
	}
	aQ = 0
	H = aQ
	I = d
	z = s
	J = aO
	K = 258
	L = aQ
	goto d
y:
	l = d
	n = 258
	goto a
ag:
	aN = m.G1
	Fn4018(m, aN+63816, 257, aN+2956)
	a = m.M
	N = d
	D = 0
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y + 63839
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 24961
	dw = m.G10
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Y+94797, b+16)
	a = m.M
	goto b
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = m.Env.PyObject_VectorcallMethod(m, dq, b+64, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if c == 0 {
		goto ag
	}
	aJ = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	ap = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dr, ap, ds)
	a = m.M
	if P == 0 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aK {
		s = P
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aK + 1
	s = P
	goto r
u:
	if l2 != 0 {
		goto v
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 63839
	dl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dl
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, ao+84514, b)
	a = m.M
	goto b
ad:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax != 0 {
		E = ax
		goto al
	}
	de = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ay {
		goto am
	}
	df = m.G11
	*(*int32)(unsafe.Add(a, uint32(df))) = ay + 1
am:
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	E = az
al:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p != 0 {
		goto an
	}
	aA = b + 64
ao:
	aB = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aA)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 63839
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aB+84514, b+48)
	a = m.M
	O = p
	goto ae
an:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d != 0 {
		goto ah
	}
	aA = b + 64 | 4
	goto ao
ak:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ap
	}
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, aL, du)
	a = m.M
	if dv == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aM = Fn4020(m, ap)
	a = m.M
	if aM != 0 {
		s = aM
		goto r
	}
	goto y
af:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	dz = m.G5
	if d == dz {
		goto aq
	}
	if aP != 0 {
		goto ar
	}
aq:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		q = d
		r = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	q = d
	r = aV
	goto c
ar:
	dA = m.G12
	if E == dA {
		goto B
	}
	dB = m.G11
	if E == dB {
		goto B
	}
	dC = m.G5
	if E != dC {
		goto as
	}
B:
	dD = m.G12
	aX = base.B2i32(E == dD)
at:
	if aX == 0 {
		goto au
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + 1
av:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	o = m.Env.PyObject_VectorcallMethod(m, dF, b+64, int32(-2147483646), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	if o != 0 {
		goto aw
	}
	l = d
	n = 262
	goto a
as:
	aW = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= aW {
		aX = aW
		goto at
	}
	l = d
	n = 261
	goto a
D:
	cG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	cI = m.G1
	Fn4018(m, cI+63816, cF, cI+2956)
	a = m.M
	q = cE
	r = 0
	goto c
F:
	af = cC
	cE = o
	cF = cD
	goto D
e:
	d6 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[49])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bF == 0 {
		goto ax
	}
	d8 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	F = d8
ay:
	if F != 0 {
		goto az
	}
	l = h
	n = 267
	goto a
G:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	h = bD
	goto e
au:
	dY = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[50])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if bs == 0 {
		goto aA
	}
	d0 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	x = d0
aB:
	if x != 0 {
		goto aC
	}
	l = d
	n = 266
	goto a
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	dG = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[50])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if a5 == 0 {
		goto aD
	}
	dI = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	t = dI
aE:
	if t != 0 {
		goto aF
	}
	l = o
	n = 263
	goto a
aD:
	dJ = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	t = dJ
	goto aE
aF:
	u = Fn4116(m, t, o, 1)
	a = m.M
	if u != 0 {
		goto aG
	}
	bl = 0
	bm = t
	bn = 263
aH:
	bo = 0
	H = bl
	I = o
	z = bm
	J = bo
	K = bn
	L = bo
	goto d
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		h = o
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq == 0 {
		bC = w
		bD = o
		goto G
	}
	h = o
	goto e
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	dK = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[50])))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dL)+76))
	if a9 == 0 {
		goto aJ
	}
	dM = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, a8, u)
	a = m.M
	ba = dM
aK:
	if 0 <= ba {
		goto aL
	}
	cC = u
	cD = 263
	goto F
aJ:
	dN = m.Env.PyObject_SetAttr(m, c, a8, u)
	a = m.M
	ba = dN
	goto aK
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	dO = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[50])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if be == 0 {
		goto aM
	}
	dQ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, c, bd)
	a = m.M
	v = dQ
aN:
	if v != 0 {
		goto aO
	}
	l = o
	n = 264
	goto a
aM:
	dR = m.Env.PyObject_GetAttr(m, c, bd)
	a = m.M
	v = dR
	goto aN
aO:
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[47])))
	w = m.Env.PyNumber_Add(m, v, dT)
	a = m.M
	if w == 0 {
		cC = v
		cD = 264
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	dU = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[51])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dV)+76))
	if bi == 0 {
		goto aP
	}
	dW = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, w)
	a = m.M
	bj = dW
aQ:
	bk = 0
	if bk <= bj {
		goto aI
	}
	bl = bk
	bm = w
	bn = 264
	goto aH
aP:
	dX = m.Env.PyObject_SetAttr(m, c, bh, w)
	a = m.M
	bj = dX
	goto aQ
aA:
	d1 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	x = d1
	goto aB
aC:
	bt = 0
	y = Fn4116(m, x, d, bt)
	a = m.M
	if y == 0 {
		bu = 0
		H = bt
		I = d
		z = x
		J = bu
		K = 266
		L = bu
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	d2 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[51])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(d3)+76))
	if by == 0 {
		goto aR
	}
	d4 = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, y)
	a = m.M
	bz = d4
aS:
	if 0 <= bz {
		goto aT
	}
	af = y
	cE = d
	cF = 266
	goto D
aR:
	d5 = m.Env.PyObject_SetAttr(m, c, bx, y)
	a = m.M
	bz = d5
	goto aS
aT:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(bA <= 1073741823) {
		h = d
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bB
	if bB != 0 {
		h = d
		goto e
	}
	bC = y
	bD = d
	goto G
ax:
	d9 = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	F = d9
	goto ay
az:
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	ea = m.G5
	if F == ea {
		goto i
	}
	eb = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[49])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bJ == 0 {
		goto aU
	}
	ed = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	i = ed
aV:
	if i == 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aW:
	ef = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[51])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bM == 0 {
		goto aX
	}
	eh = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	G = eh
aY:
	if G != 0 {
		goto aZ
	}
	H = i
	I = h
	z = i
	J = aO
	K = 268
	L = 0
	goto d
N:
	l = h
	n = 268
	goto a
O:
	R = e
	S = h
	T = e
	U = b3
	V = j
	W = cB
	goto q
i:
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		cA = cx
		goto a0
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	cA = cz
a0:
	q = h
	r = cA
	goto c
aU:
	ee = m.Env.PyObject_GetAttr(m, c, bI)
	a = m.M
	i = ee
	goto aV
aX:
	ei = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	G = ei
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bN = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	Z = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483645), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if Z == 0 {
		goto N
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	el = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[49])))
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bX == 0 {
		goto a1
	}
	en = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	e = en
a2:
	bY = 269
	if e != 0 {
		goto a3
	}
	l = h
	n = bY
	goto a
a1:
	eo = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	e = eo
	goto a2
a3:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
a4:
	ep = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[54])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b1 == 0 {
		goto a5
	}
	er = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	f = er
a6:
	b2 = 0
	b3 = 270
	if f != 0 {
		goto a7
	}
	R = e
	S = h
	T = e
	U = b3
	V = 0
	W = b2
	goto q
a5:
	es = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	f = es
	goto a6
a7:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	et = m.G20
	if aq != et {
		goto a8
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b4 <= 1073741823 {
		goto a9
	}
	j = f
s:
	eG = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[51])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if b8 == 0 {
		goto ba
	}
	eI = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	g = eI
bb:
	if g == 0 {
		cB = b2
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eK = m.G20
	if as != eK {
		goto bc
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b9 <= 1073741823 {
		goto bd
	}
	k = g
t:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ch = 25
	ci = 31
	cj = 2
	ck = 7
	Q = Fn4102(m, b+64, eZ+e0+1, cg<<(uint(ch)%32)>>(uint(ci)%32)+int32(uint32(cg)>>(uint(cj)%32))&ck|(cf<<(uint(ch)%32)>>(uint(ci)%32)+int32(uint32(cf)>>(uint(cj)%32))&ck))
	a = m.M
	if Q == 0 {
		cB = k
		goto O
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto U
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	ae = m.Env.PyObject_VectorcallMethod(m, e2, b+104, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto V
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	cr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	if ae != 0 {
		goto be
	}
	l = h
	n = bY
	goto a
Y:
	if 1073741823 < at {
		k = ad
		goto t
	}
	ce = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ce
	if ce != 0 {
		k = ad
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = ad
	goto t
bf:
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	at = eW
	ad = ac
	goto Y
Z:
	H = e
	I = h
	z = cb
	J = e
	K = cc
	L = cd
	goto d
aa:
	if 1073741823 < ar {
		j = ab
		goto s
	}
	b6 = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		j = ab
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = ab
	goto s
a8:
	eu = m.G34
	if aq != eu {
		goto bg
	}
	ev = m.G34
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+44))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aa = ex
ab:
	if aa != 0 {
		goto bh
	}
	cb = f
	cc = 270
	cd = 0
	goto Z
a9:
	b5 = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b5
	ar = b5
	ab = f
	goto aa
bg:
	ey = m.G33
	if aq == ey {
		ez = m.G33
		eA = *(*int32)(unsafe.Add(a, uint32(ez)+44))
		eB = m.T0[eA].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aa = eB
		goto ab
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[57])))
	eE = m.Env.PyObject_Format(m, f, eD)
	a = m.M
	aa = eE
	goto ab
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = eF
	ab = aa
	goto aa
ba:
	eJ = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	g = eJ
	goto bb
bc:
	eL = m.G34
	if as != eL {
		goto bi
	}
	eM = m.G34
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ac = eO
ac:
	if ac != 0 {
		goto bf
	}
	cb = g
	cc = 270
	cd = j
	goto Z
bd:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	at = ca
	ad = g
	goto Y
bi:
	eP = m.G33
	if as == eP {
		eQ = m.G33
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ac = eS
		goto ac
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[57])))
	eV = m.Env.PyObject_Format(m, g, eU)
	a = m.M
	ac = eV
	goto ac
be:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto i
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto i
}
func Fn4974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dF, dG, dH, dI, bg, aD, dJ, dK, bh, bi int64
	var dL, b, aE, dM, aF, aG, bj, aH, bk, aI, bl, aJ, bm, dN, dO, bn int32
	var dP, bo, dQ, bp, C, dR, aK, dS, aL, dT, ah, bq, aM, aN, br, aO int32
	var bs, aP, bt, dU, bu, dV, bv, D, dW, bw, bx, dX, dY, dZ, n, g int32
	var h, by, aQ, bz, bA, d0, d1, bB, d2, d3, d4, w, ai, bC, bD, bE int32
	var bF, x, d5, d6, d7, y, aR, bG, bH, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, c, i, d8, d9, ea, bP, aS, bQ, bR, bS, eb, ec, ed, ee, ef int32
	var bT, aT, eg, eh, E, p, z, bU, bV, e, bW, bX, bY, ei, ej, bZ int32
	var b0, ak, b1, ek, b2, aU, b3, b4, F, el, em, en, eo, aV, b5, b6 int32
	var b7, ep, eq, er, al, b8, aW, b9, ca, cb, aX, G, H, cc, cd, k int32
	var ce, cf, es, aY, o, I, et, eu, cg, ch, ci, cj, ck, d, j, ev int32
	var cl, cm, ew, ex, ey, cn, ez, co, aZ, eA, eB, cp, cq, cr, cs, eC int32
	var eD, eE, eF, a0, ct, l, eG, cu, cv, eH, eI, eJ, cw, eK, cx, am int32
	var cy, cz, eL, eM, eN, cA, a1, cB, cC, cD, cE, eO, eP, eQ, eR, eS int32
	var eT, cF, cG, eU, J, eV, cH, a2, cI, f, eW, eX, eY, eZ, cJ, cK int32
	var cL, e0, cM, cN, cO, q, e1, e2, e3, cP, e4, e5, a3, an, ao, cQ int32
	var K, L, N, cR, cS, cT, cU, e6, cV, cW, e7, e8, e9, cX, cY, a4 int32
	var a5, a6, a7, cZ, A, O, P, ap, Q, R, S, c0, c1, c2, a8, T int32
	var U, V, W, X, Y, c3, c4, r, s, t, u, v, c5, c6, c7, c8 int32
	var Z, aa, ab, a9, ba, bb, bc, bd, aq, c9, da, db, ac, ad, dc, dd int32
	var de, df, dg, dh, di, ar, as, at, dj, ae, af, B, dk, dl, dm, dn int32
	var au, do, dp, av, dq, dr, aw, ds, dt, ax, du, dv, be, ay, fa, fb int32
	var fc, az, dw, dx, aA, dy, dz, aB, dA, dB, aC, dC, dD, dE, ag int32
	var fd, fe float64
	_, _, _, _, _, _ = dW, dZ, eo, er, e9, fc
	bf = 0
	dL = m.G0
	b = dL - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	aE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM
	dF = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dG
	if l3 == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto l
	}
	if aF == 0 {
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
		goto I
	case 4:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 8520
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	dW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto ar
	}
	bw = D + 7248
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 3 {
		goto at
	}
	bx = 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	dX = m.G10
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, D+94797, b)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aA == 0 {
		goto m
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dy {
		goto m
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dz
	if dz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto n
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aC == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
o:
	dE = m.G1
	Fn4859(m, dE+8510, 73, dE+1878)
	a = m.M
	ag = 0
e:
	m.G0 = b + 160
	return ag
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		goto d
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay + 8520
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay + 24961
	fa = m.G10
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, ay+94797, b+80)
	a = m.M
	goto l
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = by + 1
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bz + 1
aw:
	bA = 0
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[61])))
	bB = Fn4965(m, aQ, d1)
	a = m.M
	if bA <= bB {
		goto ax
	}
	ar = 87
	as = g
	at = h
q:
	dj = m.G1
	Fn4859(m, dj+8510, ar, dj+1878)
	a = m.M
	ae = as
	af = at
	B = bA
J:
	dk = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
K:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if au == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < do {
		goto r
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dp
	if dp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if av == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aw == 0 {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto t
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ax == 0 {
		ag = B
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < du {
		ag = B
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		ag = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ag = B
	goto e
E:
	switch l2 + -3 {
	case 0:
		aM = 0
		goto M
	case 1:
		goto ay
	default:
		goto aq
	}
F:
	dN = m.G1
	dO = Fn4959(m, l3, l1+l2<<2, b+112, b+144, l2, aF, dN+8520)
	a = m.M
	if dO < 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bn != 0 {
		C = bn
		goto az
	}
	dP = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < bo {
		goto aA
	}
	dQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bo + 1
aA:
	bp = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	C = bp
az:
	if 2 < uint32(l2) {
		n = C
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if dR != 0 {
		goto aB
	}
	be = l2
	goto p
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	goto F
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bl {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bl + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	goto G
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	goto H
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	goto I
aB:
	aK = l2 + 1
	if aK == 3 {
		n = C
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b+144+aK<<2)))
	if dS == 0 {
		be = aK
		goto p
	}
	aL = l2 + 2
	if aL == 3 {
		n = C
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b+144+aL<<2)))
	if dT == 0 {
		be = aL
		goto p
	}
	n = C
	goto a
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < br {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = br + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bs {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bs + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	if aM != 0 {
		n = aM
		goto a
	}
	dU = m.G11
	bu = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < bu {
		goto aJ
	}
	dV = m.G11
	*(*int32)(unsafe.Add(a, uint32(dV))) = bu + 1
aJ:
	bv = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	n = bv
	goto a
ay:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bq {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bq + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	aM = ah
	goto M
ar:
	bw = D + 7675
	goto as
at:
	bx = 3
	goto au
ax:
	if bB == 0 {
		goto aL
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[62])))
	d4 = m.G5
	w = m.Env.PyNumber_Power(m, d3, aQ, d4)
	a = m.M
	if w != 0 {
		goto aM
	}
	ar = 88
	as = g
	at = h
	goto q
N:
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto O
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	if ad == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	if ac == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	di = m.G1
	Fn4859(m, di+8510, da, di+1878)
	a = m.M
	ae = c9
	af = db
	B = 0
	goto J
w:
	aq = a9
	c9 = ba
	da = bb
	db = bc
	ac = bd
	ad = 0
	goto N
b:
	ae = Z
	af = aa
	B = ab
	goto J
f:
	if v == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	if u == 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c7 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c8
	if c8 != 0 {
		Z = r
		aa = s
		ab = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	Z = r
	aa = s
	ab = t
	goto b
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c3 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c4
	if c4 != 0 {
		r = U
		s = V
		t = W
		u = X
		v = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = U
	s = V
	t = W
	u = X
	v = Y
	goto f
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto P
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	c2 = m.G1
	Fn4859(m, c2+8510, ap, c2+1878)
	a = m.M
	a8 = 0
	if O == a8 {
		r = P
		s = Q
		t = a8
		u = R
		v = S
		goto f
	}
	T = O
	U = P
	V = Q
	W = a8
	X = R
	Y = S
	goto y
c:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G34
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[63])))
	if d8 != d9 {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS&1 == 0 {
		goto aN
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		p = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	p = c
Q:
	z = Fn4976(m, i, p)
	a = m.M
	if z == 0 {
		a4 = p
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto R
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	e = m.Env.PyNumber_Divmod(m, z, c)
	a = m.M
	if e == 0 {
		cY = z
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G31
	if bY == ei {
		goto aO
	}
	ej = m.G30
	if bY != ej {
		goto aP
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		F = bZ
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		b2 = b0
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
	ek = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ek
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if b3 <= 1073741823 {
		ca = ak
		cb = b3
		aX = aU
		goto V
	}
	G = ak
	H = aU
W:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		d = G
		j = H
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ci = e
		cj = G
		ck = H
		goto X
	}
	d = G
	j = H
h:
	ev = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[61])))
	if j == cl {
		goto aR
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G34
	if cm != ew {
		goto aS
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = ex & 1
Y:
	if aZ == 0 {
		f = d
		goto B
	}
aR:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G34
	if eA != eB {
		goto aT
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cp&1 == 0 {
		goto aU
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		l = c
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cq + 1
	l = c
Z:
	eG = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[61])))
	if l != cu {
		goto aV
	}
	am = 1
C:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if am == 0 {
		f = d
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eM = m.G34
	eN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[64])))
	if eL != eM {
		goto aW
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a1&1 == 0 {
		goto aX
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cB {
		f = d
		goto B
	}
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	cH = d
	a2 = cC
aY:
	if 1073741823 < a2 {
		goto ab
	}
	cI = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	f = cH
B:
	eW = m.G12
	if n == eW {
		goto ac
	}
	eX = m.G11
	if n == eX {
		goto ac
	}
	eY = m.G5
	if n != eY {
		goto aZ
	}
ac:
	eZ = m.G12
	cL = base.B2i32(n == eZ)
a0:
	e0 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[61])))
	if cL == 0 {
		goto a1
	}
	cN = Fn4977(m, f, cM)
	a = m.M
	if cN != 0 {
		q = cN
		goto ad
	}
a2:
	K = 98
	L = f
	N = 0
i:
	cR = m.G1
	Fn4859(m, cR+8510, K, cR+1878)
	a = m.M
	T = L
	U = c
	V = i
	W = 0
	X = N
	Y = j
	goto y
ae:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	c = bN
	i = bO
	goto c
aL:
	x = m.Env.PyNumber_Negative(m, aQ)
	a = m.M
	if x != 0 {
		goto a3
	}
	ar = 90
	as = g
	at = h
	goto q
aM:
	ai = Fn4975(m, g, w, 1)
	a = m.M
	if ai == 0 {
		a9 = w
		ba = g
		bb = 88
		bc = h
		bd = 0
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto af
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		c = ai
		i = h
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF == 0 {
		bM = g
		bN = ai
		bO = h
		goto ae
	}
	c = ai
	i = h
	goto c
a3:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[62])))
	d7 = m.G5
	y = m.Env.PyNumber_Power(m, d6, x, d7)
	a = m.M
	if y == 0 {
		aR = 0
		A = x
		O = aR
		P = g
		ap = 90
		Q = h
		R = aR
		S = aR
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto ag
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	aj = Fn4975(m, h, y, 1)
	a = m.M
	if aj == 0 {
		a9 = y
		ba = g
		bb = 90
		bc = h
		bd = 0
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto ah
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bK <= 1073741823) {
		c = g
		i = aj
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		c = g
		i = aj
		goto c
	}
	bM = h
	bN = g
	bO = aj
	goto ae
j:
	if E != 0 {
		p = E
		goto Q
	}
	ar = 94
	as = c
	at = i
	goto q
a4:
	eh = m.Env.PyLong_FromLong(m, int32(uint32(aT)>>1))
	a = m.M
	E = eh
	goto j
z:
	eg = m.Env.PyNumber_Rshift(m, c, bP)
	a = m.M
	E = eg
	goto j
aN:
	bR = aS & 2
	bS = int32(uint32(aS) >> 3)
	if bS == 1 {
		goto a5
	}
	if bS != 2 {
		goto a6
	}
	dH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bg = dH<<30 | dI
	if bR != 0 {
		goto a7
	}
	aD = bg
a8:
	if aD < 0 {
		goto z
	}
	eb = m.Env.PyLong_FromLongLong(m, int64(uint64(aD)>>1))
	a = m.M
	E = eb
	goto j
a5:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bR != 0 {
		goto a9
	}
	aT = bT
ba:
	if 0 <= aT {
		goto a4
	}
	goto z
a6:
	ec = m.G34
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+48))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+48))
	ef = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	E = ef
	goto j
a7:
	aD = 0 - bg
	goto a8
a9:
	aT = 0 - bT
	goto ba
D:
	cZ = 0
	A = a5
	O = cZ
	P = c
	ap = a6
	Q = i
	R = a7
	S = cZ
	goto g
A:
	a5 = a4
	a6 = 94
	a7 = 0
	goto D
S:
	a9 = cY
	ba = c
	bb = 94
	bc = i
	bd = 0
	goto w
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aj:
	e6 = Fn4858(m)
	a = m.M
	if e6 != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	cV = m.G1
	if o != 0 {
		goto bc
	}
	cW = 24961
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV + cW
	e7 = m.G24
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, cV+48057, b+64)
	a = m.M
bb:
	if o != 0 {
		cY = o
		goto S
	}
	cX = m.G1
	Fn4859(m, cX+8510, 94, cX+1878)
	a = m.M
	Z = c
	aa = i
	ab = 0
	goto b
X:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	d = cj
	j = ck
	goto h
aP:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k == 0 {
		a4 = e
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto ak
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(es)+112))
	o = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if o != 0 {
		goto be
	}
	cS = 0
	goto ai
V:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb + 1
	G = ca
	H = aX
	goto W
bf:
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b8 + 1
bg:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= b9 {
		G = al
		H = aW
		goto W
	}
	ca = al
	cb = b9
	aX = aW
	goto V
U:
	if F < 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	el = m.G1
	em = m.G24
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, el+94881, b+32)
	a = m.M
	a4 = e
	goto A
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto bf
	}
	F = b4
	goto U
bh:
	aV = 0
	b5 = 94
	if F < aV {
		a5 = e
		a6 = b5
		a7 = aV
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	b6 = m.G1
	if F == 1 {
		goto bi
	}
	b7 = 24961
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	ep = m.G24
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b6+48057, b+48)
	a = m.M
	a5 = e
	a6 = b5
	a7 = aV
	goto D
bi:
	b7 = 95378
	goto bj
be:
	I = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if I == 0 {
		cS = 1
		goto ai
	}
	et = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eu = Fn4853(m, et, 2)
	a = m.M
	if !(0 <= eu) {
		aq = o
		c9 = c
		da = 94
		db = i
		ac = k
		ad = I
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		d = o
		j = I
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		d = o
		j = I
		goto h
	}
	ci = k
	cj = o
	ck = I
	goto X
al:
	K = 95
	L = d
	N = ct
	goto i
aS:
	ey = m.G33
	if cm == ey {
		fd = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aZ = base.F64_eq(fd, float64(0))
		goto Y
	}
	cn = 0
	ez = m.Env.PyObject_RichCompare(m, j, cl, int32(2))
	a = m.M
	co = Fn4966(m, ez)
	a = m.M
	if co < cn {
		ct = cn
		goto al
	}
	aZ = co
	goto Y
am:
	if a0 != 0 {
		l = a0
		goto Z
	}
	ct = 0
	goto al
aT:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[63])))
	eF = m.Env.PyNumber_And(m, c, eE)
	a = m.M
	a0 = eF
	goto am
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cp&2 == 0 {
		cs = cr
		goto bk
	}
	cs = 1073741824 - cr
bk:
	eC = m.Env.PyLong_FromLong(m, cs&1)
	a = m.M
	a0 = eC
	goto am
aV:
	cv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G34
	if cv == eH {
		eI = *(*int32)(unsafe.Add(a, uint32(l)+8))
		am = eI & 1
		goto C
	}
	eJ = m.G33
	if cv == eJ {
		fe = *(*float64)(unsafe.Add(a, uint32(l)+8))
		am = base.F64_eq(fe, float64(0))
		goto C
	}
	cw = 0
	eK = m.Env.PyObject_RichCompare(m, l, cu, int32(2))
	a = m.M
	cx = Fn4966(m, eK)
	a = m.M
	if cw <= cx {
		am = cx
		goto C
	}
	A = l
	O = d
	P = c
	ap = 95
	Q = i
	R = cw
	S = j
	goto g
k:
	if J != 0 {
		goto bl
	}
	K = 96
	L = d
	N = 0
	goto i
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cD != 0 {
		goto bn
	}
	cG = cF
bo:
	eU = m.Env.PyLong_FromLong(m, cG&-2)
	a = m.M
	J = eU
	goto k
aW:
	eT = m.Env.PyNumber_InPlaceAnd(m, d, cA)
	a = m.M
	J = eT
	goto k
aX:
	cD = a1 & 2
	cE = int32(uint32(a1) >> 3)
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bp
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bh = dJ<<30 | dK
	if cD != 0 {
		goto bq
	}
	bi = bh
br:
	eO = m.Env.PyLong_FromLongLong(m, bi&-2)
	a = m.M
	J = eO
	goto k
bp:
	eP = m.G34
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+48))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+52))
	eS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, d, cA)
	a = m.M
	J = eS
	goto k
bq:
	bi = 0 - bh
	goto br
bn:
	cG = 0 - cF
	goto bo
bl:
	eV = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = J
	a2 = eV
	goto aY
aZ:
	cJ = 0
	cK = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cJ <= cK {
		cL = cK
		goto a0
	}
	K = 98
	L = f
	N = cJ
	goto i
ad:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e2 = m.G34
	if e1 != e2 {
		goto bs
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e3&2 != 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cP {
		an = f
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cP + 1
	an = f
an:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao != 0 {
		goto bu
	}
	A = an
	O = f
	P = c
	ap = 99
	Q = i
	R = q
	S = j
	goto g
a1:
	cO = Fn4977(m, i, cM)
	a = m.M
	if cO == 0 {
		goto a2
	}
	q = cO
	goto ad
ao:
	if a3 != 0 {
		an = a3
		goto an
	}
	K = 99
	L = f
	N = q
	goto i
bs:
	e5 = m.Env.PyNumber_Absolute(m, f)
	a = m.M
	a3 = e5
	goto ao
bt:
	e4 = Fn4961(m, f)
	a = m.M
	a3 = e4
	goto ao
bu:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = q
	T = f
	U = c
	V = i
	W = ao
	X = q
	Y = j
	goto y
bc:
	cW = 95378
	goto bd
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dY, b, bD, dZ, aD, bE, bb, bF, bc, bG, d0, d1, bd, bH, be, bI int32
	var aE, d2, d3, d4, d5, d6, bJ, bf, bg, bK, d7, bL, bM, bh, S, T int32
	var d8, d9, ea, eb, bN, ec, bO, U, V, ed, bP, ee, ef, d, bQ, eg int32
	var bR, eh, bS, ei, ej, g, H, ek, bT, bU, el, em, en, bV, eo, bW int32
	var bi, ep, bj, eq, bX, er, es, et, eu, W, bk, bl, ev, ew, ah, bY int32
	var bZ, bm, b0, b1, v, b2, ex, b3, ey, b4, ez, eA, w, eB, b5, eC int32
	var b6, eD, eE, i, b7, b8, eF, bn, eG, ai, b9, ca, eH, eI, eJ, cb int32
	var A, eK, cc, eL, cd, eM, eN, B, aF, ce, cf, eO, eP, bo, bp, cg int32
	var ch, ci, cj, ck, aj, cl, X, c, cm, cn, co, cp, aG, eQ, eR, cq int32
	var bq, cr, cs, ct, cu, cv, e, f, cw, eS, br, eT, ak, cx, cy, eU int32
	var eV, eW, cz, C, eX, cA, eY, cB, eZ, e0, D, cC, cD, e1, e2, bs int32
	var bt, cE, cF, cG, cH, Y, cI, cJ, al, h, cK, cL, cM, cN, aH, e3 int32
	var e4, cO, bu, cP, cQ, cR, cS, cT, t, u, cU, cV, x, bv, y, e5 int32
	var e6, cW, bw, cX, cY, cZ, c0, c1, E, F, c2, e7, bx, e8, am, c3 int32
	var c4, e9, fa, fb, c5, c6, c7, an, c8, z, fc, c9, fd, da, fe, ff int32
	var G, aI, db, fg, fh, by, bz, dc, dd, de, df, dg, Z, ao, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, aJ, aK, aL, aM, aN, dr, ds, dt int32
	var aa, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ap, aq, bA, ab, ac int32
	var ad, ae, af, ag, du, j, k, l, n, o, p, q, r, s, dv, aY int32
	var aZ, a0, a1, a2, a3, a4, bB, ar, a5, dw, dx, dy, bC, as, at, au int32
	var av, aw, ax, ay, az, aA, dz, dA, J, K, L, N, O, P, Q, R int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, I, a6 int32
	var dP, dQ, a7, dR, dS, aB, a8, fi, fj, fk, a9, dT, dU, ba, dV, dW int32
	var dX, aC int32
	var fl int64
	var fm float64
	_, _ = d4, fk
	dY = m.G0
	b = dY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bD = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dZ
	fl = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fl
	if l3 == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto e
	}
	if aD == 0 {
		goto y
	}
	bE = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto z
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 6023
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 24961
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, aE+94797, b)
	a = m.M
f:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ba == 0 {
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dV {
		goto k
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dW
	if dW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	dX = m.G1
	Fn4859(m, dX+6004, 842, dX+1878)
	a = m.M
	aC = 0
g:
	m.G0 = b + 80
	return aC
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a9 == 0 {
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dT {
		goto f
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dU
	if dU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 6023
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 24961
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, a8+94797, b+32)
	a = m.M
	goto e
ae:
	aB = S + 2
	goto c
af:
	aB = S + 3
	goto c
h:
	ec = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[67])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ed = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bP == 0 {
		goto ag
	}
	ee = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, V, bO)
	a = m.M
	d = ee
ah:
	if d != 0 {
		goto ai
	}
	bQ = m.G1
	Fn4859(m, bQ+6004, 845, bQ+1878)
	a = m.M
	I = 0
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 == 0 {
		aC = I
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dR {
		aC = I
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dS
	if dS != 0 {
		aC = I
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	aC = I
	goto g
A:
	bJ = (2 - l2) & 3
	if bJ == 0 {
		bh = l2
		goto aj
	}
	bf = l2
	bg = b + 56 + l2<<2
	bK = bJ
ak:
	d7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if d7 == 0 {
		aB = bf
		goto c
	}
	bL = bf + 1
	bM = bK + -1
	if bM != 0 {
		bf = bL
		bg = bg + 4
		bK = bM
		goto ak
	}
	bh = bL
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	S = bh
	T = b + 56 + bh<<2
al:
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d8 == 0 {
		aB = S
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d9 != 0 {
		goto am
	}
	aB = S + 1
	goto c
ab:
	d5 = m.G1
	d6 = Fn4959(m, l3, bE, b+64, b+56, l2, aD, d5+6023)
	a = m.M
	if d6 < 0 {
		goto e
	}
	goto A
y:
	if l2 != 2 {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	goto h
z:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bG {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bG + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	d0 = m.G1
	d1 = Fn4959(m, l3, bE, b+64, b+56, l2, aD, d0+6023)
	a = m.M
	if d1 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto A
ac:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	goto z
am:
	ea = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if ea == 0 {
		goto ae
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if eb == 0 {
		goto af
	}
	bN = S + 4
	if bN != 2 {
		S = bN
		T = T + 16
		goto al
	}
	goto h
ag:
	ef = m.Env.PyObject_GetAttr(m, V, bO)
	a = m.M
	d = ef
	goto ah
ai:
	eg = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[68])))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bS == 0 {
		goto ar
	}
	ei = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, V, bR)
	a = m.M
	g = ei
as:
	if g != 0 {
		goto at
	}
	H = 0
	aY = H
	aZ = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	a4 = H
	bB = 845
	ar = d
	a5 = H
B:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	dy = m.G1
	Fn4859(m, dy+6004, bB, dy+1878)
	a = m.M
	bC = 0
	if aY == bC {
		J = aZ
		K = bC
		L = a0
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto m
	}
	as = aY
	at = aZ
	au = bC
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	aA = a5
D:
	dz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dz {
		J = at
		K = au
		L = av
		N = aw
		O = ax
		P = ay
		Q = az
		R = aA
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dA
	if dA != 0 {
		J = at
		K = au
		L = av
		N = aw
		O = ax
		P = ay
		Q = az
		R = aA
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	J = at
	K = au
	L = av
	N = aw
	O = ax
	P = ay
	Q = az
	R = aA
m:
	if L == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	if R == 0 {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dD {
		goto o
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dE
	if dE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if J == 0 {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto p
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dH {
		goto q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dI
	if dI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if P == 0 {
		goto r
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dL {
		goto s
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dM
	if dM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if Q == 0 {
		I = K
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dN {
		I = K
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dO
	if dO != 0 {
		I = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = K
	goto i
ar:
	ej = m.Env.PyObject_GetAttr(m, V, bR)
	a = m.M
	g = ej
	goto as
at:
	ek = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[61])))
	if d == bT {
		goto au
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	el = m.G34
	if bU != el {
		goto av
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = em & 1
E:
	if bi == 0 {
		goto aw
	}
au:
	ep = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[69])))
	eq = m.G5
	if bj == eq {
		goto ax
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	es = m.G20
	if bX == es {
		goto F
	}
	if er&268435456 == 0 {
		goto F
	}
ax:
	et = m.Env.PyNumber_Remainder(m, bj, g)
	a = m.M
	W = et
ay:
	bk = 847
	bl = 0
	if W == bl {
		ap = bk
		aq = bl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ev = m.G65
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ah = Fn4845(m, ew, b+68, -2147483647)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bY {
		goto G
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bZ
	if bZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if ah == 0 {
		ap = bk
		aq = bl
		goto d
	}
	bm = 0
	Fn4891(m, ah, bm, bm)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		ap = bk
		aq = bm
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	v = 0
	b2 = 847
	if b1 == v {
		aO = d
		aP = v
		aQ = ah
		aR = g
		aS = v
		aT = v
		aU = v
		aV = v
		aW = b2
		aX = v
		goto j
	}
	j = d
	k = v
	l = g
	n = v
	o = v
	p = v
	q = v
	r = b2
	s = v
a:
	dv = m.G1
	Fn4859(m, dv+6004, r, dv+1878)
	a = m.M
	as = j
	at = k
	au = 0
	av = l
	aw = n
	ax = o
	ay = p
	az = q
	aA = s
	goto D
b:
	du = 0
	j = ab
	k = ac
	l = g
	n = ad
	o = du
	p = ae
	q = du
	r = af
	s = ag
	goto a
d:
	bA = 0
	ab = d
	ac = bA
	ad = bA
	ae = bA
	af = ap
	ag = aq
	goto b
j:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	j = aO
	k = aP
	l = aR
	n = aS
	o = aT
	p = aU
	q = aV
	r = aW
	s = aX
	goto a
aw:
	ex = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[67])))
	ey = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if b4 == 0 {
		goto az
	}
	ez = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, U, b3)
	a = m.M
	w = ez
aA:
	if w != 0 {
		goto aB
	}
	ap = 848
	aq = 0
	goto d
av:
	en = m.G33
	if bU == en {
		fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
		bi = base.F64_eq(fm, float64(0))
		goto E
	}
	bV = 0
	eo = m.Env.PyObject_RichCompare(m, d, bT, int32(2))
	a = m.M
	bW = Fn4966(m, eo)
	a = m.M
	if bV <= bW {
		bi = bW
		goto E
	}
	ap = 846
	aq = bV
	goto d
F:
	eu = m.Env.PyUnicode_Format(m, bj, g)
	a = m.M
	W = eu
	goto ay
az:
	eA = m.Env.PyObject_GetAttr(m, U, b3)
	a = m.M
	w = eA
	goto aA
aB:
	eB = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[68])))
	eC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if b6 == 0 {
		goto aC
	}
	eD = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, U, b5)
	a = m.M
	i = eD
aD:
	if i != 0 {
		goto aE
	}
	b7 = 0
	aJ = d
	aK = w
	aL = b7
	aM = 848
	aN = b7
aF:
	dr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dr <= 1073741823 {
		goto aG
	}
	ds = 0
	j = aJ
	k = i
	l = g
	n = aL
	o = 0
	p = ds
	q = ds
	r = aM
	s = aN
	goto a
aC:
	eE = m.Env.PyObject_GetAttr(m, U, b5)
	a = m.M
	i = eE
	goto aD
aE:
	b8 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[70])))
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[71])))
	eG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, eF, bn, eG)
	a = m.M
	if ai == 0 {
		goto aH
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		A = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	A = ai
H:
	eK = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[72])))
	eL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cd == 0 {
		goto aI
	}
	eM = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, A, cc)
	a = m.M
	B = eM
aJ:
	if B != 0 {
		goto aK
	}
	aF = 0
	aY = d
	aZ = i
	a0 = g
	a1 = aF
	a2 = aF
	a3 = aF
	a4 = aF
	bB = 849
	ar = A
	a5 = w
	goto B
t:
	dq = 0
	ab = d
	ac = i
	ad = dq
	ae = dq
	af = 849
	ag = w
	goto b
aH:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aL
	}
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, ca, eI)
	a = m.M
	if eJ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	cb = Fn4855(m, bn)
	a = m.M
	if cb == 0 {
		goto t
	}
	A = cb
	goto H
aI:
	eN = m.Env.PyObject_GetAttr(m, A, cc)
	a = m.M
	B = eN
	goto aJ
aK:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto I
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	eO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eP = m.G21
	if eO == eP {
		goto aM
	}
	ck = b + 68
	aj = B
	cl = -2147483646
	X = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	c = Fn4845(m, aj, ck, cl)
	a = m.M
	if X == 0 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto J
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if c == 0 {
		goto t
	}
	aG = 0
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[63])))
	cq = Fn5020(m, c, eR)
	a = m.M
	if aG <= cq {
		goto aO
	}
	dp = 850
aP:
	ab = d
	ac = i
	ad = c
	ae = aG
	af = dp
	ag = w
	goto b
aM:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ch {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ch + 1
aR:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto K
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	ck = b + 64
	aj = bo
	cl = 3
	X = bp
	goto aN
aO:
	if cq != 0 {
		goto aS
	}
	e = d
	f = w
aT:
	cw = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[70])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[71])))
	eT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, eS, br, eT)
	a = m.M
	if ak == 0 {
		goto aU
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cx {
		C = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx + 1
	C = ak
L:
	eX = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[72])))
	eY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cB == 0 {
		goto aV
	}
	eZ = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, C, cA)
	a = m.M
	D = eZ
aW:
	if D != 0 {
		goto aX
	}
	aJ = e
	aK = C
	aL = c
	aM = 853
	aN = f
	goto aF
aS:
	bq = m.Env.PyNumber_InPlaceFloorDivide(m, w, c)
	a = m.M
	if bq == 0 {
		dp = 851
		goto aP
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto M
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cs
	if cs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	ct = m.Env.PyNumber_InPlaceFloorDivide(m, d, c)
	a = m.M
	if ct == 0 {
		ab = d
		ac = i
		ad = c
		ae = aG
		af = 852
		ag = bq
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto N
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	e = ct
	f = bq
	goto aT
O:
	ab = e
	ac = i
	ad = c
	ae = aG
	af = 853
	ag = f
	goto b
aU:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aY
	}
	eU = m.G15
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cy, eV)
	a = m.M
	if eW == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cz = Fn4855(m, br)
	a = m.M
	if cz == 0 {
		goto O
	}
	C = cz
	goto L
aV:
	e0 = m.Env.PyObject_GetAttr(m, C, cA)
	a = m.M
	D = e0
	goto aW
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cC {
		goto P
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cD
	if cD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e2 = m.G21
	if e1 == e2 {
		goto aZ
	}
	Y = 0
	cI = b + 68
	cJ = -2147483646
	al = D
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	h = Fn4845(m, al, cI, cJ)
	a = m.M
	if Y == 0 {
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cK {
		goto v
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cL
	if cL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if h != 0 {
		goto a1
	}
	ab = e
	ac = i
	ad = c
	ae = 0
	af = 853
	ag = f
	goto b
aZ:
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cE {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cE + 1
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cF + 1
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cG {
		goto R
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cH
	if cH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	Y = bt
	cI = b + 64
	cJ = 3
	al = bs
	goto a0
a1:
	aH = 0
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[63])))
	cO = Fn5020(m, h, e4)
	a = m.M
	if !(aH <= cO) {
		j = e
		k = i
		l = g
		n = c
		o = aH
		p = h
		q = 0
		r = 854
		s = f
		goto a
	}
	if cO == 0 {
		t = i
		u = g
		goto S
	}
	bu = m.Env.PyNumber_InPlaceFloorDivide(m, i, h)
	a = m.M
	if bu != 0 {
		goto a4
	}
	j = e
	k = i
	l = g
	n = c
	o = aH
	p = h
	q = 0
	r = 855
	s = f
	goto a
S:
	cU = 0
	cV = 857
	x = Fn4975(m, f, u, cU)
	a = m.M
	if x != 0 {
		goto a5
	}
	j = e
	k = t
	l = u
	n = c
	o = cU
	p = h
	q = 0
	r = cV
	s = f
	goto a
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cR = m.Env.PyNumber_InPlaceFloorDivide(m, g, h)
	a = m.M
	if cR == 0 {
		j = e
		k = bu
		l = g
		n = c
		o = aH
		p = h
		q = 0
		r = 856
		s = f
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto U
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	t = bu
	u = cR
	goto S
a5:
	bv = 0
	y = Fn4975(m, e, t, bv)
	a = m.M
	if y == bv {
		goto a6
	}
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[61])))
	cW = Fn4989(m, y, e6)
	a = m.M
	if 0 <= cW {
		goto a7
	}
	j = e
	k = t
	l = u
	n = c
	o = x
	p = h
	q = y
	r = 858
	s = f
	goto a
w:
	fc = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[73])))
	fd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if da == 0 {
		goto a8
	}
	fe = m.T0[da].(func(*base.Module, int32, int32) int32)(m, z, c9)
	a = m.M
	G = fe
a9:
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if G == 0 {
		goto ba
	}
	if 1073741823 < aI {
		goto V
	}
	db = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	fg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fh = m.G21
	if fg == fh {
		goto bb
	}
	dg = b + 68
	Z = 0
	ao = G
	dh = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	di = Fn4845(m, ao, dg, dh)
	a = m.M
	if Z == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	if di != 0 {
		as = e
		at = t
		au = di
		av = u
		aw = c
		ax = E
		ay = h
		az = F
		aA = f
		goto D
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c6 <= 1073741823 {
		goto bd
	}
	j = e
	k = t
	l = u
	n = c
	o = bv
	p = h
	q = 0
	r = cV
	s = f
	goto a
a7:
	if cW != 0 {
		goto be
	}
	E = x
	F = y
bf:
	c2 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[70])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[74])))
	e8 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, e7, bx, e8)
	a = m.M
	if am == 0 {
		goto bg
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		z = am
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c3 + 1
	z = am
	goto w
be:
	bw = m.Env.PyNumber_Negative(m, x)
	a = m.M
	if bw == 0 {
		j = e
		k = t
		l = u
		n = c
		o = x
		p = h
		q = y
		r = 859
		s = f
		goto a
	}
	cX = m.Env.PyNumber_Negative(m, y)
	a = m.M
	if cX == 0 {
		aY = e
		aZ = t
		a0 = u
		a1 = c
		a2 = x
		a3 = h
		a4 = y
		bB = 859
		ar = bw
		a5 = f
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	E = bw
	F = cX
	goto bf
bg:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto Z
	}
	e9 = m.G15
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_GivenExceptionMatches(m, c4, fa)
	a = m.M
	if fb != 0 {
		goto bh
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
Z:
	c5 = Fn4855(m, bx)
	a = m.M
	if c5 != 0 {
		z = c5
		goto w
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bd:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	an = 0
	c8 = 857
	if c7 == an {
		aO = e
		aP = t
		aQ = x
		aR = u
		aS = c
		aT = an
		aU = h
		aV = an
		aW = c8
		aX = f
		goto j
	}
	j = e
	k = t
	l = u
	n = c
	o = an
	p = h
	q = an
	r = c8
	s = f
	goto a
a8:
	ff = m.Env.PyObject_GetAttr(m, z, c9)
	a = m.M
	G = ff
	goto a9
ba:
	if aI <= 1073741823 {
		goto bi
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = 860
	s = f
	goto a
bb:
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dc {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dc + 1
bj:
	dd = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dd + 1
bk:
	de = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	dg = b + 64
	Z = bz
	ao = by
	dh = 3
	goto bc
bi:
	dn = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	do = 860
	if dn == 0 {
		aO = e
		aP = t
		aQ = z
		aR = u
		aS = c
		aT = E
		aU = h
		aV = F
		aW = do
		aX = f
		goto j
	}
	j = e
	k = t
	l = u
	n = c
	o = E
	p = h
	q = F
	r = do
	s = f
	goto a
aG:
	dt = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt
	aa = 0
	if dt != 0 {
		j = aJ
		k = i
		l = g
		n = aL
		o = aa
		p = aa
		q = aa
		r = aM
		s = aN
		goto a
	}
	aO = aJ
	aP = i
	aQ = aK
	aR = g
	aS = aL
	aT = aa
	aU = aa
	aV = aa
	aW = aM
	aX = aN
	goto j
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, dg, b, h, aE, aF, e, aG, aH, aI, am, an, aJ, aK, dh, di int32
	var dj, aa, aL, c, aM, dk, aN, dl, aO, dm, aP, dn, ab, do, dp, dq int32
	var ac, aQ, aR, dr, aS, ds, aT, dt, du, s, dv, aU, dw, aV, dx, dy int32
	var w, ao, aW, aX, aY, dz, dA, n, aZ, a0, a1, ap, dB, a2, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, ad, a3, a4, dN, t, a5, a6 int32
	var a7, a8, dO, dP, dQ, dR, ae, a9, ba, dS, bb, E, dT, bc, dU, dV int32
	var F, bd, be, bf, bg, bh, bi, dW, dX, d, bj, bk, bl, bm, bn, bo int32
	var x, dY, dZ, d0, d1, bp, d2, d3, d4, d5, bq, d6, br, d7, bs, d8 int32
	var d9, i, ea, eb, bt, ec, bu, ed, ee, ef, eg, eh, ei, bv, ej, ek int32
	var el, bw, em, bx, y, by, bz, en, bA, eo, bB, ep, j, bC, eq, bD int32
	var er, bE, es, et, z, eu, bF, ev, bG, ew, ex, af, bH, ey, ez, f int32
	var bI, bJ, bK, bL, aq, bM, bN, bO, bP, bQ, bR, eA, ar, eB, O, bS int32
	var bT, eC, eD, eE, bU, A, bV, bW, bX, eF, bY, eG, bZ, eH, eI, k int32
	var eJ, b0, eK, b1, eL, eM, eN, eO, eP, eQ, b2, eR, eS, eT, b3, ag int32
	var b4, b5, b6, eU, b7, b8, g, eV, eW, eX, eY, b9, ca, cb, G, as int32
	var o, cc, cd, ce, cf, v, cg, eZ, ch, e0, e1, ci, e2, e3, e4, e5 int32
	var cj, ck, at, cl, cm, cn, co, e6, cp, e7, e8, cq, e9, fa, fb, fc int32
	var cr, cs, ct, cu, P, cv, au, av, aw, cw, cx, cy, cz, cA, cB, cC int32
	var cD, fd, fe, Q, ax, cE, cF, ay, ff, fg, R, cG, cH, H, cI, cJ int32
	var S, cK, cL, cM, cN, cO, B, T, U, V, W, cP, cQ, az, aA, X int32
	var aB, aC, cR, cS, p, l, q, u, r, ah, cT, cU, cV, cW, cX, ai int32
	var aj, ak, cY, cZ, Y, Z, aD, I, J, K, c0, c1, L, C, c2, c3 int32
	var al, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, D int32
	var fh, fi float64
	_ = dq
	N = 0
	dg = m.G0
	b = dg - 48
	m.G0 = b
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == N {
		D = N
		goto b
	}
	aE = 1
	if aE < l2 {
		goto ai
	}
	aF = aE
aj:
	e = m.Env.PyTuple_FromArray(m, l1+4, aF+-1)
	a = m.M
	if e != 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		D = N
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH == 0 {
		da = N
		goto t
	}
	D = N
b:
	m.G0 = b + 48
	return D
c:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	dd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	df = m.G1
	Fn5134(m, df+81402, 1090, df+2003)
	a = m.M
	D = 0
	goto b
t:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	D = da
	goto b
ak:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	if l3 == aI {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am <= -1 {
		goto c
	}
	if am == 0 {
		goto w
	}
	if l2 == 0 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	aK = 0
	dh = m.G1
	di = Fn5294(m, l3, l1+l2<<2, b+32, h, b+28, aK, am, dh+82336, 1)
	a = m.M
	if di < aK {
		goto am
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = dj
an:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	dk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dk == aM {
		goto ao
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ap:
	dl = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[81])))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if aP == 0 {
		goto aq
	}
	dn = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	t = dn
ar:
	if t != 0 {
		goto as
	}
	be = 0
	bf = 1096
at:
	cA = c
	cB = be
	cC = bf
au:
	cD = 0
	p = cD
	l = cA
	q = cB
	u = cC
	r = cD
a:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ah == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		goto j
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	cX = m.G1
	Fn5134(m, cX+81402, u, cX+2003)
	a = m.M
	if r == 0 {
		Y = p
		Z = q
		goto k
	}
	ai = p
	aj = q
	ak = r
av:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		Y = ai
		Z = aj
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		Y = ai
		Z = aj
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	Y = ai
	Z = aj
k:
	aD = 0
	if Y == aD {
		L = aD
		C = Z
		goto l
	}
	I = Y
	J = aD
	K = Z
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c0 {
		L = J
		C = K
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c1
	if c1 != 0 {
		L = J
		C = K
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	L = J
	C = K
l:
	if C == 0 {
		goto n
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == 0 {
		goto o
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto o
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		D = L
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		D = L
		goto b
	}
	da = L
	goto t
ai:
	aF = l2
	goto aj
p:
	cR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cR {
		goto z
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cS
	if cS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	p = az
	l = aA
	q = aC
	u = aB
	r = 0
	goto a
d:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		goto A
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	p = W
	l = T
	q = U
	u = V
	r = 0
	goto a
B:
	B = cL
	T = cM
	U = cN
	V = cO
	W = 0
	goto d
C:
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[80])))
	Q = Fn5426(m, b+44, fe)
	a = m.M
	if Q != 0 {
		goto aw
	}
	S = 0
f:
	cK = 0
	p = cK
	l = S
	q = cK
	u = 1094
	r = n
	goto a
ax:
	x = 0
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[82])))
	d0 = m.Env.PyObject_HasAttrWithError(m, d, dZ)
	a = m.M
	switch d0 + 1 {
	case 0:
		p = d
		l = x
		q = x
		u = 1098
		r = x
		goto a
	case 1:
		G = d
		as = x
		goto D
	default:
	}
	d1 = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < bp {
		goto ay
	}
	d2 = m.G11
	*(*int32)(unsafe.Add(a, uint32(d2))) = bp + 1
ay:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[83])))
	d5 = m.Env.PyObject_IsInstance(m, d, d4)
	a = m.M
	bq = m.G11
	switch d5 + 1 {
	case 0:
		p = d
		l = 0
		q = bq
		u = 1103
		r = x
		goto a
	case 1:
		j = bq
		goto g
	default:
	}
	d6 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[81])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bs == 0 {
		goto az
	}
	d8 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	i = d8
aA:
	ea = m.G11
	if i != 0 {
		goto aB
	}
	p = d
	l = 0
	q = ea
	u = 1104
	r = x
	goto a
E:
	bo = 0
	cA = bo
	cB = bo
	cC = bn
	goto au
aq:
	dN = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	t = dN
	goto ar
ao:
	dr = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[75])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if aT == 0 {
		goto aC
	}
	dt = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	s = dt
aD:
	if s != 0 {
		goto aE
	}
	bn = 1092
	goto E
am:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 95378
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, ab+94797, b)
	a = m.M
	goto c
w:
	if l2 < 1 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aL + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	c = aa
	goto an
aC:
	du = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	s = du
	goto aD
aE:
	dv = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[76])))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if aV == 0 {
		goto aG
	}
	dx = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, s, aU)
	a = m.M
	w = dx
aH:
	if w != 0 {
		goto aI
	}
	ao = 0
	az = ao
	aA = ao
	X = s
	aB = 1092
	aC = ao
	goto p
aG:
	dy = m.Env.PyObject_GetAttr(m, s, aU)
	a = m.M
	w = dy
	goto aH
aI:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	aY = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	dA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[78])))
	n = Fn5300(m, w, dz, dA)
	a = m.M
	if n == 0 {
		aZ = 0
		cL = w
		cM = aZ
		cN = aZ
		cO = 1092
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dB = m.G20
	if ap != dB {
		goto aJ
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	goto C
aJ:
	dC = m.G34
	if ap != dC {
		goto aL
	}
	dD = m.G34
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ad = dF
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if ad != 0 {
		goto C
	}
	a3 = m.G1
	Fn5134(m, a3+81402, 1094, a3+2003)
	a = m.M
	a4 = 0
	ai = a4
	aj = a4
	ak = n
	goto av
aL:
	dG = m.G33
	if ap == dG {
		dH = m.G33
		dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
		dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		ad = dJ
		goto H
	}
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[79])))
	dM = m.Env.PyObject_Format(m, n, dL)
	a = m.M
	ad = dM
	goto H
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dX, b+32, int32(-2147483646), bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if d != 0 {
		goto ax
	}
	bn = bd
	goto E
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto L
	}
	dO = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, e, t)
	a = m.M
	ae = dO
M:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	if ae != 0 {
		goto aN
	}
	cL = t
	cM = c
	cN = 0
	cO = 1096
	goto B
L:
	if a6 == 0 {
		goto aO
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dP != 0 {
		dQ = Fn5325(m, e, t)
		a = m.M
		ae = dQ
		goto M
	}
aO:
	dR = Fn5326(m, e, t)
	a = m.M
	ae = dR
	goto M
aN:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	dS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[85])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bc == 0 {
		goto aP
	}
	dU = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, E, bb)
	a = m.M
	F = dU
aQ:
	bd = 1096
	if F != 0 {
		goto aM
	}
	be = 0
	bf = bd
	goto at
aP:
	dV = m.Env.PyObject_GetAttr(m, E, bb)
	a = m.M
	F = dV
	goto aQ
O:
	cz = m.G1
	Fn5134(m, cz+81402, cx, cz+2003)
	a = m.M
	I = cw
	J = bO
	K = cy
	goto m
q:
	p = f
	l = au
	q = av
	u = aw
	r = 0
	goto a
P:
	au = 0
	av = j
	aw = cv
	goto q
Q:
	cv = 1107
	goto P
r:
	I = f
	J = ck
	K = g
	goto m
e:
	p = G
	l = P
	q = as
	u = 1112
	r = x
	goto a
aR:
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	if cp == 0 {
		goto aS
	}
	e7 = m.G1
	e8 = m.Env.Py_EnterRecursiveCall(m, e7+12646)
	a = m.M
	if e8 != 0 {
		P = o
		goto e
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, G, e, o)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		cs = cq
		goto R
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		P = o
		goto e
	}
	fa = m.G1
	fb = m.G14
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	m.Env.PyErr_SetString(m, fc, fa+45831)
	a = m.M
	P = o
	goto e
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cd = 1
	if cd < cc {
		goto aU
	}
	ce = cd
aV:
	cf = m.Env.PyTuple_FromArray(m, e+20, ce+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cf
	if cf != 0 {
		goto aW
	}
	cw = f
	cx = 1111
	cy = g
	goto O
D:
	o = m.Env.PyDict_Copy(m, h)
	a = m.M
	if o != 0 {
		goto aR
	}
	P = 0
	goto e
g:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
aX:
	eq = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[86])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bE == 0 {
		goto aY
	}
	es = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	z = es
aZ:
	if z != 0 {
		goto a0
	}
	bH = 0
a1:
	az = d
	aA = bH
	X = d
	aB = 1106
	aC = j
	goto p
az:
	d9 = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	i = d9
	goto aA
aB:
	eb = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[87])))
	ec = m.G12
	if i == bt {
		y = ec
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = m.G34
	if bu != ed {
		goto a2
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ef = m.G11
	if ee&-6 != 8 {
		y = ef
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eh = m.G11
	ei = m.G12
	if eg == 1 {
		goto a3
	}
	bv = eh
a4:
	y = bv
h:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	en = m.G11
	bA = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bA {
		j = y
		goto g
	}
	eo = m.G11
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = bB
	if bB != 0 {
		j = y
		goto g
	}
	ep = m.G11
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	j = y
	goto g
a2:
	ej = m.G33
	if bu != ej {
		goto a5
	}
	fh = *(*float64)(unsafe.Add(a, uint32(i)+8))
	ek = m.G11
	el = m.G12
	if base.F64_eq(fh, float64(1)) != 0 {
		goto a6
	}
	bw = ek
a7:
	y = bw
	goto h
a3:
	bv = ei
	goto a4
a5:
	em = m.G11
	bx = m.Env.PyObject_RichCompare(m, i, bt, int32(2))
	a = m.M
	if bx != 0 {
		y = bx
		goto h
	}
	az = d
	aA = 0
	X = i
	aB = 1104
	aC = em
	goto p
a6:
	bw = el
	goto a7
aY:
	et = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	z = et
	goto aZ
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ez, b+32, int32(-2147483645), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto T
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bM {
		goto V
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bN
	if bN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	if f != 0 {
		goto a9
	}
	cw = d
	cx = 1106
	cy = j
	goto O
a0:
	eu = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[88])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if bG == 0 {
		goto ba
	}
	ew = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	af = ew
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	if af != 0 {
		goto a8
	}
	bH = z
	goto a1
ba:
	ex = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	af = ex
	goto bb
a9:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto W
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ
	if bQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	bR = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
	ar = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[90])))
	eB = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eA, ar, eB)
	a = m.M
	if O == 0 {
		goto bc
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		A = O
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	A = O
X:
	bV = m.Env.PyObject_IsInstance(m, f, A)
	a = m.M
	if bV != -1 {
		goto bd
	}
	B = A
	T = 0
	U = j
	V = 1107
	W = f
	goto d
bc:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto be
	}
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bT, eD)
	a = m.M
	if eE == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bU = Fn5132(m, ar)
	a = m.M
	if bU == 0 {
		goto Q
	}
	A = bU
	goto X
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if bV != 0 {
		goto bf
	}
	g = j
bg:
	eV = m.G12
	if g == eV {
		goto Z
	}
	eW = m.G11
	if g == eW {
		goto Z
	}
	eX = m.G5
	if g != eX {
		goto bh
	}
Z:
	eY = m.G12
	cb = base.B2i32(g == eY)
bi:
	if cb != 0 {
		goto aT
	}
	G = f
	as = g
	goto D
bf:
	eF = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[81])))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bZ == 0 {
		goto bj
	}
	eH = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, c, bY)
	a = m.M
	k = eH
bk:
	if k != 0 {
		goto bl
	}
	cv = 1108
	goto P
bj:
	eI = m.Env.PyObject_GetAttr(m, c, bY)
	a = m.M
	k = eI
	goto bk
bl:
	eJ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[87])))
	eK = m.G12
	if k == b0 {
		ag = eK
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eL = m.G34
	if b1 != eL {
		goto bm
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eN = m.G11
	if eM&-6 != 8 {
		ag = eN
		goto s
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eP = m.G11
	eQ = m.G12
	if eO == 1 {
		goto bn
	}
	b2 = eP
bo:
	ag = b2
s:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
bp:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto aa
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto ab
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	g = eU
	goto bg
bq:
	b4 = m.Env.PyObject_RichCompare(m, k, b0, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	if b4 != 0 {
		goto bp
	}
	B = k
	T = 0
	U = j
	V = 1108
	W = f
	goto d
bm:
	eR = m.G33
	if b1 != eR {
		goto bq
	}
	fi = *(*float64)(unsafe.Add(a, uint32(k)+8))
	eS = m.G11
	eT = m.G12
	if base.F64_eq(fi, float64(1)) != 0 {
		goto br
	}
	b3 = eS
bs:
	ag = b3
	goto s
bn:
	b2 = eQ
	goto bo
br:
	b3 = eT
	goto bs
bh:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto bi
	}
	au = b9
	av = g
	aw = 1110
	goto q
aU:
	ce = cc
	goto aV
aW:
	v = m.Env.PyDict_Copy(m, h)
	a = m.M
	if v == 0 {
		au = 0
		av = g
		aw = 1111
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(eZ)+64))
	if ch == 0 {
		goto bt
	}
	e0 = m.G1
	e1 = m.Env.Py_EnterRecursiveCall(m, e0+12646)
	a = m.M
	if e1 != 0 {
		goto ac
	}
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, f, cg, v)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ci != 0 {
		ck = ci
		goto ad
	}
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 != 0 {
		goto ac
	}
	e3 = m.G1
	e4 = m.G14
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	m.Env.PyErr_SetString(m, e5, e3+45831)
	a = m.M
ac:
	B = v
	T = 0
	U = g
	V = 1111
	W = f
	goto d
ad:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cl {
		goto ae
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	if cm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto r
bt:
	cj = m.Env.PyObject_Call(m, f, cg, v)
	a = m.M
	if cj != 0 {
		ck = cj
		goto ad
	}
	B = v
	T = 0
	U = g
	V = 1111
	W = f
	goto d
R:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	I = G
	J = cs
	K = as
	goto m
aS:
	cr = m.Env.PyObject_Call(m, G, e, o)
	a = m.M
	if cr == 0 {
		P = o
		goto e
	}
	cs = cr
	goto R
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cE {
		goto ag
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cF
	if cF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	ff = m.G10
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	R = Fn5122(m, fg, b+36, -2147483647)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	if R == 0 {
		S = ay
		goto f
	}
	H = 0
	Fn5167(m, R, H, H, H)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cI {
		S = H
		goto f
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		S = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = H
	goto f
}
func Fn6196(m *base.Module) int32 {
	a := m.M
	var bJ, b, ax, bK, ay, c, bL, bM, bN, az, ai, bO, aA, d, bP, bQ int32
	var bR, aB, e, bS, bT, bU, aC, f, bV, bW, bX, aD, g, bY, bZ, b0 int32
	var aE, h, b1, b2, b3, aF, i, b4, b5, b6, aG, j, b7, b8, b9, aH int32
	var k, ca, cb, cc, aI, aj, cd, aJ, l, ce, cf, cg, aK, n, ch, ci int32
	var cj, aL, o, ck, cl, cm, aM, p, cn, co, cp, aN, q, cq, cr, cs int32
	var aO, r, ct, cu, cv, aP, s, cw, cx, cy, aQ, t, cz, cA, cB, aR int32
	var u, cC, cD, cE, aS, v, cF, cG, cH, aT, w, cI, cJ, cK, aU, ak int32
	var cL, aV, x, cM, cN, cO, aW, y, cP, cQ, cR, aX, z, cS, cT, cU int32
	var aY, A, cV, cW, cX, aZ, B, cY, cZ, c0, a0, C, c1, c2, c3, a1 int32
	var D, c4, c5, c6, a2, E, c7, c8, c9, a3, F, da, db, dc, a4, G int32
	var dd, de, df, a5, H, dg, dh, di, a6, I, dj, dk, dl, a7, al, dm int32
	var a8, am, dn, a9, J, do, dp, dq, ba, K, dr, ds, dt, bb, an, du int32
	var bc, L, dv, dw, dx, bd, N, dy, dz, dA, be, O, dB, dC, dD, bf int32
	var P, dE, dF, dG, bg, Q, dH, dI, dJ, bh, R, dK, dL, dM, bi, S int32
	var dN, dO, dP, bj, T, dQ, dR, dS, bk, U, dT, dU, dV, bl, V, dW int32
	var dX, dY, bm, W, dZ, d0, d1, bn, X, d2, d3, d4, bo, Y, d5, d6 int32
	var d7, bp, Z, d8, d9, ea, bq, aa, eb, ec, ed, br, ab, ee, ef, eg int32
	var bs, ac, eh, ei, ej, bt, ad, ek, el, em, bu, ae, en, eo, ep, bv int32
	var af, eq, er, es, bw, ag, et, eu, ev, bx, ah, ew, ex, ey, by, ao int32
	var ez, eA, bz, ap, eB, eC, bA, aq, eD, eE, bB, ar, eF, eG, bC, as int32
	var eH, eI, bD, at, eJ, eK, bE, au, eL, eM, bF, av, eN, eO, bG, aw int32
	var eP, eQ, bH, bI int32
	var eR, eS, eT, eU, eV, eW int64
	bJ = m.G0
	b = bJ - 16
	m.G0 = b
	ax = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92]))) = ay
	if ay == 0 {
		goto a
	}
	c = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN
	az = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = az
	if az == 0 {
		goto a
	}
	ai = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	eR = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eR
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[99]))) = aA
	if aA == 0 {
		goto a
	}
	d = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = aC
	if aC == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = aE
	if aE == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b3
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))) = aF
	if aF == 0 {
		goto a
	}
	i = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b6
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))) = aG
	if aG == 0 {
		goto a
	}
	j = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = aI
	if aI == 0 {
		goto a
	}
	aj = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	eS = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134]))) = aJ
	if aJ == 0 {
		goto a
	}
	l = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cg
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))) = aK
	if aK == 0 {
		goto a
	}
	n = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142]))) = aL
	if aL == 0 {
		goto a
	}
	o = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146]))) = aM
	if aM == 0 {
		goto a
	}
	p = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cp
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = aN
	if aN == 0 {
		goto a
	}
	q = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154]))) = aO
	if aO == 0 {
		goto a
	}
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158]))) = aP
	if aP == 0 {
		goto a
	}
	s = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162]))) = aQ
	if aQ == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[166]))) = aR
	if aR == 0 {
		goto a
	}
	u = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170]))) = aS
	if aS == 0 {
		goto a
	}
	v = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cH
	aT = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173]))) = aT
	if aT == 0 {
		goto a
	}
	w = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176]))) = aU
	if aU == 0 {
		goto a
	}
	ak = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	eT = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[179]))) = aV
	if aV == 0 {
		goto a
	}
	x = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	aW = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183]))) = aW
	if aW == 0 {
		goto a
	}
	y = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187]))) = aX
	if aX == 0 {
		goto a
	}
	z = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191]))) = aY
	if aY == 0 {
		goto a
	}
	A = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[195]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[199]))) = a0
	if a0 == 0 {
		goto a
	}
	C = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	a1 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = a1
	if a1 == 0 {
		goto a
	}
	D = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207]))) = a2
	if a2 == 0 {
		goto a
	}
	E = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	a3 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211]))) = a3
	if a3 == 0 {
		goto a
	}
	F = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	db = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	a4 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215]))) = a4
	if a4 == 0 {
		goto a
	}
	G = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = de
	df = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = df
	a5 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219]))) = a5
	if a5 == 0 {
		goto a
	}
	H = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = di
	a6 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[223]))) = a6
	if a6 == 0 {
		goto a
	}
	I = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	a7 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[227]))) = a7
	if a7 == 0 {
		goto a
	}
	al = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dm
	eU = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eU
	a8 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[230]))) = a8
	if a8 == 0 {
		goto a
	}
	am = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	eV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	a9 = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[233]))) = a9
	if a9 == 0 {
		goto a
	}
	J = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq
	ba = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[237]))) = ba
	if ba == 0 {
		goto a
	}
	K = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dt
	bb = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[241]))) = bb
	if bb == 0 {
		goto a
	}
	an = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = du
	eW = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eW, int64(32))
	bc = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[244]))) = bc
	if bc == 0 {
		goto a
	}
	L = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dx
	bd = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[248]))) = bd
	if bd == 0 {
		goto a
	}
	N = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dA
	be = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[252]))) = be
	if be == 0 {
		goto a
	}
	O = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	bf = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[256]))) = bf
	if bf == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	bg = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[260]))) = bg
	if bg == 0 {
		goto a
	}
	Q = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dJ
	bh = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[264]))) = bh
	if bh == 0 {
		goto a
	}
	R = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dM
	bi = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[268]))) = bi
	if bi == 0 {
		goto a
	}
	S = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	bj = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[272]))) = bj
	if bj == 0 {
		goto a
	}
	T = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	bk = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[276]))) = bk
	if bk == 0 {
		goto a
	}
	U = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	bl = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[280]))) = bl
	if bl == 0 {
		goto a
	}
	V = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	bm = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[284]))) = bm
	if bm == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d1
	bn = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[288]))) = bn
	if bn == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d4
	bo = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[292]))) = bo
	if bo == 0 {
		goto a
	}
	Y = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d7
	bp = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[296]))) = bp
	if bp == 0 {
		goto a
	}
	Z = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	bq = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[300]))) = bq
	if bq == 0 {
		goto a
	}
	aa = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	br = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[304]))) = br
	if br == 0 {
		goto a
	}
	ab = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eg
	bs = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[308]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ej
	bt = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[312]))) = bt
	if bt == 0 {
		goto a
	}
	ad = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = em
	bu = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[316]))) = bu
	if bu == 0 {
		goto a
	}
	ae = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	bv = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[320]))) = bv
	if bv == 0 {
		goto a
	}
	af = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	es = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = es
	bw = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[324]))) = bw
	if bw == 0 {
		goto a
	}
	ag = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ev
	bx = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[328]))) = bx
	if bx == 0 {
		goto a
	}
	ah = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ey
	by = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[332]))) = by
	if by == 0 {
		goto a
	}
	ao = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	bz = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[335]))) = bz
	if bz == 0 {
		goto a
	}
	ap = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	bA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[338]))) = bA
	if bA == 0 {
		goto a
	}
	aq = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eE
	bB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[341]))) = bB
	if bB == 0 {
		goto a
	}
	ar = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	bC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[344]))) = bC
	if bC == 0 {
		goto a
	}
	as = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eI
	bD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[347]))) = bD
	if bD == 0 {
		goto a
	}
	at = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	bE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[350]))) = bE
	if bE == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	bF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[353]))) = bF
	if bF == 0 {
		goto a
	}
	av = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	bG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[356]))) = bG
	if bG == 0 {
		goto a
	}
	aw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	bH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[359]))) = bH
	if bH != 0 {
		bI = 0
		goto b
	}
a:
	bI = -1
b:
	m.G0 = b + 16
	return bI
}
func Fn6459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c0, c, aE, c1, U, aF, aj, aG, ak, aH, al, c2, c3, am, aI, an int32
	var aJ, V, c4, c5, c6, ao, c7, c8, aK, ap, aq, aL, c9, aM, aN, ar int32
	var z, A, da, db, dc, dd, aO, b, d, aP, de, aQ, df, aR, dg, dh int32
	var B, aS, aT, di, dj, as, aU, dk, dl, dm, aV, dn, aW, do, dp, j int32
	var dq, G, dr, ds, at, dt, du, dv, aX, t, dw, dx, dy, dz, dA, au int32
	var aY, aZ, a0, dB, H, a1, a2, a3, a4, dC, dD, W, a5, a6, a7, a8 int32
	var dE, av, a9, dF, dG, dH, ba, dI, bb, dJ, dK, o, dL, dM, dN, dO int32
	var bc, bd, be, bf, bg, bh, dP, dQ, bi, bj, bk, dR, bl, dS, bm, dT int32
	var dU, C, bn, bo, dV, bp, bq, v, dW, br, dX, bs, dY, dZ, w, bt int32
	var bu, bv, bw, bx, by, bz, u, d0, bA, d1, bB, d2, d3, n, bC, d4 int32
	var d5, d6, bD, bE, bF, bG, d7, I, aw, bH, bI, D, d8, X, bJ, bK int32
	var ax, bL, bM, bN, bO, bP, e, d9, bQ, ea, bR, eb, ec, p, bS, bT int32
	var ed, ee, f, bU, ay, bV, bW, bX, ef, eg, eh, ei, bY, bZ, ej, ek int32
	var el, em, b0, b1, b2, b3, en, eo, Y, b4, b5, b6, b7, ep, b8, eq int32
	var b9, er, es, E, ca, cb, et, eu, cc, ev, cd, ew, ex, x, y, ce int32
	var cf, ey, cg, ez, ch, eA, eB, ci, cj, ck, eC, cl, eD, cm, eE, eF int32
	var q, eG, eH, eI, eJ, cn, co, cp, cq, cr, cs, eK, eL, Z, ct, cu int32
	var cv, cw, cx, cy, cz, aa, ab, cA, cB, cC, cD, az, aA, aB, F, J int32
	var K, L, N, cE, cF, O, P, Q, R, cG, cH, cI, cJ, cK, cL, g int32
	var h, k, cM, eM, ac, aC, aD, ad, cN, r, s, cO, i, l, cP, cQ int32
	var ae, cR, cS, af, cT, cU, S, ag, eN, eO, eP, ah, cV, cW, ai, cX int32
	var cY, cZ, T int32
	var eQ int64
	_, _ = c6, eP
	c0 = m.G0
	c = c0 - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	aE = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c1
	eQ = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eQ
	if l3 == 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto u
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto v
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 40434
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V + 24961
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, V+94797, c)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ai == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	cZ = m.G1
	Fn6298(m, cZ+40409, 527, cZ+1266)
	a = m.M
	T = 0
h:
	m.G0 = c + 80
	return T
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ah == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		goto g
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag + 40434
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag + 24961
	eN = m.G10
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, ag+94797, c+32)
	a = m.M
	goto f
ag:
	S = z + 2
	goto e
ah:
	S = z + 3
	goto e
i:
	b = *(*int32)(unsafe.Add(a, uint32(c)+72))
	d = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ai:
	de = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[362])))
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if aR == 0 {
		goto aj
	}
	dg = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	B = dg
ak:
	if B != 0 {
		goto al
	}
	r = d
	s = 532
b:
	cO = m.G1
	Fn6298(m, cO+40409, s, cO+1266)
	a = m.M
	i = 0
	l = r
c:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ae == 0 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if af == 0 {
		T = i
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		T = i
		goto h
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		T = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	T = i
	goto h
x:
	aK = (2 - l2) & 3
	if aK == 0 {
		ar = l2
		goto am
	}
	ap = l2
	aq = c + 72 + l2<<2
	aL = aK
an:
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c9 == 0 {
		S = ap
		goto e
	}
	aM = ap + 1
	aN = aL + -1
	if aN != 0 {
		ap = aM
		aq = aq + 4
		aL = aN
		goto an
	}
	ar = aM
am:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = ar
	A = c + 72 + ar<<2
ao:
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if da == 0 {
		S = z
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if db != 0 {
		goto ap
	}
	S = z + 1
	goto e
ad:
	ao = 0
	c7 = m.G1
	c8 = Fn6398(m, l3, aF, c+56, ao, c+72, l2, U, c7+40434, ao)
	a = m.M
	if c8 < ao {
		goto f
	}
	goto x
u:
	if l2 != 2 {
		goto af
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = an
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ak
	al = 0
	c2 = m.G1
	c3 = Fn6398(m, l3, aF, c+56, al, c+72, l2, U, c2+40434, al)
	a = m.M
	if c3 < al {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aj
	goto v
ap:
	dc = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dc == 0 {
		goto ag
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dd == 0 {
		goto ah
	}
	aO = z + 4
	if aO != 2 {
		z = aO
		A = A + 16
		goto ao
	}
	goto i
aj:
	dh = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	B = dh
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	di = m.G5
	if B != di {
		goto au
	}
	dj = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[363])))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		i = as
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[363])))
	i = dl
	l = d
	goto c
au:
	dm = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[364])))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aW == 0 {
		goto av
	}
	do = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, b, aV)
	a = m.M
	j = do
aw:
	if j != 0 {
		goto ax
	}
	r = d
	s = 535
	goto b
av:
	dp = m.Env.PyObject_GetAttr(m, b, aV)
	a = m.M
	j = dp
	goto aw
ax:
	dq = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[365])))
	dr = m.G5
	if G != dr {
		goto ay
	}
	ds = m.G5
	if j != ds {
		goto j
	}
	H = 1
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if H == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 1
aA:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a4
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	W = m.Env.PyObject_VectorcallMethod(m, dD, c+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
A:
	if W != 0 {
		goto aB
	}
	r = d
	s = 536
	goto b
B:
	if 1073741823 < aD {
		i = ac
		l = ad
		goto c
	}
	cN = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN
	if cN != 0 {
		i = ac
		l = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	i = ac
	l = ad
	goto c
a:
	cM = m.G1
	Fn6298(m, cM+40409, k, cM+1266)
	a = m.M
	if g != 0 {
		goto aC
	}
	i = 0
	l = h
	goto c
C:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	g = cI
	h = cJ
	k = cL
	goto a
p:
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		g = O
		h = P
		k = R
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		g = O
		h = P
		k = R
		goto a
	}
	cI = O
	cJ = P
	cK = Q
	cL = R
	goto C
l:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if L == 0 {
		g = J
		h = K
		k = N
		goto a
	}
	O = J
	P = K
	Q = L
	R = N
	goto p
q:
	F = az
	J = aA
	K = d
	L = 0
	N = aB
	goto l
E:
	az = cC
	aA = 0
	aB = cD
	goto q
aD:
	dB = m.Env.PyUnicode_Equal(m, j, G)
	a = m.M
	H = base.B2i32(dB != 0)
	goto k
j:
	aX = 535
	t = m.Env.PyObject_RichCompare(m, j, G, int32(2))
	a = m.M
	if t == 0 {
		cC = j
		cD = aX
		goto E
	}
	dw = m.G12
	if t == dw {
		goto F
	}
	dx = m.G11
	if t == dx {
		goto F
	}
	dy = m.G5
	if t != dy {
		goto aE
	}
F:
	dz = m.G12
	au = base.B2i32(t == dz)
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto G
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	a0 = 0
	if au < a0 {
		az = j
		aA = a0
		aB = aX
		goto q
	}
	H = au
	goto k
ay:
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dt = m.G33
	if at == dt {
		goto j
	}
	du = m.G34
	if at != du {
		goto aG
	}
	if j != G {
		goto j
	}
	H = 1
	goto k
aG:
	dv = m.G20
	if at != dv {
		goto j
	}
	if j != G {
		goto aD
	}
	H = 1
	goto k
aE:
	dA = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	au = dA
	goto aF
az:
	dH = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[367])))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bb == 0 {
		goto aH
	}
	dJ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, b, ba)
	a = m.M
	o = dJ
aI:
	if o != 0 {
		goto aJ
	}
	r = d
	s = 539
	goto b
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	dE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[363])))
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a9 {
		i = av
		l = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[363])))
	i = dG
	l = d
	goto c
aH:
	dK = m.Env.PyObject_GetAttr(m, b, ba)
	a = m.M
	o = dK
	goto aI
aJ:
	dL = m.G12
	if o == dL {
		goto I
	}
	dM = m.G11
	if o == dM {
		goto I
	}
	dN = m.G5
	if o != dN {
		goto aK
	}
I:
	dO = m.G12
	be = base.B2i32(o == dO)
aL:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if be == 0 {
		goto aM
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	bi = m.Env.PyObject_VectorcallMethod(m, dQ, c+56, int32(-2147483646), int32(0))
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
K:
	if bi != 0 {
		i = bi
		l = d
		goto c
	}
	r = d
	s = 540
	goto b
aK:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bc <= bd {
		be = bd
		goto aL
	}
	az = o
	aA = bc
	aB = 539
	goto q
aM:
	dR = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[369])))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bm == 0 {
		goto aO
	}
	dT = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	C = dT
aP:
	if C != 0 {
		goto aQ
	}
	r = d
	s = 542
	goto b
aO:
	dU = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	C = dU
	goto aP
aQ:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	dV = m.G5
	if C == dV {
		e = d
		goto r
	}
	bp = 543
	bq = m.Env.PyObject_Size(m, d)
	a = m.M
	if bq == -1 {
		r = d
		s = bp
		goto b
	}
	v = m.Env.PyLong_FromSsize_t(m, bq)
	a = m.M
	if v == 0 {
		r = d
		s = bp
		goto b
	}
	dW = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[369])))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bs == 0 {
		goto aR
	}
	dY = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, b, br)
	a = m.M
	w = dY
aS:
	bt = 543
	if w == 0 {
		cC = v
		cD = bt
		goto E
	}
	bu = 0
	bv = Fn6419(m, v, w)
	a = m.M
	if bv < bu {
		F = v
		J = bu
		K = d
		L = w
		N = bt
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if bv == 0 {
		e = d
		goto r
	}
	u = m.Env.PyMemoryView_FromObject(m, d)
	a = m.M
	if u != 0 {
		goto aT
	}
	r = d
	s = 545
	goto b
r:
	d9 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[362])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bR == 0 {
		goto aU
	}
	eb = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, b, bQ)
	a = m.M
	p = eb
aV:
	bS = 550
	if p == 0 {
		r = e
		s = bS
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bT + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	f = m.Env.PyObject_VectorcallMethod(m, ee, c+56, int32(-2147483646), int32(0))
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto s
	}
	ay = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		bW = ay
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto s
	}
	bW = bV
aX:
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if f == 0 {
		r = e
		s = bS
		goto b
	}
	ef = m.G12
	if f == ef {
		goto O
	}
	eg = m.G11
	if f == eg {
		goto O
	}
	eh = m.G5
	if f != eh {
		goto aY
	}
O:
	ei = m.G12
	bZ = base.B2i32(f == ei)
aZ:
	if bZ != 0 {
		goto P
	}
	ej = m.G12
	if e == ej {
		goto Q
	}
	ek = m.G11
	if e == ek {
		goto Q
	}
	el = m.G5
	if e != el {
		goto a0
	}
Q:
	em = m.G12
	b1 = base.B2i32(e == em)
a1:
	if b1 == 0 {
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b2 + 1
a2:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b3
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Y = m.Env.PyObject_VectorcallMethod(m, eo, c+56, int32(-2147483647), b3)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
R:
	if Y != 0 {
		goto a3
	}
	g = f
	h = e
	k = 554
	goto a
aR:
	dZ = m.Env.PyObject_GetAttr(m, b, br)
	a = m.M
	w = dZ
	goto aS
aT:
	d0 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[369])))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bB == 0 {
		goto a4
	}
	d2 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, b, bA)
	a = m.M
	n = d2
a5:
	bC = 545
	if n != 0 {
		goto a6
	}
	O = 0
	P = d
	Q = u
	R = bC
	goto p
a4:
	d3 = m.Env.PyObject_GetAttr(m, b, bA)
	a = m.M
	n = d3
	goto a5
a6:
	d4 = m.G5
	if n != d4 {
		goto a7
	}
	X = 2147483647
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	ax = 0
	bL = m.Env.PySequence_GetSlice(m, u, ax, X)
	a = m.M
	if bL == ax {
		O = ax
		P = d
		Q = u
		R = bC
		goto p
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	e = bL
	goto r
a7:
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	if d6&1 == 0 {
		goto a8
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bE = int32(uint32(bD) >> 3)
	switch bE {
	case 0:
		X = bE
		goto t
	case 1:
		goto a9
	default:
	}
	d7 = m.Env.PyLong_AsSsize_t(m, n)
	a = m.M
	D = d7
m:
	if D != -1 {
		X = D
		goto t
	}
ba:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto bb
	}
	F = n
	J = 0
	K = d
	L = u
	N = 545
	goto l
a8:
	I = m.Env.PyNumber_Index(m, n)
	a = m.M
	if I == 0 {
		goto ba
	}
	aw = Fn6460(m, I)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bH {
		D = aw
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bI
	if bI != 0 {
		D = aw
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = aw
	goto m
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bD&2 != 0 {
		goto bc
	}
	bG = bF
bd:
	D = bG
	goto m
bc:
	bG = 0 - bF
	goto bd
bb:
	X = -1
	goto t
aU:
	ec = m.Env.PyObject_GetAttr(m, b, bQ)
	a = m.M
	p = ec
	goto aV
aY:
	bY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bY {
		bZ = bY
		goto aZ
	}
	g = f
	h = e
	k = 551
	goto a
V:
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		g = f
		h = e
		k = ab
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cB
	if cB != 0 {
		g = f
		h = e
		k = ab
		goto a
	}
	cI = f
	cJ = e
	cK = aa
	cL = ab
	goto C
d:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= 1073741823 {
		goto be
	}
	i = f
	l = e
	goto c
W:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto d
P:
	ep = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[369])))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if b9 == 0 {
		goto bf
	}
	er = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, b, b8)
	a = m.M
	E = er
bg:
	if E != 0 {
		goto bh
	}
	g = f
	h = e
	k = 555
	goto a
a0:
	b0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto a1
	}
	g = f
	h = e
	k = 551
	goto a
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 == 0 {
		cx = Y
		goto W
	}
	goto d
bf:
	es = m.Env.PyObject_GetAttr(m, b, b8)
	a = m.M
	E = es
	goto bg
bh:
	ca = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	et = m.G5
	if E == et {
		goto d
	}
	eu = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[369])))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ev)+72))
	if cd == 0 {
		goto bi
	}
	ew = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, b, cc)
	a = m.M
	x = ew
bj:
	if x != 0 {
		goto bk
	}
	g = f
	h = e
	k = 556
	goto a
bi:
	ex = m.Env.PyObject_GetAttr(m, b, cc)
	a = m.M
	x = ex
	goto bj
bk:
	y = Fn6461(m, x, f, 1)
	a = m.M
	if y == 0 {
		F = x
		J = f
		K = e
		L = 0
		N = 556
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto Y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ey = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[369])))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ez)+76))
	if ch == 0 {
		goto bl
	}
	eA = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, y)
	a = m.M
	ci = eA
bm:
	if 0 <= ci {
		goto bn
	}
	aa = y
	ab = 556
	goto V
bl:
	eB = m.Env.PyObject_SetAttr(m, b, cg, y)
	a = m.M
	ci = eB
	goto bm
bn:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ck
	if ck != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	eC = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[369])))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cm == 0 {
		goto bo
	}
	eE = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	q = eE
bp:
	if q != 0 {
		goto bq
	}
	g = f
	h = e
	k = 557
	goto a
bo:
	eF = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	q = eF
	goto bp
bq:
	eG = m.G12
	if q == eG {
		goto aa
	}
	eH = m.G11
	if q == eH {
		goto aa
	}
	eI = m.G5
	if q != eI {
		goto br
	}
aa:
	eJ = m.G12
	co = base.B2i32(q == eJ)
bs:
	cp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cp {
		goto ab
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cq
	if cq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	if co != 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cr {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 1
bt:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cs
	eK = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	Z = m.Env.PyObject_VectorcallMethod(m, eL, c+56, int32(-2147483647), cs)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ct {
		goto ac
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	if cu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ac:
	if Z != 0 {
		goto bu
	}
	g = f
	h = e
	k = 558
	goto a
br:
	cn = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cn {
		co = cn
		goto bs
	}
	aa = q
	ab = 557
	goto V
bu:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cw
	if cw != 0 {
		goto d
	}
	cx = Z
	goto W
be:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	ac = f
	aC = f
	aD = cz
	ad = e
	goto B
aC:
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = 0
	aC = g
	aD = eM
	ad = h
	goto B
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, b, bk, eb, aT, aU, bl, aV, bm, ec, ed, bn, ee, bo, ef, bp int32
	var aW, eg, aE, eh, ei, ej, aF, bq, br, aG, bs, aX, aY, bt, ek, bu int32
	var el, bv, aH, bw, R, em, aZ, en, ak, bx, S, eo, by, bz, bA, ep int32
	var eq, er, aI, bB, bC, bD, bE, es, et, eu, bF, n, ev, bG, ew, bH int32
	var ex, ey, h, bI, al, bJ, bK, bL, ez, a0, eA, am, bM, bN, eB, eC int32
	var eD, bO, o, eE, bP, eF, bQ, eG, eH, y, aJ, bR, bS, eI, eJ, z int32
	var bT, bU, eK, eL, a1, a2, bV, bW, bX, bY, bZ, b0, A, s, a3, eM int32
	var eN, B, b1, aK, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, e int32
	var cd, a4, eO, eP, T, ce, cf, cg, c, ch, ci, cj, ck, eQ, a5, a6 int32
	var cl, cm, eR, cn, aL, i, a7, co, j, eS, d, cp, cq, eT, eU, cr int32
	var cs, aM, ct, eV, cu, a8, cv, cw, an, eW, eX, eY, eZ, cx, cy, cz int32
	var e0, e1, e2, aN, cA, a9, cB, ba, cC, cD, ao, ap, cE, cF, g, cG int32
	var cH, e3, bb, C, aq, e4, e5, cI, cJ, cK, cL, cM, f, t, cN, cO int32
	var cP, cQ, cR, e6, e7, p, cS, cT, cU, aO, cV, e8, e9, cW, cX, cY int32
	var fa, fb, bc, bd, be, cZ, c0, fc, bf, fd, ar, c1, c2, fe, ff, fg int32
	var c3, q, fh, fi, bg, bh, c4, c5, c6, c7, c8, as, U, c9, da, db int32
	var dc, dd, de, df, k, dg, dh, di, dj, dk, aP, dl, dm, dn, do, dp int32
	var V, W, X, Y, Z, aa, ab, ac, dq, dr, ds, dt, du, fj, dv, dw int32
	var fk, fl, fm, u, v, w, x, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, ad, ae, af, ag, ah, ai, aj, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, bi, D, E, F, G, H, I, J, dR, dS, at, au, av, aw int32
	var aQ, K, dT, dU, dV, bj, ax, ay, az, aA, aB, dW, dX, L, N, O int32
	var P, Q, dY, dZ, d0, d1, d2, d3, d4, d5, r, l, aR, d6, d7, aS int32
	var d8, d9, aC, aD int32
	var fn int64
	_, _, _, _, _, _ = ej, eo, er, eZ, e2, fm
	ea = m.G0
	b = ea - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bk = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	fn = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[372])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fn
	if l3 == 0 {
		goto x
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < 0 {
		goto i
	}
	if aT == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 7029
	eo = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ak
	}
	by = S + 7248
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto am
	}
	bz = 2
an:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto ao
	}
	bA = S + 24961
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	ep = m.G10
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, S+94797, b)
	a = m.M
c:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aI == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
j:
	bD = m.G1
	Fn6578(m, bD+7005, 552, bD+2443)
	a = m.M
	aC = 0
	aD = b
d:
	m.G0 = aD + 128
	return aC
a:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if aR == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d7
	if d7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if aS == 0 {
		aC = r
		aD = l
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < d8 {
		aC = r
		aD = l
		goto d
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = d9
	if d9 != 0 {
		aC = r
		aD = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aC = r
	aD = l
	goto d
A:
	d5 = m.G1
	Fn6578(m, d5+7005, d4, d5+2443)
	a = m.M
	r = 0
	l = b
	goto a
B:
	d4 = 554
	goto A
l:
	ev = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[373])))
	ew = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ew)+72))
	if bH == 0 {
		goto aq
	}
	ex = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	h = ex
ar:
	bI = 0
	if h != 0 {
		goto as
	}
	al = 0
	V = bI
	W = n
	X = al
	Y = al
	Z = al
	aa = 554
	ab = al
	ac = al
m:
	dq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dq {
		ad = V
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ac
		goto e
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dr
	if dr != 0 {
		ad = V
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ac
		goto e
	}
	dA = V
	dB = W
	dC = X
	dD = Y
	dE = Z
	dF = aa
	dG = ab
	dH = ac
at:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	ad = dA
	ae = dC
	af = dD
	ag = dE
	ah = dF
	ai = dG
	aj = dH
e:
	if ai == 0 {
		at = ad
		au = ae
		av = af
		aw = ag
		aQ = ah
		K = aj
		goto n
	}
	D = ad
	E = ae
	F = af
	G = ag
	H = ah
	I = ai
	J = aj
f:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		at = D
		au = E
		av = F
		aw = G
		aQ = H
		K = J
		goto n
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		at = D
		au = E
		av = F
		aw = G
		aQ = H
		K = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	at = D
	au = E
	av = F
	aw = G
	aQ = H
	K = J
n:
	if K == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	dV = m.G1
	Fn6578(m, dV+7005, aQ, dV+2443)
	a = m.M
	bj = 0
	if at == bj {
		L = bj
		N = b
		O = au
		P = av
		Q = aw
		goto p
	}
	ax = at
	ay = bj
	az = au
	aA = av
	aB = aw
C:
	dW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dW {
		L = ay
		N = b
		O = az
		P = aA
		Q = aB
		goto p
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dX
	if dX != 0 {
		L = ay
		N = b
		O = az
		P = aA
		Q = aB
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	L = ay
	N = b
	O = az
	P = aA
	Q = aB
p:
	if Q == 0 {
		goto q
	}
	dY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dY {
		goto q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dZ
	if dZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d0 {
		goto r
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d1
	if d1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	if P == 0 {
		r = L
		l = N
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		r = L
		l = N
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		r = L
		l = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	r = L
	l = N
	goto a
au:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto av
	}
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bE, et)
	a = m.M
	if eu == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bF = Fn6571(m, aZ)
	a = m.M
	if bF == 0 {
		goto B
	}
	n = bF
	goto l
g:
	bw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[374])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[375])))
	en = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, em, aZ, en)
	a = m.M
	if ak == 0 {
		goto au
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bx {
		n = ak
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + 1
	n = ak
	goto l
x:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto D
	case 1:
		goto aw
	default:
		goto aj
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bq {
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = br
	if br != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto c
y:
	ec = m.G1
	ed = Fn6669(m, l3, l1+l2<<2, b+112, b+104, l2, aT, ec+7029)
	a = m.M
	if ed < 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bn != 0 {
		aW = bn
		goto ax
	}
	ee = m.G5
	bo = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < bo {
		goto ay
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = bo + 1
ay:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	aW = bp
ax:
	if l2 != 0 {
		aH = aW
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eg != 0 {
		aH = aW
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 7029
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 95378
	eh = m.G10
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, aE+94797, b+80)
	a = m.M
	goto i
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bm {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bm + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	goto y
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bl {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bl + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	goto z
D:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bt + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if aX != 0 {
		aH = aX
		goto g
	}
	ek = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < bu {
		goto aC
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = bu + 1
aC:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	aH = bv
	goto g
aw:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bs + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	aX = aG
	goto D
ak:
	by = S + 7675
	goto al
am:
	bz = 1
	goto an
ao:
	bA = S + 95378
	goto ap
aq:
	ey = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	h = ey
	goto ar
E:
	bi = 0
	D = bi
	E = bi
	F = dO
	G = bi
	H = dP
	I = h
	J = dQ
	goto f
F:
	dN = 0
	dO = dN
	dP = 556
	dQ = dN
	goto E
G:
	dM = m.G1
	Fn6578(m, dM+7005, dI, dM+2443)
	a = m.M
	ax = e
	ay = 0
	az = dJ
	aA = dK
	aB = dL
	goto C
b:
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if dx <= 1073741823 {
		goto aE
	}
	ad = e
	ae = v
	af = w
	ag = c
	ah = x
	ai = c
	aj = 0
	goto e
H:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dt {
		goto I
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = du
	if du != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	fj = Fn6689(m)
	a = m.M
	if fj != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dv = m.G1
	if C != 0 {
		goto aG
	}
	dw = 24961
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv + dw
	fk = m.G24
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, dv+48057, b+64)
	a = m.M
aF:
	D = e
	E = j
	F = i
	G = c
	H = 561
	I = c
	J = C
	goto f
s:
	dI = 563
	dJ = be
	dK = bd
	dL = c
	goto G
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bL = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[374])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[375])))
	eA = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, ez, a0, eA)
	a = m.M
	if am == 0 {
		goto aI
	}
	bM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bM {
		o = am
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bM + 1
	o = am
K:
	eE = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[376])))
	eF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bQ == 0 {
		goto aJ
	}
	eG = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, o, bP)
	a = m.M
	y = eG
aK:
	if y != 0 {
		goto aL
	}
	aJ = 0
	V = bI
	W = o
	X = aJ
	Y = aJ
	Z = aJ
	aa = 556
	ab = h
	ac = aJ
	goto m
aI:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aM
	}
	eB = m.G15
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bN, eC)
	a = m.M
	if eD == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bO = Fn6571(m, a0)
	a = m.M
	if bO == 0 {
		goto F
	}
	o = bO
	goto K
aJ:
	eH = m.Env.PyObject_GetAttr(m, o, bP)
	a = m.M
	y = eH
	goto aK
aL:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[377])))
	z = m.Env.PyNumber_Add(m, y, eJ)
	a = m.M
	if z == 0 {
		dO = 0
		dP = 556
		dQ = y
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bT {
		goto M
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	eK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eL = m.G21
	if eK == eL {
		goto aN
	}
	bZ = b + 112 | 4
	b0 = -2147483647
	A = h
	s = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	a3 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eN
	B = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[380])))
	if B == 0 {
		goto aP
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b1 + 1
aQ:
	aK = m.Env.PyObject_Vectorcall(m, A, bZ, b0, B)
	a = m.M
	if s == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto O
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		goto P
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if aK != 0 {
		goto aR
	}
	ca = m.G1
	Fn6578(m, ca+7005, 554, ca+2443)
	a = m.M
	r = 0
	l = b
	goto a
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
aS:
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
aT:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = b + 112
	b0 = 2
	A = a1
	s = a2
	goto aO
R:
	do = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < do {
		goto S
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dp
	if dp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	V = dn
	W = dg
	X = dl
	Y = dh
	Z = dm
	aa = di
	ab = dj
	ac = dk
	goto m
aP:
	df = 554
	k = 0
	if s == k {
		V = k
		W = z
		X = k
		Y = k
		Z = k
		aa = df
		ab = A
		ac = k
		goto m
	}
	dg = z
	dh = k
	di = df
	dj = A
	dk = k
	aP = s
	dl = k
	dm = k
	dn = k
	goto R
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
T:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		d4 = 559
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cd + 1
aU:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	T = m.Env.PyObject_VectorcallMethod(m, eP, b+112, int32(-2147483647), a4)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if T == 0 {
		cg = 0
		dI = 560
		dJ = cg
		dK = cg
		dL = a4
		goto G
	}
	c = m.Env.PySequence_List(m, T)
	a = m.M
	if c == 0 {
		ch = 0
		u = T
		v = ch
		w = ch
		x = 560
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
V:
	ck = 0
	eQ = m.Env.PyList_Sort(m, c)
	a = m.M
	if !(ck <= eQ) {
		a5 = 0
		D = e
		E = a5
		F = a5
		G = a5
		H = 560
		I = c
		J = ck
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		cm = a6
		goto aV
	}
	cl = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aV:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= eR {
		goto aW
	}
	cn = 0
	bc = cm
	bd = cn
	be = cn
aX:
	if 1073741823 < bc {
		goto W
	}
	cZ = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	c0 = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[374])))
	bf = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[382])))
	fd = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, fc, bf, fd)
	a = m.M
	if ar == 0 {
		goto aY
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		q = ar
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = c1 + 1
	q = ar
X:
	fh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fi = m.G21
	if fh == fi {
		goto aZ
	}
	c8 = b + 116
	as = q
	U = 0
	c9 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	da = Fn6570(m, as, c8, c9)
	a = m.M
	if U == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		goto u
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Y:
	if da == 0 {
		goto s
	}
	ax = e
	ay = da
	az = be
	aA = bd
	aB = c
	goto C
aW:
	aL = 0
	i = aL
	a7 = aL
	co = aL
	j = aL
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = *(*int32)(unsafe.Add(a, uint32(eS+a7)))
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cp + 1
a2:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eT = m.G31
	if cq == eT {
		goto a3
	}
	eU = m.G30
	if cq != eU {
		goto a4
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr != 2 {
		an = cr
		goto Z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ct {
		cu = cs
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ct + 1
	eV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eV
a5:
	a8 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cv <= 1073741823 {
		ba = a8
		cC = cv
		cD = aM
		goto aa
	}
	ao = a8
	ap = aM
ab:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		f = ao
		t = ap
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cK = d
		cL = ao
		cM = ap
		goto ac
	}
	f = ao
	t = ap
h:
	if j == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto v
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if i == 0 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cR + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	p = m.Env.PyObject_VectorcallMethod(m, e7, b+112, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ad:
	if p != 0 {
		goto a7
	}
	D = e
	E = t
	F = f
	G = c
	H = 562
	I = c
	J = 0
	goto f
a8:
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = fb
	bd = f
	be = t
	goto aX
ac:
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	f = cL
	t = cM
	goto h
a4:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto a9
	}
	u = d
	v = j
	w = i
	x = 561
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cC + 1
	ao = ba
	ap = cD
	goto ab
ba:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cA + 1
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= cB {
		ao = a9
		ap = aN
		goto ab
	}
	ba = a9
	cC = cB
	cD = aN
	goto aa
Z:
	if an < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	eW = m.G1
	eX = m.G24
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, eW+94881, b+32)
	a = m.M
	u = d
	v = j
	w = i
	x = 561
	goto b
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 2 {
		goto ba
	}
	an = cw
	goto Z
bc:
	cx = 561
	if an < 0 {
		u = d
		v = j
		w = i
		x = cx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	cy = m.G1
	if an == 1 {
		goto bd
	}
	cz = 24961
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy + cz
	e0 = m.G24
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, cy+48057, b+48)
	a = m.M
	u = d
	v = j
	w = i
	x = cx
	goto b
bd:
	cz = 95378
	goto be
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(e3)+112))
	C = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if C == 0 {
		ds = 0
		goto H
	}
	aq = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if aq == 0 {
		ds = 1
		goto H
	}
	e4 = m.T0[bb].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	e5 = Fn6684(m, e4, 2)
	a = m.M
	if !(0 <= e5) {
		dg = aq
		dh = i
		di = 561
		dj = c
		dk = C
		aP = g
		dl = j
		dm = c
		dn = e
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		f = aq
		t = C
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		f = aq
		t = C
		goto h
	}
	cK = g
	cL = aq
	cM = C
	goto ac
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cU <= aO {
		goto af
	}
	if aO <= cU>>1 {
		goto af
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cV + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e8+aO<<2))) = p
bg:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto ag
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	cY = co + 1
	fa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY < fa {
		i = f
		a7 = a7 + 4
		co = cY
		j = t
		goto a1
	}
	goto a8
af:
	e9 = m.Env.PyList_Append(m, e, p)
	a = m.M
	if e9 != -1 {
		goto bg
	}
	u = p
	v = t
	w = f
	x = 562
	goto b
aY:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bh
	}
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, c2, ff)
	a = m.M
	if fg == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c3 = Fn6571(m, bf)
	a = m.M
	if c3 == 0 {
		goto s
	}
	q = c3
	goto X
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < c4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = c4 + 1
bi:
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c5 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c5 + 1
bj:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	c8 = b + 112
	as = bg
	U = bh
	c9 = 2
	goto a0
aG:
	dw = 95378
	goto aH
aE:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dy
	dz = 0
	if dy != 0 {
		ad = e
		ae = v
		af = w
		ag = c
		ah = x
		ai = c
		aj = dz
		goto e
	}
	dA = e
	dB = u
	dC = v
	dD = w
	dE = c
	dF = x
	dG = c
	dH = dz
	goto at
}
func Fn7317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, db, b, dc, ao, ap, aH, aq, dd, de, q, Q, df, dg, dh, R int32
	var aI, l, S, aJ, di, ar, dj, G, aK, T, dk, dl, dm, aL, aM, aN int32
	var dn, do, dp, aO, aP, j, dq, dr, U, as, aQ, aR, aS, aT, aU, aV int32
	var H, aW, ds, dt, aX, du, V, aY, aZ, a0, a1, n, dv, a2, a3, r int32
	var dw, a4, a5, a6, c, a7, dx, a8, a9, s, ba, bb, bc, W, dy, t int32
	var bd, dz, X, Y, be, bf, bg, bh, I, y, bi, bj, at, Z, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, J, dA, au, u, dB, bt, av, bu, aw int32
	var bv, dC, aa, d, e, bw, dD, ax, dE, K, bx, by, dF, dG, dH, ay int32
	var v, dI, bz, dJ, bA, dK, dL, i, bB, bC, dM, bD, dN, bE, dO, dP int32
	var w, dQ, dR, z, L, bF, bG, az, aA, bH, bI, o, x, ab, ac, bJ int32
	var p, bK, bL, bM, bN, bO, bP, bQ, dS, bR, dT, bS, dU, dV, A, bT int32
	var bU, bV, ad, aB, bW, bX, bY, bZ, b0, b1, dW, b2, dX, b3, dY, dZ int32
	var d0, b4, d1, d2, d3, d4, B, b5, b6, b7, b8, d5, d6, aC, b9, ca int32
	var d7, d8, ae, cb, cc, af, cd, ce, ag, cf, cg, ch, C, D, E, F int32
	var d9, ci, ea, eb, ec, cj, ed, ee, ef, eg, h, ck, cl, cm, cn, eh int32
	var ei, ej, ek, el, aD, co, cp, em, aE, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, ah, cz, cA, cB, cC, cD, cE, cF, en, cG, eo, cH, ep, eq int32
	var g, cI, cJ, cK, er, es, N, cL, aF, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, ai, cW, cX, cY, cZ, aj, c0, c1, f, ak, c2, c3, O int32
	var al, c4, c5, am, c6, c7, c8, k, an, c9, da, P int32
	var et int64
	_, _ = dh, dm
	aG = 0
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dc = m.G1
	et = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	if l3 == aG {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 56666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 95378
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, T+94797, b)
	a = m.M
b:
	aP = m.G1
	Fn7008(m, aP+56638, 865, aP+4278)
	a = m.M
	P = 0
g:
	m.G0 = b + 80
	return P
c:
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an == 0 {
		P = k
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		P = k
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		P = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	P = k
	goto g
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if am == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	c8 = m.G1
	Fn7008(m, c8+56638, O, c8+4278)
	a = m.M
	k = 0
	goto c
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak == 0 {
		O = f
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c2 {
		O = f
		goto e
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c3
	if c3 != 0 {
		O = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = f
	goto e
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	ch = m.G1
	Fn7008(m, ch+56638, 868, ch+4278)
	a = m.M
	Fn7209(m, J, b+72, b+76, b+68)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == 0 {
		goto m
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+64))
	if ci != 0 {
		goto ag
	}
	ea = m.Env.PyObject_Call(m, c, F, int32(0))
	a = m.M
	h = ea
I:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto K
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	if h == 0 {
		goto m
	}
	eh = m.G12
	if h == eh {
		goto L
	}
	ei = m.G11
	if h == ei {
		goto L
	}
	ej = m.G5
	if h != ej {
		goto ah
	}
L:
	ek = m.G12
	aD = base.B2i32(h == ek)
ai:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto M
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if aD < 0 {
		goto m
	}
	if aD != 0 {
		goto aj
	}
	em = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn7032(m, em, C, D, E)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
m:
	cV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aa
	if ai == 0 {
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto n
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto o
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aj = 867
	if e == 0 {
		f = aj
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c0 {
		f = aj
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c1
	if c1 != 0 {
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = aj
	goto a
f:
	f = 867
	goto a
p:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dr = m.G21
	if dq == dr {
		goto ak
	}
	aU = b + 60
	aV = 0
	H = j
	aW = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ds = m.G67
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	aX = 0
	du = Fn7000(m, H, aU, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == aX {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto N
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	if a1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n != 0 {
		goto am
	}
	O = 867
	goto e
an:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ao
	}
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, aN, do)
	a = m.M
	if dp == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aO = Fn7015(m, ar)
	a = m.M
	if aO != 0 {
		j = aO
		goto p
	}
	goto f
ap:
	if q == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
r:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	aJ = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[385])))
	ar = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[386])))
	dj = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, di, ar, dj)
	a = m.M
	if G == S {
		goto an
	}
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		j = G
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	j = G
	goto p
G:
	if l2 != 1 {
		goto af
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	l = R
	goto r
H:
	aq = 0
	dd = m.G1
	de = Fn7196(m, l3, l1+l2<<2, b+56, aq, b+52, l2, ao, dd+56666, aq)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if de < aq {
		goto ap
	}
	if l2 != 0 {
		l = q
		goto r
	}
	if q != 0 {
		l = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 56666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 95378
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+94797, b+32)
	a = m.M
	goto b
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	goto H
ak:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aQ + 1
as:
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto O
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	aU = b + 56
	aV = U
	H = as
	aW = 2
	goto al
am:
	dv = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[387])))
	r = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if r == 0 {
		goto au
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+136))
	if a4 != 0 {
		goto av
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		c = r
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
	c = r
P:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	dx = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[388])))
	s = m.Env.X_PyType_Lookup(m, a8, a9)
	a = m.M
	if s == a7 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+136))
	if bb != 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	t = s
	bd = ba
az:
	dz = m.G21
	if bd == dz {
		goto aA
	}
	I = t
	y = 0
	bi = b + 60
	bj = -2147483648
aB:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	Z = Fn7000(m, I, bi, bj, at)
	a = m.M
	if y == at {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bo
	if Z == bo {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto S
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(J)+92))
	au = dA
aC:
	u = *(*int32)(unsafe.Add(a, uint32(au)))
	if u == 0 {
		goto aD
	}
	dB = m.G5
	if u != dB {
		goto aE
	}
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bt != 0 {
		au = bt
		goto aC
	}
	av = 0
	aa = av
	d = av
	e = av
aF:
	bw = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[385])))
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[389])))
	dE = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dD, ax, dE)
	a = m.M
	if K == 0 {
		goto aG
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	v = K
aI:
	dI = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[390])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bA == 0 {
		goto aJ
	}
	dK = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, v, bz)
	a = m.M
	i = dK
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	if i == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		goto T
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
T:
	dM = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[391])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bE == 0 {
		goto aL
	}
	dO = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, l, bD)
	a = m.M
	w = dO
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if w == 0 {
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = m.G21
	if dQ == dR {
		goto aN
	}
	o = 0
	x = i
	ab = b + 60
	ac = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bJ = 0
	p = Fn7000(m, x, ab, ac, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	if o == bJ {
		goto v
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto U
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	if p == bQ {
		goto d
	}
	dS = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[392])))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bS == 0 {
		goto aO
	}
	dU = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, p, bR)
	a = m.M
	A = dU
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	if ad == aB {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	dW = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[393])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dX)+64))
	if b3 != 0 {
		goto aQ
	}
	dY = m.Env.PyObject_Call(m, c, b2, int32(0))
	a = m.M
	B = dY
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if B == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		k = A
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		k = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = A
	goto c
au:
	d7 = m.G4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetObject(m, d8, a3)
	a = m.M
	goto f
av:
	a6 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, r, n, a2)
	a = m.M
	if a6 == 0 {
		goto f
	}
	c = a6
	goto P
t:
	aC = 867
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		f = aC
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		f = aC
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aC
	goto a
aw:
	d5 = m.G4
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetObject(m, d6, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto t
ax:
	W = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, s, n, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	if W == 0 {
		goto t
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = W
	bd = dy
	goto az
aA:
	X = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < be {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = be + 1
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto Z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	I = Y
	y = X
	bi = b + 56
	bj = 1
	goto aB
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bu + 1
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bv {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv + 1
aU:
	dC = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	aa = u
	d = aw
	e = dC
	goto aF
aG:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aa
	}
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, by, dG)
	a = m.M
	if dH != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto d
aa:
	ay = Fn7015(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if ay == 0 {
		goto d
	}
	v = ay
	goto aI
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aJ:
	dL = m.Env.PyObject_GetAttr(m, v, bz)
	a = m.M
	i = dL
	goto aK
aL:
	dP = m.Env.PyObject_GetAttr(m, l, bD)
	a = m.M
	w = dP
	goto aM
aN:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
aW:
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	az = 2
	aA = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		o = L
		x = z
		ab = aA
		ac = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = L
	x = z
	ab = aA
	ac = az
	goto u
aO:
	dV = m.Env.PyObject_GetAttr(m, p, bR)
	a = m.M
	A = dV
	goto aP
aQ:
	dZ = m.G1
	d0 = m.Env.Py_EnterRecursiveCall(m, dZ+12646)
	a = m.M
	if d0 != 0 {
		goto ab
	}
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b4 != 0 {
		B = b4
		goto X
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 != 0 {
		goto ab
	}
	d2 = m.G1
	d3 = m.G14
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	m.Env.PyErr_SetString(m, d4, d2+45831)
	a = m.M
ab:
	B = 0
	goto X
ag:
	eb = m.G1
	ec = m.Env.Py_EnterRecursiveCall(m, eb+12646)
	a = m.M
	if ec != 0 {
		goto ac
	}
	cj = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, c, F, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cj != 0 {
		h = cj
		goto I
	}
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed != 0 {
		goto ac
	}
	ee = m.G1
	ef = m.G14
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+45831)
	a = m.M
ac:
	h = 0
	goto I
ah:
	el = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aD = el
	goto ai
aj:
	if C == 0 {
		goto z
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	if D == cs {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if E == cv {
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cw {
		goto B
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cx
	if cx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	cy = *(*int32)(unsafe.Add(a, uint32(J)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aa
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	if ah == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	if d == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	en = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[394])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cH == 0 {
		goto aY
	}
	ep = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	g = ep
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	cI = 869
	if g == 0 {
		f = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
a0:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	N = m.Env.PyObject_VectorcallMethod(m, es, b+56, int32(-2147483647), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if cL < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
F:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	if N == cP {
		f = cI
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cQ {
		goto ad
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cR
	if cR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	cS = m.G5
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < cT {
		k = cS
		goto c
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = cT + 1
	k = cU
	goto c
aY:
	eq = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	g = eq
	goto aZ
a1:
	aF = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cN = aF
a3:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto F
a2:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM
	goto a3
}
func Fn8569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, cX, b, g, B, S, as, at, aP, au, aQ, cY, cZ, aR, c0, aS int32
	var c1, aT, T, aU, c2, aV, c3, aW, U, aX, c4, aY, c5, aZ, V, a0 int32
	var c6, a1, c7, a2, W, a3, c8, a4, c9, a5, X, a6, da, a7, db, a8 int32
	var Y, a9, dc, ba, dd, bb, Z, bc, de, bd, df, be, aa, bf, dg, bg int32
	var dh, bh, ab, di, av, dj, aw, bi, ax, bj, dk, bk, dl, dm, dn, C int32
	var do, bl, dp, bm, dq, dr, ds, D, dt, bn, bo, du, bp, dv, dw, bq int32
	var ay, dx, dy, dz, dA, br, dB, az, aA, ac, ad, dC, dD, dE, o, h int32
	var p, q, r, I, s, J, K, E, bs, bt, dF, dG, dH, dI, bu, bv int32
	var dJ, dK, dL, dM, bw, bx, dN, dO, dP, dQ, by, bz, dR, dS, dT, dU int32
	var bA, bB, dV, dW, dX, dY, dZ, d0, d1, d2, bC, d3, d4, bD, d5, d6 int32
	var d7, d8, x, d9, bE, ea, bF, eb, ec, t, ed, bG, bH, ee, ef, aB int32
	var aC, bI, bJ, bK, bL, L, bM, bN, aD, bO, bP, bQ, bR, bS, eg, aE int32
	var eh, N, bT, bU, ei, ej, ek, el, em, bV, aF, en, bW, eo, bX, ep int32
	var d, c, y, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aG, eO, eP, eQ, eR int32
	var eS, eT, bY, eU, eV, k, bZ, b0, b1, eW, eX, b2, b3, aH, b4, b5 int32
	var b6, O, l, b7, eY, eZ, b8, b9, ca, ae, e0, cb, aI, i, af, u int32
	var n, e1, e2, cc, e3, aJ, cd, aK, ce, cf, aL, aM, cg, ch, e4, e5 int32
	var e6, ci, cj, ck, cl, cm, ag, F, cn, co, cp, e7, e8, ah, cq, cr int32
	var cs, ct, cu, cv, ai, aj, ak, cw, cx, al, am, cy, G, H, cz, cA int32
	var cB, cC, an, cD, cE, e, f, cF, v, w, j, cG, cH, cI, z, A int32
	var cJ, cK, aN, ao, cL, cM, cN, cO, cP, cQ, ap, e9, fa, fb, aq, aO int32
	var ar, cR, cS, cT, cU, cV, cW, P int32
	var Q, fc, fd, fe, ff, fg, fh int64
	_, _ = dE, fb
	R = 0
	cX = m.G0
	b = cX - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == R {
		P = R
		goto e
	}
	B = m.G1
	fc = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	if l3 == 0 {
		goto p
	}
	S = 0
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < S {
		aq = S
		goto h
	}
	if as == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 39819
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 24961
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ad+94797, b)
	a = m.M
	aq = 0
h:
	aO = aq
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(b+112+aO)))
	if ar == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cT = aO + 4
	if cT != 44 {
		aO = cT
		goto Y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	if cV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	cW = m.G1
	Fn8530(m, cW+39814, 119, cW+3810)
	a = m.M
	P = R
e:
	m.G0 = b + 160
	return P
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 39819
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 24961
	e9 = m.G10
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, ap+94797, b+32)
	a = m.M
	aq = S
	goto h
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bt + 1
Z:
	dF = m.G12
	if o == dF {
		goto u
	}
	dG = m.G11
	if o == dG {
		goto u
	}
	dH = m.G5
	if o != dH {
		goto aa
	}
u:
	dI = m.G12
	bv = base.B2i32(o == dI)
ab:
	if bv != 0 {
		goto c
	}
	dJ = m.G12
	if q == dJ {
		goto v
	}
	dK = m.G11
	if q == dK {
		goto v
	}
	dL = m.G5
	if q != dL {
		goto ac
	}
v:
	dM = m.G12
	bx = base.B2i32(q == dM)
ad:
	if bx == 0 {
		goto c
	}
	dN = m.G12
	if r == dN {
		goto w
	}
	dO = m.G11
	if r == dO {
		goto w
	}
	dP = m.G5
	if r != dP {
		goto ae
	}
w:
	dQ = m.G12
	bz = base.B2i32(r == dQ)
af:
	if bz == 0 {
		goto c
	}
	dR = m.G12
	if p == dR {
		goto x
	}
	dS = m.G11
	if p == dS {
		goto x
	}
	dT = m.G5
	if p != dT {
		goto ag
	}
x:
	dU = m.G12
	bB = base.B2i32(p == dU)
ah:
	dV = m.G5
	if K != dV {
		goto c
	}
	dW = m.G5
	if J != dW {
		goto c
	}
	dX = m.G5
	if I != dX {
		goto c
	}
	dY = m.G5
	if h != dY {
		goto c
	}
	if bB == 0 {
		goto c
	}
	dZ = m.G12
	if s == dZ {
		goto y
	}
	d0 = m.G11
	if s == d0 {
		goto y
	}
	d1 = m.G5
	if s != d1 {
		goto ai
	}
y:
	d2 = m.G12
	bD = base.B2i32(s == d2)
aj:
	if bD != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d5 != 0 {
		goto j
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[402])))
	d8 = m.G5
	x = Fn8527(m, d7)
	a = m.M
	if x != 0 {
		goto ak
	}
	e = 170
	f = d8
a:
	cF = m.G1
	Fn8530(m, cF+39814, e, cF+3810)
	a = m.M
	z = f
	A = 0
d:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aN = 0
al:
	ao = *(*int32)(unsafe.Add(a, uint32(b+112+aN)))
	if ao == 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cL {
		goto k
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cM
	if cM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	cN = aN + 4
	if cN != 44 {
		aN = cN
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		P = A
		goto e
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		P = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	P = A
	goto e
p:
	if l2 != 2 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bi {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bj + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	dk = m.G11
	bk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bk {
		goto ao
	}
	dl = m.G11
	*(*int32)(unsafe.Add(a, uint32(dl))) = bk + 1
ao:
	dm = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dm
	dn = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(dn)))
	if C < 1073741824 {
		goto ap
	}
	do = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
aq:
	dp = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
A:
	dr = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dr
	ds = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(ds)))
	if D < 1073741824 {
		goto ar
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dt
as:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
	du = *(*int32)(unsafe.Add(a, uint32(bo)))
	ay = du
at:
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dx
	if 1073741823 < ay {
		goto B
	}
	dy = m.G5
	*(*int32)(unsafe.Add(a, uint32(dy))) = ay + 1
B:
	dz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dz
	dA = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < br {
		goto au
	}
	dB = m.G11
	*(*int32)(unsafe.Add(a, uint32(dB))) = br + 1
au:
	az = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = az
	aA = m.G12
	ac = m.G5
	o = az
	h = ac
	p = aA
	q = aA
	r = aA
	I = ac
	s = az
	J = ac
	K = ac
	goto f
q:
	cY = m.G1
	cZ = Fn8570(m, l3, l1+l2<<2, b+64, g, b+112, l2, as, cY+39819, 1)
	a = m.M
	if cZ < 0 {
		aq = S
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aR != 0 {
		T = aR
		goto av
	}
	c0 = m.G11
	aS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aS {
		goto aw
	}
	c1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS + 1
aw:
	aT = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	T = aT
av:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aU != 0 {
		U = aU
		goto ax
	}
	c2 = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < aV {
		goto ay
	}
	c3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c3))) = aV + 1
ay:
	aW = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aW
	U = aW
ax:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX != 0 {
		V = aX
		goto az
	}
	c4 = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aY {
		goto aA
	}
	c5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c5))) = aY + 1
aA:
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	V = aZ
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a0 != 0 {
		W = a0
		goto aB
	}
	c6 = m.G12
	a1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < a1 {
		goto aC
	}
	c7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c7))) = a1 + 1
aC:
	a2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	W = a2
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 != 0 {
		X = a3
		goto aD
	}
	c8 = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < a4 {
		goto aE
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4 + 1
aE:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	X = a5
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a6 != 0 {
		Y = a6
		goto aF
	}
	da = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < a7 {
		goto aG
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = a7 + 1
aG:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a8
	Y = a8
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a9 != 0 {
		Z = a9
		goto aH
	}
	dc = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < ba {
		goto aI
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = ba + 1
aI:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	Z = bb
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bc != 0 {
		aa = bc
		goto aJ
	}
	de = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bd {
		goto aK
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bd + 1
aK:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	aa = be
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bf != 0 {
		ab = bf
		goto aL
	}
	dg = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < bg {
		goto aM
	}
	dh = m.G11
	*(*int32)(unsafe.Add(a, uint32(dh))) = bg + 1
aM:
	bh = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bh
	ab = bh
aL:
	if 1 < uint32(l2) {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if di == 0 {
		cQ = l2
		goto t
	}
	av = l2 + 1
	if av == 2 {
		o = T
		h = X
		p = W
		q = U
		r = V
		I = Y
		s = ab
		J = Z
		K = aa
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b+112+av<<2)))
	if dj == 0 {
		cQ = av
		goto t
	}
	o = T
	h = X
	p = W
	q = U
	r = V
	I = Y
	s = ab
	J = Z
	K = aa
	goto f
r:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto q
W:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aP + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	goto r
aP:
	bm = m.G12
	*(*int32)(unsafe.Add(a, uint32(bm))) = C + 2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	if 1073741821 < C {
		goto A
	}
	dq = m.G12
	*(*int32)(unsafe.Add(a, uint32(dq))) = C + 3
	goto A
ap:
	bl = m.G12
	*(*int32)(unsafe.Add(a, uint32(bl))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	if C != 1073741823 {
		goto aP
	}
	goto aq
aQ:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = D + 2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	if D < 1073741822 {
		goto aR
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dv
	goto B
ar:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	if D != 1073741823 {
		goto aQ
	}
	goto as
aR:
	dw = m.G5
	bq = D + 3
	*(*int32)(unsafe.Add(a, uint32(dw))) = bq
	ay = bq
	goto at
b:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cI = m.G1
	Fn8530(m, cI+39814, w, cI+3810)
	a = m.M
	z = v
	A = 0
	goto d
aa:
	bu = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bu {
		bv = bu
		goto ab
	}
	e = 166
	f = h
	goto a
D:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		e = an
		f = d
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		e = an
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = an
	f = d
	goto a
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G30
	if b7 == eY {
		goto aS
	}
	eZ = m.G31
	if b7 != eZ {
		goto aT
	}
aS:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		aI = b8
		i = l
		af = b8
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
	ca = 0
	aI = ca
	i = l
	af = ca
F:
	u = aI
	n = 0
l:
	if af != 0 {
		goto aU
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e2 = m.G30
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e1 != e2 {
		goto aV
	}
	if cc <= u {
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e3+u<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cd < 1073741824 {
		cf = cd
		aL = aJ
		goto G
	}
	aM = aJ
H:
	ag = u + 1
	F = aM
aW:
	if n == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cp + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ah = m.Env.PyObject_VectorcallMethod(m, e8, b+64, int32(-2147483646), int32(0))
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cq {
		goto I
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cr
	if cr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	if ah != 0 {
		goto aY
	}
	ai = 181
	aj = F
	ak = i
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		al = ai
		am = aj
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		al = ai
		am = aj
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	al = ai
	am = aj
n:
	cy = m.G1
	Fn8530(m, cy+39814, al, cy+3810)
	a = m.M
	G = 0
	H = am
J:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if H == 0 {
		z = O
		A = G
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		z = O
		A = G
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		z = O
		A = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = O
	A = G
	goto d
L:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto a0
	}
	e = 174
	f = d
	goto a
j:
	bS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[404])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[405])))
	eh = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aE, eh)
	a = m.M
	if N == 0 {
		goto a1
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		aF = N
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bT + 1
	aF = N
M:
	en = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < bW {
		goto N
	}
	eo = m.G5
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = bX
	if bX != 0 {
		goto N
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
N:
	d = aF
	goto L
c:
	d4 = m.G5
	if h != d4 {
		d = h
		goto L
	}
	goto j
ac:
	bw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= bw {
		bx = bw
		goto ad
	}
	e = 166
	f = h
	goto a
ae:
	by = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= by {
		bz = by
		goto af
	}
	e = 167
	f = h
	goto a
ag:
	bA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bA {
		bB = bA
		goto ah
	}
	e = 167
	f = h
	goto a
ai:
	bC = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	d3 = m.G5
	if 0 <= bC {
		bD = bC
		goto aj
	}
	e = 169
	f = d3
	goto a
ak:
	d9 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[406])))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bF == 0 {
		goto a2
	}
	eb = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, x, bE)
	a = m.M
	t = eb
a3:
	ed = m.G5
	if t != 0 {
		goto a4
	}
	v = ed
	w = 170
	j = x
	goto b
a2:
	ec = m.Env.PyObject_GetAttr(m, x, bE)
	a = m.M
	t = ec
	goto a3
a4:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	ee = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = m.G21
	if ee == ef {
		goto a5
	}
	L = t
	bM = b + 68
	bN = -2147483647
	aD = 0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	bO = Fn8529(m, L, bM, bN, 0)
	a = m.M
	Fn8518(m, aD)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	bR = m.G5
	if bO != 0 {
		O = bR
		l = bO
		goto E
	}
	e = 170
	f = bR
	goto a
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bI + 1
a7:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bJ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bJ + 1
a8:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	L = aB
	bM = b + 64
	bN = 2
	aD = aC
	goto a6
a1:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto R
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.G5
	el = m.Env.PyErr_GivenExceptionMatches(m, bU, ej)
	a = m.M
	if el != 0 {
		goto a9
	}
	e = 173
	f = ek
	goto a
R:
	em = m.G5
	bV = Fn8532(m, aE)
	a = m.M
	if bV != 0 {
		aF = bV
		goto M
	}
	e = 173
	f = em
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
a0:
	y = 174
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[407])))
	es = m.Env.PyDict_SetItem(m, c, er, o)
	a = m.M
	if es < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[408])))
	ev = m.Env.PyDict_SetItem(m, c, eu, q)
	a = m.M
	if ev < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[409])))
	ey = m.Env.PyDict_SetItem(m, c, ex, r)
	a = m.M
	if ey < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[410])))
	eB = m.Env.PyDict_SetItem(m, c, eA, p)
	a = m.M
	if eB < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[411])))
	eE = m.Env.PyDict_SetItem(m, c, eD, I)
	a = m.M
	if eE < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[412])))
	eH = m.Env.PyDict_SetItem(m, c, eG, J)
	a = m.M
	if eH < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[413])))
	eK = m.Env.PyDict_SetItem(m, c, eJ, K)
	a = m.M
	if eK < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[414])))
	eN = m.Env.PyDict_SetItem(m, c, eM, s)
	a = m.M
	if eN < 0 {
		v = d
		w = y
		j = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	eP = m.G32
	if aG == eP {
		goto S
	}
	if eO&536870912 != 0 {
		goto S
	}
	eQ = m.G32
	eR = m.Env.PyType_IsSubtype(m, aG, eQ)
	a = m.M
	if eR == 0 {
		goto ba
	}
S:
	eS = Fn8571(m, c, g)
	a = m.M
	bY = eS
bb:
	if 0 <= bY {
		goto bc
	}
	an = 177
	goto D
ba:
	eT = Fn8572(m, c, g)
	a = m.M
	bY = eT
	goto bb
bc:
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[415])))
	k = Fn8573(m, d, eV, c)
	a = m.M
	if k == 0 {
		an = 174
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto T
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b2 = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483646), int32(0))
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b3 {
		goto o
	}
	aH = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		b5 = aH
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4
be:
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if b2 != 0 {
		O = d
		l = b2
		goto E
	}
	e = 177
	f = d
	goto a
U:
	ai = 180
	aj = cu
	ak = cv
	goto aZ
aT:
	ae = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if ae == 0 {
		al = 180
		am = 0
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	if cb != 0 {
		aI = -1
		i = ae
		af = cb
		goto F
	}
	cu = 0
	cv = ae
	goto U
g:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		G = ck
		H = n
		goto J
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	G = cm
	H = n
	goto J
aU:
	cg = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cg != 0 {
		ag = u
		F = cg
		goto aW
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto g
	}
	e4 = m.G25
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = Fn8574(m, ch, e5)
	a = m.M
	if e6 == 0 {
		cu = n
		cv = i
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(aL))) = cf + 1
	aM = aL
	goto H
aV:
	if cc <= u {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+16+u<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ce {
		aM = aK
		goto H
	}
	cf = ce
	aL = aK
	goto G
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		u = ag
		n = F
		goto l
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		u = ag
		n = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	u = ag
	n = F
	goto l
}
func Fn10168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, U, dw, V, aC, a9, aD, ba, aE, bb, aF, bc, dx, dy, aG int32
	var bd, aH, aI, aJ, be, bf, aK, aL, bg, dz, bh, bi, dA, dB, aM, bj int32
	var aN, bk, dC, bl, dD, dE, bm, dF, W, bn, X, bo, dG, Y, bp, Z int32
	var bq, dH, br, dI, bs, aa, bt, dJ, bu, dK, bv, ab, bw, aO, bx, aP int32
	var dL, by, bz, aQ, p, q, dM, dN, dO, dP, bA, aR, ac, bB, bC, ad int32
	var bD, aS, aT, aU, bE, aV, bF, dQ, ae, bG, bH, dR, af, bI, bJ, dS int32
	var ag, dT, bK, dU, aW, w, r, ah, s, c, bL, aX, bM, dV, aY, dW int32
	var x, bN, y, dX, bO, bP, dY, dZ, d0, bQ, d1, d2, d3, bR, i, bS int32
	var d4, aZ, d5, z, bT, bU, d6, d7, d8, bV, f, d9, ea, a0, a1, bW int32
	var bX, bY, bZ, A, b0, b1, t, b2, B, b3, b4, b5, b6, b7, eb, ec int32
	var e, b8, b9, ca, cb, cc, cd, ce, ed, cf, ee, cg, ef, eg, d, ai int32
	var eh, ei, ej, ek, ch, ci, cj, ck, cl, cm, el, a2, em, C, cn, co int32
	var en, eo, ep, cp, g, eq, cq, er, cr, es, et, u, cs, ct, eu, ev int32
	var aj, cu, cv, cw, cx, cy, cz, cA, ew, a3, ex, D, cB, cC, ey, ez int32
	var eA, cD, cE, cF, h, eB, eC, a4, a5, cG, cH, cI, cJ, j, cK, cL int32
	var n, eD, o, cM, cN, cO, cP, cQ, cR, cS, cT, k, cU, cV, cW, a6 int32
	var E, v, F, G, H, cX, cY, ak, al, am, an, cZ, c0, I, J, K int32
	var L, N, O, c1, c2, P, ao, c3, a7, Q, R, c4, c5, l, ap, c6 int32
	var c7, aq, c8, c9, ar, da, db, as, dc, dd, at, de, df, au, dg, dh int32
	var S, av, eE, eF, eG, aw, di, dj, ax, dk, dl, ay, dm, dn, az, do int32
	var dp, aA, dq, dr, aB, ds, dt, du, T int32
	var a8, eH, eI, eJ int64
	_, _, _ = dX, d0, eG
	dv = m.G0
	b = dv - 128
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	U = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	eH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[419])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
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
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 24961
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bO = y + 7248
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	if l2 < 2 {
		goto aj
	}
	bP = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, y+94797, b)
	a = m.M
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		goto l
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl
	if dl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aB == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	du = m.G1
	Fn10076(m, du+44944, 878, du+4010)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dj
	if dj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 45041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 24961
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, av+94797, b+32)
	a = m.M
	goto d
al:
	S = p + 2
	goto b
am:
	S = p + 3
	goto b
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		T = l
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		T = l
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	T = l
	goto f
v:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c4 {
		l = R
		goto c
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c5
	if c5 != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	c3 = m.G1
	Fn10076(m, c3+44944, ao, c3+4010)
	a = m.M
	a7 = 0
	if P == a7 {
		l = a7
		goto c
	}
	Q = P
	R = a7
	goto v
w:
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		P = L
		ao = N
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		P = L
		ao = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ao = N
	goto g
h:
	if K == 0 {
		P = I
		ao = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
G:
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		I = ak
		J = am
		K = an
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		I = ak
		J = am
		K = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	I = ak
	J = am
	K = an
	goto h
i:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	ak = E
	al = F
	am = G
	an = H
	goto G
I:
	a6 = 0
	E = a6
	v = c
	F = a6
	G = 891
	H = a6
	goto i
x:
	bS = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[420])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[421])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aZ, d5)
	a = m.M
	if z == 0 {
		goto an
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	f = z
J:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ea = m.G21
	if d9 == ea {
		goto ao
	}
	A = f
	b0 = b + 68
	b1 = -2147483646
	t = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b2 = 0
	B = Fn10068(m, A, b0, b1, b2)
	a = m.M
	if t == b2 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto K
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if B != 0 {
		goto aq
	}
	b7 = 0
	E = b7
	v = c
	F = i
	G = 894
	H = b7
	goto i
ar:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto as
	}
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bR = Fn10078(m, aY)
	a = m.M
	if bR == 0 {
		goto I
	}
	i = bR
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
at:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bM = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[420])))
	aY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[422])))
	dW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aY, dW)
	a = m.M
	if x == 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bN + 1
	i = x
	goto x
B:
	aR = 0
	switch l2 + -2 {
	case 0:
		aS = aR
		aT = aR
		goto L
	case 1:
		bC = aR
		goto M
	case 2:
		goto au
	default:
		goto ag
	}
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&4 == 0 {
		goto av
	}
	aG = l2 << 2
	bd = l1 + aG
	aH = b + 64 + aG
	aI = 0
aw:
	aJ = aI << 2
	be = *(*int32)(unsafe.Add(a, uint32(l3+16+aJ)))
	bf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bf == 0 {
		goto ax
	}
	aK = aH + 4
	aL = b + 96 + aG
	bg = bf
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dz == be {
		goto az
	}
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bi != 0 {
		aK = aK + bh
		aL = aL + bh
		bg = bi
		goto ay
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = m.G1
	dB = Fn10123(m, be, b+64, aH, b+124, dA+45041)
	a = m.M
	switch dB + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aA
	}
N:
	bl = aI + 1
	if bl != V {
		aI = bl
		goto aw
	}
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		X = bm
		goto aC
	}
	dF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[423])))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = W
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		Z = bo
		goto aE
	}
	dG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[423])))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = Y
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		aa = bq
		goto aG
	}
	dH = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < br {
		goto aH
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = br + 1
aH:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	aa = bs
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bt != 0 {
		ab = bt
		goto aI
	}
	dJ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bu {
		goto aJ
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bu + 1
aJ:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	ab = bv
aI:
	if 1 < l2 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	bw = (2 - l2) & 3
	if bw == 0 {
		aQ = l2
		goto aK
	}
	aO = l2
	bx = bw
	aP = b + 96 + l2<<2
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dL == 0 {
		S = aO
		goto b
	}
	by = aO + 1
	bz = bx + -1
	if bz != 0 {
		aO = by
		bx = bz
		aP = aP + 4
		goto aL
	}
	aQ = by
aK:
	if uint32(l2+1) < 3 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	p = aQ
	q = b + 96 + aQ<<2
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if dM == 0 {
		S = p
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dN != 0 {
		goto aN
	}
	S = p + 1
	goto b
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	goto D
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	goto E
af:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a9 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a9 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto F
av:
	dD = m.G1
	dE = Fn10124(m, l3, b+64, b+96, l2, V, dD+45041, 1)
	a = m.M
	if dE < 0 {
		goto d
	}
	goto aB
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
aS:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dC<<2))) = aN
	goto N
az:
	aM = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	goto N
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dO == 0 {
		goto al
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dP == 0 {
		goto am
	}
	bA = p + 4
	if bA != 2 {
		p = bA
		q = q + 16
		goto aM
	}
	w = aa
	r = X
	ah = ab
	s = Z
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	if aS != 0 {
		bH = aS
		goto aW
	}
	dQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[423])))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bH = ae
aW:
	if aT != 0 {
		bJ = aT
		goto aY
	}
	dR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[423])))
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bJ = af
aY:
	dS = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(dS)))
	if ag < 1073741824 {
		goto a0
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dT
O:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	w = aW
	r = bH
	ah = aW
	s = bJ
	goto j
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aS = ad
	aT = bC
	goto L
au:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bC = ac
	goto M
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	if ag == 1073741823 {
		goto O
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = ag + 2
	goto O
ah:
	bO = y + 7675
	goto ai
aj:
	bP = 2
	goto ak
P:
	cW = 0
	E = cW
	v = c
	F = i
	G = 894
	H = cW
	goto i
an:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto a3
	}
	d6 = m.G15
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bU, d7)
	a = m.M
	if d8 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bV = Fn10078(m, aZ)
	a = m.M
	if bV == 0 {
		goto P
	}
	f = bV
	goto J
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	A = a0
	b0 = b + 64
	b1 = 3
	t = a1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483642), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if e == 0 {
		ce = m.G1
		Fn10076(m, ce+44944, 889, ce+4010)
		a = m.M
		l = 0
		goto c
	}
	ed = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[425])))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cg == 0 {
		goto a6
	}
	ef = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	d = ef
a7:
	ai = 896
	if d == 0 {
		k = ai
		goto a
	}
	eh = m.G12
	if d == eh {
		goto U
	}
	ei = m.G11
	if d == ei {
		goto U
	}
	ej = m.G5
	if d != ej {
		goto a8
	}
U:
	ek = m.G12
	ci = base.B2i32(d == ek)
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if ci == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
ba:
	cm = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[420])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[426])))
	em = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, el, a2, em)
	a = m.M
	if C == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		g = C
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cn + 1
	g = C
W:
	eq = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[427])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cr == 0 {
		goto bc
	}
	es = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	u = es
bd:
	if u != 0 {
		goto be
	}
	ak = e
	al = g
	am = 899
	an = c
	goto G
a6:
	eg = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	d = eg
	goto a7
X:
	L = e
	N = 899
	O = c
	goto w
bf:
	cV = 904
	if j == 0 {
		L = e
		N = cV
		O = n
		goto w
	}
	E = e
	v = j
	F = 0
	G = cV
	H = n
	goto i
a:
	cU = m.G1
	Fn10076(m, cU+44944, k, cU+4010)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G21
	if eB == eC {
		goto bg
	}
	j = 0
	cK = b + 64 | 4
	cL = -2147483647
	n = h
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eD = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[428])))
	if o == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
bi:
	cN = m.Env.PyObject_Vectorcall(m, n, cK, cL, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto A
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto Y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if cN != 0 {
		Q = e
		R = cN
		goto v
	}
	k = 904
	goto a
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		k = ai
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		k = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = ai
	goto a
a8:
	ch = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ch < 0 {
		goto bj
	}
	ci = ch
	goto a9
k:
	cA = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[420])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[422])))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ew, a3, ex)
	a = m.M
	if D == 0 {
		goto bk
	}
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cB + 1
	h = D
	goto z
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bl
	}
	en = m.G15
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, co, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cp = Fn10078(m, a2)
	a = m.M
	if cp == 0 {
		goto X
	}
	g = cp
	goto W
bc:
	et = m.Env.PyObject_GetAttr(m, g, cq)
	a = m.M
	u = et
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ev, b+64, int32(-2147483642), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	if aj == 0 {
		k = 897
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
bk:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ad
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cC, ez)
	a = m.M
	if eA != 0 {
		goto bm
	}
	k = 904
	goto a
ad:
	cD = Fn10078(m, a3)
	a = m.M
	if cD != 0 {
		h = cD
		goto z
	}
	k = 904
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cG + 1
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cH + 1
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	j = a5
	cK = b + 64
	cL = 2
	n = a4
	goto bh
}
