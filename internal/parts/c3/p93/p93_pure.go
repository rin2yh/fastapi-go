//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p92"
	"unsafe"
)

func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aP, cr, aQ, al, am, aR, an, cs, ct, aS, P, aT, ao, cu int32
	var Q, cv, cw, cx, R, aU, aV, ap, aW, S, aX, s, G, aq, e, aY int32
	var T, cy, cz, cA, U, aZ, a0, a1, g, a2, cB, cC, a3, a4, V, cD int32
	var a5, ar, a6, f, as, at, a7, r, q, k, cE, cF, a8, cG, au, a9 int32
	var av, ba, aw, bb, ax, bc, bd, cH, cI, cJ, be, bf, bg, bh, x, c int32
	var bi, bj, bk, cK, cL, H, I, bl, bm, ay, az, bn, bo, v, W, y int32
	var X, bp, d, bq, br, bs, bt, bu, bv, u, bw, bx, Y, by, cM, cN int32
	var cO, Z, cP, aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aA, z int32
	var bz, bA, bB, c0, c1, c2, ab, bC, bD, bE, ac, aB, c3, c4, c5, bF int32
	var bG, c6, c7, c8, h, A, c9, da, bH, bI, bJ, bK, db, J, aC, bL int32
	var bM, E, dc, l, bN, bO, F, dd, bP, aD, bQ, de, bR, aE, bS, bT int32
	var df, dg, dh, di, K, aF, bU, bV, dj, bW, bX, bY, L, aG, bZ, b0 int32
	var ad, dk, b1, b2, dl, dm, dn, ae, do, dp, b3, b4, dq, N, aH, b5 int32
	var b6, t, b7, b8, af, b9, dr, ds, n, o, j, p, i, ca, cb, cc int32
	var cd, aI, aJ, aK, ce, dt, aL, aM, aN, aO, cf, ag, ah, ai, cg, ch int32
	var B, C, D, ci, cj, ck, cl, w, aj, cm, cn, ak, co, cp, O int32
	var du int64
	_, _ = cx, cA
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	du = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 5633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 102944
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+102398, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	a1 = m.G1
	Fn1902(m, a1+5615, 328, a1+1577)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		O = w
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < co {
		O = w
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp
	if cp != 0 {
		O = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = w
	goto g
S:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	aI = aq
	aJ = 339
	aK = 0
C:
	ce = m.G1
	Fn1902(m, ce+5615, aJ, ce+1577)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = aI
	aM = dt
	aN = 0
	aO = aK
U:
	if 1073741823 < aM {
		goto D
	}
	cf = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if g == 0 {
		B = aL
		C = aN
		D = aO
		goto n
	}
	ag = aL
	ah = aN
	ai = aO
V:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		B = ag
		C = ah
		D = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		B = ag
		C = ah
		D = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = ag
	C = ah
	D = ai
n:
	if B == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		w = C
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		w = C
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		w = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = C
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	e = m.Env.PyList_New(m, aq)
	a = m.M
	if e != 0 {
		goto S
	}
	aY = m.G1
	Fn1902(m, aY+5615, 338, aY+1577)
	a = m.M
	w = 0
	goto e
A:
	if l2 != 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	s = S
	goto p
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
B:
	an = 0
	cs = m.G1
	ct = Fn2040(m, l3, l1+l2<<2, b+80, an, b+64, l2, al, cs+5633, an)
	a = m.M
	if ct < an {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		ao = aS
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ao = P
Y:
	if l2 != 0 {
		s = ao
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cu != 0 {
		s = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 5633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 102944
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, Q+102398, b+32)
	a = m.M
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto B
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = m.G12
	if a2 == cB {
		goto ab
	}
	cC = m.G29
	if a2 != cC {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		a4 = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = 0
ad:
	a6 = 0
	f = G
	as = a4
ae:
	at = b + 84
	a7 = 0
	r = a6
	q = a7
	k = a7
d:
	if as != 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cE != cF {
		goto ag
	}
	if a8 <= r {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cG+r<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a9 < 1073741824 {
		aw = au
		bb = a9
		goto E
	}
	ax = au
F:
	x = r + 1
	c = ax
ah:
	if q == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + 1
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cL = m.G28
	if cK == cL {
		goto aj
	}
	v = 0
	W = -2147483647
	y = s
	X = at
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bp = 0
	d = Fn1895(m, y, X, W, bp)
	a = m.M
	if v == bp {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto ak
	}
	n = c
	o = k
	j = f
	p = 341
	i = 0
a:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = n
	aJ = p
	aK = o
	goto C
ac:
	V = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if V == 0 {
		aI = aq
		aJ = 340
		aK = 0
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	if a5 != 0 {
		a6 = -1
		f = V
		as = a5
		goto ae
	}
	ar = 0
	n = ar
	o = ar
	j = V
	p = 340
	i = ar
	goto a
I:
	n = c
	o = d
	j = f
	p = 344
	i = u
	goto a
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto al
	}
	ag = q
	ah = e
	ai = k
	goto V
af:
	bc = m.T0[as].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bc != 0 {
		x = r
		c = bc
		goto ah
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cH = m.G30
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn1927(m, bd, cI)
	a = m.M
	if cJ != 0 {
		goto am
	}
	n = q
	o = k
	j = f
	p = 340
	i = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
	ax = aw
	goto F
ag:
	if a8 <= r {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+16+r<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		ax = av
		goto F
	}
	aw = av
	bb = ba
	goto E
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
al:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	aL = q
	aM = bh
	aN = e
	aO = k
	goto U
aj:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
ao:
	ay = 2
	az = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = I
	W = ay
	y = H
	X = az
	goto r
ak:
	if k == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	u = 0
	bw = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(u <= bw) {
		n = c
		o = d
		j = f
		p = 342
		i = u
		goto a
	}
	if bw != 0 {
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx <= Y {
		goto K
	}
	if Y <= bx>>1 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + 1
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+Y<<2))) = d
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 <= af {
		goto L
	}
	if af <= b8>>1 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dr+af<<2))) = c
	r = x
	q = c
	k = d
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[2])))
	if Z == 0 {
		goto at
	}
	cP = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[3])))
	switch aa + -128 {
	case 0:
		goto au
	case 1:
		aA = aa
		goto v
	case 2:
		goto av
	default:
	}
	if aa != 8 {
		aA = aa
		goto v
	}
	cQ = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = cQ
c:
	A = 346
	if h == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+87)))
	if da&1 == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = int32(uint32(bH) >> 3)
	switch bI {
	case 0:
		l = bI
		goto w
	case 1:
		goto ax
	default:
	}
	db = m.Env.PyLong_AsSsize_t(m, h)
	a = m.M
	E = db
i:
	if E != -1 {
		l = E
		goto w
	}
ay:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		l = -1
		goto w
	}
	n = c
	o = d
	j = f
	p = A
	i = h
	goto a
K:
	cN = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cN != -1 {
		goto ar
	}
	n = c
	o = d
	j = f
	p = 343
	i = u
	goto a
M:
	n = c
	o = d
	j = f
	p = 346
	i = u
	goto a
au:
	c8 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, g, b+76, 1)
	a = m.M
	h = c8
	goto c
x:
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[5])))
	if aB != c3 {
		goto az
	}
	bF = 24
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(ac+bF)))
	if bG == 0 {
		goto N
	}
	c6 = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, at, -2147483646, 0)
	a = m.M
	h = c6
	goto c
v:
	if aA&1 == 0 {
		goto x
	}
	z = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if z == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[2])))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[3]))))
	if c0&2 == 0 {
		goto aC
	}
	c1 = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, g, z, 0)
	a = m.M
	ab = c1
aD:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		h = ab
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		h = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = ab
	goto c
at:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[4])))
	if cT != 0 {
		goto x
	}
	cU = m.G1
	cV = Fn2080(m, cU+876228)
	a = m.M
	if cV < 0 {
		goto M
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[2])))
	if cX == 0 {
		goto x
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	aA = cZ
	goto v
av:
	cR = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+76, 1, 0)
	a = m.M
	h = cR
	goto c
aC:
	c2 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ab = c2
	goto aD
N:
	c7 = m.Env.PyObject_VectorcallDict(m, ac, at, int32(-2147483646), int32(0))
	a = m.M
	h = c7
	goto c
az:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+85)))
	if c4&8 == 0 {
		goto N
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	bF = c5
	goto aA
w:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G12
	if F != dd {
		goto aE
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < l {
		aD = l
		goto aF
	}
	aD = bP + l
aF:
	if uint32(bP) <= uint32(aD) {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
aG:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = de + aD<<2
	aE = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bS {
		r = x
		q = c
		k = d
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	if bT != 0 {
		r = x
		q = c
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = x
	q = c
	k = d
	goto d
aw:
	J = m.Env.PyNumber_Index(m, h)
	a = m.M
	if J == 0 {
		goto ay
	}
	aC = Fn2034(m, J)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		E = aC
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		E = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	E = aC
	goto i
ax:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bH&2 != 0 {
		goto aH
	}
	bK = bJ
aI:
	E = bK
	goto i
aH:
	bK = 0 - bJ
	goto aI
b:
	b7 = 0
	if b7 <= t {
		r = x
		q = c
		k = d
		goto d
	}
	n = c
	o = d
	j = f
	p = A
	i = b7
	goto a
j:
	N = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if N == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aH = m.Env.PyObject_SetItem(m, e, N, c)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		t = aH
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		t = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = aH
	goto b
aE:
	df = m.G9
	if F != df {
		goto aJ
	}
	dg = m.G9
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+56))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	K = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if K == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aF = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, e, K, c)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		t = aF
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		t = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = aF
	goto b
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(F)+84))
	bW = dj & 96
	if bW == 32 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if bX == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if bY == 0 {
		goto y
	}
	L = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if L == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aG = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, e, L, c)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		t = aG
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		t = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = aG
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ad == 0 {
		goto P
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if dk == 0 {
		goto P
	}
	if -1 < l {
		ae = l
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b1 == 0 {
		ae = l
		goto z
	}
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b2 < 0 {
		goto aK
	}
	ae = b2 + l
z:
	do = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, e, ae, c)
	a = m.M
	t = dp
	goto b
P:
	if bW != 32 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if b3 == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if b4 == 0 {
		goto j
	}
	dq = Fn2090(m, e, b4, l, c)
	a = m.M
	t = dq
	goto b
aK:
	dl = m.G32
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_ExceptionMatches(m, dm)
	a = m.M
	if dn == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ae = l
	goto z
L:
	ds = m.Env.PyList_Append(m, e, c)
	a = m.M
	if ds != -1 {
		r = x
		q = c
		k = d
		goto d
	}
	goto I
	goto I
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, b, r, ct, al, am, aE, an, aF, ao, cu, cv, aG, cw, aH, cx int32
	var aI, s, aJ, cy, aK, cz, aL, t, aM, cA, aN, cB, aO, u, aP, cC int32
	var aQ, cD, aR, v, aS, cE, aT, cF, aU, w, aV, cG, aW, cH, aX, x int32
	var cI, ap, cJ, aY, L, N, O, aq, aZ, ar, a0, cK, p, cL, a1, a2 int32
	var cM, a3, cN, cO, a4, as, cP, cQ, a5, P, cR, cS, cT, a6, cU, at int32
	var cV, y, a7, a8, cW, cX, cY, a9, e, cZ, ba, c0, bb, c1, c2, f int32
	var bc, bd, c3, c4, au, av, be, bf, bg, bh, g, c, bi, bj, c5, c6 int32
	var aw, c7, c8, i, bk, Q, bl, bm, bn, bo, bp, bq, br, bs, R, bt int32
	var bu, c9, da, ax, db, dc, bv, dd, de, ay, df, dg, j, dh, di, z int32
	var A, B, C, D, E, F, G, H, bw, dj, az, dk, I, bx, by, dl int32
	var dm, dn, bz, h, do, dp, aA, aB, bA, bB, bC, bD, k, q, bE, bF int32
	var bG, dq, l, bH, bI, bJ, bK, bL, bM, bN, bO, aC, aD, S, bP, bQ int32
	var n, o, bR, bS, d, bT, J, T, bU, bV, U, bW, bX, V, bY, bZ int32
	var W, b0, b1, X, b2, b3, Y, b4, b5, Z, b6, b7, aa, b8, b9, ca int32
	var ab, dr, ds, dt, ac, cb, cc, ad, cd, ce, ae, cf, cg, af, ch, ci int32
	var ag, cj, ck, ah, cl, cm, ai, cn, co, aj, cp, cq, cr, K int32
	var ak, du, dv, dw, dx int64
	_, _ = cT, dt
	cs = m.G0
	b = cs - 144
	m.G0 = b
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	r = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	du = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	if l3 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 21592
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, P+102398, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto h
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto l
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cn {
		goto l
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = co
	if co != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	cr = m.G1
	Fn2729(m, cr+70269, 1431, cr+2572)
	a = m.M
	K = 0
e:
	m.G0 = b + 144
	return K
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 21592
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ab+102398, b+32)
	a = m.M
	goto f
A:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto n
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto o
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto o
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bX
	if bX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto p
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		goto r
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b3
	if b3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b4 {
		goto s
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b5
	if b5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		K = J
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		K = J
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		K = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	K = J
	goto e
a:
	bT = m.G1
	Fn2729(m, bT+70269, d, bT+2572)
	a = m.M
	J = 0
	goto A
b:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		d = o
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		d = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	d = o
	goto a
B:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
C:
	if aC == 0 {
		d = aD
		goto a
	}
	n = aC
	o = aD
	goto b
c:
	bw = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[12])))
	dk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dj, az, dk)
	a = m.M
	if I == 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bx {
		h = I
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bx + 1
	h = I
D:
	do = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dp = m.G28
	if do == dp {
		goto U
	}
	k = 0
	q = h
	bE = H
	bF = -2147483648
V:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	bG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	l = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[14])))
	if l == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
X:
	bI = m.Env.PyObject_Vectorcall(m, q, bE, bF, l)
	a = m.M
	if k == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto u
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if bI != 0 {
		J = bI
		goto A
	}
	d = 1476
	goto a
G:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	if 1073741823 < ax {
		goto Y
	}
	dc = m.G5
	bv = ax + 1
	*(*int32)(unsafe.Add(a, uint32(dc))) = bv
	ay = bv
Z:
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = df
	if 1073741823 < ay {
		goto aa
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = ay + 1
aa:
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = j
	A = j
	B = j
	C = j
	D = j
	E = j
	F = di
	G = dh
	H = b + 96 | 4
	goto c
H:
	c9 = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ax = da
	goto G
ab:
	a6 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[11])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	cV = *(*int32)(unsafe.Add(a, uint32(at)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cU, at, cV)
	a = m.M
	if y == 0 {
		goto ac
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		e = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	e = y
I:
	cZ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[16])))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bb == 0 {
		goto ad
	}
	c1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, e, ba)
	a = m.M
	f = c1
ae:
	if f != 0 {
		goto af
	}
	aC = 0
	aD = 1470
	S = e
	goto B
w:
	if l2 != 2 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	cK = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(cK)))
	if p < 1073741824 {
		goto ai
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
aj:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	cM = *(*int32)(unsafe.Add(a, uint32(a2)))
	as = cM
ak:
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cP
	if 1073741823 < as {
		goto H
	}
	cQ = m.G5
	a5 = as + 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a5
	ax = a5
	goto G
x:
	ao = 0
	cu = m.G1
	cv = Fn2834(m, l3, l1+l2<<2, b+96, ao, b+64, l2, al, cu+70295, ao)
	a = m.M
	if cv < ao {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		s = aG
		goto al
	}
	cw = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aH {
		goto am
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aH + 1
am:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	s = aI
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ != 0 {
		t = aJ
		goto an
	}
	cy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aK {
		goto ao
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aK + 1
ao:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	t = aL
an:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aM != 0 {
		u = aM
		goto ap
	}
	cA = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aN {
		goto aq
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN + 1
aq:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	u = aO
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP != 0 {
		v = aP
		goto ar
	}
	cC = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aQ {
		goto as
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aQ + 1
as:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	v = aR
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS != 0 {
		w = aS
		goto at
	}
	cE = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aT {
		goto au
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aT + 1
au:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	w = aU
at:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aV != 0 {
		x = aV
		goto av
	}
	cG = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aW {
		goto aw
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aW + 1
aw:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	x = aX
av:
	if 1 < uint32(l2) {
		goto J
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cI == 0 {
		ca = l2
		goto z
	}
	ap = l2 + 1
	if ap == 2 {
		goto J
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b+64+ap<<2)))
	if cJ == 0 {
		ca = ap
		goto z
	}
J:
	aY = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	O = b + 96 | 4
	if t != aY {
		goto ab
	}
	z = aY
	A = s
	B = u
	C = v
	D = w
	E = x
	F = L
	G = N
	H = O
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto x
R:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto y
az:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = p + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	if p < 1073741822 {
		goto aA
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	goto H
ai:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	if p != 1073741823 {
		goto az
	}
	goto aj
aA:
	cO = m.G5
	a4 = p + 3
	*(*int32)(unsafe.Add(a, uint32(cO))) = a4
	as = a4
	goto ak
ac:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto K
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a8, cX)
	a = m.M
	if cY != 0 {
		goto aB
	}
	d = 1470
	goto a
K:
	a9 = Fn2745(m, at)
	a = m.M
	if a9 != 0 {
		e = a9
		goto I
	}
	d = 1470
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ad:
	c2 = m.Env.PyObject_GetAttr(m, e, ba)
	a = m.M
	f = c2
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G28
	if c3 == c4 {
		goto aC
	}
	g = f
	c = 0
	bi = b + 96 | 4
	bj = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	c5 = m.G45
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	aw = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	i = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[19])))
	if i == 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bk + 1
aF:
	Q = m.Env.PyObject_Vectorcall(m, g, bi, bj, i)
	a = m.M
	if c == 0 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if Q != 0 {
		goto aG
	}
	d = 1470
	goto a
aC:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = be + 1
aH:
	bf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bf {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bf + 1
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto O
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	g = au
	c = av
	bi = b + 96
	bj = 3
	goto aD
aE:
	R = 1470
	if c == 0 {
		n = g
		o = R
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		n = g
		o = R
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		n = g
		o = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	o = R
	goto b
aG:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		z = t
		A = s
		B = u
		C = v
		D = w
		E = x
		F = L
		G = N
		H = O
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		z = t
		A = s
		B = u
		C = v
		D = w
		E = x
		F = L
		G = N
		H = O
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	z = t
	A = s
	B = u
	C = v
	D = w
	E = x
	F = L
	G = N
	H = O
	goto c
Y:
	dd = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ay = de
	goto Z
T:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto P
	}
	dl = m.G17
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, by, dm)
	a = m.M
	if dn != 0 {
		goto aJ
	}
	d = 1476
	goto a
P:
	bz = Fn2745(m, az)
	a = m.M
	if bz != 0 {
		h = bz
		goto D
	}
	d = 1476
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
U:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bA {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA + 1
aK:
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto Q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	k = aB
	q = aA
	bE = b + 96
	bF = 1
	goto V
W:
	aC = k
	aD = 1476
	S = q
	goto B
}
func Fn2904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, ct, b, h, ah, ai, ay, aj, az, ak, cu, cv, g, cw, aA, cx int32
	var aB, o, aC, cy, aD, cz, aE, p, aF, cA, aG, cB, aH, q, aI, cC int32
	var aJ, cD, aK, r, aL, cE, aM, cF, aN, s, aO, cG, aP, cH, aQ, t int32
	var aR, cI, aS, cJ, aT, u, aU, cK, aV, cL, aW, v, aX, cM, aY, cN int32
	var w, aZ, a0, i, a1, cO, al, cP, a2, cQ, a3, a4, cR, a5, cS, a6 int32
	var x, y, a7, cT, a8, cU, a9, z, ba, cV, bb, cW, bc, A, bd, cX int32
	var be, cY, bf, B, bg, cZ, bh, c0, bi, C, bj, c1, bk, c2, bl, D int32
	var bm, c3, bn, c4, bo, E, bp, c5, bq, c6, j, c7, br, bs, c8, c9 int32
	var da, bt, bu, F, bv, bw, G, bx, by, H, bz, bA, I, bB, bC, J int32
	var bD, bE, K, bF, bG, L, bH, bI, N, bJ, bK, bL, O, P, Q, R int32
	var S, T, U, V, bM, am, an, ao, ap, aq, ar, as, at, au, bN, db int32
	var av, dc, k, bO, bP, dd, de, df, bQ, d, dg, dh, aw, ax, bR, bS int32
	var bT, bU, c, e, bV, bW, bX, di, f, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, l, W, cb, cc, X, cd, ce, Y, cf, cg int32
	var Z, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co, ad, cp, cq, ae int32
	var cr, cs, n int32
	var af, dj, dk, dl, dm, dn int64
	_, _ = c7, da
	ag = 0
	ct = m.G0
	b = ct - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	h = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	if l3 == ag {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah <= -1 {
		goto b
	}
	if ah == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68787
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	c7 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto J
	}
	br = j + 4913
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	if l2 < 0 {
		goto L
	}
	bs = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, j+102398, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if F == 0 {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bv {
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if G == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if H == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if I == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	bL = m.G1
	Fn2729(m, bL+68761, 2187, bL+2572)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
m:
	bN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[11])))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[12])))
	dc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, db, av, dc)
	a = m.M
	if k == 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		d = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
	d = k
A:
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G28
	if dg == dh {
		goto O
	}
	c = 0
	e = d
	bV = b + 80 | 4
	bW = -2147483648
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bX = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	f = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[26])))
	if f == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bY + 1
R:
	bZ = m.Env.PyObject_Vectorcall(m, e, bV, bW, f)
	a = m.M
	if c == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto n
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto B
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto C
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if bZ == 0 {
		goto a
	}
	l = bZ
S:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if X == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Y == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Z == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aa == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ae == 0 {
		n = l
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cr {
		n = l
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cs
	if cs != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = l
	goto c
d:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	am = O
	an = P
	ao = Q
	ap = R
	aq = S
	ar = T
	as = U
	at = V
	au = bM
	goto m
T:
	if g == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
x:
	switch l2 {
	case 0:
		goto U
	case 1:
		a0 = ag
		goto D
	case 2:
		goto V
	default:
		goto I
	}
y:
	ak = 0
	cu = m.G1
	cv = Fn2834(m, l3, l1+l2<<2, b+80, ak, b+32, l2, ah, cu+68787, ak)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cv < ak {
		goto T
	}
	if g != 0 {
		o = g
		goto W
	}
	cw = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aA {
		goto X
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aA + 1
X:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	o = aB
W:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		p = aC
		goto Y
	}
	cy = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aD {
		goto Z
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aD + 1
Z:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	p = aE
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		q = aF
		goto aa
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto ab
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
ab:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	q = aH
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		r = aI
		goto ac
	}
	cC = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aJ {
		goto ad
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aJ + 1
ad:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	r = aK
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		s = aL
		goto ae
	}
	cE = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aM {
		goto af
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aM + 1
af:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	s = aN
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		t = aO
		goto ag
	}
	cG = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aP {
		goto ah
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aP + 1
ah:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	t = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		u = aR
		goto ai
	}
	cI = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aS {
		goto aj
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aS + 1
aj:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	u = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU != 0 {
		v = aU
		goto ak
	}
	cK = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aV {
		goto al
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aV + 1
al:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	v = aW
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		am = q
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		as = u
		at = v
		au = aX
		goto m
	}
	cM = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aY {
		O = q
		P = o
		Q = p
		R = r
		S = s
		T = t
		U = u
		V = v
		goto d
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aY + 1
	O = q
	P = o
	Q = p
	R = r
	S = s
	T = t
	U = u
	V = v
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	goto y
H:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ay {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ay + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	goto z
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a7 != 0 {
		z = a7
		goto ao
	}
	cT = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a8 {
		goto ap
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a8 + 1
ap:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	z = a9
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba != 0 {
		A = ba
		goto aq
	}
	cV = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < bb {
		goto ar
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = bb + 1
ar:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	A = bc
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 0 {
		B = bd
		goto as
	}
	cX = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < be {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = be + 1
at:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	B = bf
as:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bg != 0 {
		C = bg
		goto au
	}
	cZ = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bh {
		goto av
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bh + 1
av:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	C = bi
au:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bj != 0 {
		D = bj
		goto aw
	}
	c1 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bk {
		goto ax
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bk + 1
ax:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	D = bl
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm != 0 {
		E = bm
		goto ay
	}
	c3 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bn {
		goto az
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bn + 1
az:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	E = bo
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bp != 0 {
		am = z
		an = x
		ao = y
		ap = A
		aq = B
		ar = C
		as = D
		at = E
		au = bp
		goto m
	}
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		O = z
		P = x
		Q = y
		R = A
		S = B
		T = C
		U = D
		V = E
		goto d
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bq + 1
	O = z
	P = x
	Q = y
	R = A
	S = B
	T = C
	U = D
	V = E
	goto d
F:
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aA
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aA:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	x = a4
	y = a6
	goto E
U:
	cP = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a2 {
		goto aB
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a2 + 1
aB:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	a4 = a3
	goto F
D:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		al = a0
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 + 1
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = cO
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if al == 0 {
		a4 = i
		goto F
	}
	x = i
	y = al
	goto E
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	a0 = w
	goto D
J:
	br = j + 5666
	goto K
L:
	bs = 0
	goto M
a:
	ca = m.G1
	Fn2729(m, ca+68761, 2223, ca+2572)
	a = m.M
	l = 0
	goto S
N:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto aE
	}
	dd = m.G17
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bP, de)
	a = m.M
	if df == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bQ = Fn2745(m, av)
	a = m.M
	if bQ == 0 {
		goto a
	}
	d = bQ
	goto A
O:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
aF:
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aG:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	c = ax
	e = aw
	bV = b + 80
	bW = 1
	goto P
Q:
	if c == 0 {
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, cC, b, ab, ac, ad, aF, ae, aG, af, aH, ag, aI, ah, aJ, cD int32
	var cE, aK, cF, aL, cG, aM, C, aN, cH, aO, cI, aP, D, aQ, cJ, aR int32
	var cK, aS, E, cL, ai, cM, aj, F, aT, aU, G, aV, aW, aX, H, aY int32
	var ak, al, am, an, aZ, ao, a0, cN, a1, cO, a2, ap, cP, a3, cQ, a4 int32
	var aq, cR, a5, cS, a6, t, cT, a7, a8, cU, cV, cW, o, p, i, cX int32
	var a9, cY, ar, cZ, ba, c0, c1, d, bb, c2, c3, u, c4, c5, j, bc int32
	var bd, be, bf, bg, bh, c6, bi, bj, as, bk, bl, c7, at, c8, v, bm int32
	var bn, c9, da, db, bo, e, dc, dd, au, av, bp, bq, br, bs, w, bt int32
	var q, bu, de, df, bv, c, bw, bx, by, bz, bA, bB, dg, dh, bC, bD int32
	var bE, bF, bG, di, dj, x, y, bH, bI, aw, ax, bJ, bK, I, f, k int32
	var J, bL, K, bM, bN, bO, bP, bQ, bR, bS, dk, dl, z, A, bT, bU int32
	var ay, az, bV, bW, L, l, N, g, aA, O, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, aB, b8, b9, ca, cb, cc, aC, cd, r, n, dm int32
	var P, aD, aE, ce, h, Q, cf, cg, R, ch, ci, S, cj, ck, T, cl int32
	var cm, U, cn, co, cp, V, dn, do, dp, W, cq, cr, X, cs, ct, Y int32
	var cu, cv, Z, cw, cx, aa, cy, cz, cA, B int32
	var cB, dq, dr, ds int64
	_, _, _ = cT, cW, dp
	s = 0
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	cB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	ab = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	if l3 == s {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto h
	}
	if ac == 0 {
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
		goto C
	case 5:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 44411
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	cT = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	a7 = t + 4913
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	if l2 < 2 {
		goto W
	}
	a8 = 5
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	cU = m.G15
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_Format(m, cV, t+102398, b)
	a = m.M
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
l:
	cA = m.G1
	Fn3161(m, cA+44373, 681, cA+811)
	a = m.M
	B = 0
f:
	m.G0 = b + 128
	return B
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cq {
		goto e
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cr
	if cr != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 44411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 21592
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, V+102398, b+32)
	a = m.M
	goto h
c:
	cX = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[30])))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if ba == 0 {
		goto Y
	}
	c0 = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, ar, a9)
	a = m.M
	d = c0
Z:
	if d == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
aa:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[31])))
	u = m.Env.PyNumber_Add(m, c3, cY)
	a = m.M
	if u == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if j == 0 {
		goto a
	}
	c6 = m.G5
	if j != c6 {
		goto ac
	}
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		h = bi
		goto g
	}
	as = m.G5
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	P = as
	aD = as
	aE = bk
ad:
	if 1073741823 < aE {
		h = P
		goto g
	}
	ce = aE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ce
	if ce != 0 {
		h = P
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	h = P
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto p
	}
	cl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cl {
		goto p
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cm
	if cm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		B = h
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cn {
		B = h
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = co
	if co != 0 {
		B = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = h
	goto f
x:
	aj = 0
	switch l2 + -2 {
	case 0:
		ak = s
		al = aj
		am = aj
		goto H
	case 1:
		aW = aj
		aX = s
		goto I
	case 2:
		aU = s
		goto J
	case 3:
		goto ae
	default:
		goto T
	}
y:
	cD = m.G1
	cE = Fn3268(m, l3, l1+l2<<2, b+64, b+96, l2, ac, cD+44411)
	a = m.M
	if cE < 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK != 0 {
		C = aK
		goto af
	}
	cF = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aL {
		goto ag
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aL + 1
ag:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	C = aM
af:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aN != 0 {
		D = aN
		goto ah
	}
	cH = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aO {
		goto ai
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aO + 1
ai:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	D = aP
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ != 0 {
		E = aQ
		goto aj
	}
	cJ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aR {
		goto ak
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aR + 1
ak:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	E = aS
aj:
	if 1 < uint32(l2) {
		o = E
		p = C
		i = D
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cL == 0 {
		cp = l2
		goto D
	}
	ai = l2 + 1
	if ai == 2 {
		o = E
		p = C
		i = D
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+96+ai<<2)))
	if cM == 0 {
		cp = ai
		goto D
	}
	o = E
	p = C
	i = D
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	goto y
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	goto A
C:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	goto B
S:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	goto C
H:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	if al != 0 {
		ap = al
		goto as
	}
	cN = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a1 {
		goto at
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a1 + 1
at:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	ap = a2
as:
	if am != 0 {
		aq = am
		goto au
	}
	cP = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a3 {
		goto av
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3 + 1
av:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	aq = a4
au:
	if ak != 0 {
		o = ak
		p = ap
		i = aq
		goto c
	}
	cR = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a5 {
		goto aw
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a5 + 1
aw:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	o = a6
	p = ap
	i = aq
	goto c
I:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	ak = aX
	al = H
	am = aW
	goto H
J:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	aW = G
	aX = aU
	goto I
ae:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	aU = F
	goto J
U:
	a7 = t + 5666
	goto V
W:
	a8 = 2
	goto X
Y:
	c1 = m.Env.PyObject_GetAttr(m, ar, a9)
	a = m.M
	d = c1
	goto Z
b:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	P = r
	aD = n
	aE = dm
	goto ad
q:
	cd = m.G1
	Fn3161(m, cd+44373, aC, cd+811)
	a = m.M
	r = 0
	n = c
	goto b
r:
	cc = m.G1
	Fn3161(m, cc+44373, 697, cc+811)
	a = m.M
	r = 0
	n = j
	goto b
a:
	cb = m.G1
	Fn3161(m, cb+44373, 694, cb+811)
	a = m.M
	h = 0
	goto g
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		goto a
	}
	aB = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		b9 = aB
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto a
	}
	b9 = b8
aA:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ac:
	bl = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[33])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[34])))
	c8 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c7, at, c8)
	a = m.M
	if v == 0 {
		goto aB
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		e = v
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
	e = v
K:
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G28
	if dc == dd {
		goto aC
	}
	w = e
	bt = b + 68
	q = 0
	bu = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	bv = 0
	c = Fn3151(m, w, bt, bu, bv)
	a = m.M
	if q == bv {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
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
	if c == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dg = m.G5
	if p == dg {
		goto aE
	}
	dh = m.G5
	if i == dh {
		goto N
	}
	bC = Fn3343(m, i, o)
	a = m.M
	if 0 <= bC {
		goto aF
	}
	aC = 701
	goto q
aB:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aG
	}
	c9 = m.G17
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bn, da)
	a = m.M
	if db == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bo = Fn3164(m, at)
	a = m.M
	if bo == 0 {
		goto r
	}
	e = bo
	goto K
aC:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
aI:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto O
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	w = au
	bt = b + 64
	q = av
	bu = 3
	goto aD
d:
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		r = b4
		n = c
		goto b
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = b5 + 1
	r = b6
	n = c
	goto b
P:
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto d
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dl = m.G28
	if dk == dl {
		goto aK
	}
	L = b + 68
	l = c
	N = -2147483648
	g = 0
t:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	O = Fn3151(m, l, L, N, aA)
	a = m.M
	if g == aA {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto u
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if O != 0 {
		goto aL
	}
	aC = 705
	goto q
N:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aM:
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = m.G28
	if di == dj {
		goto aN
	}
	I = b + 64 | 4
	f = 0
	k = c
	J = -2147483645
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bL = 0
	K = Fn3151(m, k, I, J, bL)
	a = m.M
	if f == bL {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if K != 0 {
		goto aO
	}
	aC = 703
	goto q
aF:
	if bC == 0 {
		goto N
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		r = bD
		n = c
		goto b
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	r = bF
	n = c
	goto b
aN:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bH {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bH + 1
aP:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + 1
aQ:
	aw = 4
	ax = b + 64
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		I = ax
		f = y
		k = x
		J = aw
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = ax
	f = y
	k = x
	J = aw
	goto v
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR == 0 {
		b3 = K
		goto P
	}
	goto d
aK:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bT + 1
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bU + 1
aS:
	ay = 1
	az = b + 64
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		L = az
		l = z
		N = ay
		g = A
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	L = az
	l = z
	N = ay
	g = A
	goto t
aL:
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto d
	}
	b3 = O
	goto P
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, e, bH, i, s, t, X, bI, bJ, bK, bL, u, Y, bM, bN int32
	var v, Z, bO, bP, w, aa, bQ, bR, x, ab, bS, bT, y, ac, bU, bV int32
	var z, ad, bW, bX, A, ae, bY, bZ, B, af, b0, b1, C, ag, b2, b3 int32
	var D, ah, b4, b5, E, ai, aj, b6, j, ak, F, al, b7, am, b8, an int32
	var G, b9, k, ca, cb, cc, l, ao, cd, ce, H, ap, cf, cg, I, aq int32
	var ch, ci, J, ar, cj, ck, K, as, cl, cm, L, at, cn, co, N, au int32
	var cp, cq, O, av, cr, cs, P, aw, ct, cu, Q, ax, cv, cw, R, ay int32
	var cx, cy, S, az, aA, cz, n, aB, T, aC, cA, aD, cB, aE, g, h int32
	var cC, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c, cD, aR int32
	var cE, o, cF, cG, cH, p, U, q, aS, aT, aU, aV, cI, aW, aX, cJ int32
	var aY, cK, aZ, cL, cM, a0, cN, a1, cO, a2, cP, cQ, a3, cR, a4, cS int32
	var a5, cT, cU, a6, cV, a7, cW, a8, cX, cY, a9, cZ, ba, c0, bb, c1 int32
	var c2, bc, c3, bd, c4, be, c5, c6, bf, c7, bg, c8, bh, c9, da, bi int32
	var db, bj, dc, bk, dd, de, bl, df, bm, dg, bn, dh, di, bo, dj, bp int32
	var dk, bq, dl, dm, br, dn, bs, do, bt, dp, dq, bu, dr, bv, ds, bw int32
	var dt, du, bx, by, bz, bA, d, bB, V, W, r, bC, bD, bE, bF int32
	var f, dv, dw, dx, dy, dz, dA, dB int64
	_, _ = cc, cH
	bG = m.G0
	b = bG - 192
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	e = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	dv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	if l3 == 0 {
		goto f
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < i {
		p = i
		goto c
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, o+102398, b)
	a = m.M
	p = 0
c:
	U = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+128+U)))
	if q == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	aU = U + 4
	if aU != 56 {
		U = aU
		goto l
	}
	aV = m.G1
	Fn3936(m, aV+74061, 51, aV+2554)
	a = m.M
	bF = 0
m:
	m.G0 = b + 192
	return bF
h:
	aX = 0
	if aX <= aW {
		goto n
	}
	d = 56
a:
	bB = m.G1
	Fn3936(m, bB+74061, d, bB+2554)
	a = m.M
	V = aX
i:
	W = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+128+W)))
	if r == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bE = W + 4
	if bE != 56 {
		W = bE
		goto o
	}
	bF = V
	goto m
p:
	cI = m.Env.PyObject_SetAttr(m, c, aF, aQ)
	a = m.M
	aW = cI
	goto h
b:
	cC = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[45])))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if aR == 0 {
		goto p
	}
	cE = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aQ)
	a = m.M
	aW = cE
	goto h
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 1073741824 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
r:
	ce = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[44])))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
t:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cf != 0 {
		goto u
	}
	cg = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[44])))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
u:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch != 0 {
		goto w
	}
	ci = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[44])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
w:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		goto y
	}
	ck = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[46])))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cl != 0 {
		goto A
	}
	cm = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[47])))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
A:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cn != 0 {
		goto C
	}
	co = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[44])))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
C:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cp != 0 {
		goto E
	}
	cq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[44])))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
E:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		goto G
	}
	cs = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[44])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ct != 0 {
		goto I
	}
	cu = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[48])))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
I:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cv != 0 {
		goto K
	}
	cw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[49])))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
K:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cx != 0 {
		goto M
	}
	cy = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
M:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aA != 0 {
		T = aA
		goto O
	}
	cz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	T = n
O:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aC != 0 {
		g = T
		h = aC
		goto b
	}
	cA = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aD {
		goto Q
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aD + 1
Q:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	g = T
	h = aE
	goto b
g:
	bI = m.G1
	bJ = Fn3991(m, l3, l1+l2<<2, b+64, b+128, l2, s, bI+78734)
	a = m.M
	if bJ < 0 {
		p = i
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bK != 0 {
		goto R
	}
	bL = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[44])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM != 0 {
		goto T
	}
	bN = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[44])))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
T:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		goto V
	}
	bP = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44])))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bQ != 0 {
		goto X
	}
	bR = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[46])))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
X:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bS != 0 {
		goto Z
	}
	bT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[47])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bU != 0 {
		goto ab
	}
	bV = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[44])))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bW != 0 {
		goto ad
	}
	bX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[44])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		goto af
	}
	bZ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[44])))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 != 0 {
		goto ah
	}
	b1 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[48])))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b2 != 0 {
		goto aj
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[49])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 != 0 {
		goto al
	}
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
al:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		F = aj
		goto an
	}
	b6 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[50])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
	F = j
an:
	al = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if al != 0 {
		G = al
		goto ap
	}
	b7 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < am {
		goto aq
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = am + 1
aq:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	G = an
ap:
	if l2 != 0 {
		g = F
		h = G
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b9 != 0 {
		g = F
		h = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, k+102398, b+32)
	a = m.M
	p = i
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		goto t
	}
	goto r
n:
	cJ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[51])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if aZ == 0 {
		goto as
	}
	cL = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, aP)
	a = m.M
	a0 = cL
at:
	if 0 <= a0 {
		goto au
	}
	d = 57
	goto a
as:
	cM = m.Env.PyObject_SetAttr(m, c, aY, aP)
	a = m.M
	a0 = cM
	goto at
au:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[52])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if a2 == 0 {
		goto av
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, aO)
	a = m.M
	a3 = cP
aw:
	if 0 <= a3 {
		goto ax
	}
	d = 58
	goto a
av:
	cQ = m.Env.PyObject_SetAttr(m, c, a1, aO)
	a = m.M
	a3 = cQ
	goto aw
ax:
	cR = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if a5 == 0 {
		goto ay
	}
	cT = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, aN)
	a = m.M
	a6 = cT
az:
	if 0 <= a6 {
		goto aA
	}
	d = 59
	goto a
ay:
	cU = m.Env.PyObject_SetAttr(m, c, a4, aN)
	a = m.M
	a6 = cU
	goto az
aA:
	cV = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[54])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+76))
	if a8 == 0 {
		goto aB
	}
	cX = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, aM)
	a = m.M
	a9 = cX
aC:
	if 0 <= a9 {
		goto aD
	}
	d = 60
	goto a
aB:
	cY = m.Env.PyObject_SetAttr(m, c, a7, aM)
	a = m.M
	a9 = cY
	goto aC
aD:
	cZ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[55])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bb == 0 {
		goto aE
	}
	c1 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, aL)
	a = m.M
	bc = c1
aF:
	if 0 <= bc {
		goto aG
	}
	d = 61
	goto a
aE:
	c2 = m.Env.PyObject_SetAttr(m, c, ba, aL)
	a = m.M
	bc = c2
	goto aF
aG:
	c3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[56])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if be == 0 {
		goto aH
	}
	c5 = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, aK)
	a = m.M
	bf = c5
aI:
	if 0 <= bf {
		goto aJ
	}
	d = 62
	goto a
aH:
	c6 = m.Env.PyObject_SetAttr(m, c, bd, aK)
	a = m.M
	bf = c6
	goto aI
aJ:
	c7 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bh == 0 {
		goto aK
	}
	c9 = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, aJ)
	a = m.M
	bi = c9
aL:
	if 0 <= bi {
		goto aM
	}
	d = 63
	goto a
aK:
	da = m.Env.PyObject_SetAttr(m, c, bg, aJ)
	a = m.M
	bi = da
	goto aL
aM:
	db = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bk == 0 {
		goto aN
	}
	dd = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, aI)
	a = m.M
	bl = dd
aO:
	if 0 <= bl {
		goto aP
	}
	d = 64
	goto a
aN:
	de = m.Env.PyObject_SetAttr(m, c, bj, aI)
	a = m.M
	bl = de
	goto aO
aP:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[59])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bn == 0 {
		goto aQ
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, aH)
	a = m.M
	bo = dh
aR:
	if 0 <= bo {
		goto aS
	}
	d = 65
	goto a
aQ:
	di = m.Env.PyObject_SetAttr(m, c, bm, aH)
	a = m.M
	bo = di
	goto aR
aS:
	dj = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[60])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bq == 0 {
		goto aT
	}
	dl = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, aG)
	a = m.M
	br = dl
aU:
	if 0 <= br {
		goto aV
	}
	d = 66
	goto a
aT:
	dm = m.Env.PyObject_SetAttr(m, c, bp, aG)
	a = m.M
	br = dm
	goto aU
aV:
	dn = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[61])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bt == 0 {
		goto aW
	}
	dp = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, g)
	a = m.M
	bu = dp
aX:
	if 0 <= bu {
		goto aY
	}
	d = 67
	goto a
aW:
	dq = m.Env.PyObject_SetAttr(m, c, bs, g)
	a = m.M
	bu = dq
	goto aX
aY:
	dr = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[62])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bw == 0 {
		goto aZ
	}
	dt = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, h)
	a = m.M
	bx = dt
a0:
	if 0 <= bx {
		goto a1
	}
	d = 68
	goto a
aZ:
	du = m.Env.PyObject_SetAttr(m, c, bv, h)
	a = m.M
	bx = du
	goto a0
a1:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		V = by
		goto i
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	V = bA
	goto i
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cg, b, ch, ai, aj, aM, ci, cj, v, Q, ck, cl, cm, R, aN int32
	var d, S, cn, co, aO, T, cp, cq, cr, aP, aQ, y, cs, ak, w, ct int32
	var aR, al, aS, am, aT, cu, z, i, j, aU, aV, cv, cw, f, aW, aX int32
	var cx, cy, aY, aZ, a0, an, U, ao, a1, x, ap, a2, a3, a4, a5, a6 int32
	var a7, a8, V, aq, cz, o, p, cA, a9, cB, cC, cD, cE, cF, ar, ba int32
	var as, bb, cG, bc, at, bd, cH, cI, au, cJ, av, cK, q, cL, r, cM int32
	var be, cN, cO, cP, cQ, cR, aw, bf, ax, bg, cS, bh, ay, bi, cT, cU int32
	var az, cV, cW, cX, aA, A, bj, cY, cZ, s, bk, bl, bm, bn, c0, c1 int32
	var bo, c2, c3, c4, c5, bp, c6, c7, G, bq, br, W, c8, bs, bt, H int32
	var B, C, bu, X, bv, bw, bx, by, I, bz, bA, bB, c, c9, k, da int32
	var bC, db, aB, dc, bD, bE, l, dd, de, df, dg, dh, Y, bF, bG, di int32
	var J, aC, bH, aD, bI, bJ, bK, bL, K, bM, aE, aF, aG, dj, dk, aH int32
	var bN, dl, dm, L, bO, dn, do, N, bP, Z, bQ, dp, D, bR, dq, dr int32
	var t, bS, bT, aa, aI, bU, ds, dt, bV, du, dv, dw, dx, ab, dy, dz int32
	var E, bW, bX, bY, bZ, b0, b1, g, h, e, ac, b2, b3, ad, b4, b5 int32
	var ae, b6, b7, b8, b9, ca, dA, cb, cc, aJ, aK, af, ag, cd, u, n int32
	var ah, ce, cf, O, P int32
	var dB int64
	var F float64
	_, _, _, _ = cm, cr, c5, dx
	aL = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	ch = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dB
	if l3 == aL {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto d
	}
	if ai == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 65309
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 102944
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, T+102398, b+32)
	a = m.M
d:
	bB = m.G1
	Fn4131(m, bB+65299, 21, bB+1148)
	a = m.M
	O = 0
	P = b
h:
	m.G0 = P + 112
	return O
f:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if ah == 0 {
		O = u
		P = n
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ce {
		O = u
		P = n
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cf
	if cf != 0 {
		O = u
		P = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	O = u
	P = n
	goto h
C:
	if 1073741823 < aK {
		u = af
		n = ag
		goto f
	}
	cd = aK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd
	if cd != 0 {
		u = af
		n = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	u = af
	n = ag
	goto f
c:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if cb <= 1073741823 {
		goto U
	}
	u = c
	n = b
	goto f
a:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ae == 0 {
		goto r
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b9
	if b9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ca = m.G1
	Fn4131(m, ca+65299, h, ca+1148)
	a = m.M
	if g != 0 {
		goto V
	}
	u = 0
	n = b
	goto f
e:
	c9 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[64])))
	da = m.G5
	if k == da {
		goto D
	}
	if c == k {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = m.G22
	if bC != db {
		goto W
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(aB) {
		goto X
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if base.F64_lt(F, base.F64_convert_i32_s(dc*(1-aB&3))) == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dp = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[65])))
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bR {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bR + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	t = m.Env.PyObject_VectorcallMethod(m, dr, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto E
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	aa = 42
	aI = 0
	if t == aI {
		g = c
		h = aa
		e = aI
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = m.G11
	if bU == ds {
		goto F
	}
	dt = m.G5
	if t == dt {
		goto F
	}
	bV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, bV+21363, b+16)
	a = m.M
	g = c
	h = aa
	e = aI
	goto a
Z:
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(y)+92))
	ak = cs
aa:
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	if w == 0 {
		goto ab
	}
	ct = m.G5
	if w != ct {
		goto ac
	}
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if aR != 0 {
		ak = aR
		goto aa
	}
	al = 0
	z = al
	i = al
	j = al
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aU + 1
ae:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cw, b+88, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if f == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G25
	if cx != cy {
		goto af
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY <= 1073741823 {
		goto ag
	}
	x = f
t:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	if i == ap {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if j == 0 {
		c = x
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		c = x
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		c = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = x
	goto e
ah:
	if v == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+87)))
	if co&1 == S {
		goto Z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	c = d
	goto e
A:
	if l2 != 1 {
		goto T
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	d = R
	goto w
B:
	ci = m.G1
	cj = Fn4171(m, l3, l1+l2<<2, b+88, b+84, l2, ai, ci+65309)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cj < 0 {
		goto ah
	}
	if l2 != 0 {
		d = v
		goto w
	}
	if v != 0 {
		d = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q + 65309
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q + 102944
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+102398, b+64)
	a = m.M
	goto d
S:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	goto B
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
ak:
	am = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aT + 1
al:
	cu = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	z = w
	i = am
	j = cu
	goto ad
j:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	aq = *(*int32)(unsafe.Add(a, uint32(y)+88))
	cz = m.G4
	if aq == V {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cz)))
	if o == p {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)+84))
	if a9&67108864 == 0 {
		goto am
	}
	cB = Fn4172(m, o, p)
	a = m.M
	au = cB
H:
	if au != 0 {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	av = cJ
an:
	if av == 0 {
		goto k
	}
	cK = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q = cK
ao:
	cL = m.G15
	r = *(*int32)(unsafe.Add(a, uint32(cL)))
	if q == r {
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cM)+84))
	if be&67108864 == 0 {
		goto ap
	}
	cN = Fn4172(m, q, r)
	a = m.M
	az = cN
I:
	if az != 0 {
		goto b
	}
k:
	cV = m.G35
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn4173(m, y, cW)
	a = m.M
	if cX != 0 {
		goto b
	}
	B = 37
	C = V
J:
	bu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = z
	if X == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bv {
		goto x
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	I = 0
	if j == I {
		g = I
		h = B
		e = C
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		g = I
		h = B
		e = C
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		g = I
		h = B
		e = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = I
	h = B
	e = C
	goto a
aq:
	if 1073741823 < an {
		goto j
	}
	a8 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
K:
	if 1073741823 < ao {
		x = U
		goto t
	}
	a1 = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		x = U
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = U
	goto t
af:
	a0 = m.Env.PyNumber_Long(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if a0 == 0 {
		goto aq
	}
	U = a0
	ao = an
	goto K
ag:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	U = f
	ao = aZ
	goto K
b:
	aA = m.G1
	Fn4131(m, aA+65299, 37, aA+1148)
	a = m.M
	Fn4174(m, y, b+104, b+108, b+100)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[68])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	s = m.Env.PyObject_VectorcallMethod(m, cZ, b+88, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	bm = 40
	if s == 0 {
		H = bm
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c0 = m.G11
	if bn == c0 {
		goto M
	}
	c1 = m.G5
	if s == c1 {
		goto M
	}
	bo = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 21735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+21363, b)
	a = m.M
	B = bm
	C = s
	goto J
am:
	cC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+84))
	if -1 < cD {
		goto l
	}
	if -1 < a9 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if cE&1073741824 == 0 {
		goto l
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cF&64 == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ar == 0 {
		goto as
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if ba < 1 {
		q = o
		goto ao
	}
	as = ar + 16
	bb = ba
at:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if cG == p {
		goto b
	}
	bc = bb + -1
	if bc == 0 {
		av = aq
		goto an
	}
	as = as + 4
	bb = bc
	goto at
l:
	cI = m.Env.PyErr_GivenExceptionMatches(m, o, p)
	a = m.M
	au = cI
	goto H
as:
	at = o
au:
	if at == 0 {
		goto av
	}
	bd = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bd == p {
		goto b
	}
	at = bd
	goto au
av:
	cH = m.G20
	au = base.B2i32(p == cH)
	goto H
ap:
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	if -1 < cP {
		goto m
	}
	if -1 < be {
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if cQ&1073741824 == 0 {
		goto m
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if cR&64 == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if aw == 0 {
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bf < 1 {
		goto k
	}
	ax = aw + 16
	bg = bf
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cS == r {
		goto b
	}
	bh = bg + -1
	if bh == 0 {
		goto k
	}
	ax = ax + 4
	bg = bh
	goto ax
m:
	cU = m.Env.PyErr_GivenExceptionMatches(m, q, r)
	a = m.M
	az = cU
	goto I
aw:
	ay = q
ay:
	if ay == 0 {
		goto az
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bi == r {
		goto b
	}
	ay = bi
	goto ay
az:
	cT = m.G20
	az = base.B2i32(r == cT)
	goto I
g:
	B = H
	C = 0
	goto J
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	c6 = m.G35
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	G = Fn4124(m, c7, b+92, -2147483647, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	W = 39
	if G == 0 {
		H = W
		goto g
	}
	c8 = m.G5
	Fn4175(m, G, c8)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		H = W
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		H = W
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = W
	goto g
O:
	if bQ == 0 {
		goto c
	}
	goto i
n:
	bQ = int32(uint32(Z) >> 31)
	goto O
z:
	if N == 0 {
		goto c
	}
	if J&2 != 0 {
		goto aA
	}
	bP = N
aB:
	Z = bP
	goto n
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	N = dn - do
	goto z
o:
	bO = 0
	if bO <= L {
		bQ = L
		goto O
	}
	g = c
	h = 41
	e = bO
	goto a
D:
	dl = m.Env.PyObject_RichCompare(m, c, k, int32(0))
	a = m.M
	dm = Fn4176(m, dl)
	a = m.M
	L = dm
	goto o
W:
	di = m.G25
	if bC != di {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if J != aC {
		goto aD
	}
	K = int32(uint32(J) >> 3)
aE:
	if K == 0 {
		goto c
	}
	if K == 1 {
		goto aC
	}
	bM = K<<2 + 8
	aE = c + bM
	aF = K
	aG = k + bM
aF:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	dk = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = dj - dk
	if uint32(aF) < 2 {
		N = aH
		goto z
	}
	bN = -4
	if aH == 0 {
		aE = aE + bN
		aF = aF + -1
		aG = aG + bN
		goto aF
	}
	N = aH
	goto z
X:
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto aG
	}
	if base.F64_lt(F, float64(0)) == 0 {
		goto c
	}
	goto i
aG:
	bD = aB & 3
	if base.F64_ge(F, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bD) {
		goto c
	}
	if base.F64_lt(F, float64(1.073741824e+09)) != 0 {
		goto i
	}
aI:
	bE = 0
	l = m.Env.PyObject_RichCompare(m, c, k, bE)
	a = m.M
	if l != 0 {
		goto aJ
	}
	g = c
	h = 41
	e = bE
	goto a
aH:
	if bD == 0 {
		goto i
	}
	if base.F64_gt(F, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto aI
aJ:
	dd = m.G23
	if l == dd {
		goto P
	}
	de = m.G24
	if l == de {
		goto P
	}
	df = m.G5
	if l != df {
		goto aK
	}
P:
	dg = m.G23
	Y = base.B2i32(l == dg)
aL:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		L = Y
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		L = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	L = Y
	goto o
aK:
	dh = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	Y = dh
	goto aL
aD:
	bH = 3
	aD = J & bH
	bI = aC & bH
	if !(uint32(aD) <= uint32(bI)) {
		Z = -1
		goto n
	}
	if !(uint32(bI) <= uint32(aD)) {
		Z = 1
		goto n
	}
	bJ = 3
	bK = int32(uint32(J) >> (uint(bJ) % 32))
	bL = (bK - int32(uint32(aC)>>(uint(bJ)%32))) * (1 - aD)
	if bL != 0 {
		Z = bL
		goto n
	}
	K = bK
	goto aE
aA:
	bP = 0 - N
	goto aB
F:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	dy = m.G35
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	E = Fn4124(m, dz, b+92, -2147483647, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if E == bY {
		g = c
		h = aa
		e = ab
		goto a
	}
	bZ = 0
	Fn4175(m, E, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = aa
	e = bZ
	goto a
V:
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = g
	aK = dA
	af = 0
	ag = b
	goto C
U:
	cc = cb + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	aJ = c
	aK = cc
	af = c
	ag = b
	goto C
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, U, b7, V, W, an, X, ao, Y, ap, Z, aq, b8, b9, ar int32
	var ca, as, cb, at, w, cc, aa, cd, ab, ce, C, au, ac, ad, av, ae int32
	var aw, af, ax, cf, ay, cg, az, x, ch, aA, aB, ci, cj, ck, r, k int32
	var cl, cm, cn, l, aC, ag, co, aD, aE, D, ah, cp, cq, cr, aF, aG int32
	var cs, ct, g, aH, aI, aJ, cu, cv, d, aK, ai, aL, aM, aN, aO, cw int32
	var aj, cx, y, aP, aQ, cy, cz, cA, aR, n, h, aS, aT, cB, cC, cD int32
	var cE, aU, aV, aW, aX, aY, cF, aZ, cG, a0, cH, cI, e, a1, cJ, a2 int32
	var cK, a3, cL, cM, s, cN, cO, E, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, cP, ak, cQ, z, bd, be, cR, cS, cT, bf, o, i, bg, bh, cU int32
	var cV, cW, cX, bi, bj, bk, bl, cY, bm, cZ, bn, c0, c1, f, bo, c2 int32
	var bp, c3, bq, c4, c5, t, c6, c7, F, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, u, A, v, bB, bC, bD, bE, G, H, I, bF, bG, p int32
	var q, bH, bI, bJ, bK, c, bL, c8, J, al, bM, bN, j, K, bO, bP int32
	var L, bQ, bR, N, bS, bT, O, bU, bV, am, P, c9, da, db, Q, bW int32
	var bX, R, bY, bZ, S, b0, b1, T, b2, b3, b4, B int32
	var b5, dc, dd int64
	_, _, _ = ch, ck, db
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	U = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	dc = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21592
	ch = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto U
	}
	aA = x + 4913
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 3 {
		goto W
	}
	aB = 4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+102398, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	b4 = m.G1
	Fn4131(m, b4+30957, 289, b4+1148)
	a = m.M
	B = 0
d:
	m.G0 = b + 112
	return B
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 31122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 21592
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+102398, b+32)
	a = m.M
	goto h
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto Y
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+42410)
	a = m.M
x:
	bN = m.G1
	Fn4131(m, bN+30957, 290, bN+1148)
	a = m.M
	j = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		B = j
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		B = j
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		B = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = j
	goto d
s:
	switch l2 + -3 {
	case 0:
		ac = 0
		goto y
	case 1:
		goto Z
	default:
		goto T
	}
t:
	b8 = m.G1
	b9 = Fn4171(m, l3, l1+l2<<2, b+64, b+96, l2, V, b8+31122)
	a = m.M
	if b9 < 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		w = ar
		goto aa
	}
	ca = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < as {
		goto ab
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = as + 1
ab:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	w = at
aa:
	if 2 < uint32(l2) {
		r = w
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cc != 0 {
		goto ac
	}
	am = l2
	goto l
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	goto v
S:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto w
ac:
	aa = l2 + 1
	if aa == 3 {
		r = w
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if cd == 0 {
		am = aa
		goto l
	}
	ab = l2 + 2
	if ab == 3 {
		r = w
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+96+ab<<2)))
	if ce == 0 {
		am = ab
		goto l
	}
	r = w
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ac != 0 {
		r = ac
		goto b
	}
	cf = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ay {
		goto ak
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay + 1
ak:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	r = az
	goto b
Z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	ac = C
	goto y
U:
	aA = x + 5666
	goto V
W:
	aB = 3
	goto X
Y:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
am:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = b + 68
	aE = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[72])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[73])))
	if ah != cp {
		goto an
	}
	aF = 24
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(D+aF)))
	if aG == 0 {
		goto z
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aD, -2147483646, 0)
	a = m.M
	g = cs
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if g == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483644), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto p
	}
	ai = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		aM = ai
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL
ar:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto x
	}
	aO = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[76])))
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cw, aj, cx)
	a = m.M
	if y == 0 {
		goto as
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		n = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	n = y
B:
	h = Fn4211(m, ag, n)
	a = m.M
	if h != 0 {
		goto at
	}
	G = 0
	H = 291
	I = n
au:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		p = G
		q = H
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		p = G
		q = H
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = G
	q = H
q:
	if p == 0 {
		c = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		c = q
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		c = q
		goto a
	}
	bJ = p
	bK = q
av:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	c = bK
a:
	bL = m.G1
	Fn4131(m, bL+30957, c, bL+1148)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 0
	al = c8
aw:
	if 1073741823 < al {
		j = J
		goto e
	}
	bM = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		j = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = J
	goto e
z:
	ct = m.Env.PyObject_VectorcallDict(m, D, aD, int32(-2147483646), int32(0))
	a = m.M
	g = ct
	goto ap
an:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if cq&8 == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	aF = cr
	goto ao
as:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto C
	}
	cy = m.G17
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aQ, cz)
	a = m.M
	if cA != 0 {
		goto ax
	}
	c = 291
	goto a
C:
	aR = Fn4137(m, aj)
	a = m.M
	if aR != 0 {
		n = aR
		goto B
	}
	c = 291
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
at:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cB = m.G23
	if h == cB {
		goto E
	}
	cC = m.G24
	if h == cC {
		goto E
	}
	cD = m.G5
	if h != cD {
		goto ay
	}
E:
	cE = m.G23
	aW = base.B2i32(h == cE)
az:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if aW == 0 {
		goto f
	}
	cF = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[77])))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a0 == 0 {
		goto aA
	}
	cH = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	e = cH
aB:
	if e != 0 {
		goto aC
	}
	c = 292
	goto a
r:
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if u == 0 {
		c = v
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		c = v
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		c = v
		goto a
	}
	bJ = u
	bK = v
	goto av
ay:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aU <= aV {
		aW = aV
		goto az
	}
	u = aU
	A = h
	v = 291
	goto r
f:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[75])))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ak, cQ)
	a = m.M
	if z == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		o = z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bd + 1
	o = z
H:
	i = Fn4211(m, ag, o)
	a = m.M
	if i != 0 {
		goto aE
	}
	u = 0
	A = o
	v = 293
	goto r
aA:
	cI = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	e = cI
	goto aB
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aF:
	cJ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[79])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a3 == 0 {
		goto aG
	}
	cL = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	s = cL
aH:
	if s != 0 {
		goto aI
	}
	G = e
	H = 292
	I = e
	goto au
aG:
	cM = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	s = cM
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, cO, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if E == 0 {
		c = 292
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
aD:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto L
	}
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT != 0 {
		goto aJ
	}
	c = 293
	goto a
L:
	bf = Fn4137(m, ak)
	a = m.M
	if bf != 0 {
		o = bf
		goto H
	}
	c = 293
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	cU = m.G23
	if i == cU {
		goto N
	}
	cV = m.G24
	if i == cV {
		goto N
	}
	cW = m.G5
	if i != cW {
		goto aK
	}
N:
	cX = m.G23
	bj = base.B2i32(i == cX)
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if bj == 0 {
		goto g
	}
	cY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[81])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bn == 0 {
		goto aM
	}
	c0 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	f = c0
aN:
	if f != 0 {
		goto aO
	}
	c = 294
	goto a
aK:
	bi = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bi {
		bj = bi
		goto aL
	}
	p = i
	q = 293
	goto q
g:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz <= 1073741823 {
		goto aP
	}
	j = d
	goto e
aM:
	c1 = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	f = c1
	goto aN
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aQ:
	c2 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[79])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bq == 0 {
		goto aR
	}
	c4 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	t = c4
aS:
	if t != 0 {
		goto aT
	}
	u = f
	A = f
	v = 294
	goto r
aR:
	c5 = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	t = c5
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if F == 0 {
		c = 294
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto g
aP:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	J = d
	al = bA
	goto aw
}
func Fn5999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cT, b, aS, am, an, aT, ao, aU, ap, aV, aq, cU, cV, aW, cW int32
	var aX, cX, aY, P, cY, ar, cZ, Q, aZ, as, at, a0, au, a1, c0, a2 int32
	var c1, a3, y, c2, a4, a5, c3, c4, c5, z, a6, n, A, a7, e, c6 int32
	var a8, c7, a9, c8, c9, f, ba, bb, da, db, bc, bd, be, R, dc, bf int32
	var av, aw, bg, dd, ax, S, T, U, bh, V, d, B, bi, o, g, h int32
	var de, df, bj, dg, ay, bk, az, bl, bm, aA, aB, bn, bo, dh, di, dj int32
	var aC, bp, bq, br, bs, bt, bu, dk, bv, dl, bw, dm, dn, bx, x, by int32
	var bz, do, bA, dp, bB, dq, dr, l, bC, bD, ds, dt, bE, bF, aD, bG int32
	var bH, bI, c, W, bJ, du, dv, bK, bL, X, bM, dw, bN, aE, bO, bP int32
	var C, dx, dy, dz, dA, aF, bQ, bR, dB, dC, dD, Y, bS, aG, bT, bU int32
	var aH, bV, D, E, bW, bX, j, bY, bZ, dE, aI, v, F, b0, dF, dG int32
	var b1, b2, b3, b4, b5, i, k, b6, b7, b8, b9, aJ, ca, p, cb, cc int32
	var dH, aK, dI, dJ, cd, ce, aL, aM, cf, cg, ch, dK, ci, cj, dL, dM int32
	var dN, Z, ck, cl, cm, cn, aa, ab, ac, ad, G, aN, aO, aP, aQ, aR int32
	var co, cp, H, I, J, K, L, cq, cr, q, r, s, t, u, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, w, cE, N, ae, cF, cG int32
	var af, cH, cI, ag, cJ, cK, cL, ah, dO, dP, dQ, ai, cM, cN, aj, cO int32
	var cP, ak, cQ, cR, cS, O int32
	var dR, dS int64
	_, _, _, _, _, _ = c2, c5, dA, dD, dN, dQ
	al = 0
	cT = m.G0
	b = cT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aS = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dS
	if l3 == al {
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto j
	}
	if am == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21592
	c2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	a4 = y + 4913
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	if l2 < 2 {
		goto ad
	}
	a5 = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, y+102398, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ak == 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto l
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
l:
	cS = m.G1
	Fn5790(m, cS+34604, 354, cS+1713)
	a = m.M
	O = 0
e:
	m.G0 = b + 144
	return O
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ai == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 34639
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 21592
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ah+102398, b+80)
	a = m.M
	goto j
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	n = *(*int32)(unsafe.Add(a, uint32(b)+128))
	A = 355
	a7 = 0
	e = m.Env.PyList_New(m, a7)
	a = m.M
	if e == a7 {
		w = A
		goto a
	}
	c6 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[84])))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a9 == 0 {
		goto af
	}
	c8 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, a8)
	a = m.M
	f = c8
ag:
	if f != 0 {
		goto ah
	}
	ba = 0
	av = ba
	aw = ba
F:
	bg = 0
	q = av
	r = 0
	s = aw
	t = bg
	u = bg
c:
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if q == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cA {
		goto p
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cB
	if cB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		w = A
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		w = A
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		w = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = A
a:
	cE = m.G1
	Fn5790(m, cE+34604, w, cE+1713)
	a = m.M
	N = 0
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ae == 0 {
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cF {
		goto q
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG
	if cG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if af == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
r:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ag == 0 {
		O = N
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		O = N
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cK
	if cK != 0 {
		O = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	O = N
	goto e
A:
	switch l2 + -2 {
	case 0:
		as = al
		goto H
	case 1:
		goto aj
	default:
		goto aa
	}
B:
	aq = 0
	cU = m.G1
	cV = Fn5908(m, l3, l1+l2<<2, b+112, aq, b+128, l2, am, cU+34639, aq)
	a = m.M
	if cV < aq {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW != 0 {
		P = aW
		goto ak
	}
	cW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aX {
		goto al
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aX + 1
al:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	P = aY
ak:
	if 1 < uint32(l2) {
		z = P
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cY == 0 {
		cL = l2
		goto E
	}
	ar = l2 + 1
	if ar == 2 {
		z = P
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b+128+ar<<2)))
	if cZ == 0 {
		cL = ar
		goto E
	}
	z = P
	goto b
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	goto B
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aU + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	goto C
Z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = an
	goto D
H:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	if as != 0 {
		z = as
		goto b
	}
	c0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < a2 {
		goto ar
	}
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c1))) = a2 + 1
ar:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	z = a3
	goto b
aj:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	as = Q
	goto H
ab:
	a4 = y + 5666
	goto ac
ad:
	a5 = 2
	goto ae
af:
	c9 = m.Env.PyObject_GetAttr(m, n, a8)
	a = m.M
	f = c9
	goto ag
f:
	bi = 0
	o = V
	g = bi
	h = bi
s:
	if B != 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = m.G12
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if de != df {
		goto au
	}
	if bj <= o {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(dg+o<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk < 1073741824 {
		bm = bk
		aA = ay
		goto I
	}
	aB = ay
J:
	c = aB
	W = o + 1
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G29
	if bJ == du {
		goto aw
	}
	dv = m.G12
	if bJ != dv {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bK != 2 {
		C = bK
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bN = bL
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	dw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = dw
ay:
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bO <= 1073741823 {
		bU = X
		aH = aE
		bV = bO
		goto L
	}
	D = X
	E = aE
M:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		i = D
		k = E
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX == 0 {
		b3 = D
		b4 = c
		b5 = E
		goto N
	}
	i = D
	k = E
h:
	if h == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aJ = 0
	ca = Fn5994(m, i, a6)
	a = m.M
	if ca < aJ {
		goto O
	}
	if ca == 0 {
		o = W
		g = k
		h = i
		goto s
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
az:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	cc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	dH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dH <= aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 1
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dI+aK<<2))) = p
	o = W
	g = k
	h = i
	goto s
P:
	if 1073741823 < ax {
		V = S
		d = T
		B = U
		goto f
	}
	bh = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		V = S
		d = T
		B = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	d = T
	B = U
	goto f
aC:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = dd
	S = -1
	T = R
	U = bf
	goto P
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	da = m.G12
	if bb == da {
		goto aD
	}
	db = m.G29
	if bb != db {
		goto aE
	}
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc <= 1073741823 {
		goto aF
	}
	V = 0
	d = f
	B = 0
	goto f
aE:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto aG
	}
	av = f
	aw = 0
	goto F
aF:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	be = 0
	ax = bd
	S = be
	T = f
	U = be
	goto P
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	if bf != 0 {
		goto aC
	}
	av = f
	aw = R
	goto F
Q:
	if I == 0 {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		q = H
		r = J
		s = d
		t = K
		u = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	q = H
	r = J
	s = d
	t = K
	u = L
	goto c
v:
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	H = aN
	I = aO
	J = aP
	K = aQ
	L = aR
	goto Q
w:
	if h == 0 {
		H = aa
		I = g
		J = ab
		K = ac
		L = ad
		goto Q
	}
	G = h
	aN = aa
	aO = g
	aP = ab
	aQ = ac
	aR = ad
	goto v
S:
	aa = 0
	ab = cl
	ac = cm
	ad = cn
	goto w
i:
	ck = 0
	aa = c
	ab = ck
	ac = ck
	ad = Z
	goto w
T:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	dK = Fn5917(m)
	a = m.M
	if dK != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	ci = m.G1
	if v != 0 {
		goto aI
	}
	cj = 21592
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci + cj
	dL = m.G35
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ci+44210, b+64)
	a = m.M
aH:
	cl = v
	cm = 0
	cn = 0
	goto S
aK:
	aM = 0
	G = i
	aN = aM
	aO = k
	aP = aJ
	aQ = aM
	aR = aM
	goto v
g:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if h == 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[84])))
	dl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bw == 0 {
		goto aL
	}
	dm = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, n, bv, e)
	a = m.M
	bx = dm
aM:
	x = 0
	if bx < x {
		q = x
		r = x
		s = x
		t = x
		u = x
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	do = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[85])))
	dp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bB == 0 {
		goto aN
	}
	dq = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, n, bA)
	a = m.M
	l = dq
aO:
	bC = 356
	if l == 0 {
		w = bC
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bE = m.Env.PyObject_VectorcallMethod(m, dt, b+112, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto z
	}
	aD = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		bH = aD
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG
aQ:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if bE != 0 {
		N = bE
		goto ai
	}
	w = bC
	goto a
at:
	bn = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bn != 0 {
		c = bn
		W = o
		goto av
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto g
	}
	dh = m.G30
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn5825(m, bo, di)
	a = m.M
	if dj != 0 {
		goto aR
	}
	aC = 0
	cl = aC
	cm = aC
	cn = aC
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bm + 1
	aB = aA
	goto J
au:
	if bj <= o {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+o<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bl {
		aB = az
		goto J
	}
	bm = bl
	aA = az
	goto I
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aL:
	dn = m.Env.PyObject_SetAttr(m, n, bv, e)
	a = m.M
	bx = dn
	goto aM
aN:
	dr = m.Env.PyObject_GetAttr(m, n, bA)
	a = m.M
	l = dr
	goto aO
N:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	i = b3
	k = b5
	goto h
ax:
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j != 0 {
		goto aS
	}
	Z = 0
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bV + 1
	D = bU
	E = aH
	goto M
aT:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS + 1
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bT {
		D = Y
		E = aG
		goto M
	}
	bU = Y
	aH = aG
	bV = bT
	goto L
K:
	if C < 3 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dx = m.G1
	dy = m.G35
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+102482, b+32)
	a = m.M
	Z = 0
	goto i
aw:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 2 {
		goto aT
	}
	C = bP
	goto K
aV:
	aF = 0
	if C < aF {
		Z = aF
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	bQ = m.G1
	if C == 1 {
		goto aW
	}
	bR = 21592
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ + bR
	dB = m.G35
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, bQ+44210, b+48)
	a = m.M
	Z = aF
	goto i
aW:
	bR = 102944
	goto aX
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dE)+112))
	v = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if v == 0 {
		cf = 0
		goto T
	}
	F = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if F == 0 {
		cf = 1
		goto T
	}
	b0 = 0
	dF = m.T0[aI].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dG = Fn5914(m, dF, 2)
	a = m.M
	if !(b0 <= dG) {
		aa = b0
		ab = v
		ac = F
		ad = j
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		i = v
		k = F
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		i = v
		k = F
		goto h
	}
	b3 = v
	b4 = j
	b5 = F
	goto N
O:
	goto aK
aB:
	dJ = m.Env.PyList_Append(m, e, p)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto Y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	aL = 0
	if dJ == aL {
		o = W
		g = k
		h = i
		goto s
	}
	G = i
	aN = p
	aO = k
	aP = aJ
	aQ = aL
	aR = aL
	goto v
aI:
	cj = 102944
	goto aJ
}
func Fn7990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, b, x, cq, Y, Z, av, aa, aw, ab, ax, ac, ay, ad, az, ae int32
	var aA, cr, cs, aB, ct, y, aC, z, aD, cu, aE, cv, aF, A, aG, cw int32
	var aH, cx, aI, B, aJ, cy, aK, cz, aL, C, cA, af, cB, e, D, aM int32
	var aN, E, aO, aP, aQ, F, aR, aS, aT, aU, G, aV, ag, ah, ai, aj int32
	var ak, aW, al, aX, cC, H, aY, am, cD, aZ, cE, a0, an, cF, a1, cG int32
	var a2, ao, cH, a3, cI, a4, p, cJ, a5, a6, cK, cL, cM, k, f, q int32
	var l, a7, I, c, cN, ap, cO, r, a8, a9, cP, cQ, cR, ba, i, bb int32
	var bc, bd, cS, be, cT, bf, cU, cV, bg, bh, cW, aq, cX, s, bi, bj int32
	var cY, cZ, c0, bk, g, c1, c2, ar, as, bl, bm, bn, bo, bp, t, n int32
	var bq, j, br, bs, bt, bu, c3, bv, c4, bw, c5, c6, bx, by, bz, c7 int32
	var bA, c8, bB, c9, da, bC, db, dc, bD, dd, bE, de, df, at, bF, h int32
	var dg, bG, dh, bH, di, dj, bI, bJ, bK, dk, bL, dl, bM, dm, dn, bN int32
	var bO, do, dp, J, bP, bQ, bR, bS, bT, bU, bV, u, v, bW, bX, d int32
	var bY, o, K, bZ, b0, L, b1, b2, N, b3, b4, O, b5, b6, P, b7 int32
	var b8, Q, b9, ca, cb, R, dq, dr, ds, S, cc, cd, T, ce, cf, U int32
	var cg, ch, V, ci, cj, W, ck, cl, X, cm, cn, co, w int32
	var au, dt, du, dv int64
	_, _, _ = cJ, cM, ds
	cp = m.G0
	b = cp - 128
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	dt = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	if l3 == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	cJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto S
	}
	a5 = p + 4913
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 2 {
		goto U
	}
	a6 = 6
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	cK = m.G15
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, p+102398, b)
	a = m.M
c:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		goto g
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if X == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	co = m.G1
	Fn7741(m, co+76800, 230, co+1683)
	a = m.M
	w = 0
d:
	m.G0 = b + 128
	return w
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S == 0 {
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21592
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, R+102398, b+32)
	a = m.M
	goto e
b:
	a7 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[92])))
	ap = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[93])))
	cO = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cN, ap, cO)
	a = m.M
	if r == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		i = r
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a8 + 1
	i = r
A:
	bb = m.Env.PyObject_IsInstance(m, I, i)
	a = m.M
	if bb != -1 {
		goto X
	}
	u = i
	v = 238
B:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		d = v
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = v
a:
	bY = m.G1
	Fn7741(m, bY+76800, d, bY+1683)
	a = m.M
	o = 0
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto l
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto m
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto n
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if P == 0 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		goto o
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		w = o
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		w = o
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	w = o
	goto d
s:
	e = 0
	switch l2 + -2 {
	case 0:
		ag = e
		ah = e
		ai = e
		aj = e
		goto D
	case 1:
		aS = e
		aT = e
		aU = e
		goto E
	case 2:
		aP = e
		aQ = e
		goto F
	case 3:
		aN = e
		goto G
	case 4:
		goto Y
	default:
		goto R
	}
t:
	cr = m.G1
	cs = Fn7951(m, l3, l1+l2<<2, b+64, b+96, l2, Y, cr+78734)
	a = m.M
	if cs < 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		z = aB
		goto Z
	}
	ct = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[91])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	z = y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD != 0 {
		A = aD
		goto ab
	}
	cu = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aE {
		goto ac
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aE + 1
ac:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	A = aF
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG != 0 {
		B = aG
		goto ad
	}
	cw = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aH {
		goto ae
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aH + 1
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	B = aI
ad:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aJ != 0 {
		C = aJ
		goto af
	}
	cy = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aK {
		goto ag
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aK + 1
ag:
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	C = aL
af:
	if 1 < uint32(l2) {
		k = z
		f = B
		q = A
		l = C
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cA == 0 {
		cb = l2
		goto z
	}
	af = l2 + 1
	if af == 2 {
		k = z
		f = B
		q = A
		l = C
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b+96+af<<2)))
	if cB == 0 {
		cb = af
		goto z
	}
	k = z
	f = B
	q = A
	l = C
	goto b
u:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	goto t
v:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto u
w:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	goto v
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	goto w
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto x
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto y
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if ag != 0 {
		am = ag
		goto ap
	}
	cC = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[91])))
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aY + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	am = H
ap:
	if ai != 0 {
		an = ai
		goto ar
	}
	cD = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aZ {
		goto as
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aZ + 1
as:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	an = a0
ar:
	if ah != 0 {
		ao = ah
		goto at
	}
	cF = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < a1 {
		goto au
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = a1 + 1
au:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	ao = a2
at:
	if aj != 0 {
		k = am
		f = ao
		q = an
		l = aj
		goto b
	}
	cH = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a3 {
		goto av
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = a3 + 1
av:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	k = am
	f = ao
	q = an
	l = a4
	goto b
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	ag = G
	ah = aU
	ai = aS
	aj = aT
	goto D
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aR + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	aS = F
	aT = aP
	aU = aQ
	goto E
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	aP = aN
	aQ = E
	goto F
Y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	aN = D
	goto G
S:
	a5 = p + 5666
	goto T
U:
	a6 = 2
	goto V
W:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto H
	}
	cP = m.G17
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, a9, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	d = 238
	goto a
H:
	ba = Fn7748(m, ap)
	a = m.M
	if ba != 0 {
		i = ba
		goto A
	}
	d = 238
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
X:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if bb == 0 {
		goto aB
	}
	cS = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[95])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bf == 0 {
		goto aC
	}
	cU = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, I)
	a = m.M
	bg = cU
aD:
	if !(0 <= bg) {
		d = 239
		goto a
	}
p:
	c7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[96])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bB == 0 {
		goto aE
	}
	c9 = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, c, bA, k)
	a = m.M
	bC = c9
aF:
	if 0 <= bC {
		goto aG
	}
	d = 242
	goto a
aB:
	bh = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[92])))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[94])))
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cW, aq, cX)
	a = m.M
	if s == 0 {
		goto aH
	}
	bi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bi {
		g = s
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bi + 1
	g = s
J:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c2 = m.G28
	if c1 == c2 {
		goto aI
	}
	bp = b + 68
	t = g
	n = 0
	bq = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	j = Fn7732(m, t, bp, bq)
	a = m.M
	if n == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if j != 0 {
		goto aK
	}
	d = 241
	goto a
aC:
	cV = m.Env.PyObject_SetAttr(m, c, be, I)
	a = m.M
	bg = cV
	goto aD
aH:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto L
	}
	cY = m.G17
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bj, cZ)
	a = m.M
	if c0 != 0 {
		goto aL
	}
	d = 241
	goto a
L:
	bk = Fn7748(m, aq)
	a = m.M
	if bk != 0 {
		g = bk
		goto J
	}
	d = 241
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aI:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bl + 1
aM:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bp = b + 64
	t = ar
	n = as
	bq = 2
	goto aJ
aK:
	c3 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[95])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if bw == 0 {
		goto aO
	}
	c5 = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, j)
	a = m.M
	bx = c5
aP:
	if 0 <= bx {
		goto aQ
	}
	u = j
	v = 241
	goto B
aO:
	c6 = m.Env.PyObject_SetAttr(m, c, bv, j)
	a = m.M
	bx = c6
	goto aP
aQ:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto p
aE:
	da = m.Env.PyObject_SetAttr(m, c, bA, k)
	a = m.M
	bC = da
	goto aF
aG:
	db = m.G5
	if f != db {
		goto aR
	}
	dc = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[97])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bE == 0 {
		goto aS
	}
	de = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	at = de
aT:
	if at != 0 {
		h = at
		goto r
	}
	d = 243
	goto a
r:
	dg = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[97])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bH == 0 {
		goto aU
	}
	di = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, c, bG, h)
	a = m.M
	bI = di
aV:
	if 0 <= bI {
		goto aW
	}
	u = h
	v = 243
	goto B
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		h = f
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bF + 1
	h = f
	goto r
aS:
	df = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	at = df
	goto aT
aU:
	dj = m.Env.PyObject_SetAttr(m, c, bG, h)
	a = m.M
	bI = dj
	goto aV
aW:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dk = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[98])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bM == 0 {
		goto aX
	}
	dm = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, c, bL, l)
	a = m.M
	bN = dm
aY:
	if 0 <= bN {
		goto aZ
	}
	d = 244
	goto a
aX:
	dn = m.Env.PyObject_SetAttr(m, c, bL, l)
	a = m.M
	bN = dn
	goto aY
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, dp, b+64, int32(-2147483646), int32(0))
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		d = 245
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		o = bT
		goto C
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	o = bV
	goto C
}
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, cd, b, e, ce, cf, ap, cg, ch, ci, S, aq, cj, d, ck, w int32
	var cl, cm, T, cn, co, cp, cq, ar, g, cr, cs, ct, cu, cv, U, as int32
	var at, au, cw, x, cx, cy, V, cz, cA, cB, cC, h, cD, cE, cF, cG int32
	var cH, W, av, aw, y, ax, ay, az, cI, cJ, I, cK, cL, z, aA, aB int32
	var aC, aD, aE, aF, cM, aG, X, cN, aH, cO, cP, i, aI, cQ, Y, cR int32
	var A, aJ, aK, cS, cT, cU, aL, j, cV, aM, cW, aN, cX, cY, p, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, B, cZ, c0, o, c1, c2, Z, aa int32
	var aX, aY, aZ, a0, C, a1, ab, a2, c3, c4, D, a3, a4, a5, a6, a7 int32
	var s, a8, a9, c5, c6, E, ba, bb, bc, bd, be, bf, c7, J, bg, bh int32
	var K, t, bi, c8, bj, c9, da, L, bk, bl, bm, bn, db, F, dc, u int32
	var dd, ac, de, df, dg, dh, bo, k, di, dj, dk, dl, dm, ad, bp, bq int32
	var br, ae, bs, dn, do, bt, dp, dq, dr, af, ag, bu, ds, dt, bv, du int32
	var dv, dw, f, bw, bx, by, dx, dy, bz, bA, ah, bB, bC, bD, bE, bF int32
	var dz, ai, dA, G, bG, bH, dB, dC, dD, bI, l, dE, bJ, dF, bK, dG int32
	var dH, n, bL, bM, dI, dJ, aj, ak, bN, bO, bP, bQ, H, v, bR, bS int32
	var dK, bT, bU, bV, bW, bX, N, bY, bZ, b0, b1, b2, b3, b4, O, al int32
	var am, an, b5, b6, P, Q, R, b7, b8, q, r, b9, ca, c, dL, cb int32
	var dM, cc int32
	ao = 0
	cd = m.G0
	b = cd - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ce {
	case 0:
		goto V
	case 1:
		goto W
	default:
		cc = ao
	}
X:
	m.G0 = b + 16
	return cc
p:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = dM
	goto X
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8732(m, l0)
	a = m.M
	goto p
a:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dL == 0 {
		goto b
	}
	Fn8926(m, 0)
	a = m.M
	cb = m.G1
	Fn8718(m, cb+36510, c, cb+1043)
	a = m.M
	goto b
c:
	if r == 0 {
		c = q
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		c = q
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = q
	goto a
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		q = Q
		r = R
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		q = Q
		r = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = Q
	r = R
	goto c
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if al == 0 {
		q = am
		r = an
		goto c
	}
	P = al
	Q = am
	R = an
	goto q
t:
	O = b2
	al = b3
	am = b4
	an = 0
	goto r
u:
	b2 = b0
	b3 = 0
	b4 = b1
	goto t
v:
	b0 = i
	b1 = 139
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		bj = K
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bi + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = c8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	L = m.Env.PyObject_VectorcallMethod(m, da, b+4, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if L != 0 {
		goto Z
	}
	c = 142
	goto a
d:
	cM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[102])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aH == 0 {
		goto aa
	}
	cO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, X, aG)
	a = m.M
	i = cO
ab:
	if i != 0 {
		goto ac
	}
	c = 139
	goto a
e:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
f:
	aD = 137
	if d == 0 {
		c = aD
		goto a
	}
	b0 = d
	b1 = aD
	goto u
x:
	if au == 0 {
		goto e
	}
	cw = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[103])))
	cx = m.G5
	if x != cx {
		goto ad
	}
	cy = m.G5
	if d != cy {
		goto g
	}
	y = 0
h:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if y == 0 {
		goto d
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	I = 138
	cK = m.G6
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	z = Fn8722(m, cL, b+8, -2147483647)
	a = m.M
	if z == az {
		c = I
		goto a
	}
	aA = 0
	Fn8755(m, z, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		c = I
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = I
	goto a
i:
	g = m.Env.PyObject_RichCompare(m, d, w, int32(3))
	a = m.M
	if g == 0 {
		goto f
	}
	cr = m.G23
	if g == cr {
		goto z
	}
	cs = m.G24
	if g == cs {
		goto z
	}
	ct = m.G5
	if g != ct {
		goto ae
	}
z:
	cu = m.G23
	U = base.B2i32(g == cu)
af:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if U < 0 {
		goto f
	}
	au = U
	goto x
W:
	if l2 != 0 {
		goto ag
	}
	c = 141
	goto a
V:
	cf = m.G5
	if l2 == cf {
		goto ah
	}
	ap = 136
	if l2 == 0 {
		c = ap
		goto a
	}
	cg = m.G1
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+56199)
	a = m.M
	c = ap
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		d = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = cj
ai:
	ck = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[100])))
	cl = m.G5
	if w != cl {
		goto aj
	}
	cm = m.G5
	if d != cm {
		goto i
	}
	goto e
aj:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G22
	if T == cn {
		goto i
	}
	co = m.G25
	if T != co {
		goto ak
	}
	if d == w {
		goto e
	}
	goto i
ak:
	cp = m.G11
	if T != cp {
		goto i
	}
	if d == w {
		goto e
	}
	cq = m.Env.PyUnicode_Equal(m, d, w)
	a = m.M
	au = base.B2i32(cq == 0)
	goto x
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ar {
		K = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar + 1
	K = l2
	goto k
ae:
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = cv
	goto af
g:
	h = m.Env.PyObject_RichCompare(m, d, x, int32(3))
	a = m.M
	if h == 0 {
		goto f
	}
	cD = m.G23
	if h == cD {
		goto B
	}
	cE = m.G24
	if h == cE {
		goto B
	}
	cF = m.G5
	if h != cF {
		goto al
	}
B:
	cG = m.G23
	W = base.B2i32(h == cG)
am:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if W < 0 {
		goto f
	}
	y = W
	goto h
ad:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G22
	if V == cz {
		goto g
	}
	cA = m.G25
	if V != cA {
		goto an
	}
	if d != x {
		goto g
	}
	y = 0
	goto h
an:
	cB = m.G11
	if V != cB {
		goto g
	}
	if d == x {
		y = 0
		goto h
	}
	cC = m.Env.PyUnicode_Equal(m, d, x)
	a = m.M
	y = base.B2i32(cC == 0)
	goto h
al:
	cH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	W = cH
	goto am
aa:
	cP = m.Env.PyObject_GetAttr(m, X, aG)
	a = m.M
	i = cP
	goto ab
ac:
	aI = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[105])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[106])))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, Y, cR)
	a = m.M
	if A == 0 {
		goto ao
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		j = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ + 1
	j = A
D:
	cV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[107])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aN == 0 {
		goto ap
	}
	cX = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, j, aM)
	a = m.M
	p = cX
aq:
	aO = 139
	if p == 0 {
		b2 = i
		b3 = j
		b4 = aO
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aR = 0
	aS = Fn8943(m, i, p)
	a = m.M
	if aS < aR {
		O = i
		al = aR
		am = aO
		an = p
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	if aS == 0 {
		goto ar
	}
	B = 140
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[108])))
	o = Fn8710(m, c0)
	a = m.M
	if o == 0 {
		c = B
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = m.G28
	if c1 == c2 {
		goto as
	}
	C = o
	a1 = b + 8
	ab = 0
	a2 = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	D = Fn8722(m, C, a1, a2)
	a = m.M
	Fn8686(m, ab)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if D == 0 {
		c = B
		goto a
	}
	a5 = 0
	Fn8755(m, D, a5, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		c = B
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	goto a
ao:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto au
	}
	cS = m.G17
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aK, cT)
	a = m.M
	if cU == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aL = Fn8721(m, Y)
	a = m.M
	if aL == 0 {
		goto v
	}
	j = aL
	goto D
ap:
	cY = m.Env.PyObject_GetAttr(m, j, aM)
	a = m.M
	p = cY
	goto aq
ar:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a8 + 1
av:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	E = m.Env.PyObject_VectorcallMethod(m, c6, b+4, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bc = 141
	if E == 0 {
		c = bc
		goto a
	}
	bd = Fn8924(m, l0, E, b+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bd == 1 {
		goto aw
	}
	if bd != 0 {
		c = bc
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = c7
	goto k
as:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + 1
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	C = Z
	a1 = b + 4
	ab = aa
	a2 = 2
	goto at
aw:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	db = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[100])))
	dc = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != dc {
		goto az
	}
	dd = m.G5
	if u != dd {
		goto j
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dn = m.G9
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[100])))
	if bs == dn {
		goto aA
	}
	dp = m.G33
	if bs != dp {
		goto aB
	}
aA:
	dq = Fn8918(m, ae, bt)
	a = m.M
	af = dq
aC:
	if af != 0 {
		bE = af
		goto M
	}
	c = 145
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bE
	bF = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[105])))
	ai = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[111])))
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ai, dA)
	a = m.M
	if G == 0 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		l = G
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
	l = G
N:
	dE = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[112])))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bK == 0 {
		goto aE
	}
	dG = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l, bJ)
	a = m.M
	n = dG
aF:
	if n != 0 {
		goto aG
	}
	P = l
	Q = 148
	R = 0
	goto q
aH:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ds = m.G9
	dt = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[113])))
	if bu == ds {
		goto aI
	}
	du = m.G33
	if bu != du {
		goto aJ
	}
aI:
	dv = Fn8918(m, ag, bv)
	a = m.M
	f = dv
aK:
	bw = 147
	if f == 0 {
		c = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
aL:
	by = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bz = m.Env.PyObject_VectorcallMethod(m, dy, b+4, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto n
	}
	ah = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		bC = ah
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB
aM:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if bz == 0 {
		c = bw
		goto a
	}
	bE = bz
	goto M
O:
	if br == 0 {
		goto aH
	}
	goto m
j:
	bo = 144
	k = m.Env.PyObject_RichCompare(m, u, F, int32(2))
	a = m.M
	if k == 0 {
		c = bo
		goto a
	}
	di = m.G23
	if k == di {
		goto P
	}
	dj = m.G24
	if k == dj {
		goto P
	}
	dk = m.G5
	if k != dk {
		goto aN
	}
P:
	dl = m.G23
	ad = base.B2i32(k == dl)
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if ad < 0 {
		c = bo
		goto a
	}
	br = ad
	goto O
az:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	de = m.G22
	if ac == de {
		goto j
	}
	df = m.G25
	if ac != df {
		goto aP
	}
	if u == F {
		goto m
	}
	goto j
aP:
	dg = m.G11
	if ac != dg {
		goto j
	}
	if u == F {
		goto m
	}
	dh = m.Env.PyUnicode_Equal(m, u, F)
	a = m.M
	br = base.B2i32(dh != 0)
	goto O
aN:
	dm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ad = dm
	goto aO
aB:
	dr = m.Env.PyObject_GetItem(m, ae, bt)
	a = m.M
	af = dr
	goto aC
aJ:
	dw = m.Env.PyObject_GetItem(m, ag, bv)
	a = m.M
	f = dw
	goto aK
aD:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto R
	}
	dB = m.G17
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bH, dC)
	a = m.M
	if dD != 0 {
		goto aQ
	}
	c = 148
	goto a
R:
	bI = Fn8721(m, ai)
	a = m.M
	if bI != 0 {
		l = bI
		goto N
	}
	c = 148
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aE:
	dH = m.Env.PyObject_GetAttr(m, l, bJ)
	a = m.M
	n = dH
	goto aF
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dJ = m.G28
	if dI == dJ {
		goto aR
	}
	H = n
	v = 0
	bR = -2147483647
	bS = b + 8
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	dK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	bT = Fn8722(m, H, bS, bR)
	a = m.M
	if v == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	if bT != 0 {
		goto aT
	}
	c = 148
	goto a
aR:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bN + 1
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + 1
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	H = aj
	v = ak
	bR = 2
	bS = b + 4
	goto aS
aT:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	if N == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
}
func Fn9227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aH, cv, aa, aI, ak, aJ, al, aK, cw, cx, am, aL, an, aM int32
	var ab, cy, cz, cA, cB, cC, aN, ao, ap, aO, cD, aP, aQ, aq, B, C int32
	var cE, cF, cG, cH, aR, aS, D, ar, cI, as, cJ, G, aT, aU, cK, cL int32
	var cM, aV, s, cN, aW, cO, aX, cP, cQ, v, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, at, au, cR, cS, H, I, cT, cU, c, a6, a7, cV, a8, cW int32
	var a9, cX, cY, n, ba, cZ, bb, c0, bc, c1, c2, i, ac, bd, be, E int32
	var bf, c3, c4, c5, h, bg, bh, bi, bj, bk, bl, bm, c6, bn, c7, bo int32
	var c8, c9, k, bp, bq, da, db, j, br, av, bs, bt, bu, dc, bv, dd int32
	var bw, de, df, l, bx, by, dg, dh, ad, bz, aw, bA, bB, bC, bD, bE int32
	var bF, di, ax, dj, J, bG, bH, dk, dl, dm, bI, bJ, bK, K, t, dn int32
	var bL, do, bM, dp, dq, w, bN, bO, dr, bP, bQ, o, p, q, bR, ds int32
	var ay, dt, L, bS, bT, du, dv, dw, bU, u, dx, bV, dy, bW, dz, dA int32
	var r, bX, bY, bZ, b0, b1, b2, dB, dC, dD, dE, F, b3, b4, N, O int32
	var P, Q, R, b5, b6, ae, az, aA, aB, b7, b8, S, T, U, V, W int32
	var X, b9, ca, aC, aD, aE, aF, aG, cb, cc, cd, d, e, f, g, ce int32
	var x, y, z, A, cf, cg, ch, ci, cj, ck, af, cl, cm, ag, cn, co int32
	var Y, ah, dF, dG, dH, ai, cp, cq, aj, cr, cs, ct, Z int32
	var dI int64
	_, _ = cA, dH
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	dI = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto c
	}
	if aa == 0 {
		goto r
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto s
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 21592
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, ab+102398, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ct = m.G1
	Fn9135(m, ct+233, 336, ct+2760)
	a = m.M
	Z = 0
e:
	m.G0 = b + 80
	return Z
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 21592
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ah+102398, b+32)
	a = m.M
	goto c
S:
	Y = B + 2
	goto b
T:
	Y = B + 3
	goto b
f:
	aS = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	as = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[119])))
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cI, as, cJ)
	a = m.M
	if G == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		s = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aT + 1
	s = G
t:
	cN = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aX == 0 {
		goto V
	}
	cP = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, s, aW)
	a = m.M
	v = cP
W:
	if v != 0 {
		goto X
	}
	aY = 0
	ae = s
	az = aY
	aA = aY
	aB = 337
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	S = 0
	if aA == S {
		d = az
		e = S
		f = S
		g = aB
		goto a
	}
	T = S
	U = az
	V = aA
	W = S
	X = aB
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b9 <= 1073741823 {
		goto Z
	}
	d = U
	e = W
	f = T
	g = X
a:
	ce = m.G1
	Fn9135(m, ce+233, g, ce+2760)
	a = m.M
	x = d
	y = 0
	z = e
	A = f
i:
	if x == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		Z = y
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		Z = y
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		Z = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	Z = y
	goto e
w:
	aN = (2 - l2) & 3
	if aN == 0 {
		aq = l2
		goto aa
	}
	ao = l2
	ap = b + 56 + l2<<2
	aO = aN
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cD == 0 {
		Y = ao
		goto b
	}
	aP = ao + 1
	aQ = aO + -1
	if aQ != 0 {
		ao = aP
		ap = ap + 4
		aO = aQ
		goto ab
	}
	aq = aP
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aq
	C = b + 56 + aq<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if cE == 0 {
		Y = B
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cF != 0 {
		goto ad
	}
	Y = B + 1
	goto b
P:
	cB = m.G1
	cC = Fn9191(m, l3, aI, b+64, b+56, l2, aa, cB+243)
	a = m.M
	if cC < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cw = m.G1
	cx = Fn9191(m, l3, aI, b+64, b+56, l2, aa, cw+243)
	a = m.M
	if cx < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto s
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cG == 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cH == 0 {
		goto T
	}
	aR = B + 4
	if aR != 2 {
		B = aR
		C = C + 16
		goto ac
	}
	goto f
x:
	cd = 0
	d = cd
	e = cb
	f = cd
	g = cc
	goto a
y:
	cb = 0
	cc = 337
	goto x
U:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ai
	}
	cK = m.G17
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aU, cL)
	a = m.M
	if cM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aV = Fn9137(m, as)
	a = m.M
	if aV == 0 {
		goto y
	}
	s = aV
	goto t
V:
	cQ = m.Env.PyObject_GetAttr(m, s, aW)
	a = m.M
	v = cQ
	goto W
n:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aC
	e = aE
	f = aF
	g = aG
	goto a
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	a1 = 0
	a2 = m.Env.PySequence_Contains(m, v, D)
	a = m.M
	if a1 <= a2 {
		goto aj
	}
	a3 = 0
	N = a3
	O = v
	P = a1
	Q = a3
	R = 337
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		d = N
		e = P
		f = Q
		g = R
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 == 0 {
		aC = N
		aD = O
		aE = P
		aF = Q
		aG = R
		goto n
	}
	d = N
	e = P
	f = Q
	g = R
	goto a
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	at = 0
	if a2 != 0 {
		o = at
		p = at
		q = at
		goto g
	}
	au = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[121])))
	H = Fn9120(m, cS, au, au)
	a = m.M
	if H != 0 {
		goto ak
	}
	cb = au
	cc = 338
	goto x
g:
	bR = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[119])))
	dt = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ay, dt)
	a = m.M
	if L == 0 {
		goto al
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		u = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
	u = L
C:
	dx = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[120])))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bW == 0 {
		goto am
	}
	dz = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, u, bV)
	a = m.M
	r = dz
an:
	if r != 0 {
		goto ao
	}
	T = q
	U = o
	V = u
	W = p
	X = 345
	goto v
ak:
	I = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[122])))
	c = Fn9120(m, cU, I, I)
	a = m.M
	if c == 0 {
		d = H
		e = I
		f = 0
		g = 339
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cV = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[123])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a9 == 0 {
		goto ap
	}
	cX = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	n = cX
aq:
	ba = 341
	if n != 0 {
		goto ar
	}
	d = c
	e = I
	f = 0
	g = ba
	goto a
ap:
	cY = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	n = cY
	goto aq
ar:
	cZ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[124])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bc == 0 {
		goto as
	}
	c1 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	i = c1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto au
	}
	if 1073741823 < ac {
		goto E
	}
	bd = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = be + 1
av:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aw
	}
	ae = i
	az = c
	aA = i
	aB = 341
	goto Y
as:
	c2 = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	i = c2
	goto at
o:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[120])))
	do = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bM == 0 {
		goto ax
	}
	dp = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, t, bL)
	a = m.M
	w = dp
ay:
	if w != 0 {
		goto az
	}
	N = c
	O = t
	P = j
	Q = h
	R = 344
	goto A
au:
	if ac <= 1073741823 {
		goto aA
	}
	d = c
	e = I
	f = 0
	g = ba
	goto a
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	h = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bm = 0
	if h == 0 {
		d = c
		e = bm
		f = 0
		g = 341
		goto a
	}
	c6 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[126])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bo == 0 {
		goto aC
	}
	c8 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	k = c8
aD:
	bp = 342
	if k == 0 {
		d = c
		e = bm
		f = h
		g = bp
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	j = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto p
	}
	av = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		bt = av
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
aF:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j != 0 {
		goto aG
	}
	d = c
	e = 0
	f = h
	g = bp
	goto a
aC:
	c9 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	k = c9
	goto aD
aG:
	dc = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[128])))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bw == 0 {
		goto aH
	}
	de = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, h, bv)
	a = m.M
	l = de
aI:
	bx = 343
	if l == 0 {
		d = c
		e = j
		f = h
		g = bx
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ad = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto q
	}
	aw = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		bB = aw
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA
aK:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ad == 0 {
		d = c
		e = j
		f = h
		g = bx
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	bF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[119])))
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, ax, dj)
	a = m.M
	if J == 0 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		t = J
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	t = J
	goto o
aH:
	df = m.Env.PyObject_GetAttr(m, h, bv)
	a = m.M
	l = df
	goto aI
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto J
	}
	dk = m.G17
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bH, dl)
	a = m.M
	if dm != 0 {
		goto aM
	}
	d = c
	e = j
	f = h
	g = 344
	goto a
J:
	bI = Fn9137(m, ax)
	a = m.M
	if bI != 0 {
		t = bI
		goto o
	}
	d = c
	e = j
	f = h
	g = 344
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	bJ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	bK = 341
	K = 0
	if bJ == K {
		aC = c
		aD = n
		aE = K
		aF = K
		aG = bK
		goto n
	}
	d = c
	e = K
	f = K
	g = bK
	goto a
ax:
	dq = m.Env.PyObject_GetAttr(m, t, bL)
	a = m.M
	w = dq
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dr = m.Env.PyObject_SetItem(m, w, D, j)
	a = m.M
	if !(0 <= dr) {
		T = h
		U = c
		V = w
		W = j
		X = 344
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		o = c
		p = j
		q = h
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		o = c
		p = j
		q = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = c
	p = j
	q = h
	goto g
al:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto L
	}
	du = m.G17
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bT, dv)
	a = m.M
	if dw != 0 {
		goto aN
	}
	d = o
	e = p
	f = q
	g = 345
	goto a
L:
	bU = Fn9137(m, ay)
	a = m.M
	if bU != 0 {
		u = bU
		goto C
	}
	d = o
	e = p
	f = q
	g = 345
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
am:
	dA = m.Env.PyObject_GetAttr(m, u, bV)
	a = m.M
	r = dA
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto N
	}
	dB = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, r, D)
	a = m.M
	F = dB
O:
	if F != 0 {
		goto aO
	}
	N = o
	O = r
	P = p
	Q = q
	R = 345
	goto A
N:
	if b0 == 0 {
		goto aP
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if dC != 0 {
		dD = Fn9145(m, r, D)
		a = m.M
		F = dD
		goto O
	}
aP:
	dE = Fn9146(m, r, D)
	a = m.M
	F = dE
	goto O
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		x = o
		y = F
		z = p
		A = q
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		x = o
		y = F
		z = p
		A = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = o
	y = F
	z = p
	A = q
	goto i
Z:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		d = U
		e = W
		f = T
		g = X
		goto a
	}
	aC = U
	aD = V
	aE = W
	aF = T
	aG = X
	goto n
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, cr, b, aB, ai, aj, aC, ak, aD, al, aE, am, cs, ct, aF, cu int32
	var aG, cv, aH, O, cw, an, cx, P, aI, ao, ap, aJ, aq, aK, cy, aL int32
	var cz, aM, E, cA, aN, aO, cB, cC, cD, q, cE, e, x, aP, cF, aQ int32
	var aR, cG, cH, F, G, aS, aT, ar, as, aU, aV, t, r, Q, R, aW int32
	var aX, aY, aZ, a0, a1, cI, at, cJ, d, c, f, cK, cL, cM, cN, a2 int32
	var a3, a4, cO, a5, cP, S, cQ, k, a6, a7, cR, cS, cT, cU, cV, a8 int32
	var a9, ba, cW, cX, cY, bb, n, cZ, c0, au, av, bc, bd, be, bf, H int32
	var bg, y, bh, bi, u, bj, bk, bl, bm, bn, I, T, bo, bp, bq, c1 int32
	var c2, br, aw, bs, bt, bu, o, c3, c4, ax, ay, bv, bw, bx, by, J int32
	var bz, z, bA, bB, v, bC, bD, bE, bF, c5, bG, bH, U, V, bI, c6 int32
	var bJ, c7, bK, c8, l, p, bL, c9, da, W, bM, bN, bO, bP, bQ, db int32
	var dc, K, L, bR, bS, az, aA, bT, bU, s, w, X, Y, bV, Z, bW int32
	var bX, bY, bZ, b0, b1, dd, b2, de, b3, b4, b5, g, h, i, j, b6 int32
	var A, B, C, D, b7, b8, b9, ca, cb, cc, aa, cd, ce, ab, cf, cg int32
	var ac, ch, ci, cj, ad, df, dg, dh, ae, ck, cl, af, cm, cn, ag, co int32
	var cp, cq, N int32
	var di, dj int64
	_, _, _ = cA, cD, dh
	ah = 0
	cr = m.G0
	b = cr - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == ah {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto f
	}
	if ai == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 29957
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 21592
	cA = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	aN = E + 4913
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	if l2 < 2 {
		goto X
	}
	aO = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, E+102398, b)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	cq = m.G1
	Fn9710(m, cq+29937, 380, cq+2355)
	a = m.M
	N = 0
d:
	m.G0 = b + 96
	return N
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cl
	if cl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 29957
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 21592
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ad+102398, b+32)
	a = m.M
	goto f
b:
	cE = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+84))
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aP {
		goto Z
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aP + 1
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G28
	if cG == cH {
		goto ac
	}
	t = e
	r = 0
	Q = b + 68
	R = -2147483648
i:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aX = Fn9722(m, t, Q, R)
	a = m.M
	if r == aW {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	cI = m.G5
	if aX != 0 {
		goto ad
	}
	g = 0
	h = q
	i = cI
	j = 390
a:
	b6 = m.G1
	Fn9710(m, b6+29937, j, b6+2355)
	a = m.M
	A = g
	B = h
	C = i
	D = 0
B:
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	if B == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cf {
		goto o
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cg
	if cg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		N = D
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		N = D
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		N = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	N = D
	goto d
v:
	switch l2 + -2 {
	case 0:
		ao = ah
		goto C
	case 1:
		goto ae
	default:
		goto U
	}
w:
	am = 0
	cs = m.G1
	ct = Fn9802(m, l3, l1+l2<<2, b+64, am, b+80, l2, ai, cs+29957, am)
	a = m.M
	if ct < am {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF != 0 {
		O = aF
		goto af
	}
	cu = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto ag
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
ag:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	O = aH
af:
	if 1 < uint32(l2) {
		q = O
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cw == 0 {
		cj = l2
		goto z
	}
	an = l2 + 1
	if an == 2 {
		q = O
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+80+an<<2)))
	if cx == 0 {
		cj = an
		goto z
	}
	q = O
	goto b
x:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	goto x
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	goto y
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		q = ao
		goto b
	}
	cy = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aL {
		goto am
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aL + 1
am:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	q = aM
	goto b
ae:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	ao = P
	goto C
V:
	aN = E + 5666
	goto W
X:
	aO = 2
	goto Y
ac:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
ap:
	ar = 1
	as = b + 64
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		t = F
		r = G
		Q = as
		R = ar
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		t = F
		r = G
		Q = as
		R = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = F
	r = G
	Q = as
	R = ar
	goto i
ad:
	at = b + 68
	cJ = m.G5
	d = q
	c = aX
	f = cJ
p:
	cK = m.G23
	if c == cK {
		goto D
	}
	cL = m.G24
	if c == cL {
		goto D
	}
	cM = m.G5
	if c != cM {
		goto aq
	}
D:
	cN = m.G23
	a3 = base.B2i32(c == cN)
ar:
	if a3 != 0 {
		aw = d
		goto E
	}
	a4 = m.G5
	if d != a4 {
		goto as
	}
	l = a4
	p = f
e:
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	W = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if W != 0 {
		goto au
	}
	g = c
	h = l
	i = p
	j = 399
	goto a
G:
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	g = c
	h = d
	i = f
	j = b5
	goto a
av:
	dd = m.G5
	if V <= 1073741823 {
		goto aw
	}
	g = c
	h = d
	i = dd
	j = bG
	goto a
aq:
	a2 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a2 {
		a3 = a2
		goto ar
	}
	g = c
	h = d
	i = f
	j = 391
	goto a
q:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = m.G28
	if c3 == c4 {
		goto ax
	}
	J = o
	bz = -2147483648
	z = 0
	bA = at
ay:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	v = Fn9722(m, J, bA, bz)
	a = m.M
	if z == bB {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	c5 = m.G5
	bG = 394
	if v != 0 {
		goto az
	}
	g = c
	h = d
	i = c5
	j = bG
	goto a
aA:
	if 1073741823 < T {
		g = c
		h = d
		i = f
		j = bn
		goto a
	}
	bt = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bt
	bu = 396
	if bt != 0 {
		g = c
		h = d
		i = f
		j = bu
		goto a
	}
	b4 = u
	b5 = bu
	goto G
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
	A = c
	B = aw
	C = f
	D = c
	goto B
aC:
	l = I
	p = f
	goto e
E:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs <= 1073741823 {
		goto aB
	}
	A = c
	B = aw
	C = f
	D = c
	goto B
as:
	cO = m.G5
	a5 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[133])))
	S = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cP, S, cQ)
	a = m.M
	if f != cO {
		goto aD
	}
	if k == 0 {
		goto aE
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		o = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
	o = k
	goto q
aD:
	if k == 0 {
		goto aF
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		n = k
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a9 + 1
	n = k
I:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c0 = m.G28
	if cZ == c0 {
		goto aG
	}
	H = n
	bg = -2147483648
	y = 0
	bh = at
aH:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	u = Fn9722(m, H, bh, bg)
	a = m.M
	if y == bi {
		goto s
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto s
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	bn = 396
	if u == 0 {
		g = c
		h = d
		i = f
		j = bn
		goto a
	}
	I = Fn9866(m, f, u)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if I == 0 {
		goto aA
	}
	if 1073741823 < T {
		goto K
	}
	bo = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[135])))
	br = Fn9863(m, I, c2)
	a = m.M
	if 0 <= br {
		goto aI
	}
	g = c
	h = I
	i = f
	j = 397
	goto a
aE:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto M
	}
	cR = m.G17
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G5
	cU = m.Env.PyErr_GivenExceptionMatches(m, a7, cS)
	a = m.M
	if cU != 0 {
		goto aJ
	}
	g = c
	h = d
	i = cT
	j = 394
	goto a
M:
	cV = m.G5
	a8 = Fn9729(m, S)
	a = m.M
	if a8 != 0 {
		o = a8
		goto q
	}
	g = c
	h = d
	i = cV
	j = 394
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aF:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto N
	}
	cW = m.G17
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, ba, cX)
	a = m.M
	if cY != 0 {
		goto aK
	}
	g = c
	h = d
	i = f
	j = 396
	goto a
N:
	bb = Fn9729(m, S)
	a = m.M
	if bb != 0 {
		n = bb
		goto I
	}
	g = c
	h = d
	i = f
	j = 396
	goto a
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aG:
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
aL:
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bd + 1
aM:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	H = au
	bg = 1
	y = av
	bh = b + 64
	goto aH
aI:
	if br == 0 {
		goto aC
	}
	aw = I
	goto E
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + 1
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto P
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	J = ax
	bz = 1
	z = ay
	bA = b + 64
	goto ay
az:
	bH = 0
	U = Fn9867(m, v, d, bH)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if U == bH {
		goto av
	}
	if 1073741823 < V {
		goto Q
	}
	bI = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	c6 = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if !(bJ <= 1073741823) {
		l = d
		p = U
		goto e
	}
	c7 = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = bK
	if bK != 0 {
		l = d
		p = U
		goto e
	}
	c8 = m.G5
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	l = d
	p = U
	goto e
au:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aP:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G28
	if db == dc {
		goto aQ
	}
	s = 0
	w = e
	X = -2147483648
	Y = at
t:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	Z = Fn9722(m, w, Y, X)
	a = m.M
	if s == bV {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if Z != 0 {
		goto aR
	}
	g = c
	h = l
	i = p
	j = 400
	goto a
aQ:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bS + 1
aT:
	az = 1
	aA = b + 64
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		s = L
		w = K
		X = az
		Y = aA
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		s = L
		w = K
		X = az
		Y = aA
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = L
	w = K
	X = az
	Y = aA
	goto t
aR:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		d = l
		c = Z
		f = p
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		d = l
		c = Z
		f = p
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = l
	c = Z
	f = p
	goto p
aw:
	b2 = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b2
	de = m.G5
	b3 = 394
	if b2 == 0 {
		b4 = v
		b5 = b3
		goto G
	}
	g = c
	h = d
	i = de
	j = b3
	goto a
}
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, ab, aX, ay, aY, az, aZ, aA, cK, cL, aB, a0, aC int32
	var a1, ac, cM, cN, cO, aD, cP, cQ, a2, aE, aF, a3, cR, a4, a5, aG int32
	var u, v, cS, cT, cU, cV, a6, cW, h, aH, a7, cX, cY, w, a8, a9 int32
	var cZ, c0, j, ad, aI, c1, ba, aJ, ae, bb, c, bc, bd, be, aK, c2 int32
	var c3, d, bf, bg, aL, bh, c4, bi, c5, bj, c6, c7, g, L, bk, N int32
	var c8, c9, e, bl, aM, bm, bn, bo, bp, da, bq, db, dc, dd, br, de int32
	var df, bs, dg, bt, bu, bv, bw, q, bx, by, dh, di, aN, aO, bz, bA int32
	var dj, af, ag, O, aP, aQ, k, bB, bC, bD, bE, bF, P, i, l, n int32
	var dk, Q, bG, bH, f, bI, bJ, bK, dl, dm, x, R, bL, bM, aR, aS int32
	var bN, bO, o, r, ah, ai, aT, s, bP, bQ, bR, bS, bT, bU, dn, bV int32
	var do, dp, y, S, bW, bX, aU, aV, bY, bZ, p, aj, t, ak, b0, z int32
	var b1, b2, b3, b4, b5, dq, b6, b7, b8, b9, ca, A, B, C, D, cb int32
	var E, F, G, H, I, J, K, cc, cd, al, am, an, ao, ap, aq, ar int32
	var ce, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, co, T, U, V, W int32
	var X, Y, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, at, cz, cA, au int32
	var cB, cC, Z, av, dr, ds, dt, aw, cD, cE, ax, cF, cG, cH, aa int32
	var du int64
	_, _, _ = cO, dd, dt
	cI = m.G0
	b = cI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	if l3 == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto c
	}
	if ab == 0 {
		goto B
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto C
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 21592
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+102398, b+16)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	cH = m.G1
	Fn10991(m, cH+71921, 151, cH+2375)
	a = m.M
	aa = 0
e:
	m.G0 = b + 112
	return aa
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 21592
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+102398, b+48)
	a = m.M
	goto c
T:
	Z = u + 2
	goto a
U:
	Z = u + 3
	goto a
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[139])))
	w = Fn10978(m, cY, b+88, 1)
	a = m.M
	if w != 0 {
		goto V
	}
	a8 = 0
	A = a8
	B = aH
	C = a8
	D = 152
b:
	cb = 0
	al = A
	am = cb
	an = B
	ao = C
	ap = cb
	aq = D
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cg = am
	ch = an
	ci = ao
	cj = al
	ck = ap
	cl = aq
W:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	co = m.G1
	Fn10991(m, co+71921, cl, co+2375)
	a = m.M
	T = 0
	U = cg
	V = ch
	W = ci
	X = cj
	Y = ck
X:
	if V == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if W == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		aa = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		aa = T
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		aa = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aa = T
	goto e
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aG = l2
		goto Y
	}
	aE = l2
	aF = b + 80 + l2<<2
	a3 = a2
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cR == 0 {
		Z = aE
		goto a
	}
	a4 = aE + 1
	a5 = a3 + -1
	if a5 != 0 {
		aE = a4
		aF = aF + 4
		a3 = a5
		goto Z
	}
	aG = a4
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 80 + aG<<2
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if cS == 0 {
		Z = u
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cT != 0 {
		goto ab
	}
	Z = u + 1
	goto a
Q:
	aD = 0
	cP = m.G1
	cQ = Fn11118(m, l3, aX, b+88, aD, b+80, l2, ab, cP+71987, aD)
	a = m.M
	if cQ < aD {
		goto c
	}
	goto D
B:
	if l2 != 2 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto f
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = 0
	cK = m.G1
	cL = Fn11118(m, l3, aX, b+88, aA, b+80, l2, ab, cK+71987, aA)
	a = m.M
	if cL < aA {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto C
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cU == 0 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cV == 0 {
		goto U
	}
	a6 = u + 4
	if a6 != 2 {
		u = a6
		v = v + 16
		goto aa
	}
	goto f
g:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = E
	am = F
	an = G
	ao = H
	ap = J
	aq = K
	goto j
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[138])))
	j = Fn10979(m, w, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		ad = 0
		E = ad
		F = ad
		G = a9
		H = ad
		I = w
		J = ad
		K = 152
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c1 != 0 {
		aJ = aI
		ae = 0
		goto E
	}
	if aI <= 1073741823 {
		goto ag
	}
	c = j
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
ah:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = m.Env.PyObject_VectorcallMethod(m, c3, b+88, int32(-2147483647), aK)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto ai
	}
	aL = 0
	cg = aK
	ch = c
	ci = aL
	cj = aL
	ck = aL
	cl = 153
	goto W
E:
	if 1073741823 < aJ {
		c = ae
		goto s
	}
	bb = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		c = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto s
ag:
	ba = aI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	aJ = ba
	ae = j
	goto E
ai:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	c4 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bj == bh {
		goto aj
	}
	c6 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	g = c6
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	L = 154
	if g != 0 {
		goto al
	}
	A = d
	B = c
	C = 0
	D = L
	goto b
aj:
	c7 = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	g = c7
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
am:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	e = m.Env.PyObject_VectorcallMethod(m, c9, b+88, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto t
	}
	aM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bn = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm
an:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if e == bp {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	da = m.G5
	if e == da {
		bq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 16104
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+102649, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[142])))
	dg = m.G33
	if br != dg {
		goto ap
	}
ao:
	bt = m.Env.PyDict_Size(m, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu <= 1073741823 {
		goto aq
	}
	O = e
	aP = bt
	aQ = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	k = O
	bB = aP
	bC = aQ
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bF = b + 92
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	i = P
	l = P
	n = P
J:
	dk = Fn11157(m, k, bB, b+108, b+100, b+104, bC)
	a = m.M
	switch dk + 1 {
	case 0:
		E = d
		F = i
		G = c
		H = l
		I = k
		J = n
		K = 154
		goto g
	case 1:
		goto as
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK + 1
at:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = m.G28
	if dl == dm {
		goto au
	}
	o = 0
	r = f
	ah = -2147483648
	ai = bF
w:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	s = Fn10989(m, r, ai, ah, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if o == aT {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if s != 0 {
		goto av
	}
	E = d
	F = i
	G = c
	H = Q
	I = k
	J = f
	K = 155
	goto g
L:
	k = q
	bB = 0
	bC = bw
	goto ar
ap:
	if bs == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+88, int32(-2147483647), bw)
	a = m.M
	if q != 0 {
		goto ax
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	A = d
	B = c
	C = bx
	D = L
	goto b
aq:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + bv
	O = e
	aP = bt
	aQ = bv
	goto H
h:
	O = af
	aP = ag
	aQ = 0
	goto H
aw:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	af = dj
	ag = 0
	goto h
ax:
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = m.G29
	if by == dh {
		goto L
	}
	di = m.G12
	if by == di {
		goto L
	}
	aN = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aO = 0
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		af = aN
		ag = aO
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		af = aN
		ag = aO
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	af = aN
	ag = aO
	goto h
M:
	E = d
	F = s
	G = c
	H = Q
	I = k
	J = f
	K = 157
	goto g
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
ay:
	T = d
	U = i
	V = c
	W = l
	X = d
	Y = n
	goto X
au:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
az:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bM + 1
aA:
	aR = 1
	aS = b + 88
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = x
	r = R
	ah = aR
	ai = aS
	goto w
av:
	if i == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dn = m.G5
	if s == dn {
		i = s
		l = Q
		n = f
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G28
	if do == dp {
		goto aC
	}
	p = 0
	aj = -2147483646
	t = c
	ak = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	b0 = 0
	z = Fn10989(m, t, ak, aj, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if p == b0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	if z == b5 {
		goto M
	}
	dq = m.Env.PyObject_SetItem(m, d, z, s)
	a = m.M
	if dq < 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i = s
	l = Q
	n = f
	goto J
aC:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bW + 1
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aU = 3
	aV = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = S
	aj = aU
	t = y
	ak = aV
	goto z
}
func Fn11177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, cC, b, aK, am, an, aL, ao, aM, ap, aN, aq, cD, cE, aO, cF int32
	var aP, cG, aQ, P, cH, ar, cI, Q, aR, as, at, aS, au, aT, cJ, aU int32
	var cK, aV, B, cL, aW, aX, cM, cN, cO, k, C, l, t, cP, av, u int32
	var cQ, aY, aw, aZ, ax, a0, cR, v, c, d, cS, a1, cT, a2, cU, cV int32
	var e, a3, a4, a5, a6, cW, cX, cY, cZ, f, R, a7, c0, c1, D, E int32
	var a8, a9, ay, az, ba, bb, S, n, T, w, aA, o, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, c2, bm, bn, F, c3, x, p, c4, bo, c5 int32
	var c6, c7, c8, c9, aB, bp, aC, bq, da, br, aD, bs, db, dc, aE, dd int32
	var U, bt, V, bu, bv, de, bw, df, bx, W, by, bz, bA, bB, bC, bD int32
	var bE, dg, aF, dh, G, bF, bG, X, bH, bI, bJ, bK, bL, aG, bM, bN int32
	var bO, aH, bP, di, dj, dk, dl, dm, bQ, g, dn, bR, do, bS, dp, dq int32
	var A, dr, ds, H, I, bT, bU, aI, aJ, bV, bW, q, y, Y, Z, bX int32
	var r, bY, bZ, b0, b1, b2, b3, b4, dt, du, b5, dv, b6, dw, dx, s int32
	var dy, b7, b8, b9, ca, cb, dz, dA, cc, cd, dB, aa, ce, dC, cf, cg int32
	var ch, ci, cj, ck, h, i, cl, ab, ac, ad, J, K, L, cm, cn, j int32
	var z, ae, co, cp, af, cq, cr, ag, cs, ct, cu, ah, dD, dE, dF, ai int32
	var cv, cw, aj, cx, cy, ak, cz, cA, cB, N, O int32
	var dG, dH int64
	_, _, _ = cL, cO, dF
	al = 0
	cC = m.G0
	b = cC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == al {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto i
	}
	if am == 0 {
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
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	cL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aa
	}
	aW = B + 4913
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	if l2 < 2 {
		goto ac
	}
	aX = 3
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, B+102398, b)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aj == 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto j
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto k
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto k
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	cB = m.G1
	Fn10991(m, cB+7774, 224, cB+2375)
	a = m.M
	N = b
	O = 0
f:
	m.G0 = N + 96
	return O
i:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ai == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 7899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 21592
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, ah+102398, b+32)
	a = m.M
	goto i
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(t)+92))
	av = cP
ae:
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	if u == 0 {
		goto af
	}
	cQ = m.G5
	if u != cQ {
		goto ag
	}
af:
	aY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aY != 0 {
		av = aY
		goto ae
	}
	aw = 0
	v = aw
	c = aw
	d = aw
ah:
	cS = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[141])))
	cT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if a2 == 0 {
		goto ai
	}
	cU = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	e = cU
aj:
	if e == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)+56))
	if a5 == 0 {
		goto G
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto G
	}
	cW = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, e, C)
	a = m.M
	f = cW
H:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto ak
	}
	if 1073741823 < R {
		goto I
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = m.G28
	if c0 == c1 {
		goto al
	}
	S = -2147483648
	n = 0
	T = b + 84
	w = f
l:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	o = Fn10989(m, w, T, S, aA)
	a = m.M
	if n == aA {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	if o == 0 {
		goto c
	}
	if d == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	c2 = m.G5
	if o == c2 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if bm <= 1073741823 {
		goto am
	}
	ab = o
	ac = b
	ad = o
K:
	if ab == 0 {
		j = ac
		z = ad
		goto q
	}
	J = ab
	K = ac
	L = ad
L:
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		j = K
		z = L
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cn
	if cn != 0 {
		j = K
		z = L
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = K
	z = L
q:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if ae == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if af == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if ag == 0 {
		N = j
		O = z
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cs {
		N = j
		O = z
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ct
	if ct != 0 {
		N = j
		O = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	N = j
	O = z
	goto f
B:
	switch l2 + -2 {
	case 0:
		as = al
		goto M
	case 1:
		goto an
	default:
		goto Z
	}
C:
	aq = 0
	cD = m.G1
	cE = Fn11118(m, l3, l1+l2<<2, b+80, aq, b+64, l2, am, cD+7899, aq)
	a = m.M
	if cE < aq {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		P = aO
		goto ao
	}
	cF = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aP {
		goto ap
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aP + 1
ap:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	P = aQ
ao:
	if 1 < uint32(l2) {
		k = P
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cH == 0 {
		cu = l2
		goto F
	}
	ar = l2 + 1
	if ar == 2 {
		k = P
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b+64+ar<<2)))
	if cI == 0 {
		cu = ar
		goto F
	}
	k = P
	goto b
D:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aN {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	goto C
E:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	goto D
Y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	goto E
M:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if as != 0 {
		k = as
		goto b
	}
	cJ = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aU {
		goto av
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aU + 1
av:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	k = aV
	goto b
an:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	as = Q
	goto M
aa:
	aW = B + 5666
	goto ab
ac:
	aX = 2
	goto ad
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a0 + 1
ay:
	cR = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	v = u
	c = cR
	d = ax
	goto ah
ai:
	cV = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	e = cV
	goto aj
a:
	cl = m.G1
	Fn10991(m, cl+7774, h, cl+2375)
	a = m.M
	ab = i
	ac = b
	ad = 0
	goto K
N:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	h = ci
	i = cj
	goto a
t:
	dn = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[145])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bS == 0 {
		goto az
	}
	dp = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l, bR)
	a = m.M
	A = dp
aA:
	if A == 0 {
		aa = g
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ds = m.G28
	if dr == ds {
		goto aB
	}
	q = 0
	y = g
	Y = b + 80 | 4
	Z = -2147483645
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bX = 0
	r = Fn10989(m, y, Y, Z, bX)
	a = m.M
	if q == bX {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto v
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto P
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	b4 = 230
	dt = m.G5
	if r == 0 {
		h = b4
		i = dt
		goto a
	}
	du = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[141])))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if b6 == 0 {
		goto aC
	}
	dw = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, l, b5)
	a = m.M
	s = dw
aD:
	if s == 0 {
		goto R
	}
	dy = m.Env.PyObject_SetItem(m, s, C, r)
	a = m.M
	if dy < 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	dz = m.G5
	if 1073741823 < cb {
		J = dz
		K = b
		L = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cb + 1
	dA = m.G5
	J = dA
	K = b
	L = k
	goto L
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = bm + 1
	ab = o
	ac = b
	ad = o
	goto K
aE:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto U
	}
	di = m.G17
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.G5
	dl = m.Env.PyErr_GivenExceptionMatches(m, bP, dj)
	a = m.M
	if dl != 0 {
		goto aF
	}
	h = 230
	i = dk
	goto a
g:
	bG = *(*int32)(unsafe.Add(a, uint32(t)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = v
	if X == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	bL = 226
	aG = 0
	if c == aG {
		h = bL
		i = aG
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		h = bL
		i = aG
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	bO = 226
	aH = 0
	if bN == aH {
		ci = bO
		cj = aH
		ck = c
		goto N
	}
	h = bO
	i = aH
	goto a
d:
	bE = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	aF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[147])))
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dg, aF, dh)
	a = m.M
	if G == 0 {
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		g = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bF + 1
	g = G
	goto t
c:
	F = *(*int32)(unsafe.Add(a, uint32(t)+88))
	c3 = m.G31
	if F == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c3)))
	if x != p {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	V = F
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	de = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < bw {
		goto aI
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = bw + 1
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	if W == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if c == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
G:
	if a4 == 0 {
		goto aJ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if cX != 0 {
		cY = Fn11144(m, e, C)
		a = m.M
		f = cY
		goto H
	}
aJ:
	cZ = Fn11145(m, e, C)
	a = m.M
	f = cZ
	goto H
ak:
	if 1073741823 < R {
		goto c
	}
	bn = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
al:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a9 + 1
aL:
	ay = 1
	az = b + 80
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		S = ay
		n = E
		T = az
		w = D
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		S = ay
		n = E
		T = az
		w = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = ay
	n = E
	T = az
	w = D
	goto l
aG:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bo&67108864 == 0 {
		goto aM
	}
	c5 = Fn11127(m, x, p)
	a = m.M
	aE = c5
V:
	if aE == 0 {
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(t)+88))
	U = dd
W:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = bt
	if U == bt {
		goto y
	}
	V = U
	goto aH
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto h
	}
	if -1 < bo {
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if c8&1073741824 == 0 {
		goto h
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if c9&64 == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+172))
	if aB == 0 {
		goto aN
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bp < 1 {
		goto g
	}
	aC = aB + 16
	bq = bp
aO:
	da = *(*int32)(unsafe.Add(a, uint32(aC)))
	if da == p {
		U = F
		goto W
	}
	br = bq + -1
	if br == 0 {
		goto g
	}
	aC = aC + 4
	bq = br
	goto aO
h:
	dc = m.Env.PyErr_GivenExceptionMatches(m, x, p)
	a = m.M
	aE = dc
	goto V
aN:
	aD = x
aP:
	if aD == 0 {
		goto aQ
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	if bs != p {
		aD = bs
		goto aP
	}
	U = F
	goto W
aQ:
	db = m.G20
	aE = base.B2i32(p == db)
	goto V
U:
	dm = m.G5
	bQ = Fn10994(m, aF)
	a = m.M
	if bQ != 0 {
		g = bQ
		goto t
	}
	h = 230
	i = dm
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
az:
	dq = m.Env.PyObject_GetAttr(m, l, bR)
	a = m.M
	A = dq
	goto aA
O:
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	dC = m.G5
	if ce <= 1073741823 {
		goto aR
	}
	h = 230
	i = dC
	goto a
aB:
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
aS:
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bU + 1
aT:
	aI = 4
	aJ = b + 80
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		q = I
		y = H
		Y = aJ
		Z = aI
		goto u
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	if bW != 0 {
		q = I
		y = H
		Y = aJ
		Z = aI
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = I
	y = H
	Y = aJ
	Z = aI
	goto u
aC:
	dx = m.Env.PyObject_GetAttr(m, l, b5)
	a = m.M
	s = dx
	goto aD
R:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cc {
		goto X
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	if cd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	dB = m.G5
	if s == 0 {
		h = b4
		i = dB
		goto a
	}
	aa = s
	goto O
aR:
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	cg = 230
	ch = m.G5
	if cf != 0 {
		h = cg
		i = ch
		goto a
	}
	ci = cg
	cj = ch
	ck = aa
	goto N
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, ab, aX, ay, aY, az, aZ, aA, cK, cL, aB, a0, aC int32
	var a1, ac, cM, cN, cO, aD, cP, cQ, a2, aE, aF, a3, cR, a4, a5, aG int32
	var u, v, cS, cT, cU, cV, a6, cW, h, aH, a7, cX, cY, w, a8, a9 int32
	var cZ, c0, j, ad, aI, c1, ba, aJ, ae, bb, c, bc, bd, be, aK, c2 int32
	var c3, d, bf, bg, aL, bh, c4, bi, c5, bj, c6, c7, g, L, bk, N int32
	var c8, c9, e, bl, aM, bm, bn, bo, bp, da, bq, db, dc, dd, br, de int32
	var df, bs, dg, bt, bu, bv, bw, q, bx, by, dh, di, aN, aO, bz, bA int32
	var dj, af, ag, O, aP, aQ, k, bB, bC, bD, bE, bF, P, i, l, n int32
	var dk, f, bG, bH, Q, bI, bJ, bK, dl, dm, x, R, bL, bM, aR, aS int32
	var bN, bO, o, r, ah, ai, aT, s, bP, bQ, bR, bS, bT, bU, dn, bV int32
	var do, dp, y, S, bW, bX, aU, aV, bY, bZ, p, aj, t, ak, b0, z int32
	var b1, b2, b3, b4, b5, dq, b6, b7, b8, b9, ca, A, B, C, D, cb int32
	var E, F, G, H, I, J, K, cc, cd, al, am, an, ao, ap, aq, ar int32
	var ce, cf, cg, ch, ci, cj, ck, cl, as, cm, cn, co, T, U, V, W int32
	var X, Y, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, at, cz, cA, au int32
	var cB, cC, Z, av, dr, ds, dt, aw, cD, cE, ax, cF, cG, cH, aa int32
	var du int64
	_, _, _ = cO, dd, dt
	cI = m.G0
	b = cI - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	du = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = du
	if l3 == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto c
	}
	if ab == 0 {
		goto B
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto C
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 21592
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, ac+102398, b+16)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
i:
	cH = m.G1
	Fn10991(m, cH+71882, 347, cH+2375)
	a = m.M
	aa = 0
e:
	m.G0 = b + 112
	return aa
c:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 71987
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av + 21592
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+102398, b+48)
	a = m.M
	goto c
T:
	Z = u + 2
	goto a
U:
	Z = u + 3
	goto a
f:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aH
	a7 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[139])))
	w = Fn10978(m, cY, b+88, 1)
	a = m.M
	if w != 0 {
		goto V
	}
	a8 = 0
	A = a8
	B = aH
	C = a8
	D = 348
b:
	cb = 0
	al = A
	am = cb
	an = B
	ao = C
	ap = cb
	aq = D
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
k:
	cg = am
	ch = an
	ci = ao
	cj = al
	ck = ap
	cl = aq
W:
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto l
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
l:
	co = m.G1
	Fn10991(m, co+71882, cl, co+2375)
	a = m.M
	T = 0
	U = cg
	V = ch
	W = ci
	X = cj
	Y = ck
X:
	if V == 0 {
		goto m
	}
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto m
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if W == 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto o
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cu
	if cu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if Y == 0 {
		goto p
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto p
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
p:
	if U == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if at == 0 {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto r
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		aa = T
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		aa = T
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		aa = T
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aa = T
	goto e
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aG = l2
		goto Y
	}
	aE = l2
	aF = b + 80 + l2<<2
	a3 = a2
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cR == 0 {
		Z = aE
		goto a
	}
	a4 = aE + 1
	a5 = a3 + -1
	if a5 != 0 {
		aE = a4
		aF = aF + 4
		a3 = a5
		goto Z
	}
	aG = a4
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	u = aG
	v = b + 80 + aG<<2
aa:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if cS == 0 {
		Z = u
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cT != 0 {
		goto ab
	}
	Z = u + 1
	goto a
Q:
	aD = 0
	cP = m.G1
	cQ = Fn11118(m, l3, aX, b+88, aD, b+80, l2, ab, cP+71987, aD)
	a = m.M
	if cQ < aD {
		goto c
	}
	goto D
B:
	if l2 != 2 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	goto f
C:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aZ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aA = 0
	cK = m.G1
	cL = Fn11118(m, l3, aX, b+88, aA, b+80, l2, ab, cK+71987, aA)
	a = m.M
	if cL < aA {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aY + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto C
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cU == 0 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cV == 0 {
		goto U
	}
	a6 = u + 4
	if a6 != 2 {
		u = a6
		v = v + 16
		goto aa
	}
	goto f
g:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		al = E
		am = F
		an = G
		ao = H
		ap = J
		aq = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = E
	am = F
	an = G
	ao = H
	ap = J
	aq = K
	goto j
V:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[138])))
	j = Fn10979(m, w, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	if j == 0 {
		ad = 0
		E = ad
		F = ad
		G = a9
		H = ad
		I = w
		J = ad
		K = 348
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c1 != 0 {
		aJ = aI
		ae = 0
		goto E
	}
	if aI <= 1073741823 {
		goto ag
	}
	c = j
s:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = be + 1
ah:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = m.Env.PyObject_VectorcallMethod(m, c3, b+88, int32(-2147483647), aK)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto ai
	}
	aL = 0
	cg = aK
	ch = c
	ci = aL
	cj = aL
	ck = aL
	cl = 349
	goto W
E:
	if 1073741823 < aJ {
		c = ae
		goto s
	}
	bb = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		c = ae
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = ae
	goto s
ag:
	ba = aI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	aJ = ba
	ae = j
	goto E
ai:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	c4 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[141])))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bj == bh {
		goto aj
	}
	c6 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, h, bi)
	a = m.M
	g = c6
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	L = 350
	if g != 0 {
		goto al
	}
	A = d
	B = c
	C = 0
	D = L
	goto b
aj:
	c7 = m.Env.PyObject_GetAttr(m, h, bi)
	a = m.M
	g = c7
	goto ak
al:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
am:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	e = m.Env.PyObject_VectorcallMethod(m, c9, b+88, int32(-2147483647), N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto t
	}
	aM = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		bn = aM
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm
an:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if e == bp {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	da = m.G5
	if e == da {
		bq = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bq + 16104
		db = m.G4
		dc = *(*int32)(unsafe.Add(a, uint32(db)))
		dd = m.Env.PyErr_Format(m, dc, bq+102649, b)
		a = m.M
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G9
	df = m.G1
	if br == de {
		goto ao
	}
	bs = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[142])))
	dg = m.G33
	if br != dg {
		goto ap
	}
ao:
	bt = m.Env.PyDict_Size(m, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if bu <= 1073741823 {
		goto aq
	}
	O = e
	aP = bt
	aQ = 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		A = d
		B = c
		C = N
		D = L
		goto b
	}
	k = O
	bB = aP
	bC = aQ
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bF = b + 92
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	i = P
	l = P
	n = P
J:
	dk = Fn11157(m, k, bB, b+108, b+100, b+104, bC)
	a = m.M
	switch dk + 1 {
	case 0:
		E = d
		F = i
		G = c
		H = l
		I = k
		J = n
		K = 350
		goto g
	case 1:
		goto as
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bK + 1
at:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = m.G28
	if dl == dm {
		goto au
	}
	o = 0
	r = f
	ah = -2147483648
	ai = bF
w:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	s = Fn10989(m, r, ai, ah, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	if o == aT {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto x
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bQ
	if bQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto K
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	if s != 0 {
		goto av
	}
	E = d
	F = i
	G = c
	H = f
	I = k
	J = Q
	K = 351
	goto g
L:
	k = q
	bB = 0
	bC = bw
	goto ar
ap:
	if bs == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = 0
	q = m.Env.PyObject_VectorcallMethod(m, bs, b+88, int32(-2147483647), bw)
	a = m.M
	if q != 0 {
		goto ax
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	A = d
	B = c
	C = bx
	D = L
	goto b
aq:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu + bv
	O = e
	aP = bt
	aQ = bv
	goto H
h:
	O = af
	aP = ag
	aQ = 0
	goto H
aw:
	dj = m.Env.PyObject_GetIter(m, e)
	a = m.M
	af = dj
	ag = 0
	goto h
ax:
	by = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dh = m.G29
	if by == dh {
		goto L
	}
	di = m.G12
	if by == di {
		goto L
	}
	aN = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aO = 0
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		af = aN
		ag = aO
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		af = aN
		ag = aO
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	af = aN
	ag = aO
	goto h
M:
	E = d
	F = s
	G = c
	H = f
	I = k
	J = Q
	K = 353
	goto g
as:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + 1
ay:
	T = d
	U = i
	V = c
	W = l
	X = d
	Y = n
	goto X
au:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bL + 1
az:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bM + 1
aA:
	aR = 1
	aS = b + 88
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		o = x
		r = R
		ah = aR
		ai = aS
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = x
	r = R
	ah = aR
	ai = aS
	goto w
av:
	if i == 0 {
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dn = m.G5
	if s == dn {
		i = s
		l = f
		n = Q
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = m.G28
	if do == dp {
		goto aC
	}
	p = 0
	aj = -2147483646
	t = c
	ak = bF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	b0 = 0
	z = Fn10989(m, t, ak, aj, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	if p == b0 {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto A
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	if z == b5 {
		goto M
	}
	dq = m.Env.PyObject_SetItem(m, d, s, z)
	a = m.M
	if dq < 0 {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	i = s
	l = f
	n = Q
	goto J
aC:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bW + 1
aD:
	bX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bX + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aU = 3
	aV = b + 88
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		p = S
		aj = aU
		t = y
		ak = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = S
	aj = aU
	t = y
	ak = aV
	goto z
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, cn, b, as, P, at, aa, au, ab, av, ac, aw, co, cp, ad, ax int32
	var ae, ay, af, az, Q, cq, cr, cs, ct, cu, aA, aB, ag, ah, cv, ai int32
	var aj, y, z, cw, cx, cy, cz, aC, A, c, aD, k, cA, aE, cB, aF int32
	var cC, cD, d, aG, cE, cF, cG, cH, aH, aI, aJ, cI, ak, aK, cJ, cK int32
	var p, cL, al, cM, aL, aM, am, cN, an, cO, aN, aO, cP, cQ, B, cR int32
	var cS, ao, aP, aQ, aR, cT, cU, aS, F, aT, cV, aU, cW, aV, aW, aX int32
	var aY, cX, aZ, cY, a0, cZ, c0, a1, l, o, a2, c1, c2, e, a3, a4 int32
	var a5, a6, a7, c3, c4, n, a8, a9, ba, R, bb, c5, bc, bd, q, c6 int32
	var c7, be, bf, bg, bh, r, bi, c8, G, c9, da, db, dc, dd, f, bj int32
	var bk, bl, bm, bn, bo, bp, bq, S, br, de, bs, bt, s, df, H, bu int32
	var bv, bw, bx, by, dg, bz, bA, bB, bC, t, bD, dh, I, di, dj, dk int32
	var dl, dm, J, bE, bF, dn, do, u, bG, bH, bI, bJ, K, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, v, w, x, bW, bX, bY, bZ int32
	var b0, b1, b2, g, h, i, j, b3, C, L, D, E, b4, b5, b6, b7 int32
	var b8, b9, T, ca, cb, U, cc, cd, V, ce, cf, N, W, dp, dq, dr int32
	var X, cg, ch, Y, ci, cj, Z, ck, cl, cm, O int32
	var ds, dt, ap, aq int64
	_, _, _, _ = cs, c6, df, dr
	ar = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ds = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == ar {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto p
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 57005
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21592
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, Q+102398, b)
	a = m.M
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ck {
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl
	if cl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	cm = m.G1
	Fn11252(m, cm+56989, 1903, cm+2891)
	a = m.M
	O = 0
f:
	m.G0 = b + 96
	return O
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X == 0 {
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 57005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 21592
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, W+102398, b+32)
	a = m.M
	goto d
U:
	N = z + 2
	goto b
V:
	N = z + 3
	goto b
W:
	N = l2 + ah
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
X:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[150])))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aF == 0 {
		goto Y
	}
	cC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, A, aE)
	a = m.M
	d = cC
Z:
	if d != 0 {
		goto aa
	}
	aG = 0
	g = aG
	h = c
	i = aG
	j = 1906
a:
	b3 = m.G1
	Fn11252(m, b3+56989, j, b3+2891)
	a = m.M
	C = g
	L = h
	D = i
	E = 0
s:
	if C == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b6 {
		goto k
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b7
	if b7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V == 0 {
		O = E
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ce {
		O = E
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cf
	if cf != 0 {
		O = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = E
	goto f
u:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		aj = l2
		goto ab
	}
	ag = b + 80 + l2<<2
	ah = 0
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cv == 0 {
		goto W
	}
	ai = ah + 1
	if aB^ai != 3 {
		ag = ag + 4
		ah = ai
		goto ac
	}
	aj = l2 + ai
ab:
	if uint32(l2) < 3 {
		goto g
	}
	y = b + 80 + aj<<2
	z = aj
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	if cw == 0 {
		N = z
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cx != 0 {
		goto ae
	}
	N = z + 1
	goto b
R:
	ct = m.G1
	cu = Fn11405(m, l3, at, b+64, b+80, l2, P, ct+57005)
	a = m.M
	if cu < 0 {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto T
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	goto g
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	co = m.G1
	cp = Fn11405(m, l3, at, b+64, b+80, l2, P, co+57005)
	a = m.M
	if cp < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto q
S:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto r
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cy == 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cz == 0 {
		goto V
	}
	aC = z + 4
	if aC != 3 {
		y = y + 16
		z = aC
		goto ad
	}
	goto g
Y:
	cD = m.Env.PyObject_GetAttr(m, A, aE)
	a = m.M
	d = cD
	goto Z
aa:
	cE = m.G23
	if d == cE {
		goto v
	}
	cF = m.G24
	if d == cF {
		goto v
	}
	cG = m.G5
	if d != cG {
		goto al
	}
v:
	cH = m.G23
	aJ = base.B2i32(d == cH)
am:
	if aJ != 0 {
		l = d
		o = 0
		goto w
	}
	cI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[151])))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		p = ak
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[151])))
	p = cK
an:
	cL = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < al {
		aM = al
		goto ao
	}
	cM = m.G11
	aL = al + 1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aL
	aM = aL
ao:
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if am == -1 {
		ao = aM
		goto ap
	}
	cN = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[152])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cO)+52))
	if aN == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if aO == 0 {
		goto x
	}
	cP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, an, am)
	a = m.M
	B = cP
aq:
	if B != 0 {
		goto ar
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ao = cS
ap:
	if 1073741823 < ao {
		goto y
	}
	aP = m.G11
	aQ = ao + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	aR = 1909
	if aQ == 0 {
		bY = d
		bZ = c
		b0 = p
		b1 = aP
		b2 = aR
		goto z
	}
	g = d
	h = c
	i = p
	j = aR
	goto a
al:
	aH = 0
	aI = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH <= aI {
		aJ = aI
		goto am
	}
	g = d
	h = c
	i = aH
	j = 1907
	goto a
z:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	g = bY
	h = bZ
	i = b0
	j = b2
	goto a
c:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		g = l
		h = v
		i = o
		j = x
		goto a
	}
	bY = l
	bZ = v
	b0 = o
	b1 = w
	b2 = x
	goto z
A:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	v = bT
	w = bU
	x = bV
	goto c
as:
	bQ = bM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	bR = 1915
	if bQ != 0 {
		v = f
		w = k
		x = bR
		goto c
	}
	bS = K
	bT = f
	bU = k
	bV = bR
	goto A
at:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bN {
		goto B
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bO
	if bO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if bP <= 1073741823 {
		goto au
	}
	C = l
	L = u
	D = o
	E = u
	goto s
n:
	bK = 1915
	bL = m.G1
	Fn11252(m, bL+25464, bK, bL+2891)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if bM <= 1073741823 {
		goto as
	}
	v = f
	w = k
	x = bK
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bD + 1
av:
	dh = m.G2
	I = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	dj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[154])))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	J = Fn11418(m, di, dh+6281, dj, t, dk, dl, dm)
	a = m.M
	if J == 0 {
		K = t
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	u = m.Env.PyObject_VectorcallMethod(m, do, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	if u != 0 {
		goto at
	}
	g = l
	h = f
	i = o
	j = 1915
	goto a
G:
	dg = *(*int32)(unsafe.Add(a, uint32(S)+152))
	bz = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, S, 0)
	a = m.M
	if bz != 0 {
		t = bz
		goto C
	}
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		K = bA
		goto n
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	K = bC
	goto n
o:
	bu = 1913
	bv = m.G1
	Fn11252(m, bv+25464, bu, bv+2891)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		v = e
		w = n
		x = bu
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	by = 1913
	if bx == 0 {
		bS = H
		bT = e
		bU = n
		bV = by
		goto A
	}
	v = e
	w = n
	x = by
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aw:
	c8 = m.G2
	G = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	da = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[159])))
	db = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	f = Fn11418(m, c9, c8+6280, da, r, db, dc, dd)
	a = m.M
	if f == 0 {
		H = r
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	bl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bp + 1
ax:
	bq = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[160])))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[161])))
	if br < 1 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if de != 28 {
		goto G
	}
	bs = m.G1
	bt = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[161]))) = bt
	s = *(*int32)(unsafe.Add(a, uint32(bs+960804+bt<<2)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 0
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(s))) = aq
	df = m.Env.PyObject_Init(m, s, S)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	t = s
	goto C
ay:
	g = F
	h = c
	i = p
	j = 1910
	goto a
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483646), int32(0))
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if e != 0 {
		goto aA
	}
	g = l
	h = c
	i = o
	j = 1911
	goto a
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto M
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cX = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[150])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if a0 == 0 {
		goto aC
	}
	cZ = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, A, aZ, F)
	a = m.M
	a1 = cZ
aD:
	if a1 < 0 {
		goto ay
	}
	l = F
	o = p
	goto w
y:
	g = d
	h = c
	i = p
	j = 1909
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[164])))
	aS = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	F = m.Env.PyObject_VectorcallMethod(m, cU, b+64, int32(-2147483645), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto N
	}
	cV = m.G11
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = aU
	if aU != 0 {
		goto N
	}
	cW = m.G11
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto O
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if F != 0 {
		goto aB
	}
	goto y
x:
	cQ = Fn11603(m, an, am)
	a = m.M
	B = cQ
	goto aq
aC:
	c0 = m.Env.PyObject_SetAttr(m, A, aZ, F)
	a = m.M
	a1 = c0
	goto aD
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto P
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	n = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto Q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	if n == 0 {
		g = l
		h = e
		i = o
		j = 1913
		goto a
	}
	ba = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[166])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[167])))
	if bb < 1 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if c5 == 28 {
		bc = m.G1
		bd = bb + -1
		*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[167]))) = bd
		q = *(*int32)(unsafe.Add(a, uint32(bc+960804+bd<<2)+uint32(_consts[168])))
		*(*int32)(unsafe.Add(a, uint32(q)+24)) = 0
		ap = 0
		*(*int64)(unsafe.Add(a, uint32(q)+16)) = ap
		*(*int64)(unsafe.Add(a, uint32(q)+8)) = ap
		*(*int64)(unsafe.Add(a, uint32(q))) = ap
		c6 = m.Env.PyObject_Init(m, q, R)
		a = m.M
		m.Env.PyObject_GC_Track(m, q)
		a = m.M
		r = q
		goto H
	}
aF:
	c7 = *(*int32)(unsafe.Add(a, uint32(R)+152))
	be = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, 0)
	a = m.M
	if be != 0 {
		r = be
		goto H
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		H = bf
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	H = bh
	goto o
au:
	*(*int32)(unsafe.Add(a, uint32(u))) = bP + 1
	C = l
	L = u
	D = o
	E = u
	goto s
}
func Fn12202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, b, ax, ch, P, ay, ac, az, ad, aA, ci, cj, ae, aB, af, aC int32
	var Q, ck, cl, cm, cn, co, aD, ag, ah, aE, cp, aF, aG, ai, x, y int32
	var cq, cr, cs, ct, aH, c, aI, aj, aJ, cu, cv, g, aK, aL, cw, s int32
	var cx, cy, ak, cz, cA, cB, aM, al, cC, cD, cE, aN, aO, cF, k, cG int32
	var cH, cI, cJ, cK, am, aP, aQ, aR, aS, aT, z, aU, aV, aW, cL, cM int32
	var R, cN, cO, D, aX, aY, aZ, a0, a1, cP, cQ, f, a2, a3, a4, cR int32
	var cS, a5, cT, an, a6, cU, cV, cW, cX, a7, a8, d, a9, ba, cY, cZ int32
	var ao, S, bb, bc, bd, be, l, bf, bg, c0, ap, c1, E, bh, bi, c2 int32
	var c3, c4, bj, i, c5, bk, c6, bl, c7, c8, j, T, bm, bn, bo, c9 int32
	var da, F, bp, bq, db, dc, aq, ar, br, bs, bt, bu, bv, A, G, bw int32
	var dd, de, B, bx, by, bz, bA, bB, bC, e, U, as, at, au, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, df, dg, bM, bN, av, bO, h, dh, bP int32
	var aw, di, dj, bQ, dk, dl, dm, dn, bR, V, bS, bT, H, I, t, bU int32
	var bV, bW, W, bX, bY, J, K, L, bZ, n, o, p, q, b0, b1, u int32
	var v, w, b2, b3, b4, b5, C, b6, r, X, b7, b8, Y, b9, ca, N int32
	var Z, do, dp, dq, aa, cb, cc, ab, cd, ce, cf, O int32
	var dr int64
	_, _ = cm, dq
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	dr = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto w
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto x
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 58763
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 21592
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, Q+102398, b)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	cf = m.G1
	Fn12080(m, cf+58708, 150, cf+1955)
	a = m.M
	O = 0
i:
	m.G0 = b + 80
	return O
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto h
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 58763
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 21592
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, Z+102398, b+32)
	a = m.M
	goto g
W:
	N = x + 2
	goto b
X:
	N = x + 3
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if g != 0 {
		goto Z
	}
	C = 153
c:
	b6 = m.G1
	Fn12080(m, b6+58708, C, b6+1955)
	a = m.M
	r = 0
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		O = r
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b9 {
		O = r
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ca
	if ca != 0 {
		O = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	O = r
	goto i
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		ai = l2
		goto aa
	}
	ag = l2
	ah = b + 56 + l2<<2
	aE = aD
ab:
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cp == 0 {
		N = ag
		goto b
	}
	aF = ag + 1
	aG = aE + -1
	if aG != 0 {
		ag = aF
		ah = ah + 4
		aE = aG
		goto ab
	}
	ai = aF
aa:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ai
	y = b + 56 + ai<<2
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	if cq == 0 {
		N = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cr != 0 {
		goto ad
	}
	N = x + 1
	goto b
T:
	cn = m.G1
	co = Fn12170(m, l3, ay, b+64, b+56, l2, P, cn+58763)
	a = m.M
	if co < 0 {
		goto g
	}
	goto z
w:
	if l2 != 2 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto j
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ci = m.G1
	cj = Fn12170(m, l3, ay, b+64, b+56, l2, P, ci+58763)
	a = m.M
	if cj < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto z
U:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto x
ad:
	cs = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if ct == 0 {
		goto X
	}
	aH = x + 4
	if aH != 2 {
		x = aH
		y = y + 16
		goto ac
	}
	goto j
Z:
	cw = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[173])))
	cx = m.G5
	if s != cx {
		goto ai
	}
	cy = m.G5
	if g != cy {
		goto l
	}
r:
	z = 0
d:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto A
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if z == 0 {
		goto aj
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	R = 154
	cN = m.G35
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	D = Fn12087(m, cO, b+68, -2147483647)
	a = m.M
	if D == aW {
		C = R
		goto c
	}
	aX = 0
	Fn12114(m, D, aX, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		C = R
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		C = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	C = R
	goto c
m:
	if v == 0 {
		goto s
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto s
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if w == 0 {
		r = u
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		r = u
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		r = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = u
	goto k
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b0 {
		u = n
		v = p
		w = q
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b1
	if b1 != 0 {
		u = n
		v = p
		w = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = n
	v = p
	w = q
	goto m
e:
	bZ = m.G1
	Fn12080(m, bZ+58708, J, bZ+1955)
	a = m.M
	n = a4
	o = f
	p = K
	q = L
	goto a
B:
	bY = 0
	J = bX
	K = bY
	L = bY
	goto e
n:
	J = W
	K = d
	L = l
	goto e
t:
	W = 166
	goto n
f:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	bW = m.G1
	Fn12080(m, bW+58708, H, bW+1955)
	a = m.M
	n = 0
	o = f
	p = d
	q = I
	goto a
u:
	dh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dh)+64))
	if bP == 0 {
		goto ak
	}
	aw = 168
	di = m.G1
	dj = m.Env.Py_EnterRecursiveCall(m, di+10679)
	a = m.M
	if dj != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, aj, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		V = bQ
		goto D
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk != 0 {
		H = aw
		I = e
		t = h
		goto f
	}
	dl = m.G1
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetString(m, dn, dl+42561)
	a = m.M
	H = aw
	I = e
	t = h
	goto f
al:
	av = 166
	if 1073741823 < T {
		W = av
		goto n
	}
	bO = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bO
	if bO != 0 {
		W = av
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	W = av
	goto n
am:
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dg = m.G29
	if df != dg {
		goto an
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		h = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bM + 1
	h = e
	goto u
G:
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto H
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	bG = m.G1
	Fn12080(m, bG+58708, bD, bG+1955)
	a = m.M
	bH = 0
	if as != 0 {
		n = bH
		o = as
		p = at
		q = au
		goto a
	}
	u = bH
	v = at
	w = au
	goto m
l:
	k = m.Env.PyObject_RichCompare(m, g, s, int32(3))
	a = m.M
	if k != 0 {
		goto ao
	}
	aS = 0
ap:
	aT = 0
	U = g
	as = aS
	at = aT
	au = aT
	bD = 153
	goto G
ai:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cz = m.G22
	if ak == cz {
		goto l
	}
	cA = m.G25
	if ak != cA {
		goto aq
	}
	if g == s {
		goto r
	}
	goto l
aq:
	cB = m.G10
	if ak != cB {
		goto l
	}
	if g == s {
		z = 0
		goto d
	}
	aM = 1
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if al != cC {
		z = aM
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cD != cE {
		z = aM
		goto d
	}
	aN = 1
	if al == aN {
		goto r
	}
	aO = 16
	cF = m.Env.Memcmp(m, g+aO, s+aO, al)
	a = m.M
	if cF != 0 {
		z = aN
		goto d
	}
	goto r
ao:
	cG = m.G23
	if k == cG {
		goto I
	}
	cH = m.G24
	if k == cH {
		goto I
	}
	cI = m.G5
	if k != cI {
		goto ar
	}
I:
	cJ = m.G23
	am = base.B2i32(k == cJ)
as:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aR = 0
	if aR <= am {
		z = am
		goto d
	}
	aS = aR
	goto ap
ar:
	cK = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	am = cK
	goto as
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	a1 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, cQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		C = 156
		goto c
	}
	a4 = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[176])))
	a5 = Fn12196(m, f, cS)
	a = m.M
	if !(a4 <= a5) {
		bX = 157
		goto B
	}
	if a5 == 0 {
		goto au
	}
	cT = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[175])))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		d = an
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[175])))
	d = cV
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
av:
	ba = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ao = 0
	S = m.Env.PyObject_VectorcallMethod(m, cZ, b+64, int32(-2147483646), ao)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto L
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if S != 0 {
		goto aw
	}
	J = 161
	K = d
	L = ao
	goto e
au:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = m.G25
	if cW != cX {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		d = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a7 + 1
	d = f
	goto o
ax:
	a8 = m.Env.PyNumber_Long(m, f)
	a = m.M
	if a8 != 0 {
		d = a8
		goto o
	}
	bX = 160
	goto B
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto M
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		J = 163
		K = d
		L = ao
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	bg = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[178])))
	ap = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[179])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ap, c1)
	a = m.M
	if E == 0 {
		goto az
	}
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		i = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 1
	i = E
N:
	c5 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[180])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bl == 0 {
		goto aA
	}
	c7 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, i, bk)
	a = m.M
	j = c7
aB:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto al
	}
	if 1073741823 < T {
		goto O
	}
	bm = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
aC:
	bo = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, da, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if F != 0 {
		goto aD
	}
	H = 166
	I = l
	t = j
	goto f
az:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aE
	}
	c2 = m.G17
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bi, c3)
	a = m.M
	if c4 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bj = Fn12105(m, ap)
	a = m.M
	if bj == 0 {
		goto t
	}
	i = bj
	goto N
aA:
	c8 = m.Env.PyObject_GetAttr(m, i, bk)
	a = m.M
	j = c8
	goto aB
aD:
	db = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dc = m.G28
	if db == dc {
		goto aF
	}
	bv = b + 68
	A = 0
	G = j
	bw = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	B = Fn12087(m, G, bv, bw)
	a = m.M
	if A == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto R
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	if B == 0 {
		goto t
	}
	e = m.Env.PyNumber_Add(m, l, B)
	a = m.M
	if e != 0 {
		goto am
	}
	U = B
	as = f
	at = d
	au = l
	bD = 166
	goto G
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = br + 1
aH:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs + 1
aI:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bv = b + 64
	A = ar
	G = aq
	bw = 3
	goto aG
an:
	bN = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if bN != 0 {
		h = bN
		goto u
	}
	J = 168
	K = d
	L = e
	goto e
D:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		n = V
		o = f
		p = d
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = V
	o = f
	p = d
	q = e
	goto a
ak:
	bR = m.Env.PyObject_Call(m, aj, h, int32(0))
	a = m.M
	if bR != 0 {
		V = bR
		goto D
	}
	H = 168
	I = e
	t = h
	goto f
}
