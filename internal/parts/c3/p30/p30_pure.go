//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p29"
	"unsafe"
)

func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, b, a5, du, V, a6, as, a7, at, a8, dv, dw, au, a9, av, ba int32
	var W, dx, dy, dz, dA, dB, bb, aw, ax, bc, dC, bd, be, ay, z, A int32
	var dD, dE, dF, dG, bf, h, c, bg, dH, bh, dI, bi, dJ, dK, p, bj int32
	var bk, bl, dL, bm, dM, bn, dN, dO, d, bo, dP, X, dQ, dR, dS, bp int32
	var dT, bq, br, dU, dV, dW, dX, bs, bt, dY, bu, bv, dZ, bw, d0, bx int32
	var d1, by, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, az, ec, bz, ed int32
	var bA, bB, bC, ee, bD, bE, ef, eg, bF, eh, bG, bH, ei, ej, bI, ek int32
	var bJ, bK, bL, el, em, bM, bN, en, bO, eo, bP, ep, bQ, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, i, Y, eA, Z, aa, aA, bR, B, bS int32
	var bT, e, bU, aB, bV, bW, D, bX, eB, eC, f, bY, bZ, b0, b1, eD int32
	var b2, b3, eE, eF, eG, eH, b4, eI, b5, aC, b6, aD, eJ, b7, aE, b8 int32
	var E, eK, aF, b9, ca, cb, cc, aG, eL, cd, aH, ce, F, eM, cf, cg int32
	var ch, ci, eN, aI, cj, eO, eP, ck, j, k, cl, eQ, cm, eR, cn, eS int32
	var eT, g, co, cp, eU, aJ, eV, G, cq, cr, eW, eX, eY, cs, l, eZ int32
	var ct, e0, cu, e1, e2, n, cv, cw, cx, e3, e4, aK, aL, cy, cz, cA int32
	var cB, H, C, cC, cD, I, cE, cF, cG, cH, e5, e6, ab, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, e7, cQ, e8, cR, e9, fa, cS, cT, cU, cV, fb int32
	var fc, fd, fe, ff, aM, aN, fg, fh, fi, fj, fk, aO, aP, q, r, s int32
	var cW, aQ, aR, cX, ac, ad, cY, cZ, c0, c1, aS, ae, aT, aU, aV, aW int32
	var aX, aY, aZ, c2, c3, af, ag, ah, ai, aj, ak, al, c4, c5, J, K int32
	var L, t, N, am, c6, c7, c8, a0, O, P, Q, R, S, c9, da, u int32
	var v, w, x, db, dc, dd, de, a1, a2, df, o, y, dg, dh, an, di int32
	var dj, ao, dk, dl, T, ap, fl, fm, fn, aq, dm, dn, ar, do, dp, dq int32
	var U int32
	var fo int64
	var fp, fq, dr, a3, fr, ds, a4, fs, ft float64
	_, _, _, _, _, _ = dz, ea, ey, ff, fk, fn
	dt = m.G0
	b = dt - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	a5 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	fo = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fo
	if l3 == 0 {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto E
	}
	a6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto F
	case 2:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W + 18628
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, W+88888, b+64)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ar == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dq = m.G1
	Fn2054(m, dq+43096, 132, dq+1208)
	a = m.M
	U = 0
g:
	m.G0 = b + 144
	return U
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aq == 0 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap + 43508
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap + 18628
	fl = m.G13
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, ap+88888, b+96)
	a = m.M
	goto e
al:
	T = z + 2
	goto c
am:
	T = z + 3
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
an:
	dH = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[2])))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bi == 0 {
		goto ao
	}
	dJ = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, h, bh)
	a = m.M
	p = dJ
ap:
	if p != 0 {
		goto aq
	}
	a1 = 139
	a2 = c
G:
	df = m.G1
	Fn2054(m, df+43096, a1, df+1208)
	a = m.M
	o = 0
	y = a2
i:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		U = o
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		U = o
		goto g
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dl
	if dl != 0 {
		U = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = o
	goto g
I:
	bb = (2 - l2) & 3
	if bb == 0 {
		ay = l2
		goto ar
	}
	aw = l2
	ax = b + 120 + l2<<2
	bc = bb
as:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dC == 0 {
		T = aw
		goto c
	}
	bd = aw + 1
	be = bc + -1
	if be != 0 {
		aw = bd
		ax = ax + 4
		bc = be
		goto as
	}
	ay = bd
ar:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ay
	A = b + 120 + ay<<2
at:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if dD == 0 {
		T = z
		goto c
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dE != 0 {
		goto au
	}
	T = z + 1
	goto c
ai:
	dA = m.G1
	dB = Fn2100(m, l3, a6, b+128, b+120, l2, V, dA+43508)
	a = m.M
	if dB < 0 {
		goto e
	}
	goto I
E:
	if l2 != 2 {
		goto ak
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	goto h
F:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a8 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	dv = m.G1
	dw = Fn2100(m, l3, a6, b+128, b+120, l2, V, dv+43508)
	a = m.M
	if dw < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto I
aj:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a7 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	goto F
au:
	dF = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dF == 0 {
		goto al
	}
	dG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dG == 0 {
		goto am
	}
	bf = z + 4
	if bf != 2 {
		z = bf
		A = A + 16
		goto at
	}
	goto h
ao:
	dK = m.Env.PyObject_GetAttr(m, h, bh)
	a = m.M
	p = dK
	goto ap
aq:
	bj = m.Env.PyObject_Size(m, p)
	a = m.M
	if bj != -1 {
		goto az
	}
	ac = p
	ad = 139
o:
	cY = ac
	cZ = c
	c0 = ad
	c1 = 0
aA:
	aS = 0
	ae = cY
	aT = cZ
	aU = 0
	aV = aS
	aW = aS
	aX = aS
	aY = c0
	aZ = c1
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c2 {
		goto J
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
J:
	if aZ == 0 {
		J = aT
		K = aU
		L = aV
		t = aW
		N = aX
		am = aY
		goto p
	}
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		J = af
		K = ag
		L = ah
		t = ai
		N = aj
		am = ak
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		J = af
		K = ag
		L = ah
		t = ai
		N = aj
		am = ak
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	J = af
	K = ag
	L = ah
	t = ai
	N = aj
	am = ak
p:
	if t == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	c8 = m.G1
	Fn2054(m, c8+43096, am, c8+1208)
	a = m.M
	a0 = 0
	if K == a0 {
		u = a0
		v = J
		w = L
		x = N
		goto r
	}
	O = a0
	P = J
	Q = K
	R = L
	S = N
K:
	c9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c9 {
		u = O
		v = P
		w = R
		x = S
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = da
	if da != 0 {
		u = O
		v = P
		w = R
		x = S
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	u = O
	v = P
	w = R
	x = S
r:
	if x == 0 {
		goto s
	}
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < db {
		goto s
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dc
	if dc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if w == 0 {
		o = u
		y = v
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		o = u
		y = v
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		o = u
		y = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = u
	y = v
	goto i
az:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if bj < 1 {
		e = c
		goto M
	}
	dL = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[2])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bn == 0 {
		goto aD
	}
	dN = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	d = dN
aE:
	if d != 0 {
		goto aF
	}
	a1 = 140
	a2 = c
	goto G
M:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bU + 1
aG:
	aB = m.Env.PyObject_Size(m, e)
	a = m.M
	if aB == -1 {
		goto N
	}
	bV = 2
	if bV < aB {
		goto aH
	}
	bW = bV
aI:
	D = m.Env.PyLong_FromSsize_t(m, bW+-2)
	a = m.M
	if D == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	bX = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	f = m.Env.PyObject_VectorcallMethod(m, eC, b+128, int32(-2147483645), int32(0))
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto O
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	if f != 0 {
		goto aJ
	}
	a1 = 144
	a2 = e
	goto G
aD:
	dO = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	d = dO
	goto aE
aF:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dP = m.G27
	if bo != dP {
		goto aK
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G27
	if X != dQ {
		goto aL
	}
	fp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(fp, fq))
	a = m.M
	i = dR
a:
	if i == 0 {
		goto t
	}
	Y = i
u:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = Y
	aA = eA
aM:
	if 1073741823 < aA {
		B = aa
		goto d
	}
	bR = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		B = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = aa
d:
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
	e = B
	goto M
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = d
	aA = Z
	goto aM
t:
	ac = d
	ad = 140
	goto o
aK:
	eb = m.G26
	if bo != eb {
		goto aN
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ec = m.G26
	if az != ec {
		goto aO
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bz) {
		goto aP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = ed * (1 - bz&3)
	if bA != 0 {
		goto aQ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB < 1073741824 {
		bL = bB
		goto R
	}
	Y = c
	goto u
aL:
	dS = m.G26
	if X != dS {
		goto aR
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bp) {
		goto aS
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = dT * (1 - bp&3)
	if bq != 0 {
		goto aT
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br <= 1073741823 {
		goto aU
	}
	B = d
	goto d
aR:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if dW&1 == 0 {
		goto w
	}
	dX = m.G27
	bs = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	if bs == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt == 0 {
		goto w
	}
	dY = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = dY
	goto a
x:
	fr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dV = m.Env.PyFloat_FromDouble(m, base.F64_add(a3, fr))
	a = m.M
	i = dV
	goto a
aT:
	a3 = base.F64_convert_i32_s(bq)
	goto x
aS:
	dr = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(dr, float64(-1)) != 0 {
		a3 = dr
		goto x
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		a3 = float64(-1)
		goto x
	}
	goto t
aU:
	Z = br + 1
	goto v
w:
	bu = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if bu == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 0 {
		goto j
	}
	dZ = m.G43
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if dZ != bw {
		i = bw
		goto a
	}
	d0 = m.G43
	bx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < bx {
		goto j
	}
	d1 = m.G43
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = by
	if by != 0 {
		goto j
	}
	d2 = m.G43
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d4
	d7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	d8 = m.G13
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, d7+89279, b+32)
	a = m.M
	ac = d
	ad = 140
	goto o
aN:
	ez = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	i = ez
	goto a
y:
	bM = *(*int32)(unsafe.Add(a, uint32(az)+48))
	if bM == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN == 0 {
		goto k
	}
	en = m.G43
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if en != bO {
		i = bO
		goto a
	}
	eo = m.G43
	bP = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < bP {
		goto k
	}
	ep = m.G43
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	if bQ != 0 {
		goto k
	}
	eq = m.G43
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	ew = m.G13
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+89279, b+48)
	a = m.M
	ac = d
	ad = 140
	goto o
z:
	fs = *(*float64)(unsafe.Add(a, uint32(c)+8))
	em = m.Env.PyFloat_FromDouble(m, base.F64_add(a4, fs))
	a = m.M
	i = em
	goto a
aV:
	a4 = base.F64_convert_i32_s(bJ)
	goto z
aW:
	ds = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(ds, float64(-1)) != 0 {
		a4 = ds
		goto z
	}
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el != 0 {
		goto t
	}
	a4 = float64(-1)
	goto z
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
	Y = c
	goto u
aO:
	ej = m.G27
	if az != ej {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bI) {
		goto aW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bJ = ek * (1 - bI&3)
	if bJ != 0 {
		goto aV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bK {
		Y = c
		goto u
	}
	bL = bK
	goto R
S:
	eh = m.G26
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+48))
	if bG == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH == 0 {
		goto y
	}
	ei = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = ei
	goto a
aP:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if eg&1 == 0 {
		goto S
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if bF <= 1073741823 {
		goto aX
	}
	B = d
	goto d
aQ:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bC) {
		goto S
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = ee * (1 - bC&3)
	if bD != 0 {
		goto aY
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto aZ
	}
	B = d
	goto d
aY:
	ef = m.Env.PyLong_FromSsize_t(m, bD+bA)
	a = m.M
	i = ef
	goto a
aZ:
	Z = bE + 1
	goto v
aX:
	Z = bF + 1
	goto v
N:
	cY = e
	cZ = e
	c0 = 144
	c1 = 0
	goto aA
aH:
	bW = aB
	goto aI
aJ:
	eD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[5])))
	if f == b2 {
		goto T
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G26
	if b3 != eE {
		goto a0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eF&-6 != 10 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = base.B2i32(eG != 1)
U:
	if aC == 0 {
		goto T
	}
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+56))
	if aD == 0 {
		goto V
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if eJ == 0 {
		goto V
	}
	b7 = 146
	aE = 0
	b8 = m.G5
	E = m.Env.PySlice_New(m, b8, f, b8)
	a = m.M
	if E == aE {
		aM = b7
		aN = aE
		goto A
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aF = m.T0[eK].(func(*base.Module, int32, int32) int32)(m, e, E)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cb = 0
	if aF == cb {
		q = cb
		r = b7
		s = aE
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+56))
	if aG == 0 {
		goto X
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if eL == 0 {
		goto X
	}
	cd = 146
	aH = 0
	ce = m.G5
	F = m.Env.PySlice_New(m, f, ce, ce)
	a = m.M
	if F == aH {
		aQ = aH
		aR = cd
		goto B
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto Y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	if cf == 0 {
		aQ = aH
		aR = cd
		goto B
	}
	j = cf
	k = aF
a2:
	cl = m.Env.PyObject_Size(m, k)
	a = m.M
	if cl != -1 {
		goto a3
	}
	q = j
	r = 152
	s = k
b:
	cW = m.G1
	Fn2054(m, cW+43096, r, cW+1208)
	a = m.M
	O = 0
	P = e
	Q = f
	R = q
	S = s
	goto K
B:
	cX = 0
	af = e
	ag = f
	ah = cX
	ai = aQ
	aj = cX
	ak = aR
	al = aF
	goto aC
Z:
	q = j
	r = 153
	s = k
	goto b
C:
	ae = g
	aT = e
	aU = f
	aV = j
	aW = aO
	aX = k
	aY = aP
	aZ = g
	goto aB
aa:
	aO = 0
	aP = 153
	goto C
X:
	fg = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fg
	fh = m.G1
	fi = m.G13
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, fh+52105, b+16)
	a = m.M
	aQ = 0
	aR = 146
	goto B
A:
	q = 0
	r = aM
	s = aN
	goto b
V:
	fb = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = m.G1
	fd = m.G13
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+52105, b)
	a = m.M
	aM = 146
	aN = 0
	goto A
T:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
a4:
	eN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[6])))
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cj {
		ck = aI
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cj + 1
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[6])))
	ck = eP
a5:
	j = ck
	k = e
	goto a2
a0:
	eH = m.G27
	if b3 == eH {
		ft = *(*float64)(unsafe.Add(a, uint32(f)+8))
		aC = base.F64_ne(ft, float64(-1))
		goto U
	}
	b4 = 0
	eI = m.Env.PyObject_RichCompare(m, f, b2, int32(3))
	a = m.M
	b5 = Fn2111(m, eI)
	a = m.M
	if b4 <= b5 {
		aC = b5
		goto U
	}
	aM = 145
	aN = b4
	goto A
a3:
	if cl < 1 {
		goto l
	}
	eQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[7])))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cn == 0 {
		goto a6
	}
	eS = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, h, cm)
	a = m.M
	g = eS
a7:
	if g == 0 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = co + 1
a8:
	cp = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[9])))
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, eU, aJ, eV)
	a = m.M
	if G == 0 {
		goto a9
	}
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		l = G
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cq + 1
	l = G
ab:
	eZ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[10])))
	e0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cu == 0 {
		goto ba
	}
	e1 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, l, ct)
	a = m.M
	n = e1
bb:
	cv = 153
	if n == 0 {
		aO = l
		aP = cv
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G28
	if e3 == e4 {
		goto bc
	}
	H = n
	C = 0
	cC = b + 132
	cD = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	I = Fn2059(m, H, cC, cD)
	a = m.M
	if C == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto ad
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cH
	if cH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	if I != 0 {
		goto be
	}
	aO = 0
	aP = cv
	goto C
l:
	e7 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[2])))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e8)+76))
	if cR == 0 {
		goto bf
	}
	e9 = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, h, cQ, j)
	a = m.M
	cS = e9
bg:
	if 0 <= cS {
		goto bh
	}
	q = j
	r = 156
	s = k
	goto b
a6:
	eT = m.Env.PyObject_GetAttr(m, h, cm)
	a = m.M
	g = eT
	goto a7
a9:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bi
	}
	eW = m.G15
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_GivenExceptionMatches(m, cr, eX)
	a = m.M
	if eY == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cs = Fn2056(m, aJ)
	a = m.M
	if cs == 0 {
		goto aa
	}
	l = cs
	goto ab
ba:
	e2 = m.Env.PyObject_GetAttr(m, l, ct)
	a = m.M
	n = e2
	goto bb
bc:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cz {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cz + 1
bk:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	H = aK
	C = aL
	cC = b + 128
	cD = 2
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, e6, b+128, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
af:
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cK {
		goto ag
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cL
	if cL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cM {
		goto ah
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cN
	if cN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if ab == 0 {
		goto Z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto l
bf:
	fa = m.Env.PyObject_SetAttr(m, h, cQ, j)
	a = m.M
	cS = fa
	goto bg
bh:
	cT = 157
	cU = m.Env.PyObject_Size(m, e)
	a = m.M
	if cU == -1 {
		q = j
		r = cT
		s = k
		goto b
	}
	cV = m.Env.PyLong_FromSsize_t(m, cU)
	a = m.M
	if cV == 0 {
		q = j
		r = cT
		s = k
		goto b
	}
	O = cV
	P = e
	Q = f
	R = j
	S = k
	goto K
}
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, mG, b, mH, mI, mJ, ev, mK, ew, ex, ey, mL, cJ, mM, aS, ez int32
	var eA, mN, mO, mP, cK, cL, eB, aT, mQ, mR, eC, eD, eE, eF, cM, mS int32
	var mT, mU, mV, au, eG, eH, eI, eJ, mW, mX, mY, eK, mZ, eL, eM, eN int32
	var eO, eP, m0, cN, m1, aU, eQ, eR, m2, m3, m4, eS, C, m5, m6, bX int32
	var cO, eT, eU, eV, eW, aV, eX, eY, eZ, e0, m7, bY, e1, e2, cP, e3 int32
	var e4, D, m8, m9, na, nb, e5, e6, e7, e8, e9, cQ, nc, nd, ne, nf int32
	var av, bZ, b0, fa, fb, fc, ng, cR, nh, aW, fd, fe, ni, nj, nk, ff int32
	var cS, fg, aX, fh, fi, fj, fk, cT, fl, nl, nm, nn, no, aw, b1, b2 int32
	var fm, fn, fo, np, cU, nq, aY, fp, fq, nr, ns, nt, fr, cV, U, fs int32
	var nu, cW, nv, aZ, ft, fu, nw, nx, ny, fv, cX, a0, nz, nA, b3, cY int32
	var fw, fx, fy, fz, ax, a1, fA, fB, c, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, V, nB, cZ, af, nC, fK, c0, fL, c1, fM, nD, c2, E, F, fN int32
	var nE, c3, nF, a2, fO, fP, nG, nH, nI, c4, ag, nJ, fQ, nK, fR, nL int32
	var nM, d, a3, fS, fT, nN, a4, nO, nP, c5, nQ, nR, nS, nT, G, nU int32
	var nV, nW, nX, nY, c6, fU, fV, fW, fX, nZ, a5, n0, n1, c7, n2, n3 int32
	var n4, n5, H, n6, n7, n8, n9, oa, c8, fY, fZ, c9, a6, f0, f1, f2 int32
	var f3, ob, da, oc, a7, f4, f5, od, oe, of, f6, db, a8, og, oh, f7 int32
	var f8, f9, ga, u, oi, dc, ah, oj, gb, dd, gc, de, gd, ok, W, s int32
	var v, ge, gf, ol, df, om, a9, gg, gh, on, oo, op, gi, dg, gj, ai int32
	var gk, oq, dh, or, ba, gl, gm, os, ot, ou, gn, ay, gp, ov, ow, bb int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, aj int32
	var gF, gG, di, gH, gI, X, dj, gJ, az, gK, aA, gL, I, g, gM, ox int32
	var dk, oy, bc, gN, gO, oz, oA, oB, dl, j, oC, oD, oE, oF, gP, oG int32
	var gQ, dm, gR, dn, do, gS, gT, dp, gU, oH, bd, gV, dq, dr, gW, oI int32
	var gX, ds, aB, oJ, oK, oL, b4, dt, gY, du, gZ, oM, g0, dv, g1, oN int32
	var g2, be, dw, oO, b5, g3, g4, g5, oP, oQ, b6, g6, g7, g8, g9, ha int32
	var hb, dx, b7, hc, hd, he, hf, b8, hg, hh, hi, hj, hk, hl, hm, hn int32
	var oR, ho, hp, hq, hr, hs, oS, dy, oT, bf, ht, hu, oU, oV, oW, hv int32
	var ak, dz, b9, hw, hx, hy, hz, oX, dA, oY, bg, hA, hB, oZ, o0, o1 int32
	var hC, al, hD, hE, hF, hG, hH, hI, hJ, hK, hL, o2, dB, o3, bh, hM int32
	var hN, o4, o5, o6, hO, dC, hP, bi, hQ, o7, dD, o8, bj, hR, hS, o9 int32
	var pa, pb, hT, bk, hU, pc, pd, bl, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, pe, dE, pf, bm, h5, h6, pg, ph, pi, dF, J, pj, pk, pl int32
	var pm, h7, h8, h9, ia, ib, ic, id, pn, dG, po, bn, ie, ig, pp, pq int32
	var pr, dH, bo, ih, ii, ij, ik, il, ps, im, in, io, ip, iq, pt, dI int32
	var pu, bp, ir, is, pv, pw, px, it, dJ, iu, py, dK, pz, bq, iv, iw int32
	var pA, pB, pC, ix, dL, br, pD, pE, iy, iz, iA, iB, iC, pF, dM, pG int32
	var bs, iD, iE, pH, pI, pJ, iF, dN, bt, pK, pL, iG, iH, iI, iJ, iK int32
	var pM, pN, aC, iL, pO, pP, bu, iM, pQ, pR, bv, iN, iO, iP, iQ, iR int32
	var iS, bw, iT, pS, dO, pT, bx, iU, iV, pU, pV, pW, iW, aD, iX, pX int32
	var pY, by, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, am, pZ, dP, an int32
	var p0, i8, dQ, i9, dR, ja, p1, K, aE, L, jb, p2, p3, ca, jc, jd int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, p4, cb, dS, p5, p6, bz, jn int32
	var jo, Y, dT, jp, aF, jq, aG, jr, N, h, js, p7, dU, p8, bA, jt int32
	var ju, p9, qa, qb, jv, k, qc, qd, qe, qf, jw, qg, jx, dV, jy, dW int32
	var dX, jz, jA, dY, jB, qh, bB, jC, dZ, d0, jD, qi, jE, d1, aH, qj int32
	var qk, ql, cc, d2, jF, d3, jG, qm, jH, d4, jI, qn, jJ, bC, d5, qo int32
	var cd, jK, jL, qp, qq, ce, jM, jN, jO, jP, jQ, jR, cf, jS, t, jT int32
	var qr, jU, qs, jV, qt, qu, Z, jW, qv, cg, qw, qx, qy, jX, O, jY int32
	var jZ, qz, ch, qA, qB, qC, j0, aa, j1, qD, qE, j2, qF, qG, j3, j4 int32
	var j5, j6, j7, ci, j8, j9, ka, kb, kc, qH, d6, qI, bD, kd, ke, qJ int32
	var qK, qL, kf, w, qM, kg, qN, kh, qO, qP, aI, bE, qQ, qR, d7, d8 int32
	var ki, kj, kk, kl, aJ, bF, km, kn, bG, ko, kp, kq, kr, ks, kt, bH int32
	var qS, ku, kv, kw, kx, qT, qU, ky, bI, kz, kA, kB, kC, kD, kE, kF int32
	var cj, kG, kH, kI, kJ, ck, kK, kL, bJ, bK, kM, d9, kN, ab, bL, ac int32
	var bM, bN, cl, kO, kP, kQ, kR, kS, P, ea, qV, kT, kU, eb, kV, bO int32
	var kW, ec, kX, bP, bQ, kY, kZ, k0, k1, cm, k2, k3, k4, k5, k6, k7 int32
	var aK, cn, co, qW, qX, cp, k8, k9, la, lb, lc, ld, ed, aL, aM, le int32
	var cq, lf, lg, lh, li, bR, lj, lk, ll, lm, ln, bS, e, f, n, o int32
	var p, cr, lo, lp, lq, lr, q, r, x, ls, cs, lt, lu, lv, lw, lx int32
	var ct, ly, lz, ad, ee, lA, aN, lB, aO, lC, i, Q, lD, qY, ef, qZ int32
	var bT, lE, lF, q0, q1, q2, lG, l, q3, q4, q5, q6, lH, q7, lI, eg int32
	var lJ, eh, ei, lK, lL, ej, lM, q8, bU, lN, ek, el, lO, q9, lP, em int32
	var aP, ra, rb, rc, cu, en, lQ, eo, lR, rd, lS, ep, lT, re, lU, bV int32
	var eq, rf, cv, lV, lW, rg, rh, cw, lX, lY, lZ, l5, l6, l7, cx, l8 int32
	var l9, ma, ri, rj, cy, mb, mc, md, me, mf, aQ, cz, cA, rk, rl, cB int32
	var mg, mh, mi, mj, mk, ml, er, ae, mm, cC, mn, mo, mp, mq, mr, ms int32
	var bW, ao, aR, mt, y, z, A, cD, mu, mv, R, S, T, cE, mw, mx int32
	var cF, es, my, et, cG, mz, mA, mB, eu, ap, aq, ar, as, mC, mD, cH int32
	var at, cI, mE, mF int32
	_, _, _, _, _ = oQ, qq, qX, rh, rl
	B = 0
	mG = m.G0
	b = mG - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	mH = m.G5
	mI = m.G12
	mJ = m.G11
	ev = base.B2i32(l3 == mJ) | (base.B2i32(l3 == mI) | base.B2i32(l3 == mH))
	if ev != 1 {
		goto cB
	}
	mK = m.G11
	ex = base.B2i32(l3 == mK)
cC:
	if ex == 0 {
		goto aM
	}
	ey = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[12])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[13])))
	mM = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cJ, mM)
	a = m.M
	if aS == 0 {
		goto cD
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = aS
cF:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[14])))
	eC = m.Env.PyObject_HasAttrWithError(m, aT, mR)
	a = m.M
	if eC == -1 {
		goto aN
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eD {
		goto aO
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eE
	if eE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF
	if eC != 0 {
		goto aM
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mT
	mU = m.G38
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	au = Fn3901(m, mV, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	Fn3881(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	if au != 0 {
		goto cG
	}
	cF = b
	es = eF
	my = 930
	et = 0
cH:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+52))
	if cG == 0 {
		goto F
	}
	mz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mz {
		goto F
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mA
	if mA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	mB = m.G1
	Fn3895(m, mB+26379, my, mB+820)
	a = m.M
	eu = 0
	if et == eu {
		cH = cF
		at = es
		cI = eu
		goto G
	}
	ap = cF
	aq = es
	ar = eu
	as = et
x:
	mC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mC {
		cH = ap
		at = aq
		cI = ar
		goto G
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mD
	if mD != 0 {
		cH = ap
		at = aq
		cI = ar
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	cH = ap
	at = aq
	cI = ar
G:
	if at == 0 {
		goto H
	}
	mE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mE {
		goto H
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mF
	if mF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	m.G0 = cH + 64
	return cI
c:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cE == 0 {
		goto I
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mw {
		goto I
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mx
	if mx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
I:
	cF = b
	es = R
	my = T
	et = S
	goto cH
b:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cD == 0 {
		goto J
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mu {
		goto J
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mv
	if mv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
J:
	R = y
	S = A
	T = z
	goto c
aM:
	mW = m.G5
	mX = m.G12
	mY = m.G11
	eK = base.B2i32(l4 == mY) | (base.B2i32(l4 == mX) | base.B2i32(l4 == mW))
	if eK != 1 {
		goto cI
	}
	mZ = m.G11
	eN = base.B2i32(l4 == mZ)
cJ:
	if eN == 0 {
		goto aP
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	eP = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[12])))
	cN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[16])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, m0, cN, m1)
	a = m.M
	if aU == eO {
		goto cK
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		C = aU
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eQ + 1
	C = aU
aQ:
	m5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m6 = m.G28
	if m5 == m6 {
		goto cL
	}
	aV = C
	eX = 0
	eY = b + 36
	eZ = -2147483648
cM:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX
	m7 = Fn3901(m, aV, eY, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m7
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bY == e0 {
		goto K
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
K:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	e3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e3 {
		goto aR
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e4
	if e4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aR:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D != 0 {
		goto cN
	}
	R = 0
	S = cP
	T = 932
	goto c
cG:
	eG = 0
	Fn3994(m, au, eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto aS
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aS:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eJ
	R = eJ
	S = eG
	T = 930
	goto c
aN:
	y = B
	z = 929
	A = 0
	goto b
cB:
	ew = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ew < 0 {
		goto aN
	}
	ex = ew
	goto cC
cD:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aT
	}
	mN = m.G15
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, eA, mO)
	a = m.M
	if mP != 0 {
		goto cO
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	R = cK
	S = cK
	T = 929
	goto c
aT:
	cL = Fn3919(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	if cL != 0 {
		aT = cL
		goto cF
	}
	eB = 0
	R = eB
	S = eB
	T = 929
	goto c
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cI:
	eL = 0
	eM = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if eL <= eM {
		eN = eM
		goto cJ
	}
	y = 0
	z = 931
	A = eL
	goto b
aU:
	mt = 0
	y = mt
	z = 932
	A = mt
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	R = 0
	S = ao
	T = aR
	goto c
aP:
	fo = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[12])))
	cU = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[17])))
	nq = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, np, cU, nq)
	a = m.M
	if aY == 0 {
		goto cP
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fp + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	U = aY
cR:
	fs = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[12])))
	cW = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[18])))
	nv = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, nu, cW, nv)
	a = m.M
	if aZ == 0 {
		goto cS
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ft + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	a0 = aZ
cU:
	nz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nA = m.G28
	if nz == nA {
		goto cV
	}
	ax = 0
	a1 = U
	fA = b + 36
	fB = -2147483646
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	c = Fn3901(m, a1, fA, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if ax == 0 {
		goto L
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fC {
		goto L
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fD
	if fD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	fE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fE {
		goto aV
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fF
	if fF != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aV:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fJ
	if c == fJ {
		bW = fG
		goto h
	}
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cZ = nB
cX:
	af = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if af == 0 {
		goto cY
	}
	nC = m.G5
	if af != nC {
		goto cZ
	}
cY:
	fK = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fK != 0 {
		cZ = fK
		goto cX
	}
	c0 = 0
	c2 = c0
	E = c0
	F = c0
c0:
	fN = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[12])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[19])))
	nF = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, nE, c3, nF)
	a = m.M
	if a2 == 0 {
		goto c1
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fO {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	ag = a2
c3:
	nJ = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[20])))
	nK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if fR == 0 {
		goto c4
	}
	nL = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, ag, fQ)
	a = m.M
	d = nL
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	a3 = 947
	if d == 0 {
		bS = a3
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fS {
		goto aX
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT
	if fT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nN = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[21])))
	nO = m.G5
	if a4 != nO {
		goto c6
	}
	nP = m.G5
	if d != nP {
		goto y
	}
M:
	hm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hm {
		goto aY
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hn
	if hn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
d:
	if ev == 0 {
		goto c7
	}
	oR = m.G11
	hq = base.B2i32(l3 == oR)
c8:
	if hq == 0 {
		goto z
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	hs = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[12])))
	dy = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[22])))
	oT = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, oS, dy, oT)
	a = m.M
	if bf == 0 {
		goto da
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ht {
		ak = bf
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ht + 1
	ak = bf
aZ:
	dz = 0
	b9 = 957
	hw = Fn4037(m, l1, ak)
	a = m.M
	if hw < dz {
		n = dz
		o = ak
		p = b9
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hx {
		goto a0
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hy
	if hy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a0:
	if hw != 0 {
		goto db
	}
	hz = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[12])))
	dA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[23])))
	oY = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oX, dA, oY)
	a = m.M
	if bg == 0 {
		goto dc
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hA {
		al = bg
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hA + 1
	al = bg
a1:
	hD = Fn4037(m, l1, al)
	a = m.M
	if hD < 0 {
		e = al
		f = b9
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a2:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hG {
		goto a3
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hH
	if hH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if hD != 0 {
		goto a4
	}
z:
	h4 = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[12])))
	dE = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[24])))
	pf = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, pe, dE, pf)
	a = m.M
	if bm == 0 {
		goto dd
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h5 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	J = bm
df:
	pj = m.G11
	if J == pj {
		goto a5
	}
	pk = m.G12
	if J == pk {
		goto a5
	}
	pl = m.G5
	if J != pl {
		goto dg
	}
a5:
	pm = m.G11
	h9 = base.B2i32(J == pm)
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a6:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ic
	if h9 == ic {
		goto j
	}
	id = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[12])))
	dG = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[23])))
	po = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, pn, dG, po)
	a = m.M
	if bn == 0 {
		goto di
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ie {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ie + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	bo = bn
dk:
	ih = 0
	ii = Fn4037(m, l1, bo)
	a = m.M
	if ii < ih {
		ll = ih
		goto a7
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
a8:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = il
	if ii == il {
		goto j
	}
	if eK == 0 {
		goto dl
	}
	ps = m.G11
	io = base.B2i32(l4 == ps)
dm:
	if io == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
do:
	iq = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[12])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[25])))
	pu = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pt, dI, pu)
	a = m.M
	if bp == 0 {
		goto dp
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ir {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ir + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bw = bp
dr:
	iT = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[26])))
	pT = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pS, dO, pT)
	a = m.M
	if bx == 0 {
		goto ds
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iU {
		aD = bx
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iU + 1
	aD = bx
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	iX = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	by = m.Env.PyObject_VectorcallMethod(m, pY, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto ba
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < i0 {
		goto bb
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = i1
	if i1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bb:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i3 {
		goto bc
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i4
	if i4 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bc:
	if by != 0 {
		goto dt
	}
	e = i2
	f = 961
a:
	n = 0
	o = e
	p = f
e:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cr == 0 {
		q = n
		r = o
		x = p
		goto f
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lo {
		q = n
		r = o
		x = p
		goto f
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lp
	if lp != 0 {
		q = n
		r = o
		x = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	q = n
	r = o
	x = p
f:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ls
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cs == ls {
		goto N
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lt {
		goto N
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lu
	if lu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
N:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	if r == lv {
		goto O
	}
	lw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lw {
		goto O
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lx
	if lx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ct == 0 {
		goto P
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ly {
		goto P
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lz
	if lz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
P:
	ad = *(*int32)(unsafe.Add(a, uint32(V)+88))
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	if ad != 0 {
		goto du
	}
	lA = 0
	i = lA
	Q = lA
Q:
	lD = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[12])))
	ef = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[29])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qY, ef, qZ)
	a = m.M
	if bT == 0 {
		goto dv
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lE {
		l = bT
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = lE + 1
	l = bT
bd:
	if i == l {
		cv = 1
		goto R
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+84))
	if -1 < q4 {
		goto S
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if q5&64 == 0 {
		goto S
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lH = *(*int32)(unsafe.Add(a, uint32(q6)+84))
	if -1 < lH {
		goto be
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if q7&64 == 0 {
		goto be
	}
	lI = 1
	if i == l {
		bU = lI
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eg == 0 {
		goto dw
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if 1 <= lJ {
		goto dx
	}
	lN = 0
dy:
	cv = lN
R:
	lV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lV {
		goto bf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lW
	if lW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bf:
	if ad == 0 {
		goto bg
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if rg == Q {
		goto bg
	}
	rh = m.Env.PyException_SetTraceback(m, ad, Q)
	a = m.M
bg:
	cw = *(*int32)(unsafe.Add(a, uint32(V)+88))
	*(*int32)(unsafe.Add(a, uint32(V)+88)) = ad
	if cw == 0 {
		goto T
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lX {
		goto T
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lY
	if lY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
T:
	if i == 0 {
		goto U
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lZ {
		goto U
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = l5
	if l5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	if Q == 0 {
		goto V
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l6 {
		goto V
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l7
	if l7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
V:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	if cv == cx {
		ae = x
		goto A
	}
	l8 = m.G1
	Fn3895(m, l8+26379, x, l8+820)
	a = m.M
	Fn3896(m, V, b+56, b+60, b+52)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l9 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l9 + 1
dz:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ma
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	cy = m.Env.PyObject_VectorcallMethod(m, rj, b+8, int32(-2147483647), ma)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mb {
		goto bh
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mc
	if mc != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	if cy != 0 {
		goto dA
	}
	ae = 977
A:
	mm = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = c2
	if cC == 0 {
		goto W
	}
	mn = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mn {
		goto W
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mo
	if mo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	if E == 0 {
		goto X
	}
	mp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mp {
		goto X
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mq
	if mq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
X:
	if F == 0 {
		y = q
		z = ae
		A = c
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mr {
		y = q
		z = ae
		A = c
		goto b
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ms
	if ms != 0 {
		y = q
		z = ae
		A = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = q
	z = ae
	A = c
	goto b
cK:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dB
	}
	m2 = m.G15
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, eR, m3)
	a = m.M
	if m4 == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dB:
	eS = Fn3919(m, cN)
	a = m.M
	if eS == 0 {
		goto aU
	}
	C = eS
	goto aQ
cL:
	bX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bX
	cO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eT {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eT + 1
dC:
	eU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eU {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eU + 1
dD:
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eV {
		goto bi
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eW
	if eW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bi:
	aV = cO
	eX = bX
	eY = b + 32
	eZ = 1
	goto cM
cN:
	m8 = m.G11
	if D == m8 {
		goto bj
	}
	m9 = m.G12
	if D == m9 {
		goto bj
	}
	na = m.G5
	if D != na {
		goto dE
	}
bj:
	nb = m.G11
	e7 = base.B2i32(D == nb)
dF:
	e8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e8 {
		goto bk
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e9
	if e9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bk:
	if e7 != 0 {
		goto dG
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nd
	ne = m.G38
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	av = Fn3901(m, nf, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	Fn3881(m, cQ)
	a = m.M
	bZ = 933
	if av != 0 {
		goto dH
	}
	R = 0
	S = cQ
	T = bZ
	goto c
dE:
	e5 = 0
	e6 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if e5 <= e6 {
		e7 = e6
		goto dF
	}
	y = 0
	z = 932
	A = e5
	goto b
dG:
	fc = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[12])))
	cR = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[23])))
	nh = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, ng, cR, nh)
	a = m.M
	if aW == 0 {
		goto dI
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fd + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	aX = aW
dK:
	fh = 0
	fi = Fn4045(m, l1, aX)
	a = m.M
	if fh <= fi {
		goto dL
	}
	y = 0
	z = 934
	A = fh
	goto b
dH:
	b0 = 0
	Fn3994(m, av, b0)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fa {
		ao = b0
		aR = bZ
		goto g
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fb
	if fb != 0 {
		ao = b0
		aR = bZ
		goto g
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ao = b0
	aR = bZ
	goto g
dI:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto bl
	}
	ni = m.G15
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, fe, nj)
	a = m.M
	if nk != 0 {
		goto dM
	}
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	fg = ff
dN:
	R = 0
	S = fg
	T = 934
	goto c
bl:
	cS = Fn3919(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	if cS != 0 {
		aX = cS
		goto dK
	}
	fg = cP
	goto dN
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
dL:
	fj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fj {
		goto bm
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fk
	if fk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	if fi == cT {
		goto aP
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fl
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nm
	nn = m.G38
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	aw = Fn3901(m, no, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	Fn3881(m, fl)
	a = m.M
	b1 = 935
	if aw == 0 {
		R = 0
		S = cT
		T = b1
		goto c
	}
	b2 = 0
	Fn3994(m, aw, b2)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fm {
		ao = b2
		aR = b1
		goto g
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fn
	if fn != 0 {
		ao = b2
		aR = b1
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ao = b2
	aR = b1
	goto g
h:
	y = bW
	z = 936
	A = 0
	goto b
cP:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bn
	}
	nr = m.G15
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_GivenExceptionMatches(m, fq, ns)
	a = m.M
	if nt != 0 {
		goto dO
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fr
	bW = fr
	goto h
bn:
	cV = Fn3919(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	if cV == 0 {
		bW = B
		goto h
	}
	U = cV
	goto cR
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
cS:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto bo
	}
	nw = m.G15
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_GivenExceptionMatches(m, fu, nx)
	a = m.M
	if ny != 0 {
		goto dP
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	bW = fv
	goto h
bo:
	cX = Fn3919(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	if cX == 0 {
		bW = B
		goto h
	}
	a0 = cX
	goto cU
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
cV:
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fw {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fw + 1
dQ:
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto bp
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	ax = cY
	a1 = b3
	fA = b + 32
	fB = 3
	goto cW
cZ:
	fL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fL {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fL + 1
dS:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fM {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fM + 1
dT:
	nD = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	c2 = af
	E = c1
	F = nD
	goto c0
bq:
	lr = 0
	q = lr
	r = lr
	x = lq
	goto f
br:
	lq = 947
	goto bq
c1:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto dU
	}
	nG = m.G15
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, fP, nH)
	a = m.M
	if nI == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	c4 = Fn3919(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	if c4 == 0 {
		goto br
	}
	ag = c4
	goto c3
c4:
	nM = m.Env.PyObject_GetAttr(m, ag, fQ)
	a = m.M
	d = nM
	goto c5
i:
	e = 0
	f = bS
	goto a
bs:
	if fX == 0 {
		goto M
	}
	nZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[33])))
	n0 = m.G5
	if a5 != n0 {
		goto dV
	}
	n1 = m.G5
	if d != n1 {
		goto B
	}
	a6 = 0
C:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto bt
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bt:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	if a6 == f2 {
		goto d
	}
	f3 = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[12])))
	da = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[13])))
	oc = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, ob, da, oc)
	a = m.M
	if a7 == 0 {
		goto dW
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = f4 + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	a8 = a7
dY:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[34])))
	f7 = m.Env.PyObject_HasAttrWithError(m, a8, oh)
	a = m.M
	if f7 == -1 {
		goto bu
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f8 {
		goto bv
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f9
	if f9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bv:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ga
	if f7 == ga {
		goto d
	}
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oi = *(*int32)(unsafe.Add(a, uint32(u)+92))
	dc = oi
dZ:
	ah = *(*int32)(unsafe.Add(a, uint32(dc)))
	if ah == 0 {
		goto d0
	}
	oj = m.G5
	if ah != oj {
		goto d1
	}
d0:
	gb = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	if gb != 0 {
		dc = gb
		goto dZ
	}
	dd = 0
	W = dd
	s = dd
	v = dd
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ge + 1
d3:
	gf = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[12])))
	df = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[35])))
	om = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, ol, df, om)
	a = m.M
	if a9 == 0 {
		goto d4
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gg {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gg + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ai = a9
d6:
	gk = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[12])))
	dh = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[34])))
	or = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, oq, dh, or)
	a = m.M
	if ba == 0 {
		goto d7
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gl {
		ay = ba
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gl + 1
	ay = ba
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	gp = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bb = m.Env.PyObject_VectorcallMethod(m, ow, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto bx
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gs {
		goto by
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gt
	if gt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gu {
		goto bz
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gv
	if gv != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bz:
	if bb != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
D:
	X = *(*int32)(unsafe.Add(a, uint32(u)+88))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dj
	if X != 0 {
		goto d9
	}
	gJ = 0
	I = gJ
	g = gJ
Y:
	gM = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[12])))
	dk = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[29])))
	oy = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dk, oy)
	a = m.M
	if bc == 0 {
		goto ea
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		j = bc
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN + 1
	j = bc
bA:
	if g == j {
		b5 = 1
		goto Z
	}
	oC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+84))
	if -1 < oD {
		goto aa
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if oE&64 == 0 {
		goto aa
	}
	oF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oF)+84))
	if -1 < gP {
		goto bB
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if oG&64 == 0 {
		goto bB
	}
	gQ = 1
	if g == j {
		bd = gQ
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dm == 0 {
		goto eb
	}
	gR = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if 1 <= gR {
		goto ec
	}
	gV = 0
ed:
	b5 = gV
Z:
	g3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g3 {
		goto bC
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g4
	if g4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bC:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g5
	if X == g5 {
		goto bD
	}
	oP = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if oP == I {
		goto bD
	}
	oQ = m.Env.PyException_SetTraceback(m, X, I)
	a = m.M
bD:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = X
	if b6 == 0 {
		goto ab
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g6 {
		goto ab
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = g7
	if g7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ab:
	if g == 0 {
		goto ac
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g8 {
		goto ac
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g9
	if g9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if I == 0 {
		goto ad
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	if b5 != 0 {
		goto ee
	}
	Fn3897(m, u, s, W, v)
	a = m.M
	e = dx
	f = 950
	goto a
y:
	G = m.Env.PyObject_RichCompare(m, d, a4, int32(3))
	a = m.M
	if G == 0 {
		bS = a3
		goto i
	}
	nU = m.G11
	if G == nU {
		goto bE
	}
	nV = m.G12
	if G == nV {
		goto bE
	}
	nW = m.G5
	if G != nW {
		goto ef
	}
bE:
	nX = m.G11
	c6 = base.B2i32(G == nX)
eg:
	fU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fU {
		goto bF
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fV
	if fV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bF:
	fW = 0
	if c6 < fW {
		e = fW
		f = a3
		goto a
	}
	fX = c6
	goto bs
c6:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nQ = m.G27
	if c5 == nQ {
		goto y
	}
	nR = m.G26
	if c5 != nR {
		goto eh
	}
	if d == a4 {
		goto M
	}
	goto y
eh:
	nS = m.G10
	if c5 != nS {
		goto y
	}
	if d == a4 {
		goto M
	}
	nT = m.Env.PyUnicode_Equal(m, d, a4)
	a = m.M
	fX = base.B2i32(nT == 0)
	goto bs
ef:
	nY = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	c6 = nY
	goto eg
B:
	H = m.Env.PyObject_RichCompare(m, d, a5, int32(3))
	a = m.M
	if H == 0 {
		bS = a3
		goto i
	}
	n6 = m.G11
	if H == n6 {
		goto bG
	}
	n7 = m.G12
	if H == n7 {
		goto bG
	}
	n8 = m.G5
	if H != n8 {
		goto ei
	}
bG:
	n9 = m.G11
	c8 = base.B2i32(H == n9)
ej:
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fY {
		goto bH
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fZ
	if fZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bH:
	c9 = 0
	if c8 < c9 {
		n = c9
		o = c9
		p = a3
		goto e
	}
	a6 = c8
	goto C
dV:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n2 = m.G27
	if c7 == n2 {
		goto B
	}
	n3 = m.G26
	if c7 != n3 {
		goto ek
	}
	if d != a5 {
		goto B
	}
	a6 = 0
	goto C
ek:
	n4 = m.G10
	if c7 != n4 {
		goto B
	}
	if d == a5 {
		a6 = 0
		goto C
	}
	n5 = m.Env.PyUnicode_Equal(m, d, a5)
	a = m.M
	a6 = base.B2i32(n5 == 0)
	goto C
ei:
	oa = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	c8 = oa
	goto ej
d1:
	gc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gc {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gc + 1
el:
	de = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gd {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gd + 1
em:
	ok = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	W = ah
	s = de
	v = ok
	goto d2
bu:
	e = 0
	f = 948
	goto a
dW:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto bI
	}
	od = m.G15
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_GivenExceptionMatches(m, f5, oe)
	a = m.M
	if of != 0 {
		goto en
	}
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	e = f6
	f = 948
	goto a
bI:
	db = Fn3919(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	if db == 0 {
		goto bu
	}
	a8 = db
	goto dY
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bI
bJ:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
E:
	gF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gF {
		goto bK
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gG
	if gG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bK:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di
	if aj == di {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gH {
		goto D
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gI
	if gI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto D
d4:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto bL
	}
	on = m.G15
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, gh, oo)
	a = m.M
	if op != 0 {
		goto eo
	}
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	aj = gi
	goto E
bL:
	dg = Fn3919(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	gj = 0
	if dg == gj {
		aj = gj
		goto E
	}
	ai = dg
	goto d6
eo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
d7:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto bM
	}
	os = m.G15
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, gm, ot)
	a = m.M
	if ou != 0 {
		goto ep
	}
	aj = ai
	goto E
bM:
	gn = Fn3919(m, dh)
	a = m.M
	if gn != 0 {
		ay = gn
		goto bw
	}
	aj = ai
	goto E
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
d8:
	gw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gw {
		goto bN
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gx
	if gx != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bN:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gy
	if s == gy {
		goto ae
	}
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto ae
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if W == 0 {
		goto af
	}
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gB {
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gC
	if gC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	if v == 0 {
		goto d
	}
	gD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gD {
		goto d
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gE
	if gE == 0 {
		goto bJ
	}
	goto d
d9:
	az = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	gK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gK {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gK + 1
eq:
	aA = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	if aA == 0 {
		I = 0
		g = az
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gL {
		I = aA
		g = az
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = gL + 1
	I = aA
	g = az
	goto Y
ea:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto bO
	}
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, gO, oA)
	a = m.M
	if oB != 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
es:
	Fn3897(m, u, s, W, v)
	a = m.M
	e = X
	f = 951
	goto a
bO:
	dl = Fn3919(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	if dl != 0 {
		j = dl
		goto bA
	}
	goto es
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bO
aa:
	oO = m.Env.PyErr_GivenExceptionMatches(m, g, j)
	a = m.M
	b5 = oO
	goto Z
bB:
	if gP&67108864 == 0 {
		goto aa
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= dq {
		goto et
	}
	dw = 0
bP:
	b5 = dw
	goto Z
l:
	gV = bd
	goto ed
eb:
	dp = g
eu:
	if dp == 0 {
		goto ev
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dp)+128))
	if gU != j {
		dp = gU
		goto eu
	}
	bd = gQ
	goto l
ec:
	dn = dm + 16
	do = gR + -1
ew:
	gS = *(*int32)(unsafe.Add(a, uint32(dn)))
	gT = base.B2i32(gS == j)
	if gS == j {
		bd = gT
		goto l
	}
	if do != 0 {
		dn = dn + 4
		do = do + -1
		goto ew
	}
	bd = gT
	goto l
ev:
	oH = m.G18
	bd = base.B2i32(j == oH)
	goto l
et:
	dr = j + 16
	gW = dq
ex:
	oI = *(*int32)(unsafe.Add(a, uint32(dr)))
	if g == oI {
		goto ey
	}
	gX = gW + -1
	if gX != 0 {
		dr = dr + 4
		gW = gX
		goto ex
	}
	ds = 0
ez:
	aB = *(*int32)(unsafe.Add(a, uint32(j+16+ds<<2)))
	oJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+84))
	if -1 < oK {
		goto m
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if oL&64 == 0 {
		goto m
	}
	b4 = 1
	if g == aB {
		be = b4
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dt == 0 {
		goto eA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	if gY < 1 {
		goto m
	}
	du = dt + 16
	gZ = gY
eB:
	oM = *(*int32)(unsafe.Add(a, uint32(du)))
	if oM == aB {
		be = b4
		goto n
	}
	g0 = gZ + -1
	if g0 == 0 {
		goto m
	}
	du = du + 4
	gZ = g0
	goto eB
ey:
	dw = 1
	goto bP
n:
	dw = be
	goto bP
eC:
	be = 0
	goto n
m:
	g2 = ds + 1
	if g2 != dq {
		ds = g2
		goto ez
	}
	goto eC
eA:
	dv = g
eD:
	if dv == 0 {
		goto eE
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dv)+128))
	if g1 != aB {
		dv = g1
		goto eD
	}
	be = b4
	goto n
eE:
	oN = m.G18
	if aB == oN {
		be = b4
		goto n
	}
	goto m
ee:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+88))
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = hc
	if b7 == hc {
		goto ag
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hd {
		goto ag
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = he
	if he != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ag:
	hf = *(*int32)(unsafe.Add(a, uint32(u)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = W
	if b8 == 0 {
		goto ah
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hg {
		goto ah
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hh
	if hh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto ai
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if v == 0 {
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hk {
		goto d
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hl
	if hl != 0 {
		goto d
	}
	goto bJ
c7:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ho <= hp {
		hq = hp
		goto c8
	}
	e = ho
	f = 957
	goto a
bQ:
	e = 0
	f = 957
	goto a
bR:
	q = 0
	r = c
	x = ln
	goto f
bS:
	ln = 958
	goto bR
da:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto eF
	}
	oU = m.G15
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, hu, oV)
	a = m.M
	if oW == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	hv = Fn3919(m, dy)
	a = m.M
	if hv == 0 {
		goto bQ
	}
	ak = hv
	goto aZ
a4:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
eG:
	hL = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[12])))
	dB = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[35])))
	o3 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, o2, dB, o3)
	a = m.M
	if bh == 0 {
		goto eH
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hM {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hM + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = bh
eJ:
	hQ = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[12])))
	dD = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[14])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, o7, dD, o8)
	a = m.M
	if bj == 0 {
		goto eK
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hR {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hR + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bk = bj
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	hU = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, pd, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	hV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hV {
		goto bT
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	if hW != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bT:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hX {
		goto bU
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hY
	if hY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bU:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h0 {
		goto bV
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h1
	if h1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bl != 0 {
		goto eN
	}
	q = hZ
	r = 0
	x = 958
	goto f
db:
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hI {
		goto bW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hJ
	if hJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto a4
dc:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto eO
	}
	oZ = m.G15
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, hB, o0)
	a = m.M
	if o1 == 0 {
		bS = b9
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eO:
	hC = Fn3919(m, dA)
	a = m.M
	if hC == 0 {
		bS = b9
		goto i
	}
	al = hC
	goto a1
eH:
	hN = m.Env.PyErr_Occurred(m)
	a = m.M
	if hN == 0 {
		goto bX
	}
	o4 = m.G15
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_GivenExceptionMatches(m, hN, o5)
	a = m.M
	if o6 != 0 {
		goto eP
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO
	hP = hO
eQ:
	n = hP
	o = c
	p = 958
	goto e
bX:
	dC = Fn3919(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	if dC != 0 {
		bi = dC
		goto eJ
	}
	hP = dz
	goto eQ
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
eK:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto eR
	}
	o9 = m.G15
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, hS, pa)
	a = m.M
	if pb == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	hT = Fn3919(m, dD)
	a = m.M
	if hT == 0 {
		goto bS
	}
	bk = hT
	goto eM
eN:
	h2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h2 {
		goto z
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h3
	if h3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto z
bY:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	e = lm
	f = 959
	goto a
bZ:
	e = 0
	f = 959
	goto a
dd:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto eS
	}
	pg = m.G15
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_GivenExceptionMatches(m, h6, ph)
	a = m.M
	if pi == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eS:
	dF = Fn3919(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	if dF == 0 {
		goto bZ
	}
	J = dF
	goto df
a7:
	e = ll
	f = 959
	goto a
dg:
	h7 = 0
	h8 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if h8 < h7 {
		ll = h7
		goto a7
	}
	h9 = h8
	goto dh
aj:
	e = 0
	f = 961
	goto a
j:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dP = pZ
eT:
	an = *(*int32)(unsafe.Add(a, uint32(dP)))
	if an == 0 {
		goto eU
	}
	p0 = m.G5
	if an != p0 {
		goto eV
	}
eU:
	i8 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if i8 != 0 {
		dP = i8
		goto eT
	}
	dQ = 0
	K = dQ
	aE = dQ
	L = dQ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	jb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jb {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jb + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ca = m.Env.PyObject_VectorcallMethod(m, p3, b+32, int32(-2147483646), int32(0))
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jc {
		goto b0
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jd
	if jd != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b0:
	if ca == 0 {
		goto eY
	}
	je = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < je {
		goto b1
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jf
	if jf != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
b1:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jg
	if K == jg {
		goto ak
	}
	jh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jh {
		goto ak
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ji
	if ji != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	if aE == 0 {
		goto al
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto al
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	if L == 0 {
		goto am
	}
	jl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jl {
		goto am
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jm
	if jm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	p4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != p4 {
		goto eZ
	}
	if 1073741823 < cb {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
e0:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, p6, b+32, int32(-2147483647), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jn {
		goto b2
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jo
	if jo != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bz != 0 {
		goto e1
	}
	q = dS
	r = 0
	x = 972
	goto f
di:
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig == 0 {
		goto e2
	}
	pp = m.G15
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_GivenExceptionMatches(m, ig, pq)
	a = m.M
	if pr == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	dH = Fn3919(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	if dH == 0 {
		goto bZ
	}
	bo = dH
	goto dk
dl:
	im = 0
	in = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if im <= in {
		io = in
		goto dm
	}
	e = im
	f = 960
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto j
b3:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	goto o
dn:
	iu = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[12])))
	dK = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[13])))
	pz = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, py, dK, pz)
	a = m.M
	if bq == 0 {
		goto e3
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iv {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = iv + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = bq
e5:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[26])))
	iy = m.Env.PyObject_HasAttrWithError(m, br, pE)
	a = m.M
	if iy == -1 {
		goto b4
	}
	iz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iz {
		goto b5
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iA
	if iA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b5:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iB
	if iy == iB {
		goto j
	}
	iC = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[12])))
	dM = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[13])))
	pG = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, pF, dM, pG)
	a = m.M
	if bs == 0 {
		goto e6
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iD {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = iD + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = bs
e8:
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[25])))
	iG = m.Env.PyObject_HasAttrWithError(m, bt, pL)
	a = m.M
	if iG == -1 {
		goto b6
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iH {
		goto b7
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iI
	if iI != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b7:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iJ
	if iG == iJ {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iK + 1
e9:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[25])))
	aC = Fn3898(m, pN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	if aC != 0 {
		goto fa
	}
	n = 0
	o = c
	p = 964
	goto e
dp:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto b8
	}
	pv = m.G15
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = m.Env.PyErr_GivenExceptionMatches(m, is, pw)
	a = m.M
	if px != 0 {
		goto fb
	}
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	e = it
	f = 961
	goto a
b8:
	dJ = Fn3919(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dJ
	if dJ != 0 {
		bw = dJ
		goto dr
	}
	goto aj
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fa:
	iL = 964
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[26])))
	bu = Fn3898(m, pP)
	a = m.M
	if bu == 0 {
		ln = iL
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	iM = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	bv = m.Env.PyObject_VectorcallMethod(m, pR, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	Fn3881(m, c)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iN {
		goto b9
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iO
	if iO != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iP {
		goto ca
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iQ
	if iQ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ca:
	if bv == 0 {
		lq = iL
		goto bq
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iR {
		goto o
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iS
	if iS != 0 {
		goto o
	}
	i7 = bv
	goto b3
b6:
	e = 0
	f = 963
	goto a
e6:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto cb
	}
	pH = m.G15
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = m.Env.PyErr_GivenExceptionMatches(m, iE, pI)
	a = m.M
	if pJ != 0 {
		goto fc
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iF
	e = iF
	f = 963
	goto a
b4:
	e = 0
	f = 962
	goto a
e3:
	iw = m.Env.PyErr_Occurred(m)
	a = m.M
	if iw == 0 {
		goto cc
	}
	pA = m.G15
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_GivenExceptionMatches(m, iw, pB)
	a = m.M
	if pC != 0 {
		goto fd
	}
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ix
	e = ix
	f = 962
	goto a
cc:
	dL = Fn3919(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	if dL == 0 {
		goto b4
	}
	br = dL
	goto e5
fd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
cb:
	dN = Fn3919(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		goto b6
	}
	bt = dN
	goto e8
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cb
ds:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto fe
	}
	pU = m.G15
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_GivenExceptionMatches(m, iV, pV)
	a = m.M
	if pW == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fe:
	iW = Fn3919(m, dO)
	a = m.M
	if iW == 0 {
		goto aj
	}
	aD = iW
	goto a9
dt:
	i5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < i5 {
		goto o
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = i6
	if i6 != 0 {
		goto o
	}
	i7 = by
	goto b3
eV:
	i9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i9 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = i9 + 1
ff:
	dR = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ja {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ja + 1
fg:
	p1 = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	K = dR
	aE = an
	L = p1
	goto eW
an:
	le = *(*int32)(unsafe.Add(a, uint32(am)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = aE
	if cq == 0 {
		goto ao
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lf {
		goto ao
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lg
	if lg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ao:
	if K == 0 {
		goto ap
	}
	lh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lh {
		goto ap
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = li
	if li != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ap:
	bR = 0
	if L == bR {
		n = aL
		o = bR
		p = aM
		goto e
	}
	lj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lj {
		n = aL
		o = bR
		p = aM
		goto e
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lk
	if lk != 0 {
		n = aL
		o = bR
		p = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = aL
	o = bR
	p = aM
	goto e
cd:
	aL = 0
	aM = 967
	goto an
p:
	bN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cl
	if ac == cl {
		goto aq
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kO {
		goto aq
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kP
	if kP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aq:
	if ab == 0 {
		goto ar
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kQ {
		goto ar
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kR
	if kR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	kS = *(*int32)(unsafe.Add(a, uint32(bN)+92))
	P = *(*int32)(unsafe.Add(a, uint32(kS)))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(kS))) = ea
	if P == ea {
		goto fh
	}
	qV = m.G5
	if P != qV {
		goto fi
	}
fh:
	if P == 0 {
		goto as
	}
	kT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kT {
		goto as
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kU
	if kU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	kX = 0
	bP = kX
	bQ = kX
	kY = ea
fj:
	Fn3896(m, bN, b+28, b+24, b+20)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kZ {
		goto ce
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = k0
	if k0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ce:
	k1 = *(*int32)(unsafe.Add(a, uint32(bN)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = kY
	if cm == 0 {
		goto at
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < k2 {
		goto at
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = k3
	if k3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
at:
	if bQ == 0 {
		goto au
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k4 {
		goto au
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k5
	if k5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
au:
	if bP == 0 {
		goto av
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < k6 {
		goto av
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = k7
	if k7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
av:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if co == 0 {
		goto cf
	}
	qW = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if qW == aK {
		goto cf
	}
	qX = m.Env.PyException_SetTraceback(m, co, aK)
	a = m.M
cf:
	cp = *(*int32)(unsafe.Add(a, uint32(bN)+88))
	*(*int32)(unsafe.Add(a, uint32(bN)+88)) = co
	if cp == 0 {
		goto aw
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k8 {
		goto aw
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k9
	if k9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aw:
	if cn == 0 {
		goto ax
	}
	la = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < la {
		goto ax
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lb
	if lb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ax:
	if aK == 0 {
		goto ay
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto ay
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ld
	if ld != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	aL = bL
	aM = bM
	goto an
az:
	kN = 0
	ab = d9
	bL = kN
	ac = kN
	bM = jW
	goto p
cg:
	kM = 0
	ab = kM
	bL = kM
	ac = O
	bM = jW
	goto p
q:
	ab = bJ
	bL = ci
	ac = 0
	bM = bK
	goto p
ch:
	bJ = 0
	bK = 970
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kE {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kE + 1
fk:
	kF = *(*int32)(unsafe.Add(a, uint32(V)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = c2
	if cj == 0 {
		goto aA
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kG {
		goto aA
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kH
	if kH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aA:
	if E == 0 {
		goto aB
	}
	kI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kI {
		goto aB
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kJ
	if kJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aB:
	ck = 0
	if F != 0 {
		goto fl
	}
	ap = b
	aq = ck
	ar = c
	as = c
	goto x
ci:
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
	goto r
eZ:
	if 1073741823 < cb {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	ky = 0
	bI = m.Env.PyObject_VectorcallMethod(m, qU, b+32, int32(-2147483646), ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kz {
		goto cj
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kA
	if kA != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bI != 0 {
		goto fn
	}
	q = ky
	r = 0
	x = 974
	goto f
e1:
	kw = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kw {
		goto r
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = kx
	if kx == 0 {
		kD = bz
		goto ci
	}
	goto r
eY:
	Y = *(*int32)(unsafe.Add(a, uint32(am)+88))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	if Y != 0 {
		goto fo
	}
	jp = 0
	N = jp
	h = jp
aC:
	js = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[12])))
	dU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[29])))
	p8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, p7, dU, p8)
	a = m.M
	if bA == 0 {
		goto fp
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jt {
		k = bA
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jt + 1
	k = bA
ck:
	if h == k {
		cd = 1
		goto aD
	}
	qc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+84))
	if -1 < qd {
		goto aE
	}
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if qe&64 == 0 {
		goto aE
	}
	qf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(qf)+84))
	if -1 < jw {
		goto cl
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if qg&64 == 0 {
		goto cl
	}
	jx = 1
	if h == k {
		bB = jx
		goto s
	}
	dV = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if dV == 0 {
		goto fq
	}
	jy = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	if 1 <= jy {
		goto fr
	}
	jC = 0
fs:
	cd = jC
aD:
	jK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jK {
		goto cm
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jL
	if jL != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cm:
	if Y == 0 {
		goto cn
	}
	qp = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if qp == N {
		goto cn
	}
	qq = m.Env.PyException_SetTraceback(m, Y, N)
	a = m.M
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = Y
	if ce == 0 {
		goto aF
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jM {
		goto aF
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jN
	if jN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aF:
	if h == 0 {
		goto aG
	}
	jO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jO {
		goto aG
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jP
	if jP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	if N == 0 {
		goto aH
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jQ {
		goto aH
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jR
	if jR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	if cd != 0 {
		goto ft
	}
	aL = cf
	aM = 966
	goto an
fo:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	jq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jq {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jq + 1
fu:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		N = 0
		h = aF
		goto aC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jr {
		N = aG
		h = aF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jr + 1
	N = aG
	h = aF
	goto aC
fp:
	ju = m.Env.PyErr_Occurred(m)
	a = m.M
	if ju == 0 {
		goto fv
	}
	p9 = m.G15
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, ju, qa)
	a = m.M
	if qb == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	jv = Fn3919(m, dU)
	a = m.M
	if jv == 0 {
		goto cd
	}
	k = jv
	goto ck
aE:
	qo = m.Env.PyErr_GivenExceptionMatches(m, h, k)
	a = m.M
	cd = qo
	goto aD
cl:
	if jw&67108864 == 0 {
		goto aE
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= dZ {
		goto fw
	}
	d5 = 0
co:
	cd = d5
	goto aD
s:
	jC = bB
	goto fs
fq:
	dY = h
fx:
	if dY == 0 {
		goto fy
	}
	jB = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if jB != k {
		dY = jB
		goto fx
	}
	bB = jx
	goto s
fr:
	dW = dV + 16
	dX = jy + -1
fz:
	jz = *(*int32)(unsafe.Add(a, uint32(dW)))
	jA = base.B2i32(jz == k)
	if jz == k {
		bB = jA
		goto s
	}
	if dX != 0 {
		dW = dW + 4
		dX = dX + -1
		goto fz
	}
	bB = jA
	goto s
fy:
	qh = m.G18
	bB = base.B2i32(k == qh)
	goto s
fw:
	d0 = k + 16
	jD = dZ
fA:
	qi = *(*int32)(unsafe.Add(a, uint32(d0)))
	if h == qi {
		goto fB
	}
	jE = jD + -1
	if jE != 0 {
		d0 = d0 + 4
		jD = jE
		goto fA
	}
	d1 = 0
fC:
	aH = *(*int32)(unsafe.Add(a, uint32(k+16+d1<<2)))
	qj = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+84))
	if -1 < qk {
		goto t
	}
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if ql&64 == 0 {
		goto t
	}
	cc = 1
	if h == aH {
		bC = cc
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if d2 == 0 {
		goto fD
	}
	jF = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	if jF < 1 {
		goto t
	}
	d3 = d2 + 16
	jG = jF
fE:
	qm = *(*int32)(unsafe.Add(a, uint32(d3)))
	if qm == aH {
		bC = cc
		goto u
	}
	jH = jG + -1
	if jH == 0 {
		goto t
	}
	d3 = d3 + 4
	jG = jH
	goto fE
fB:
	d5 = 1
	goto co
u:
	d5 = bC
	goto co
fF:
	bC = 0
	goto u
t:
	jJ = d1 + 1
	if jJ != dZ {
		d1 = jJ
		goto fC
	}
	goto fF
fD:
	d4 = h
fG:
	if d4 == 0 {
		goto fH
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d4)+128))
	if jI != aH {
		d4 = jI
		goto fG
	}
	bC = cc
	goto u
fH:
	qn = m.G18
	if aH == qn {
		bC = cc
		goto u
	}
	goto t
ft:
	jS = m.G1
	Fn3895(m, jS+26379, 966, jS+820)
	a = m.M
	Fn3896(m, am, b+56, b+60, b+52)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jT {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = jT + 1
fI:
	qr = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[39])))
	qs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if jV == 0 {
		goto fJ
	}
	qt = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, t, jU)
	a = m.M
	Z = qt
fK:
	jW = 969
	if Z != 0 {
		goto fL
	}
	d9 = 0
	goto az
fJ:
	qu = m.Env.PyObject_GetAttr(m, t, jU)
	a = m.M
	Z = qu
	goto fK
fL:
	qv = m.G1
	cg = m.Env.PyObject_Str(m, Z)
	a = m.M
	if cg == 0 {
		d9 = Z
		goto az
	}
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[40])))
	qx = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	qy = m.G10
	if qx == qy {
		O = cg
		goto fM
	}
	jX = Fn3992(m, cg, qw)
	a = m.M
	if jX == 0 {
		d9 = Z
		goto az
	}
	O = jX
fM:
	jY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jY {
		goto cp
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jZ
	if jZ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cp:
	qz = m.G1
	ch = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if ch == 0 {
		goto cg
	}
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[40])))
	qB = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	qC = m.G10
	if qB == qC {
		aa = ch
		goto fN
	}
	j0 = Fn3992(m, ch, qA)
	a = m.M
	if j0 == 0 {
		goto cg
	}
	aa = j0
fN:
	j1 = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qE
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	j2 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	qF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	j4 = 25
	j5 = 31
	j6 = 2
	j7 = 7
	ci = Fn3993(m, b+32, 4, qF+qG+39, j3<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j3)>>(uint(j6)%32))&j7|(j2<<(uint(j4)%32)>>(uint(j5)%32)+int32(uint32(j2)>>(uint(j6)%32))&j7))
	a = m.M
	if ci == 0 {
		ab = aa
		bL = 0
		ac = O
		bM = 968
		goto p
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j8 {
		goto cq
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j9
	if j9 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cq:
	ka = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ka {
		goto cr
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kb
	if kb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cr:
	kc = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[12])))
	d6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[29])))
	qI = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, qH, d6, qI)
	a = m.M
	if bD == 0 {
		goto fO
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kd {
		w = bD
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kd + 1
	w = bD
cs:
	qM = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[43])))
	qN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(qN)+72))
	if kh == 0 {
		goto fP
	}
	qO = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, t, kg)
	a = m.M
	aI = qO
fQ:
	bE = 970
	if aI != 0 {
		goto fR
	}
	ab = 0
	bL = ci
	ac = w
	bM = bE
	goto p
fO:
	ke = m.Env.PyErr_Occurred(m)
	a = m.M
	if ke == 0 {
		goto fS
	}
	qJ = m.G15
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.Env.PyErr_GivenExceptionMatches(m, ke, qK)
	a = m.M
	if qL == 0 {
		goto ch
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fS:
	kf = Fn3919(m, d6)
	a = m.M
	if kf == 0 {
		goto ch
	}
	w = kf
	goto cs
fP:
	qP = m.Env.PyObject_GetAttr(m, t, kg)
	a = m.M
	aI = qP
	goto fQ
fR:
	qQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	qR = m.G28
	if qQ == qR {
		goto fT
	}
	aJ = 0
	bF = w
	km = -2147483646
	kn = b + 12
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	bG = Fn3901(m, bF, kn, km)
	a = m.M
	if aJ == 0 {
		goto aI
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ko {
		goto aI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kp
	if kp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aI:
	kq = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kq {
		goto ct
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kr
	if kr != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ct:
	ks = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ks {
		goto cu
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kt
	if kt != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cu:
	bH = 0
	if bG == bH {
		bJ = bH
		bK = bE
		goto q
	}
	qS = m.G5
	Fn3994(m, bG, qS)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ku {
		bJ = bH
		bK = bE
		goto q
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kv
	if kv != 0 {
		bJ = bH
		bK = bE
		goto q
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	bJ = bH
	bK = bE
	goto q
fT:
	d7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < ki {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = ki + 1
fV:
	kj = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kj {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = kj + 1
fW:
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kk {
		goto cv
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kl
	if kl != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cv:
	aJ = d8
	bF = d7
	km = 3
	kn = b + 8
	goto fU
fn:
	kB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kB {
		goto r
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kC
	if kC != 0 {
		goto r
	}
	kD = bI
	goto ci
fl:
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(kK <= 1073741823) {
		ap = b
		aq = ck
		ar = c
		as = c
		goto x
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		ap = b
		aq = ck
		ar = c
		as = c
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ap = b
	aq = ck
	ar = c
	as = c
	goto x
fi:
	eb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kV {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kV + 1
fX:
	bO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if bO != 0 {
		goto fY
	}
	ec = 0
cw:
	bP = ec
	bQ = eb
	kY = P
	goto fj
fY:
	kW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kW {
		ec = bO
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = kW + 1
	ec = bO
	goto cw
du:
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	lB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lB {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lB + 1
fZ:
	aO = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	if aO == 0 {
		i = aN
		Q = 0
		goto Q
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lC {
		i = aN
		Q = aO
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lC + 1
	i = aN
	Q = aO
	goto Q
dv:
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF == 0 {
		goto cx
	}
	q0 = m.G15
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, lF, q1)
	a = m.M
	if q2 != 0 {
		goto f0
	}
	ae = 976
	goto A
cx:
	lG = Fn3919(m, ef)
	a = m.M
	if lG != 0 {
		l = lG
		goto bd
	}
	ae = 976
	goto A
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cx
S:
	rf = m.Env.PyErr_GivenExceptionMatches(m, i, l)
	a = m.M
	cv = rf
	goto R
be:
	if lH&67108864 == 0 {
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= ek {
		goto f1
	}
	eq = 0
cy:
	cv = eq
	goto R
k:
	lN = bU
	goto dy
dw:
	ej = i
f2:
	if ej == 0 {
		goto f3
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if lM != l {
		ej = lM
		goto f2
	}
	bU = lI
	goto k
dx:
	eh = eg + 16
	ei = lJ + -1
f4:
	lK = *(*int32)(unsafe.Add(a, uint32(eh)))
	lL = base.B2i32(lK == l)
	if lK == l {
		bU = lL
		goto k
	}
	if ei != 0 {
		eh = eh + 4
		ei = ei + -1
		goto f4
	}
	bU = lL
	goto k
f3:
	q8 = m.G18
	bU = base.B2i32(l == q8)
	goto k
f1:
	el = l + 16
	lO = ek
f5:
	q9 = *(*int32)(unsafe.Add(a, uint32(el)))
	if i == q9 {
		goto f6
	}
	lP = lO + -1
	if lP != 0 {
		el = el + 4
		lO = lP
		goto f5
	}
	em = 0
f7:
	aP = *(*int32)(unsafe.Add(a, uint32(l+16+em<<2)))
	ra = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+84))
	if -1 < rb {
		goto v
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+87)))
	if rc&64 == 0 {
		goto v
	}
	cu = 1
	if i == aP {
		bV = cu
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if en == 0 {
		goto f8
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if lQ < 1 {
		goto v
	}
	eo = en + 16
	lR = lQ
f9:
	rd = *(*int32)(unsafe.Add(a, uint32(eo)))
	if rd == aP {
		bV = cu
		goto w
	}
	lS = lR + -1
	if lS == 0 {
		goto v
	}
	eo = eo + 4
	lR = lS
	goto f9
f6:
	eq = 1
	goto cy
w:
	eq = bV
	goto cy
ga:
	bV = 0
	goto w
v:
	lU = em + 1
	if lU != ek {
		em = lU
		goto f7
	}
	goto ga
f8:
	ep = i
gb:
	if ep == 0 {
		goto gc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if lT != aP {
		ep = lT
		goto gb
	}
	bV = cu
	goto w
gc:
	re = m.G18
	if aP == re {
		bV = cu
		goto w
	}
	goto v
dA:
	md = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < md {
		goto cz
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = me
	if me != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cz:
	mf = m.Env.PyThreadState_Get(m)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == 0 {
		goto cA
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cA)+20))
	if rk == aQ {
		goto cA
	}
	rl = m.Env.PyException_SetTraceback(m, cA, aQ)
	a = m.M
cA:
	cB = *(*int32)(unsafe.Add(a, uint32(mf)+88))
	*(*int32)(unsafe.Add(a, uint32(mf)+88)) = cA
	if cB == 0 {
		goto aJ
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < mg {
		goto aJ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mh
	if mh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aJ:
	if cz == 0 {
		goto aK
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto aK
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aK:
	if aQ == 0 {
		goto aL
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mk {
		goto aL
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ml
	if ml != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aL:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	ae = 978
	goto A
}
func Fn7464(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7465(m)
	return a
}
func Fn8396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, lA, b, c, lB, lC, cD, eb, lD, lE, lF, lG, aH, lH, ap, lI int32
	var cE, lJ, lK, lL, lM, ec, ed, lN, lO, ee, ef, lP, lQ, lR, eg, lS int32
	var lT, eh, ei, lU, lV, lW, lX, ej, z, lY, lZ, l3, l4, l5, cF, ek int32
	var el, em, en, eo, l6, ep, cG, l7, eq, l8, l9, p, er, ma, mb, es int32
	var et, eu, ev, bs, mc, ew, md, bt, bu, bv, cH, ex, bw, bx, by, ey int32
	var ez, eA, me, eB, cI, mf, eC, mg, mh, n, bz, eD, mi, mj, eE, eF int32
	var eG, bA, mk, eH, ml, cJ, bB, bC, bD, eI, bE, J, aI, eJ, aq, X int32
	var mm, mn, eK, mo, cK, eL, cL, eM, eN, cM, cN, eO, aJ, eP, mp, mq int32
	var mr, cO, cP, eQ, eR, aK, ms, mt, mu, mv, eS, eT, eU, mw, eV, cQ int32
	var mx, eW, my, mz, q, cR, eX, eY, mA, mB, eZ, e0, e1, e2, cS, mC int32
	var e3, mD, cT, bF, bG, e4, bH, aL, A, K, mE, mF, e5, mG, cU, e6 int32
	var cV, e7, cW, e8, cX, cY, e9, mH, mI, mJ, fa, fb, fc, bI, bJ, fd int32
	var fe, cZ, ff, mK, c0, mL, aM, fg, fh, mM, mN, mO, fi, B, mP, mQ int32
	var bK, c1, fj, fk, fl, fm, fn, aN, fo, fp, mR, mS, bL, fq, fr, fs int32
	var ft, bM, fu, fv, mT, fw, c2, mU, fx, mV, mW, ar, fy, fz, fA, fB int32
	var c3, fC, fD, fE, fF, bN, fG, fH, fI, mX, c4, mY, aO, fJ, fK, mZ int32
	var m0, m1, fL, C, m2, fM, m3, fN, m4, m5, as, fO, fP, m6, fQ, fR int32
	var fS, m7, c5, m8, aP, fT, fU, m9, na, nb, fV, D, nc, fW, nd, fX int32
	var ne, nf, E, fY, fZ, ng, nh, c6, c7, f0, f1, f2, f3, aQ, f4, at int32
	var f5, ni, v, f6, f7, f8, f9, nj, nk, nl, nm, ga, gb, gc, gd, ge int32
	var gf, c8, gg, gh, gi, gj, nn, gk, c9, no, gl, np, nq, r, gm, nr int32
	var ns, gn, gp, gq, gr, da, db, gs, nt, gt, nu, bO, dc, bP, gu, bQ int32
	var aR, o, L, nv, nw, gv, nx, dd, gw, de, gx, gy, df, dg, dh, gz int32
	var ny, nz, nA, gA, gB, nB, gC, nC, gD, nD, nE, nF, di, bR, au, gE int32
	var gF, gG, gH, dj, gI, gJ, nG, nH, nI, nJ, N, nK, nL, nM, nN, gK int32
	var nO, av, gL, gM, gN, gO, dk, gP, gQ, nP, nQ, nR, nS, nT, nU, nV int32
	var O, gR, dl, gS, gT, gU, gV, nW, dm, nX, aS, gW, gX, nY, nZ, n0 int32
	var gY, dn, Y, n1, gZ, n2, g0, n3, n4, w, g1, g2, g3, n5, n6, aw int32
	var aT, g4, g5, do, g6, g7, P, Z, bS, bT, n7, n8, g8, g9, ha, hb int32
	var F, n9, oa, ob, oc, hc, hd, he, hf, hg, hh, od, dp, aa, oe, hi int32
	var dq, hj, dr, hk, of, hl, hm, hn, og, ds, oh, aU, ho, hp, oi, oj int32
	var ok, hq, G, ol, om, bU, dt, hr, hs, ht, hu, aV, hv, hw, hx, on int32
	var oo, bV, hy, hz, hA, hB, hC, bW, hD, hE, hF, hG, op, du, oq, aW int32
	var hH, hI, or, os, ot, hJ, dv, bX, hK, hL, dw, bY, hM, hN, hO, hP int32
	var ou, bZ, ab, Q, ov, hQ, ow, ox, oy, oz, oA, dx, hR, dy, hS, oB int32
	var hT, dz, hU, oC, oD, dA, dB, aX, oE, ax, oF, dC, oG, oH, oI, oJ int32
	var aY, oK, oL, oM, oN, hV, hW, hX, hY, hZ, oO, dD, oP, aZ, h0, h1 int32
	var oQ, oR, oS, dE, R, oT, oU, b0, b1, h2, h3, h4, h5, h6, ay, h7 int32
	var h8, oV, a0, h9, ia, dF, ib, ic, id, ie, ig, oW, dG, oX, a1, ih int32
	var ii, oY, oZ, o0, ij, dH, ac, o1, ik, o2, il, o3, o4, az, im, in int32
	var o5, io, ip, iq, o6, dI, o7, a2, ir, is, o8, o9, pa, dJ, s, dK int32
	var it, pb, iu, pc, dL, iv, pd, pe, iw, a3, ix, b2, iy, pf, pg, iz int32
	var iA, ad, ph, iB, pi, iC, pj, pk, b3, iD, iE, iF, t, pl, iG, pm int32
	var pn, a4, iH, b4, iI, po, pp, iJ, iK, iL, H, pq, pr, ps, pt, pu int32
	var dM, iM, iN, iO, iP, pv, pw, px, py, b5, a5, pz, pA, pB, pC, iQ int32
	var iR, iS, iT, pD, dN, pE, a6, iU, iV, pF, pG, pH, iW, I, pI, pJ int32
	var dO, dP, iX, iY, iZ, i0, a7, aA, i1, i2, pK, b6, i3, i4, i5, i6 int32
	var i7, i8, i9, u, dQ, ja, pL, jb, pM, dR, jc, pN, pO, jd, a8, je int32
	var b7, jf, pP, pQ, jg, jh, b8, ji, jj, jk, b9, jl, jm, jn, ca, jo int32
	var jp, jq, cb, pR, jr, cc, cd, js, jt, ju, jv, jw, jx, S, pS, pT int32
	var ce, dS, jy, jz, jA, jB, a9, ae, jC, jD, pU, pV, T, jE, pW, jF int32
	var jG, jH, jI, jJ, jK, dT, jL, cf, jM, jN, jO, cg, dU, jP, pX, jQ int32
	var jR, af, pY, pZ, jS, jT, jU, jV, ag, jW, p0, ba, p1, p2, p3, p4 int32
	var p5, aB, jX, jY, p6, p7, bb, jZ, j0, j1, j2, j3, j4, j5, j6, ch int32
	var j7, j8, j9, ci, ka, kb, kc, cj, kd, ke, kf, kg, j, bc, ah, dV int32
	var p8, p9, kh, qa, dW, ki, dX, kj, kk, dY, dZ, d0, ck, kl, cl, km int32
	var kn, bd, qb, qc, qd, qe, ko, qf, qg, qh, kp, kq, kr, ks, qi, d1 int32
	var qj, be, kt, ku, qk, ql, qm, d2, U, qn, qo, aC, aD, kv, kw, d3 int32
	var kx, ky, V, ai, cm, cn, qp, bf, kz, kA, kB, kC, kD, kE, qq, qr int32
	var kF, qs, d4, qt, bg, kG, kH, qu, qv, qw, kI, d5, aj, qx, kJ, qy int32
	var kK, qz, qA, ak, kL, kM, qB, kN, kO, qC, qD, kP, qE, co, kQ, kR int32
	var qF, d6, kS, qG, kT, cp, kU, kV, kW, kX, d7, al, qH, qI, qJ, bh int32
	var kY, kZ, cq, k0, k1, cr, k2, k3, k4, cs, qK, ct, cu, k5, k6, k7 int32
	var k8, k9, la, bi, lb, lc, cv, ld, le, cw, lf, lg, d8, lh, li, qL int32
	var cx, k, l, qM, qN, qO, d, e, qP, lj, lk, qQ, ll, d9, lm, ln int32
	var bj, bk, bl, lo, lp, aE, aF, bm, bn, bo, bp, bq, lq, lr, g, h int32
	var f, i, cy, ls, lt, W, am, x, an, cz, lu, lv, cA, lw, lx, qR int32
	var ly, ao, aG, br, qS, cB, cC int32
	var lz, qT, ea int64
	_ = pY
	y = 0
	lA = m.G0
	b = lA - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lB {
	case 0:
		goto b2
	case 1:
		goto b3
	case 2:
		goto b4
	case 3:
		goto b5
	case 4:
		goto b6
	case 5:
		goto b7
	default:
		cB = b
		cC = y
	}
x:
	m.G0 = cB + 48
	return cC
j:
	qS = *(*int32)(unsafe.Add(a, uint32(br)+44))
	cB = br
	cC = qS
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = -1
	Fn8306(m, ao)
	a = m.M
	br = aG
	goto j
e:
	cz = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if cz == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if cA == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
z:
	qR = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if qR == 0 {
		ao = W
		aG = x
		goto h
	}
	ly = m.G1
	Fn8411(m)
	a = m.M
	Fn8293(m, ly+15591, an, ly+1768)
	a = m.M
	ao = W
	aG = x
	goto h
b:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cy == 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ls {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lt
	if lt != 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	W = g
	am = h
	x = f
	an = i
	goto e
A:
	lq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lq {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr
	if lr != 0 {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	g = bm
	h = bn
	f = bo
	i = bq
	goto b
i:
	if aE == 0 {
		g = l0
		h = l1
		f = b
		i = aF
		goto b
	}
	bm = l0
	bn = l1
	bo = b
	bp = aE
	bq = aF
	goto A
aw:
	if bj == 0 {
		aE = bk
		aF = bl
		goto i
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lo {
		aE = bk
		aF = bl
		goto i
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lp
	if lp != 0 {
		aE = bk
		aF = bl
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aE = bk
	aF = bl
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d9
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ln
	bj = d9
	bk = ln
	bl = 181
	goto aw
ay:
	d9 = 0
	lm = ll
	goto ax
B:
	ll = 0
	goto ay
k:
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		ao = l0
		aG = b
		goto h
	}
	qQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(qQ))) = lk + 1
	ao = l0
	aG = b
	goto h
a:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = qP
	bk = d
	bl = e
	goto aw
az:
	d = 0
	e = 200
	goto a
c:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn8410(m, l1, qM, qN, qO)
	a = m.M
	d = k
	e = l
	goto a
l:
	k = cx
	l = 211
	goto c
d:
	lh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < li {
		ao = l0
		aG = b
		goto h
	}
	qL = m.G5
	*(*int32)(unsafe.Add(a, uint32(qL))) = li + 1
	ao = l0
	aG = b
	goto h
C:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto d
aA:
	if bi == 0 {
		goto D
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lb {
		goto D
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lc
	if lc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cv == 0 {
		goto E
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ld {
		goto E
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = le
	if le != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cw == 0 {
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lf {
		goto d
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lg
	if lg != 0 {
		goto d
	}
	d8 = cw
	goto C
aB:
	if bh == 0 {
		goto F
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kY {
		goto F
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kZ
	if kZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		goto G
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k0 {
		goto G
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k1
	if k1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
G:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cr == 0 {
		goto H
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k2 {
		goto H
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k3
	if k3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(k4)))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(k4))) = qK
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cs == 0 {
		goto I
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto I
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
I:
	if cu == 0 {
		goto J
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k7 {
		goto J
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = k8
	if k8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
J:
	if ct == 0 {
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k9 {
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = la
	if la == 0 {
		d8 = ct
		goto C
	}
	goto d
f:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8410(m, l1, qH, qI, qJ)
	a = m.M
	d = 0
	e = al
	goto a
b8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	bm = l0
	bn = l1
	bo = b
	bp = C
	bq = 181
	goto A
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
aC:
	ah = kf
	dV = kg
aD:
	switch dV {
	case 0:
		goto ca
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	dV = 0
	goto aD
cb:
	me = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[44])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eC == 0 {
		goto cc
	}
	mg = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, cI, eB)
	a = m.M
	n = mg
cd:
	bz = 180
	if n != 0 {
		goto ce
	}
	d = 0
	e = bz
	goto a
aE:
	kf = ey
	kg = 0
	j = ez
	bc = eA
	goto aC
m:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	l6 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[44])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if eq == eo {
		goto cf
	}
	l8 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, cG, ep)
	a = m.M
	p = l8
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p != 0 {
		goto ch
	}
	g = l0
	h = l1
	f = b
	i = 170
	goto b
aF:
	if en == 0 {
		goto cb
	}
	goto m
n:
	ej = 166
	z = m.Env.PyObject_RichCompare(m, ap, aH, int32(2))
	a = m.M
	if z != 0 {
		goto ci
	}
	d = 0
	e = ej
	goto a
cj:
	d = ec
	e = 175
	goto a
b7:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	lU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lz
	lW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lW
	if l2 != 0 {
		bh = ei
		goto aB
	}
	al = 227
	goto f
b6:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eg
	if l2 != 0 {
		bi = eg
		goto aA
	}
	al = 229
	goto f
b5:
	if l2 != 0 {
		goto k
	}
	d = 0
	e = 189
	goto a
b4:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ef
	if l2 == ef {
		goto ck
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ey = lQ
	ez = ee
	eA = lP
	goto aE
b3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ed
	if l2 == ed {
		goto cj
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kf = lO
	kg = 1
	j = ec
	bc = lN
	goto aC
b2:
	lC = m.G5
	if l2 == lC {
		goto cl
	}
	cD = 0
	eb = 108
	if l2 == cD {
		d = cD
		e = eb
		goto a
	}
	lD = m.G1
	lE = m.G13
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+22475)
	a = m.M
	d = cD
	e = eb
	goto a
cl:
	lG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[45])))
	lH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aH != lH {
		goto cm
	}
	lI = m.G5
	if ap != lI {
		goto n
	}
	goto m
cm:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lJ = m.G27
	if cE == lJ {
		goto n
	}
	lK = m.G26
	if cE != lK {
		goto cn
	}
	if ap == aH {
		goto m
	}
	goto n
cn:
	lL = m.G10
	if cE != lL {
		goto n
	}
	if ap == aH {
		goto m
	}
	lM = m.Env.PyUnicode_Equal(m, ap, aH)
	a = m.M
	en = base.B2i32(lM != 0)
	goto aF
ck:
	d = ee
	e = 178
	goto a
ci:
	lY = m.G11
	if z == lY {
		goto aG
	}
	lZ = m.G12
	if z == lZ {
		goto aG
	}
	l3 = m.G5
	if z != l3 {
		goto co
	}
aG:
	l4 = m.G11
	cF = base.B2i32(z == l4)
cp:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	em = 0
	if cF < em {
		d = em
		e = ej
		goto a
	}
	en = cF
	goto aF
co:
	l5 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = l5
	goto cp
cf:
	l9 = m.Env.PyObject_GetAttr(m, cG, ep)
	a = m.M
	p = l9
	goto cg
ch:
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ma = m.G20
	if er == ma {
		goto cq
	}
	mb = m.G21
	if er != mb {
		goto cr
	}
cq:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if es <= 1073741823 {
		goto cs
	}
	bw = 0
	bx = p
	by = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ey = bw
	ez = bx
	eA = by
	goto aE
aI:
	if 1073741823 < cH {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	ex = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bw = bt
	bx = bu
	by = bv
	goto K
cr:
	ev = 170
	bs = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bs != 0 {
		goto ct
	}
	d = 0
	e = ev
	goto a
cs:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = et
	eu = 0
	bt = eu
	bu = p
	bv = eu
	cH = et
	goto aI
ct:
	mc = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(mc)+112))
	if ew == 0 {
		d = bs
		e = ev
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = -1
	bu = bs
	bv = ew
	cH = md
	goto aI
cc:
	mh = m.Env.PyObject_GetAttr(m, cI, eB)
	a = m.M
	n = mh
	goto cd
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mi = m.G20
	if eD == mi {
		goto cu
	}
	mj = m.G21
	if eD != mj {
		goto cv
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if eE <= 1073741823 {
		goto cw
	}
	bE = 0
	J = n
	aI = 0
L:
	eJ = 4
	aq = b + eJ
	X = bE
cx:
	if aI != 0 {
		goto cy
	}
	mm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mn = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mm != mn {
		goto cz
	}
	if eK <= X {
		goto aJ
	}
	mo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(mo+X<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eL < 1073741824 {
		eN = eL
		cM = cK
		goto aK
	}
	cN = cK
aL:
	fE = cN
	fF = X + 1
cA:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	if bN == 0 {
		goto M
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fG {
		goto M
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fH
	if fH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
M:
	fI = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[46])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[47])))
	mY = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, mX, c4, mY)
	a = m.M
	if aO == 0 {
		goto cB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		C = aO
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	C = aO
aM:
	m2 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[48])))
	m3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if fN == 0 {
		goto cC
	}
	m4 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, C, fM)
	a = m.M
	as = m4
cD:
	if as == 0 {
		goto b8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fQ {
		goto aO
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fR
	if fR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	if m6 == as {
		goto cE
	}
	fS = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[47])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c5, m8)
	a = m.M
	if aP == 0 {
		goto cF
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		D = aP
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	D = aP
aP:
	nc = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[49])))
	nd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fX == 0 {
		goto cG
	}
	ne = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, D, fW)
	a = m.M
	E = ne
cH:
	if E == 0 {
		ll = D
		goto ay
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	ng = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nh = m.G28
	if ng == nh {
		goto cI
	}
	aQ = E
	f4 = -2147483647
	at = 0
	f5 = aq
cJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	ni = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ni
	v = Fn8288(m, aQ, f5, f4)
	a = m.M
	if at == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	if v == 0 {
		goto b9
	}
	nj = m.G11
	if v == nj {
		goto aS
	}
	nk = m.G12
	if v == nk {
		goto aS
	}
	nl = m.G5
	if v != nl {
		goto cK
	}
aS:
	nm = m.G11
	gc = base.B2i32(v == nm)
cL:
	gd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	if gc == 0 {
		X = fF
		goto cx
	}
cE:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aU:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = m.Env.PyList_New(m, gi)
	a = m.M
	if gj != 0 {
		goto cM
	}
	g = l0
	h = l1
	f = b
	i = 193
	goto b
aV:
	if 1073741823 < cJ {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	eI = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bE = bB
	J = bC
	aI = bD
	goto L
cv:
	bA = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	if bA == 0 {
		d = n
		e = bz
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(mk)+112))
	if eH == 0 {
		d = n
		e = bz
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	cJ = ml
	bB = -1
	bC = bA
	bD = eH
	goto aV
cw:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	eG = 0
	cJ = eF
	bB = eG
	bC = n
	bD = eG
	goto aV
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eQ {
		goto aW
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = eR
	if eR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ms = m.G11
	if aK == ms {
		goto aX
	}
	mt = m.G12
	if aK == mt {
		goto aX
	}
	mu = m.G5
	if aK != mu {
		goto cN
	}
aX:
	mv = m.G11
	eU = base.B2i32(aK == mv)
cO:
	if eU == 0 {
		goto o
	}
	mw = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[44])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eW == 0 {
		goto cP
	}
	my = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, cQ, eV)
	a = m.M
	q = my
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	cR = 0
	eX = 187
	if q == cR {
		d = cR
		e = eX
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G20
	if eY == mA {
		goto cR
	}
	mB = m.G21
	if eY != mB {
		goto cS
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		bH = eZ
		aL = eZ
		goto P
	}
	e1 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	e2 = 0
	cT = e1
	bF = e2
	bG = e2
cT:
	if 1073741823 < cT {
		bH = bF
		aL = bG
		goto P
	}
	e4 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		bH = bF
		aL = bG
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bH = bF
	aL = bG
P:
	A = bH
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL != 0 {
		goto cU
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mF = m.G20
	e5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mE != mF {
		goto cV
	}
	if e5 <= A {
		goto p
	}
	mG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mG+A<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if e6 < 1073741824 {
		cW = cU
		e8 = e6
		goto aY
	}
	cX = cU
aZ:
	fc = cX
	bI = A + 1
cW:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fc
	if bJ == 0 {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	ff = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[46])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[50])))
	mL = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mK, c0, mL)
	a = m.M
	if aM == cZ {
		goto cX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		B = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg + 1
	B = aM
a0:
	mP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mQ = m.G28
	if mP == mQ {
		goto cY
	}
	fn = 0
	aN = B
	fo = -2147483647
	fp = aq
cZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	mR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mR
	mS = Fn8288(m, aN, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mS
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bL == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto a1
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bM == 0 {
		goto T
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fu {
		A = bI
		goto Q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv
	if fv != 0 {
		A = bI
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	A = bI
	goto Q
aJ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	goto O
cy:
	eO = m.T0[aI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if eO != 0 {
		fE = eO
		fF = X
		goto cA
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == aJ {
		goto O
	}
	mp = m.G37
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn8319(m, eP, mq)
	a = m.M
	if mr == 0 {
		d = aJ
		e = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aK:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eN + 1
	cN = cM
	goto aL
cz:
	if eK <= X {
		goto aJ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(J+16+X<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eM {
		cN = cL
		goto aL
	}
	eN = eM
	cM = cL
	goto aK
cN:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if eS <= eT {
		eU = eT
		goto cO
	}
	d = eS
	e = 186
	goto a
T:
	d = 0
	e = 188
	goto a
o:
	mT = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[44])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fx == 0 {
		goto c0
	}
	mV = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c2, fw)
	a = m.M
	ar = mV
c1:
	fy = 189
	if ar == 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	fz = Fn8402(m, l0, ar, b+44)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto a2
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a2:
	if fz == 1 {
		goto c2
	}
	if fz != 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto k
cP:
	mz = m.Env.PyObject_GetAttr(m, cQ, eV)
	a = m.M
	q = mz
	goto cQ
cS:
	cS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if cS == 0 {
		g = l0
		h = l1
		f = b
		i = 187
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	if e3 == 0 {
		d = cR
		e = 187
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(q)))
	cT = mD
	bF = -1
	bG = e3
	goto cT
p:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto o
cU:
	cY = m.T0[aL].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	if cY != 0 {
		fc = cY
		bI = A
		goto cW
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto p
	}
	mH = m.G37
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn8319(m, e9, mI)
	a = m.M
	if mJ != 0 {
		goto c3
	}
	d = 0
	e = eX
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cW))) = e8 + 1
	cX = cW
	goto aZ
cV:
	if e5 <= A {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K+A<<2+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e7 {
		cX = cV
		goto aZ
	}
	cW = cV
	e8 = e7
	goto aY
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cX:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto c4
	}
	mM = m.G15
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fh, mN)
	a = m.M
	if mO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fi = Fn8296(m, c0)
	a = m.M
	if fi == 0 {
		goto T
	}
	B = fi
	goto a0
cY:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fj {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj + 1
c5:
	fk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fk + 1
c6:
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fl {
		goto a3
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fm
	if fm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a3:
	fn = bK
	aN = c1
	fo = 2
	fp = b
	goto cZ
c0:
	mW = m.Env.PyObject_GetAttr(m, c2, fw)
	a = m.M
	ar = mW
	goto c1
c2:
	Fn8317(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	br = b
	goto j
cB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c7
	}
	mZ = m.G15
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = m.Env.PyErr_GivenExceptionMatches(m, fK, m0)
	a = m.M
	if m1 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fL = Fn8296(m, c4)
	a = m.M
	if fL == 0 {
		goto B
	}
	C = fL
	goto aM
cC:
	m5 = m.Env.PyObject_GetAttr(m, C, fM)
	a = m.M
	as = m5
	goto cD
cF:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto a4
	}
	m9 = m.G15
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, fU, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
a4:
	fV = Fn8296(m, c5)
	a = m.M
	if fV == 0 {
		goto B
	}
	D = fV
	goto aP
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cG:
	nf = m.Env.PyObject_GetAttr(m, D, fW)
	a = m.M
	E = nf
	goto cH
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f0 + 1
c9:
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f1 + 1
da:
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	aQ = c6
	f4 = 2
	at = c7
	f5 = b
	goto cJ
cK:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gb < ga {
		d9 = v
		lm = ga
		goto ax
	}
	gc = gb
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gj
	nn = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[44])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if gl == 0 {
		goto db
	}
	np = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, c9, gk)
	a = m.M
	r = np
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		goto dd
	}
	g = l0
	h = l1
	f = b
	i = 195
	goto b
db:
	nq = m.Env.PyObject_GetAttr(m, c9, gk)
	a = m.M
	r = nq
	goto dc
dd:
	gm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nr = m.G20
	if gm == nr {
		goto de
	}
	ns = m.G21
	if gm != ns {
		goto df
	}
de:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	gn = 0
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		bQ = gn
		aR = gn
		goto U
	}
	gq = gp + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	gr = 0
	bO = gr
	dc = gq
	bP = gr
dg:
	if 1073741823 < dc {
		bQ = bO
		aR = bP
		goto U
	}
	gu = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		bQ = bO
		aR = bP
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bQ = bO
	aR = bP
U:
	o = bQ
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 0 {
		goto dh
	}
	nv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nw = m.G20
	gv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if nv != nw {
		goto di
	}
	if gv <= o {
		goto q
	}
	nx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(nx+o<<2)))
	gw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gw < 1073741824 {
		gy = gw
		df = dd
		goto a6
	}
	dg = dd
a7:
	O = o + 1
	gR = dg
dj:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gS {
		goto a8
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = gT
	if gT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a8:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[46])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[47])))
	nX = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dm, nX)
	a = m.M
	if aS == gU {
		goto dk
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gW {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gW + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	Y = aS
dm:
	n1 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[49])))
	n2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if g0 == 0 {
		goto dn
	}
	n3 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, Y, gZ)
	a = m.M
	w = n3
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w == 0 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a9:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g3
	n5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n6 = m.G28
	if n5 == n6 {
		goto dp
	}
	P = g3
	Z = w
	bS = -2147483647
	bT = aq
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n7
	n8 = Fn8288(m, Z, bT, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n8
	if P == 0 {
		goto W
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto W
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	ha = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != 0 {
		goto dq
	}
	W = l0
	am = l1
	x = b
	an = 200
	goto e
df:
	da = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	db = 0
	gs = 195
	if da == db {
		d = db
		e = gs
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(da)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+112))
	if gt == 0 {
		d = db
		e = gs
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(r)))
	bO = -1
	dc = nu
	bP = gt
	goto dg
q:
	gA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	Fn8403(m, l1, b+16, b+20, b+24)
	a = m.M
	nB = m.G9
	gC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < gC {
		goto dr
	}
	nC = m.G9
	*(*int32)(unsafe.Add(a, uint32(nC))) = gC + 1
dr:
	gD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	nD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nD
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[51])))
	di = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nF, b, int32(-2147483646), di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn8270(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = di
	if bR == di {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR
	au = Fn8404(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	gE = 229
	if au == 0 {
		al = gE
		goto f
	}
	gF = Fn8402(m, l0, au, b+44)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if gF == 1 {
		goto dt
	}
	if gF != 0 {
		al = gE
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = nG
	goto aA
dh:
	dh = m.T0[aR].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	if dh != 0 {
		O = o
		gR = dh
		goto dj
	}
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto q
	}
	ny = m.G37
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn8319(m, gz, nz)
	a = m.M
	if nA != 0 {
		goto du
	}
	d = 0
	e = 195
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(df))) = gy + 1
	dg = df
	goto a7
di:
	if gv <= o {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(L+o<<2+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gx {
		dg = de
		goto a7
	}
	gy = gx
	df = de
	goto a6
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ds:
	N = 0
	Fn8270(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	Fn8270(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	Fn8270(m, N)
	a = m.M
	Fn8270(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	nK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8270(m, nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	nL = m.G13
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = Fn8405(m, l1, nM)
	a = m.M
	if nN != 0 {
		goto dv
	}
	al = 224
	goto f
dt:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nJ
	Fn8317(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	br = b
	goto j
dv:
	gK = m.G1
	Fn8293(m, gK+15559, 224, gK+1768)
	a = m.M
	Fn8406(m, l1, b+32, b+40, b+28)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = Fn8407(m, nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	gL = 227
	if av == 0 {
		al = gL
		goto f
	}
	gM = Fn8402(m, l0, av, b+44)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto be
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if gM == 1 {
		goto dw
	}
	if gM != 0 {
		al = gL
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gP {
		goto bf
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = gQ
	if gQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = nP
	goto aB
dw:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	br = b
	goto j
dk:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto bg
	}
	nY = m.G15
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gX, nZ)
	a = m.M
	if n0 != 0 {
		goto dx
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gY
	d = gY
	e = 200
	goto a
bg:
	dn = Fn8296(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if dn == 0 {
		goto az
	}
	Y = dn
	goto dm
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dn:
	n4 = m.Env.PyObject_GetAttr(m, Y, gZ)
	a = m.M
	w = n4
	goto do
dp:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g4 + 1
dy:
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = g5 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	do = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	P = aT
	Z = aw
	bS = do
	bT = b
	goto V
dq:
	n9 = m.G11
	if F == n9 {
		goto bh
	}
	oa = m.G12
	if F == oa {
		goto bh
	}
	ob = m.G5
	if F != ob {
		goto dA
	}
bh:
	oc = m.G11
	he = base.B2i32(F == oc)
dB:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bi
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	if he == hh {
		goto dC
	}
	od = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dp = od
dD:
	aa = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aa == 0 {
		goto dE
	}
	oe = m.G5
	if aa != oe {
		goto dF
	}
dE:
	hi = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hi != 0 {
		dp = hi
		goto dD
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq
	hl = dq
dG:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hl
	hn = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[46])))
	ds = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[52])))
	oh = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, og, ds, oh)
	a = m.M
	if aU == hm {
		goto dH
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		G = aU
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ho + 1
	G = aU
bj:
	ol = *(*int32)(unsafe.Add(a, uint32(G)+4))
	om = m.G28
	if ol == om {
		goto dI
	}
	aV = G
	hv = 0
	hw = -2147483647
	hx = aq
dJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	on = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = on
	oo = Fn8288(m, aV, hx, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oo
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bV == 0 {
		goto X
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hy {
		goto X
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hz
	if hz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hA {
		goto bk
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hB
	if hB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hC == 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hC
	if bW == 0 {
		goto Z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Z:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hF
	hG = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[46])))
	du = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[53])))
	oq = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, op, du, oq)
	a = m.M
	if aW == hF {
		goto dK
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hH + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	S = aW
dM:
	pS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pT = m.G28
	if pS == pT {
		goto dN
	}
	a9 = S
	ae = 0
	jC = -2147483647
	jD = b | eJ
dO:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	pU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pU
	qT = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qT
	pV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	if T == 0 {
		cx = ae
		goto l
	}
	jE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jE + 1
dP:
	pW = m.Env.PyObject_Vectorcall(m, a9, jD, jC, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pW
	if ae == 0 {
		goto aa
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jF {
		goto aa
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jG
	if jG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	jH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jH {
		goto bl
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jI
	if jI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jJ {
		goto bm
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jK
	if jK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bm:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jL == dT {
		cx = dT
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	if cf == 0 {
		goto ab
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jM {
		goto ab
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jN
	if jN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[55])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[56])))
	if jP < 1 {
		goto bn
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if pX != 28 {
		goto bn
	}
	jQ = m.G1
	jR = jP + -1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[56]))) = jR
	af = *(*int32)(unsafe.Add(a, uint32(jQ+825380+jR<<2)+972))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 0
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ea
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(af))) = ea
	pY = m.Env.PyObject_Init(m, af, cg)
	a = m.M
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	ag = af
dQ:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dU
	jW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jW + 1
dR:
	p0 = m.G2
	ba = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58])))
	p3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[60])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[61])))
	aB = Fn8397(m, p1, p0+4567, p2, ag, p3, p4, p5)
	a = m.M
	if aB == 0 {
		bb = ag
		goto ac
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto bo
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p7 = m.Env.PyList_Extend(m, p6, aB)
	a = m.M
	if p7 != -1 {
		goto dS
	}
	k = 0
	l = 214
	goto c
dA:
	hc = 0
	hd = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if hc <= hd {
		he = hd
		goto dB
	}
	d = hc
	e = 200
	goto a
dT:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pz = m.G11
	if a5 == pz {
		goto bp
	}
	pA = m.G12
	if a5 == pA {
		goto bp
	}
	pB = m.G5
	if a5 != pB {
		goto dU
	}
bp:
	pC = m.G11
	iS = base.B2i32(a5 == pC)
dV:
	if iS == 0 {
		goto r
	}
	iT = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[46])))
	dN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[50])))
	pE = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pD, dN, pE)
	a = m.M
	if a6 == 0 {
		goto dW
	}
	iU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iU {
		I = a6
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU + 1
	I = a6
bq:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pJ = m.G28
	if pI == pJ {
		goto dX
	}
	a7 = I
	aA = 0
	i1 = -2147483647
	i2 = aq
dY:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	pK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pK
	b6 = Fn8288(m, a7, i2, i1)
	a = m.M
	if aA == 0 {
		goto ad
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto ad
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i5 {
		goto br
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i6
	if i6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
br:
	if b6 != 0 {
		goto dZ
	}
	k = 0
	l = 208
	goto c
s:
	pv = m.Env.PyThreadState_Get(m)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	px = *(*int32)(unsafe.Add(a, uint32(b)+36))
	py = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8320(m, pv, pw, px, py)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5
	k = b5
	l = 205
	goto c
bs:
	if iP == 0 {
		goto dT
	}
	goto s
t:
	iL = 204
	H = m.Env.PyObject_RichCompare(m, ax, aX, int32(2))
	a = m.M
	if H != 0 {
		goto d0
	}
	k = 0
	l = iL
	goto c
dC:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oK = m.G11
	if aY == oK {
		goto bt
	}
	oL = m.G12
	if aY == oL {
		goto bt
	}
	oM = m.G5
	if aY != oM {
		goto d1
	}
bt:
	oN = m.G11
	hX = base.B2i32(aY == oN)
d2:
	if hX == 0 {
		goto u
	}
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hY
	hZ = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[46])))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[50])))
	oP = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, oO, dD, oP)
	a = m.M
	if aZ == hY {
		goto d3
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h0 + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	R = aZ
d5:
	oT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oU = m.G28
	if oT == oU {
		goto d6
	}
	h6 = R
	ay = 0
	h7 = -2147483647
	h8 = aq
d7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	oV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oV
	a0 = Fn8288(m, h6, h8, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if ay == 0 {
		goto ae
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ia
	if ia != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ib = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ib {
		goto bu
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ic
	if ic != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if a0 != 0 {
		goto d8
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hj + 1
d9:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dr
	hk = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hk {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hk + 1
ea:
	of = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	hl = of
	goto dG
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bX == 0 {
		goto af
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hK {
		goto af
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hL
	if hL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bY == dw {
		goto ag
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hM {
		goto ag
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hN
	if hN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ou = m.G19
	bZ = 202
	if hP != 0 {
		goto eb
	}
	k = 0
	l = bZ
	goto c
dH:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto ec
	}
	oi = m.G15
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hp, oj)
	a = m.M
	if ok == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hq = Fn8296(m, ds)
	a = m.M
	if hq == 0 {
		goto Y
	}
	G = hq
	goto bj
dI:
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	dt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hr + 1
ed:
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hs {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hs + 1
ee:
	ht = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ht {
		goto bv
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hu
	if hu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bv:
	aV = dt
	hv = bU
	hw = 2
	hx = b
	goto dJ
dK:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto bw
	}
	or = m.G15
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, hI, os)
	a = m.M
	if ot != 0 {
		goto ef
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ
	cx = hJ
	goto l
bw:
	dv = Fn8296(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv
	if dv != 0 {
		S = dv
		goto dM
	}
	cx = 0
	goto l
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eb:
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ab == Q {
		goto ah
	}
	ov = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if hQ&67108864 == 0 {
		goto eg
	}
	ow = Fn8408(m, ab, Q)
	a = m.M
	dA = ow
bx:
	if dA == 0 {
		k = hO
		l = bZ
		goto c
	}
ah:
	dB = m.G1
	Fn8293(m, dB+15559, 202, dB+1768)
	a = m.M
	Fn8406(m, l1, b+40, b+36, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[62])))
	oE = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX != oE {
		goto eh
	}
	oF = m.G5
	if ax != oF {
		goto t
	}
	goto s
eg:
	ox = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+84))
	if -1 < oy {
		goto v
	}
	if -1 < hQ {
		goto v
	}
	oz = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if oz&1073741824 == 0 {
		goto v
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if oA&64 == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if dx == 0 {
		goto ei
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if 1 <= hR {
		goto ej
	}
	k = 0
	l = bZ
	goto c
v:
	oD = m.Env.PyErr_GivenExceptionMatches(m, ab, Q)
	a = m.M
	dA = oD
	goto bx
ei:
	dz = ab
ek:
	if dz == 0 {
		goto el
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if hU != Q {
		dz = hU
		goto ek
	}
	goto ah
ej:
	dy = dx + 16
	hS = hR
em:
	oB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if oB == Q {
		goto ah
	}
	hT = hS + -1
	if hT != 0 {
		dy = dy + 4
		hS = hT
		goto em
	}
	k = 0
	l = bZ
	goto c
el:
	oC = m.G18
	dA = base.B2i32(Q == oC)
	goto bx
eh:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	oG = m.G27
	if dC == oG {
		goto t
	}
	oH = m.G26
	if dC != oH {
		goto en
	}
	if ax == aX {
		goto s
	}
	goto t
en:
	oI = m.G10
	if dC != oI {
		goto t
	}
	if ax == aX {
		goto s
	}
	oJ = m.Env.PyUnicode_Equal(m, ax, aX)
	a = m.M
	iP = base.B2i32(oJ != 0)
	goto bs
d1:
	hV = 0
	hW = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if hV <= hW {
		hX = hW
		goto d2
	}
	d = hV
	e = 216
	goto a
u:
	ig = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[46])))
	dG = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[47])))
	oX = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, oW, dG, oX)
	a = m.M
	if a1 == 0 {
		goto eo
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ih {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ih + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	ac = a1
eq:
	o1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[48])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if il == 0 {
		goto er
	}
	o3 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ac, ik)
	a = m.M
	az = o3
es:
	if az != 0 {
		goto et
	}
	g = l0
	h = l1
	f = b
	i = 218
	goto b
d3:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto by
	}
	oQ = m.G15
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, h1, oR)
	a = m.M
	if oS != 0 {
		goto eu
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
by:
	dE = Fn8296(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dE
	if dE != 0 {
		R = dE
		goto d5
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
d6:
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h2 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2 + 1
ev:
	h3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h3 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h3 + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bz
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bz:
	h6 = b1
	ay = b0
	h7 = 2
	h8 = b
	goto d7
d8:
	id = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto u
eo:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto bA
	}
	oY = m.G15
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, ii, oZ)
	a = m.M
	if o0 != 0 {
		goto ex
	}
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	d = ij
	e = 218
	goto a
bA:
	dH = Fn8296(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	if dH != 0 {
		ac = dH
		goto eq
	}
	d = 0
	e = 218
	goto a
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
er:
	o4 = m.Env.PyObject_GetAttr(m, ac, ik)
	a = m.M
	az = o4
	goto es
et:
	im = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < im {
		goto bB
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = in
	if in != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	io = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bC:
	if o5 != az {
		goto ey
	}
	iq = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[46])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[47])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, o6, dI, o7)
	a = m.M
	if a2 == 0 {
		goto ez
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ir {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ir + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	ad = a2
eB:
	ph = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[48])))
	pi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if iC == 0 {
		goto eC
	}
	pj = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, ad, iB)
	a = m.M
	b3 = pj
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	iD = 0
	if b3 != 0 {
		goto eE
	}
	d = iD
	e = 219
	goto a
ey:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s != 0 {
		goto eF
	}
	g = l0
	h = l1
	f = b
	i = 221
	goto b
ez:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto bD
	}
	o8 = m.G15
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, is, o9)
	a = m.M
	if pa != 0 {
		goto eG
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
bD:
	dJ = Fn8296(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dJ != 0 {
		ad = dJ
		goto eB
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
eG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eF:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < it {
		iu = dK
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = it + 1
	pb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = pb
eH:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = iu
	pc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < iv {
		iw = dL
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iv + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+4))
	iw = pe
eI:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = iw
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ix <= b2 {
		goto bE
	}
	if b2 <= ix>>1 {
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iy {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = iy + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b2 + 1
	pf = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+b2<<2))) = s
eK:
	iz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iz {
		goto bF
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iA
	if iA != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bE:
	pg = m.Env.PyList_Append(m, a3, s)
	a = m.M
	if pg != -1 {
		goto eK
	}
	d = 0
	e = 221
	goto a
eC:
	pk = m.Env.PyObject_GetAttr(m, ad, iB)
	a = m.M
	b3 = pk
	goto eD
eE:
	iE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iE {
		goto bG
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iF
	if iF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bG:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		g = l0
		h = l1
		f = b
		i = 219
		goto b
	}
	pl = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < iG {
		goto eL
	}
	pm = m.G5
	*(*int32)(unsafe.Add(a, uint32(pm))) = iG + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b3
	pn = m.G5
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if iH <= b4 {
		goto bH
	}
	if b4 <= iH>>1 {
		goto bH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iI + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b4 + 1
	po = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(po+b4<<2))) = t
eN:
	iJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iJ {
		goto bI
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iK
	if iK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bH:
	pp = m.Env.PyList_Append(m, a4, t)
	a = m.M
	if pp != -1 {
		goto eN
	}
	d = iD
	e = 219
	goto a
d0:
	pq = m.G11
	if H == pq {
		goto bJ
	}
	pr = m.G12
	if H == pr {
		goto bJ
	}
	ps = m.G5
	if H != ps {
		goto eO
	}
bJ:
	pt = m.G11
	dM = base.B2i32(H == pt)
eP:
	iM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bK:
	iO = 0
	if dM < iO {
		k = iO
		l = iL
		goto c
	}
	iP = dM
	goto bs
eO:
	pu = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	dM = pu
	goto eP
dU:
	iQ = 0
	iR = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if iQ <= iR {
		iS = iR
		goto dV
	}
	k = iQ
	l = 207
	goto c
bL:
	k = 0
	l = 208
	goto c
r:
	i9 = 209
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto eQ
	}
	k = 0
	l = i9
	goto c
dW:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto eR
	}
	pF = m.G15
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, iV, pG)
	a = m.M
	if pH == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	iW = Fn8296(m, dN)
	a = m.M
	if iW == 0 {
		goto bL
	}
	I = iW
	goto bq
dX:
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iX {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = iX + 1
eS:
	iY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iY {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iY + 1
eT:
	iZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iZ {
		goto bM
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i0
	if i0 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	a7 = dO
	aA = dP
	i1 = 2
	i2 = b
	goto dY
dZ:
	i7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i7 {
		goto r
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i8
	if i8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto r
eQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ja {
		jb = dQ
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ja + 1
	pL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jb = pL
eU:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = jb
	pM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		jd = dR
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jc + 1
	pN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	jd = pO
eV:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = jd
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	je = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if je <= b7 {
		goto bN
	}
	if b7 <= je>>1 {
		goto bN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jf {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jf + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b7 + 1
	pP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+b7<<2))) = u
eX:
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jg {
		goto bO
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 == 0 {
		goto ai
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ji {
		goto ai
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jj
	if jj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ai:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jk
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b9 == jk {
		goto aj
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jl {
		goto aj
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm
	if jm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aj:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jn
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ca == jn {
		goto ak
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jo {
		goto ak
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jp
	if jp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ak:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(jq)))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(jq))) = pR
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jr
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb == jr {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
al:
	if cd == 0 {
		goto am
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ju {
		goto am
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jv
	if jv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
am:
	if cc == 0 {
		o = O
		goto g
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jw {
		o = O
		goto g
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx
	if jx != 0 {
		o = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	o = O
	goto g
bN:
	pQ = m.Env.PyList_Append(m, a8, u)
	a = m.M
	if pQ == -1 {
		k = u
		l = i9
		goto c
	}
	goto eX
dN:
	ce = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jy {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = jy + 1
eY:
	jz = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jz {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jz + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce
	jA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jA {
		goto bP
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jB
	if jB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bP:
	a9 = ce
	ae = dS
	jC = 2
	jD = b
	goto dO
dS:
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j4 {
		goto bQ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j5
	if j5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bQ:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ch == j6 {
		goto an
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j7 {
		goto an
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j8
	if j8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
an:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j9
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ci == j9 {
		goto ao
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ka {
		goto ao
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb
	if kb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ao:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kc
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cj == kc {
		goto ap
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kd {
		goto ap
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ke
	if ke != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = O
	goto g
ac:
	jZ = 214
	j0 = m.G1
	Fn8293(m, j0+20659, jZ, j0+1768)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j1 {
		goto bR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j2
	if j2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bR:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	k = j3
	l = jZ
	goto c
bn:
	pZ = *(*int32)(unsafe.Add(a, uint32(cg)+152))
	jS = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, cg, 0)
	a = m.M
	if jS != 0 {
		ag = jS
		goto dQ
	}
	jT = m.G5
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < jU {
		bb = jT
		goto ac
	}
	jV = m.G5
	*(*int32)(unsafe.Add(a, uint32(jV))) = jU + 1
	bb = jV
	goto ac
e0:
	ah = ck
	dV = 1
	goto aD
w:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto d
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		d8 = j
		goto C
	}
	goto d
e1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e2:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kS {
		kT = d6
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kS + 1
	qG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kT = qG
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cp == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kU {
		goto aq
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kV
	if kV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cB = b
	cC = kT
	goto x
ca:
	if bc != 0 {
		goto e4
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p9 = m.G20
	kh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p8 != p9 {
		goto e5
	}
	if kh <= ah {
		goto w
	}
	qa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(qa+ah<<2)))
	ki = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ki < 1073741824 {
		kk = ki
		dY = dW
		goto bS
	}
	dZ = dW
bT:
	ck = ah + 1
	kl = dZ
e6:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kl
	if cl == 0 {
		goto ar
	}
	km = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < km {
		goto ar
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kn
	if kn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qb = m.G11
	if bd == qb {
		goto bU
	}
	qc = m.G12
	if bd == qc {
		goto bU
	}
	qd = m.G5
	if bd != qd {
		goto e7
	}
bU:
	qe = m.G11
	kq = base.B2i32(bd == qe)
e8:
	if kq == 0 {
		goto bV
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kr
	ks = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[46])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[50])))
	qj = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, qi, d1, qj)
	a = m.M
	if be == kr {
		goto e9
	}
	kt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kt {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = kt + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	U = be
fb:
	qn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qo = m.G28
	if qn == qo {
		goto fc
	}
	V = 0
	ai = U
	cm = -2147483647
	cn = b + 4
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	qp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qp
	bf = Fn8288(m, ai, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	if V == 0 {
		goto at
	}
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kz {
		goto at
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kA
	if kA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kB {
		goto bW
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kC
	if kC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bf != 0 {
		goto fd
	}
	d = j
	e = 172
	goto a
bV:
	qq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qr = m.G5
	if qq == qr {
		goto au
	}
	kF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[46])))
	d4 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[47])))
	qt = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, qs, d4, qt)
	a = m.M
	if bg == 0 {
		goto fe
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kG {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kG + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	aj = bg
fg:
	qx = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[48])))
	qy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if kK == 0 {
		goto fh
	}
	qz = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aj, kJ)
	a = m.M
	ak = qz
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	if ak != 0 {
		goto fj
	}
	d = j
	e = 173
	goto a
fc:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = kv + 1
fk:
	kw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kw {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kw + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	d3 = 2
	kx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kx {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ky
	if ky != 0 {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	ai = aD
	cm = d3
	cn = b
	goto as
fm:
	d = j
	e = 172
	goto a
e9:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto bX
	}
	qk = m.G15
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, ku, ql)
	a = m.M
	if qm != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d = j
	e = 172
	goto a
fo:
	d = j
	e = 171
	goto a
e7:
	kp = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if kp < 0 {
		goto fo
	}
	kq = kp
	goto e8
fp:
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko == 0 {
		goto w
	}
	qf = m.G37
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn8319(m, ko, qg)
	a = m.M
	if qh != 0 {
		goto e1
	}
	d = j
	e = 170
	goto a
e4:
	d0 = m.T0[bc].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	if d0 == 0 {
		goto fp
	}
	ck = ah
	kl = d0
	goto e6
bS:
	*(*int32)(unsafe.Add(a, uint32(dY))) = kk + 1
	dZ = dY
	goto bT
e5:
	if kh <= ah {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j+ah<<2+16)))
	kj = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kj {
		dZ = dX
		goto bT
	}
	kk = kj
	dY = dX
	goto bS
bX:
	d2 = Fn8296(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	if d2 == 0 {
		goto fm
	}
	U = d2
	goto fb
fn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
fd:
	kD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kD {
		goto bY
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kE
	if kE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto bV
au:
	qC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qC != 0 {
		goto e0
	}
	qD = m.G5
	kP = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < kP {
		goto fq
	}
	qE = m.G5
	*(*int32)(unsafe.Add(a, uint32(qE))) = kP + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kQ {
		goto av
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kR
	if kR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	qF = m.G5
	cB = b
	cC = qF
	goto x
fe:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto bZ
	}
	qu = m.G15
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.Env.PyErr_GivenExceptionMatches(m, kH, qv)
	a = m.M
	if qw != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kI = 173
	if j != 0 {
		bm = l0
		bn = l1
		bo = b
		bp = j
		bq = kI
		goto A
	}
	g = l0
	h = l1
	f = b
	i = kI
	goto b
bZ:
	d5 = Fn8296(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d5
	if d5 == 0 {
		aE = j
		aF = 173
		goto i
	}
	aj = d5
	goto fg
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bZ
fh:
	qA = m.Env.PyObject_GetAttr(m, aj, kJ)
	a = m.M
	ak = qA
	goto fi
fj:
	kL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kL {
		goto b0
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kM
	if kM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kN {
		goto b1
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kO
	if kO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if qB != ak {
		goto e2
	}
	goto au
	goto au
}
func Fn8757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, nV, b, fQ, eg, eh, fR, ei, fS, ej, fT, ek, nW, nX, fU, nY int32
	var fV, nZ, fW, el, fX, n0, fY, n1, fZ, em, n2, cW, n3, n4, n5, cX int32
	var f0, f1, cY, f2, f3, cZ, f4, en, eo, ep, f5, n6, f6, n7, f7, eq int32
	var n8, f8, n9, f9, k, j, J, ga, gb, gc, gd, ge, gf, oa, er, ob int32
	var bt, gg, bc, oc, gh, gi, gj, od, oe, of, c0, gk, gl, c1, gm, gn int32
	var gp, gq, og, oh, oi, gr, bd, oj, ok, bu, gs, gt, gu, gv, gw, bv int32
	var gx, gy, gz, ol, es, om, bw, gA, gB, on, oo, op, gC, et, gD, bx int32
	var ac, gE, oq, or, gF, gG, gH, c2, be, os, gI, by, ot, eu, c3, c4 int32
	var c5, gJ, c6, Q, bz, ev, w, aj, c, ou, ov, gK, ow, ew, gL, ex int32
	var gM, ey, gN, c7, ez, gO, ox, oy, oz, gP, gQ, gR, gS, gT, oA, eA int32
	var oB, bA, gU, gV, oC, oD, oE, gW, bf, oF, oG, bB, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, oH, eB, oI, bC, g5, g6, oJ, oK, oL, g7, R, g8 int32
	var oM, oN, g9, ha, hb, c8, oO, hc, bg, oP, c9, eC, da, db, hd, S int32
	var dc, bD, ad, ak, q, oQ, oR, he, oS, eD, hf, eE, hg, eF, hh, eG int32
	var hi, hj, oT, oU, oV, a1, hk, hl, bh, dd, hm, hn, ho, hp, oW, oX int32
	var de, hq, hr, hs, bi, ht, hu, i, g, oY, oZ, o0, o1, hv, hw, eH int32
	var o2, o3, l, hx, hy, hz, o4, bj, o5, o6, o7, hA, hB, o8, o9, hC int32
	var d, hD, hE, pa, pb, al, pc, a2, hF, pd, eI, pe, hG, pf, am, pg int32
	var ph, pi, pj, pk, df, hH, hI, pl, bE, eJ, hJ, eK, hK, hL, hM, hN int32
	var bF, hO, eL, eM, eN, pm, pn, eO, hP, po, pp, bG, hQ, pq, hR, hS int32
	var pr, ps, bH, hT, dg, hU, dh, ae, pt, di, hV, eP, pu, pv, ag, hW int32
	var eQ, hX, hY, hZ, h0, pw, px, py, pz, pA, h1, h2, pB, h3, h4, h5 int32
	var pC, dj, ah, h6, h7, pD, pE, ai, h8, eR, h9, ia, ib, pF, pG, pH int32
	var pI, pJ, ic, id, pK, ie, ig, ih, ii, eS, pL, eT, ij, eU, bI, pM int32
	var V, ik, il, pN, im, pO, pP, in, io, ip, pQ, iq, ir, dk, is, pR int32
	var it, pS, pT, eV, dl, dm, dn, iu, s, bJ, do, W, a3, pU, pV, iv int32
	var pW, eW, iw, eX, ix, iy, eY, eZ, iz, iA, pX, pY, e0, pZ, iB, iC int32
	var a4, af, p0, iD, iE, p1, p2, bk, iF, e1, iG, iH, iI, iJ, p3, p4 int32
	var p5, bl, e2, a5, e3, dp, iK, iL, iM, iN, iO, iP, iQ, aH, iR, iS int32
	var iT, iU, p6, e4, p7, bK, iV, iW, p8, p9, qa, qb, qc, iX, a6, iY int32
	var iZ, qd, i0, i1, i2, i3, i4, i5, i6, i7, h, f, e, i8, i9, ja int32
	var qe, qf, qg, qh, qi, qj, qk, ql, qm, X, qn, bL, qo, qp, e5, qq int32
	var qr, qs, qt, jb, an, jc, qu, qv, qw, qx, qy, e6, jd, je, jf, qz int32
	var qA, bM, jg, jh, qB, ji, qC, e7, qD, bN, jj, jk, qE, qF, qG, qH int32
	var e8, qI, qJ, qK, qL, qM, qN, qO, aI, qP, qQ, dq, e9, jl, jm, jn int32
	var jo, jp, bm, bO, jq, qR, qS, r, jr, js, jt, ju, jv, qT, jw, qU int32
	var qV, jx, jy, bP, jz, qW, jA, fa, jB, jC, bQ, qX, qY, qZ, q0, q1 int32
	var fb, q2, jD, jE, jF, q3, q4, q5, q6, bR, jG, fc, jH, jI, jJ, fd int32
	var bS, bT, jK, jL, q7, Y, jM, jN, jO, jP, q8, fe, ao, bU, jQ, q9 int32
	var ra, ff, jR, jS, jT, jU, jV, T, bn, rb, jW, rc, jX, rd, jY, jZ int32
	var re, rf, j0, rg, j1, rh, ri, j2, rj, rk, rl, j3, rm, j4, rn, ro int32
	var j5, rp, j6, rq, rr, rs, rt, bV, ru, dr, fg, j7, rv, j8, rw, rx int32
	var ry, rz, j9, rA, ka, rB, rC, kb, rD, rE, rF, ap, rG, kc, rH, rI int32
	var ds, fh, kd, ke, kf, kg, bW, kh, fi, ki, dt, kj, kk, kl, rJ, km int32
	var kn, n, x, rK, rL, rM, ko, rN, kp, rO, rP, kq, rQ, kr, rR, rS int32
	var a7, rT, ks, kt, rU, rV, t, rW, rX, ku, kv, kw, rY, rZ, kx, ky int32
	var du, kz, r0, kA, fj, kB, kC, bX, r1, r2, r3, r4, fk, kD, r5, r6 int32
	var kE, kF, r7, r8, r9, dv, kG, fl, kH, kI, kJ, fm, fn, fo, kK, kL int32
	var sa, sb, Z, kM, kN, fp, sc, fq, a8, bY, kO, kP, kQ, kR, sd, se int32
	var sf, sg, sh, si, sj, kS, kT, kU, kV, kW, fr, kX, kY, bo, bp, kZ int32
	var k0, sk, k1, sl, k2, sm, o, p, sn, so, k3, sp, sq, sr, k4, ss int32
	var k5, st, su, aJ, sv, sw, sx, k6, sy, u, k7, k8, k9, sz, sA, la int32
	var lb, bZ, lc, sB, ld, fs, le, lf, b0, sC, sD, sE, sF, sG, ft, lg int32
	var sH, lh, li, sI, sJ, sK, sL, b1, lj, fu, lk, ll, fv, lm, b2, b3 int32
	var ln, lo, sM, aa, lp, lq, sN, fw, aq, b4, lr, sO, sP, sQ, ls, lt int32
	var lu, lv, lw, b5, b6, lx, ly, sR, lz, sS, lA, sT, ar, as, lB, sU int32
	var fx, sV, b7, lC, lD, sW, sX, sY, fy, lE, lF, sZ, s0, s1, s2, s3 int32
	var aK, s4, s5, dw, fz, lG, lH, lI, lJ, b8, bq, lK, lL, dx, lM, lN int32
	var lO, lP, lQ, lR, a9, lS, lT, lU, lV, lW, lX, lY, lZ, l4, s6, dy int32
	var dz, dA, l5, fA, l6, l7, s7, s8, fB, fC, fD, dB, U, ab, l8, l9 int32
	var ma, dC, mb, s9, mc, md, me, mf, mg, mh, mi, mj, mk, ta, tb, tc int32
	var dD, dE, dF, dG, dH, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL int32
	var mM, mN, mO, mP, mQ, b9, ca, cb, cc, cd, ce, cf, cg, fE, fF, fG int32
	var fH, fI, fJ, ch, fK, dI, mR, dJ, mS, mT, K, L, v, N, O, P int32
	var dK, mU, mV, mW, mX, dL, aL, br, dM, mY, mZ, m0, m1, td, te, ci int32
	var m2, m3, fL, fM, fN, fO, fP, cj, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, ck, cl, cm, cn, co, cp, cq, cr, cs, ba, ct, cu, cv, cw, nd int32
	var ne, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aM int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, nf, ng int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, nh, ni, d1, d2, d3, d4 int32
	var bb, d5, d6, d7, d8, d9, ea, eb, nj, nk, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, nv, y, z, A, B, C, D, E, F, G, H, I int32
	var nw, cK, cL, cM, a0, cN, cO, cP, cQ, cR, cS, ec, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, ed, nP int32
	var nQ, ee, nR, nS, ef, nT, nU, cT, cU int32
	var tf, tg int64
	var bs float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = n5, oc, of, qi, qN, q0, q5, r4, r9, sF, sK, s1, tc
	cV = 0
	nV = m.G0
	b = nV - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	fQ = m.G1
	tf = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = tg
	if l3 == cV {
		goto ak
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eg < 0 {
		goto B
	}
	if eg == 0 {
		goto ak
	}
	switch l2 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto b7
	default:
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 7799
	oc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto b9
	}
	gh = bc + 4318
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	if l2 < 1 {
		goto cb
	}
	gi = 3
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	if l2 < 1 {
		goto cd
	}
	gj = bc + 18628
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gj
	od = m.G13
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, bc+88888, b)
	a = m.M
i:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c0 == 0 {
		goto C
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gk {
		goto C
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = gl
	if gl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
C:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c1 == 0 {
		goto D
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
D:
	gp = m.G1
	Fn8555(m, gp+7786, 593, gp+2168)
	a = m.M
	cT = 0
	cU = b
j:
	m.G0 = cU + 272
	return cT
ao:
	if cK == 0 {
		goto E
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nx {
		goto E
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ny
	if ny != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
E:
	if cS == 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nz {
		goto F
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nA
	if nA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
F:
	if cR == 0 {
		goto G
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nB {
		goto G
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nC
	if nC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
G:
	if cO == 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
H:
	if cQ == 0 {
		goto I
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nF {
		goto I
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nG
	if nG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
I:
	if cN == 0 {
		goto J
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nH {
		goto J
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nI
	if nI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
J:
	if cL == 0 {
		goto K
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nJ {
		goto K
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nK
	if nK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
K:
	if cP == 0 {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nL {
		goto L
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nM
	if nM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
L:
	nN = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nN {
		goto ap
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = nO
	if nO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+248))
	if ed == 0 {
		goto M
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < nP {
		goto M
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = nQ
	if nQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
M:
	ee = *(*int32)(unsafe.Add(a, uint32(a0)+252))
	if ee == 0 {
		goto N
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < nR {
		goto N
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = nS
	if nS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
N:
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+256))
	if ef == 0 {
		cT = cM
		cU = a0
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nT {
		cT = cM
		cU = a0
		goto j
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = nU
	if nU != 0 {
		cT = cM
		cU = a0
		goto j
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	cT = cM
	cU = a0
	goto j
a:
	nw = m.G1
	Fn8555(m, nw+7786, F, nw+2168)
	a = m.M
	cK = y
	cL = z
	cM = 0
	a0 = A
	cN = B
	cO = C
	cP = D
	cQ = E
	cR = G
	cS = H
	ec = I
	goto ao
aq:
	y = nl
	z = nm
	A = nn
	B = np
	C = nq
	D = nr
	E = ns
	F = nt
	G = nu
	H = nv
	I = no
	goto a
k:
	if bb == 0 {
		goto O
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nj {
		goto O
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nk
	if nk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
O:
	nl = d1
	nm = d2
	nn = d3
	no = d4
	np = eb
	nq = ea
	nr = d5
	ns = d6
	nt = d7
	nu = d9
	nv = d8
	goto aq
f:
	nh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nh {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ni
	if ni != 0 {
		d1 = aN
		d2 = aO
		d3 = aP
		d4 = aQ
		bb = aS
		d5 = aT
		d6 = aU
		d7 = aV
		d8 = aW
		d9 = aX
		ea = aY
		eb = aZ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	d1 = aN
	d2 = aO
	d3 = aP
	d4 = aQ
	bb = aS
	d5 = aT
	d6 = aU
	d7 = aV
	d8 = aW
	d9 = aX
	ea = aY
	eb = aZ
	goto k
l:
	if cB == 0 {
		d1 = cx
		d2 = cy
		d3 = cz
		d4 = cA
		bb = cC
		d5 = cD
		d6 = cE
		d7 = cF
		d8 = cG
		d9 = cH
		ea = cI
		eb = cJ
		goto k
	}
	aN = cx
	aO = cy
	aP = cz
	aQ = cA
	aR = cB
	aS = cC
	aT = cD
	aU = cE
	aV = cF
	aW = cG
	aX = cH
	aY = cI
	aZ = cJ
	goto f
e:
	nf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nf {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ng
	if ng != 0 {
		cx = at
		cy = au
		cz = aw
		cA = ax
		cB = ay
		cC = az
		cD = aA
		cE = aB
		cF = aC
		cG = aD
		cH = aE
		cI = aF
		cJ = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	cx = at
	cy = au
	cz = aw
	cA = ax
	cB = ay
	cC = az
	cD = aA
	cE = aB
	cF = aC
	cG = aD
	cH = aE
	cI = aF
	cJ = aG
	goto l
ar:
	aM = 0
	at = aM
	au = J
	av = J
	aw = b
	ax = k
	ay = aM
	az = aM
	aA = j
	aB = aM
	aC = 596
	aD = aM
	aE = aM
	aF = aM
	aG = aM
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bd
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = J
	bu = m.Env.PyObject_VectorcallMethod(m, ok, b+224, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bu
	gs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gs {
		goto as
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gt
	if gt != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	gu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gu {
		goto at
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gv
	if gv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
at:
	gw = 0
	if bu != 0 {
		goto cf
	}
	bv = 0
	y = bv
	z = J
	A = b
	B = bv
	C = bv
	D = j
	E = gw
	F = 596
	G = bv
	H = bv
	I = k
	goto a
cg:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto ch
	}
	og = m.G15
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, gq, oh)
	a = m.M
	if oi == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	gr = Fn8562(m, er)
	a = m.M
	if gr == 0 {
		goto ar
	}
	bd = gr
	goto P
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gb + 1
ci:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gc + 1
cj:
	gd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gd {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gd + 1
ck:
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ge + 1
cl:
	gf = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[66])))
	er = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[67])))
	ob = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, oa, er, ob)
	a = m.M
	if bt == 0 {
		goto cg
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gg {
		bd = bt
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gg + 1
	bd = bt
	goto P
ak:
	switch l2 + -1 {
	case 0:
		en = cV
		eo = 0
		goto au
	case 1:
		f3 = cV
		goto av
	case 2:
		goto cm
	default:
		goto b8
	}
B:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cX == 0 {
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < f0 {
		goto i
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = f1
	if f1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	goto i
al:
	ek = 0
	nW = m.G1
	nX = Fn8685(m, l3, l1+l2<<2, b+224, ek, b+248, l2, eg, nW+7799, ek)
	a = m.M
	if nX < ek {
		goto B
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fU != 0 {
		el = fU
		goto cn
	}
	nY = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < fV {
		goto co
	}
	nZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(nZ))) = fV + 1
co:
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fW
	el = fW
cn:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if fX != 0 {
		em = fX
		goto cp
	}
	n0 = m.G11
	fY = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < fY {
		goto cq
	}
	n1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(n1))) = fY + 1
cq:
	fZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fZ
	em = fZ
cp:
	if l2 != 0 {
		k = em
		j = el
		goto m
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n2 != 0 {
		k = em
		j = el
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cW + 7799
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW + 89434
	n3 = m.G13
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, cW+88888, b+192)
	a = m.M
	goto B
am:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fT {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fT + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ej
	goto al
an:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < fS {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = fS + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ei
	goto am
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < fR {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = fR + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eh
	goto an
au:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < f5 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = f5 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if eo != 0 {
		eq = eo
		goto cv
	}
	n6 = m.G5
	f6 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < f6 {
		goto cw
	}
	n7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n7))) = f6 + 1
cw:
	f7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f7
	eq = f7
cv:
	if en != 0 {
		k = en
		j = eq
		goto m
	}
	n8 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < f8 {
		goto cx
	}
	n9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(n9))) = f8 + 1
cx:
	f9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	k = f9
	j = eq
	goto m
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cZ
	en = f3
	eo = cZ
	goto au
cm:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f2 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f2 + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cY
	f3 = cY
	goto av
b9:
	gh = bc + 5029
	goto ca
cb:
	gi = 1
	goto cc
cd:
	gj = bc + 89434
	goto ce
cf:
	gx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gx {
		goto aw
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gy
	if gy != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aw:
	gz = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[66])))
	es = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[68])))
	om = *(*int32)(unsafe.Add(a, uint32(es)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, ol, es, om)
	a = m.M
	if bw == 0 {
		goto cA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gA {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gA + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bw
	ac = bw
cC:
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oq = m.G20
	if gE == oq {
		goto cD
	}
	or = m.G21
	if gE != or {
		goto cE
	}
cD:
	gF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gF <= 1073741823 {
		goto cF
	}
	c6 = 0
	Q = ac
	bz = 0
Q:
	ev = b + 228
	w = 0
	aj = c6
	c = bu
R:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if bz != 0 {
		goto cG
	}
	ou = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ov = m.G20
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ou != ov {
		goto cH
	}
	if gK <= aj {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ow+aj<<2)))
	gL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if gL < 1073741824 {
		ey = ew
		gN = gL
		goto ax
	}
	c7 = ew
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c7
	br = c7
	dM = aj + 1
cI:
	if w == 0 {
		goto S
	}
	mY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mY {
		goto S
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mZ
	if mZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	m0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = m0 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	m1 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = td
	te = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	ci = m.Env.PyObject_VectorcallMethod(m, te, b+224, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ci
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m2 {
		goto az
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m3
	if m3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if ci != 0 {
		goto cK
	}
	fL = br
	fM = Q
	fN = j
	fO = 598
	fP = 0
aA:
	cj = 0
	aN = fL
	aO = c
	aP = b
	aQ = k
	aR = fM
	aS = cj
	aT = fN
	aU = cj
	aV = fO
	aW = fP
	aX = cj
	aY = cj
	aZ = cj
	goto f
cA:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto aB
	}
	on = m.G15
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, gB, oo)
	a = m.M
	if op != 0 {
		goto cL
	}
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gC
	gD = gC
cM:
	bx = 0
	y = bx
	z = bu
	A = b
	B = bx
	C = bx
	D = j
	E = gD
	F = 597
	G = bx
	H = bx
	I = k
	goto a
aB:
	et = Fn8562(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = et
	if et != 0 {
		ac = et
		goto cC
	}
	gD = gw
	goto cM
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
T:
	if dP == 0 {
		cx = dN
		cy = dO
		cz = dQ
		cA = dR
		cB = dS
		cC = dT
		cD = dU
		cE = dV
		cF = dW
		cG = dX
		cH = dY
		cI = dZ
		cJ = d0
		goto l
	}
	at = dN
	au = dO
	av = dP
	aw = dQ
	ax = dR
	ay = dS
	az = dT
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	aG = d0
	goto e
g:
	nd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nd {
		goto aC
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ne
	if ne != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aC:
	dN = ck
	dO = cl
	dP = cr
	dQ = b
	dR = cm
	dS = ct
	dT = cn
	dU = co
	dV = cp
	dW = cq
	dX = cs
	dY = cu
	dZ = cv
	d0 = cw
	goto T
aD:
	nc = 0
	ck = 0
	cl = bu
	cm = k
	cn = nc
	co = j
	cp = nc
	cq = 597
	cr = m6
	cs = m7
	ba = ac
	ct = m8
	cu = m9
	cv = na
	cw = nb
	goto g
aE:
	if 1073741823 < eu {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	gJ = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gJ
	if gJ != 0 {
		c6 = c3
		Q = c4
		bz = c5
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c6 = c3
	Q = c4
	bz = c5
	goto Q
cE:
	c2 = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if c2 != 0 {
		goto cN
	}
	be = 0
	m6 = be
	m7 = be
	m8 = be
	m9 = be
	na = be
	nb = be
	goto aD
cF:
	gG = gF + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gG
	gH = 0
	eu = gG
	c3 = gH
	c4 = ac
	c5 = gH
	goto aE
cN:
	os = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(os)+112))
	if gI == 0 {
		by = 0
		m6 = by
		m7 = by
		m8 = c2
		m9 = by
		na = by
		nb = by
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(ac)))
	eu = ot
	c3 = -1
	c4 = c2
	c5 = gI
	goto aE
cK:
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m4 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m5
	if m5 != 0 {
		w = br
		aj = dM
		c = ci
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = br
	aj = dM
	c = ci
	goto R
n:
	gP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gP {
		goto aF
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gQ
	if gQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	gR = m.G5
	if j != gR {
		goto cO
	}
	i = w
	g = gR
U:
	oY = m.G11
	if k == oY {
		goto aG
	}
	oZ = m.G12
	if k == oZ {
		goto aG
	}
	o0 = m.G5
	if k != o0 {
		goto cP
	}
aG:
	o1 = m.G11
	eH = base.B2i32(k == o1)
cQ:
	o2 = m.G12
	o3 = m.G11
	if eH != 0 {
		goto cR
	}
	l = o2
cS:
	hx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hx {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = hx + 1
cT:
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	o4 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < bj {
		goto V
	}
	o5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o5))) = bj + 1
	if bj == 1073741823 {
		goto V
	}
	o6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o6))) = bj + 2
	if 1073741821 < bj {
		goto V
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = bj + 3
V:
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hA {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hA + 1
cU:
	hB = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	hC = 0
	d = m.Env.PyObject_VectorcallMethod(m, o9, b+224, int32(-2147483646), hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto aI
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hE
	if hE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	pa = m.G5
	if d != 0 {
		goto cV
	}
	K = c
	L = hC
	v = pa
	N = g
	O = 0
	P = 606
c:
	y = i
	z = K
	A = b
	B = L
	C = v
	D = N
	E = O
	F = P
	G = v
	H = v
	I = l
	goto a
cG:
	ez = m.T0[bz].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ez
	if ez != 0 {
		br = ez
		dM = aj
		goto cI
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto n
	}
	ox = m.G37
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	oz = Fn8577(m, gO, oy)
	a = m.M
	if oz != 0 {
		goto cW
	}
	fL = w
	fM = Q
	fN = j
	fO = 597
	fP = 0
	goto aA
ax:
	*(*int32)(unsafe.Add(a, uint32(ey))) = gN + 1
	c7 = ey
	goto ay
cH:
	if gK <= aj {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(Q+16+aj<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < gM {
		c7 = ex
		goto ay
	}
	ey = ex
	gN = gM
	goto ax
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
aJ:
	aL = 0
	ck = w
	cl = c
	cm = k
	cn = aL
	co = j
	cp = aL
	cq = 600
	cr = aL
	cs = aL
	ba = j
	ct = aL
	cu = aL
	cv = aL
	cw = aL
	goto g
aK:
	dL = 0
	nl = mU
	nm = c
	nn = b
	no = k
	np = dL
	nq = dL
	nr = mV
	ns = mW
	nt = mX
	nu = dL
	nv = dL
	goto aq
aL:
	dK = 0
	y = w
	z = c
	A = b
	B = dK
	C = dK
	D = bB
	E = g1
	F = 601
	G = dK
	H = dK
	I = k
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
cX:
	gT = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[66])))
	eA = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[67])))
	oB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, oA, eA, oB)
	a = m.M
	if bA == 0 {
		goto cY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gU {
		bf = bA
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gU + 1
	bf = bA
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bf
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	bB = m.Env.PyObject_VectorcallMethod(m, oG, b+224, int32(-2147483646), int32(0))
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aO:
	g1 = 0
	if bB != 0 {
		goto cZ
	}
	mU = w
	mV = j
	mW = g1
	mX = 600
	goto aK
cY:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto c0
	}
	oC = m.G15
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_GivenExceptionMatches(m, gV, oD)
	a = m.M
	if oE == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	gW = Fn8562(m, eA)
	a = m.M
	if gW == 0 {
		goto aJ
	}
	bf = gW
	goto aM
cZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g2 {
		goto aP
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g3
	if g3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	g4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[66])))
	eB = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[68])))
	oI = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oH, eB, oI)
	a = m.M
	if bC == 0 {
		goto c1
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		R = bC
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = g5 + 1
	R = bC
aQ:
	g8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oM = m.G20
	if g8 == oM {
		goto c2
	}
	oN = m.G21
	if g8 != oN {
		goto c3
	}
c2:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if g9 <= 1073741823 {
		goto c4
	}
	S = R
	dc = 0
	bD = 0
W:
	ad = w
	ak = dc
	q = bB
X:
	if bD != 0 {
		goto c5
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oR = m.G20
	he = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if oQ != oR {
		goto c6
	}
	if he <= ak {
		goto o
	}
	oS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(oS+ak<<2)))
	hf = *(*int32)(unsafe.Add(a, uint32(eD)))
	if hf < 1073741824 {
		eF = eD
		hh = hf
		goto aR
	}
	eG = eD
aS:
	bh = eG
	dd = ak + 1
c7:
	if ad == 0 {
		goto Y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hm {
		goto Y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hn
	if hn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = q
	ho = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ho {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ho + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bh
	hp = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	de = m.Env.PyObject_VectorcallMethod(m, oX, b+224, int32(-2147483645), int32(0))
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aT:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hs
	if de != 0 {
		goto c9
	}
	bi = 0
	at = bh
	au = c
	av = S
	aw = b
	ax = k
	ay = bi
	az = bi
	aA = q
	aB = hs
	aC = 602
	aD = bi
	aE = bi
	aF = bi
	aG = bi
	goto e
c1:
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 == 0 {
		goto da
	}
	oJ = m.G15
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, g6, oK)
	a = m.M
	if oL == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	g7 = Fn8562(m, eB)
	a = m.M
	if g7 == 0 {
		goto aL
	}
	R = g7
	goto aQ
aU:
	if 1073741823 < eC {
		S = c9
		dc = da
		bD = db
		goto W
	}
	hd = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hd
	if hd != 0 {
		S = c9
		dc = da
		bD = db
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = c9
	dc = da
	bD = db
	goto W
c3:
	c8 = m.Env.PyObject_GetIter(m, R)
	a = m.M
	if c8 != 0 {
		goto db
	}
	fL = w
	fM = R
	fN = bB
	fO = 601
	fP = 0
	goto aA
c4:
	ha = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = ha
	hb = 0
	c9 = R
	eC = ha
	da = hb
	db = hb
	goto aU
db:
	oO = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oO)+112))
	if hc == 0 {
		bg = 0
		at = w
		au = c
		av = c8
		aw = b
		ax = k
		ay = R
		az = bg
		aA = bB
		aB = bg
		aC = 601
		aD = bg
		aE = bg
		aF = bg
		aG = bg
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = c8
	eC = oP
	da = -1
	db = hc
	goto aU
o:
	hk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hk {
		i = ad
		g = q
		goto U
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hl
	if hl != 0 {
		i = ad
		g = q
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = ad
	g = q
	goto U
c5:
	hi = m.T0[bD].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	if hi != 0 {
		bh = hi
		dd = ak
		goto c7
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto o
	}
	oT = m.G37
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = Fn8577(m, hj, oU)
	a = m.M
	if oV != 0 {
		goto dc
	}
	a1 = 0
	at = ad
	au = c
	av = S
	aw = b
	ax = k
	ay = a1
	az = a1
	aA = q
	aB = a1
	aC = 601
	aD = a1
	aE = a1
	aF = a1
	aG = a1
	goto e
aR:
	*(*int32)(unsafe.Add(a, uint32(eF))) = hh + 1
	eG = eF
	goto aS
c6:
	if he <= ak {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(S+16+ak<<2)))
	hg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < hg {
		eG = eE
		goto aS
	}
	eF = eE
	hh = hg
	goto aR
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
c9:
	ht = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ht {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hu
	if hu != 0 {
		ad = bh
		ak = dd
		q = de
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ad = bh
	ak = dd
	q = de
	goto X
cP:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if hv <= hw {
		eH = hw
		goto cQ
	}
	mU = i
	mV = g
	mW = hv
	mX = 604
	goto aK
cR:
	l = o3
	goto cS
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	pb = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[74])))
	pc = m.G5
	if al == pc {
		goto aV
	}
	a2 = 0
	if d == al {
		h = c
		f = a2
		e = g
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pd = m.G27
	if hF != pd {
		goto dd
	}
	bs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if 15 < uint32(eI) {
		goto de
	}
	pe = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if base.F64_gt(bs, base.F64_convert_i32_s(pe*(1-eI&3))) == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
p:
	dh = 0
	ae = Fn8709(m, c, dh, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ae
	pt = m.G5
	di = 607
	if ae == dh {
		K = c
		L = dh
		v = pt
		N = g
		O = d
		P = di
		goto c
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hV {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hV + 1
df:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ae
	ag = m.Env.PyObject_VectorcallMethod(m, pv, b+224, int32(-2147483647), eP)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hW {
		goto Z
	}
	eQ = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		hY = eQ
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX
dg:
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hZ
	if hZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h0
	pw = m.G5
	if ag == h0 {
		K = c
		L = eP
		v = pw
		N = g
		O = d
		P = di
		goto c
	}
	px = m.G11
	if ag == px {
		goto aW
	}
	py = m.G12
	if ag == py {
		goto aW
	}
	pz = m.G5
	if ag != pz {
		goto dh
	}
aW:
	pA = m.G11
	h3 = base.B2i32(ag == pA)
di:
	h4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h4 {
		goto aX
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h5
	if h5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aX:
	if h3 != 0 {
		goto dj
	}
	h = c
	f = 0
	e = g
b:
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+56))
	if i9 == 0 {
		goto dk
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	if ja != 0 {
		goto dl
	}
dk:
	qe = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qe
	qf = m.G1
	qg = m.G13
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, qf+52105, b+32)
	a = m.M
	qj = m.G5
	K = h
	L = f
	v = qj
	N = e
	O = d
	P = 613
	goto c
aY:
	mT = 0
	dN = i
	dO = c
	dP = mR
	dQ = b
	dR = l
	dS = mT
	dT = mT
	dU = g
	dV = d
	dW = 607
	dX = dJ
	dY = dJ
	dZ = dJ
	d0 = mS
	goto T
aZ:
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 609
	aW = dI
	aX = dI
	aY = dI
	aZ = aH
	goto f
aa:
	at = i
	au = fE
	av = fF
	aw = b
	ax = l
	ay = fG
	az = fH
	aA = fI
	aB = d
	aC = fJ
	aD = ch
	aE = ch
	aF = ch
	aG = fK
	goto e
h:
	fE = b9
	fF = ca
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	ch = cg
	fK = cb
	goto aa
a0:
	b9 = h
	ca = mN
	cb = f
	cc = 0
	cd = mO
	ce = e
	cf = mP
	cg = mQ
	goto h
a1:
	K = h
	L = f
	v = mM
	N = e
	O = d
	P = 614
	goto c
a2:
	ck = i
	cl = mB
	cm = mC
	cn = 0
	co = mD
	cp = d
	cq = mE
	cr = mF
	cs = mG
	ba = mH
	ct = mI
	cu = mJ
	cv = mK
	cw = mL
	goto g
a3:
	mB = mt
	mC = mu
	mD = e
	mE = mv
	mF = mw
	mG = mx
	mH = my
	mI = 0
	mJ = mz
	mK = mA
	mL = f
	goto a2
a4:
	mt = mm
	mu = l
	mv = mo
	mw = mp
	mx = mq
	my = mr
	mz = ms
	mA = mn
	goto a3
ab:
	ml = m.G5
	if dH != 0 {
		goto dm
	}
	y = i
	z = dD
	A = b
	B = f
	C = dE
	D = e
	E = d
	F = dF
	G = ml
	H = dG
	I = l
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mi
	mj = m.G1
	if me != 0 {
		goto dn
	}
	mk = 89434
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj + mk
	ta = m.G38
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, mj+37992, b+80)
	a = m.M
	dD = mc
	dE = md
	dF = mf
	dG = mg
	dH = mh
	goto ab
a6:
	l9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < l9 {
		goto a7
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ma
	if ma != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	dC = m.G5
	mb = 614
	s9 = Fn8717(m)
	a = m.M
	if s9 == 0 {
		goto dp
	}
	dD = h
	dE = dC
	dF = mb
	dG = dC
	dH = ao
	goto ab
d:
	y = i
	z = bn
	A = b
	B = f
	C = U
	D = e
	E = d
	F = ab
	G = U
	H = T
	I = l
	goto a
a8:
	rK = m.G5
	if eH != 0 {
		goto dq
	}
	o = x
	p = rK
q:
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[76])))
	k3 = m.Env.PySequence_Contains(m, o, so)
	a = m.M
	sp = m.G5
	if 0 <= k3 {
		goto dr
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 622
	G = sp
	H = n
	I = l
	goto a
a9:
	qP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	qQ = m.G28
	if qP == qQ {
		goto ds
	}
	jp = -2147483646
	bm = 0
	bO = aI
	jq = ev
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bm
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = qS
	r = Fn8545(m, bO, jq, jp)
	a = m.M
	if bm == 0 {
		goto ac
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jr {
		goto ac
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = js
	if js != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ac:
	jt = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jt {
		goto ba
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ju
	if ju != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ba:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jv
	qT = m.G5
	if r == jv {
		mM = qT
		goto a1
	}
	jw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qU = m.G21
	if jw == qU {
		goto du
	}
	qV = m.G20
	if jw != qV {
		goto dv
	}
	jx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jx != 2 {
		bQ = jx
		goto bb
	}
	jy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(jy)))
	jz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jz {
		jA = jy
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jz + 1
	qW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jA = qW
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bP
	fa = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jB <= 1073741823 {
		jI = jB
		jJ = bP
		fd = fa
		goto bc
	}
	bS = bP
	bT = fa
bd:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		T = bS
		bn = bT
		goto r
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jL
	if jL == 0 {
		jT = r
		jU = bS
		jV = bT
		goto be
	}
	T = bS
	bn = bT
r:
	rb = m.G5
	jW = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < jW {
		goto bf
	}
	rc = m.G5
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = jX
	if jX != 0 {
		goto bf
	}
	rd = m.G5
	m.Env.X_Py_Dealloc(m, rd)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jY {
		goto bg
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jZ
	if jZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bg:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[78])))
	j0 = m.Env.PySequence_Contains(m, T, rf)
	a = m.M
	rg = m.G5
	j1 = 615
	if j0 < 0 {
		U = rg
		ab = j1
		goto d
	}
	if j0 != 1 {
		goto dx
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[79])))
	j2 = m.Env.PySequence_Contains(m, T, ri)
	a = m.M
	rj = m.G5
	if j2 < 0 {
		U = rj
		ab = j1
		goto d
	}
	if j2 == 0 {
		goto dy
	}
dx:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[79])))
	j3 = m.Env.PySequence_Contains(m, T, rl)
	a = m.M
	rm = m.G5
	j4 = 616
	if j3 < 0 {
		U = rm
		ab = j4
		goto d
	}
	if j3 != 1 {
		goto bh
	}
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[78])))
	j5 = m.Env.PySequence_Contains(m, T, ro)
	a = m.M
	rp = m.G5
	if j5 < 0 {
		U = rp
		ab = j4
		goto d
	}
	if j5 != 0 {
		goto bh
	}
dy:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j6
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = rr
	rs = m.G38
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	bV = Fn8545(m, rt, b+228, -2147483647)
	a = m.M
	ru = m.G5
	dr = 617
	if bV == j6 {
		U = ru
		ab = dr
		goto d
	}
	fg = 0
	Fn8588(m, bV, fg, fg, fg)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	rv = m.G5
	if 1073741823 < j7 {
		U = rv
		ab = dr
		goto d
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = j8
	rw = m.G5
	if j8 != 0 {
		U = rw
		ab = dr
		goto d
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	rx = m.G5
	U = rx
	ab = dr
	goto d
bi:
	qJ = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qJ
	qK = m.G1
	qL = m.G13
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_Format(m, qM, qK+52105, b+176)
	a = m.M
	qO = m.G5
	K = c
	L = 0
	v = qO
	N = g
	O = d
	P = 608
	goto c
bj:
	if hU != 0 {
		goto p
	}
	h = c
	f = 0
	e = g
	goto b
s:
	hU = base.B2i32(0 < dg)
	goto bj
ad:
	if bH == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bE&2 != 0 {
		goto dz
	}
	hT = bH
dA:
	dg = hT
	goto s
dB:
	pr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bH = pr - ps
	goto ad
bk:
	K = c
	L = hR
	v = hS
	N = g
	O = d
	P = 607
	goto c
t:
	hQ = 0
	pq = m.G5
	if hQ <= bG {
		hU = bG
		goto bj
	}
	hR = hQ
	hS = pq
	goto bk
aV:
	po = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	pp = Fn8699(m, po)
	a = m.M
	bG = pp
	goto t
dd:
	pl = m.G26
	if hF != pl {
		goto aV
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if bE != eJ {
		goto dC
	}
	bF = int32(uint32(bE) >> 3)
dD:
	if bF == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if bF == 1 {
		goto dB
	}
	hO = bF<<2 + 8
	eL = bF
	eM = d + hO
	eN = al + hO
dE:
	pm = *(*int32)(unsafe.Add(a, uint32(eM)))
	pn = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = pm - pn
	if uint32(eL) < 2 {
		bH = eO
		goto ad
	}
	hP = -4
	if eO == 0 {
		eL = eL + -1
		eM = eM + hP
		eN = eN + hP
		goto dE
	}
	bH = eO
	goto ad
de:
	if uint64(base.I64_reinterpret_f64(bs)<<1) < 18437736874454810624 {
		goto dF
	}
	if base.F64_gt(bs, float64(0)) != 0 {
		goto p
	}
	h = c
	f = a2
	e = g
	goto b
dF:
	hG = eI & 3
	if base.F64_ge(bs, float64(0)) == 0 {
		goto dG
	}
	if 1 < uint32(hG) {
		goto p
	}
	if base.F64_lt(bs, float64(1.073741824e+09)) != 0 {
		h = c
		f = a2
		e = g
		goto b
	}
dH:
	pf = m.G5
	am = m.Env.PyObject_RichCompare(m, d, al, int32(4))
	a = m.M
	if am != 0 {
		goto dI
	}
	hR = 0
	hS = pf
	goto bk
dG:
	if hG == 0 {
		h = c
		f = a2
		e = g
		goto b
	}
	if base.F64_gt(bs, float64(-1.073741824e+09)) != 0 {
		goto p
	}
	goto dH
dI:
	pg = m.G11
	if am == pg {
		goto bl
	}
	ph = m.G12
	if am == ph {
		goto bl
	}
	pi = m.G5
	if am != pi {
		goto dJ
	}
bl:
	pj = m.G11
	df = base.B2i32(am == pj)
dK:
	hH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hH {
		bG = df
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hI
	if hI != 0 {
		bG = df
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bG = df
	goto t
dJ:
	pk = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	df = pk
	goto dK
dC:
	hJ = 3
	eK = bE & hJ
	hK = eJ & hJ
	if !(uint32(eK) <= uint32(hK)) {
		dg = -1
		goto s
	}
	if !(uint32(hK) <= uint32(eK)) {
		dg = 1
		goto s
	}
	hL = 3
	hM = int32(uint32(bE) >> (uint(hL) % 32))
	hN = (hM - int32(uint32(eJ)>>(uint(hL)%32))) * (1 - eK)
	if hN != 0 {
		dg = hN
		goto s
	}
	bF = hM
	goto dD
dz:
	hT = 0 - bH
	goto dA
dh:
	h1 = 0
	h2 = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	pB = m.G5
	if h2 < h1 {
		mR = ag
		dJ = pB
		mS = h1
		goto aY
	}
	h3 = h2
	goto di
dj:
	pC = m.G5
	dj = 0
	ah = Fn8709(m, c, dj, dj)
	a = m.M
	if ah == dj {
		K = c
		L = dj
		v = pC
		N = g
		O = d
		P = di
		goto c
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h6 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = h6 + 1
dL:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = h7
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = m.Env.PyObject_VectorcallMethod(m, pE, b+224, int32(-2147483647), h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if h8 < 1073741824 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
ae:
	pF = m.G5
	if ai != 0 {
		goto dN
	}
	K = c
	L = 0
	v = pF
	N = g
	O = d
	P = di
	goto c
dM:
	eR = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eR
	if eR == 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ia = eR
dP:
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto ae
dO:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9
	goto dP
dN:
	pG = m.G11
	if ai == pG {
		goto bm
	}
	pH = m.G12
	if ai == pH {
		goto bm
	}
	pI = m.G5
	if ai != pI {
		goto dQ
	}
bm:
	pJ = m.G11
	ie = base.B2i32(ai == pJ)
dR:
	ig = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ig {
		goto bn
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ih
	if ih != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bn:
	if ie != 0 {
		goto dS
	}
	h = c
	f = 0
	e = g
	goto b
dQ:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	pK = m.G5
	if id < ic {
		mR = ai
		dJ = pK
		mS = ic
		goto aY
	}
	ie = id
	goto dR
dS:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if eS == 0 {
		goto bi
	}
	pL = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if pL == 0 {
		goto bi
	}
	eT = 0
	ij = 608
	eU = m.G5
	bI = m.Env.PySlice_New(m, eU, d, eU)
	a = m.M
	if bI == eT {
		K = c
		L = eT
		v = eU
		N = g
		O = d
		P = ij
		goto c
	}
	pM = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	V = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, c, bI)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ik {
		goto bo
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = il
	if il != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	pN = m.G5
	if V == 0 {
		K = c
		L = eT
		v = pN
		N = g
		O = d
		P = ij
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pO = m.G20
	if im == pO {
		goto dT
	}
	pP = m.G21
	if im != pP {
		goto dU
	}
dT:
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if in <= 1073741823 {
		goto dV
	}
	s = V
	bJ = 0
	do = 0
af:
	W = 0
	a3 = do
dW:
	if bJ != 0 {
		goto dX
	}
	pU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pV = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pU != pV {
		goto dY
	}
	if iv <= a3 {
		goto u
	}
	pW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(pW+a3<<2)))
	iw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if iw < 1073741824 {
		iy = iw
		eY = eW
		goto bp
	}
	eZ = eW
bq:
	aH = eZ
	iR = a3 + 1
dZ:
	if W == 0 {
		goto ag
	}
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		goto ag
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	iU = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[66])))
	e4 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[82])))
	p7 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, p6, e4, p7)
	a = m.M
	if bK == 0 {
		goto d0
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iV {
		a6 = bK
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = iV + 1
	a6 = bK
br:
	iY = 0
	iZ = m.Env.PySequence_Contains(m, a6, aH)
	a = m.M
	qd = m.G5
	if iY <= iZ {
		goto d1
	}
	b9 = c
	ca = a6
	cb = aH
	cc = s
	cd = iY
	ce = g
	cf = 609
	cg = qd
	goto h
bs:
	if 1073741823 < eV {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	iu = eV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iu
	if iu != 0 {
		s = dl
		bJ = dm
		do = dn
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	s = dl
	bJ = dm
	do = dn
	goto af
dU:
	pQ = m.G5
	iq = 0
	ir = 608
	dk = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if dk != 0 {
		goto d2
	}
	is = 0
	fE = c
	fF = V
	fG = is
	fH = iq
	fI = g
	fJ = ir
	ch = pQ
	fK = is
	goto aa
dV:
	io = in + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	ip = 0
	eV = io
	dl = V
	dm = ip
	dn = ip
	goto bs
d2:
	pR = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	pS = m.G5
	if it == 0 {
		fE = c
		fF = V
		fG = dk
		fH = iq
		fI = g
		fJ = ir
		ch = pS
		fK = 0
		goto aa
	}
	pT = *(*int32)(unsafe.Add(a, uint32(V)))
	eV = pT
	dl = dk
	dm = it
	dn = -1
	goto bs
bt:
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
	h = i4
	f = i5
	e = i7
	goto b
d3:
	i2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i2 {
		h = c
		f = aH
		e = g
		goto b
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i3
	if i3 != 0 {
		h = c
		f = aH
		e = g
		goto b
	}
	i4 = c
	i5 = aH
	i6 = s
	i7 = g
	goto bt
u:
	iB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iB {
		goto bu
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iC
	if iC != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bu:
	a4 = 0
	af = Fn8745(m, c, a4, a4, a4, b+268, a4, a4, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = af
	p0 = m.G5
	if af == a4 {
		iQ = p0
		goto bv
	}
	iD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = iD + 1
d4:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iE
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = af
	bk = m.Env.PyObject_VectorcallMethod(m, p2, b+224, int32(-2147483647), iE)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iF {
		goto ah
	}
	e1 = iF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e1
	if e1 != 0 {
		iH = e1
		goto d5
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iG {
		goto ah
	}
	iH = iG
d5:
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iI
	if iI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ah:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iJ
	p3 = m.G5
	if bk == iJ {
		iQ = p3
		goto bv
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[84])))
	bl = Fn8746(m, d, p5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	e2 = m.G5
	if bl != 0 {
		goto d6
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = bk
	aS = 0
	aT = g
	aU = d
	aV = 612
	aW = e2
	aX = e2
	aY = e2
	aZ = W
	goto f
dX:
	iz = m.T0[bJ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if iz != 0 {
		aH = iz
		iR = a3
		goto dZ
	}
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto u
	}
	pX = m.G37
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	e0 = m.G5
	pZ = Fn8577(m, iA, pY)
	a = m.M
	if pZ != 0 {
		goto d7
	}
	aN = i
	aO = c
	aP = b
	aQ = l
	aR = s
	aS = 0
	aT = g
	aU = d
	aV = 608
	aW = e0
	aX = e0
	aY = e0
	aZ = W
	goto f
bp:
	*(*int32)(unsafe.Add(a, uint32(eY))) = iy + 1
	eZ = eY
	goto bq
dY:
	if iv <= a3 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(s+16+a3<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ix {
		eZ = eX
		goto bq
	}
	iy = ix
	eY = eX
	goto bp
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
bv:
	K = c
	L = W
	v = iQ
	N = g
	O = d
	P = 612
	goto c
d6:
	a5 = 0
	e3 = m.G5
	dp = Fn8745(m, c, a5, a5, b+264, a5, a5, a5, a5)
	a = m.M
	if dp == 0 {
		mB = c
		mC = l
		mD = g
		mE = 612
		mF = a5
		mG = e3
		mH = bl
		mI = bk
		mJ = e3
		mK = e3
		mL = W
		goto a2
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iK {
		goto bw
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iL
	if iL != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto bx
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iN
	if iN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bx:
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(iO <= 1073741823) {
		h = dp
		f = W
		e = bk
		goto b
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iP
	if iP != 0 {
		h = dp
		f = W
		e = bk
		goto b
	}
	i4 = dp
	i5 = W
	i6 = c
	i7 = bk
	goto bt
d0:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d8
	}
	p8 = m.G15
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.G5
	qb = m.Env.PyErr_GivenExceptionMatches(m, iW, p9)
	a = m.M
	if qb == 0 {
		dI = qa
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	qc = m.G5
	iX = Fn8562(m, e4)
	a = m.M
	if iX == 0 {
		dI = qc
		goto aZ
	}
	a6 = iX
	goto br
d1:
	i0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i0 {
		goto by
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = i1
	if i1 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	if iZ != 0 {
		W = aH
		a3 = iR
		goto dW
	}
	goto d3
dl:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[85])))
	qm = m.G5
	X = m.T0[ja].(func(*base.Module, int32, int32) int32)(m, h, ql)
	a = m.M
	if X == 0 {
		K = h
		L = f
		v = qm
		N = e
		O = d
		P = 613
		goto c
	}
	qn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[86])))
	qo = m.G5
	if bL != qo {
		goto d9
	}
	qp = m.G5
	if X != qp {
		goto v
	}
	bM = 1
w:
	jg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jg {
		goto bz
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jh
	if jh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bz:
	qB = m.G5
	if bM != 0 {
		goto ea
	}
	n = qB
	x = h
	goto a8
eb:
	qA = m.Env.PyUnicode_Equal(m, X, bL)
	a = m.M
	bM = base.B2i32(qA != 0)
	goto w
v:
	qt = m.G5
	jb = 613
	an = m.Env.PyObject_RichCompare(m, X, bL, int32(2))
	a = m.M
	if an != 0 {
		goto ec
	}
	jc = 0
	b9 = h
	ca = X
	cb = f
	cc = jc
	cd = jc
	ce = e
	cf = jb
	cg = qt
	goto h
d9:
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qq = m.G27
	if e5 == qq {
		goto v
	}
	qr = m.G26
	if e5 != qr {
		goto ed
	}
	if X != bL {
		goto v
	}
	bM = 1
	goto w
ed:
	qs = m.G10
	if e5 != qs {
		goto v
	}
	if X != bL {
		goto eb
	}
	bM = 1
	goto w
ec:
	qu = m.G11
	if an == qu {
		goto bA
	}
	qv = m.G12
	if an == qv {
		goto bA
	}
	qw = m.G5
	if an != qw {
		goto ee
	}
bA:
	qx = m.G11
	e6 = base.B2i32(an == qx)
ef:
	jd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bB:
	jf = 0
	qz = m.G5
	if jf <= e6 {
		bM = e6
		goto w
	}
	mN = X
	mO = jf
	mP = jb
	mQ = qz
	goto a0
ee:
	qy = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	e6 = qy
	goto ef
ea:
	ji = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[66])))
	e7 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[87])))
	qD = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, qC, e7, qD)
	a = m.M
	if bN == 0 {
		goto eg
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jj {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jj + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bN
	aI = bN
	goto a9
eg:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto bC
	}
	qE = m.G15
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = m.Env.PyErr_GivenExceptionMatches(m, jk, qF)
	a = m.M
	if qG != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	qH = m.G5
	K = h
	L = f
	v = qH
	N = e
	O = d
	P = 614
	goto c
bC:
	e8 = Fn8562(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	qI = m.G5
	if e8 != 0 {
		aI = e8
		goto a9
	}
	mM = qI
	goto a1
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
ds:
	dq = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jl {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jl + 1
ej:
	jm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jm {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jm + 1
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dq
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto bD
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bD:
	jp = 3
	bm = e9
	bO = dq
	jq = b + 224
	goto dt
be:
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	T = jU
	bn = jV
	goto r
el:
	jO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jO {
		goto bE
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jP
	if jP != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	q8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(q8)+112))
	ao = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
	if ao != 0 {
		goto em
	}
	l8 = 0
	goto a6
bF:
	jN = 0
	b9 = h
	ca = r
	cb = f
	cc = jN
	cd = jN
	ce = e
	cf = 614
	cg = jM
	goto h
dv:
	q7 = m.G5
	Y = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if Y != 0 {
		goto el
	}
	jM = q7
	goto bF
bc:
	*(*int32)(unsafe.Add(a, uint32(fd))) = jI + 1
	bS = jJ
	bT = fd
	goto bd
en:
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bR
	jG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jG {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = jG + 1
eo:
	fc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	jH = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741824 <= jH {
		bS = bR
		bT = fc
		goto bd
	}
	jI = jH
	jJ = bR
	fd = fc
	goto bc
bb:
	if bQ < 3 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	qX = m.G1
	qY = m.G38
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.Env.PyErr_Format(m, qZ, qX+88972, b+144)
	a = m.M
	q1 = m.G5
	jM = q1
	goto bF
du:
	jC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jC == 2 {
		goto en
	}
	bQ = jC
	goto bb
ep:
	fb = 0
	q2 = m.G5
	jD = 614
	if bQ < fb {
		mN = r
		mO = fb
		mP = jD
		mQ = q2
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	jE = m.G1
	if bQ == 1 {
		goto eq
	}
	jF = 18628
er:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jE + jF
	q3 = m.G38
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	q5 = m.Env.PyErr_Format(m, q4, jE+37992, b+160)
	a = m.M
	q6 = m.G5
	b9 = h
	ca = r
	cb = f
	cc = 0
	cd = fb
	ce = e
	cf = jD
	cg = q6
	goto h
eq:
	jF = 89434
	goto er
em:
	bU = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if bU == 0 {
		l8 = 1
		goto a6
	}
	jQ = 0
	q9 = m.T0[fe].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	ra = Fn8715(m, q9, 2)
	a = m.M
	ff = m.G5
	if !(jQ <= ra) {
		ck = i
		cl = h
		cm = l
		cn = Y
		co = e
		cp = d
		cq = 614
		cr = jQ
		cs = ff
		ba = ao
		ct = bU
		cu = ff
		cv = ff
		cw = f
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jR {
		T = ao
		bn = bU
		goto r
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jS
	if jS != 0 {
		T = ao
		bn = bU
		goto r
	}
	jT = Y
	jU = ao
	jV = bU
	goto be
bh:
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[78])))
	j9 = m.Env.PySequence_Contains(m, T, rz)
	a = m.M
	rA = m.G5
	ka = 618
	if j9 < 0 {
		U = rA
		ab = ka
		goto d
	}
	if j9 != 1 {
		goto x
	}
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[79])))
	kb = m.Env.PySequence_Contains(m, T, rC)
	a = m.M
	rD = m.G5
	if kb < 0 {
		U = rD
		ab = ka
		goto d
	}
	if kb != 1 {
		goto x
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[88])))
	ap = Fn8538(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ap
	rG = m.G5
	kc = 619
	if ap == 0 {
		U = rG
		ab = kc
		goto d
	}
	rH = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	rI = m.G28
	if rH == rI {
		goto es
	}
	bW = ap
	kh = -2147483647
	fi = 0
	ki = ev
et:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fi
	dt = Fn8545(m, bW, ki, kh)
	a = m.M
	Fn8517(m, fi)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kj {
		goto bG
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kk
	if kk != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bG:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kl
	rJ = m.G5
	if dt == kl {
		U = rJ
		ab = kc
		goto d
	}
	km = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	n = T
	x = bn
	goto a8
es:
	ds = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < kd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = kd + 1
eu:
	ke = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ke {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ke + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	kf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kf {
		goto bH
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kg
	if kg != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bH:
	bW = ds
	kh = 2
	fi = fh
	ki = b + 224
	goto et
ai:
	mt = x
	mu = fB
	mv = fC
	mw = fD
	mx = n
	my = t
	mz = dB
	mA = dB
	goto a3
bI:
	s7 = m.G5
	s8 = m.G11
	fB = s8
	fC = l6
	fD = l7
	dB = s7
	goto ai
bJ:
	dN = i
	dO = x
	dP = a8
	dQ = b
	dR = l5
	dS = kR
	dT = 0
	dU = e
	dV = d
	dW = 621
	dX = n
	dY = fA
	dZ = fA
	d0 = f
	goto T
y:
	aN = i
	aO = o
	aP = b
	aQ = l
	aR = u
	aS = dy
	aT = e
	aU = d
	aV = dz
	aW = n
	aX = dA
	aY = p
	aZ = f
	goto f
bK:
	lY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lY {
		goto bL
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lZ
	if lZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bL:
	l4 = 623
	s6 = Fn8717(m)
	a = m.M
	if s6 == 0 {
		goto ew
	}
	dD = o
	dE = p
	dF = l4
	dG = n
	dH = aq
	goto ab
bM:
	s4 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	s5 = m.G28
	if s4 == s5 {
		goto ex
	}
	b8 = aK
	bq = 0
	lK = -2147483647
	lL = ev
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bq
	dx = Fn8545(m, b8, lL, lK)
	a = m.M
	if bq == 0 {
		goto aj
	}
	lM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lM {
		goto aj
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lN
	if lN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aj:
	lO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lO {
		goto bN
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lP
	if lP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if dx != 0 {
		goto ez
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	lE = m.G1
	if a8 != 0 {
		goto eB
	}
	lF = 18628
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lE + lF
	sZ = m.G38
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, lE+37992, b+128)
	a = m.M
	s2 = m.G5
	s3 = m.G11
	l5 = s3
	fA = s2
	goto bJ
dq:
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[89])))
	ko = m.Env.PySequence_Contains(m, x, rM)
	a = m.M
	rN = m.G11
	kp = m.G5
	if !(0 <= ko) {
		y = i
		z = x
		A = b
		B = f
		C = kp
		D = e
		E = d
		F = 620
		G = kp
		H = n
		I = rN
		goto a
	}
	rO = m.G5
	if ko != 1 {
		o = x
		p = rO
		goto q
	}
	rP = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[90])))
	rQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if kr == 0 {
		goto eD
	}
	rR = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, x, kq)
	a = m.M
	a7 = rR
eE:
	rT = m.G11
	ks = m.G5
	if a7 != 0 {
		goto eF
	}
	y = i
	z = x
	A = b
	B = f
	C = ks
	D = e
	E = d
	F = 621
	G = ks
	H = n
	I = rT
	goto a
eD:
	rS = m.Env.PyObject_GetAttr(m, x, kq)
	a = m.M
	a7 = rS
	goto eE
eF:
	kt = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[91])))
	t = Fn8548(m, a7, rV, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = t
	rW = m.G11
	rX = m.G5
	if t != 0 {
		goto eG
	}
	kS = a7
	kT = rW
	kU = 0
	kV = kt
	kW = 621
	fr = rX
eH:
	at = i
	au = x
	av = kS
	aw = b
	ax = kT
	ay = kU
	az = kV
	aA = e
	aB = d
	aC = kW
	aD = n
	aE = fr
	aF = fr
	aG = f
	goto e
z:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kZ {
		goto bO
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = k0
	if k0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	sk = m.G5
	k1 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < k1 {
		o = bo
		p = bp
		goto q
	}
	sl = m.G5
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = k2
	if k2 != 0 {
		o = bo
		p = bp
		goto q
	}
	sm = m.G5
	m.Env.X_Py_Dealloc(m, sm)
	a = m.M
	o = bo
	p = bp
	goto q
eI:
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		bo = a8
		bp = bY
		goto z
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		bo = a8
		bp = bY
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bo = a8
	bp = bY
	goto z
eG:
	ku = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ku {
		goto bP
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kv
	if kv != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bP:
	kw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rY = m.G21
	if kw == rY {
		goto eJ
	}
	rZ = m.G20
	if kw != rZ {
		goto eK
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kx != 2 {
		bX = kx
		goto bQ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kz {
		kA = ky
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = kz + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	kA = r0
eL:
	fj = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(fj)))
	if kB <= 1073741823 {
		kI = kB
		kJ = du
		fm = fj
		goto bR
	}
	fn = du
	fo = fj
bS:
	kK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kK {
		goto bT
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kL
	if kL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	bo = fn
	bp = fo
	goto z
eK:
	sa = m.G5
	sb = m.G11
	Z = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Z != 0 {
		goto eM
	}
	fB = sb
	fC = 621
	fD = 0
	dB = sa
	goto ai
bR:
	*(*int32)(unsafe.Add(a, uint32(fm))) = kI + 1
	fn = kJ
	fo = fm
	goto bS
eN:
	dv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	kG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kG {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kG + 1
eO:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741824 <= kH {
		fn = dv
		fo = fl
		goto bS
	}
	kI = kH
	kJ = dv
	fm = fl
	goto bR
bQ:
	if bX < 3 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	r1 = m.G1
	r2 = m.G38
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, r1+88972, b+96)
	a = m.M
	l6 = 621
	l7 = 0
	goto bI
eJ:
	kC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if kC == 2 {
		goto eN
	}
	bX = kC
	goto bQ
eP:
	fk = 0
	kD = 621
	r5 = m.G5
	r6 = m.G11
	if bX < fk {
		fB = r6
		fC = kD
		fD = fk
		dB = r5
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bX
	kE = m.G1
	if bX == 1 {
		goto eQ
	}
	kF = 18628
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kE + kF
	r7 = m.G38
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_Format(m, r8, kE+37992, b+112)
	a = m.M
	l6 = kD
	l7 = fk
	goto bI
eQ:
	kF = 89434
	goto eR
eM:
	kM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kM {
		goto bU
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kN
	if kN != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bU:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fp
	sc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	a8 = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if a8 == fp {
		kO = fp
		goto eS
	}
	bY = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if bY != 0 {
		goto eT
	}
	kO = 1
eS:
	kP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kP {
		goto bV
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kQ
	if kQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bV:
	kR = 0
	sd = m.G5
	se = m.G11
	sf = Fn8717(m)
	a = m.M
	if sf == kR {
		goto eA
	}
	l5 = se
	fA = sd
	goto bJ
eT:
	sg = m.T0[fq].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	sh = Fn8715(m, sg, 2)
	a = m.M
	si = m.G11
	sj = m.G5
	if 0 <= sh {
		goto eI
	}
	kS = a8
	kT = si
	kU = bY
	kV = Z
	kW = 621
	fr = sj
	goto eH
dr:
	sq = m.G5
	if k3 == 1 {
		goto eU
	}
	ar = o
	as = sq
eV:
	lB = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[66])))
	fx = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[92])))
	sV = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, fx, sV)
	a = m.M
	if b7 == 0 {
		goto eW
	}
	lC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lC {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = lC + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	aK = b7
	goto bM
eU:
	sr = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[90])))
	ss = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if k5 == 0 {
		goto eY
	}
	st = m.T0[k5].(func(*base.Module, int32, int32) int32)(m, o, k4)
	a = m.M
	aJ = st
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aJ
	sv = m.G5
	if aJ != 0 {
		goto e0
	}
	y = i
	z = o
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 623
	G = sv
	H = n
	I = l
	goto a
eY:
	su = m.Env.PyObject_GetAttr(m, o, k4)
	a = m.M
	aJ = su
	goto eZ
e0:
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[93])))
	k6 = 0
	sy = m.G5
	u = Fn8548(m, aJ, sx, k6)
	a = m.M
	if u == 0 {
		mm = o
		mn = p
		mo = 623
		mp = k6
		mq = n
		mr = aJ
		ms = sy
		goto a4
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < k7 {
		goto bW
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = k8
	if k8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sz = m.G21
	if k9 == sz {
		goto e1
	}
	sA = m.G20
	if k9 != sA {
		goto e2
	}
	la = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if la != 2 {
		b0 = la
		goto bX
	}
	lb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lc {
		ld = lb
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lc + 1
	sB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ld = sB
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bZ
	fs = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	le = *(*int32)(unsafe.Add(a, uint32(fs)))
	if le <= 1073741823 {
		ll = le
		fv = fs
		lm = bZ
		goto bY
	}
	b2 = fs
	b3 = bZ
bZ:
	ln = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ln {
		b5 = b2
		b6 = b3
		goto A
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lo
	if lo == 0 {
		lu = b2
		lv = b3
		lw = u
		goto b0
	}
	b5 = b2
	b6 = b3
A:
	lx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lx {
		goto b1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	sR = m.G5
	lz = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < lz {
		goto b2
	}
	sS = m.G5
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = lA
	if lA != 0 {
		goto b2
	}
	sT = m.G5
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
b2:
	ar = b6
	as = b5
	goto eV
b0:
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
	b5 = lu
	b6 = lv
	goto A
e2:
	sM = m.G5
	aa = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aa != 0 {
		goto e4
	}
	dy = 0
	dz = 623
	dA = sM
	goto y
bY:
	*(*int32)(unsafe.Add(a, uint32(fv))) = ll + 1
	b2 = fv
	b3 = lm
	goto bZ
e5:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b1
	lj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lj {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = lj + 1
e6:
	fu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741824 <= lk {
		b2 = fu
		b3 = b1
		goto bZ
	}
	ll = lk
	fv = fu
	lm = b1
	goto bY
bX:
	if b0 < 3 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	sC = m.G1
	sD = m.G38
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_Format(m, sE, sC+88972, b+48)
	a = m.M
	sG = m.G5
	dy = 0
	dz = 623
	dA = sG
	goto y
e1:
	lf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if lf == 2 {
		goto e5
	}
	b0 = lf
	goto bX
e7:
	ft = 0
	lg = 623
	sH = m.G5
	if b0 < ft {
		dy = ft
		dz = lg
		dA = sH
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	lh = m.G1
	if b0 == 1 {
		goto e8
	}
	li = 18628
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lh + li
	sI = m.G38
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	sK = m.Env.PyErr_Format(m, sJ, lh+37992, b+64)
	a = m.M
	sL = m.G5
	dy = ft
	dz = lg
	dA = sL
	goto y
e8:
	li = 89434
	goto e9
e4:
	lp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lp {
		goto b3
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lq
	if lq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b3:
	sN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(sN)+112))
	aq = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aq
	if aq == 0 {
		lX = 0
		goto bK
	}
	b4 = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if b4 == 0 {
		lX = 1
		goto bK
	}
	lr = 0
	sO = m.T0[fw].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	sP = Fn8715(m, sO, 2)
	a = m.M
	sQ = m.G5
	if !(lr <= sP) {
		ck = i
		cl = o
		cm = l
		cn = aa
		co = e
		cp = d
		cq = 623
		cr = b4
		cs = n
		ba = aq
		ct = lr
		cu = sQ
		cv = p
		cw = f
		goto g
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ls {
		b5 = b4
		b6 = aq
		goto A
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lt
	if lt != 0 {
		b5 = b4
		b6 = aq
		goto A
	}
	lu = b4
	lv = aq
	lw = aa
	goto b0
eW:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD == 0 {
		goto b4
	}
	sW = m.G15
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, lD, sX)
	a = m.M
	if sY != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
b4:
	fy = Fn8562(m, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fy
	if fy != 0 {
		aK = fy
		goto bM
	}
	y = i
	z = ar
	A = b
	B = f
	C = p
	D = e
	E = d
	F = 624
	G = as
	H = n
	I = l
	goto a
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
eB:
	lF = 89434
	goto eC
ex:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lG {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lG + 1
fb:
	lH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lH {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = lH + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dw
	lI = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lI {
		goto b5
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lJ
	if lJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b5:
	b8 = dw
	bq = fz
	lK = 2
	lL = b + 224
	goto ey
ez:
	lQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lQ {
		goto b6
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lR
	if lR != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
b6:
	a9 = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if a9 == 0 {
		y = i
		z = ar
		A = b
		B = f
		C = p
		D = e
		E = d
		F = 625
		G = as
		H = n
		I = l
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = e
	lT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lT {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = lT + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = n
	lU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lU {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = lU + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = ar
	lV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lV {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lV + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(a9)+28)) = as
	lW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lW {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = lW + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(a9)+32)) = p
	cK = i
	cL = ar
	cM = a9
	a0 = b
	cN = f
	cO = p
	cP = e
	cQ = d
	cR = as
	cS = n
	ec = l
	goto ao
ew:
	mc = o
	md = p
	me = base.B2i32(aq == 0)
	mf = l4
	mg = n
	mh = aq
	mi = lX
	goto a5
dp:
	mc = h
	md = dC
	me = base.B2i32(ao == 0)
	mf = mb
	mg = dC
	mh = ao
	mi = l8
	goto a5
dn:
	mk = 18628
	goto do
dm:
	mm = dD
	mn = dE
	mo = dF
	mp = 0
	mq = dG
	mr = dH
	ms = ml
	goto a4
}
func Fn9791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var i, kF, b, c5, c6, kG, c7, kH, kI, kJ, kK, ao, bU, c8, c9, kL int32
	var da, kM, kN, kO, kP, kQ, db, kR, dc, kS, ap, dd, kT, de, kU, df int32
	var kV, kW, kX, aq, bV, dg, dh, kY, di, kZ, k0, k1, dj, k2, k3, k4 int32
	var k5, k6, dk, k7, dl, k8, ar, dm, k9, dn, la, do, lb, lc, ld, as int32
	var bW, dp, dq, le, dr, lf, lg, lh, li, lj, ds, lk, dt, ll, at, du int32
	var lm, dv, dw, ln, dx, lo, lp, lq, lr, au, bX, dy, dz, ls, dA, lt int32
	var lu, lv, lw, lx, dB, ly, dC, lz, av, dD, lA, dE, aw, dF, dG, bY int32
	var bZ, lB, lC, lD, lE, b0, bh, b1, dH, dI, dJ, bi, dK, dL, dM, dN int32
	var lF, b2, lG, ax, dO, dP, lH, lI, lJ, dQ, b3, E, lK, lL, bj, bk int32
	var dR, dS, dT, dU, ay, Z, dV, dW, lM, dX, dY, dZ, d0, d1, bl, d2 int32
	var d3, d4, lN, d5, lO, d6, lP, lQ, d7, d8, lR, d9, lS, ea, lT, lU int32
	var lV, lW, eb, ec, ed, ee, ef, lX, eg, lY, lZ, eh, ei, bm, l8, ej int32
	var l9, ek, ma, mb, el, em, b4, en, eo, ep, bn, mc, eq, md, er, me int32
	var mf, es, et, b5, eu, ev, ew, mg, ex, mh, ey, mi, mj, ez, eA, mk int32
	var eB, ml, eC, mm, mn, eD, eE, mo, eF, mp, eG, mq, mr, eH, eI, ms int32
	var eJ, mt, eK, mu, mv, mw, mx, eL, eM, eN, eO, eP, my, eQ, mz, mA int32
	var eR, eS, mB, eT, mC, eU, mD, mE, eV, eW, mF, eX, mG, eY, mH, mI int32
	var eZ, e0, mJ, e1, mK, e2, mL, mM, w, mN, mO, mP, mQ, e3, e4, mR int32
	var e5, bo, e6, e7, e8, mS, e9, mT, mU, mV, mW, az, b6, fa, fb, mX int32
	var fc, mY, mZ, m0, m1, m2, fd, m3, fe, m4, aA, ff, fg, m5, fh, fi int32
	var bp, m6, m7, m8, m9, b7, fj, bq, b8, fk, fl, fm, na, nb, aB, nc int32
	var fn, nd, fo, ne, nf, N, b9, fp, fq, fr, fs, ft, fu, fv, ng, nh int32
	var F, ni, fw, nj, fx, nk, nl, q, fy, fz, fA, nm, nn, ca, br, fB int32
	var fC, fD, fE, fF, aC, fG, no, cb, np, fH, fI, cc, fJ, fK, c, nq int32
	var nr, ns, bs, nt, bt, nu, fL, nv, nw, fM, fN, nx, fO, ny, fP, nz int32
	var nA, fQ, cd, f, G, fR, fS, nB, nC, nD, fT, fU, nE, nF, nG, fV int32
	var fW, nH, nI, nJ, fX, fY, nK, nL, nM, fZ, f0, nN, nO, nP, f1, f2 int32
	var nQ, nR, nS, ce, f3, nT, nU, nV, cf, x, aD, nW, nX, aE, nY, nZ int32
	var f4, n0, f5, n1, n2, r, cg, f6, f7, f8, n3, n4, aa, ab, f9, ga int32
	var ch, gb, gc, aF, bu, bv, O, P, gd, ge, ci, n5, gf, n6, gg, n7 int32
	var n8, gh, gi, gj, gk, cj, n9, oa, ob, bw, oc, bx, od, oe, of, og int32
	var oh, gl, gm, ck, gn, gp, cl, gq, gr, cm, gs, gt, gu, oi, oj, ok int32
	var ol, om, on, oo, op, cn, by, oq, or, os, ot, gv, ou, ov, gw, gx int32
	var ow, gy, ox, gz, oy, oz, gA, co, oA, oB, oC, bz, gB, oD, gC, oE int32
	var gD, oF, oG, gE, gF, cp, gG, gH, s, gI, t, gJ, gK, gL, gM, oH int32
	var gN, oI, oJ, gO, gP, gQ, oK, oL, H, oM, gR, oN, gS, oO, oP, cq int32
	var gT, gU, gV, cr, oQ, oR, ac, cs, gW, gX, ct, cu, gY, gZ, bA, bB int32
	var aG, g0, bC, Q, g1, g2, cv, oS, g3, oT, g4, oU, oV, g5, g6, g7 int32
	var g8, g9, oW, ha, oX, hb, oY, oZ, o0, o1, hc, hd, o2, he, o3, hf int32
	var o4, o5, o6, o7, hg, hh, cw, o8, hi, o9, pa, pb, pc, aH, cx, hj int32
	var hk, pd, hl, pe, pf, pg, ph, pi, hm, pj, hn, pk, aI, ho, hp, pl int32
	var hq, hr, hs, bD, pm, pn, aJ, po, ht, hu, cy, hv, hw, pp, hx, pq int32
	var pr, ps, pt, aK, cz, hy, hz, pu, hA, pv, pw, px, py, pz, hB, pA int32
	var hC, pB, aL, hD, hE, pC, hF, pD, pE, pF, hG, pG, cA, hH, pH, hI int32
	var pI, pJ, pK, aM, cB, hJ, hK, pL, hL, pM, pN, pO, pP, pQ, hM, pR int32
	var hN, pS, aN, hO, hP, pT, hQ, bE, hR, hS, hT, pU, hU, pV, hV, pW int32
	var pX, pY, pZ, hW, hX, aO, p0, hY, p1, hZ, p2, p3, y, h0, p4, h1 int32
	var cC, p5, p6, R, p7, h2, h3, h4, p8, h5, p9, h6, qa, qb, h7, h8 int32
	var h9, ia, aP, qc, ib, qd, ic, qe, qf, I, cD, id, qg, ie, qh, ig int32
	var qi, qj, S, qk, ql, qm, ih, aQ, ii, ij, cE, ik, il, cF, im, in int32
	var bF, qn, qo, qp, qq, z, qr, qs, io, qt, ip, qu, qv, qw, qx, qy int32
	var cG, bG, qz, A, qA, iq, qB, ir, qC, qD, ad, qE, qF, cH, cI, is int32
	var it, iu, iv, aR, iw, cJ, ix, T, iy, iz, iA, iB, qG, iC, qH, iD int32
	var qI, qJ, iE, iF, iG, iH, iI, iJ, iK, iL, qK, iM, qL, qM, iN, iO int32
	var qN, iP, qO, iQ, qP, qQ, qR, qS, iR, iS, qT, iT, qU, qV, qW, qX int32
	var aS, cK, iU, iV, qY, iW, qZ, q0, q1, q2, q3, iX, q4, iY, q5, aT int32
	var iZ, i0, q6, i1, q7, cL, q8, q9, ra, rb, rc, i2, U, i3, cM, rd int32
	var re, aU, rf, i4, i5, i6, rg, i7, rh, i8, ri, rj, B, cN, i9, rk int32
	var ja, rl, jb, rm, rn, ae, ro, rp, rq, jc, aV, rr, jd, je, jf, jg int32
	var jh, ji, jj, bH, rs, rt, ru, aW, rv, rw, rx, ry, af, jk, bI, jl int32
	var jm, aX, rz, bJ, rA, rB, aY, jn, ag, jo, ah, jp, aZ, bK, rC, rD int32
	var cO, rE, cP, jq, jr, J, cQ, js, rF, jt, rG, rH, ai, cR, rI, ju int32
	var rJ, jv, rK, rL, V, cS, jw, jx, rM, rN, jy, jz, jA, cT, jB, jC int32
	var jD, rO, jE, rP, jF, rQ, rR, rS, rT, jG, cU, rU, jH, rV, jI, rW int32
	var rX, p, cV, jJ, cW, rY, rZ, jK, jL, cX, jM, jN, jO, r0, bL, r1 int32
	var jP, r2, jQ, r3, r4, jR, jS, cY, jT, jU, bM, r5, r6, r7, r8, r9 int32
	var sa, C, D, sb, sc, sd, cZ, a0, se, sf, sg, jV, sh, jW, si, sj int32
	var sk, sl, sm, c0, jX, sn, jY, so, sp, sq, sr, jZ, j0, ss, st, su int32
	var sv, c1, sw, sx, sy, sz, sA, sB, c2, sC, sD, K, L, sE, sF, sG int32
	var u, v, sH, c3, sI, sJ, sK, c4, j1, sL, j2, sM, sN, a1, j3, sO int32
	var j4, sP, j5, sQ, sR, sS, sT, j6, j7, sU, sV, a2, j8, j9, bN, sW int32
	var sX, sY, sZ, bO, s0, s1, s2, s3, bP, s4, s5, ka, kb, kc, kd, g int32
	var h, ke, kf, kg, d, e, kh, j, k, l, n, o, bQ, ki, kj, a3 int32
	var a4, a5, a6, a7, kk, kl, W, X, Y, aj, ak, al, am, an, bR, km int32
	var kn, ko, kp, kq, a8, a9, ba, bb, bc, bS, kr, ks, bT, kt, ku, kv int32
	var bd, kw, be, bf, bg, kx, ky, kz, kA, kB, kC, kD, kE int32
	i = 0
	kF = m.G0
	b = kF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c5 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c5 + 1
a2:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
a3:
	kG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	if l2 == c7 {
		goto c
	}
	kH = m.G5
	if l2 == kH {
		goto a4
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kJ = m.G10
	if kI != kJ {
		goto a5
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kK != 1 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bU = ao & 32
	c8 = int32(uint32(ao)>>2) & 7
	if c8 == 1 {
		goto a6
	}
	if c8 != 2 {
		goto a7
	}
	if bU == 0 {
		goto a8
	}
	if ao&64 != 0 {
		goto a9
	}
	c9 = 28
ba:
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+c9))))
	ap = kL
l:
	if ap != 114 {
		goto z
	}
c:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dK {
		goto R
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dL
	if dL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
bb:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dM
	dN = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[95])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96])))
	lG = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, lF, b2, lG)
	a = m.M
	if ax == dM {
		goto bc
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dO {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dO + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	E = ax
be:
	lK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lL = m.G28
	if lK == lL {
		goto bf
	}
	ay = E
	Z = 0
	dV = b + 4
	dW = -2147483647
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	lM = Fn9476(m, ay, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lM
	if Z == 0 {
		goto A
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dX {
		goto A
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dY
	if dY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d0 {
		goto S
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d1
	if d1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bl != 0 {
		goto bh
	}
	W = 0
	X = dZ
	Y = 1455
h:
	aj = l1
	ak = W
	al = 0
	am = X
	an = Y
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bR == 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	km = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < km {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kn
	if kn != 0 {
		a8 = aj
		a9 = ak
		ba = al
		bb = am
		bc = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a8 = aj
	a9 = ak
	ba = al
	bb = am
	bc = an
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto B
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kr {
		goto B
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ks
	if ks != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
B:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bT == 0 {
		goto C
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kt {
		goto C
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ku
	if ku != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
C:
	kv = m.G1
	Fn9467(m, kv+67412, bc, kv+2593)
	a = m.M
	bd = a8
	kw = 0
	be = a9
	bf = ba
	bg = bb
bi:
	if bg == 0 {
		goto D
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kx {
		goto D
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ky
	if ky != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
D:
	if be == 0 {
		goto E
	}
	kz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kz {
		goto E
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kA
	if kA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	if bf == 0 {
		goto F
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kB {
		goto F
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kC
	if kC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
F:
	if bd == 0 {
		goto G
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kD {
		goto G
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = kE
	if kE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	m.G0 = b + 64
	return kw
U:
	kq = 0
	a8 = l1
	a9 = kq
	ba = ko
	bb = kq
	bc = kp
	goto m
V:
	kl = 0
	W = kl
	X = kl
	Y = kk
	goto h
i:
	aj = a7
	ak = a3
	al = a4
	am = a5
	an = a6
	goto T
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ki {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kj
	if kj != 0 {
		a3 = j
		a4 = k
		a5 = l
		a6 = n
		a7 = o
		goto i
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	a3 = j
	a4 = k
	a5 = l
	a6 = n
	a7 = o
	goto i
a:
	kh = 0
	j = kh
	k = d
	l = kh
	n = e
	o = l1
	goto d
n:
	d = bi
	e = 1452
	goto a
o:
	dw = 0
	ln = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[97])))
	if l2 == dx {
		aw = dw
		goto p
	}
	lo = m.G5
	if l2 != lo {
		goto bj
	}
	aw = 1
p:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dF {
		goto W
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dG
	if dG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
W:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	if aw == bY {
		goto bb
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lC
	lD = m.G38
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	b0 = Fn9476(m, lE, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b0
	Fn9445(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	if b0 != 0 {
		goto bk
	}
	ko = bY
	kp = 1453
	goto U
H:
	la = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[99])))
	if l2 == do {
		goto c
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lc = m.G10
	if lb != lc {
		goto bl
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ld != 1 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bW = as & 32
	dp = int32(uint32(as)>>2) & 7
	if dp == 1 {
		goto bm
	}
	if dp != 2 {
		goto bn
	}
	if bW == 0 {
		goto bo
	}
	if as&64 != 0 {
		goto bp
	}
	dq = 28
bq:
	le = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dq))))
	at = le
q:
	if at == 120 {
		goto c
	}
	goto o
br:
	dm = 0
	k9 = m.Env.PyObject_RichCompare(m, l2, df, int32(3))
	a = m.M
	dn = Fn9640(m, k9)
	a = m.M
	if dn < dm {
		bi = dm
		goto n
	}
	if dn == 0 {
		goto c
	}
	goto H
j:
	if ar == 119 {
		goto c
	}
	goto H
bs:
	if bV == 0 {
		goto bt
	}
	if aq&64 != 0 {
		goto bu
	}
	dk = 28
bv:
	dl = l2 + dk
bw:
	k8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	ar = k8
	goto j
bx:
	k5 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(k5))))
	ar = k6
	goto j
by:
	if bV == 0 {
		goto bz
	}
	if aq&64 != 0 {
		goto bA
	}
	dj = 28
bB:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dj))))
	ar = k2
	goto j
a4:
	di = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[100])))
	k0 = m.G5
	if kZ == k0 {
		goto c
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	if l2 == k1 {
		goto c
	}
	goto o
z:
	kU = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[100])))
	if l2 == df {
		goto c
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kW = m.G10
	if kV != kW {
		goto br
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if kX != 1 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bV = aq & 32
	dg = int32(uint32(aq)>>2) & 7
	if dg == 1 {
		goto by
	}
	if dg != 2 {
		goto bs
	}
	if bV == 0 {
		goto bx
	}
	if aq&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dh))))
	ar = kY
	goto j
a5:
	dd = 0
	kT = m.Env.PyObject_RichCompare(m, l2, c7, int32(3))
	a = m.M
	de = Fn9640(m, kT)
	a = m.M
	if de < dd {
		bi = dd
		goto n
	}
	if de == 0 {
		goto c
	}
	goto z
a7:
	if bU == 0 {
		goto bE
	}
	if ao&64 != 0 {
		goto bF
	}
	db = 28
bG:
	dc = l2 + db
bH:
	kS = *(*int32)(unsafe.Add(a, uint32(dc)))
	ap = kS
	goto l
a8:
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP))))
	ap = kQ
	goto l
a6:
	if bU == 0 {
		goto bI
	}
	if ao&64 != 0 {
		goto bJ
	}
	da = 28
bK:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+da))))
	ap = kM
	goto l
a9:
	c9 = 20
	goto ba
bI:
	kN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	ap = kO
	goto l
bJ:
	da = 20
	goto bK
bE:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dc = kR
	goto bH
bF:
	db = 20
	goto bG
bC:
	dh = 20
	goto bD
bz:
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	ar = k4
	goto j
bA:
	dj = 20
	goto bB
bt:
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dl = k7
	goto bw
bu:
	dk = 20
	goto bv
bl:
	du = 0
	lm = m.Env.PyObject_RichCompare(m, l2, do, int32(3))
	a = m.M
	dv = Fn9640(m, lm)
	a = m.M
	if dv < du {
		bi = du
		goto n
	}
	if dv == 0 {
		goto c
	}
	goto o
bn:
	if bW == 0 {
		goto bL
	}
	if as&64 != 0 {
		goto bM
	}
	ds = 28
bN:
	dt = l2 + ds
bO:
	ll = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = ll
	goto q
bo:
	li = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(li))))
	at = lj
	goto q
bm:
	if bW == 0 {
		goto bP
	}
	if as&64 != 0 {
		goto bQ
	}
	dr = 28
bR:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dr))))
	at = lf
	goto q
bp:
	dq = 20
	goto bq
bP:
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg))))
	at = lh
	goto q
bQ:
	dr = 20
	goto bR
bL:
	lk = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dt = lk
	goto bO
bM:
	ds = 20
	goto bN
bj:
	lp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lq = m.G10
	if lp != lq {
		goto bS
	}
	lr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if lr != 1 {
		goto bT
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bX = au & 32
	dy = int32(uint32(au)>>2) & 7
	if dy == 1 {
		goto bU
	}
	if dy != 2 {
		goto bV
	}
	if bX == 0 {
		goto bW
	}
	if au&64 != 0 {
		goto bX
	}
	dz = 28
bY:
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(l2+dz))))
	av = ls
r:
	if av == 97 {
		aw = dw
		goto p
	}
bT:
	aw = 1
	goto p
bS:
	dD = 0
	lA = m.Env.PyObject_RichCompare(m, l2, dx, int32(3))
	a = m.M
	dE = Fn9640(m, lA)
	a = m.M
	if dE < dD {
		bi = dD
		goto n
	}
	aw = dE
	goto p
bV:
	if bX == 0 {
		goto bZ
	}
	if au&64 != 0 {
		goto b0
	}
	dB = 28
b1:
	dC = l2 + dB
b2:
	lz = *(*int32)(unsafe.Add(a, uint32(dC)))
	av = lz
	goto r
bW:
	lw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(lw))))
	av = lx
	goto r
bU:
	if bX == 0 {
		goto b3
	}
	if au&64 != 0 {
		goto b4
	}
	dA = 28
b5:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l2+dA))))
	av = lt
	goto r
bX:
	dz = 20
	goto bY
b3:
	lu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	av = lv
	goto r
b4:
	dA = 20
	goto b5
bZ:
	ly = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	dC = ly
	goto b2
b0:
	dB = 20
	goto b1
bk:
	bh = 0
	Fn9517(m, b0, bh, bh, bh)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
X:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dJ
	W = dJ
	X = bh
	Y = 1453
	goto h
bc:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto Y
	}
	lH = m.G15
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, dP, lI)
	a = m.M
	if lJ != 0 {
		goto b6
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	d = dQ
	e = 1455
	goto a
Y:
	b3 = Fn9486(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	if b3 != 0 {
		E = b3
		goto be
	}
	d = 0
	e = 1455
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bf:
	bj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dR + 1
b7:
	dS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dS {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dS + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	dT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dT {
		goto Z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	ay = bk
	Z = bj
	dV = b
	dW = 2
	goto bg
bh:
	d2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d2 {
		goto aa
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aa:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	lN = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[101])))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if d6 == d4 {
		goto b9
	}
	lP = m.T0[d6].(func(*base.Module, int32, int32, int32) int32)(m, l0, d5, l4)
	a = m.M
	d7 = lP
ca:
	d8 = 0
	if d8 <= d7 {
		goto cb
	}
	d = d8
	e = 1457
	goto a
b9:
	lQ = m.Env.PyObject_SetAttr(m, l0, d5, l4)
	a = m.M
	d7 = lQ
	goto ca
cb:
	lR = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[102])))
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if ea == 0 {
		goto cc
	}
	lT = m.G12
	lU = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, l0, d9, lT)
	a = m.M
	eb = lU
cd:
	ec = 0
	if ec <= eb {
		goto ce
	}
	d = ec
	e = 1458
	goto a
cc:
	lV = m.G12
	lW = m.Env.PyObject_SetAttr(m, l0, d9, lV)
	a = m.M
	eb = lW
	goto cd
ce:
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[103])))
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[104])))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(lX)+76))
	if eg == 0 {
		goto cf
	}
	lY = m.T0[eg].(func(*base.Module, int32, int32, int32) int32)(m, l0, ef, ee)
	a = m.M
	eh = lY
cg:
	ei = 0
	if ei <= eh {
		goto ch
	}
	d = ei
	e = 1459
	goto a
cf:
	lZ = m.Env.PyObject_SetAttr(m, l0, ef, ee)
	a = m.M
	eh = lZ
	goto cg
ch:
	bm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	if bm == 0 {
		kk = 1460
		goto V
	}
	l8 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[105])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l9)+76))
	if ek == 0 {
		goto ci
	}
	ma = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, l0, ej, bm)
	a = m.M
	el = ma
cj:
	em = 0
	if em <= el {
		goto ck
	}
	d = em
	e = 1460
	goto a
ci:
	mb = m.Env.PyObject_SetAttr(m, l0, ej, bm)
	a = m.M
	el = mb
	goto cj
ck:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < en {
		goto ab
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = eo
	if eo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ab:
	ep = 0
	bn = m.Env.PyList_New(m, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	if bn == 0 {
		W = 0
		X = ep
		Y = 1461
		goto h
	}
	mc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[106])))
	md = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if er == 0 {
		goto cl
	}
	me = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, l0, eq, bn)
	a = m.M
	es = me
cm:
	et = 0
	if et <= es {
		goto cn
	}
	d = et
	e = 1461
	goto a
cl:
	mf = m.Env.PyObject_SetAttr(m, l0, eq, bn)
	a = m.M
	es = mf
	goto cm
cn:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eu = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eu {
		goto ac
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ev
	if ev != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ac:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ew
	mg = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[107])))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(mh)+76))
	if ey == ew {
		goto co
	}
	mi = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, l0, ex, l3)
	a = m.M
	ez = mi
cp:
	eA = 0
	if eA <= ez {
		goto cq
	}
	d = eA
	e = 1462
	goto a
co:
	mj = m.Env.PyObject_SetAttr(m, l0, ex, l3)
	a = m.M
	ez = mj
	goto cp
cq:
	mk = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[108])))
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(ml)+76))
	if eC == 0 {
		goto cr
	}
	mm = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, l0, eB, l5)
	a = m.M
	eD = mm
cs:
	eE = 0
	if eE <= eD {
		goto ct
	}
	d = eE
	e = 1463
	goto a
cr:
	mn = m.Env.PyObject_SetAttr(m, l0, eB, l5)
	a = m.M
	eD = mn
	goto cs
ct:
	mo = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[109])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(mp)+76))
	if eG == 0 {
		goto cu
	}
	mq = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, l0, eF, l2)
	a = m.M
	eH = mq
cv:
	eI = 0
	if eI <= eH {
		goto cw
	}
	d = eI
	e = 1464
	goto a
cu:
	mr = m.Env.PyObject_SetAttr(m, l0, eF, l2)
	a = m.M
	eH = mr
	goto cv
cw:
	ms = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[110])))
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(mt)+76))
	if eK == 0 {
		goto cx
	}
	mu = m.G5
	mv = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, l0, eJ, mu)
	a = m.M
	eL = mv
cy:
	eM = 0
	if eM <= eL {
		goto cz
	}
	d = eM
	e = 1465
	goto a
cx:
	mw = m.G5
	mx = m.Env.PyObject_SetAttr(m, l0, eJ, mw)
	a = m.M
	eL = mx
	goto cy
cz:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[111])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[112])))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(my)+76))
	if eQ == 0 {
		goto cA
	}
	mz = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eP, eO)
	a = m.M
	eR = mz
cB:
	eS = 0
	if eS <= eR {
		goto cC
	}
	d = eS
	e = 1466
	goto a
cA:
	mA = m.Env.PyObject_SetAttr(m, l0, eP, eO)
	a = m.M
	eR = mA
	goto cB
cC:
	mB = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[113])))
	mC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(mC)+76))
	if eU == 0 {
		goto cD
	}
	mD = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, l0, eT, l6)
	a = m.M
	eV = mD
cE:
	eW = 0
	if eW <= eV {
		goto cF
	}
	d = eW
	e = 1467
	goto a
cD:
	mE = m.Env.PyObject_SetAttr(m, l0, eT, l6)
	a = m.M
	eV = mE
	goto cE
cF:
	mF = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[114])))
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(mG)+76))
	if eY == 0 {
		goto cG
	}
	mH = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, l0, eX, l7)
	a = m.M
	eZ = mH
cH:
	e0 = 0
	if e0 <= eZ {
		goto cI
	}
	d = e0
	e = 1468
	goto a
cG:
	mI = m.Env.PyObject_SetAttr(m, l0, eX, l7)
	a = m.M
	eZ = mI
	goto cH
cI:
	mJ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[114])))
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if e2 == 0 {
		goto cJ
	}
	mL = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, l0, e1)
	a = m.M
	w = mL
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if w != 0 {
		goto cL
	}
	kk = 1471
	goto V
cJ:
	mM = m.Env.PyObject_GetAttr(m, l0, e1)
	a = m.M
	w = mM
	goto cK
cL:
	mN = m.G11
	if w == mN {
		goto ad
	}
	mO = m.G12
	if w == mO {
		goto ad
	}
	mP = m.G5
	if w != mP {
		goto cM
	}
ad:
	mQ = m.G11
	e5 = base.B2i32(w != mQ)
	bo = w
cN:
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	if e5 != 0 {
		goto I
	}
	mS = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[94])))
	if l2 == e9 {
		goto I
	}
	mT = m.G5
	if l2 == mT {
		goto cO
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mV = m.G10
	if mU != mV {
		goto cP
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if mW != 1 {
		goto cQ
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b6 = az & 32
	fa = int32(uint32(az)>>2) & 7
	if fa == 1 {
		goto cR
	}
	if fa != 2 {
		goto cS
	}
	if b6 == 0 {
		goto cT
	}
	if az&64 != 0 {
		goto cU
	}
	fb = 28
cV:
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(l2+fb))))
	aA = mX
s:
	if aA == 114 {
		ff = 2
		goto cW
	}
cQ:
	ff = 3
cW:
	fi = base.B2i32(3 == ff)
cX:
	if fi == 0 {
		goto I
	}
cO:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m7
	m8 = m.G38
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	b7 = Fn9476(m, m9, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	Fn9445(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	fj = 1472
	if b7 != 0 {
		goto cY
	}
	W = bp
	X = 0
	Y = fj
	goto h
af:
	d = kg
	e = 1471
	goto a
cM:
	e3 = 0
	e4 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if e4 < e3 {
		kg = e3
		goto af
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e5 = base.B2i32(e4 == 0)
	bo = mR
	goto cN
I:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[116])))
	aB = Fn9465(m, nb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	if aB == 0 {
		kf = e8
		goto ag
	}
	nc = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[117])))
	nd = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fo == 0 {
		goto cZ
	}
	ne = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, aB, fn)
	a = m.M
	N = ne
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	if N != 0 {
		goto c1
	}
	d = 0
	e = 1476
	goto a
cP:
	fg = 0
	m5 = m.Env.PyObject_RichCompare(m, l2, e9, int32(3))
	a = m.M
	fh = Fn9640(m, m5)
	a = m.M
	if fh < fg {
		kg = fg
		goto af
	}
	fi = fh
	goto cX
cS:
	if b6 == 0 {
		goto c2
	}
	if az&64 != 0 {
		goto c3
	}
	fd = 28
c4:
	fe = l2 + fd
c5:
	m4 = *(*int32)(unsafe.Add(a, uint32(fe)))
	aA = m4
	goto s
cT:
	m1 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(m1))))
	aA = m2
	goto s
cR:
	if b6 == 0 {
		goto c6
	}
	if az&64 != 0 {
		goto c7
	}
	fc = 28
c8:
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+fc))))
	aA = mY
	goto s
cU:
	fb = 20
	goto cV
c6:
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	aA = m0
	goto s
c7:
	fc = 20
	goto c8
c2:
	m3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fe = m3
	goto c5
c3:
	fd = 20
	goto c4
cY:
	bq = 0
	Fn9517(m, b7, bq, bq, bq)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fk = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fk {
		goto ah
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fl
	if fl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fm
	W = fm
	X = bq
	Y = fj
	goto h
ag:
	W = 0
	X = kf
	Y = 1476
	goto h
cZ:
	nf = m.Env.PyObject_GetAttr(m, aB, fn)
	a = m.M
	N = nf
	goto c0
c1:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fp {
		goto ai
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = fq
	if fq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ai:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fr
	fs = m.Env.PyObject_IsInstance(m, l1, N)
	a = m.M
	if fs == -1 {
		kf = fr
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ft {
		goto aj
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fu
	if fu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fv
	if fs != 0 {
		goto c9
	}
	c = l1
da:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(nq)+87)))
	ns = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[118])))
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if nr&16 == 0 {
		goto db
	}
	nu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[103])))
	if bt == 0 {
		goto dc
	}
	nv = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, fL)
	a = m.M
	fM = nv
dd:
	fN = 0
	if fN <= fM {
		goto de
	}
	g = fN
	h = 1480
b:
	ke = 0
	j = ke
	k = g
	l = ke
	n = h
	o = c
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[116])))
	F = Fn9465(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	if F == 0 {
		ko = fv
		kp = 1477
		goto U
	}
	ni = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[119])))
	nj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if fx == 0 {
		goto df
	}
	nk = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, F, fw)
	a = m.M
	q = nk
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	fy = 1477
	if q != 0 {
		goto dh
	}
	d = 0
	e = fy
	goto a
df:
	nl = m.Env.PyObject_GetAttr(m, F, fw)
	a = m.M
	q = nl
	goto dg
dh:
	fz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fz {
		goto ak
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fA
	if fA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nn = m.G28
	if nm == nn {
		goto di
	}
	fF = -2147483647
	aC = q
	fG = b + 4
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	no = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = no
	cb = Fn9476(m, aC, fG, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cb
	np = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fH {
		goto al
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fI
	if fI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc
	if cb == cc {
		d = cc
		e = fy
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fJ {
		goto am
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fK
	if fK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c = cb
	goto da
di:
	ca = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fB {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fB + 1
dk:
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fC + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	fD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fD {
		goto an
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fF = 2
	aC = br
	fG = b
	goto dj
ao:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(gI))) = gJ
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[120])))
	gM = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[121])))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oH)+76))
	if gN == gJ {
		goto dm
	}
	oI = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, l0, gM, gL)
	a = m.M
	gO = oI
dn:
	gP = 0
	if gP <= gO {
		goto do
	}
	j = s
	k = gP
	l = t
	n = 1498
	o = c
	goto d
db:
	ot = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[120])))
	if bt == 0 {
		goto dp
	}
	ou = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, l0, bs, gv)
	a = m.M
	gw = ou
dq:
	gx = 0
	if gx <= gw {
		goto dr
	}
	g = gx
	h = 1495
	goto b
dc:
	nw = m.Env.PyObject_SetAttr(m, l0, bs, fL)
	a = m.M
	fM = nw
	goto dd
de:
	nx = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[122])))
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(ny)+76))
	if fP == 0 {
		goto ds
	}
	nz = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, l0, fO, c)
	a = m.M
	fQ = nz
dt:
	cd = 0
	if cd <= fQ {
		goto du
	}
	g = cd
	h = 1481
	goto b
ds:
	nA = m.Env.PyObject_SetAttr(m, l0, fO, c)
	a = m.M
	fQ = nA
	goto dt
du:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	G = 1482
	if f == 0 {
		g = cd
		h = G
		goto b
	}
	fR = 0
	fS = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[94])))
	nC = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[123])))
	nD = m.Env.PyDict_SetItem(m, f, nB, nC)
	a = m.M
	if nD < fR {
		g = fR
		h = G
		goto b
	}
	fT = 0
	fU = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[100])))
	nF = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[124])))
	nG = m.Env.PyDict_SetItem(m, f, nE, nF)
	a = m.M
	if nG < fT {
		g = fT
		h = G
		goto b
	}
	fV = 0
	fW = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[99])))
	nI = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[125])))
	nJ = m.Env.PyDict_SetItem(m, f, nH, nI)
	a = m.M
	if nJ < fV {
		g = fV
		h = G
		goto b
	}
	fX = 0
	fY = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[97])))
	nL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[126])))
	nM = m.Env.PyDict_SetItem(m, f, nK, nL)
	a = m.M
	if nM < fX {
		g = fX
		h = G
		goto b
	}
	fZ = 0
	f0 = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[126])))
	nO = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[124])))
	nP = m.Env.PyDict_SetItem(m, f, nN, nO)
	a = m.M
	if nP < fZ {
		g = fZ
		h = G
		goto b
	}
	f1 = 0
	f2 = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[124])))
	nR = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[127])))
	nS = m.Env.PyDict_SetItem(m, f, nQ, nR)
	a = m.M
	if nS < f1 {
		g = f1
		h = G
		goto b
	}
	ce = 0
	f3 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[125])))
	nU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[128])))
	nV = m.Env.PyDict_SetItem(m, f, nT, nU)
	a = m.M
	if nV < ce {
		g = ce
		h = G
		goto b
	}
	cf = Fn9792(m, f, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	if cf == 0 {
		j = 0
		k = ce
		l = f
		n = 1484
		o = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	x = cf
dv:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aD, b+44, b+40, b+36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[129])))
	aE = Fn9465(m, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	if aE != 0 {
		goto dw
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = nY
J:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, oc)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	Fn9445(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	od = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	oe = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	of = m.G54
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = Fn9466(m, aD, og)
	a = m.M
	if oh != 0 {
		goto dx
	}
	by = 1487
K:
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	or = *(*int32)(unsafe.Add(a, uint32(b)+40))
	os = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9469(m, aD, oq, or, os)
	a = m.M
	j = x
	k = 0
	l = f
	n = by
	o = c
	goto d
dy:
	om = m.Env.PyThreadState_Get(m)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	op = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9508(m, om, on, oo, op)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	by = 1492
	goto K
dw:
	nZ = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[130])))
	n0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if f5 == 0 {
		goto dz
	}
	n1 = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, aE, f4)
	a = m.M
	r = n1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	if r != 0 {
		goto dB
	}
	bw = 0
	goto J
dz:
	n2 = m.Env.PyObject_GetAttr(m, aE, f4)
	a = m.M
	r = n2
	goto dA
dB:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < f6 {
		goto ap
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = f7
	if f7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ap:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	n3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n4 = m.G28
	if n3 == n4 {
		goto dC
	}
	aF = f8
	bu = -2147483646
	bv = b + 4
	O = r
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = Fn9476(m, O, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Fn9445(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	if P == ci {
		bw = ci
		goto J
	}
	n5 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[131])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(n6)+76))
	if gg == 0 {
		goto dD
	}
	n7 = m.T0[gg].(func(*base.Module, int32, int32, int32) int32)(m, l0, gf, P)
	a = m.M
	gh = n7
dE:
	gi = 0
	if gh < gi {
		bw = gi
		goto J
	}
	gj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gj {
		goto ar
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gk
	if gk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9445(m, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cj
	oa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9445(m, oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	ob = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9445(m, ob)
	a = m.M
	s = x
	gI = b + 36
	t = f
	goto ao
dC:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(r)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f9 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = f9 + 1
dF:
	ga = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ga {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ga + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ch = 3
	gb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gb {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gc
	if gc != 0 {
		aF = aa
		bu = ch
		bv = b
		O = ab
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aF = aa
	bu = ch
	bv = b
	O = ab
	goto L
dD:
	n8 = m.Env.PyObject_SetAttr(m, l0, gf, P)
	a = m.M
	gh = n8
	goto dE
dx:
	gl = m.G1
	Fn9467(m, gl+67412, 1487, gl+2593)
	a = m.M
	Fn9468(m, aD, b+52, b+56, b+48)
	a = m.M
	gm = m.Env.PyDict_Contains(m, f, x)
	a = m.M
	if !(0 <= gm) {
		by = 1489
		goto K
	}
	if gm != 1 {
		goto dy
	}
	ck = Fn9792(m, f, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ck
	if ck == 0 {
		by = 1490
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gn {
		goto as
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gp
	if gp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gq {
		goto at
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gr
	if gr != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gs = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gs {
		goto au
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gt
	if gt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
au:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	oi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	oj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9469(m, aD, oj, ok, ol)
	a = m.M
	x = ck
	goto dv
dp:
	ov = m.Env.PyObject_SetAttr(m, l0, bs, gv)
	a = m.M
	gw = ov
	goto dq
dr:
	ow = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[131])))
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(ox)+76))
	if gz == 0 {
		goto dH
	}
	oy = m.T0[gz].(func(*base.Module, int32, int32, int32) int32)(m, l0, gy, c)
	a = m.M
	gA = oy
dI:
	co = 0
	if co <= gA {
		goto dJ
	}
	g = co
	h = 1496
	goto b
dH:
	oz = m.Env.PyObject_SetAttr(m, l0, gy, c)
	a = m.M
	gA = oz
	goto dI
dJ:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[132])))
	oC = m.G5
	bz = Fn9768(m, c, oB, oC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	gB = 1497
	if bz == 0 {
		g = co
		h = gB
		goto b
	}
	oD = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[122])))
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oE)+76))
	if gD == 0 {
		goto dK
	}
	oF = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, l0, gC, bz)
	a = m.M
	gE = oF
dL:
	gF = 0
	if gE < gF {
		g = gF
		h = gB
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
av:
	s = 0
	gI = b + 48
	t = 0
	goto ao
dK:
	oG = m.Env.PyObject_SetAttr(m, l0, gC, bz)
	a = m.M
	gE = oG
	goto dL
dm:
	oJ = m.Env.PyObject_SetAttr(m, l0, gM, gL)
	a = m.M
	gO = oJ
	goto dn
do:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gQ
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[133])))
	H = Fn9465(m, oL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	if H == 0 {
		j = s
		k = gQ
		l = t
		n = 1499
		o = c
		goto d
	}
	oM = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[134])))
	oN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if gS == 0 {
		goto dM
	}
	oO = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, H, gR)
	a = m.M
	cq = oO
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	gT = 1499
	if cq != 0 {
		goto dO
	}
	aj = c
	ak = s
	al = 0
	am = t
	an = gT
	goto T
dM:
	oP = m.Env.PyObject_GetAttr(m, H, gR)
	a = m.M
	cq = oP
	goto dN
dO:
	gU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gU {
		goto aw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gV
	if gV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	oR = m.G28
	if oQ == oR {
		goto dP
	}
	bA = b + 4
	bB = -2147483648
	aG = 0
M:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g0
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = Fn9476(m, bC, bA, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn9445(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g1 {
		goto ax
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g2
	if g2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if Q == cv {
		a3 = s
		a4 = cv
		a5 = t
		a6 = gT
		a7 = c
		goto i
	}
	oS = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[135])))
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(oT)+76))
	if g4 == 0 {
		goto dQ
	}
	oU = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, l0, g3, Q)
	a = m.M
	g5 = oU
dR:
	g6 = 0
	if g6 <= g5 {
		goto dS
	}
	j = s
	k = g6
	l = t
	n = 1499
	o = c
	goto d
dP:
	ac = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gW {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW + 1
dT:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gX {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gX + 1
dU:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cs
	cu = 1
	gY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gY {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = gZ
	if gZ != 0 {
		bA = b
		bB = cu
		aG = ac
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bA = b
	bB = cu
	aG = ac
	goto M
dQ:
	oV = m.Env.PyObject_SetAttr(m, l0, g3, Q)
	a = m.M
	g5 = oV
	goto dR
dS:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto ay
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ay:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	oW = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[136])))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(oX)+76))
	if hb == g9 {
		goto dV
	}
	oY = m.G11
	oZ = m.T0[hb].(func(*base.Module, int32, int32, int32) int32)(m, l0, ha, oY)
	a = m.M
	hc = oZ
dW:
	hd = 0
	if hd <= hc {
		goto dX
	}
	j = s
	k = hd
	l = t
	n = 1500
	o = c
	goto d
dV:
	o0 = m.G11
	o1 = m.Env.PyObject_SetAttr(m, l0, ha, o0)
	a = m.M
	hc = o1
	goto dW
dX:
	o2 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[137])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o3)+76))
	if hf == 0 {
		goto dY
	}
	o4 = m.G12
	o5 = m.T0[hf].(func(*base.Module, int32, int32, int32) int32)(m, l0, he, o4)
	a = m.M
	hg = o5
dZ:
	hh = 0
	if hh <= hg {
		goto d0
	}
	j = s
	k = hh
	l = t
	n = 1501
	o = c
	goto d
dY:
	o6 = m.G12
	o7 = m.Env.PyObject_SetAttr(m, l0, he, o6)
	a = m.M
	hg = o7
	goto dZ
d0:
	cw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, cw, b+36, b+40, b+44)
	a = m.M
	o8 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[94])))
	if l2 == hi {
		goto d1
	}
	o9 = m.G5
	if l2 == o9 {
		goto az
	}
	pa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pb = m.G10
	if pa != pb {
		goto d2
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pc != 1 {
		goto d3
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cx = aH & 32
	hj = int32(uint32(aH)>>2) & 7
	if hj == 1 {
		goto d4
	}
	if hj != 2 {
		goto d5
	}
	if cx == 0 {
		goto d6
	}
	if aH&64 != 0 {
		goto d7
	}
	hk = 28
d8:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hk))))
	aI = pd
t:
	if aI == 114 {
		ho = 2
		goto d9
	}
d3:
	ho = 3
d9:
	hr = base.B2i32(2 == ho)
ea:
	if hr == 0 {
		goto az
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hs {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hs + 1
eb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[138])))
	aJ = m.Env.PyObject_VectorcallMethod(m, pn, b, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	po = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, po)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	if aJ != 0 {
		goto ec
	}
	u = bD
	v = 1505
e:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, sH)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	Fn9445(m, u)
	a = m.M
	Fn9445(m, c3)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9445(m, sI)
	a = m.M
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, sJ)
	a = m.M
	sK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, sK)
	a = m.M
	c4 = m.G1
	Fn9467(m, c4+67412, v, c4+2593)
	a = m.M
	Fn9468(m, cw, b+48, b+52, b+56)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[131])))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if j2 == c3 {
		goto ed
	}
	sM = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, l0, j1)
	a = m.M
	a1 = sM
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if a1 != 0 {
		goto ef
	}
	bO = 1539
N:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9469(m, cw, s0, s1, s2)
	a = m.M
	j = s
	k = a1
	l = t
	n = bO
	o = c
	goto d
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9445(m, s3)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bP
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9445(m, s4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bP
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9445(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	ka = m.G5
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < kb {
		kd = ka
		goto eg
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = kb + 1
	kd = kc
eg:
	bd = c
	kw = kd
	be = s
	bf = bP
	bg = t
	goto bi
az:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cy {
		hw = cy
		goto eh
	}
	hv = cy + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hv
	hw = hv
eh:
	pp = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	if l2 == hx {
		cA = hw
		goto ei
	}
	pq = m.G5
	if l2 == pq {
		goto ej
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ps = m.G10
	if pr != ps {
		goto ek
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pt != 1 {
		goto el
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cz = aK & 32
	hy = int32(uint32(aK)>>2) & 7
	if hy == 1 {
		goto em
	}
	if hy != 2 {
		goto en
	}
	if cz == 0 {
		goto eo
	}
	if aK&64 != 0 {
		goto ep
	}
	hz = 28
eq:
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hz))))
	aL = pu
u:
	if aL == 119 {
		hD = 2
		goto er
	}
el:
	hD = 3
er:
	hG = base.B2i32(2 == hD)
es:
	if hG == 0 {
		goto et
	}
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = pG
ei:
	if 1073741823 < cA {
		goto aA
	}
	hH = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hH
	if hH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
eu:
	pU = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[102])))
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(pV)+76))
	if hV == 0 {
		goto ev
	}
	pW = m.G11
	pX = m.T0[hV].(func(*base.Module, int32, int32, int32) int32)(m, l0, hU, pW)
	a = m.M
	hW = pX
ew:
	hX = 0
	if hX <= hW {
		goto ex
	}
	u = hX
	v = 1509
	goto e
d2:
	hp = 0
	pl = m.Env.PyObject_RichCompare(m, l2, hi, int32(2))
	a = m.M
	hq = Fn9640(m, pl)
	a = m.M
	if hp <= hq {
		hr = hq
		goto ea
	}
	u = hp
	v = 1504
	goto e
d5:
	if cx == 0 {
		goto ey
	}
	if aH&64 != 0 {
		goto ez
	}
	hm = 28
eA:
	hn = l2 + hm
eB:
	pk = *(*int32)(unsafe.Add(a, uint32(hn)))
	aI = pk
	goto t
d6:
	ph = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ph))))
	aI = pi
	goto t
d4:
	if cx == 0 {
		goto eC
	}
	if aH&64 != 0 {
		goto eD
	}
	hl = 28
eE:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hl))))
	aI = pe
	goto t
d7:
	hk = 20
	goto d8
eC:
	pf = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(pf))))
	aI = pg
	goto t
eD:
	hl = 20
	goto eE
ey:
	pj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hn = pj
	goto eB
ez:
	hm = 20
	goto eA
ec:
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto aB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto k
f:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9469(m, aO, sE, sF, sG)
	a = m.M
	u = K
	v = L
	goto e
aC:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9445(m, sB)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c2
	sC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9445(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	sD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9445(m, sD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c2
	goto k
O:
	Fn9445(m, cZ)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	se = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9445(m, se)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	sf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, sf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	sg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	jV = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if jV == a0 {
		jW = cD
		goto eF
	}
	sh = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	jW = sh
eF:
	si = m.G54
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.G4
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	sm = Fn9519(m, jW, sl, sj)
	a = m.M
	if sm != 0 {
		goto eG
	}
	j0 = 1519
eH:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+20))
	st = *(*int32)(unsafe.Add(a, uint32(b)+16))
	su = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9469(m, aP, ss, st, su)
	a = m.M
	K = 0
	L = j0
	goto f
v:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, rz)
	a = m.M
	bJ = 0
	Fn9445(m, bJ)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, rA)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, rB)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(U)+88))
	*(*int32)(unsafe.Add(a, uint32(U)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	if aY != 0 {
		goto eI
	}
	jn = 0
	aZ = jn
	bK = jn
P:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[139])))
	cO = Fn9465(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	if cO != 0 {
		goto eJ
	}
	C = 0
	D = 1528
g:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9469(m, U, sb, sc, sd)
	a = m.M
	u = C
	v = D
	goto e
aD:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rw
	rx = m.G38
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	af = Fn9476(m, ry, b+4, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	Fn9445(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	jk = 1537
	if af == aW {
		u = aW
		v = jk
		goto e
	}
	bI = 0
	Fn9517(m, af, bI, bI, bI)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto aE
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	u = bI
	v = jk
	goto e
aF:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, U, b+24, b+28, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i3 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i3 + 1
eK:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[138])))
	aU = m.Env.PyObject_VectorcallMethod(m, re, b, int32(-2147483647), cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	rf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	if aU != 0 {
		goto eL
	}
	aX = 1525
	goto v
aG:
	if i2 == 0 {
		goto aD
	}
	goto aF
eM:
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, q7)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, q9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	ra = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9469(m, aO, ra, rb, rc)
	a = m.M
	goto k
eN:
	qT = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[97])))
	if l2 == iT {
		goto aF
	}
	qU = m.G5
	if l2 == qU {
		goto aD
	}
	qV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qW = m.G10
	if qV != qW {
		goto eO
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if qX != 1 {
		goto eP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cK = aS & 32
	iU = int32(uint32(aS)>>2) & 7
	if iU == 1 {
		goto eQ
	}
	if iU != 2 {
		goto eR
	}
	if cK == 0 {
		goto eS
	}
	if aS&64 != 0 {
		goto eT
	}
	iV = 28
eU:
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(l2+iV))))
	aT = qY
w:
	if aT == 97 {
		iZ = 2
		goto eV
	}
eP:
	iZ = 3
eV:
	i2 = base.B2i32(2 == iZ)
	goto aG
x:
	hR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aH:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hT
	if bE == hT {
		goto eN
	}
	goto eu
et:
	pH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[99])))
	if l2 != hI {
		goto eW
	}
	bE = 1
	goto x
ej:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[99])))
	pF = m.G5
	bE = base.B2i32(pE == pF)
	goto x
ek:
	hE = 0
	pC = m.Env.PyObject_RichCompare(m, l2, hx, int32(2))
	a = m.M
	hF = Fn9640(m, pC)
	a = m.M
	if hE <= hF {
		hG = hF
		goto es
	}
	u = hE
	v = 1506
	goto e
en:
	if cz == 0 {
		goto eX
	}
	if aK&64 != 0 {
		goto eY
	}
	hB = 28
eZ:
	hC = l2 + hB
e0:
	pB = *(*int32)(unsafe.Add(a, uint32(hC)))
	aL = pB
	goto u
eo:
	py = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(py))))
	aL = pz
	goto u
em:
	if cz == 0 {
		goto e1
	}
	if aK&64 != 0 {
		goto e2
	}
	hA = 28
e3:
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hA))))
	aL = pv
	goto u
ep:
	hz = 20
	goto eq
e1:
	pw = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(pw))))
	aL = px
	goto u
e2:
	hA = 20
	goto e3
eX:
	pA = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hC = pA
	goto e0
eY:
	hB = 20
	goto eZ
eW:
	pI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pJ = m.G10
	if pI != pJ {
		goto e4
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if pK != 1 {
		goto e5
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cB = aM & 32
	hJ = int32(uint32(aM)>>2) & 7
	if hJ == 1 {
		goto e6
	}
	if hJ != 2 {
		goto e7
	}
	if cB == 0 {
		goto e8
	}
	if aM&64 != 0 {
		goto e9
	}
	hK = 28
fa:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(l2+hK))))
	aN = pL
y:
	if aN == 120 {
		hO = 2
		goto fb
	}
e5:
	hO = 3
fb:
	bE = base.B2i32(2 == hO)
	goto x
e4:
	hP = 0
	pT = m.Env.PyObject_RichCompare(m, l2, hI, int32(2))
	a = m.M
	hQ = Fn9640(m, pT)
	a = m.M
	if hP <= hQ {
		bE = hQ
		goto x
	}
	u = hP
	v = 1506
	goto e
e7:
	if cB == 0 {
		goto fc
	}
	if aM&64 != 0 {
		goto fd
	}
	hM = 28
fe:
	hN = l2 + hM
ff:
	pS = *(*int32)(unsafe.Add(a, uint32(hN)))
	aN = pS
	goto y
e8:
	pP = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(pP))))
	aN = pQ
	goto y
e6:
	if cB == 0 {
		goto fg
	}
	if aM&64 != 0 {
		goto fh
	}
	hL = 28
fi:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l2+hL))))
	aN = pM
	goto y
e9:
	hK = 20
	goto fa
fg:
	pN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN))))
	aN = pO
	goto y
fh:
	hL = 20
	goto fi
fc:
	pR = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	hN = pR
	goto ff
fd:
	hM = 20
	goto fe
ev:
	pY = m.G11
	pZ = m.Env.PyObject_SetAttr(m, l0, hU, pY)
	a = m.M
	hW = pZ
	goto ew
ex:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aO, b+32, b+28, b+24)
	a = m.M
	p0 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[131])))
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if hZ == 0 {
		goto fj
	}
	p2 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, l0, hY)
	a = m.M
	y = p2
fk:
	if y == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	h0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h0 {
		h1 = y
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h0 + 1
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h1 = p4
fl:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = h1
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[141])))
	R = m.Env.PyObject_VectorcallMethod(m, p6, b, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, p7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	h2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h2 {
		goto aI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h3
	if h3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aI:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if R == h4 {
		goto Q
	}
	p8 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[142])))
	p9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(p9)+76))
	if h6 == 0 {
		goto fm
	}
	qa = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, l0, h5, R)
	a = m.M
	h7 = qa
fn:
	if h7 < 0 {
		goto Q
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto aJ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ia
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aP, b+20, b+16, b+12)
	a = m.M
	qc = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[131])))
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if ic == ia {
		goto fo
	}
	qe = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	I = qe
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	cD = 0
	if I == cD {
		cZ = cD
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	id = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < id {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = id + 1
fq:
	qg = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[142])))
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if ig == 0 {
		goto fr
	}
	qi = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	S = qi
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	if S != 0 {
		goto ft
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cZ = qk
	goto O
fj:
	p3 = m.Env.PyObject_GetAttr(m, l0, hY)
	a = m.M
	y = p3
	goto fk
Q:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, qq)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	Fn9445(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	qr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	qs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, qs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	io = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	if io == z {
		ip = z
		goto fu
	}
	qt = *(*int32)(unsafe.Add(a, uint32(io)+4))
	ip = qt
fu:
	qu = m.G54
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.G4
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	qy = Fn9519(m, ip, qx, qv)
	a = m.M
	if qy != 0 {
		goto fv
	}
	K = z
	L = 1511
	goto f
fm:
	qb = m.Env.PyObject_SetAttr(m, l0, h5, R)
	a = m.M
	h7 = qb
	goto fn
fo:
	qf = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	I = qf
	goto fp
fr:
	qj = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	S = qj
	goto fs
ft:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	ih = 0
	aQ = m.Env.PyObject_VectorcallMethod(m, qm, b, int32(-2147483646), ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	Fn9445(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto aK
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ik = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ik {
		goto aL
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = il
	if il != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aL:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if aQ == cF {
		cZ = cF
		goto O
	}
	im = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < im {
		goto aM
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = in
	if in != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aM:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	qn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9445(m, qn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9445(m, qo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	qp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9445(m, qp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	goto aC
fv:
	cG = m.G1
	Fn9467(m, cG+67412, 1511, cG+2593)
	a = m.M
	Fn9468(m, aO, b+52, b+60, b+48)
	a = m.M
	bG = 1513
	qz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[144])))
	A = Fn9465(m, qz)
	a = m.M
	if A == 0 {
		K = z
		L = bG
		goto f
	}
	qA = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[131])))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(qB)+72))
	if ir == 0 {
		goto fw
	}
	qC = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, l0, iq)
	a = m.M
	ad = qC
fx:
	if ad != 0 {
		goto fy
	}
	K = A
	L = bG
	goto f
fw:
	qD = m.Env.PyObject_GetAttr(m, l0, iq)
	a = m.M
	ad = qD
	goto fx
fy:
	qE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qF = m.G28
	if qE == qF {
		goto fz
	}
	aR = A
	iw = b + 4
	cJ = 0
	ix = -2147483647
fA:
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	T = Fn9476(m, aR, iw, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	Fn9445(m, cJ)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iy {
		goto aN
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iz
	if iz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	iA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iA {
		goto aO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iB
	if iB != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	if T != 0 {
		goto fB
	}
	K = 0
	L = bG
	goto f
fz:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	is = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < is {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = is + 1
fC:
	it = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < it {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = it + 1
fD:
	iu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iu {
		goto aP
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iv
	if iv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	aR = cH
	iw = b
	cJ = cI
	ix = 2
	goto fA
fB:
	qG = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[131])))
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(qH)+76))
	if iD == 0 {
		goto fE
	}
	qI = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, l0, iC, T)
	a = m.M
	iE = qI
fF:
	iF = 0
	if iE < iF {
		K = iF
		L = bG
		goto f
	}
	iG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iI
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[103])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[142])))
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qK)+76))
	if iM == iI {
		goto fG
	}
	qL = m.T0[iM].(func(*base.Module, int32, int32, int32) int32)(m, l0, iL, iK)
	a = m.M
	iN = qL
fH:
	iO = 0
	if iO <= iN {
		goto fI
	}
	K = iO
	L = 1514
	goto f
fE:
	qJ = m.Env.PyObject_SetAttr(m, l0, iC, T)
	a = m.M
	iE = qJ
	goto fF
fG:
	qM = m.Env.PyObject_SetAttr(m, l0, iL, iK)
	a = m.M
	iN = qM
	goto fH
fI:
	qN = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[136])))
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(qO)+76))
	if iQ == 0 {
		goto fJ
	}
	qP = m.G12
	qQ = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, iP, qP)
	a = m.M
	iR = qQ
fK:
	iS = 0
	if iS <= iR {
		goto eM
	}
	K = iS
	L = 1515
	goto f
fJ:
	qR = m.G12
	qS = m.Env.PyObject_SetAttr(m, l0, iP, qR)
	a = m.M
	iR = qS
	goto fK
eO:
	i0 = 0
	q6 = m.Env.PyObject_RichCompare(m, l2, iT, int32(2))
	a = m.M
	i1 = Fn9640(m, q6)
	a = m.M
	if i0 <= i1 {
		i2 = i1
		goto aG
	}
	u = i0
	v = 1522
	goto e
eR:
	if cK == 0 {
		goto fL
	}
	if aS&64 != 0 {
		goto fM
	}
	iX = 28
fN:
	iY = l2 + iX
fO:
	q5 = *(*int32)(unsafe.Add(a, uint32(iY)))
	aT = q5
	goto w
eS:
	q2 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(q2))))
	aT = q3
	goto w
eQ:
	if cK == 0 {
		goto fP
	}
	if aS&64 != 0 {
		goto fQ
	}
	iW = 28
fR:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2+iW))))
	aT = qZ
	goto w
eT:
	iV = 20
	goto eU
fP:
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	aT = q1
	goto w
fQ:
	iW = 20
	goto fR
fL:
	q4 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iY = q4
	goto fO
fM:
	iX = 20
	goto fN
eL:
	i4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i4 {
		goto aR
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i5
	if i5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i6
	rg = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[131])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if i8 == i6 {
		goto fS
	}
	ri = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, l0, i7)
	a = m.M
	B = ri
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	cN = 1527
	if B == 0 {
		aX = cN
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	i9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i9 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = i9 + 1
fU:
	rk = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[142])))
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if jb == 0 {
		goto fV
	}
	rm = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	ae = rm
fW:
	if ae == 0 {
		aX = cN
		goto v
	}
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = ro
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	jc = 0
	aV = m.Env.PyObject_VectorcallMethod(m, rq, b, int32(-2147483646), jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	rr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jh
	if aV == jh {
		aX = cN
		goto v
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto aU
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jj
	if jj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aU:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	rs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9445(m, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bH
	rt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn9445(m, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bH
	ru = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9445(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bH
	goto k
fS:
	rj = m.Env.PyObject_GetAttr(m, l0, i7)
	a = m.M
	B = rj
	goto fT
fV:
	rn = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	ae = rn
	goto fW
eI:
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	jo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jo {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = jo + 1
fX:
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	if ah == 0 {
		aZ = ag
		bK = 0
		goto P
	}
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		aZ = ag
		bK = ah
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = jp + 1
	aZ = ag
	bK = ah
	goto P
eJ:
	rE = Fn9507(m, aZ, cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jq = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jq {
		goto aV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jr
	if jr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aV:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	Fn9508(m, U, aZ, aY, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if rE == J {
		C = J
		D = aX
		goto g
	}
	cQ = m.G1
	Fn9467(m, cQ+67412, aX, cQ+2593)
	a = m.M
	Fn9468(m, U, b+56, b+52, b+48)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[131])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if jt == 0 {
		goto fY
	}
	rG = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, l0, js)
	a = m.M
	ai = rG
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	cR = 1530
	if ai == 0 {
		C = J
		D = cR
		goto g
	}
	rI = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[143])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(rJ)+72))
	if jv == 0 {
		goto f0
	}
	rK = m.T0[jv].(func(*base.Module, int32, int32) int32)(m, ai, ju)
	a = m.M
	V = rK
f1:
	if V == 0 {
		C = J
		D = cR
		goto g
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jw {
		goto aW
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jx
	if jx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aW:
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[145])))
	jy = Fn9518(m, V, rN, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	if jy != 0 {
		goto f2
	}
	C = V
	D = cR
	goto g
fY:
	rH = m.Env.PyObject_GetAttr(m, l0, js)
	a = m.M
	ai = rH
	goto fZ
f0:
	rL = m.Env.PyObject_GetAttr(m, ai, ju)
	a = m.M
	V = rL
	goto f1
f2:
	jz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jz {
		goto aX
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jA
	if jA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aX:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jB = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jB {
		goto aY
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = jC
	if jC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aY:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jD
	rO = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[102])))
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(rP)+76))
	if jF == jD {
		goto f3
	}
	rQ = m.G11
	rR = m.T0[jF].(func(*base.Module, int32, int32, int32) int32)(m, l0, jE, rQ)
	a = m.M
	jG = rR
f4:
	cU = 0
	if cU <= jG {
		goto f5
	}
	C = cU
	D = 1534
	goto g
f3:
	rS = m.G11
	rT = m.Env.PyObject_SetAttr(m, l0, jE, rS)
	a = m.M
	jG = rT
	goto f4
f5:
	rU = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[131])))
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(rV)+72))
	if jI == 0 {
		goto f6
	}
	rW = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	p = rW
f7:
	cV = 1535
	if p == 0 {
		C = cU
		D = cV
		goto g
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jJ {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jJ + 1
f8:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	jK = m.Env.PyObject_VectorcallMethod(m, rZ, b, int32(-2147483647), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jL {
		bL = jK
		goto f9
	}
	cX = jL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cX
	if cX != 0 {
		jN = cX
		goto ga
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jM {
		goto aZ
	}
	jN = jM
ga:
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jO
	if jO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bL = r0
f9:
	if bL == 0 {
		C = cW
		D = cV
		goto g
	}
	r1 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[142])))
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(r2)+76))
	if jQ == 0 {
		goto gb
	}
	r3 = m.T0[jQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, jP, bL)
	a = m.M
	jR = r3
gc:
	jS = 0
	if jR < jS {
		C = jS
		D = cV
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jT {
		goto a0
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jU
	if jU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
a0:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9445(m, r5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9469(m, U, r8, r9, sa)
	a = m.M
	goto k
f6:
	rX = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	p = rX
	goto f7
gb:
	r4 = m.Env.PyObject_SetAttr(m, l0, jP, bL)
	a = m.M
	jR = r4
	goto gc
gd:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9445(m, sv)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	sw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn9445(m, sw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	sx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9445(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	sy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9469(m, aP, sy, sz, sA)
	a = m.M
	goto aC
eG:
	c0 = m.G1
	Fn9467(m, c0+67412, 1519, c0+2593)
	a = m.M
	Fn9468(m, aP, b+48, b+60, b+52)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[136])))
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(sn)+76))
	if jY == 0 {
		goto ge
	}
	so = m.G12
	sp = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, l0, jX, so)
	a = m.M
	jZ = sp
gf:
	if 0 <= jZ {
		goto gd
	}
	j0 = 1521
	goto eH
ge:
	sq = m.G12
	sr = m.Env.PyObject_SetAttr(m, l0, jX, sq)
	a = m.M
	jZ = sr
	goto gf
ed:
	sN = m.Env.PyObject_GetAttr(m, l0, j1)
	a = m.M
	a1 = sN
	goto ee
ef:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j3
	sO = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[131])))
	sP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(sP)+76))
	if j5 == j3 {
		goto gg
	}
	sQ = m.G5
	sR = m.T0[j5].(func(*base.Module, int32, int32, int32) int32)(m, l0, j4, sQ)
	a = m.M
	j6 = sR
gh:
	if 0 <= j6 {
		goto gi
	}
	bO = 1540
	goto N
gg:
	sS = m.G5
	sT = m.Env.PyObject_SetAttr(m, l0, j4, sS)
	a = m.M
	j6 = sT
	goto gh
gi:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j7 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j7 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[146])))
	a2 = m.Env.PyObject_VectorcallMethod(m, sV, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Fn9445(m, l0)
	a = m.M
	if a2 == 0 {
		bO = 1541
		goto N
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j8 {
		goto a1
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j9
	if j9 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	sW = m.Env.PyThreadState_Get(m)
	a = m.M
	sX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9508(m, sW, sX, sY, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = 1542
	goto N
}
