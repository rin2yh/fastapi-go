//go:build !arm64 && !amd64

package p81

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p80"
	"unsafe"
)

func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, dW, d, a8, a9, p, dX, aM, aN, ba, bb, bc, dY, bd, dZ, w int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, as, bo, at, d0, d1, d2 int32
	var Y, bp, aO, bq, aP, br, bs, d3, bt, aQ, Z, c, e, g, aR, au int32
	var f, d4, d5, b, bu, bv, bw, bx, d6, aS, d7, aa, by, bz, d8, d9 int32
	var ea, bA, C, bB, bC, bD, bE, eb, bF, ec, bG, ed, ee, D, bH, ab int32
	var ef, bI, eg, bJ, eh, ei, S, bK, bL, bM, bN, bO, bP, ej, ek, x int32
	var bQ, bR, bS, bT, av, bU, el, em, en, bV, eo, bW, ep, eq, E, bX int32
	var er, bY, bZ, F, es, aT, G, et, b0, aU, b1, aV, b2, eu, H, n int32
	var o, b3, ev, aW, ew, ac, b4, b5, ex, ey, ez, b6, v, eA, b7, eB int32
	var b8, eC, eD, y, aw, b9, eE, eF, aX, aY, ca, cb, cc, cd, T, ce int32
	var ad, cf, cg, ae, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, af, eG, I, z, eH, cu, eI, eJ, eK, eL, eM, aZ, cv, a0, cw int32
	var eN, cx, a1, cy, eO, eP, a2, eQ, ax, cz, ay, cA, cB, cC, cD, cE int32
	var cF, az, cG, cH, cI, cJ, cK, cL, cM, aA, cN, cO, cP, cQ, cR, aB int32
	var cS, cT, cU, a3, cV, h, aC, eR, eS, cW, eT, cX, eU, eV, J, cY int32
	var a4, cZ, eW, aD, eX, eY, eZ, c0, U, c1, c2, e0, e1, ag, c3, c4 int32
	var a5, e2, e3, ah, c5, c6, ai, c7, c8, c9, da, db, dc, dd, de, aE int32
	var df, e4, e5, dg, dh, di, A, dj, e6, e7, aF, a6, V, aG, W, aH int32
	var aI, dk, e8, dl, e9, dm, fa, fb, dn, do, dp, dq, dr, a7, ds, dt int32
	var du, dv, dw, dx, dy, aj, ak, al, am, an, ao, ap, dz, q, i, r int32
	var s, j, k, t, u, l, dA, dB, dC, dD, dE, dF, dG, dH, dI, K int32
	var X, L, N, O, P, dJ, dK, dL, dM, dN, dO, B, Q, R, aJ, dP int32
	var dQ, dR, dS, aK, fc, fd, fe, dT, dU, dV, aq, ar int32
	var ff int64
	_, _ = d2, fe
	aL = 0
	dW = m.G0
	d = dW - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aL
	a8 = 1
	if a8 < l2 {
		goto af
	}
	a9 = a8
ag:
	p = m.Env.PyTuple_FromArray(m, l1+4, a9+-1)
	a = m.M
	if p == 0 {
		aq = d
		ar = aL
		goto g
	}
	dX = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ff
	if l3 == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto b
	}
	if aM == 0 {
		goto D
	}
	if l2 == 0 {
		goto ah
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ba + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aN
ah:
	bb = 1
	if l2 < bb {
		goto aj
	}
	bc = bb
ak:
	dY = m.G1
	bd = 0
	dZ = Fn351(m, l3, l1+l2<<2, d+56, 0, d+52, bc, aM, dY+77019, bd)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if dZ < bd {
		goto al
	}
	if 0 < l2 {
		Y = w
		goto k
	}
	be = (1 - l2) & 7
	if be == 0 {
		bj = l2
		goto am
	}
	bf = l2
	bg = be
an:
	if w == 0 {
		goto E
	}
	bh = bf + 1
	bi = bg + -1
	if bi != 0 {
		bf = bh
		bg = bi
		goto an
	}
	bj = bh
am:
	if uint32(l2+6) < 7 {
		Y = w
		goto k
	}
	bk = bj + -1
ao:
	if w == 0 {
		goto E
	}
	bl = bk + 8
	if bl != 0 {
		bk = bl
		goto ao
	}
	Y = w
k:
	bp = 0
	aO = m.Env.PyList_New(m, bp)
	a = m.M
	if aO != 0 {
		goto ap
	}
	bq = m.G1
	Fn225(m, bq+76103, 139, bq+2828)
	a = m.M
	B = d
	Q = bp
	R = p
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if aJ == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	dR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dR {
		aq = B
		ar = Q
		goto g
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dS
	if dS != 0 {
		aq = B
		ar = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aq = B
	ar = Q
g:
	m.G0 = aq + 64
	return ar
af:
	a9 = l2
	goto ag
b:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto F
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	dV = m.G1
	Fn225(m, dV+76103, 138, dV+2828)
	a = m.M
	aq = d
	ar = aL
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aK + 77019
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aK + 5039
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aK + 104795
	fc = m.G13
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, aK+104387, d+32)
	a = m.M
	goto b
D:
	if l2 < 1 {
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	Y = as
	goto k
aj:
	bc = l2
	goto ak
al:
	if w == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
aq:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 77019
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at + 5039
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at + 104795
	d0 = m.G13
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, at+104387, d)
	a = m.M
	goto b
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		bs = aP
		goto as
	}
	br = aP + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	bs = br
as:
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= d3 {
		goto at
	}
	bt = 0
	aF = bt
	a6 = bs
	V = aO
	aG = d
	W = p
	aH = Y
	aI = bt
au:
	if 1073741823 < a6 {
		goto G
	}
	dk = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	e8 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if dm == 0 {
		goto av
	}
	fa = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, aH, dl, V)
	a = m.M
	dn = fa
aw:
	if -1 < dn {
		goto ax
	}
	do = m.G1
	Fn225(m, do+76103, 158, do+2828)
	a = m.M
	K = aF
	X = V
	L = aG
	N = 0
	O = W
	P = aI
m:
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if K == 0 {
		goto n
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dL {
		goto n
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dM
	if dM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if P == 0 {
		B = L
		Q = N
		R = O
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dN {
		B = L
		Q = N
		R = O
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dO
	if dO != 0 {
		B = L
		Q = N
		R = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	B = L
	Q = N
	R = O
	goto h
a:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto I
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if i == 0 {
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto o
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto p
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if l == 0 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dG {
		goto q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dH
	if dH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	dI = m.G1
	Fn225(m, dI+76103, u, dI+2828)
	a = m.M
	K = q
	X = r
	L = s
	N = 0
	O = k
	P = t
	goto m
f:
	dz = 0
	q = aj
	i = ak
	r = al
	s = am
	j = dz
	k = an
	t = ao
	u = ap
	l = dz
	goto a
J:
	aj = dt
	ak = 0
	al = du
	am = dv
	an = dw
	ao = dx
	ap = dy
	goto f
K:
	dt = b
	du = c
	dv = e
	dw = g
	dx = f
	dy = 141
	goto J
r:
	ds = 0
	q = b
	i = ds
	r = c
	s = e
	j = ds
	k = g
	t = f
	u = a7
	l = ab
	goto a
at:
	aQ = 0
	Z = aQ
	c = aO
	e = d
	g = p
	aR = aQ
	au = Y
	f = aQ
	d4 = d + 60
	d5 = p + 16
ay:
	b = *(*int32)(unsafe.Add(a, uint32(d5+aR<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
az:
	if Z == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	bx = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[3])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aS, d7)
	a = m.M
	if aa == 0 {
		goto aA
	}
	by = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < by {
		C = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = by + 1
	C = aa
L:
	bB = m.Env.PyObject_IsInstance(m, b, C)
	a = m.M
	if bB != -1 {
		goto aB
	}
	bC = 0
	q = b
	i = C
	r = c
	s = e
	j = bC
	k = g
	t = f
	u = 141
	l = bC
	goto a
aC:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = b
	a6 = e7
	V = c
	aG = e
	W = g
	aH = au
	aI = A
	goto au
aA:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto aD
	}
	d8 = m.G17
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bz, d9)
	a = m.M
	if ea == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bA = Fn244(m, aS)
	a = m.M
	if bA == 0 {
		goto K
	}
	C = bA
	goto L
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if bB == 0 {
		goto aE
	}
	eb = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[4])))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bG == 0 {
		goto aF
	}
	ed = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, b, bF)
	a = m.M
	D = ed
aG:
	bH = 142
	ab = 0
	if D == ab {
		a7 = bH
		goto r
	}
	ef = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[4])))
	eg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bJ == 0 {
		goto aH
	}
	eh = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, au, bI)
	a = m.M
	S = eh
aI:
	if S != 0 {
		goto aJ
	}
	q = b
	i = D
	r = c
	s = e
	j = 0
	k = g
	t = f
	u = bH
	l = ab
	goto a
c:
	dj = aR + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dj < e6 {
		Z = b
		aR = dj
		f = A
		goto ay
	}
	goto aC
N:
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		A = f
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		A = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	A = f
	goto c
aE:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aT = es
aK:
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	if G == 0 {
		goto aL
	}
	et = m.G5
	if G != et {
		goto aM
	}
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if b0 != 0 {
		aT = b0
		goto aK
	}
	aU = 0
	H = aU
	n = aU
	o = aU
aN:
	b3 = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[2])))
	aW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[5])))
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, ev, aW, ew)
	a = m.M
	if ac == 0 {
		goto aO
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		v = ac
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = b4 + 1
	v = ac
O:
	eA = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[6])))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if b8 == 0 {
		goto aP
	}
	eC = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, v, b7)
	a = m.M
	y = eC
aQ:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if y == 0 {
		goto aR
	}
	if 1073741823 < aw {
		goto P
	}
	b9 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	eE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eF = m.G22
	if eE == eF {
		goto aS
	}
	T = 0
	ce = -2147483647
	ad = y
	cf = d4
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = T
	cg = 0
	ae = Fn236(m, ad, cf, ce, cg)
	a = m.M
	if T == cg {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto Q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	if ae == 0 {
		goto d
	}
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
	if n == 0 {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = co
	if co != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if o == 0 {
		h = ae
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		h = ae
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		h = ae
		goto e
	}
	cV = ae
aU:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = cV
e:
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if eR&16 != 0 {
		goto aV
	}
	eS = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[7])))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cX == 0 {
		goto aW
	}
	eU = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, aC, cW)
	a = m.M
	J = eU
aX:
	cY = 156
	a4 = 0
	if J != 0 {
		goto aY
	}
	cZ = 0
	q = b
	i = cZ
	r = c
	s = e
	j = a4
	k = g
	t = h
	u = cY
	l = cZ
	goto a
aF:
	ee = m.Env.PyObject_GetAttr(m, b, bF)
	a = m.M
	D = ee
	goto aG
aH:
	ei = m.Env.PyObject_GetAttr(m, au, bI)
	a = m.M
	S = ei
	goto aI
aJ:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if D == S {
		goto aZ
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bO + 1
a0:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bP
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = b
	x = m.Env.PyObject_VectorcallMethod(m, ek, e+56, int32(-2147483647), bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
T:
	bS = 144
	if x == 0 {
		a7 = bS
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT <= av {
		goto U
	}
	if av <= bT>>1 {
		goto U
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av + 1
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(el+av<<2))) = x
	goto N
aZ:
	en = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bW == 0 {
		goto a2
	}
	ep = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, b, bV)
	a = m.M
	E = ep
a3:
	bX = 146
	if E == 0 {
		a7 = bX
		goto r
	}
	er = m.Env.PyList_Extend(m, c, E)
	a = m.M
	if er != -1 {
		goto a4
	}
	q = b
	i = 0
	r = c
	s = e
	j = E
	k = g
	t = f
	u = bX
	l = ab
	goto a
U:
	em = m.Env.PyList_Append(m, c, x)
	a = m.M
	if em != -1 {
		goto N
	}
	q = b
	i = 0
	r = c
	s = e
	j = x
	k = g
	t = f
	u = bS
	l = ab
	goto a
a2:
	eq = m.Env.PyObject_GetAttr(m, b, bV)
	a = m.M
	E = eq
	goto a3
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		A = f
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		A = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	A = f
	goto c
aM:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b1 + 1
a5:
	aV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = b2 + 1
a6:
	eu = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	n = aV
	o = eu
	goto aN
V:
	q = b
	i = J
	r = c
	s = e
	j = a4
	k = g
	t = h
	u = cY
	l = 0
	goto a
W:
	aj = b
	ak = dg
	al = c
	am = e
	an = g
	ao = h
	ap = 153
	goto f
aV:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if de <= aE {
		goto X
	}
	if aE <= de>>1 {
		goto X
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < df {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = df + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e4+aE<<2))) = h
a8:
	A = h
	goto c
Y:
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	dt = b
	du = c
	dv = e
	dw = g
	dx = db
	dy = dc
	goto J
d:
	af = *(*int32)(unsafe.Add(a, uint32(F)+88))
	eG = m.G13
	if af == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = *(*int32)(unsafe.Add(a, uint32(eG)))
	if I != z {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = 0
	ay = af
ba:
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto x
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 1
bb:
	if f == 0 {
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto y
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cF = *(*int32)(unsafe.Add(a, uint32(F)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = H
	if az == 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cG {
		goto z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cH
	if cH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if n == 0 {
		goto A
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if o == 0 {
		h = b
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cK {
		h = b
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cL
	if cL == 0 {
		cV = b
		goto aU
	}
	h = b
	goto e
aO:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bc
	}
	ex = m.G17
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, b5, ey)
	a = m.M
	if ez == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b6 = Fn244(m, aW)
	a = m.M
	if b6 == 0 {
		goto d
	}
	v = b6
	goto O
aP:
	eD = m.Env.PyObject_GetAttr(m, v, b7)
	a = m.M
	y = eD
	goto aQ
aR:
	if 1073741823 < aw {
		goto d
	}
	ct = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	if ct != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
aS:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cb + 1
be:
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto Z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	T = aY
	ce = 2
	ad = aX
	cf = e + 56
	goto aT
i:
	cM = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = H
	if aA == 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	cR = 149
	aB = 0
	if o == aB {
		aj = b
		ak = aB
		al = c
		am = e
		an = g
		ao = f
		ap = cR
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		aj = b
		ak = aB
		al = c
		am = e
		an = g
		ao = f
		ap = cR
		goto f
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	cU = 149
	a3 = 0
	if cT == a3 {
		db = f
		dc = cU
		dd = o
		goto Y
	}
	q = b
	i = aB
	r = c
	s = e
	j = a3
	k = g
	t = f
	u = cU
	l = a3
	goto a
a9:
	eH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eH)+84))
	if cu&67108864 == 0 {
		goto bf
	}
	eI = Fn242(m, I, z)
	a = m.M
	a2 = eI
aa:
	if a2 == 0 {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(F)+88))
	ax = eQ
ab:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = cz
	if ax == cz {
		goto x
	}
	ay = ax
	goto ba
bf:
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	if -1 < eK {
		goto j
	}
	if -1 < cu {
		goto j
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if eL&1073741824 == 0 {
		goto j
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if eM&64 == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if aZ == 0 {
		goto bg
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cv < 1 {
		goto i
	}
	a0 = aZ + 16
	cw = cv
bh:
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eN == z {
		ax = af
		goto ab
	}
	cx = cw + -1
	if cx == 0 {
		goto i
	}
	a0 = a0 + 4
	cw = cx
	goto bh
j:
	eP = m.Env.PyErr_GivenExceptionMatches(m, I, z)
	a = m.M
	a2 = eP
	goto aa
bg:
	a1 = I
bi:
	if a1 == 0 {
		goto bj
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a1)+128))
	if cy != z {
		a1 = cy
		goto bi
	}
	ax = af
	goto ab
bj:
	eO = m.G19
	a2 = base.B2i32(z == eO)
	goto aa
aW:
	eV = m.Env.PyObject_GetAttr(m, aC, cW)
	a = m.M
	J = eV
	goto aX
aY:
	eW = m.G1
	aD = m.Env.PyObject_Repr(m, J)
	a = m.M
	if aD == 0 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[9])))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eZ = m.G25
	if eY == eZ {
		U = aD
		goto bk
	}
	c0 = Fn375(m, aD, eX)
	a = m.M
	if c0 == 0 {
		goto V
	}
	U = c0
bk:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[10])))
	ag = m.Env.PyUnicode_Concat(m, e1, U)
	a = m.M
	if ag == 0 {
		q = b
		i = 0
		r = c
		s = e
		j = a4
		k = g
		t = h
		u = 154
		l = U
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = ag
	e2 = m.G13
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	ah = Fn236(m, e3, e+60, -2147483647, a5)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	if ah == 0 {
		dg = a5
		goto W
	}
	ai = 0
	Fn273(m, ah, ai, ai, ai)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c7 {
		dg = ai
		goto W
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c8
	c9 = 153
	da = 0
	if c8 != 0 {
		q = b
		i = ai
		r = c
		s = e
		j = da
		k = g
		t = h
		u = c9
		l = da
		goto a
	}
	db = h
	dc = c9
	dd = ah
	goto Y
bl:
	aj = b
	ak = 0
	al = c
	am = e
	an = g
	ao = h
	ap = 157
	goto f
X:
	e5 = m.Env.PyList_Append(m, c, h)
	a = m.M
	if e5 == -1 {
		goto bl
	}
	goto a8
av:
	fb = m.Env.PyObject_SetAttr(m, aH, dl, V)
	a = m.M
	dn = fb
	goto aw
ax:
	dp = m.G5
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < dq {
		K = aF
		X = V
		L = aG
		N = dp
		O = W
		P = aI
		goto m
	}
	dr = m.G5
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq + 1
	K = aF
	X = V
	L = aG
	N = dr
	O = W
	P = aI
	goto m
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aI, c5, R, aJ, ah, aK, ai, aL, c6, c7, aj, aM, ak, aN int32
	var S, c8, c9, da, db, dc, aO, al, am, aP, dd, aQ, aR, an, v, w int32
	var de, df, dg, dh, aS, di, dj, c, dk, dl, dm, dn, e, do, aT, dp int32
	var aU, dq, dr, i, x, T, ds, aV, dt, aW, du, dv, j, aX, aY, dw int32
	var U, dx, dy, dz, aZ, k, a0, a1, a2, dA, dB, dC, a3, C, a4, a5 int32
	var dD, dE, ao, ap, a6, a7, a8, a9, ba, bb, aq, D, E, bc, bd, be int32
	var bf, bg, ar, bh, bi, bj, dF, bk, dG, bl, dH, dI, s, dJ, dK, bm int32
	var bn, bo, bp, bq, dL, as, dM, F, br, bs, dN, dO, dP, bt, l, bu int32
	var dQ, at, dR, G, bv, bw, dS, dT, dU, bx, h, dV, by, dW, bz, dX int32
	var dY, y, H, dZ, d0, au, av, bA, bB, bC, bD, I, z, bE, bF, d1 int32
	var d2, n, bG, bH, bI, bJ, bK, bL, J, bM, K, bN, bO, bP, bQ, d3 int32
	var d4, V, bR, bS, bT, bU, bV, bW, d5, bX, d6, bY, d7, d8, t, d9 int32
	var ea, bZ, b0, b1, eb, b2, ec, b3, ed, ee, f, b4, b5, b6, ef, eg int32
	var W, b7, aw, b8, b9, ca, cb, cc, cd, eh, ei, X, ce, cf, cg, ch int32
	var ci, cj, ej, ax, ek, L, ck, cl, el, em, en, cm, A, eo, ep, Y int32
	var cn, co, cp, cq, cr, cs, eq, ct, er, cu, es, et, g, cv, cw, cx int32
	var eu, ev, Z, cy, ay, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, N int32
	var O, az, aA, aB, aC, aa, ab, cJ, cK, aD, aE, aF, cL, o, p, q int32
	var r, u, cM, cN, cO, cP, cQ, cR, cS, cT, aG, aH, d, cU, B, ac int32
	var cV, cW, ad, cX, cY, P, ae, ew, ex, ey, af, cZ, c0, ag, c1, c2 int32
	var c3, Q int32
	var ez int64
	_, _ = da, ey
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 35225
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 21106
	c8 = m.G13
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, S+104387, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	Fn886(m, c3+35209, 503, c3+2447)
	a = m.M
	Q = 0
g:
	m.G0 = b + 96
	return Q
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 35225
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 21106
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ae+104387, b+32)
	a = m.M
	goto e
ae:
	P = v + 2
	goto b
af:
	P = v + 3
	goto b
h:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[13])))
	dl = m.Env.PyObject_HasAttrWithError(m, c, dk)
	a = m.M
	switch dl + 1 {
	case 0:
		d = 507
		goto a
	case 1:
		goto ag
	default:
	}
	dF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[14])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bl == 0 {
		goto ah
	}
	dH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	s = dH
ai:
	if s != 0 {
		goto aj
	}
	d = 510
a:
	cU = m.G1
	Fn886(m, cU+35209, d, cU+2447)
	a = m.M
	B = 0
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		Q = B
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		Q = B
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Q = B
	goto g
x:
	aO = (2 - l2) & 3
	if aO == 0 {
		an = l2
		goto ak
	}
	al = l2
	am = b + 64 + l2<<2
	aP = aO
al:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		P = al
		goto b
	}
	aQ = al + 1
	aR = aP + -1
	if aR != 0 {
		al = aQ
		am = am + 4
		aP = aR
		goto al
	}
	an = aQ
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = an
	w = b + 64 + an<<2
am:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if de == 0 {
		P = v
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if df != 0 {
		goto an
	}
	P = v + 1
	goto b
ab:
	db = m.G1
	dc = Fn978(m, l3, aJ, b+80, b+64, l2, R, db+35225)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c6 = m.G1
	c7 = Fn978(m, l3, aJ, b+80, b+64, l2, R, c6+35225)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto v
an:
	dg = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dg == 0 {
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dh == 0 {
		goto af
	}
	aS = v + 4
	if aS != 2 {
		v = aS
		w = w + 16
		goto am
	}
	goto h
l:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aG
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if q == 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if p == 0 {
		d = o
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		d = o
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		d = o
		goto a
	}
	aG = o
	aH = p
	goto l
o:
	cL = 0
	o = aD
	p = aE
	q = cL
	r = cL
	u = aF
	goto c
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		d = aa
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK == 0 {
		aG = aa
		aH = ab
		goto l
	}
	d = aa
	goto a
A:
	aD = 511
	aE = 0
	aF = c
	goto o
p:
	o = az
	p = aA
	q = 0
	r = aB
	u = aC
	goto c
ag:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[15])))
	e = Fn883(m, dn)
	a = m.M
	if e == 0 {
		d = 508
		goto a
	}
	do = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[16])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aU == 0 {
		goto as
	}
	dq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	i = dq
at:
	x = 0
	T = 509
	if i == x {
		aD = T
		aE = x
		aF = e
		goto o
	}
	ds = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[17])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aW == 0 {
		goto au
	}
	du = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	j = du
av:
	if j != 0 {
		goto aw
	}
	o = T
	p = x
	q = i
	r = 0
	u = e
	goto c
as:
	dr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	i = dr
	goto at
au:
	dv = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	j = dv
	goto av
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	dw = m.G1
	U = m.Env.PyObject_Str(m, j)
	a = m.M
	if U == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[18])))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dz = m.G25
	if dy == dz {
		k = U
		goto ax
	}
	aZ = Fn1021(m, U, dx)
	a = m.M
	if aZ == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	k = aZ
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a2 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	C = Fn1025(m, b+80, 3, dC+48, a3<<25>>31+int32(uint32(a3)>>2)&7)
	a = m.M
	if C == 0 {
		o = 508
		p = x
		q = k
		r = 0
		u = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G22
	if dD == dE {
		goto ay
	}
	ba = -2147483647
	bb = b + 76
	aq = 0
	D = e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn895(m, D, bb, ba)
	a = m.M
	Fn871(m, aq)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bg = 508
	if E == 0 {
		d = bg
		goto a
	}
	ar = 0
	Fn934(m, E, ar, ar, ar)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		d = bg
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	bj = 508
	if bi == 0 {
		aG = bj
		aH = E
		goto l
	}
	d = bj
	goto a
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ba = 2
	bb = b + 72
	aq = ap
	D = ao
	goto az
ah:
	dI = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	s = dI
	goto ai
aj:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[21])))
	bm = Fn1057(m, s, dK)
	a = m.M
	if !(0 <= bm) {
		aa = 510
		ab = s
		goto z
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
	if bm == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aC:
	bq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[22])))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[23])))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dL, as, dM)
	a = m.M
	if F == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		l = F
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	l = F
I:
	bu = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[22])))
	at = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[24])))
	dR = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, at, dR)
	a = m.M
	if G == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		h = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
	h = G
J:
	dV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[14])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bz == 0 {
		goto aF
	}
	dX = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	y = dX
aG:
	H = 511
	if y != 0 {
		goto aH
	}
	o = H
	p = h
	q = 0
	r = l
	u = c
	goto c
d:
	az = N
	aA = O
	aB = l
	aC = c
	goto p
K:
	N = 511
	O = 0
	goto d
L:
	aD = 515
	aE = 0
	aF = c
	goto o
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		N = H
		O = J
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		N = H
		O = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	N = H
	O = J
	goto d
i:
	d5 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[14])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bY == 0 {
		goto aJ
	}
	d7 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	t = d7
aK:
	if t != 0 {
		goto aL
	}
	d = 512
	goto a
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aM
	}
	dN = m.G17
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bt = Fn899(m, as)
	a = m.M
	if bt == 0 {
		goto A
	}
	l = bt
	goto I
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aN
	}
	dS = m.G17
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bw, dT)
	a = m.M
	if dU == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bx = Fn899(m, at)
	a = m.M
	if bx == 0 {
		goto K
	}
	h = bx
	goto J
aF:
	dY = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	y = dY
	goto aG
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G22
	if dZ == d0 {
		goto aO
	}
	I = h
	z = 0
	bE = b + 84
	bF = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	n = Fn895(m, I, bE, bF)
	a = m.M
	if z == 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = 0
	if n == J {
		N = H
		O = J
		goto d
	}
	bM = 0
	K = Fn997(m, l, n, bM)
	a = m.M
	if K == bM {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	if V != 0 {
		goto aQ
	}
	d = 511
	goto a
aO:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	I = au
	z = av
	bE = b + 80
	bF = 3
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	t = d8
	goto aK
aL:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	bZ = Fn1057(m, t, ea)
	a = m.M
	if !(0 <= bZ) {
		aa = 512
		ab = t
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if bZ == 0 {
		goto r
	}
	eb = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[28])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if b3 == 0 {
		goto aT
	}
	ed = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	f = ed
aU:
	b4 = 513
	if f == 0 {
		d = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aV:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	W = m.Env.PyObject_VectorcallMethod(m, eg, b+80, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto s
	}
	aw = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b9 = aw
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8
aW:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if W == 0 {
		d = b4
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	X = m.Env.PyObject_VectorcallMethod(m, ei, b+80, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if X != 0 {
		goto aY
	}
	d = 514
	goto a
aT:
	ee = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	f = ee
	goto aU
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aZ:
	cj = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[31])))
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ej, ax, ek)
	a = m.M
	if L == 0 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		A = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ck + 1
	A = L
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if Y != 0 {
		goto a1
	}
	d = 515
	goto a
a0:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	el = m.G17
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cl, em)
	a = m.M
	if en == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn899(m, ax)
	a = m.M
	if cm == 0 {
		goto L
	}
	A = cm
	goto W
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	eq = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[28])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cu == 0 {
		goto a3
	}
	es = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	g = es
a4:
	cv = 516
	if g == 0 {
		d = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cw + 1
a5:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cx
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	Z = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto t
	}
	ay = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		cA = ay
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz
a6:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if Z == 0 {
		d = cv
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		B = cE
		goto w
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	B = cG
	goto w
a3:
	et = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	g = et
	goto a4
}
func Fn1169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dh, b, aT, di, X, aU, ap, aV, aq, aW, dj, dk, ar, aX, as, aY int32
	var Y, dl, dm, dn, do, dp, aZ, at, au, a0, dq, a1, a2, av, z, A int32
	var dr, ds, dt, du, a3, a4, v, h, dv, aw, dw, H, a5, a6, dx, dy int32
	var dz, a7, l, dA, a8, dB, a9, dC, dD, k, ba, bb, bc, dE, ax, dF int32
	var I, bd, be, dG, dH, dI, bf, B, dJ, dK, ay, az, bg, bh, bi, bj int32
	var J, bk, C, bl, c, bm, bn, bo, bp, bq, br, bs, dL, aA, dM, K int32
	var bt, bu, bv, dN, dO, dP, aB, dQ, aC, L, bw, dR, dS, bx, Z, by int32
	var dT, bz, dU, dV, dW, bA, aa, bB, bC, bD, bE, bF, bG, bH, bI, dX int32
	var aD, dY, N, bJ, bK, dZ, d0, d1, bL, n, d2, bM, d3, bN, d4, d5 int32
	var o, bO, bP, d6, d7, aE, aF, bQ, bR, bS, bT, O, bU, D, bV, d int32
	var bW, bX, bY, bZ, d8, d9, ea, eb, b0, b1, ec, ed, b2, aG, ee, ef int32
	var p, eg, eh, aH, aI, b3, b4, b5, b6, b7, P, aJ, b8, ei, ej, Q int32
	var b9, ca, aK, cb, cc, cd, ek, aL, el, ce, em, en, eo, ep, E, aM int32
	var eq, er, R, cf, cg, aN, ch, ci, cj, es, ck, et, cl, eu, ev, j int32
	var aO, ew, ex, cm, cn, co, q, ey, cp, ez, eA, cq, eB, eC, eD, eE int32
	var cr, cs, i, ct, cu, cv, cw, cx, cy, cz, eF, aP, eG, S, cA, cB int32
	var eH, eI, eJ, cC, w, eK, cD, cE, eL, eM, cF, ab, cG, eN, eO, eP int32
	var eQ, cH, ac, cI, cJ, cK, cL, cM, T, cN, cO, cP, cQ, cR, aQ, aR int32
	var e, f, g, cS, cT, ad, ae, af, ag, cU, cV, ah, ai, aj, cW, cX int32
	var cY, cZ, c0, c1, c2, F, G, U, c3, aS, r, s, t, c4, c5, x int32
	var y, c6, c7, u, ak, c8, c9, al, da, db, V, am, eR, eS, eT, an int32
	var dc, dd, ao, de, df, dg, W int32
	var eU int64
	_, _ = dn, eT
	dh = m.G0
	b = dh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aT = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = di
	eU = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto d
	}
	if X == 0 {
		goto w
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto x
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 38643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 21106
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, Y+104387, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	dg = m.G1
	Fn886(m, dg+38625, 1694, dg+2447)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 38643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21106
	eR = m.G13
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, am+104387, b+32)
	a = m.M
	goto d
ai:
	V = z + 2
	goto b
aj:
	V = z + 3
	goto b
g:
	a4 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[22])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[35])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aw, dw)
	a = m.M
	if H == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		l = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
	l = H
y:
	dA = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[36])))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a9 == 0 {
		goto al
	}
	dC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	k = dC
am:
	if k != 0 {
		goto an
	}
	ah = l
	ai = 0
	aj = 1695
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		F = 0
		G = ai
		U = aj
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	cY = 0
	if cX != 0 {
		F = cY
		G = ai
		U = aj
		goto h
	}
	cZ = cY
	c0 = ah
	c1 = ai
	c2 = aj
ap:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	F = cZ
	G = c1
	U = c2
h:
	c3 = m.G1
	Fn886(m, c3+38625, U, c3+2447)
	a = m.M
	aS = 0
	if G == aS {
		x = F
		y = aS
		goto m
	}
	r = F
	s = aS
	t = G
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		x = r
		y = s
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		x = r
		y = s
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = r
	y = s
m:
	if x == 0 {
		u = y
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		u = y
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		u = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = y
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = u
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		W = u
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		W = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = u
	goto f
z:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		av = l2
		goto aq
	}
	at = l2
	au = b + 56 + l2<<2
	a0 = aZ
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if dq == 0 {
		V = at
		goto b
	}
	a1 = at + 1
	a2 = a0 + -1
	if a2 != 0 {
		at = a1
		au = au + 4
		a0 = a2
		goto ar
	}
	av = a1
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = av
	A = b + 56 + av<<2
as:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if dr == 0 {
		V = z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ds != 0 {
		goto at
	}
	V = z + 1
	goto b
af:
	do = m.G1
	dp = Fn978(m, l3, aU, b+64, b+56, l2, X, do+38643)
	a = m.M
	if dp < 0 {
		goto d
	}
	goto z
w:
	if l2 != 2 {
		goto ah
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dj = m.G1
	dk = Fn978(m, l3, aU, b+64, b+56, l2, X, dj+38643)
	a = m.M
	if dk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
at:
	dt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dt == 0 {
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if du == 0 {
		goto aj
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto as
	}
	goto g
A:
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		F = ad
		G = af
		U = ag
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		F = ad
		G = af
		U = ag
		goto h
	}
	cZ = ad
	c0 = ae
	c1 = af
	c2 = ag
	goto ap
B:
	cT = 0
	ad = cT
	ae = k
	af = cT
	ag = 1695
	goto A
a:
	cS = m.G1
	Fn886(m, cS+38625, g, cS+2447)
	a = m.M
	r = e
	s = 0
	t = f
	goto c
o:
	bI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[22])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
	dY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aD, dY)
	a = m.M
	if N == 0 {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		n = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	n = N
C:
	d2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[36])))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bN == 0 {
		goto az
	}
	d4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	o = d4
aA:
	if o != 0 {
		goto aB
	}
	ah = n
	ai = c
	aj = 1699
	goto ao
D:
	e = 0
	f = c
	g = 1696
	goto a
p:
	bH = m.G1
	Fn886(m, bH+38625, 1695, bH+2447)
	a = m.M
	u = 0
	goto i
ak:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aC
	}
	dx = m.G17
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a6, dy)
	a = m.M
	if dz == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a7 = Fn899(m, aw)
	a = m.M
	if a7 == 0 {
		goto p
	}
	l = a7
	goto y
al:
	dD = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	k = dD
	goto am
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bc = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[38])))
	dF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ax, dF)
	a = m.M
	if I == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		B = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
	B = I
F:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G22
	if dJ == dK {
		goto aE
	}
	J = k
	bk = b + 68
	C = 0
	bl = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn895(m, J, bk, bl)
	a = m.M
	if C == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if c == 0 {
		goto p
	}
	bs = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[22])))
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[38])))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aA, dM)
	a = m.M
	if K == 0 {
		goto aG
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if bt < 1073741824 {
		goto aH
	}
	if c != K {
		goto r
	}
	goto o
aD:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aI
	}
	dG = m.G17
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, be, dH)
	a = m.M
	if dI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bf = Fn899(m, ax)
	a = m.M
	if bf == 0 {
		goto B
	}
	B = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	J = ay
	bk = b + 64
	C = az
	bl = 3
	goto aF
r:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = m.G37
	if dR != dS {
		goto aL
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bx <= Z {
		goto J
	}
	if Z <= bx>>1 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z + 1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(dT+Z<<2))) = c
j:
	bD = 0
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		r = bD
		s = bE
		t = c
		goto c
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	r = bD
	s = bG
	t = c
	goto c
K:
	if 1073741823 < aC {
		goto L
	}
	bw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto o
	}
	goto r
aG:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aN
	}
	dN = m.G17
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bv, dO)
	a = m.M
	if dP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aB = Fn899(m, aA)
	a = m.M
	if aB == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dQ
	L = aB
	goto K
aH:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	aC = bu
	L = K
	goto K
L:
	if c == L {
		goto o
	}
	goto r
aL:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bA = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), bA)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = bA
	f = c
	g = 1697
	goto a
J:
	bz = 0
	dU = m.Env.PyList_Append(m, h, c)
	a = m.M
	if bz <= dU {
		goto j
	}
	e = bz
	f = c
	g = 1697
	goto a
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto j
s:
	e = 0
	f = c
	g = 1699
	goto a
ay:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aP
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bK, d0)
	a = m.M
	if d1 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bL = Fn899(m, aD)
	a = m.M
	if bL == 0 {
		goto s
	}
	n = bL
	goto C
az:
	d5 = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	o = d5
	goto aA
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d7 = m.G22
	if d6 == d7 {
		goto aQ
	}
	O = o
	bU = b + 68
	D = 0
	bV = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	d = Fn895(m, O, bU, bV)
	a = m.M
	if D == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	if d == 0 {
		goto s
	}
	d8 = m.G12
	if d == d8 {
		goto O
	}
	d9 = m.G11
	if d == d9 {
		goto O
	}
	ea = m.G5
	if d != ea {
		goto aS
	}
O:
	eb = m.G12
	b1 = base.B2i32(d == eb)
aT:
	if b1 != 0 {
		goto aU
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[40])))
	b2 = Fn1069(m, v, ed)
	a = m.M
	if 0 <= b2 {
		goto aV
	}
	e = d
	f = c
	g = 1701
	goto a
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + 1
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	O = aE
	bU = b + 64
	D = aF
	bV = 2
	goto aR
aS:
	b0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aT
	}
	e = d
	f = c
	g = 1700
	goto a
u:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = d
	f = c
	g = aR
	goto a
aU:
	es = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[41])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cl == 0 {
		goto aY
	}
	eu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	j = eu
aZ:
	aO = 1705
	if j == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G32
	if ew != ex {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		q = d
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	q = d
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cp == 0 {
		goto a1
	}
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+8445)
	a = m.M
	if eA != 0 {
		goto v
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, j, q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		i = cq
		goto R
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto v
	}
	eC = m.G1
	eD = m.G18
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+40250)
	a = m.M
v:
	T = q
a2:
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if T == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		e = d
		f = c
		g = aO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	cR = 1705
	if cQ != 0 {
		e = d
		f = c
		g = cR
		goto a
	}
	aQ = T
	aR = cR
	goto u
aV:
	if b2 == 0 {
		goto a3
	}
	aG = 1703
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[42])))
	p = Fn883(m, ef)
	a = m.M
	if p == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G22
	if eg == eh {
		goto a4
	}
	b7 = b + 68
	P = p
	aJ = 0
	b8 = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	Q = Fn895(m, P, b7, b8)
	a = m.M
	Fn871(m, aJ)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if Q == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	aK = 0
	Fn934(m, Q, aK, aK, aK)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cb {
		e = d
		f = c
		g = aG
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc
	cd = 1703
	if cc == 0 {
		aQ = Q
		aR = cd
		goto u
	}
	e = d
	f = c
	g = cd
	goto a
a3:
	ek = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[44])))
	el = m.G5
	if aL == el {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	en = m.G25
	if ce == en {
		goto U
	}
	if em&268435456 == 0 {
		goto U
	}
a6:
	eo = m.Env.PyNumber_Remainder(m, aL, v)
	a = m.M
	E = eo
a7:
	aM = 1704
	if E == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eq = m.G26
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	R = Fn895(m, er, b+68, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if R == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	aN = 0
	Fn934(m, R, aN, aN, aN)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		e = d
		f = c
		g = aM
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	cj = 1704
	if ci == 0 {
		aQ = R
		aR = cj
		goto u
	}
	e = d
	f = c
	g = cj
	goto a
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b3 + 1
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b4 + 1
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	b7 = b + 64
	P = aH
	aJ = aI
	b8 = 2
	goto a5
U:
	ep = m.Env.PyUnicode_Format(m, aL, v)
	a = m.M
	E = ep
	goto a7
aY:
	ev = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	j = ev
	goto aZ
a0:
	cn = 0
	co = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if co == cn {
		T = cn
		goto a2
	}
	q = co
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cz = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[22])))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aP, eG)
	a = m.M
	if S == 0 {
		goto ba
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		w = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cA + 1
	w = S
aa:
	eK = m.Env.PyObject_SetItem(m, w, v, i)
	a = m.M
	if 0 <= eK {
		goto bb
	}
	ad = d
	ae = w
	af = i
	ag = 1706
	goto A
a1:
	cr = 0
	cs = m.Env.PyObject_Call(m, j, q, cr)
	a = m.M
	if cs == cr {
		goto v
	}
	i = cs
	goto R
ab:
	e = d
	f = i
	g = 1706
	goto a
ba:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bc
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cB, eI)
	a = m.M
	if eJ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cC = Fn899(m, aP)
	a = m.M
	if cC == 0 {
		goto ab
	}
	w = cC
	goto aa
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G37
	if eL != eM {
		goto bd
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF <= ab {
		goto ad
	}
	if ab <= cF>>1 {
		goto ad
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cG + 1
be:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab + 1
	eN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eN+ab<<2))) = i
k:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL <= 1073741823 {
		goto bf
	}
	r = d
	s = cK
	t = i
	goto c
ae:
	e = d
	f = i
	g = 1707
	goto a
bd:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cH = 0
	ac = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483646), cH)
	a = m.M
	if ac == cH {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto k
ad:
	eO = m.Env.PyList_Append(m, h, i)
	a = m.M
	if 0 <= eO {
		goto k
	}
	goto ae
bf:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	r = d
	s = cM
	t = i
	goto c
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var du, d, b, dv, dw, be, dx, dy, dz, h, au, bf, bg, dA, av, dB int32
	var aw, bh, X, bi, bj, K, D, dC, c, L, dD, e, bk, dE, dF, ax int32
	var bl, dG, bm, u, dH, dI, dJ, dK, dL, Y, bn, bo, dM, bp, dN, Z int32
	var ay, bq, br, bs, bt, bu, N, bv, bw, az, aA, aB, dO, dP, bx, by int32
	var dQ, aC, bz, dR, bA, v, dS, dT, dU, dV, dW, aa, bB, bC, dX, dY int32
	var dZ, d0, d1, bD, d2, aD, d3, d4, d5, aE, bE, d6, d7, aF, d8, d9 int32
	var bF, ea, aG, eb, ec, aH, bG, ed, ab, ee, bH, ef, bI, eg, aI, eh int32
	var ei, ac, ej, bJ, ek, bK, el, aJ, em, w, en, eo, ep, eq, er, ad int32
	var bL, bM, aK, aL, E, bN, es, et, f, bO, bP, G, bQ, bR, eu, ev int32
	var ae, bS, bT, bU, bV, bW, ew, ex, aM, bX, o, O, bY, ey, ez, bZ int32
	var b0, b1, aN, af, eA, b2, b3, p, aO, x, eB, eC, b4, eD, aP, b5 int32
	var aQ, b6, aR, b7, aS, b8, b9, eE, eF, eG, ca, cb, ag, cc, cd, eH int32
	var ah, eI, eJ, eK, ce, eL, ai, eM, cf, cg, g, aT, ch, ci, eN, aU int32
	var eO, aV, cj, aj, ck, cl, aW, eP, cm, aX, cn, co, H, cp, n, cq int32
	var k, aY, cr, cs, eQ, ct, aZ, cu, eR, a0, cv, ak, cw, cx, cy, eS int32
	var a1, eT, P, cz, cA, eU, eV, eW, cB, y, eX, eY, a2, a3, cC, cD int32
	var cE, cF, Q, I, cG, cH, eZ, e0, e1, e2, J, cI, cJ, cK, cL, a4 int32
	var e3, cM, cN, cO, al, e4, a5, cP, e5, e6, cQ, e7, e8, a6, cR, am int32
	var cS, cT, e9, fa, fb, cU, fc, a7, fd, cV, cW, cX, fe, ff, a8, cY int32
	var cZ, c0, R, fg, fh, fi, fj, c1, c2, c3, fk, fl, an, fm, fn, S int32
	var c4, c5, c6, a9, c7, fo, c8, ao, c9, da, ap, db, aq, dc, dd, T int32
	var fp, fq, fr, fs, de, df, dg, ar, ft, ba, dh, fu, fv, di, dj, dk int32
	var q, r, s, t, z, A, F, B, C, dl, dm, dn, do, dp, dq, dr int32
	var ds, i, j, l, bb, fw, dt, U, as, at, bc, bd int32
	var fx, fy, V, W float64
	du = m.G0
	d = du - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		bc = d
		bd = 0
	}
A:
	m.G0 = bc + 16
	return bd
i:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn1795(m, U)
	a = m.M
	bc = as
	bd = at
	goto A
c:
	bb = 0
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fw == bb {
		U = i
		as = j
		at = bb
		goto i
	}
	dt = m.G1
	Fn1906(m)
	a = m.M
	Fn1782(m, dt+13897, l, dt+798)
	a = m.M
	U = i
	as = j
	at = bb
	goto i
f:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if z == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto m
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		i = l0
		j = d
		l = A
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = l0
	j = d
	l = A
	goto c
d:
	z = q
	A = r
	F = s
	B = t
	C = 0
	goto f
o:
	q = p
	r = 329
	s = o
	t = 0
	goto d
C:
	q = 0
	r = di
	s = dj
	t = dk
	goto d
j:
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto ab
	}
	i = l0
	j = d
	l = 329
	goto c
aa:
	if l2 != 0 {
		goto ac
	}
	i = l0
	j = d
	l = 344
	goto c
Z:
	dw = m.G5
	if l2 == dw {
		goto j
	}
	be = 327
	if l2 == 0 {
		i = l0
		j = d
		l = be
		goto c
	}
	dx = m.G1
	dy = m.G13
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+29677)
	a = m.M
	i = l0
	j = d
	l = be
	goto c
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		bg = au
		goto ad
	}
	bf = au + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	bg = bf
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA < 1 {
		aM = bg
		goto D
	}
	av = 0
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(dB+av<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
af:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if X == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	K = 347
	D = 0
	dC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn1879(m, dC, D, D)
	a = m.M
	if c == D {
		di = K
		dj = h
		dk = D
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = m.G23
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != dD {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G23
	if bk != dE {
		goto ah
	}
	fx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(fx, fy) != 0 {
		goto a
	}
	f = 1
b:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if f == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
ai:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ae = m.Env.PyObject_VectorcallMethod(m, ev, d, int32(-2147483647), bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if ae != 0 {
		goto aj
	}
	q = 0
	r = 348
	s = h
	t = D
	goto d
D:
	if 1073741823 < aM {
		goto j
	}
	bX = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ak:
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = ex
	goto D
al:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = base.B2i32(es-et == 0)
	goto b
e:
	bN = 0
	if bN <= E {
		f = E
		goto b
	}
	z = c
	A = K
	F = h
	B = 0
	C = bN
	goto f
q:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	E = aK
	goto e
g:
	w = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if w == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	en = m.G12
	if w == en {
		goto G
	}
	eo = m.G11
	if w == eo {
		goto G
	}
	ep = m.G5
	if w != ep {
		goto am
	}
G:
	eq = m.G12
	ad = base.B2i32(w == eq)
an:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		E = ad
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		E = ad
		goto e
	}
	aK = ad
	aL = w
	goto q
a:
	f = 0
	goto b
ag:
	dM = m.G24
	if L != dM {
		goto ao
	}
	if c == e {
		f = 1
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G24
	if bp != dN {
		goto ap
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != ay {
		goto aq
	}
	N = int32(uint32(Z) >> 3)
ar:
	if N == 0 {
		f = 1
		goto b
	}
	if N == 1 {
		goto al
	}
	bv = N << 2
	bw = 8
	az = c + bv + bw
	aA = N
	aB = e + bv + bw
as:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = dO - dP
	if uint32(aA) < 2 {
		goto at
	}
	by = -4
	if bx == 0 {
		az = az + by
		aA = aA + -1
		aB = aB + by
		goto as
	}
at:
	f = base.B2i32(bx == 0)
	goto b
ah:
	dF = m.G24
	if bk != dF {
		goto g
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ax) {
		goto au
	}
	bl = 1
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(V, base.F64_convert_i32_s(dG*(bl-ax&3))) != 0 {
		f = bl
		goto b
	}
	goto a
au:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(V)<<1) {
		goto a
	}
	bm = ax & 3
	if base.F64_ge(V, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto a
	}
	if base.F64_lt(V, float64(1.073741824e+09)) != 0 {
		goto a
	}
aw:
	u = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if u == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dH = m.G12
	if u == dH {
		goto H
	}
	dI = m.G11
	if u == dI {
		goto H
	}
	dJ = m.G5
	if u != dJ {
		goto ax
	}
H:
	dK = m.G12
	Y = base.B2i32(u == dK)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		E = Y
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo == 0 {
		aK = Y
		aL = u
		goto q
	}
	E = Y
	goto e
av:
	if bm == 0 {
		goto a
	}
	if base.F64_gt(V, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aw
ax:
	dL = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	Y = dL
	goto ay
ao:
	dX = m.G25
	if L != dX {
		goto az
	}
	if c != e {
		goto aA
	}
	f = 1
	goto b
ap:
	dQ = m.G23
	if bp != dQ {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto aB
	}
	bz = 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(W, base.F64_convert_i32_s(dR*(bz-aC&3))) != 0 {
		f = bz
		goto b
	}
	goto a
aq:
	bq = 3
	br = Z & bq
	if br != ay&bq {
		f = 0
		goto b
	}
	bs = 0
	bt = 3
	bu = int32(uint32(Z) >> (uint(bt) % 32))
	if base.B2i32(bu-int32(uint32(ay)>>(uint(bt)%32)) != bs)&base.B2i32(br != 1) != 0 {
		f = bs
		goto b
	}
	N = bu
	goto ar
aB:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		goto a
	}
	bA = aC & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto aC
	}
	if 1 < uint32(bA) {
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto a
	}
aD:
	v = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if v == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dS = m.G12
	if v == dS {
		goto I
	}
	dT = m.G11
	if v == dT {
		goto I
	}
	dU = m.G5
	if v != dU {
		goto aE
	}
I:
	dV = m.G12
	aa = base.B2i32(v == dV)
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		E = aa
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC == 0 {
		aK = aa
		aL = v
		goto q
	}
	E = aa
	goto e
aC:
	if bA == 0 {
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aD
aE:
	dW = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aa = dW
	goto aF
az:
	d1 = m.G39
	if L != d1 {
		goto aG
	}
	if c != e {
		goto aH
	}
	f = 1
	goto b
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = m.G25
	if dY != dZ {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, c, e)
	a = m.M
	f = base.B2i32(d0 != 0)
	goto b
aG:
	ec = m.G40
	if L != ec {
		goto g
	}
	aH = 1
	if c == e {
		f = aH
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G40
	if bG != ed {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != ee {
		goto a
	}
	if ab == 0 {
		f = aH
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ef != eg {
		goto a
	}
	aI = 1
	if ab == aI {
		f = aI
		goto b
	}
	eh = m.Env.Memcmp(m, bH, bI, ab)
	a = m.M
	if eh != 0 {
		goto a
	}
	f = aI
	goto b
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = m.G39
	if bD != d2 {
		goto aJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != d3 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if d4 != d5 {
		goto a
	}
	aE = 1
	if aD == aE {
		f = aE
		goto b
	}
	bE = 16
	d6 = m.Env.Memcmp(m, c+bE, e+bE, aD)
	a = m.M
	if d6 == 0 {
		f = aE
		goto b
	}
	goto a
aJ:
	d7 = m.G40
	if bD != d7 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != d8 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if d9 != ea {
		goto a
	}
	aG = 1
	if aF == aG {
		f = aG
		goto b
	}
	eb = m.Env.Memcmp(m, c+16, bF, aF)
	a = m.M
	if eb == 0 {
		f = aG
		goto b
	}
	goto a
aI:
	ei = m.G39
	if bG != ei {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac != ej {
		goto a
	}
	if ac == 0 {
		f = aH
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = e + 16
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ek != el {
		goto a
	}
	aJ = 1
	if ac == aJ {
		f = aJ
		goto b
	}
	em = m.Env.Memcmp(m, bJ, bK, ac)
	a = m.M
	if em == 0 {
		f = aJ
		goto b
	}
	goto a
am:
	er = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ad = er
	goto an
k:
	bW = av + 1
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bW < ew {
		av = bW
		goto ae
	}
	goto ak
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
ab:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = m.G37
	if bY == ey {
		goto aK
	}
	ez = m.G32
	if bY != ez {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		b0 = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ + 1
	b0 = 0
aM:
	b3 = 0
	p = O
	aO = b0
aN:
	x = b3
r:
	if aO != 0 {
		goto aO
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G37
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eB != eC {
		goto aP
	}
	if b4 <= x {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eD+x<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto J
	}
	aS = aP
K:
	ap = x + 1
	db = aS
aQ:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = db
	if aq == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fp = m.G12
	if T == fp {
		goto L
	}
	fq = m.G11
	if T == fq {
		goto L
	}
	fr = m.G5
	if T != fr {
		goto aR
	}
L:
	fs = m.G12
	dg = base.B2i32(T == fs)
aS:
	if dg == 0 {
		x = ap
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ft <= ba {
		goto aT
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ba + 1
	fu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(fu+ba<<2))) = ar
	x = ap
	goto r
aL:
	b1 = 329
	aN = 0
	af = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if af == aN {
		di = b1
		dj = o
		dk = aN
		goto C
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	if b2 == 0 {
		q = af
		r = b1
		s = o
		t = aN
		goto d
	}
	b3 = -1
	p = af
	aO = b2
	goto aN
l:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if ag == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	eH = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if eJ != 0 {
		goto aV
	}
	eK = m.G5
	if 1073741823 < ah {
		U = l0
		as = d
		at = eK
		goto i
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = ah + 1
	U = l0
	as = d
	at = ce
	goto i
aO:
	b8 = m.T0[aO].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if b8 != 0 {
		ap = x
		db = b8
		goto aQ
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto l
	}
	eE = m.G27
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = Fn1806(m, b9, eF)
	a = m.M
	if eG == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto K
aP:
	if b4 <= x {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p+16+x<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto K
	}
	aR = aQ
	b7 = b6
	goto J
aV:
	if 1073741823 < ah {
		goto aW
	}
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(eL))) = ah + 1
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	if ai == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		ci = aT
		goto aX
	}
	ch = aT + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	ci = ch
aX:
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN < 1 {
		a8 = ci
		goto N
	}
	aU = 0
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eO+aU<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cj + 1
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	if aj == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	aW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = Fn1879(m, eP, aW, aW)
	a = m.M
	if cm != 0 {
		goto a0
	}
	q = aW
	r = 335
	s = g
	t = 0
	goto d
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fg = m.G12
	if R == fg {
		goto O
	}
	fh = m.G11
	if R == fh {
		goto O
	}
	fi = m.G5
	if R != fi {
		goto a1
	}
O:
	fj = m.G12
	c2 = base.B2i32(R == fj)
a2:
	if c2 != 0 {
		goto a3
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fl
	an = 343
	fm = m.G13
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	S = Fn1776(m, fn, d+4, -2147483647)
	a = m.M
	if S == c3 {
		i = l0
		j = d
		l = an
		goto c
	}
	c4 = 0
	Fn1817(m, S, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		i = l0
		j = d
		l = an
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		i = l0
		j = d
		l = an
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = l0
	j = d
	l = an
	goto c
P:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
a4:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto h
	}
	goto P
N:
	if 1073741823 < a8 {
		goto h
	}
	cY = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY == 0 {
		goto P
	}
	goto h
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = ff
	goto N
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	H = 336
	cp = 0
	n = m.Env.PyList_New(m, cp)
	a = m.M
	if n == 0 {
		cq = 0
		z = cq
		A = H
		F = g
		B = cq
		C = cp
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		cs = aY
		goto a6
	}
	cr = aY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	cs = cr
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ < 1 {
		a6 = cs
		goto R
	}
	ct = 0
	aZ = ct
	cu = ct
a7:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(eR+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cv + 1
a8:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if ak == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	eT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a1, eT)
	a = m.M
	if P == 0 {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		y = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cz + 1
	y = P
S:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eY = m.G22
	if eX == eY {
		goto ba
	}
	Q = y
	I = 0
	cG = -2147483645
	cH = d | 4
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e2
	J = Fn1776(m, Q, cH, cG)
	a = m.M
	if I == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	a4 = 0
	if J == a4 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = m.Env.PySequence_Contains(m, J, e3)
	a = m.M
	if 0 <= cM {
		goto bc
	}
	z = n
	A = H
	F = g
	B = k
	C = J
	goto f
R:
	if 1073741823 < a6 {
		goto U
	}
	cR = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if am == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if fa == 0 {
		goto a4
	}
	fb = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cU {
		goto bd
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cU + 1
bd:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
V:
	cX = aU + 1
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cX < fe {
		aU = cX
		goto aY
	}
	goto a5
be:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = e8
	goto R
a9:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bf
	}
	eU = m.G17
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cA, eV)
	a = m.M
	if eW == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cB = Fn1785(m, a1)
	a = m.M
	if cB == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	y = cB
	goto S
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC + 1
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cD + 1
bh:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	Q = a2
	I = a3
	cG = 4
	cH = d
	goto bb
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	if cM != 1 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e4 <= a5 {
		goto bi
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a5 + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+a5<<2))) = al
Y:
	cQ = cu + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cQ < e7 {
		aZ = aZ + 4
		cu = cQ
		goto a7
	}
	goto be
bi:
	e6 = m.Env.PyList_Append(m, n, al)
	a = m.M
	if e6 != 0 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	goto Y
a1:
	c1 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= c1 {
		c2 = c1
		goto a2
	}
	i = l0
	j = d
	l = 342
	goto c
a3:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		c8 = a9
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = fo
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = d
	bd = c8
	goto A
aR:
	de = 0
	df = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if de <= df {
		dg = df
		goto aS
	}
	q = p
	r = 329
	s = o
	t = de
	goto d
aT:
	fv = m.Env.PyList_Append(m, o, ar)
	a = m.M
	if fv == 0 {
		x = ap
		goto r
	}
	goto o
	goto o
}
func Fn3285(m *base.Module) int32 {
	a := m.M
	var aJ, b, S, d, D, aK, aL, aM, aN, T, E, aO, aP, aQ, aR, U int32
	var x, aS, aT, aU, aV, aW, V, F, aX, aY, aZ, a0, W, G, a1, a2 int32
	var a3, a4, X, H, a5, a6, a7, a8, Y, n, a9, ba, bb, bc, bd, be int32
	var bf, Z, I, bg, bh, bi, bj, aa, c, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ab, bP, O, P, bQ, bR, bS, bT int32
	var bU, ac, r, bV, bW, bX, bY, bZ, b0, ad, s, b1, b2, b3, b4, b5 int32
	var b6, ae, y, b7, b8, b9, ca, cb, af, h, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, ag, J, cl, cm, cn, co, ah, k, cp, cq, cr, cs, ai int32
	var ct, cu, cv, aj, z, cw, cx, cy, cz, cA, ak, i, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, al, o, cK, cL, cM, cN, cO, cP, cQ, am, f int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, an, p, c8, c9, da, db, dc, dd, de, ao, t, df, dg, ap, dh int32
	var di, dj, aq, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, ar, e, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, as, j, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, at, u, dZ, d0, d1, d2, d3, d4, au, v, d5, d6, d7, d8, d9 int32
	var ea, av, A, eb, ec, ed, ee, aw, w, ef, eg, eh, ei, ej, ek, ax int32
	var B, el, em, en, eo, ep, ay, K, eq, er, es, et, az, L, eu, ev int32
	var ew, ex, aA, l, ey, ez, eA, eB, eC, eD, eE, eF, aB, q, eG, eH int32
	var eI, eJ, eK, eL, eM, aC, C, eN, eO, eP, eQ, eR, aD, aE, aF, Q int32
	var aG, R, aH, aI, N int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq int64
	aJ = m.G0
	b = aJ - 448
	m.G0 = b
	S = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		N = S
		goto b
	}
	D = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aK
	eS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eS
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	T = Fn3305(m, b+264, b+272, aL, aM, aN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aO
	eT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	U = Fn3305(m, b+256, b+272, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aT
	eU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	V = Fn3305(m, b+248, b+272, aU, aV, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64]))) = V
	if V == 0 {
		goto a
	}
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aX
	eV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[67])))
	W = Fn3305(m, b+240, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	eW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	X = Fn3305(m, b+232, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	eX = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eX
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	Y = Fn3305(m, b+224, b+272, a6, a7, a8, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77]))) = Y
	if Y == 0 {
		goto a
	}
	n = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bc
	eY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eY
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	Z = Fn3305(m, b+216, b+272, bd, be, bf, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = Z
	if Z == 0 {
		goto a
	}
	I = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bg
	eZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	bi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	aa = Fn3305(m, b+208, b+272, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[89]))) = aa
	if aa == 0 {
		goto a
	}
	c = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bO
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ab
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bP
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	ac = Fn3305(m, b+200, b+272, bU, bT, bS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bX
	e1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[128])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[129])))
	ad = Fn3305(m, b+192, b+272, bY, bZ, b0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[130]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b3
	e2 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	ae = Fn3305(m, b+184, b+272, b4, b5, b6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
	af = Fn3305(m, b+176, b+272, b9, ca, cb, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140]))) = af
	if af == 0 {
		goto a
	}
	h = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ch
	e4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	ag = Fn3305(m, b+168, b+272, ci, cj, ck, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cl
	e5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	ah = Fn3305(m, b+160, b+272, cm, cn, co, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[151]))) = ah
	if ah == 0 {
		goto a
	}
	k = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ai
	e6 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	aj = Fn3305(m, b+152, b+272, ct, cu, cv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cx
	e7 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	cy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[161])))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[162])))
	ak = Fn3305(m, b+144, b+272, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[163]))) = ak
	if ak == 0 {
		goto a
	}
	i = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	al = Fn3305(m, b+136, b+272, cH, cI, cJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cN
	e9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	am = Fn3305(m, b+128, b+272, cO, cP, cQ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175]))) = am
	if am == 0 {
		goto a
	}
	f = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c4
	fa = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	an = Fn3305(m, b+120, b+272, c5, c6, c7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = db
	fb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	ao = Fn3305(m, b+112, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	fc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	dh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	di = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	aq = Fn3305(m, b+104, b+272, dh, di, dj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = du
	fd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	ar = Fn3305(m, b+96, b+272, dv, dw, dx, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))) = ar
	if ar == 0 {
		goto a
	}
	e = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dM
	fe = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	as = Fn3305(m, b+88, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dV
	ff = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	at = Fn3305(m, b+80, b+272, dW, dX, dY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229]))) = at
	if at == 0 {
		goto a
	}
	u = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	fg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233])))
	au = Fn3305(m, b+72, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	fh = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	av = Fn3305(m, b+64, b+272, d8, d9, ea, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eb
	fi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	ee = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241])))
	aw = Fn3305(m, b+56, b+272, ec, ed, ee, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242]))) = aw
	if aw == 0 {
		goto a
	}
	w = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eh
	fk = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fk
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[244])))
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[245])))
	ax = Fn3305(m, b+48, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246]))) = ax
	if ax == 0 {
		goto a
	}
	B = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	fl = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[248])))
	ay = Fn3305(m, b+40, b+272, en, eo, ep, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[249]))) = ay
	if ay == 0 {
		goto a
	}
	K = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eq
	fm = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	et = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	az = Fn3305(m, b+32, b+272, er, es, et, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253]))) = az
	if az == 0 {
		goto a
	}
	L = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eu
	fn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[52])))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	ex = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[256])))
	aA = Fn3305(m, b+24, b+272, ev, ew, ex, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[257]))) = aA
	if aA == 0 {
		goto a
	}
	l = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eC
	fo = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	aB = Fn3305(m, b+16, b+272, eD, eE, eF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eJ
	fp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fp
	eK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[267])))
	aC = Fn3305(m, b+8, b+272, eK, eL, eM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[268]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eO
	fq = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[271])))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[272])))
	aD = Fn3305(m, b, b+272, eP, eQ, eR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[273]))) = aD
	if aD == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		N = 0
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	Q = 0
	if aF == Q {
		aI = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 448
	return N
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = aI
	goto b
a:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		N = S
		goto b
	}
	R = -1
	aH = aG + R
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		N = R
		goto b
	}
	aI = R
	goto c
}
func Fn3778(m *base.Module, l0 int32) int32 {
	a := m.M
	var db, d, dc, aW, dd, de, df, aX, aY, aa, aq, aZ, a0, a1, a2, a3 int32
	var a4, ar, dg, dh, di, dj, as, a5, at, a6, dk, a7, au, dl, a8, dm int32
	var a9, ba, bb, bc, bd, be, bf, av, p, T, bg, bh, aw, dn, do, J int32
	var ab, z, dp, dq, bi, bj, dr, bk, bl, ax, U, ds, dt, ay, ac, az int32
	var aA, ad, ae, aB, af, aC, aD, du, dv, bm, bn, ag, dw, ah, bo, bp int32
	var dx, bq, br, dy, bs, ai, aE, aF, bt, bu, aG, dz, dA, dB, bv, dC int32
	var bw, V, bx, by, bz, bA, dD, dE, bB, dF, dG, dH, dI, aH, dJ, dK int32
	var dL, dM, aI, dN, dO, bC, dP, dQ, s, aJ, dR, dS, bD, dT, K, dU int32
	var A, bE, dV, bF, L, bG, dW, dX, dY, bH, bI, bJ, bK, bL, dZ, d0 int32
	var B, bM, d1, bN, N, bO, d2, d3, d4, bP, bQ, bR, bS, bT, d5, r int32
	var bU, bV, aj, bW, O, bX, d6, d7, d8, bY, bZ, P, b0, d9, ea, eb int32
	var b1, b2, b3, b4, b5, ec, Q, aK, b6, ed, ee, ef, b7, b8, eg, eh int32
	var x, ei, b9, ej, ca, ek, el, C, cb, cc, aL, cd, em, en, eo, ce int32
	var cf, ep, eq, R, e, cg, ch, ci, ak, f, cj, ck, cl, i, cm, aM int32
	var cn, er, es, g, et, eu, co, cp, q, aN, cq, ev, ew, ex, cr, ey int32
	var ez, eA, eB, eC, eD, cs, eE, eF, ct, cu, cv, eG, eH, D, eI, cw int32
	var eJ, eK, eL, cx, cy, cz, cA, cB, cC, cD, cE, o, cF, al, cG, eM int32
	var eN, eO, cH, cI, eP, eQ, eR, aO, cJ, eS, eT, eU, am, eV, eW, eX int32
	var eY, y, eZ, W, cK, cL, e0, e1, e2, cM, cN, S, cO, cP, e3, e4 int32
	var e5, cQ, cR, an, ao, aP, aQ, aR, cS, j, h, k, l, n, cT, cU int32
	var t, u, v, w, cV, cW, X, Y, Z, E, F, G, cX, cY, H, I int32
	var cZ, c0, c1, e6, e7, e8, aS, aT, c2, c3, c4, c5, b, c, e9, c6 int32
	var fa, fb, aU, c7, ap, fc, c8, c9, fd, fe, ff, fg, fh, fi, da, aV int32
	var fj, fk int64
	_, _, _ = dk, eI, eZ
	db = m.G0
	d = db - 256
	m.G0 = d
	dc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[274])))
	if aW == 0 {
		goto L
	}
	if aW != l0 {
		goto M
	}
	aV = 0
m:
	m.G0 = d + 256
	return aV
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
N:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[274]))) = l0
	aa = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[275]))) = aa
	aq = 0
	if aa != 0 {
		goto O
	}
	b = aq
	c = 1
a:
	e9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[274])))
	if c6 == 0 {
		goto P
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[275])))
	if b^1|base.B2i32(fb == 0) != 0 {
		ap = c6
		goto Q
	}
	aU = m.G1
	Fn3791(m, aU+34528, c, aU+1901)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[274])))
	if c7 == 0 {
		goto c
	}
	ap = c7
Q:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[274]))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[274])))
	if fi != 0 {
		goto R
	}
	da = -1
S:
	aV = da
	goto m
M:
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+102155)
	a = m.M
	aV = -1
	goto m
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
T:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[276]))) = a1
	if a1 == 0 {
		b = aq
		c = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[277]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = 0
	ar = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[274])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[276])))
	di = m.Env.PyObject_SetAttrString(m, dg, ar+79008, dh)
	a = m.M
	if !(a4 <= di) {
		b = a4
		c = 1
		goto a
	}
	dj = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dj)))
	if as&-65536 == 51314688 {
		goto U
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 34533
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 43003
	a6 = d + 48
	dk = m.Env.PyOS_snprintf(m, a6, int32(200), at+57353, d+a5)
	a = m.M
	a7 = 1
	au = 0
	dl = m.Env.PyErr_WarnEx(m, au, a6, a7)
	a = m.M
	if dl < au {
		b = au
		c = a7
		goto a
	}
U:
	a8 = 0
	dm = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[278]))) = a9
	if a9 == 0 {
		b = a8
		c = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+104795, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[279]))) = bc
	if bc == 0 {
		b = ba
		c = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+104795, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[280]))) = bf
	if bf == 0 {
		b = bd
		c = 1
		goto a
	}
	av = 0
	p = m.Env.PyBytes_FromStringAndSize(m, av, int32(707))
	a = m.M
	if p == av {
		b = av
		c = 1
		goto a
	}
	T = p + 16
	bg = 0
	bh = bg
	aw = bg
V:
	dn = m.G1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+301520+aw))))
	J = bh
	ab = do | 65280
	z = aw + 1
W:
	if ab&1 == 0 {
		goto X
	}
	dp = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+301520+z))))
	*(*uint8)(unsafe.Add(a, uint32(T+J))) = uint8(dq)
	bi = 1
	ad = J + bi
	ae = z + bi
Y:
	if 707 <= uint32(ad) {
		goto Z
	}
	if ab&512 == 0 {
		bh = ad
		aw = ae
		goto V
	}
	J = ad
	ab = int32(uint32(ab) >> 1)
	z = ae
	goto W
Z:
	if ae != 507 {
		goto aa
	}
	aB = 0
	af = aB
	aC = aB
	aD = aB
ab:
	du = m.G1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+301344+af))))
	bm = dv & 63
	bn = 0
	ag = m.Env.PyUnicode_DecodeUTF8(m, T+aC, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	if ag == bn {
		ah = ag
		goto n
	}
	if uint32(aD) < 7 {
		ah = ag
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = dw
n:
	if ah != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	b = 0
	c = 1
	goto a
X:
	bj = z + 2
	dr = m.G1
	bk = dr + 301520 + z
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ax = bl & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto ad
	}
	ay = bj
	ac = U
	az = ax
o:
	aA = ac + 3
	if aA == 0 {
		goto ae
	}
	base.MemoryCopy(m, T+J, T+(J-(az+ac))+-3, aA)
ae:
	ad = aA + J
	ae = ay
	goto Y
ad:
	if !(base.I32_extend8_s(U) < 0) {
		ay = bj
		ac = U & 31
		az = U<<2&384 + ax
		goto o
	}
	ds = m.G1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+301520+z+2))))
	ay = z + 3
	ac = dt
	az = U<<7&16256 + ax
	goto o
p:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = c4
	c = c5
	goto a
aa:
	e6 = m.G1
	e7 = m.G6
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	m.Env.PyErr_SetString(m, e8, e6+56996)
	a = m.M
	aS = 0
	aT = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		b = aS
		c = aT
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		b = aS
		c = aT
		goto a
	}
	c4 = aS
	c5 = aT
	goto p
af:
	dy = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, T+bq, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[281]))) = bs
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		goto ag
	}
	aE = 0
	aF = 1
	if 1073741823 < ai {
		b = aE
		c = aF
		goto a
	}
	bt = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt == 0 {
		c4 = aE
		c5 = aF
		goto p
	}
	b = aE
	c = aF
	goto a
ac:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx+821268+af+88))) = ah
	bq = aC + bm
	br = aD + 1
	if br != 44 {
		af = af + 4
		aC = bq
		aD = br
		goto ab
	}
	goto af
ag:
	if 1073741823 < ai {
		goto q
	}
	bu = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aG = 88
ah:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+821268+aG)))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		goto h
	}
	bv = aG + 4
	if bv != 268 {
		aG = bv
		goto ah
	}
	dC = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	bw = 1
	V = m.Env.PyTuple_Pack(m, bw, d)
	a = m.M
	if V == 0 {
		goto ai
	}
	bx = m.G1
	by = Fn3779(m, 0, bx+696160, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[282]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		bB = by
		goto aj
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[282])))
	bB = dE
aj:
	if bB != 0 {
		goto al
	}
ai:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		b = 1
		c = bw
		goto a
	}
al:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG != 0 {
		goto d
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[283])))
	if dI == 0 {
		goto am
	}
	aH = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[274])))
	dK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[284])))
	dL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[285])))
	dM = m.Env.PyObject_SetAttr(m, dJ, dK, dL)
	a = m.M
	if dM < 0 {
		goto d
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto d
	}
	dN = m.G1
	dO = m.Env.PyDict_GetItemString(m, aI, dN+34533)
	a = m.M
	if dO != 0 {
		goto an
	}
	bC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[274])))
	dQ = m.Env.PyDict_SetItemString(m, aI, bC+34533, dP)
	a = m.M
	if dQ < 0 {
		goto d
	}
an:
	s = m.G1
	aJ = m.G10
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[289]))) = s + 821528
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[290]))) = s + 821496
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291]))) = s + 821492
	dR = Fn3780(m)
	a = m.M
	if dR < 0 {
		goto d
	}
	dS = Fn3781(m)
	a = m.M
	if dS < 0 {
		goto d
	}
	bD = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dT
	K = 1
	dU = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[293])))
	A = Fn3782(m, dU, d+48, K)
	a = m.M
	if A != 0 {
		goto ao
	}
	b = K
	c = 3
	goto a
d:
	c1 = 1
	b = c1
	c = c1
	goto a
ao:
	bE = 3
	dV = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[292])))
	L = Fn3783(m, A, bF)
	a = m.M
	if L == 0 {
		an = bE
		ao = A
		goto f
	}
	bG = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[275])))
	dY = m.Env.PyDict_SetItem(m, dX, bF, L)
	a = m.M
	if bG <= dY {
		goto ap
	}
	j = bE
	h = A
	k = bG
	l = L
	n = 0
b:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if l == 0 {
		X = j
		Y = k
		Z = n
		goto i
	}
	t = j
	u = k
	v = l
	w = n
e:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		X = t
		Y = u
		Z = w
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		X = t
		Y = u
		Z = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	X = t
	Y = u
	Z = w
i:
	if Z == 0 {
		H = X
		I = Y
		goto j
	}
	E = X
	F = Y
	G = Z
g:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		H = E
		I = F
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		H = E
		I = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = E
	I = F
j:
	if I == 0 {
		b = K
		c = H
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		b = K
		c = H
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		b = K
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = K
	c = H
	goto a
k:
	cS = 0
	j = aP
	h = aQ
	k = aR
	l = cS
	n = cS
	goto b
f:
	aP = an
	aQ = ao
	aR = 0
	goto k
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	bL = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[295])))
	B = Fn3782(m, d0, d+48, 1)
	a = m.M
	if B == 0 {
		b = 1
		c = 5
		goto a
	}
	bM = 5
	d1 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[294])))
	N = Fn3783(m, B, bN)
	a = m.M
	if N == 0 {
		an = bM
		ao = B
		goto f
	}
	bO = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[275])))
	d4 = m.Env.PyDict_SetItem(m, d3, bN, N)
	a = m.M
	if !(bO <= d4) {
		j = bM
		h = B
		k = bO
		l = N
		n = 0
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bT = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fj
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[297])))
	r = Fn3782(m, d5, d+48, 2)
	a = m.M
	if r == 0 {
		b = 1
		c = 6
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[298])))
	aj = 6
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[296])))
	O = Fn3783(m, r, bW)
	a = m.M
	if O == 0 {
		an = aj
		ao = r
		goto f
	}
	bX = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[275])))
	d8 = m.Env.PyDict_SetItem(m, d7, bW, O)
	a = m.M
	if !(bX <= d8) {
		j = aj
		h = r
		k = bX
		l = O
		n = 0
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = Fn3783(m, r, bV)
	a = m.M
	if P == 0 {
		an = aj
		ao = r
		goto f
	}
	b0 = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[275])))
	eb = m.Env.PyDict_SetItem(m, ea, bV, P)
	a = m.M
	if !(b0 <= eb) {
		j = aj
		h = r
		k = b0
		l = P
		n = 0
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	b5 = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ec
	Q = Fn3784(m, d+48, 3)
	a = m.M
	if Q == 0 {
		b = 1
		c = 8
		goto a
	}
	aK = 0
	b6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[275])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[301])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, Q)
	a = m.M
	if !(aK <= ef) {
		aP = 8
		aQ = Q
		aR = aK
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[294])))
	x = Fn3785(m, eh)
	a = m.M
	if x == 0 {
		b = 1
		c = 14
		goto a
	}
	ei = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[302])))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ca == 0 {
		goto aq
	}
	ek = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, x, b9)
	a = m.M
	C = ek
ar:
	if C != 0 {
		goto as
	}
	aP = 14
	aQ = x
	aR = aK
	goto k
aq:
	el = m.Env.PyObject_GetAttr(m, x, b9)
	a = m.M
	C = el
	goto ar
as:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aL = 0
	cd = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[275])))
	en = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[302])))
	eo = m.Env.PyDict_SetItem(m, em, en, C)
	a = m.M
	if !(aL <= eo) {
		t = 14
		u = 0
		v = C
		w = aL
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[292])))
	R = Fn3785(m, eq)
	a = m.M
	if R == 0 {
		b = 1
		c = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = R
	e = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if e == 0 {
		t = 17
		u = 0
		v = R
		w = aL
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
at:
	ak = 17
	f = Fn3786(m, e)
	a = m.M
	if f == 0 {
		cj = 0
		j = ak
		h = e
		k = cj
		l = e
		n = cj
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	i = Fn3787(m, f)
	a = m.M
	if i == 0 {
		cm = 0
		j = ak
		h = e
		k = cm
		l = cm
		n = f
		goto b
	}
	aM = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[299])))
	er = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[303])))
	es = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[304])))
	g = Fn3788(m, i, f, cn, cn, er, es)
	a = m.M
	if g == 0 {
		j = ak
		h = e
		k = 0
		l = i
		n = f
		goto b
	}
	if f == e {
		goto au
	}
	et = m.G1
	eu = m.Env.PyDict_SetItemString(m, g, et+79956, e)
	a = m.M
	if eu < 0 {
		j = ak
		h = e
		k = g
		l = i
		n = f
		goto b
	}
au:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		t = 17
		u = g
		v = i
		w = f
		goto e
	}
	aN = 17
	cq = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[305])))
	ew = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[306])))
	ex = m.Env.PyDict_SetItem(m, q, ev, ew)
	a = m.M
	if ex < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cr = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[307])))
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[308])))
	eA = m.Env.PyDict_SetItem(m, q, ey, ez)
	a = m.M
	if eA < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = m.G10
	eD = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[309])))
	if eB != eC {
		goto av
	}
	eE = m.Env.PyDict_SetItem(m, g, cs, q)
	a = m.M
	ct = eE
aw:
	if ct < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[299])))
	D = Fn3789(m, i, eH, f, g)
	a = m.M
	if D != 0 {
		goto ax
	}
	t = 17
	u = g
	v = i
	w = f
	goto e
av:
	eF = m.Env.PyObject_SetItem(m, g, cs, q)
	a = m.M
	ct = eF
	goto aw
ax:
	eI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[275])))
	eK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[299])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, D)
	a = m.M
	if !(0 <= eL) {
		j = 17
		h = D
		k = g
		l = i
		n = f
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto G
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto H
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto I
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto J
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 32
		goto a
	}
	cF = 0
	al = 32
	cG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[310])))
	eN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[296])))
	eO = m.Env.PyDict_SetItem(m, o, eM, eN)
	a = m.M
	if eO < cF {
		E = al
		F = cF
		G = o
		goto g
	}
	cH = 0
	cI = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[311])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[312])))
	eR = m.Env.PyDict_SetItem(m, o, eP, eQ)
	a = m.M
	if eR < cH {
		E = al
		F = cH
		G = o
		goto g
	}
	aO = 0
	cJ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[313])))
	eT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[299])))
	eU = m.Env.PyDict_SetItem(m, o, eS, eT)
	a = m.M
	if eU < aO {
		E = al
		F = aO
		G = o
		goto g
	}
	am = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[300])))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[303])))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[275])))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[314])))
	y = Fn3790(m, eV, eW, eX, eY)
	a = m.M
	if y == 0 {
		E = al
		F = aO
		G = o
		goto g
	}
	eZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = o
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	if W == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	cK = 0
	cL = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[275])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[300])))
	e2 = m.Env.PyDict_SetItem(m, e0, e1, y)
	a = m.M
	if !(cK <= e2) {
		t = 32
		u = 0
		v = y
		w = cK
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto d
	}
	cO = 0
	cP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[275])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[315])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, S)
	a = m.M
	if !(cO <= e5) {
		t = 1
		u = 0
		v = S
		w = cO
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
P:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd != 0 {
		goto c
	}
	fe = m.G1
	ff = m.G3
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+34528)
	a = m.M
	goto c
R:
	da = 0
	goto S
}
func Fn5202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, cj, b, d, ck, c, g, r, s, aS, cl, cm, cn, t, aT, co int32
	var u, aU, cp, v, aV, cq, w, aW, cr, x, aX, cs, y, aY, ct, z int32
	var aZ, cu, A, a0, cv, B, a1, cw, C, a2, cx, D, a3, cy, E, a4 int32
	var cz, F, a5, cA, G, a6, cB, H, a7, cC, I, a8, cD, J, a9, cE int32
	var K, ba, cF, L, bb, cG, N, bc, cH, O, bd, cI, P, be, cJ, Q int32
	var bf, cK, R, bg, cL, S, bh, cM, T, bi, cN, U, bj, cO, V, bk int32
	var cP, W, bl, cQ, X, bm, cR, Y, bn, cS, Z, bo, cT, aa, bp, cU int32
	var ab, bq, cV, ac, br, cW, ad, bs, bt, h, bu, ae, cX, i, cY, cZ int32
	var c0, j, bv, c1, af, bw, c2, ag, bx, c3, ah, by, c4, ai, bz, c5 int32
	var aj, bA, c6, ak, bB, c7, al, bC, c8, am, bD, c9, an, bE, da, ao int32
	var bF, db, ap, bG, dc, aq, bH, dd, ar, bI, de, as, bJ, df, at, bK int32
	var dg, au, bL, dh, av, bM, di, aw, bN, dj, ax, bO, dk, ay, bP, dl int32
	var az, bQ, dm, aA, bR, dn, aB, bS, do, aC, bT, dp, aD, bU, dq, aE int32
	var bV, dr, aF, bW, ds, aG, bX, dt, aH, bY, du, aI, bZ, dv, aJ, b0 int32
	var dw, aK, b1, dx, aL, b2, dy, aM, b3, dz, aN, b4, dA, aO, b5, b6 int32
	var k, b7, l, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, aP, aQ, n, b8, b9, ca, cb, cc int32
	var o, ec, ed, ee, p, aR, q, cd, ce, cf, cg, ch, ci, e int32
	_, _ = c0, ee
	f = 0
	cj = m.G0
	b = cj - 384
	m.G0 = b
	base.MemoryFill(m, b+224, f, int32(152))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == f {
		e = f
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+717152, int32(156))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < g {
		p = g
		goto c
	}
	if r == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 104795
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, o+104387, b)
	a = m.M
	p = 0
c:
	aR = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+224+aR)))
	if q == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	cf = aR + 4
	if cf != 152 {
		aR = cf
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ci = m.G1
	Fn5078(m, ci+75327, 220, ci+1639)
	a = m.M
	e = f
a:
	m.G0 = b + 384
	return e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aP = Fn5204(m, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, l, d)
	a = m.M
	aQ = 0
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+224+aQ)))
	if n == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	ca = aQ + 4
	if ca != 152 {
		aQ = ca
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		e = aP
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		e = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aP
	goto a
f:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv < 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = af
p:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c2 != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
q:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c3 != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c4 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ai
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c5 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c6 != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c7 != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c8 != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = am
C:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = an
E:
	da = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if da != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
G:
	db = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if db != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
I:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dc != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
K:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dd != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ar
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if de != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
O:
	df = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if df != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = at
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dg != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = au
S:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dh != 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = av
U:
	di = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if di != 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aw
W:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dj != 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bO + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dk != 0 {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dl != 0 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = az
ac:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dm != 0 {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dn != 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aB
ag:
	do = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if do != 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aC
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dp != 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dq != 0 {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
am:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr != 0 {
		goto ao
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aF
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ds != 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aG
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dt != 0 {
		goto as
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aH
as:
	du = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if du != 0 {
		goto au
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aI
au:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if dv != 0 {
		goto aw
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if dw != 0 {
		goto ay
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aK
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if dx != 0 {
		goto aA
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aL
aA:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dy != 0 {
		goto aC
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aM
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dz != 0 {
		goto aE
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = aN
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dA != 0 {
		goto aG
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aO
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if b6 != 0 {
		l = b6
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = k
	l = k
	goto b
g:
	cl = m.G1
	cm = Fn5203(m, l3, l1+l2<<2, b+64, d, b+224, l2, r, cl+77019, 1)
	a = m.M
	if cm < 0 {
		p = g
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto aJ
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto aL
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = u
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto aN
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v
aN:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto aP
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aR
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto aT
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto aV
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = z
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto aX
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = A
aX:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cv != 0 {
		goto aZ
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cw != 0 {
		goto a1
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cx != 0 {
		goto a3
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = D
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cy != 0 {
		goto a5
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = E
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cz != 0 {
		goto a7
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = F
a7:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cA != 0 {
		goto a9
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cB != 0 {
		goto bb
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = H
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cC != 0 {
		goto bd
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = I
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cD != 0 {
		goto bf
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = J
bf:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cE != 0 {
		goto bh
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K
bh:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cF != 0 {
		goto bj
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
bj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cG != 0 {
		goto bl
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bc + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cH != 0 {
		goto bn
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cI != 0 {
		goto bp
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cJ != 0 {
		goto br
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Q
br:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cK != 0 {
		goto bt
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cL != 0 {
		goto bv
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = S
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cM != 0 {
		goto bx
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
bx:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cN != 0 {
		goto bz
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cO != 0 {
		goto bB
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = V
bB:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if cP != 0 {
		goto bD
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = W
bD:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cQ != 0 {
		goto bF
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = X
bF:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if cR != 0 {
		goto bH
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = Y
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cS != 0 {
		goto bJ
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Z
bJ:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cT != 0 {
		goto bL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aa
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cU != 0 {
		goto bN
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ab
bN:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cV != 0 {
		goto bP
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+144))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ac
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cW != 0 {
		goto bR
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ad
bR:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bt != 0 {
		ae = bt
		goto bT
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bu + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h
	ae = h
bT:
	if l2 != 0 {
		l = ae
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cX != 0 {
		l = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	cY = m.G13
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, i+104387, b+32)
	a = m.M
	p = g
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c1 != 0 {
		goto p
	}
	goto i
	goto i
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, co, b, cp, c, g, n, aT, cq, cr, o, aU, p, q, r, aV int32
	var aW, s, t, aX, cs, aY, aZ, ct, cu, u, a0, v, a1, cv, a2, cw int32
	var cx, cy, w, a3, cz, x, a4, cA, y, a5, cB, z, a6, cC, A, a7 int32
	var cD, B, a8, cE, C, a9, cF, D, ba, cG, E, bb, cH, F, bc, cI int32
	var G, bd, cJ, H, be, cK, I, bf, cL, J, bg, cM, K, bh, cN, L int32
	var bi, cO, N, bj, cP, O, bk, cQ, P, bl, cR, Q, bm, cS, R, bn int32
	var cT, S, bo, cU, T, bp, cV, U, bq, cW, V, br, cX, W, bs, cY int32
	var X, bt, cZ, Y, bu, c0, Z, bv, c1, aa, bw, c2, ab, bx, c3, ac int32
	var by, c4, ad, bz, c5, ae, bA, bB, bC, af, ag, c6, bD, bE, ah, d int32
	var e, c7, c8, c9, da, bF, h, bG, db, ai, bH, dc, aj, bI, dd, ak int32
	var bJ, de, al, bK, df, am, bL, dg, an, bM, dh, ao, bN, di, ap, bO int32
	var dj, aq, bP, dk, ar, bQ, dl, as, bR, dm, at, bS, dn, au, bT, do int32
	var av, bU, dp, aw, bV, dq, ax, bW, dr, ay, bX, ds, az, bY, dt, aA int32
	var bZ, du, aB, b0, dv, aC, b1, dw, aD, b2, dx, aE, b3, dy, aF, b4 int32
	var dz, aG, b5, dA, aH, b6, dB, aI, b7, dC, aJ, b8, dD, aK, b9, dE int32
	var aL, ca, dF, aM, cb, dG, aN, cc, dH, aO, cd, dI, aP, ce, i, dJ int32
	var dK, dL, dM, cf, dN, aQ, j, cg, ch, dO, ci, f, k, dP, dQ, dR int32
	var aR, l, cj, ck, cl, cm, cn int32
	_, _ = dL, dR
	aS = 0
	co = m.G0
	b = co - 352
	m.G0 = b
	base.MemoryFill(m, b+208, aS, int32(140))
	cp = m.G1
	base.MemoryCopy(m, b+64, cp+717584, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aS {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, i+104387, b)
	a = m.M
c:
	aR = 0
l:
	l = *(*int32)(unsafe.Add(a, uint32(b+208+aR)))
	if l == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	cl = aR + 4
	if cl != 140 {
		aR = cl
		goto l
	}
	cm = m.G1
	Fn5078(m, cm+56303, 1082, cm+1639)
	a = m.M
	cn = 0
m:
	m.G0 = b + 352
	return cn
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 56344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 104795
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, k+104387, b+32)
	a = m.M
	goto c
n:
	f = d + 2
	goto a
o:
	f = d + 3
	goto a
b:
	dM = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < cf {
		goto p
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = cf + 1
p:
	aQ = 0
q:
	j = *(*int32)(unsafe.Add(a, uint32(b+208+aQ)))
	if j == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	dO = m.G5
	ci = aQ + 4
	if ci != 140 {
		aQ = ci
		goto q
	}
	cn = dO
	goto m
f:
	if l2 != 1 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG < 1073741824 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
h:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ai
t:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dc != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bI {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bI + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aj
u:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dd != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ak
w:
	de = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if de != 0 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = al
y:
	df = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if df != 0 {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bL {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bL + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dg != 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bM + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = an
C:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dh != 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bN + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ao
E:
	di = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if di != 0 {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
G:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dj != 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
I:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dk != 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bQ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bQ + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
K:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dl != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bR {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bR + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
M:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dm != 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = at
O:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dn != 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bT {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bT + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = au
Q:
	do = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if do != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = av
S:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dp != 0 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bV + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aw
U:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dq != 0 {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bW {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bW + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ax
W:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dr != 0 {
		goto Y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bX {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bX + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ds != 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
aa:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dt != 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bZ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bZ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aA
ac:
	du = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if du != 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	b0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b0 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aB
ae:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dv != 0 {
		goto ag
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aC
ag:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dw != 0 {
		goto ai
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aD
ai:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dx != 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b3 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aE
ak:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dy != 0 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < b4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = b4 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aF
am:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dz != 0 {
		goto ao
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aG
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dA != 0 {
		goto aq
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b6 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aH
aq:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dB != 0 {
		goto as
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+112))
	b7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b7 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b7 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aI
as:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dC != 0 {
		goto au
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aJ
au:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dD != 0 {
		goto aw
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b9 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aK
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dE != 0 {
		goto ay
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ca = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ca {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ca + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aL
ay:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dF != 0 {
		goto aA
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+128))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cb + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aM
aA:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if dG != 0 {
		goto aC
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+132))
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cc + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aN
aC:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dH != 0 {
		goto aE
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cd + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aO
aE:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dI != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ce {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aP
	goto b
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+87)))
	if cr&4 == 0 {
		goto aH
	}
	o = l2 << 2
	aU = l1 + o
	p = b + 64 + o
	q = 0
aI:
	r = q << 2
	aV = *(*int32)(unsafe.Add(a, uint32(l3+16+r)))
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if aW == 0 {
		goto aJ
	}
	s = b + 208 + o
	t = p + 4
	aX = aW
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cs == aV {
		goto aL
	}
	aY = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aZ != 0 {
		s = s + aY
		t = t + aY
		aX = aZ
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = 0
	ct = m.G1
	cu = Fn5205(m, aV, b+64, p, b+348, ct+56344)
	a = m.M
	switch cu + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto aM
	}
i:
	a2 = q + 1
	if a2 != g {
		q = a2
		goto aI
	}
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cy != 0 {
		goto aO
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a3 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
aO:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cz != 0 {
		goto aQ
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a4 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
aQ:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cA != 0 {
		goto aS
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = y
aS:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cB != 0 {
		goto aU
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a6 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = z
aU:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cC != 0 {
		goto aW
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a7 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cD != 0 {
		goto aY
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = B
aY:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cE != 0 {
		goto a0
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
a0:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cF != 0 {
		goto a2
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ba + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
a2:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG != 0 {
		goto a4
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cH != 0 {
		goto a6
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bc + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = F
a6:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cI != 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bd + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = G
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cJ != 0 {
		goto ba
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = H
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cK != 0 {
		goto bc
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = I
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cL != 0 {
		goto be
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bg + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = J
be:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cM != 0 {
		goto bg
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bh + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = K
bg:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cN != 0 {
		goto bi
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bi + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = L
bi:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cO != 0 {
		goto bk
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bj + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = N
bk:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cP != 0 {
		goto bm
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = O
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cQ != 0 {
		goto bo
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = P
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR != 0 {
		goto bq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = Q
bq:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS != 0 {
		goto bs
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bn {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bn + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
bs:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT != 0 {
		goto bu
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bo + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = S
bu:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU != 0 {
		goto bw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bp {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bp + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = T
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV != 0 {
		goto by
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = U
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW != 0 {
		goto bA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < br {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = br + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = V
bA:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX != 0 {
		goto bC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bs + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = W
bC:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cY != 0 {
		goto bE
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bt + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = X
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cZ != 0 {
		goto bG
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Y
bG:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if c0 != 0 {
		goto bI
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bv + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = Z
bI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if c1 != 0 {
		goto bK
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aa
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if c2 != 0 {
		goto bM
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bx {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bx + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ab
bM:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if c3 != 0 {
		goto bO
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+132))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = ac
bO:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if c4 != 0 {
		goto bQ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = ad
bQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if c5 != 0 {
		goto bS
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bA {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bA + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ae
bS:
	if 0 < l2 {
		goto b
	}
	bB = (1 - l2) & 3
	if bB == 0 {
		ah = l2
		goto bU
	}
	bC = bB
	af = l2
	ag = b + 208 + l2<<2
bV:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c6 == 0 {
		f = af
		goto a
	}
	bD = af + 1
	bE = bC + -1
	if bE != 0 {
		bC = bE
		af = bD
		ag = ag + 4
		goto bV
	}
	ah = bD
bU:
	if uint32(l2+2) < 3 {
		goto b
	}
	d = ah
	e = b + 208 + ah<<2
bW:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c7 == 0 {
		f = d
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if c8 != 0 {
		goto bX
	}
	f = d + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	goto g
aH:
	cw = m.G1
	cx = Fn5207(m, l3, b+64, b+208, l2, g, cw+56344, 1)
	a = m.M
	if cx < 0 {
		goto c
	}
	goto aN
aM:
	v = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a1 + 1
bZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	*(*int32)(unsafe.Add(a, uint32(b+208+cv<<2))) = v
	goto i
aL:
	u = *(*int32)(unsafe.Add(a, uint32(aU+r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(s))) = u
	goto i
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if c9 == 0 {
		goto n
	}
	da = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if da == 0 {
		goto o
	}
	bF = d + 4
	if bF != 1 {
		d = bF
		e = e + 16
		goto bW
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = h
	db = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if db != 0 {
		goto t
	}
	goto h
	goto h
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dK, b, be, ap, bf, aM, bg, aN, bh, aO, bi, dL, dM, aP, bj int32
	var aQ, bk, aR, bl, aq, dN, dO, dP, dQ, dR, bm, bn, aS, aT, dS, aU int32
	var aV, y, z, dT, dU, dV, dW, bo, bp, h, bq, ar, dX, aW, dY, T int32
	var br, bs, dZ, d0, d1, bt, i, d2, bu, d3, bv, d4, d5, f, aX, bw int32
	var bx, d6, by, d7, bz, d8, d9, q, bA, ea, eb, aY, aZ, bB, bC, bD int32
	var bE, A, r, bF, bG, bH, ec, s, bI, c, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, a0, bR, bS, bT, bU, bV, ed, as, ee, g, bW, bX, ef, eg int32
	var eh, bY, j, ei, bZ, ej, b0, ek, el, e, b1, b2, b3, em, a1, en int32
	var U, b4, b5, eo, ep, eq, b6, k, er, b7, es, b8, et, eu, t, b9 int32
	var ca, ev, ew, a2, a3, cb, cc, cd, ce, u, B, cf, cg, ex, v, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, a4, cr, cs, ct, cu, cv, ey int32
	var ez, eA, cw, cx, l, eB, cy, eC, cz, eD, eE, d, cA, cB, cC, eF int32
	var a5, eG, V, cD, cE, eH, eI, eJ, cF, n, eK, cG, eL, cH, eM, eN int32
	var o, cI, cJ, cK, cL, cM, eO, eP, a6, a7, cN, cO, cP, cQ, cR, C int32
	var W, cS, D, cT, cU, cV, cW, cX, eQ, eR, a8, a9, cY, cZ, c0, c1 int32
	var w, E, c2, c3, eS, x, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, at, dg, dh, di, dj, au, av, aw, ax, ay, az, ba, F, G int32
	var H, I, J, K, dk, dl, X, Y, Z, aa, ab, dm, L, N, O, P int32
	var Q, dn, do, ac, ad, ae, af, aA, aB, aC, aD, dp, dq, ag, ah, ai int32
	var aj, ak, al, dr, ds, am, aE, dt, bb, bc, du, R, S, dv, dw, p int32
	var aF, dx, dy, aG, dz, dA, aH, dB, dC, an, aI, eT, eU, eV, aJ, dD int32
	var dE, aK, dF, dG, aL, dH, dI, dJ, ao int32
	var eW, eX int64
	_, _ = dP, eV
	bd = 0
	dK = m.G0
	b = dK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = m.G1
	eW = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	if l3 == bd {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ap < 0 {
		goto b
	}
	if ap == 0 {
		goto y
	}
	bf = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21106
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_Format(m, dO, aq+104387, b)
	a = m.M
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aK == 0 {
		goto i
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dF {
		goto i
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dG
	if dG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto j
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dH {
		goto j
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dI
	if dI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
j:
	dJ = m.G1
	Fn6406(m, dJ+91051, 1010, dJ+1553)
	a = m.M
	ao = 0
d:
	m.G0 = b + 96
	return ao
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aJ == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dD {
		goto c
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE
	if dE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 91764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 21106
	eT = m.G13
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, aI+104387, b+32)
	a = m.M
	goto b
aj:
	an = z + 2
	goto a
ak:
	an = z + 3
	goto a
al:
	an = l2 + aT
	goto a
e:
	bp = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[318])))
	aW = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[319])))
	dY = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aW, dY)
	a = m.M
	if T == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < br {
		i = T
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = br + 1
	i = T
B:
	d2 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[320])))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bv == 0 {
		goto an
	}
	d4 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = d4
ao:
	if f != 0 {
		goto ap
	}
	aX = 0
	L = aX
	N = aX
	O = i
	P = aX
	Q = 1014
k:
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		ac = L
		ad = N
		ae = P
		af = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ac = L
	ad = N
	ae = P
	af = Q
l:
	if ad == 0 {
		ag = ac
		ah = ae
		ai = af
		goto m
	}
	aA = ac
	aB = ad
	aC = ae
	aD = af
aq:
	dp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dp {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dq
	if dq != 0 {
		ag = aA
		ah = aC
		ai = aD
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ag = aA
	ah = aC
	ai = aD
m:
	if ag == 0 {
		am = ah
		aE = ai
		goto n
	}
	aj = ag
	ak = ah
	al = ai
C:
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dr {
		am = ak
		aE = al
		goto n
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ds
	if ds != 0 {
		am = ak
		aE = al
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	am = ak
	aE = al
n:
	dt = m.G1
	Fn6406(m, dt+91051, aE, dt+1553)
	a = m.M
	bb = 0
	if am == bb {
		p = bb
		goto f
	}
	R = am
	S = bb
o:
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dv {
		p = S
		goto f
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dw
	if dw != 0 {
		p = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	p = S
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aF == 0 {
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dx {
		goto p
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dy
	if dy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
p:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG == 0 {
		goto q
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dz {
		goto q
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dA
	if dA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		ao = p
		goto d
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dB {
		ao = p
		goto d
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dC
	if dC != 0 {
		ao = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = p
	goto d
D:
	bm = 3
	bn = l2 & bm
	if bn == bm {
		aV = l2
		goto ar
	}
	aS = b + 64 + l2<<2
	aT = 0
as:
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dS == 0 {
		goto al
	}
	aU = aT + 1
	if bn^aU != 3 {
		aS = aS + 4
		aT = aU
		goto as
	}
	aV = l2 + aU
ar:
	if uint32(l2) < 3 {
		goto e
	}
	y = b + 64 + aV<<2
	z = aV
at:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if dT == 0 {
		an = z
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dU != 0 {
		goto au
	}
	an = z + 1
	goto a
ag:
	dQ = m.G1
	dR = Fn6510(m, l3, bf, b+80, b+64, l2, ap, dQ+91764)
	a = m.M
	if dR < 0 {
		goto b
	}
	goto D
y:
	if l2 != 3 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bj {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bj + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	goto e
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bi {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bi + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	dL = m.G1
	dM = Fn6510(m, l3, bf, b+80, b+64, l2, ap, dL+91764)
	a = m.M
	if dM < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto D
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bh + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto z
ah:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto A
au:
	dV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if dV == 0 {
		goto aj
	}
	dW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dW == 0 {
		goto ak
	}
	bo = z + 4
	if bo != 3 {
		y = y + 16
		z = bo
		goto at
	}
	goto e
r:
	du = m.G1
	Fn6406(m, du+91051, bc, du+1553)
	a = m.M
	R = c
	S = 0
	goto o
E:
	bc = 1017
	goto r
F:
	dm = 0
	L = dm
	N = dm
	O = e
	P = c
	Q = 1018
	goto k
g:
	if Z == 0 {
		ac = X
		ad = Y
		ae = aa
		af = ab
		goto l
	}
	L = X
	N = Y
	O = Z
	P = aa
	Q = ab
	goto k
h:
	dk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dk {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dl
	if dl != 0 {
		X = F
		Y = G
		Z = H
		aa = J
		ab = K
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	X = F
	Y = G
	Z = H
	aa = J
	ab = K
	goto g
G:
	ba = 0
	F = ba
	G = ba
	H = ba
	I = d
	J = c
	K = 1022
	goto h
s:
	if ax == 0 {
		X = au
		Y = av
		Z = aw
		aa = ay
		ab = az
		goto g
	}
	F = au
	G = av
	H = aw
	I = ax
	J = ay
	K = az
	goto h
t:
	eB = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[321])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cz == 0 {
		goto aB
	}
	eD = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, l, cy)
	a = m.M
	d = eD
aC:
	if d != 0 {
		goto aD
	}
	aj = l
	ak = c
	al = 1021
	goto C
H:
	cx = m.G1
	Fn6406(m, cx+91051, 1014, cx+1553)
	a = m.M
	p = 0
	goto f
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aE
	}
	dZ = m.G17
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bs, d0)
	a = m.M
	if d1 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bt = Fn6409(m, aW)
	a = m.M
	if bt == 0 {
		goto H
	}
	i = bt
	goto B
an:
	d5 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = d5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	d6 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[322])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bz == 0 {
		goto aF
	}
	d8 = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ar, by)
	a = m.M
	q = d8
aG:
	if q != 0 {
		goto aH
	}
	bA = 0
	aA = bA
	aB = f
	aC = bA
	aD = 1014
	goto aq
aF:
	d9 = m.Env.PyObject_GetAttr(m, ar, by)
	a = m.M
	q = d9
	goto aG
aH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eb = m.G22
	if ea == eb {
		goto aI
	}
	A = f
	r = 0
	bF = b + 84
	bG = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	bH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	s = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[324])))
	if s == 0 {
		bR = A
		bS = q
		bT = r
		goto aK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bI + 1
aL:
	c = m.Env.PyObject_Vectorcall(m, A, bF, bG, s)
	a = m.M
	if r == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto J
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto L
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if c != 0 {
		goto aM
	}
	a0 = 0
	bR = a0
	bS = a0
	bT = a0
aK:
	bU = 0
	au = bU
	av = bR
	aw = bS
	ax = bT
	ay = bU
	az = 1014
	goto s
aI:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bB {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bB + 1
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bC + 1
aO:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto M
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	A = aY
	r = aZ
	bF = b + 80
	bG = 2
	goto aJ
aM:
	bV = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[318])))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[319])))
	ee = *(*int32)(unsafe.Add(a, uint32(as)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ed, as, ee)
	a = m.M
	if ar != bq {
		goto aP
	}
	if g == 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		j = g
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
	j = g
N:
	ei = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[325])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if b0 == 0 {
		goto aR
	}
	ek = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	e = ek
aS:
	if e != 0 {
		goto aT
	}
	aj = j
	ak = c
	al = 1017
	goto C
aP:
	if g == 0 {
		goto aU
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		l = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cu + 1
	l = g
	goto t
aQ:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aV
	}
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, bX, eg)
	a = m.M
	if eh == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bY = Fn6409(m, as)
	a = m.M
	if bY == 0 {
		goto E
	}
	j = bY
	goto N
aR:
	el = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	e = el
	goto aS
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	b3 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[318])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[326])))
	en = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, em, a1, en)
	a = m.M
	if U == 0 {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		k = U
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	k = U
P:
	er = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[327])))
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(es)+72))
	if b8 == 0 {
		goto aX
	}
	et = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, k, b7)
	a = m.M
	t = et
aY:
	if t != 0 {
		goto aZ
	}
	L = k
	N = 0
	O = e
	P = c
	Q = 1018
	goto k
aW:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a0
	}
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_GivenExceptionMatches(m, b5, ep)
	a = m.M
	if eq == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	b6 = Fn6409(m, a1)
	a = m.M
	if b6 == 0 {
		goto F
	}
	k = b6
	goto P
aX:
	eu = m.Env.PyObject_GetAttr(m, k, b7)
	a = m.M
	t = eu
	goto aY
aZ:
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
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ew = m.G22
	if ev == ew {
		goto a1
	}
	u = 0
	B = e
	cf = b + 84
	cg = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ex = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[328])))
	if v == 0 {
		cr = u
		cs = B
		ct = t
		goto a3
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
a4:
	ci = m.Env.PyObject_Vectorcall(m, B, cf, cg, v)
	a = m.M
	if u == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto R
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto S
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
S:
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if ci != 0 {
		R = c
		S = ci
		goto o
	}
	a4 = 0
	cr = a4
	cs = a4
	ct = a4
a3:
	au = 0
	av = cr
	aw = cs
	ax = ct
	ay = c
	az = 1017
	goto s
a1:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	u = a3
	B = a2
	cf = b + 80
	cg = 1
	goto a2
aU:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto V
	}
	ey = m.G17
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cv, ez)
	a = m.M
	if eA != 0 {
		goto a7
	}
	bc = 1021
	goto r
V:
	cw = Fn6409(m, as)
	a = m.M
	if cw != 0 {
		l = cw
		goto t
	}
	bc = 1021
	goto r
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aB:
	eE = m.Env.PyObject_GetAttr(m, l, cy)
	a = m.M
	d = eE
	goto aC
aD:
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto W
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cC = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[318])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[326])))
	eG = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eF, a5, eG)
	a = m.M
	if V == 0 {
		goto a8
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cD {
		n = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cD + 1
	n = V
X:
	eK = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[327])))
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if cH == 0 {
		goto a9
	}
	eM = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, n, cG)
	a = m.M
	o = eM
ba:
	cI = 1022
	if o != 0 {
		goto bb
	}
	cJ = 0
	F = n
	G = cJ
	H = cJ
	I = d
	J = c
	K = cI
	goto h
a8:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bc
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cE, eI)
	a = m.M
	if eJ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cF = Fn6409(m, a5)
	a = m.M
	if cF == 0 {
		goto G
	}
	n = cF
	goto X
a9:
	eN = m.Env.PyObject_GetAttr(m, n, cG)
	a = m.M
	o = eN
	goto ba
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto Y
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cM + 1
bd:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eP = m.G22
	if eO == eP {
		goto be
	}
	cR = b + 84
	C = 0
	W = h
	cS = -2147483647
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = Fn6392(m, W, cR, cS)
	a = m.M
	if C == 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto w
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cV {
		goto Z
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cW
	if cW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if D != 0 {
		goto bg
	}
	cX = 0
	F = cX
	G = o
	H = cX
	I = d
	J = c
	K = cI
	goto h
be:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cN {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cN + 1
bh:
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	cR = b + 80
	C = a7
	W = a6
	cS = 2
	goto bf
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G22
	if eQ == eR {
		goto bj
	}
	w = 0
	E = d
	c2 = b + 80 | 4
	c3 = -2147483648
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	eS = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[329])))
	if x == 0 {
		dg = D
		dh = o
		di = w
		dj = E
		goto bl
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c4 + 1
bm:
	c5 = m.Env.PyObject_Vectorcall(m, E, c2, c3, x)
	a = m.M
	if w == 0 {
		goto x
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto x
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto ad
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if c5 != 0 {
		R = c
		S = c5
		goto o
	}
	at = 0
	dg = at
	dh = at
	di = at
	dj = at
bl:
	au = dg
	av = dh
	aw = di
	ax = dj
	ay = c
	az = 1021
	goto s
bj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cY {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cY + 1
bn:
	cZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cZ {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cZ + 1
bo:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto af
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if c1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	w = a9
	E = a8
	c2 = b + 80
	c3 = 1
	goto bk
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, c0, b, c1, ar, as, aL, c2, c3, y, ad, c4, c5, c6, ae, aM int32
	var N, aN, af, aO, c7, aP, aQ, O, c8, ag, c9, da, db, aR, aS, dc int32
	var aT, aU, aV, aW, aX, aY, e, aZ, a0, dd, at, de, P, a1, a2, df int32
	var dg, dh, a3, n, di, a4, dj, a5, dk, dl, g, a6, a7, dm, a8, au int32
	var dn, a9, do, dp, h, ba, bb, bc, av, dq, dr, c, bd, aw, be, bf int32
	var bg, bh, ds, bi, ax, dt, bj, du, dv, d, D, bk, dw, ah, dx, dy int32
	var dz, bl, dA, bm, bn, dB, dC, dD, dE, bo, bp, dF, bq, br, dG, bs int32
	var dH, bt, dI, bu, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, ay, dT int32
	var bv, bw, dU, bx, by, dV, dW, dX, bz, dY, bA, bB, dZ, d0, bC, d1 int32
	var d2, d3, bD, bE, d4, bF, d5, bG, d6, bH, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, k, eh, u, o, v, bI, bJ, ai, aj, az, bK, f int32
	var bL, bM, bN, ak, bO, ei, bP, bQ, w, ej, ek, bR, bS, bT, bU, x int32
	var bV, bW, el, Q, em, en, eo, ep, eq, R, bX, bY, bZ, b0, er, es int32
	var S, al, b1, aA, b2, b3, p, q, r, b4, b5, b6, b7, E, F, b8 int32
	var aB, aC, b9, ca, cb, cc, G, cd, T, ce, z, cf, cg, ch, ci, cj int32
	var ck, s, am, cl, et, eu, ev, A, U, ew, ex, i, ey, ez, eA, j int32
	var cm, cn, eB, eC, eD, co, V, an, cp, eE, eF, aD, aE, cq, cr, cs int32
	var ct, W, cu, aF, cv, X, cw, cx, cy, cz, cA, cB, cC, H, cD, cE int32
	var cF, cG, cH, cI, cJ, aG, cK, I, Y, Z, ao, cL, cM, cN, aH, J int32
	var K, L, cO, cP, B, C, cQ, cR, cS, aa, ab, cT, t, l, cU, cV int32
	var ap, cW, cX, ac int32
	var eG, aq int64
	var eH, eI, cY, aI, eJ, cZ, aJ, eK float64
	_, _, _, _, _, _ = c6, c8, db, dR, ef, ej
	aK = 0
	c0 = m.G0
	b = c0 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	c1 = m.G1
	eG = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eG
	if l3 == aK {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto c
	}
	if ar == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 56652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 104795
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, ag+104387, b+32)
	a = m.M
c:
	aY = m.G1
	Fn6807(m, aY+56608, 176, aY+839)
	a = m.M
	ac = 0
i:
	m.G0 = b + 112
	return ac
b:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cV
	if cV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == 0 {
		ac = l
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cW {
		ac = l
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX
	if cX != 0 {
		ac = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ac = l
	goto i
f:
	cT = m.G1
	Fn6807(m, cT+56608, ab, cT+839)
	a = m.M
	t = aa
	l = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
ab:
	a0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[333])))
	at = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[334])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if P == 0 {
		goto ac
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		n = P
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	n = P
B:
	di = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[335])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a5 == 0 {
		goto ad
	}
	dk = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, n, a4)
	a = m.M
	g = dk
ae:
	if g != 0 {
		goto af
	}
	u = 0
	o = n
	v = 178
d:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto C
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if g == 0 {
		E = u
		F = v
		goto j
	}
	p = u
	q = 0
	r = v
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto D
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if q == 0 {
		E = p
		F = r
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		E = p
		F = r
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		E = p
		F = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = p
	F = r
j:
	b8 = 0
	if E == b8 {
		goto ag
	}
	I = E
	Y = 0
	Z = b8
	ao = F
m:
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	cN = m.G1
	Fn6807(m, cN+56608, ao, cN+839)
	a = m.M
	aH = 0
	if Y == aH {
		B = aH
		C = Z
		goto n
	}
	J = aH
	K = Y
	L = Z
o:
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cO {
		B = J
		C = L
		goto n
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cP
	if cP != 0 {
		B = J
		C = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = J
	C = L
n:
	if C == 0 {
		t = e
		l = B
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cQ {
		t = e
		l = B
		goto b
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cR
	if cR != 0 {
		t = e
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = e
	l = B
	goto b
F:
	dc = *(*int32)(unsafe.Add(a, uint32(af)+152))
	aT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, af, 0)
	a = m.M
	if aT != 0 {
		e = aT
		goto A
	}
	aU = 176
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		aa = aV
		ab = aU
		goto f
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	aa = aX
	ab = aU
	goto f
ah:
	if y == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
p:
	aN = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[331])))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[332])))
	if aO < 1 {
		goto F
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if c7 != 12 {
		goto F
	}
	aP = m.G1
	aQ = aO + -1
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[332]))) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(aP+855252+aQ<<2)+1456))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	c8 = m.Env.PyObject_Init(m, O, af)
	a = m.M
	m.Env.PyObject_GC_Track(m, O)
	a = m.M
	e = O
	goto A
x:
	if l2 != 1 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	N = ae
	goto p
y:
	c2 = m.G1
	c3 = Fn6927(m, l3, l1+l2<<2, b+96, b+84, l2, ar, c2+56652)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c3 < 0 {
		goto ah
	}
	if l2 != 0 {
		N = y
		goto p
	}
	if y != 0 {
		N = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 56652
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad + 104795
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, ad+104387, b+64)
	a = m.M
	goto c
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aL {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aL + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto y
ac:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto G
	}
	df = m.G17
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, a2, dg)
	a = m.M
	if dh != 0 {
		goto ak
	}
	aa = e
	ab = 178
	goto f
G:
	a3 = Fn6810(m, at)
	a = m.M
	if a3 != 0 {
		n = a3
		goto B
	}
	aa = e
	ab = 178
	goto f
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ad:
	dl = m.Env.PyObject_GetAttr(m, n, a4)
	a = m.M
	g = dl
	goto ae
ag:
	cS = m.G1
	Fn6807(m, cS+56608, F, cS+839)
	a = m.M
	t = e
	l = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	z = Fn6806(m, T, cd, ce)
	a = m.M
	if G == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto I
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if z != 0 {
		goto al
	}
	aa = e
	ab = 178
	goto f
am:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b9 + 1
an:
	ca = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ca {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ca + 1
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cb {
		goto K
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	if cc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	G = aC
	cd = b + 96
	T = aB
	ce = 2
	goto H
e:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bN = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[338])))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[339])))
	if bO < 1 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ei != 36 {
		goto M
	}
	bP = m.G1
	bQ = bO + -1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[339]))) = bQ
	w = *(*int32)(unsafe.Add(a, uint32(bP+855252+bQ<<2)+1492))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(w))) = aq
	ej = m.Env.PyObject_Init(m, w, ak)
	a = m.M
	m.Env.PyObject_GC_Track(m, w)
	a = m.M
	x = w
ap:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = f
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bW + 1
ar:
	el = m.G2
	Q = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[340])))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[341])))
	eo = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[342])))
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[343])))
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[344])))
	R = Fn6937(m, em, el+3744, en, x, eo, ep, eq)
	a = m.M
	if R == 0 {
		S = x
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bX {
		goto N
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G22
	if er == es {
		goto am
	}
	G = 0
	cd = b + 100
	T = g
	ce = -2147483647
	goto H
P:
	if 1073741823 < az {
		f = aj
		goto e
	}
	bK = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		f = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aj
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = c
	az = ai
	goto P
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto Q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	dm = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[336])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if a9 == 0 {
		goto as
	}
	do = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, au, a8)
	a = m.M
	h = do
at:
	ba = 184
	if h != 0 {
		goto au
	}
	bb = 0
	p = bb
	q = bb
	r = ba
	goto g
as:
	dp = m.Env.PyObject_GetAttr(m, au, a8)
	a = m.M
	h = dp
	goto at
au:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
av:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	c = m.Env.PyObject_VectorcallMethod(m, dr, b+96, int32(-2147483647), av)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto t
	}
	aw = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		bf = aw
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto t
	}
	bf = be
aw:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	bh = 0
	if c == bh {
		p = bh
		q = av
		r = ba
		goto g
	}
	ds = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[345])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bj == 0 {
		goto ax
	}
	du = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ax, bi)
	a = m.M
	d = du
ay:
	D = 184
	if d != 0 {
		goto az
	}
	u = 0
	o = c
	v = D
	goto d
ax:
	dv = m.Env.PyObject_GetAttr(m, ax, bi)
	a = m.M
	d = dv
	goto ay
az:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G23
	if bk != dw {
		goto aA
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dx = m.G23
	if ah != dx {
		goto aB
	}
	eH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dy = m.Env.PyFloat_FromDouble(m, base.F64_sub(eH, eI))
	a = m.M
	k = dy
a:
	if k == 0 {
		u = d
		o = c
		v = D
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = k
	az = eh
	goto P
aA:
	dS = m.G24
	if bk != dS {
		goto aC
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = m.G24
	if ay != dT {
		goto aD
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bv) {
		goto aE
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bw) {
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = dU * (1 - bw&3)
	if bx != 0 {
		goto aF
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by <= 1073741823 {
		goto aG
	}
	f = c
	goto e
aB:
	dz = m.G24
	if ah != dz {
		goto aH
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bl) {
		goto aI
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = dA * (1 - bl&3)
	if bm != 0 {
		goto aJ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn <= 1073741823 {
		goto aK
	}
	f = c
	goto e
aH:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if dD&1 == 0 {
		goto u
	}
	dE = m.G23
	bo = *(*int32)(unsafe.Add(a, uint32(dE)+48))
	if bo == 0 {
		goto u
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto u
	}
	dF = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dF
	goto a
v:
	eJ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dC = m.Env.PyFloat_FromDouble(m, base.F64_sub(eJ, aI))
	a = m.M
	k = dC
	goto a
aJ:
	aI = base.F64_convert_i32_s(bm)
	goto v
aI:
	cY = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(cY, float64(-1)) != 0 {
		aI = cY
		goto v
	}
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		aI = float64(-1)
		goto v
	}
	u = d
	o = c
	v = D
	goto d
aK:
	ai = bn + 1
	goto s
u:
	bq = *(*int32)(unsafe.Add(a, uint32(ah)+48))
	if bq == 0 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if br == 0 {
		goto k
	}
	dG = m.G34
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if dG != bs {
		k = bs
		goto a
	}
	dH = m.G34
	bt = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < bt {
		goto k
	}
	dI = m.G34
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = bu
	if bu != 0 {
		goto k
	}
	dJ = m.G34
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	dK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, dO+104640, b)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aC:
	eg = m.Env.PyNumber_Subtract(m, c, d)
	a = m.M
	k = eg
	goto a
w:
	bD = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if bD == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if bE == 0 {
		goto l
	}
	d4 = m.G34
	bF = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if d4 != bF {
		k = bF
		goto a
	}
	d5 = m.G34
	bG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bG {
		goto l
	}
	d6 = m.G34
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = bH
	if bH != 0 {
		goto l
	}
	d7 = m.G34
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d9
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	ed = m.G13
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+104640, b+16)
	a = m.M
	u = d
	o = c
	v = D
	goto d
aD:
	d0 = m.G23
	if ay != d0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto aL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = base.F64_convert_i32_s(d1 * (1 - bC&3))
S:
	eK = *(*float64)(unsafe.Add(a, uint32(d)+8))
	d3 = m.Env.PyFloat_FromDouble(m, base.F64_sub(aJ, eK))
	a = m.M
	k = d3
	goto a
R:
	dY = m.G24
	bA = *(*int32)(unsafe.Add(a, uint32(dY)+48))
	if bA == 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bB == 0 {
		goto w
	}
	dZ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	k = dZ
	goto a
aE:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dX&1 == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto aM
	}
	f = c
	goto e
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dW = m.Env.PyLong_FromSsize_t(m, dV*(1-bv&3)-bx)
	a = m.M
	k = dW
	goto a
aG:
	ai = by + 1
	goto s
aM:
	ai = bz + 1
	goto s
aL:
	cZ = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cZ, float64(-1)) != 0 {
		aJ = cZ
		goto S
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 != 0 {
		u = d
		o = c
		v = D
		goto d
	}
	aJ = float64(-1)
	goto S
r:
	al = 180
	b1 = m.G1
	Fn6807(m, b1+27682, al, b1+839)
	a = m.M
	aA = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b2 {
		p = aA
		q = f
		r = al
		goto g
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b3
	if b3 != 0 {
		p = aA
		q = f
		r = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	p = aA
	q = f
	r = al
	goto g
M:
	ek = *(*int32)(unsafe.Add(a, uint32(ak)+152))
	bR = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ak, 0)
	a = m.M
	if bR != 0 {
		x = bR
		goto ap
	}
	bS = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		S = bS
		goto r
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	S = bU
	goto r
al:
	s = m.Env.PySet_New(m, z)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if s == 0 {
		goto aN
	}
	if 1073741823 < am {
		goto T
	}
	cl = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	et = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if et == 0 {
		goto aO
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[346])))
	A = m.Env.PyUnicode_Join(m, ev, s)
	a = m.M
	if A != 0 {
		goto aP
	}
	H = 188
h:
	cD = m.G1
	Fn6807(m, cD+56608, H, cD+839)
	a = m.M
	J = 0
	K = s
	L = A
	goto o
aQ:
	aG = 190
	if 1073741823 < an {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	cK = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cK
	if cK != 0 {
		I = i
		Y = s
		Z = A
		ao = aG
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	I = i
	Y = s
	Z = A
	ao = aG
	goto m
aN:
	if 1073741823 < am {
		goto U
	}
	cI = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	cJ = m.G1
	Fn6807(m, cJ+56608, 177, cJ+839)
	a = m.M
	t = e
	l = 0
	goto b
aO:
	cE = 0
	cF = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < cG {
		J = cF
		K = s
		L = cE
		goto o
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG + 1
	J = cH
	K = s
	L = cE
	goto o
aP:
	U = 189
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[347])))
	i = Fn6800(m, ex)
	a = m.M
	if i == 0 {
		H = U
		goto h
	}
	ey = m.G5
	if A != ey {
		j = A
		goto aR
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[348])))
	j = eA
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
aS:
	cn = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	eD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	co = *(*int32)(unsafe.Add(a, uint32(j)+16))
	V = Fn6946(m, b+96, 3, eD+121, co<<25>>31+int32(uint32(co)>>2)&7)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if V == 0 {
		goto aQ
	}
	if 1073741823 < an {
		goto V
	}
	cp = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	eE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eF = m.G22
	if eE == eF {
		goto aT
	}
	W = i
	cu = b + 92
	aF = 0
	cv = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	X = Fn6806(m, W, cu, cv)
	a = m.M
	Fn6783(m, aF)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if X == 0 {
		H = U
		goto h
	}
	cA = 0
	Fn6842(m, X, cA, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cB {
		H = U
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cC
	if cC != 0 {
		H = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = U
	goto h
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cq + 1
aV:
	cr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cr {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cr + 1
aW:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	W = aD
	cu = b + 88
	aF = aE
	cv = 2
	goto aU
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, C, D, u, v, E, w, F, x, av, aw, G, g, H int32
	var y, I, ax, J, ay, K, z, az, h, aA, aB, aC, i, L, N, j int32
	var O, A, B, P, k, Q, R, aD, S, aE, T, l, n, aF, U, c int32
	var aG, V, aH, d, aI, W, X, Y, aJ, aK, aL, o, Z, aa, p, ab int32
	var ac, ad, aM, ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, ak, al, am int32
	var an, e, q, ao, ap, r, aq, ar, s, as, at, f int32
	var aR, aS int64
	_, _, _ = aC, aI, aL
	t = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 77019
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 4536
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto s
	}
	X = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto u
	}
	Y = d + 21106
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+104387, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ad = m.G1
	Fn8287(m, ad+73027, 1207, ad+1665)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
l:
	af = 0
	if af <= ae {
		goto w
	}
	am = 1208
x:
	an = m.G1
	Fn8287(m, an+73027, am, an+1665)
	a = m.M
	e = af
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = e
	goto b
y:
	aM = m.Env.PyObject_SetAttr(m, c, U, n)
	a = m.M
	ae = aM
	goto l
h:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[353])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto y
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, n)
	a = m.M
	ae = aH
	goto l
i:
	switch l2 + -1 {
	case 0:
		A = t
		goto n
	case 1:
		goto z
	default:
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	x = 0
	av = m.G1
	aw = Fn8405(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+77019, x)
	a = m.M
	if aw < x {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G != 0 {
		y = G
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	y = g
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		z = I
		goto C
	}
	ax = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < J {
		goto D
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 1
D:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	z = K
C:
	if l2 != 0 {
		l = z
		n = y
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		l = z
		n = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+104387, b+32)
	a = m.M
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if A != 0 {
		R = A
		goto H
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	R = k
H:
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto J
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
J:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	l = T
	n = R
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	goto n
q:
	W = d + 5039
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 104795
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[354])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ah == 0 {
		goto L
	}
	aP = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, l)
	a = m.M
	ai = aP
M:
	if 0 <= ai {
		goto N
	}
	am = 1209
	goto x
L:
	aQ = m.Env.PyObject_SetAttr(m, c, ag, l)
	a = m.M
	ai = aQ
	goto M
N:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto m
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto m
}
func Fn9111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21106
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104387, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn8910(m, dA+48049, 643, dA+1306)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21106
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104387, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[357])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[358])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G22
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn8906(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn9038(m, l3, bj, b+56, aI, b+72, l2, Z, dI+48407, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn9038(m, l3, bj, b+56, aF, b+72, l2, Z, dD+48407, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G26
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[357])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[359])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G22
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn8906(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn8913(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn8910(m, dr+48049, D, dr+1306)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 646
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 646
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn9096(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G19
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G26
	aq = 651
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn9096(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn8910(m, ar+48049, 651, ar+1306)
	a = m.M
	Fn9066(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[357])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[360])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[361])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 653
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn8913(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G19
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 653
	goto a
Y:
	cU = Fn8913(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 653
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G22
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn8906(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn8945(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21106
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104387, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn8910(m, dA+48331, 667, dA+1306)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21106
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104387, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[357])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[362])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G22
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn8906(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn9038(m, l3, bj, b+56, aI, b+72, l2, Z, dI+48407, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn9038(m, l3, bj, b+56, aF, b+72, l2, Z, dD+48407, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G26
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[357])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[363])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G22
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn8906(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn8913(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn8910(m, dr+48331, D, dr+1306)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 670
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 670
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn9096(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G19
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G26
	aq = 675
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn9096(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn8910(m, ar+48331, 675, ar+1306)
	a = m.M
	Fn9066(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[357])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[360])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[364])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 677
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn8913(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G19
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 677
	goto a
Y:
	cU = Fn8913(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 677
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G22
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn8906(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn8945(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
func Fn9119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dB, b, bi, dC, Z, bj, aD, bk, aE, bl, aF, dD, dE, aG, bm, aH int32
	var bn, aa, dF, dG, dH, aI, dI, dJ, bo, aJ, aK, bp, dK, bq, br, aL int32
	var E, F, dL, dM, dN, dO, bs, bt, aM, o, dP, aN, w, dQ, bu, aO int32
	var bv, aP, bw, dR, ab, e, f, bx, by, dS, aQ, dT, N, bz, bA, dU int32
	var dV, dW, aR, p, dX, dY, G, H, bB, bC, aS, aT, bD, bE, q, x int32
	var ac, ad, bF, I, bG, bH, bI, bJ, bK, ae, bL, bM, bN, bO, bP, bQ int32
	var af, bR, bS, bT, ag, bU, bV, aU, O, dZ, y, r, d0, bW, d1, d2 int32
	var d3, d4, d5, aV, bX, aW, bY, d6, bZ, aX, b0, d7, d8, aY, d9, ah int32
	var b1, ai, b2, b3, b4, aj, b5, b6, b7, b8, b9, ca, P, ea, aZ, z int32
	var eb, cb, a0, cc, ak, cd, ce, cf, cg, a1, ch, ci, cj, a2, ck, cl int32
	var a3, cm, ec, a4, i, j, cn, co, ed, a5, ee, Q, cp, cq, ef, eg int32
	var eh, a6, s, ei, ej, J, K, cr, cs, a7, a8, ct, cu, t, A, al int32
	var am, cv, L, cw, cx, cy, cz, cA, an, cB, cC, cD, cE, cF, cG, ao int32
	var cH, cI, k, ap, cJ, cK, cL, cM, ek, aq, B, u, el, cN, em, en int32
	var eo, ep, eq, a9, cO, ba, cP, er, cQ, bb, cR, es, et, bc, ar, eu int32
	var bd, ev, R, cS, cT, ew, ex, ey, cU, l, ez, cV, eA, cW, eB, eC int32
	var n, S, cX, cY, eD, eE, T, U, cZ, c0, be, bf, c1, c2, v, C int32
	var as, at, bg, V, c3, c4, c5, c6, W, bh, c7, c8, c, d, c9, au int32
	var da, db, dc, dd, de, df, dg, dh, di, h, D, av, dj, dk, aw, dl int32
	var dm, ax, dn, do, dp, dq, dr, g, ay, ds, dt, az, du, dv, X, aA int32
	var eF, eG, eH, aB, dw, dx, aC, dy, dz, dA, Y int32
	var eI int64
	_, _ = dH, eH
	dB = m.G0
	b = dB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bi = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dC
	eI = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eI
	if l3 == 0 {
		goto O
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto g
	}
	if Z == 0 {
		goto O
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto P
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 21106
	dF = m.G13
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, aa+104387, b)
	a = m.M
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dy {
		goto n
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dz
	if dz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dA = m.G1
	Fn8910(m, dA+48287, 689, dA+1306)
	a = m.M
	Y = 0
i:
	m.G0 = b + 96
	return Y
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dw {
		goto h
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dx
	if dx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 21106
	eF = m.G13
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, aA+104387, b+32)
	a = m.M
	goto g
ae:
	X = E + 2
	goto f
af:
	X = E + 3
	goto f
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aM = b + 60
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aN = dP
ag:
	w = *(*int32)(unsafe.Add(a, uint32(aN)))
	if w == 0 {
		goto ah
	}
	dQ = m.G5
	if w != dQ {
		goto ai
	}
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bu != 0 {
		aN = bu
		goto ag
	}
	aO = 0
	ab = aO
	e = aO
	f = aO
aj:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bx
	by = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[357])))
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[365])))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aQ, dT)
	a = m.M
	if N == bx {
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	p = N
am:
	dX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dY = m.G22
	if dX == dY {
		goto an
	}
	q = 0
	x = p
	ac = aM
	ad = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	bF = 0
	I = Fn8906(m, x, ac, ad, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if q == bF {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	if I == 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ab
	if ae == 0 {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if e == 0 {
		g = I
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		g = I
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		g = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = I
b:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		Y = g
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		Y = g
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		Y = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	Y = g
	goto i
R:
	bo = (2 - l2) & 3
	if bo == 0 {
		aL = l2
		goto ap
	}
	aJ = l2
	aK = b + 72 + l2<<2
	bp = bo
aq:
	dK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dK == 0 {
		X = aJ
		goto f
	}
	bq = aJ + 1
	br = bp + -1
	if br != 0 {
		aJ = bq
		aK = aK + 4
		bp = br
		goto aq
	}
	aL = bq
ap:
	if uint32(l2+1) < 3 {
		goto j
	}
	E = aL
	F = b + 72 + aL<<2
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(F)))
	if dL == 0 {
		X = E
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dM != 0 {
		goto as
	}
	X = E + 1
	goto f
ab:
	aI = 0
	dI = m.G1
	dJ = Fn9038(m, l3, bj, b+56, aI, b+72, l2, Z, dI+48407, aI)
	a = m.M
	if dJ < aI {
		goto g
	}
	goto R
O:
	if l2 != 2 {
		goto ad
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bm {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bm + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bn + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	goto j
P:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = 0
	dD = m.G1
	dE = Fn9038(m, l3, bj, b+56, aF, b+72, l2, Z, dD+48407, aF)
	a = m.M
	if dE < aF {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto R
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bk {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bk + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto P
as:
	dN = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if dN == 0 {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if dO == 0 {
		goto af
	}
	bs = E + 4
	if bs != 2 {
		E = bs
		F = F + 16
		goto ar
	}
	goto j
ai:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bw + 1
ay:
	dR = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	ab = w
	e = dR
	f = aP
	goto aj
d:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == bT {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	O = *(*int32)(unsafe.Add(a, uint32(o)+88))
	dZ = m.G26
	if O == aU {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if y != r {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = 0
	ai = O
aA:
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ab
	if aj == 0 {
		goto v
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b5 {
		goto v
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b6
	if b6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aZ = ea
aB:
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if z == 0 {
		goto aC
	}
	eb = m.G5
	if z != eb {
		goto aD
	}
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if cb != 0 {
		aZ = cb
		goto aB
	}
	a0 = 0
	a4 = a0
	i = a0
	j = a0
aE:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[357])))
	a5 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[366])))
	ee = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ed, a5, ee)
	a = m.M
	if Q == cn {
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	s = Q
aH:
	ei = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ej = m.G22
	if ei == ej {
		goto aI
	}
	t = 0
	A = s
	al = -2147483647
	am = aM
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cv = 0
	L = Fn8906(m, A, am, al, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == cv {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cw {
		goto z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cx
	if cx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	if L == 0 {
		goto aJ
	}
	cA = *(*int32)(unsafe.Add(a, uint32(P)+92))
	an = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = a4
	if an == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
A:
	if j == 0 {
		goto B
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if i == 0 {
		g = L
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cF {
		g = L
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		g = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = L
	goto b
ak:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aK
	}
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bA, dV)
	a = m.M
	if dW == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	aR = Fn8913(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	if aR == 0 {
		goto d
	}
	p = aR
	goto am
an:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bC + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	aS = 2
	aT = b + 56
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		q = G
		x = H
		ac = aT
		ad = aS
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = G
	x = H
	ac = aT
	ad = aS
	goto o
ao:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
c:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto C
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dj {
		goto C
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dk
	if dk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	dr = m.G1
	Fn8910(m, dr+48287, D, dr+1306)
	a = m.M
	g = 0
	goto b
T:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	h = dh
	D = di
	goto c
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cl + 1
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
aO:
	ec = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	a4 = z
	i = ec
	j = a3
	goto aE
k:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ab
	if ak == 0 {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ce
	if ce != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto H
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cg
	if cg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	a1 = 0
	ch = 694
	if e == a1 {
		h = a1
		D = ch
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		h = a1
		D = ch
		goto c
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	a2 = 0
	ck = 694
	if cj == a2 {
		dg = e
		dh = a2
		di = ck
		goto T
	}
	h = a2
	D = ck
	goto c
az:
	d0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(d0)+84))
	if bW&67108864 == 0 {
		goto aP
	}
	d1 = Fn9096(m, y, r)
	a = m.M
	aY = d1
U:
	if aY == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	ah = d9
V:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = b1
	if ah == b1 {
		goto u
	}
	ai = ah
	goto aA
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+84))
	if -1 < d3 {
		goto l
	}
	if -1 < bW {
		goto l
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if d4&1073741824 == 0 {
		goto l
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if d5&64 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aV == 0 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bX < 1 {
		goto k
	}
	aW = aV + 16
	bY = bX
aR:
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if d6 == r {
		ah = O
		goto V
	}
	bZ = bY + -1
	if bZ == 0 {
		goto k
	}
	aW = aW + 4
	bY = bZ
	goto aR
l:
	d8 = m.Env.PyErr_GivenExceptionMatches(m, y, r)
	a = m.M
	aY = d8
	goto U
aQ:
	aX = y
aS:
	if aX == 0 {
		goto aT
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b0 != r {
		aX = b0
		goto aS
	}
	ah = O
	goto V
aT:
	d7 = m.G19
	aY = base.B2i32(r == d7)
	goto U
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap == k {
		goto I
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto I
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
I:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(P)+88))
	ek = m.G26
	aq = 699
	if cM == cL {
		c = k
		d = aq
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ek)))
	if B == u {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(el)+84))
	if cN&67108864 == 0 {
		goto aU
	}
	em = Fn9096(m, B, u)
	a = m.M
	bc = em
W:
	if bc == 0 {
		c = k
		d = aq
		goto a
	}
J:
	ar = m.G1
	Fn8910(m, ar+48287, 699, ar+1306)
	a = m.M
	Fn9066(m, P, b+92, b+88, b+84)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[357])))
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[360])))
	ev = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eu, bd, ev)
	a = m.M
	if R == 0 {
		goto aV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		l = R
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cS + 1
	l = R
X:
	ez = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[367])))
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cW == 0 {
		goto aW
	}
	eB = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, l, cV)
	a = m.M
	n = eB
aX:
	S = 701
	if n != 0 {
		goto aY
	}
	c = l
	d = S
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+92))
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	if au == 0 {
		goto K
	}
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < da {
		goto K
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = db
	if db != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if i == 0 {
		h = c
		D = d
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		h = c
		D = d
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		h = c
		D = d
		goto c
	}
	dg = i
	dh = c
	di = d
	goto T
aF:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aZ
	}
	ef = m.G17
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, cq, eg)
	a = m.M
	if eh == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	a6 = Fn8913(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	if a6 == 0 {
		goto e
	}
	s = a6
	goto aH
aI:
	J = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a0:
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	a7 = 2
	a8 = b + 56
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		t = J
		A = K
		al = a7
		am = a8
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	t = J
	A = K
	al = a7
	am = a8
	goto y
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao == 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cI
	if cI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
aU:
	en = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+84))
	if -1 < eo {
		goto m
	}
	if -1 < cN {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if ep&1073741824 == 0 {
		goto m
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if eq&64 == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if a9 == 0 {
		goto a2
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if cO < 1 {
		c = k
		d = aq
		goto a
	}
	ba = a9 + 16
	cP = cO
a3:
	er = *(*int32)(unsafe.Add(a, uint32(ba)))
	if er == u {
		goto J
	}
	cQ = cP + -1
	if cQ == 0 {
		c = k
		d = aq
		goto a
	}
	ba = ba + 4
	cP = cQ
	goto a3
m:
	et = m.Env.PyErr_GivenExceptionMatches(m, B, u)
	a = m.M
	bc = et
	goto W
a2:
	bb = B
a4:
	if bb == 0 {
		goto a5
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cR != u {
		bb = cR
		goto a4
	}
	goto J
a5:
	es = m.G19
	bc = base.B2i32(u == es)
	goto W
aV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	ew = m.G17
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, cT, ex)
	a = m.M
	if ey != 0 {
		goto a6
	}
	c = k
	d = 701
	goto a
Y:
	cU = Fn8913(m, bd)
	a = m.M
	if cU != 0 {
		l = cU
		goto X
	}
	c = k
	d = 701
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aW:
	eC = m.Env.PyObject_GetAttr(m, l, cV)
	a = m.M
	n = eC
	goto aX
aY:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eE = m.G22
	if eD == eE {
		goto a7
	}
	v = 0
	C = n
	as = -2147483648
	at = aM
M:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	V = Fn8906(m, C, at, as, bg)
	a = m.M
	if v == bg {
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	W = 0
	if V == W {
		c = W
		d = S
		goto a
	}
	bh = 0
	Fn8945(m, V, bh, bh, bh)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c7 {
		c = W
		d = S
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c8
	if c8 != 0 {
		c = W
		d = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	c = W
	d = S
	goto a
a7:
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cZ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ + 1
a8:
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c0 + 1
a9:
	be = 1
	bf = b + 56
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		v = U
		C = T
		as = be
		at = bf
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = U
	C = T
	as = be
	at = bf
	goto M
}
