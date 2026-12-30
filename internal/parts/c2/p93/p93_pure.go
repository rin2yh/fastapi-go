//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p92"
	"unsafe"
)

func Fn1496(m *base.Module, l0 int32) int32 {
	a := m.M
	var b6, b, b7, as, b8, b9, ca, at, au, L, V, av, aw, ax, ay, az int32
	var aA, W, cb, cc, cd, ce, X, aB, Y, aC, cf, aD, Z, cg, aE, ch int32
	var aF, aG, aH, aI, aa, aJ, aK, ab, N, ac, ad, aL, ci, aM, aN, O int32
	var cj, P, ck, aO, aP, aQ, aR, aS, ae, Q, cl, aT, af, cm, cn, co int32
	var aU, cp, aV, D, aW, aX, aY, aZ, cq, cr, a0, cs, ct, cu, cv, ag int32
	var cw, cx, cy, cz, ah, cA, cB, a1, cC, cD, l, ai, cE, cF, cG, R int32
	var cH, cI, cJ, E, cK, h, aj, a2, a3, q, a4, r, cL, cM, cN, a5 int32
	var a6, s, cO, cP, cQ, a7, a8, t, cR, cS, cT, a9, ba, bb, bc, bd int32
	var cU, cV, p, be, cW, bf, u, cX, cY, cZ, bg, bh, bi, bj, ak, c0 int32
	var c1, c2, k, bk, bl, S, bm, v, c3, c4, c5, bn, bo, w, c6, c7 int32
	var c8, bp, bq, br, bs, al, c9, da, db, dc, bt, dd, de, F, df, dg int32
	var x, bu, bv, bw, bx, dh, di, dj, by, bz, i, bA, T, bB, dk, dl int32
	var dm, bC, bD, dn, do, dp, am, bE, dq, dr, ds, G, dt, du, dv, dw int32
	var n, dx, dy, an, bF, H, bG, dz, dA, dB, bH, bI, j, ao, bJ, dC int32
	var dD, dE, bK, dF, dG, dH, I, dI, dJ, dK, dL, o, dM, dN, ap, bL int32
	var J, bM, bN, dO, dP, dQ, bO, bP, y, bQ, bR, dR, dS, dT, bS, bT int32
	var z, A, bU, bV, K, B, C, e, f, g, bW, bX, bY, bZ, b0, c int32
	var d, dU, b1, dV, dW, aq, b2, U, dX, b3, b4, dY, dZ, d0, d1, d2 int32
	var d3, b5, ar int32
	_, _, _ = cf, dx, dM
	b6 = m.G0
	b = b6 - 256
	m.G0 = b
	b7 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[0])))
	if as == 0 {
		goto A
	}
	if as != l0 {
		goto B
	}
	ar = 0
j:
	m.G0 = b + 256
	return ar
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < at {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at + 1
C:
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0]))) = l0
	L = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[1]))) = L
	V = 0
	if L != 0 {
		goto D
	}
	c = V
	d = 1
a:
	dU = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[0])))
	if b1 == 0 {
		goto E
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	if c^1|base.B2i32(dW == 0) != 0 {
		U = b1
		goto F
	}
	aq = m.G1
	Fn1506(m, aq+48382, d, aq+3853)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	if b2 == 0 {
		goto c
	}
	U = b2
F:
	dX = m.G1
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[0]))) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto c
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
c:
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[0])))
	if d3 != 0 {
		goto G
	}
	b5 = -1
H:
	ar = b5
	goto j
B:
	b8 = m.G1
	b9 = m.G6
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+120115)
	a = m.M
	ar = -1
	goto j
D:
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
I:
	aw = m.G1
	ax = m.Env.PyImport_AddModuleRef(m, aw+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2]))) = ax
	if ax == 0 {
		c = V
		d = 1
		goto a
	}
	ay = m.G1
	az = m.Env.PyImport_AddModuleRef(m, ay+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[3]))) = az
	if az == 0 {
		c = V
		d = 1
		goto a
	}
	aA = 0
	W = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	cd = m.Env.PyObject_SetAttrString(m, cb, W+93996, cc)
	a = m.M
	if !(aA <= cd) {
		c = aA
		d = 1
		goto a
	}
	ce = m.G7
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	if X&-65536 == 51314688 {
		goto J
	}
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(X) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(X)>>(uint(aB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y + 48387
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y + 53884
	aC = b + 48
	cf = m.Env.PyOS_snprintf(m, aC, int32(200), Y+71310, b+aB)
	a = m.M
	aD = 1
	Z = 0
	cg = m.Env.PyErr_WarnEx(m, Z, aC, aD)
	a = m.M
	if cg < Z {
		c = Z
		d = aD
		goto a
	}
J:
	aE = 0
	ch = m.G1
	aF = m.Env.PyTuple_New(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4]))) = aF
	if aF == 0 {
		c = aE
		d = 1
		goto a
	}
	aG = 0
	aH = m.G1
	aI = m.Env.PyBytes_FromStringAndSize(m, aH+122704, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[5]))) = aI
	if aI == 0 {
		c = aG
		d = 1
		goto a
	}
	aa = 0
	aJ = m.G1
	aK = m.Env.PyUnicode_FromStringAndSize(m, aJ+122704, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6]))) = aK
	if aK == aa {
		c = aa
		d = 1
		goto a
	}
	ab = 0
	N = ab
	ac = ab
	ad = ab
K:
	aL = m.G1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aL+192704+N))))
	aM = ci & 63
	aN = 0
	O = m.Env.PyUnicode_DecodeUTF8(m, aL+192864+ac, aM, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	if O == aN {
		P = O
		goto k
	}
	if uint32(ad) < 5 {
		P = O
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = cj
k:
	if P != 0 {
		goto L
	}
	c = 0
	d = 1
	goto a
M:
	aQ = m.G1
	aR = aQ + 192864 + aO
	aS = m.Env.PyBytes_FromStringAndSize(m, aR, int32(56))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7]))) = aS
	ae = 1
	Q = 0
	if aS == Q {
		c = Q
		d = ae
		goto a
	}
	cl = m.G1
	aT = m.Env.PyBytes_FromStringAndSize(m, aR+56, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[8]))) = aT
	if aT == 0 {
		c = Q
		d = ae
		goto a
	}
	af = 100
N:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm+910020+af)))
	co = m.Env.PyObject_Hash(m, cn)
	a = m.M
	if co == -1 {
		c = Q
		d = ae
		goto a
	}
	aU = af + 4
	if aU != 260 {
		af = aU
		goto N
	}
	cp = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	aV = 1
	D = m.Env.PyTuple_Pack(m, aV, b)
	a = m.M
	if D == 0 {
		goto O
	}
	aW = m.G1
	aX = Fn1497(m, 0, aW+752096, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[9]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		a0 = aX
		goto P
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[9])))
	a0 = cr
P:
	if a0 != 0 {
		goto l
	}
O:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto l
	}
	c = aV
	d = 1
	goto a
L:
	ck = m.G1
	*(*int32)(unsafe.Add(a, uint32(ck+910020+N+100))) = P
	aO = ac + aM
	aP = ad + 1
	if aP != 38 {
		N = N + 4
		ac = aO
		ad = aP
		goto K
	}
	goto M
l:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct != 0 {
		goto d
	}
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[10])))
	if cv == 0 {
		goto R
	}
	ag = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[11])))
	cy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	cz = m.Env.PyObject_SetAttr(m, cw, cx, cy)
	a = m.M
	if cz < 0 {
		goto d
	}
R:
	ah = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	cA = m.G1
	cB = m.Env.PyDict_GetItemString(m, ah, cA+48387)
	a = m.M
	if cB != 0 {
		goto S
	}
	a1 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[0])))
	cD = m.Env.PyDict_SetItemString(m, ah, a1+48387, cC)
	a = m.M
	if cD < 0 {
		goto d
	}
S:
	l = m.G1
	ai = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = l + 910268
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = l + 910244
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = l + 910224
	cE = Fn1498(m)
	a = m.M
	if cE < 0 {
		goto d
	}
	cF = Fn1499(m)
	a = m.M
	if cF < 0 {
		goto d
	}
	cG = Fn1500(m)
	a = m.M
	if cG < 0 {
		goto d
	}
	R = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	E = 1
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	h = Fn1501(m, cK, b+48, 3)
	a = m.M
	if h != 0 {
		goto T
	}
	c = E
	d = 4
	goto a
d:
	b0 = 1
	c = b0
	d = b0
	goto a
T:
	aj = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[20])))
	q = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
	r = Fn1502(m, h, a4)
	a = m.M
	if r == 0 {
		B = q
		C = h
		goto e
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	cN = m.Env.PyDict_SetItem(m, cM, a4, r)
	a = m.M
	if cN < 0 {
		e = r
		f = q
		g = h
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = Fn1502(m, h, a3)
	a = m.M
	if s == 0 {
		B = q
		C = h
		goto e
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	cQ = m.Env.PyDict_SetItem(m, cP, a3, s)
	a = m.M
	if cQ < 0 {
		e = s
		f = q
		g = h
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = Fn1502(m, h, a2)
	a = m.M
	if t == 0 {
		B = q
		C = h
		goto e
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	cT = m.Env.PyDict_SetItem(m, cS, a2, t)
	a = m.M
	if cT < 0 {
		e = t
		f = q
		g = h
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto o
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bd = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[24])))
	p = Fn1501(m, cV, b+48, 1)
	a = m.M
	if p != 0 {
		goto U
	}
	c = 1
	d = 5
	goto a
b:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if e == 0 {
		c = E
		d = f
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		c = E
		d = f
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		c = E
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = E
	d = f
	goto a
e:
	e = 0
	f = B
	g = C
	goto b
U:
	be = 5
	cW = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[23])))
	u = Fn1502(m, p, bf)
	a = m.M
	if u == 0 {
		B = be
		C = p
		goto e
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	cZ = m.Env.PyDict_SetItem(m, cY, bf, u)
	a = m.M
	if cZ < 0 {
		e = u
		f = be
		g = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ak = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[27])))
	k = Fn1501(m, c2, b+48, 2)
	a = m.M
	if k == 0 {
		c = 1
		d = 6
		goto a
	}
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[26])))
	S = 6
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[25])))
	v = Fn1502(m, k, bm)
	a = m.M
	if v == 0 {
		B = S
		C = k
		goto e
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	c5 = m.Env.PyDict_SetItem(m, c4, bm, v)
	a = m.M
	if c5 < 0 {
		e = v
		f = S
		g = k
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	w = Fn1502(m, k, bl)
	a = m.M
	if w == 0 {
		B = S
		C = k
		goto e
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	c8 = m.Env.PyDict_SetItem(m, c7, bl, w)
	a = m.M
	if c8 < 0 {
		e = w
		f = S
		g = k
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto u
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto v
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	al = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[1])))
	da = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[28])))
	db = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[29])))
	dc = m.Env.PyDict_SetItem(m, c9, da, db)
	a = m.M
	if !(0 <= dc) {
		c = 1
		d = 8
		goto a
	}
	bt = 9
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[19])))
	F = Fn1503(m, de)
	a = m.M
	if F == 0 {
		K = bt
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	x = Fn1504(m, F, b+52)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	if x == 0 {
		K = bt
		goto f
	}
	bw = 0
	bx = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	dj = m.Env.PyDict_SetItem(m, dh, di, x)
	a = m.M
	if bw <= dj {
		goto V
	}
	e = bw
	f = 9
	g = x
	goto b
f:
	c = 1
	d = K
	goto a
V:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = 1
		d = 12
		goto a
	}
	bA = 0
	T = 12
	bB = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	dl = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[26])))
	dm = m.Env.PyDict_SetItem(m, i, dk, dl)
	a = m.M
	if dm < bA {
		e = bA
		f = T
		g = i
		goto b
	}
	bC = 0
	bD = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	do = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[33])))
	dp = m.Env.PyDict_SetItem(m, i, dn, do)
	a = m.M
	if dp < bC {
		e = bC
		f = T
		g = i
		goto b
	}
	am = 0
	bE = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[34])))
	dr = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[23])))
	ds = m.Env.PyDict_SetItem(m, i, dq, dr)
	a = m.M
	if ds < am {
		e = am
		f = T
		g = i
		goto b
	}
	G = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[36])))
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	n = Fn1505(m, G+752064, dt, du, dv, dw)
	a = m.M
	if n == 0 {
		e = am
		f = T
		g = i
		goto b
	}
	dx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	dy = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = an
	bF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bF {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bF + 1
W:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	if H == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	bG = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	dB = m.Env.PyDict_SetItem(m, dz, dA, n)
	a = m.M
	if 0 <= dB {
		goto X
	}
	z = 12
	A = n
h:
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bU {
		K = z
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		K = z
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	K = z
	goto f
X:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		c = 1
		d = 24
		goto a
	}
	ao = 24
	bJ = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[32])))
	dD = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[33])))
	dE = m.Env.PyDict_SetItem(m, j, dC, dD)
	a = m.M
	if dE < 0 {
		z = ao
		A = j
		goto h
	}
	bK = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[34])))
	dG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[26])))
	dH = m.Env.PyDict_SetItem(m, j, dF, dG)
	a = m.M
	if dH < 0 {
		z = ao
		A = j
		goto h
	}
	I = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	dJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	dK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	dL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	o = Fn1505(m, I+752080, dI, dJ, dK, dL)
	a = m.M
	if o == 0 {
		z = ao
		A = j
		goto h
	}
	dM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = ap
	bL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bL {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = j
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	if J == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bM = 0
	bN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	dP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[39])))
	dQ = m.Env.PyDict_SetItem(m, dO, dP, o)
	a = m.M
	if !(bM <= dQ) {
		e = bM
		f = 24
		g = o
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto d
	}
	bQ = 0
	bR = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[1])))
	dS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[41])))
	dT = m.Env.PyDict_SetItem(m, dR, dS, y)
	a = m.M
	if !(bQ <= dT) {
		e = bQ
		f = 1
		g = y
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
E:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY != 0 {
		goto c
	}
	dZ = m.G1
	d0 = m.G3
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	m.Env.PyErr_SetString(m, d1, dZ+48382)
	a = m.M
	goto c
G:
	b5 = 0
	goto H
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, cq, b, au, aa, ab, av, ac, aw, ad, ax, ae, cr, cs, ay, ct int32
	var az, cu, aA, L, cv, af, cw, N, aB, ag, ah, aC, ai, aD, cx, aE int32
	var cy, aF, x, cz, aG, aH, cA, cB, cC, i, aI, d, aJ, cD, aj, cE int32
	var y, aK, aL, cF, cG, cH, aM, j, cI, aN, cJ, aO, cK, cL, c, aP int32
	var aQ, aR, aS, cM, ak, cN, z, aT, aU, cO, cP, cQ, aV, g, aW, aX int32
	var cR, cS, A, aY, aZ, a0, cT, cU, al, am, a1, a2, a3, a4, B, a5 int32
	var a6, p, a7, k, a8, a9, ba, bb, bc, bd, cV, be, cW, bf, cX, cY int32
	var e, bg, bh, an, cZ, c0, C, bi, ao, bj, bk, bl, c1, c2, ap, aq int32
	var bm, bn, bo, bp, q, D, bq, br, bs, O, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, c3, c4, c5, c6, bD, bE, bF, c7, ar, c8, E, bG int32
	var bH, c9, da, db, bI, h, dc, bJ, dd, bK, de, df, l, dg, dh, as int32
	var at, bL, bM, bN, bO, r, bP, n, bQ, di, dj, o, bR, P, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, F, s, G, H, b5 int32
	var b6, t, u, v, b7, b8, I, J, Q, R, b9, ca, f, cb, w, S int32
	var cc, cd, T, ce, cf, U, cg, ch, ci, V, dk, dl, dm, W, cj, ck int32
	var X, cl, cm, Y, cn, co, cp, K int32
	var dn, do int64
	_, _, _ = cz, cC, dm
	Z = 0
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	if l3 == Z {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto f
	}
	if aa == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	cz = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto W
	}
	aG = x + 6388
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Y
	}
	aH = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, x+122245, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cl {
		goto g
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cm
	if cm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cn {
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = co
	if co != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
h:
	cp = m.G1
	Fn2709(m, cp+52182, 1362, cp+4148)
	a = m.M
	K = 0
d:
	m.G0 = b + 96
	return K
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 52195
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 27185
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, V+122245, b+32)
	a = m.M
	goto f
b:
	aI = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	aj = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[45])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if y == 0 {
		goto aa
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		j = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	j = y
w:
	cI = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[46])))
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aO == 0 {
		goto ab
	}
	cK = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, j, aN)
	a = m.M
	c = cK
ac:
	if c != 0 {
		goto ad
	}
	aP = 0
	F = aP
	s = j
	G = aP
	H = 1363
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if G == 0 {
		I = F
		J = H
		goto j
	}
	t = F
	u = G
	v = H
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		I = t
		J = v
		goto j
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		I = t
		J = v
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	I = t
	J = v
j:
	if I == 0 {
		f = J
		goto a
	}
	Q = I
	R = J
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		f = R
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		f = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f = R
a:
	cb = m.G1
	Fn2709(m, cb+52182, f, cb+4148)
	a = m.M
	w = 0
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto m
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		K = w
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cg {
		K = w
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ch
	if ch != 0 {
		K = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	K = w
	goto d
r:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto z
	case 1:
		goto af
	default:
		goto V
	}
s:
	ae = 0
	cr = m.G1
	cs = Fn2835(m, l3, l1+l2<<2, b+80, ae, b+64, l2, aa, cr+52195, ae)
	a = m.M
	if cs < ae {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay != 0 {
		L = ay
		goto ag
	}
	ct = m.G21
	az = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < az {
		goto ah
	}
	cu = m.G21
	*(*int32)(unsafe.Add(a, uint32(cu))) = az + 1
ah:
	aA = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	L = aA
ag:
	if 1 < uint32(l2) {
		i = L
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cv == 0 {
		ci = l2
		goto v
	}
	af = l2 + 1
	if af == 2 {
		i = L
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+64+af<<2)))
	if cw == 0 {
		ci = af
		goto v
	}
	i = L
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto t
U:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	goto u
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	if ag != 0 {
		i = ag
		goto b
	}
	cx = m.G21
	aE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < aE {
		goto an
	}
	cy = m.G21
	*(*int32)(unsafe.Add(a, uint32(cy))) = aE + 1
an:
	aF = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	i = aF
	goto b
af:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aB + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	ag = N
	goto z
W:
	aG = x + 6849
	goto X
Y:
	aH = 2
	goto Z
aa:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto A
	}
	cF = m.G13
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aL, cG)
	a = m.M
	if cH != 0 {
		goto ap
	}
	f = 1363
	goto a
A:
	aM = Fn2728(m, aj)
	a = m.M
	if aM != 0 {
		j = aM
		goto w
	}
	f = 1363
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	cL = m.Env.PyObject_GetAttr(m, j, aN)
	a = m.M
	c = cL
	goto ac
B:
	t = 0
	u = c
	v = 1363
	goto k
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	aS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[44])))
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[47])))
	cN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ak, cN)
	a = m.M
	if z == 0 {
		goto aq
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
D:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	A = m.Env.PyObject_VectorcallMethod(m, cS, b+80, int32(-2147483647), aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	a0 = 1363
	if A == 0 {
		t = g
		u = c
		v = a0
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cU = m.G27
	if cT == cU {
		goto as
	}
	B = g
	a5 = b + 84
	a6 = -2147483647
	p = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	a7 = 0
	k = Fn2720(m, B, a5, a6, a7)
	a = m.M
	if p == a7 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	if k != 0 {
		goto au
	}
	t = 0
	u = c
	v = a0
	goto k
aq:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto av
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aU, cP)
	a = m.M
	if cQ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aV = Fn2728(m, ak)
	a = m.M
	if aV == 0 {
		goto B
	}
	g = aV
	goto D
as:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a1 + 1
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a2 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a2 + 1
ax:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	B = al
	a5 = b + 80
	a6 = 2
	p = am
	goto at
au:
	cV = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[49])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if bf == 0 {
		goto ay
	}
	cX = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	e = cX
az:
	bg = 1363
	if e != 0 {
		goto aA
	}
	F = 0
	s = k
	G = c
	H = bg
	goto i
ay:
	cY = m.Env.PyObject_GetAttr(m, d, be)
	a = m.M
	e = cY
	goto az
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
aB:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	C = m.Env.PyObject_VectorcallMethod(m, c0, b+80, int32(-2147483647), an)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto o
	}
	ao = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		bk = ao
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj
aC:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if C == 0 {
		F = an
		s = k
		G = c
		H = bg
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = m.G27
	if c1 == c2 {
		goto aD
	}
	q = 0
	D = c
	bq = b + 80 | 4
	br = -2147483645
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bs = 0
	O = Fn2720(m, D, bq, br, bs)
	a = m.M
	if q == bs {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto K
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	if O != 0 {
		goto aF
	}
	f = 1363
	goto a
aD:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	q = aq
	D = ap
	bq = b + 80
	br = 4
	goto aE
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	c3 = m.G22
	if i == c3 {
		goto N
	}
	c4 = m.G21
	if i == c4 {
		goto N
	}
	c5 = m.G5
	if i != c5 {
		goto aI
	}
N:
	c6 = m.G22
	bE = base.B2i32(i == c6)
aJ:
	if bE == 0 {
		goto e
	}
	bF = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[44])))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[51])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c7, ar, c8)
	a = m.M
	if E == 0 {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		h = E
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bG + 1
	h = E
O:
	dc = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bK == 0 {
		goto aL
	}
	de = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, d, bJ)
	a = m.M
	l = de
aM:
	if l != 0 {
		goto aN
	}
	Q = h
	R = 1365
	goto ae
aI:
	bD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto aJ
	}
	f = 1364
	goto a
aO:
	F = r
	s = l
	G = n
	H = 1365
	goto i
e:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		w = b2
		goto y
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	w = b4
	goto y
aK:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto P
	}
	c9 = m.G13
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_GivenExceptionMatches(m, bH, da)
	a = m.M
	if db != 0 {
		goto aP
	}
	f = 1365
	goto a
P:
	bI = Fn2728(m, ar)
	a = m.M
	if bI != 0 {
		h = bI
		goto O
	}
	f = 1365
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	df = m.Env.PyObject_GetAttr(m, d, bJ)
	a = m.M
	l = df
	goto aM
aN:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dh = m.G27
	if dg == dh {
		goto aQ
	}
	r = h
	bP = b + 80 | 4
	n = 0
	bQ = -2147483646
aR:
	di = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	dj = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[52])))
	if o == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bR + 1
aS:
	P = m.Env.PyObject_Vectorcall(m, r, bP, bQ, o)
	a = m.M
	if n == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if P != 0 {
		goto aT
	}
	f = 1365
	goto a
aQ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bL {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bL + 1
aU:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aV:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	r = as
	bP = b + 80
	n = at
	bQ = 3
	goto aR
aT:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, ck, b, cl, X, Y, ao, Z, cm, cn, l, G, co, cp, cq, H int32
	var ap, aa, ab, aq, cr, ac, cs, B, ar, I, ct, cu, cv, as, at, au int32
	var cw, cx, cy, av, ad, aw, i, cz, cA, J, K, ax, ay, az, aA, u int32
	var C, aB, aC, aD, cB, n, aE, aF, aG, aH, aI, aJ, aK, aL, aM, cC int32
	var o, aN, aO, p, cD, aP, aQ, aR, d, cE, aS, aT, q, aU, aV, aW int32
	var L, cF, aX, r, cG, N, ae, aY, aZ, a0, a1, v, D, a2, a3, af int32
	var c, a4, a5, a6, a7, a8, a9, ba, E, cH, ag, s, cI, bb, ah, bc int32
	var ai, bd, cJ, O, e, f, be, bf, cK, cL, P, bg, bh, bi, bj, Q int32
	var bk, bl, bm, bn, bo, bp, bq, cM, br, cN, bs, cO, bt, w, x, y int32
	var z, cP, bu, cQ, cR, cS, bv, cT, cU, cV, cW, g, bw, bx, by, bz int32
	var cX, cY, cZ, c0, c1, aj, bA, bB, c2, ak, bC, R, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, S, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, c3, c4, b2, c5, c6, c7, c8, A, b3, b4 int32
	var b5, b6, c9, da, al, b7, b8, db, dc, h, T, b9, ca, U, cb, cc int32
	var V, cd, ce, cf, am, j, k, cg, ch, t, W, ci, cj, F int32
	var dd int64
	_, _ = cq, cv
	an = 0
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	cl = m.G1
	dd = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == an {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto b
	}
	if X == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 22999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 122704
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, I+122245, b)
	a = m.M
b:
	aw = m.G1
	Fn3186(m, aw+22947, 301, aw+2222)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == 0 {
		F = t
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		F = t
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		F = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = t
	goto e
c:
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cg {
		t = k
		goto f
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ch
	if ch != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = k
	goto f
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto h
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	cf = m.G1
	Fn3186(m, cf+22947, 305, cf+2222)
	a = m.M
	am = 0
	if h == am {
		t = am
		goto f
	}
	j = h
	k = am
	goto c
d:
	h = 0
	goto a
B:
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cA = m.G27
	if cz == cA {
		goto W
	}
	u = 0
	C = i
	aB = b + 60
	aC = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	n = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[55])))
	if n == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
Y:
	aF = m.Env.PyObject_Vectorcall(m, C, aB, aC, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if u == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto C
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	if aF == aM {
		goto d
	}
	cC = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[56])))
	p = m.Env.X_PyType_Lookup(m, aN, aO)
	a = m.M
	if p == 0 {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cD)+136))
	if aP != 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	d = p
E:
	cE = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[57])))
	q = m.Env.X_PyType_Lookup(m, aS, aT)
	a = m.M
	if q == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+136))
	if aV != 0 {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aX = aU
	r = q
ae:
	cG = m.G27
	if aX == cG {
		goto af
	}
	v = 0
	D = r
	a2 = b + 60
	a3 = -2147483648
ag:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	c = Fn3185(m, D, a2, a3, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	if v == af {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if c == a8 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ag = cH
ah:
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if s == 0 {
		goto ai
	}
	cI = m.G5
	if s != cI {
		goto aj
	}
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bb != 0 {
		ag = bb
		goto ah
	}
	ah = 0
	O = ah
	e = ah
	f = ah
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = be + 1
al:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	if P == bi {
		goto am
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = O
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if Q == bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	cM = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[59])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cN)+64))
	if bs != 0 {
		goto an
	}
	cO = m.Env.PyObject_Call(m, d, br, int32(0))
	a = m.M
	A = cO
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto J
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	if A == 0 {
		h = c
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		j = c
		k = P
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		j = c
		k = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = c
	k = P
	goto c
ao:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto K
	}
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, au, cx)
	a = m.M
	if cy != 0 {
		goto ap
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	h = av
	goto a
aq:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
p:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[60])))
	ac = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if B == ab {
		goto ao
	}
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ar {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ar + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	i = B
	goto B
z:
	if l2 != 1 {
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aa = H
	goto p
A:
	Z = 0
	cm = m.G1
	cn = Fn3269(m, l3, l1+l2<<2, b+56, Z, b+52, l2, X, cm+22999, Z)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cn < Z {
		goto aq
	}
	if l2 != 0 {
		aa = l
		goto p
	}
	if l != 0 {
		aa = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 22999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 122704
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, G+122245, b+32)
	a = m.M
	goto b
U:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	goto A
K:
	ad = Fn3193(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	if ad != 0 {
		i = ad
		goto B
	}
	goto d
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
W:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ax {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
au:
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto L
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	u = J
	C = K
	aB = b + 56
	aC = 2
	goto X
Z:
	db = m.G4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	m.Env.PyErr_SetObject(m, dc, aO)
	a = m.M
	goto d
aa:
	aR = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, p, o, aN)
	a = m.M
	if aR == 0 {
		goto d
	}
	d = aR
	goto E
l:
	al = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		h = al
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		h = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = al
	goto a
ab:
	c9 = m.G4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetObject(m, da, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto l
ac:
	L = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, q, o, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aX = cF
	r = L
	goto ae
af:
	N = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
aw:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aZ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aZ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto M
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	v = ae
	D = N
	a2 = b + 56
	a3 = 1
	goto ag
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bc + 1
ay:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
az:
	cJ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	O = s
	e = ai
	f = cJ
	goto ak
an:
	c3 = m.G1
	c4 = m.Env.Py_EnterRecursiveCall(m, c3+12537)
	a = m.M
	if c4 != 0 {
		goto N
	}
	b2 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		A = b2
		goto I
	}
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 != 0 {
		goto N
	}
	c6 = m.G1
	c7 = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+50997)
	a = m.M
N:
	A = 0
	goto I
am:
	bt = m.G1
	Fn3186(m, bt+22947, 306, bt+2222)
	a = m.M
	Fn3294(m, E, b+72, b+76, b+68)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cP)+64))
	if bu != 0 {
		goto aA
	}
	cQ = m.Env.PyObject_Call(m, d, z, int32(0))
	a = m.M
	g = cQ
O:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto Q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if g == 0 {
		goto q
	}
	cX = m.G22
	if g == cX {
		goto R
	}
	cY = m.G21
	if g == cY {
		goto R
	}
	cZ = m.G5
	if g != cZ {
		goto aB
	}
R:
	c0 = m.G22
	aj = base.B2i32(g == c0)
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto S
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if aj < 0 {
		goto q
	}
	if aj != 0 {
		goto aD
	}
	c2 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3209(m, c2, w, x, y)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
q:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = O
	if R == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto s
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		h = c
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		h = c
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		h = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = c
	goto a
aD:
	if w == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	if x == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	if y == bO {
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto v
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = O
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	if S == bS {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto x
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		j = c
		k = bZ
		goto c
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	j = c
	k = b1
	goto c
aA:
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12537)
	a = m.M
	if cS != 0 {
		goto T
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, d, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		g = bv
		goto O
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		goto T
	}
	cU = m.G1
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+50997)
	a = m.M
T:
	g = 0
	goto O
aB:
	c1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aj = c1
	goto aC
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cf, b, az, G, aA, ac, aB, ad, aC, ae, aD, cg, ch, af, aE int32
	var ag, aF, ah, aG, H, ci, cj, ck, cl, cm, aH, aI, ai, aj, cn, ak int32
	var al, p, q, co, cp, cq, cr, aJ, c, k, f, g, cs, ct, cu, cv int32
	var aK, aL, aM, cw, cx, cy, cz, cA, I, cB, am, l, cC, aN, an, aO int32
	var ao, aP, cD, r, s, t, cE, cF, aQ, aR, aS, j, cG, aT, cH, cI int32
	var aU, cJ, cK, cL, cM, aV, aW, y, aX, aY, ap, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, cN, cO, aq, a7, a8, d, cP, cQ, a9, J, ba, cR, cS int32
	var cT, cU, K, bb, bc, bd, be, bf, bg, bh, ar, cV, cW, cX, bi, e int32
	var bj, cY, bk, cZ, bl, c0, c1, n, c2, L, c3, c4, c5, bm, h, bn int32
	var bo, c6, c7, bp, bq, i, br, c8, c9, bs, z, da, db, bt, bu, bv int32
	var bw, bx, u, by, bz, bA, bB, A, bC, dc, dd, B, bD, bE, bF, bG int32
	var bH, v, bI, bJ, N, O, bK, bL, bM, bN, bO, as, at, au, av, P int32
	var w, bP, bQ, de, df, dg, dh, di, dj, x, bR, C, D, Q, bS, bT int32
	var aw, bU, R, bV, bW, S, bX, bY, bZ, ax, T, U, b0, b1, o, V int32
	var b2, b3, W, b4, b5, X, b6, b7, E, Y, dk, dl, dm, Z, b8, b9 int32
	var aa, ca, cb, ab, cc, cd, ce, F int32
	var dn, do int64
	_, _ = ck, dm
	ay = 0
	cf = m.G0
	b = cf - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	if l3 == ay {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto u
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 59313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27185
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, H+122245, b)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		goto j
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto k
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ce = m.G1
	Fn3370(m, ce+59295, 1623, ce+3301)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y + 59313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y + 27185
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, Y+122245, b+32)
	a = m.M
	goto c
U:
	E = q + 2
	goto a
V:
	E = q + 3
	goto a
W:
	E = l2 + aj
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	cs = m.G22
	if f == cs {
		goto x
	}
	ct = m.G21
	if f == ct {
		goto x
	}
	cu = m.G5
	if f != cu {
		goto X
	}
x:
	cv = m.G22
	aM = base.B2i32(f == cv)
Y:
	if aM != 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	if -1 < cx {
		goto y
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[64])))
	cA = m.Env.PyObject_HasAttrWithError(m, c, cz)
	a = m.M
	switch cA + 1 {
	case 0:
		C = 0
		D = 1625
		goto g
	case 1:
		goto Z
	default:
	}
y:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(I)+92))
	am = cB
aa:
	l = *(*int32)(unsafe.Add(a, uint32(am)))
	if l == 0 {
		goto ab
	}
	cC = m.G5
	if l != cC {
		goto ac
	}
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aN != 0 {
		am = aN
		goto aa
	}
	an = 0
	r = an
	s = an
	t = an
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G29
	if cE != cF {
		goto ae
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		j = f
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
	j = f
z:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if aT == 0 {
		goto af
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+12537)
	a = m.M
	if cI != 0 {
		goto l
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aU != 0 {
		y = aU
		goto A
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		goto l
	}
	cK = m.G1
	cL = m.G16
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+50997)
	a = m.M
l:
	bh = j
ag:
	Fn3355(m, bh)
	a = m.M
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = Fn3369(m, I, cW)
	a = m.M
	if cX != 0 {
		goto ah
	}
	bR = 1627
ai:
	Fn3372(m, I, s, r, t)
	a = m.M
	C = ar
	D = bR
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	aw = C
	bU = D
aj:
	R = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if R == 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bX {
		goto o
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bY
	if bY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bZ = m.G1
	Fn3370(m, bZ+59295, bU, bZ+3301)
	a = m.M
	ax = 0
	if aw == ax {
		o = ax
		goto p
	}
	T = aw
	U = ax
ak:
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		o = U
		goto p
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		o = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto r
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		F = o
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		F = o
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		F = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = o
	goto e
B:
	aH = 3
	aI = l2 & aH
	if aI == aH {
		al = l2
		goto al
	}
	ai = b + 64 + l2<<2
	aj = 0
am:
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cn == 0 {
		goto W
	}
	ak = aj + 1
	if aI^ak != 3 {
		ai = ai + 4
		aj = ak
		goto am
	}
	al = l2 + ak
al:
	if uint32(l2) < 3 {
		goto f
	}
	p = b + 64 + al<<2
	q = al
an:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if co == 0 {
		E = q
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cp != 0 {
		goto ao
	}
	E = q + 1
	goto a
R:
	cl = m.G1
	cm = Fn3462(m, l3, aA, b+112, b+64, l2, G, cl+59313)
	a = m.M
	if cm < 0 {
		goto c
	}
	goto B
u:
	if l2 != 3 {
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	goto f
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cg = m.G1
	ch = Fn3462(m, l3, aA, b+112, b+64, l2, G, cg+59313)
	a = m.M
	if ch < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto B
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto v
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	goto w
ao:
	cq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cq == 0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cr == 0 {
		goto V
	}
	aJ = q + 4
	if aJ != 3 {
		p = p + 16
		q = aJ
		goto an
	}
	goto f
X:
	aK = 0
	aL = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aK <= aL {
		aM = aL
		goto Y
	}
	C = aK
	D = 1624
	goto g
b:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = m.G28
	if cP != cQ {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a9 <= J {
		goto C
	}
	if J <= a9>>1 {
		goto C
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J + 1
	cR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(cR+J<<2))) = d
h:
	bd = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		bg = bd
		goto ax
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = be + 1
	bg = bf
ax:
	T = d
	U = bg
	goto ak
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	a6 = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[65])))
	aq = m.Env.PyObject_VectorcallMethod(m, cO, b+112, int32(-2147483646), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if aq != 0 {
		goto az
	}
	aw = a6
	bU = 1632
	goto aj
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
aA:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aP + 1
aB:
	cD = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	r = l
	s = ao
	t = cD
	goto ad
ae:
	aR = 0
	aS = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if aS == aR {
		bh = aR
		goto ag
	}
	j = aS
	goto z
A:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	if s == ap {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if r == 0 {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if t == 0 {
		d = y
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		d = y
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a4
	if a4 != 0 {
		d = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = y
	goto b
af:
	aV = 0
	aW = m.Env.PyObject_Call(m, c, j, aV)
	a = m.M
	if aW == aV {
		goto l
	}
	y = aW
	goto A
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = aq
	goto b
av:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	K = m.Env.PyObject_VectorcallMethod(m, cU, b+112, int32(-2147483646), int32(0))
	a = m.M
	if K != 0 {
		goto aC
	}
	C = d
	D = 1633
	goto g
C:
	cS = m.Env.PyList_Append(m, k, d)
	a = m.M
	if 0 <= cS {
		goto h
	}
	C = d
	D = 1633
	goto g
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto h
ah:
	bi = m.G1
	Fn3370(m, bi+59295, 1627, bi+3301)
	a = m.M
	Fn3371(m, I, b+136, b+140, b+132)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bj + 1
aD:
	cY = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[67])))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bl == 0 {
		goto aE
	}
	c0 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	n = c0
aF:
	if n == 0 {
		bH = 1630
		goto F
	}
	c2 = m.G1
	L = m.Env.PyObject_Str(m, n)
	a = m.M
	if L == 0 {
		goto G
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[68])))
	c4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c5 = m.G26
	if c4 == c5 {
		h = L
		goto aG
	}
	bm = Fn3505(m, L, c3)
	a = m.M
	if bm == 0 {
		goto G
	}
	h = bm
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = m.G26
	if c6 != c7 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		i = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	i = e
I:
	br = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	z = 1629
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	db = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bu = 25
	bv = 31
	bw = 2
	bx = 7
	u = Fn3509(m, b+112, 4, da+db+21, bt<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(bt)>>(uint(bw)%32))&bx|(bs<<(uint(bu)%32)>>(uint(bv)%32)+int32(uint32(bs)>>(uint(bw)%32))&bx))
	a = m.M
	if u == 0 {
		bK = i
		bL = h
		bM = z
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	A = Fn3643(m, e)
	a = m.M
	if A != 0 {
		goto aI
	}
	bC = 0
	as = bC
	at = bC
	au = u
	av = 1630
M:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	Fn3355(m, as)
	a = m.M
	Fn3355(m, at)
	a = m.M
	Fn3355(m, au)
	a = m.M
	Fn3515(m, P, b+96, b+92, b+88)
	a = m.M
	Fn3371(m, P, b+108, b+104, b+100)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	de = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3372(m, P, de, df, dg)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	di = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3409(m, P, dh, di, dj)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	bR = av
	goto ai
aE:
	c1 = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	n = c1
	goto aF
O:
	as = bN
	at = bO
	au = 0
	av = 1630
	goto M
G:
	bN = n
	bO = 0
	goto O
J:
	as = bK
	at = bL
	au = 0
	av = bM
	goto M
i:
	bK = N
	bL = 0
	bM = O
	goto J
aJ:
	v = 0
	Fn3418(m, B, v, v, v)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bI {
		N = v
		O = z
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ
	if bJ != 0 {
		N = v
		O = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = v
	O = z
	goto i
F:
	N = 0
	O = bH
	goto i
aH:
	bq = m.Env.PyObject_Str(m, e)
	a = m.M
	if bq != 0 {
		i = bq
		goto I
	}
	bN = 0
	bO = h
	goto O
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	B = Fn3379(m, dd, b+80, -2147483646)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if B != 0 {
		goto aJ
	}
	bH = z
	goto F
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cL, c, aP, ar, as, aQ, cM, cN, aR, cO, aS, cP, aT, at, aU int32
	var cQ, aV, cR, aW, au, cS, G, cT, cU, cV, H, aX, aY, av, aZ, cW int32
	var I, cX, a0, cY, aw, i, g, J, a1, a2, cZ, ax, c0, t, a3, K int32
	var c1, c2, c3, L, a4, a5, N, a6, a7, a8, a9, c4, c5, c6, ba, O int32
	var ay, e, az, c7, aA, bb, c8, c9, da, db, bc, bd, be, bf, dc, aB int32
	var dd, u, bg, bh, de, df, dg, bi, v, bj, dh, aC, di, w, bk, bl int32
	var dj, dk, dl, bm, P, Q, dm, aD, bn, dn, do, j, k, bo, bp, bq int32
	var br, bs, dp, dq, dr, bt, ds, bu, bv, bw, bx, by, aE, bz, bA, aF int32
	var bB, bC, bD, bE, dt, l, q, bF, bG, bH, bI, bJ, du, b, d, dv int32
	var bK, bL, bM, dw, dx, dy, dz, dA, dB, dC, bN, dD, bO, dE, dF, x int32
	var bP, bQ, bR, dG, aG, dH, y, bS, bT, dI, dJ, dK, bU, f, bV, dL int32
	var aH, dM, z, bW, bX, dN, dO, dP, bY, h, dQ, dR, bZ, b0, b1, b2 int32
	var R, dS, dT, dU, b3, b4, b5, b6, dV, b7, dW, b8, dX, dY, A, b9 int32
	var ca, dZ, cb, d0, cc, d1, d2, B, cd, ce, d3, d4, aI, d5, d6, r int32
	var cf, cg, ch, aJ, d7, d8, d9, ci, ea, cj, eb, ec, C, ck, cl, S int32
	var cm, cn, co, cp, n, o, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var aK, aL, aM, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, D int32
	var af, ag, ah, ai, aj, ak, E, cA, aN, al, am, an, cB, cC, s, p int32
	var cD, cE, ao, cF, cG, ap, cH, cI, aq, cJ, cK, F int32
	var ed, ee int64
	_, _ = cV, c3
	aO = 0
	cL = m.G0
	c = cL - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aO
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 0
	aP = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ee
	if l3 == aO {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto k
	}
	if ar == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 47801
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K + 122704
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, K+122245, c)
	a = m.M
c:
	L = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if L == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if N == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	a8 = m.G1
	Fn4266(m, a8+47770, 786, a8+1361)
	a = m.M
	F = 0
d:
	m.G0 = c + 96
	return F
e:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto v
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if ao == 0 {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if ap == 0 {
		goto o
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto o
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cI
	if cI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aq == 0 {
		F = p
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		F = p
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		F = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	F = p
	goto d
w:
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		s = al
		p = am
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		s = al
		p = am
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	s = al
	p = am
	goto e
f:
	Fn4244(m, ag)
	a = m.M
	Fn4244(m, af)
	a = m.M
	Fn4244(m, aj)
	a = m.M
	Fn4244(m, ai)
	a = m.M
	Fn4244(m, ah)
	a = m.M
	cA = m.G1
	Fn4266(m, cA+47770, ak, cA+1361)
	a = m.M
	aN = 0
	if E == aN {
		s = D
		p = aN
		goto e
	}
	al = D
	am = aN
	an = E
	goto w
g:
	D = J
	af = Z
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	E = 0
	goto f
h:
	Z = U
	aa = 0
	ab = V
	ac = W
	ad = X
	ae = Y
	goto g
x:
	T = 0
	U = T
	V = T
	W = T
	X = T
	Y = 806
	goto h
p:
	ay = 0
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto X
	}
	az = 0
	Z = az
	aa = O
	ab = az
	ac = az
	ad = ay
	ae = 806
	goto g
Y:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto Z
	}
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a9, c5)
	a = m.M
	if c6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ba = Fn4269(m, ax)
	a = m.M
	if ba == 0 {
		goto x
	}
	O = ba
	goto p
q:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a1 + 1
aa:
	a2 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[73])))
	ax = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[74])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ax, c0)
	a = m.M
	if t == 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		O = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	O = t
	goto p
t:
	if l2 != 1 {
		goto W
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aZ + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = av
	cW = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(cW)))
	if I < 1073741824 {
		goto ac
	}
	cX = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cX
y:
	aw = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aw
	i = aw
	g = aw
	goto q
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if H == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aY
	if aY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto c
u:
	cM = m.G1
	cN = Fn4368(m, l3, l1+l2<<2, c+64, c+80, l2, ar, cM+47801)
	a = m.M
	if cN < 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aR != 0 {
		at = aR
		goto ad
	}
	cO = m.G22
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aS {
		goto ae
	}
	cP = m.G22
	*(*int32)(unsafe.Add(a, uint32(cP))) = aS + 1
ae:
	aT = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	at = aT
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aU != 0 {
		au = aU
		goto af
	}
	cQ = m.G22
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aV {
		goto ag
	}
	cR = m.G22
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV + 1
ag:
	aW = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aW
	au = aW
af:
	if l2 != 0 {
		i = at
		g = au
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cS != 0 {
		i = at
		g = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G + 47801
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G + 122704
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, G+122245, c+32)
	a = m.M
	goto k
V:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = as
	goto u
ac:
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a0))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a0
	if I == 1073741823 {
		goto y
	}
	cY = m.G22
	*(*int32)(unsafe.Add(a, uint32(cY))) = I + 2
	goto y
X:
	c7 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[75])))
	bb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bb + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aA
	c8 = m.G22
	if i == c8 {
		goto z
	}
	c9 = m.G21
	if i == c9 {
		goto z
	}
	da = m.G5
	if i != da {
		goto aj
	}
z:
	db = m.G22
	be = base.B2i32(i == db)
ak:
	if be == 0 {
		goto al
	}
	bf = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[73])))
	aB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[76])))
	dd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dc, aB, dd)
	a = m.M
	if u == 0 {
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		v = u
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	v = u
A:
	bj = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	aC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	di = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aC, di)
	a = m.M
	if w == 0 {
		goto an
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		P = w
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	P = w
B:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto ao
	}
	U = e
	V = 0
	W = P
	X = v
	Y = 807
	goto h
r:
	U = e
	V = 0
	W = aK
	X = aL
	Y = aM
	goto h
aj:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bc <= bd {
		be = bd
		goto ak
	}
	aK = bc
	aL = 0
	aM = 807
	goto r
C:
	cz = 0
	aK = cz
	aL = cz
	aM = 807
	goto r
D:
	aK = 0
	aL = v
	aM = 807
	goto r
s:
	k = m.Env.PyNumber_Add(m, e, j)
	a = m.M
	if k != 0 {
		goto ap
	}
	bo = 0
	Z = e
	aa = j
	ab = bo
	ac = bo
	ad = ay
	ae = 807
	goto g
al:
	dm = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[78])))
	bn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bn {
		j = aD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn + 1
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[78])))
	j = do
	goto s
am:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aq
	}
	de = m.G13
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_GivenExceptionMatches(m, bh, df)
	a = m.M
	if dg == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bi = Fn4269(m, aB)
	a = m.M
	if bi == 0 {
		goto C
	}
	v = bi
	goto A
an:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto ar
	}
	dj = m.G13
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bl, dk)
	a = m.M
	if dl == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bm = Fn4269(m, aC)
	a = m.M
	if bm == 0 {
		goto D
	}
	P = bm
	goto B
ao:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = v
	j = Q
	goto s
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	dp = m.G5
	dq = m.G21
	dr = m.G22
	bt = base.B2i32(g == dr) | (base.B2i32(g == dq) | base.B2i32(g == dp))
	if bt != 1 {
		goto as
	}
	ds = m.G22
	bx = base.B2i32(g == ds)
at:
	if bx == 0 {
		goto au
	}
	by = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	bz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bz {
		l = aE
		goto G
	}
	bC = by + 933984
	bD = bz
	bE = aE
av:
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	l = dt
G:
	q = m.Env.PyNumber_Add(m, k, l)
	a = m.M
	if q != 0 {
		goto aw
	}
	bF = 0
	Z = bF
	aa = l
	ab = k
	ac = bF
	ad = ay
	ae = 808
	goto g
as:
	bu = 0
	bv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bu <= bv {
		bx = bv
		goto at
	}
	bw = 0
	U = bw
	V = k
	W = bu
	X = bw
	Y = 808
	goto h
au:
	bA = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[78])))
	bB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bB {
		l = aF
		goto G
	}
	bC = bA + 933840
	bD = bB
	bE = aF
	goto av
aw:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	du = m.G22
	b = J
a:
	d = 0
	dv = m.Env.PyObject_IsInstance(m, b, q)
	a = m.M
	switch dv + 1 {
	case 0:
		D = b
		af = d
		ag = d
		ah = d
		ai = d
		aj = d
		ak = 811
		E = q
		goto f
	case 1:
		goto ax
	default:
	}
	if bt != 0 {
		bM = base.B2i32(g == du)
		goto J
	}
	bK = 0
	bL = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bK <= bL {
		bM = bL
		goto J
	}
	cq = bK
	cr = 0
	cs = 812
ay:
	ct = 0
	cu = ct
	cv = ct
	cw = cq
	cx = cr
	cy = cs
az:
	D = b
	af = cu
	ag = 0
	ah = cv
	ai = cw
	aj = cx
	ak = cy
	E = q
	goto f
b:
	cq = 0
	cr = n
	cs = o
	goto ay
K:
	n = d
	o = 814
	goto b
L:
	cp = 0
	cu = cn
	cv = cp
	cw = cp
	cx = d
	cy = co
	goto az
M:
	cn = f
	co = 814
	goto L
ax:
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 1
aA:
	al = b
	am = b
	an = q
	goto w
J:
	if bM == 0 {
		goto N
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[80])))
	dy = m.Env.PyObject_IsInstance(m, b, dx)
	a = m.M
	if dy != 0 {
		goto aB
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[81])))
	dB = m.Env.PyObject_IsInstance(m, b, dA)
	a = m.M
	if dB == 0 {
		goto N
	}
aB:
	dC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[82])))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bO == 0 {
		goto aC
	}
	dE = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, b, bN)
	a = m.M
	x = dE
aD:
	if x != 0 {
		goto aE
	}
	n = d
	o = 813
	goto b
i:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b = S
	goto a
N:
	bR = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[73])))
	aG = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[76])))
	dH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aG, dH)
	a = m.M
	if y == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bS {
		f = y
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bS + 1
	f = y
O:
	bV = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[77])))
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aH, dM)
	a = m.M
	if z == 0 {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		h = z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
	h = z
P:
	dQ = m.Env.PyObject_IsInstance(m, b, f)
	a = m.M
	if dQ != 0 {
		goto aH
	}
	dR = m.Env.PyObject_IsInstance(m, b, h)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		goto Q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if dR != 0 {
		goto j
	}
	R = 0
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[75])))
	dU = m.Env.PyObject_IsInstance(m, b, dT)
	a = m.M
	switch dU + 1 {
	case 0:
		D = b
		af = R
		ag = R
		ah = R
		ai = R
		aj = d
		ak = 816
		E = q
		goto f
	case 1:
		goto aI
	default:
	}
	dZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[83])))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if cc == 0 {
		goto aJ
	}
	d1 = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, b, cb)
	a = m.M
	B = d1
aK:
	if B != 0 {
		goto aL
	}
	n = d
	o = 817
	goto b
aC:
	dF = m.Env.PyObject_GetAttr(m, b, bN)
	a = m.M
	x = dF
	goto aD
aE:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bP {
		b = x
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	if bQ != 0 {
		b = x
		goto a
	}
	S = x
	goto i
aF:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aM
	}
	dI = m.G13
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bT, dJ)
	a = m.M
	if dK == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bU = Fn4269(m, aG)
	a = m.M
	if bU == 0 {
		goto K
	}
	f = bU
	goto O
aG:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aN
	}
	dN = m.G13
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bX, dO)
	a = m.M
	if dP == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bY = Fn4269(m, aH)
	a = m.M
	if bY == 0 {
		goto M
	}
	h = bY
	goto P
aI:
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[84])))
	if d4 == 0 {
		goto S
	}
	aI = 820
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[74])))
	r = Fn4257(m, d6)
	a = m.M
	if r == 0 {
		n = d
		o = aI
		goto b
	}
	cf = m.Env.PyObject_IsInstance(m, b, r)
	a = m.M
	if cf == -1 {
		cn = r
		co = aI
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	if cf != 0 {
		goto S
	}
	aJ = 0
	d7 = m.G55
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	Fn4301(m, d8, aJ, aJ)
	a = m.M
	n = aJ
	o = aI
	goto b
j:
	dV = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[85])))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if b8 == 0 {
		goto aO
	}
	dX = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, b, b7)
	a = m.M
	A = dX
aP:
	if A != 0 {
		goto aQ
	}
	n = d
	o = 815
	goto b
aH:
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
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto j
aO:
	dY = m.Env.PyObject_GetAttr(m, b, b7)
	a = m.M
	A = dY
	goto aP
aQ:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b9 {
		b = A
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		b = A
		goto a
	}
	S = A
	goto i
aJ:
	d2 = m.Env.PyObject_GetAttr(m, b, cb)
	a = m.M
	B = d2
	goto aK
aL:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cd {
		b = B
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	if ce != 0 {
		b = B
		goto a
	}
	S = B
	goto i
S:
	d9 = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[85])))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cj == 0 {
		goto aR
	}
	eb = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, b, ci)
	a = m.M
	C = eb
aS:
	if C != 0 {
		goto aT
	}
	n = d
	o = 821
	goto b
aR:
	ec = m.Env.PyObject_GetAttr(m, b, ci)
	a = m.M
	C = ec
	goto aS
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ck {
		b = C
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	if cl != 0 {
		b = C
		goto a
	}
	S = C
	goto i
}
func Fn4494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b7, b, am, b8, I, an, V, ao, W, ap, b9, ca, X, aq, Y, ar int32
	var J, cb, cc, cd, ce, cf, as, Z, aa, at, cg, au, av, ab, u, v int32
	var ch, ci, cj, ck, aw, l, ax, c, cl, cm, cn, ay, co, az, cp, cq int32
	var g, aA, cr, cs, ct, cu, aB, aC, aD, aE, cv, cw, aF, cx, cy, q int32
	var aG, aH, aI, aJ, cz, aK, cA, aL, cB, cC, h, aM, cD, cE, cF, cG int32
	var aN, aO, aP, aQ, cH, aR, cI, aS, cJ, cK, i, cL, cM, cN, cO, aT int32
	var aU, aV, aW, aX, cP, ac, cQ, C, aY, aZ, cR, cS, cT, a0, n, cU int32
	var a1, cV, a2, cW, cX, r, K, a3, cY, cZ, ad, ae, a4, a5, a6, a7 int32
	var w, a8, D, a9, L, ba, bb, bc, bd, be, bf, d, c0, bg, c1, bh int32
	var c2, c3, j, bi, c4, c5, c6, c7, bj, af, bk, bl, bm, bn, c8, bo int32
	var c9, bp, da, db, k, dc, dd, de, df, bq, br, bs, bt, bu, dg, ag int32
	var dh, E, bv, bw, di, dj, dk, bx, o, dl, by, dm, bz, dn, do, s int32
	var N, bA, dp, dq, ah, ai, bB, bC, bD, bE, F, bF, x, bG, O, bH int32
	var bI, bJ, bK, bL, bM, p, dr, bN, ds, bO, dt, du, dv, dw, bP, bQ int32
	var bR, aj, bS, y, bT, z, A, B, bU, bV, e, f, bW, dx, ak, P int32
	var al, bX, t, Q, bY, bZ, R, b0, b1, G, S, dy, dz, dA, T, b2 int32
	var b3, U, b4, b5, b6, H int32
	var dB int64
	_, _ = cd, dA
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	am = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	dB = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto q
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 4433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27185
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, J+122245, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	b6 = m.G1
	Fn4444(m, b6+4365, 144, b6+2932)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 4433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27185
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, S+122245, b+32)
	a = m.M
	goto d
T:
	G = u + 2
	goto c
U:
	G = u + 3
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
V:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[88])))
	if cm == 0 {
		goto s
	}
	cn = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[89])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if az == 0 {
		goto W
	}
	cp = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	g = cp
X:
	aA = 167
	if g == 0 {
		e = l
		f = aA
		goto a
	}
	cr = m.G22
	if g == cr {
		goto t
	}
	cs = m.G21
	if g == cs {
		goto t
	}
	ct = m.G5
	if g != ct {
		goto Y
	}
t:
	cu = m.G22
	aC = base.B2i32(g == cu)
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if aC == 0 {
		goto s
	}
	cv = m.G55
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	Fn4495(m, cw)
	a = m.M
	e = l
	f = aA
a:
	bW = m.G1
	Fn4444(m, bW+4365, f, bW+2932)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = dx
	P = 0
	al = e
aa:
	if 1073741823 < ak {
		t = P
		goto l
	}
	bX = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bX
	if bX != 0 {
		t = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	t = P
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		H = t
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		H = t
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		H = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = t
	goto f
v:
	as = (2 - l2) & 3
	if as == 0 {
		ab = l2
		goto ab
	}
	Z = l2
	aa = b + 72 + l2<<2
	at = as
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cg == 0 {
		G = Z
		goto c
	}
	au = Z + 1
	av = at + -1
	if av != 0 {
		Z = au
		aa = aa + 4
		at = av
		goto ac
	}
	ab = au
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	u = ab
	v = b + 72 + ab<<2
ad:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if ch == 0 {
		G = u
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ci != 0 {
		goto ae
	}
	G = u + 1
	goto c
Q:
	ce = m.G1
	cf = Fn4485(m, l3, an, b+56, b+72, l2, I, ce+4433)
	a = m.M
	if cf < 0 {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto S
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto g
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	b9 = m.G1
	ca = Fn4485(m, l3, an, b+56, b+72, l2, I, b9+4433)
	a = m.M
	if ca < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	goto r
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cj == 0 {
		goto T
	}
	ck = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if ck == 0 {
		goto U
	}
	aw = u + 4
	if aw != 2 {
		u = aw
		v = v + 16
		goto ad
	}
	goto g
h:
	bU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bU {
		e = A
		f = B
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bV
	if bV != 0 {
		e = A
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	f = B
	goto a
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, cy, b+56, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if q != 0 {
		goto ak
	}
	e = l
	f = 168
	goto a
W:
	cq = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	g = cq
	goto X
Y:
	aB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto Z
	}
	z = g
	A = l
	B = 167
	goto h
ak:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[91])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aL == 0 {
		goto al
	}
	cB = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	h = cB
am:
	aM = 169
	if h == 0 {
		y = aM
		goto b
	}
	cD = m.G22
	if h == cD {
		goto y
	}
	cE = m.G21
	if h == cE {
		goto y
	}
	cF = m.G5
	if h != cF {
		goto an
	}
y:
	cG = m.G22
	aO = base.B2i32(h == cG)
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if aO != 0 {
		goto ap
	}
	d = q
i:
	c0 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bh == 0 {
		goto aq
	}
	c2 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, bg)
	a = m.M
	j = c2
ar:
	bi = 171
	if j == 0 {
		e = d
		f = bi
		goto a
	}
	c4 = m.G22
	if j == c4 {
		goto A
	}
	c5 = m.G21
	if j == c5 {
		goto A
	}
	c6 = m.G5
	if j != c6 {
		goto as
	}
A:
	c7 = m.G22
	bl = base.B2i32(j == c7)
at:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if bl != 0 {
		goto au
	}
	p = d
j:
	dr = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[89])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bO == 0 {
		goto av
	}
	dt = m.G22
	du = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, dt)
	a = m.M
	bP = du
aw:
	if 0 <= bP {
		goto ax
	}
	e = p
	f = 173
	goto a
al:
	cC = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	h = cC
	goto am
C:
	z = bT
	A = q
	B = 169
	goto h
b:
	e = q
	f = y
	goto a
an:
	aN = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aN < 0 {
		bT = h
		goto C
	}
	aO = aN
	goto ao
n:
	y = 170
	goto b
ay:
	af = 170
	if 1073741823 < K {
		y = af
		goto b
	}
	bk = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		y = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	y = af
	goto b
ap:
	cH = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[93])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aS == 0 {
		goto az
	}
	cJ = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	i = cJ
aA:
	if i == 0 {
		y = aM
		goto b
	}
	cL = m.G22
	if i == cL {
		goto D
	}
	cM = m.G21
	if i == cM {
		goto D
	}
	cN = m.G5
	if i != cN {
		goto aB
	}
D:
	cO = m.G22
	aU = base.B2i32(i == cO)
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if aU == 0 {
		goto aD
	}
	d = q
	goto i
az:
	cK = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	i = cK
	goto aA
aB:
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aT < 0 {
		bT = i
		goto C
	}
	aU = aT
	goto aC
aD:
	aX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[94])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[95])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ac, cQ)
	a = m.M
	if C == 0 {
		goto aE
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		n = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aY + 1
	n = C
F:
	cU = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[96])))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a2 == 0 {
		goto aF
	}
	cW = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, n, a1)
	a = m.M
	r = cW
aG:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto ay
	}
	if 1073741823 < K {
		goto G
	}
	a3 = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	cY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = m.G27
	if cY == cZ {
		goto aH
	}
	w = 0
	a8 = b + 60
	D = r
	a9 = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	L = Fn4447(m, D, a8, a9)
	a = m.M
	if w == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if L == 0 {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		d = L
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		d = L
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = L
	goto i
aE:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto aJ
	}
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aZ, cS)
	a = m.M
	if cT == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	a0 = Fn4446(m, ac)
	a = m.M
	if a0 == 0 {
		goto n
	}
	n = a0
	goto F
aF:
	cX = m.Env.PyObject_GetAttr(m, n, a1)
	a = m.M
	r = cX
	goto aG
aH:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	w = ae
	a8 = b + 56
	D = ad
	a9 = 2
	goto aI
aq:
	c3 = m.Env.PyObject_GetAttr(m, c, bg)
	a = m.M
	j = c3
	goto ar
as:
	bj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bj {
		bl = bj
		goto at
	}
	z = j
	A = d
	B = 171
	goto h
aM:
	aj = 172
	if 1073741823 < N {
		e = d
		f = aj
		goto a
	}
	bS = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		e = d
		f = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = d
	f = aj
	goto a
au:
	c8 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[97])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bp == 0 {
		goto aN
	}
	da = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	k = da
aO:
	if k == 0 {
		e = d
		f = bi
		goto a
	}
	dc = m.G22
	if k == dc {
		goto J
	}
	dd = m.G21
	if k == dd {
		goto J
	}
	de = m.G5
	if k != de {
		goto aP
	}
J:
	df = m.G22
	br = base.B2i32(k == df)
aQ:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	if br == 0 {
		goto aR
	}
	p = d
	goto j
aN:
	db = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	k = db
	goto aO
aP:
	bq = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aQ
	}
	z = k
	A = d
	B = 171
	goto h
aR:
	bu = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	ag = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[95])))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ag, dh)
	a = m.M
	if E == 0 {
		goto aS
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		o = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bv + 1
	o = E
L:
	dl = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[98])))
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bz == 0 {
		goto aT
	}
	dn = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, o, by)
	a = m.M
	s = dn
aU:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if s == 0 {
		goto aM
	}
	if 1073741823 < N {
		goto M
	}
	bA = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	dp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = m.G27
	if dp == dq {
		goto aV
	}
	F = s
	bF = b + 60
	x = 0
	bG = -2147483647
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	O = Fn4447(m, F, bF, bG)
	a = m.M
	if x == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if O != 0 {
		goto aX
	}
	e = d
	f = 172
	goto a
aS:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto O
	}
	di = m.G13
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bw, dj)
	a = m.M
	if dk != 0 {
		goto aY
	}
	e = d
	f = 172
	goto a
O:
	bx = Fn4446(m, ag)
	a = m.M
	if bx != 0 {
		o = bx
		goto L
	}
	e = d
	f = 172
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aT:
	do = m.Env.PyObject_GetAttr(m, o, by)
	a = m.M
	s = do
	goto aU
aV:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB + 1
aZ:
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bC + 1
a0:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	F = ah
	bF = b + 56
	x = ai
	bG = 2
	goto aW
aX:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		p = O
		goto j
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		p = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = O
	goto j
av:
	dv = m.G22
	dw = m.Env.PyObject_SetAttr(m, c, bN, dv)
	a = m.M
	bP = dw
	goto aw
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		t = p
		goto l
	}
	bR = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	ak = bR
	P = p
	al = p
	goto aa
}
func Fn6564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, b, aw, co, ax, X, Y, ay, Z, az, cp, cq, aA, L, aB, aa int32
	var cr, N, cs, ct, cu, O, aC, aD, P, aE, ab, ac, aF, Q, aG, c int32
	var R, aH, aI, cv, ad, cw, v, aJ, n, cx, aK, aL, aM, cy, cz, cA int32
	var S, aN, aO, aP, aQ, cB, cC, cD, aR, g, cE, cF, ae, af, aS, aT int32
	var aU, aV, aW, o, w, aX, aY, x, aZ, a0, a1, a2, a3, cG, ag, cH int32
	var y, a4, a5, cI, cJ, cK, a6, a7, h, cL, cM, ah, ai, a8, a9, ba int32
	var bb, bc, z, p, bd, f, be, bf, bg, bh, T, cN, cO, cP, cQ, bi int32
	var bj, bk, bl, cR, bm, cS, aj, cT, A, bn, bo, cU, cV, cW, bp, cX int32
	var ak, cY, B, bq, br, bs, cZ, c0, c1, al, c2, am, C, bt, bu, c3 int32
	var an, c4, D, bv, bw, c5, c6, c7, bx, by, bz, i, c8, c9, ao, ap int32
	var bA, bB, bC, bD, q, E, bE, bF, bG, bH, bI, bJ, bK, da, bL, bM int32
	var aq, U, bN, r, bO, db, ar, dc, F, bP, bQ, dd, de, df, bR, j int32
	var dg, dh, as, at, bS, bT, bU, bV, s, bW, G, bX, bY, bZ, b0, b1 int32
	var b2, k, di, dj, au, av, b3, b4, b5, b6, H, b7, t, b8, b9, ca int32
	var cb, cc, cd, d, e, ce, I, J, cf, cg, l, u, ch, ci, V, cj int32
	var ck, W, cl, cm, K int32
	var dk int64
	_, _, _ = cu, cx, cA
	cn = m.G0
	b = cn - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	dk = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto g
	}
	if X == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 56916
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	aK = n + 6388
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 1 {
		goto aa
	}
	aL = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if l2 < 1 {
		goto ac
	}
	aM = n + 27185
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, n+122245, b)
	a = m.M
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aP = m.G1
	Fn6502(m, aP+56886, 72, aP+1981)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
d:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		K = l
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		K = l
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cm
	if cm != 0 {
		K = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	K = l
	goto c
j:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		l = I
		u = J
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		l = I
		u = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = I
	u = J
	goto d
a:
	ce = m.G1
	Fn6502(m, ce+56886, d, ce+1981)
	a = m.M
	I = 0
	J = e
	goto j
k:
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cM = m.G27
	if cL == cM {
		goto ae
	}
	bc = b + 68
	z = h
	p = 0
	bd = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	f = Fn6499(m, z, bc, bd)
	a = m.M
	if p == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	T = 76
	if f == 0 {
		d = T
		e = c
		goto a
	}
	cN = m.G22
	if f == cN {
		goto B
	}
	cO = m.G21
	if f == cO {
		goto B
	}
	cP = m.G5
	if f != cP {
		goto ag
	}
B:
	cQ = m.G22
	bj = base.B2i32(f == cQ)
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[101])))
	if bj == 0 {
		goto ai
	}
	cS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[103])))
	cT = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bm, aj, cT)
	a = m.M
	if A == 0 {
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		k = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bn + 1
	k = A
D:
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dj = m.G27
	if di == dj {
		goto ak
	}
	H = k
	b7 = b + 68
	t = 0
	b8 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b9 = Fn6499(m, H, b7, b8)
	a = m.M
	if t == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if b9 != 0 {
		I = b9
		J = c
		goto j
	}
	d = 77
	e = c
	goto a
n:
	a7 = m.G1
	Fn6502(m, a7+56886, 74, a7+1981)
	a = m.M
	l = 0
	u = c
	goto d
o:
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cF = m.G27
	if cE == cF {
		goto am
	}
	aW = b + 68
	o = 0
	w = g
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = Fn6499(m, w, aW, aX)
	a = m.M
	if o == aY {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto F
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		goto n
	}
	a3 = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[101])))
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cG, ag, cH)
	a = m.M
	if y == 0 {
		goto ao
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		h = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a4 + 1
	h = y
	goto k
ap:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aQ, cC)
	a = m.M
	if cD == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aR = Fn6504(m, ad)
	a = m.M
	if aR == 0 {
		goto n
	}
	g = aR
	goto o
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
ar:
	aI = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[101])))
	ad = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[102])))
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cv, ad, cw)
	a = m.M
	if v == 0 {
		goto ap
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	g = v
	goto o
w:
	switch l2 + -1 {
	case 0:
		ab = 0
		goto G
	case 1:
		goto as
	default:
		goto X
	}
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	goto b
x:
	cp = m.G1
	cq = Fn6548(m, l3, l1+l2<<2, b+64, b+56, l2, X, cp+56916)
	a = m.M
	if cq < 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA != 0 {
		aa = aA
		goto at
	}
	L = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aa = L
at:
	if l2 != 0 {
		c = aa
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cr != 0 {
		c = aa
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 122704
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, N+122245, b+32)
	a = m.M
	goto g
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto x
W:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	goto y
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ab != 0 {
		c = ab
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aG {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	c = Q
	goto e
as:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aE + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	ab = P
	goto G
Y:
	aK = n + 6849
	goto Z
aa:
	aL = 1
	goto ab
ac:
	aM = n + 122704
	goto ad
am:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
aB:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	aW = b + 64
	o = af
	w = ae
	aX = 1
	goto an
ao:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto I
	}
	cI = m.G13
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, a5, cJ)
	a = m.M
	if cK != 0 {
		goto aC
	}
	d = 76
	e = c
	goto a
I:
	a6 = Fn6504(m, ag)
	a = m.M
	if a6 != 0 {
		h = a6
		goto k
	}
	d = 76
	e = c
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
aD:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
aE:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto J
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bc = b + 64
	z = ah
	p = ai
	bd = 3
	goto af
f:
	bO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[101])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105])))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, db, ar, dc)
	a = m.M
	if F == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bP {
		j = F
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bP + 1
	j = F
K:
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dh = m.G27
	if dg == dh {
		goto aG
	}
	s = 0
	bW = b + 68
	G = j
	bX = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bY = Fn6499(m, G, bW, bX)
	a = m.M
	if s == 0 {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if bY == 0 {
		goto r
	}
	I = bY
	J = r
	goto j
M:
	if 1073741823 < aq {
		r = U
		goto f
	}
	bN = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		r = U
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = U
	goto f
s:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto aI
	}
	r = c
	goto f
t:
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = m.G27
	if c8 == c9 {
		goto aJ
	}
	q = 0
	E = i
	bE = b + 68
	bF = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bG = Fn6499(m, E, bE, bF)
	a = m.M
	if q == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto u
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	if bG != 0 {
		goto aL
	}
	d = 79
	e = c
	goto a
aM:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		d = T
		e = c
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		d = T
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = T
	e = c
	goto a
ag:
	bi = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bi < 0 {
		goto aM
	}
	bj = bi
	goto ah
ai:
	cX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[106])))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, bm, ak, cY)
	a = m.M
	if B == 0 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq < 1073741824 {
		goto aO
	}
	if c == B {
		goto v
	}
	goto s
aj:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto O
	}
	cU = m.G13
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bo, cV)
	a = m.M
	if cW != 0 {
		goto aP
	}
	d = 77
	e = c
	goto a
O:
	bp = Fn6504(m, aj)
	a = m.M
	if bp != 0 {
		k = bp
		goto D
	}
	d = 77
	e = c
	goto a
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
v:
	bu = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[107])))
	c4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, c3, an, c4)
	a = m.M
	if D == 0 {
		goto aQ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		i = D
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
	i = D
	goto t
P:
	if 1073741823 < am {
		goto Q
	}
	bt = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	if c != C {
		goto s
	}
	goto v
aN:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto R
	}
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bs, c0)
	a = m.M
	if c1 != 0 {
		goto aR
	}
	d = 79
	e = c
	goto a
aO:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	am = br
	C = B
	goto P
R:
	al = Fn6504(m, ak)
	a = m.M
	if al != 0 {
		goto aS
	}
	d = 79
	e = c
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aS:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	am = c2
	C = al
	goto P
Q:
	if c != C {
		goto s
	}
	goto v
aQ:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto S
	}
	c5 = m.G13
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bw, c6)
	a = m.M
	if c7 != 0 {
		goto aT
	}
	d = 79
	e = c
	goto a
S:
	bx = Fn6504(m, an)
	a = m.M
	if bx != 0 {
		i = bx
		goto t
	}
	d = 79
	e = c
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bA + 1
aU:
	bB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB + 1
aV:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	q = ap
	E = ao
	bE = b + 64
	bF = 2
	goto aK
aL:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = da
	U = bG
	goto M
aI:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	aq = bM
	U = c
	goto M
r:
	d = 80
	e = r
	goto a
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto aW
	}
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, bQ, de)
	a = m.M
	if df == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	bR = Fn6504(m, ar)
	a = m.M
	if bR == 0 {
		goto r
	}
	j = bR
	goto K
aG:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bS + 1
aX:
	bT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	s = at
	bW = b + 64
	G = as
	bX = 3
	goto aH
ak:
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b3 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b3 + 1
aZ:
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	H = au
	b7 = b + 64
	t = av
	b8 = 2
	goto al
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cl, b, at, H, au, V, av, W, aw, X, ax, cm, cn, Y, ay int32
	var Z, az, aa, aA, I, co, cp, cq, cr, cs, aB, aC, ab, ac, ct, ad int32
	var ae, l, n, cu, cv, cw, cx, aD, aE, cy, c, o, cz, af, cA, u int32
	var aF, aG, cB, cC, cD, aH, g, cE, aI, cF, aJ, cG, cH, k, aK, aL int32
	var aM, J, aN, cI, aO, cJ, aP, cK, cL, p, aQ, cM, ag, cN, v, aR int32
	var aS, cO, cP, cQ, aT, h, cR, aU, cS, aV, cT, cU, d, aW, aX, aY int32
	var cV, cW, ah, ai, aZ, a0, a1, a2, w, q, a3, a4, x, a5, a6, a7 int32
	var a8, cX, cY, aj, ak, a9, ba, bb, bc, y, r, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, cZ, al, c0, z, bn, bo, c1, c2, c3, bp, bq int32
	var br, bs, bt, i, c4, bu, c5, bv, c6, c7, f, bw, bx, by, c8, c9 int32
	var am, an, bz, bA, bB, bC, A, s, bD, bE, B, bF, bG, bH, bI, da int32
	var db, ao, ap, bJ, bK, bL, bM, C, t, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, K, aq, bY, bZ, b0, ar, D, E, b1, b2, L, N int32
	var b3, b4, b5, b6, e, b7, j, O, b8, b9, P, ca, cb, Q, cc, cd int32
	var F, R, dc, dd, de, S, ce, cf, T, cg, ch, U, ci, cj, ck, G int32
	var df, dg int64
	_, _ = cq, de
	as = 0
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	at = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == as {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 36606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27185
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+122245, b)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	ck = m.G1
	Fn6726(m, ck+36575, 425, ck+1482)
	a = m.M
	G = 0
g:
	m.G0 = b + 96
	return G
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 36606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27185
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, R+122245, b+32)
	a = m.M
	goto e
T:
	F = n + 2
	goto c
U:
	F = n + 3
	goto c
V:
	F = l2 + ac
	goto c
h:
	aE = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[110])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[111])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if u == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	g = u
v:
	cE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112])))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aJ == 0 {
		goto X
	}
	cG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	k = cG
Y:
	if k != 0 {
		goto Z
	}
	L = g
	N = 428
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		e = N
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		e = N
		goto a
	}
	b5 = L
	b6 = N
ab:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b6
a:
	b7 = m.G1
	Fn6726(m, b7+36575, e, b7+1482)
	a = m.M
	j = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		G = j
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		G = j
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		G = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = j
	goto g
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto ac
	}
	ab = b + 80 + l2<<2
	ac = 0
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ct == 0 {
		goto V
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ad
	}
	ae = l2 + ad
ac:
	if uint32(l2) < 3 {
		goto h
	}
	l = b + 80 + ae<<2
	n = ae
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu == 0 {
		F = n
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cv != 0 {
		goto af
	}
	F = n + 1
	goto c
Q:
	cr = m.G1
	cs = Fn6817(m, l3, au, b+64, b+80, l2, H, cr+36606)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto w
s:
	if l2 != 3 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto h
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cm = m.G1
	cn = Fn6817(m, l3, au, b+64, b+80, l2, H, cm+36606)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto w
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto t
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto u
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cw == 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cx == 0 {
		goto U
	}
	aD = n + 4
	if aD != 3 {
		l = l + 16
		n = aD
		goto ae
	}
	goto h
W:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cB = m.G13
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aG, cC)
	a = m.M
	if cD != 0 {
		goto am
	}
	e = 428
	goto a
x:
	aH = Fn6733(m, af)
	a = m.M
	if aH != 0 {
		g = aH
		goto v
	}
	e = 428
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
X:
	cH = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	k = cH
	goto Y
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aM = m.Env.PyObject_IsInstance(m, o, k)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM == -1 {
		goto an
	}
	if 1073741823 < J {
		goto z
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aM == 0 {
		goto ao
	}
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[113])))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto ap
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	p = cK
aq:
	if p != 0 {
		goto ar
	}
	e = 429
	goto a
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		j = D
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		j = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = D
	goto d
A:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	b0 = m.G1
	Fn6726(m, b0+36575, bX, b0+1482)
	a = m.M
	ar = 0
	if aq == ar {
		j = ar
		goto d
	}
	D = ar
	E = aq
	goto m
b:
	bW = m.G1
	Fn6726(m, bW+36575, 430, bW+1482)
	a = m.M
	D = 0
	E = p
	goto m
n:
	c4 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bv == 0 {
		goto as
	}
	c6 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = c6
at:
	if f != 0 {
		goto au
	}
	bX = 432
	K = i
	aq = 0
	goto A
av:
	bs = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	bt = 428
	if bs != 0 {
		e = bt
		goto a
	}
	b5 = k
	b6 = bt
	goto ab
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
an:
	if J <= 1073741823 {
		goto av
	}
	e = 428
	goto a
ao:
	bm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[111])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, al, c0)
	a = m.M
	if z == 0 {
		goto ax
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		i = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bn + 1
	i = z
	goto n
ap:
	cL = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	p = cL
	goto aq
ar:
	aQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[110])))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[111])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ag, cN)
	a = m.M
	if v == 0 {
		goto ay
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		h = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
	h = v
C:
	cR = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aV == 0 {
		goto az
	}
	cT = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	d = cT
aA:
	if d != 0 {
		goto aB
	}
	bX = 430
	K = h
	aq = p
	goto A
ay:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aC
	}
	cO = m.G13
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aS, cP)
	a = m.M
	if cQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	aT = Fn6733(m, ag)
	a = m.M
	if aT == 0 {
		goto b
	}
	h = aT
	goto C
az:
	cU = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	d = cU
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G27
	if cV == cW {
		goto aE
	}
	w = c
	q = 0
	a3 = b + 68
	a4 = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn6723(m, w, a3, a4)
	a = m.M
	if q == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		goto aw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G27
	if cX == cY {
		goto aG
	}
	y = d
	r = 0
	bd = b + 68
	be = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bf = Fn6723(m, y, bd, be)
	a = m.M
	if r == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if bf != 0 {
		D = bf
		E = p
		goto m
	}
	goto b
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
aI:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	w = ah
	q = ai
	a3 = b + 64
	a4 = 2
	goto aF
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	y = aj
	r = ak
	bd = b + 64
	be = 3
	goto aH
ax:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto J
	}
	c1 = m.G13
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bo, c2)
	a = m.M
	if c3 != 0 {
		goto aM
	}
	e = 432
	goto a
J:
	bp = Fn6733(m, al)
	a = m.M
	if bp != 0 {
		i = bp
		goto n
	}
	e = 432
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = c7
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G27
	if c8 == c9 {
		goto aO
	}
	A = c
	s = 0
	bD = b + 68
	bE = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	B = Fn6723(m, A, bD, bE)
	a = m.M
	if s == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto aQ
	}
	L = f
	N = 432
	goto aa
aO:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	A = am
	s = an
	bD = b + 64
	bE = 2
	goto aP
aQ:
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = m.G27
	if da == db {
		goto aT
	}
	C = f
	t = 0
	bN = b + 68
	bO = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bP = Fn6723(m, C, bN, bO)
	a = m.M
	if t == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if bP != 0 {
		j = bP
		goto d
	}
	e = 432
	goto a
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bK + 1
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	C = ao
	t = ap
	bN = b + 64
	bO = 3
	goto aU
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, Y, aJ, an, aK, ao, aL, cE, cF, ap, aM, aq, aN int32
	var Z, cG, cH, cI, cJ, cK, aO, ar, as, aP, cL, aQ, aR, at, y, z int32
	var cM, cN, cO, cP, aS, cQ, g, d, aT, aU, aV, cR, cS, cT, aa, aW int32
	var cU, aX, cV, aY, cW, cX, i, aZ, a0, au, cY, a1, cZ, a2, c0, c1 int32
	var A, a3, a4, a5, c2, c3, ab, a6, a7, a8, a9, ba, bb, p, bc, bd int32
	var be, c4, bf, j, k, c5, av, bg, c6, f, aw, bh, c7, c, bi, bj int32
	var bk, bl, bm, c8, ac, c9, B, bn, bo, da, db, dc, dd, de, df, bp int32
	var ax, dg, dh, di, dj, dk, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var l, dl, bA, dm, bB, dn, do, s, bC, bD, bE, e, bF, bG, bH, bI int32
	var dp, ad, dq, C, bJ, bK, dr, ds, dt, du, dv, dw, bL, dx, dy, dz int32
	var dA, dB, n, dC, bM, dD, bN, dE, dF, t, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, dG, b0, b1, b2, b3, dH, b4, b5, dI, dJ int32
	var dK, b6, ay, az, b7, D, E, F, G, b8, q, H, I, J, r, K int32
	var b9, ca, cb, cc, cd, ce, aA, aB, aC, L, aD, ae, aE, cf, cg, N int32
	var O, P, Q, R, S, T, ch, ci, u, v, w, af, U, x, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, aF, dL, aG, ag, aH, ah, cs, h, o int32
	var ai, ct, cu, aj, cv, cw, V, ak, dM, dN, dO, al, cx, cy, am, cz int32
	var cA, cB, W, X int32
	var dP int64
	_, _, _, _, _, _ = cI, df, dk, dw, dB, dO
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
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
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 74342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 27185
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+122245, b+32)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cB = m.G1
	Fn8000(m, cB+74302, 663, cB+3548)
	a = m.M
	W = b
	X = 0
f:
	m.G0 = W + 128
	return X
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 74342
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 27185
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ak+122245, b+64)
	a = m.M
	goto d
Y:
	V = y + 2
	goto b
Z:
	V = y + 3
	goto b
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	aT = m.G1
	Fn8000(m, aT+74302, 672, aT+3548)
	a = m.M
	h = b
	o = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ai == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == 0 {
		W = h
		X = o
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		W = h
		X = o
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		W = h
		X = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = h
	X = o
	goto f
z:
	aO = (2 - l2) & 3
	if aO == 0 {
		at = l2
		goto ab
	}
	ar = l2
	as = b + 88 + l2<<2
	aP = aO
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if cL == 0 {
		V = ar
		goto b
	}
	aQ = ar + 1
	aR = aP + -1
	if aR != 0 {
		ar = aQ
		as = as + 4
		aP = aR
		goto ac
	}
	at = aQ
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = at
	z = b + 88 + at<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if cM == 0 {
		V = y
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cN != 0 {
		goto ae
	}
	V = y + 1
	goto b
V:
	cJ = m.G1
	cK = Fn8137(m, l3, aJ, b+96, b+88, l2, Y, cJ+74342)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	goto g
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cE = m.G1
	cF = Fn8137(m, l3, aJ, b+96, b+88, l2, Y, cE+74342)
	a = m.M
	if cF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cO == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cP == 0 {
		goto Z
	}
	aS = y + 4
	if aS != 2 {
		y = aS
		z = z + 16
		goto ad
	}
	goto g
aa:
	aU = 0
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[116])))
	cS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if aU <= cT {
		goto aj
	}
	aa = 0
	aA = aU
	aB = aa
	aC = aa
	L = aa
	aD = 672
	ae = d
	aE = aa
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if aA == 0 {
		u = aB
		v = aC
		w = L
		af = aD
		U = L
		x = aE
		goto l
	}
	N = aA
	O = aB
	P = aC
	Q = L
	R = aD
	S = L
	T = aE
B:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = O
	v = P
	w = Q
	af = R
	U = S
	x = T
l:
	if u == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	cr = m.G1
	Fn8000(m, cr+74302, af, cr+3548)
	a = m.M
	if U != 0 {
		aF = U
		goto C
	}
	h = b
	o = 0
	goto c
D:
	if 1073741823 < aG {
		h = ag
		o = ah
		goto c
	}
	cs = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cs
	if cs != 0 {
		h = ag
		o = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	h = ag
	o = ah
	goto c
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dL
	ag = b
	aH = aF
	ah = 0
	goto D
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
al:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aY == 0 {
		goto am
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	i = cW
an:
	aZ = 673
	a0 = 0
	if i != 0 {
		goto ao
	}
	au = 0
	N = g
	O = au
	P = au
	Q = a0
	R = aZ
	S = d
	T = au
	goto B
am:
	cX = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	i = cX
	goto an
ao:
	cY = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a2 == 0 {
		goto ap
	}
	c0 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	A = c0
aq:
	if A != 0 {
		goto ar
	}
	a3 = 0
	N = g
	O = i
	P = a3
	Q = a0
	R = aZ
	S = d
	T = a3
	goto B
ap:
	c1 = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	A = c1
	goto aq
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c3, b+96, int32(-2147483644), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if ab != 0 {
		goto as
	}
	cd = 673
at:
	ce = m.G1
	Fn8000(m, ce+74302, cd, ce+3548)
	a = m.M
	aF = d
	goto C
as:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cd = 674
		goto at
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = m.Env.PyDict_Size(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
au:
	c4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd != c4 {
		b4 = bc
		b5 = 0
		goto I
	}
	bf = 0
	j = bf
	k = bf
av:
	c5 = m.Env.PyDict_Next(m, d, b+120, b+96, b+124)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bg {
		f = av
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bg + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = c6
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		c = aw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = c7
ay:
	if k == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bm = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ac, c9)
	a = m.M
	if B == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		l = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
	l = B
J:
	dl = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[123])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bB == 0 {
		goto aA
	}
	dn = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	s = dn
aB:
	if s != 0 {
		goto aC
	}
	D = c
	E = 0
	F = l
	G = f
h:
	b8 = 0
	q = D
	H = E
	I = F
	J = b8
	r = G
	K = b8
i:
	if r == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aA = H
	aB = I
	aC = J
	L = d
	aD = 674
	ae = p
	aE = K
	goto ak
K:
	b7 = 0
	D = c
	E = b7
	F = b7
	G = f
	goto h
u:
	q = c
	H = ay
	I = az
	J = 0
	r = f
	K = bE
	goto i
I:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+48271)
	a = m.M
	b6 = 0
	D = b4
	E = b6
	F = b6
	G = b5
	goto h
aD:
	b4 = c
	b5 = f
	goto I
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		h = b
		o = p
		goto c
	}
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	aG = bz
	ag = b
	aH = p
	ah = p
	goto D
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bo, db)
	a = m.M
	if dc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	df = m.Env.PyObject_GetOptionalAttr(m, de, ac, b+96)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp != 0 {
		l = bp
		goto J
	}
	ax = 0
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != ax {
		D = c
		E = ax
		F = 0
		G = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dh = m.G1
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+70190, b)
	a = m.M
	D = c
	E = ax
	F = 0
	G = f
	goto h
aA:
	do = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	s = do
	goto aB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bE = 0
	e = m.Env.PyNumber_Negative(m, s)
	a = m.M
	if e == 0 {
		ay = s
		az = 0
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aF:
	bI = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ad, dq)
	a = m.M
	if C == 0 {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
P:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[123])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aH
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	t = dE
aI:
	if t != 0 {
		goto aJ
	}
	q = c
	H = c
	I = e
	J = n
	r = f
	K = bE
	goto i
aG:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bK, ds)
	a = m.M
	if dt == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[124])))
	dw = m.Env.PyObject_GetOptionalAttr(m, dv, ad, b+96)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != 0 {
		n = bL
		goto P
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		dy = m.G1
		dz = m.G11
		dA = *(*int32)(unsafe.Add(a, uint32(dz)))
		dB = m.Env.PyErr_Format(m, dA, dy+70190, b+16)
		a = m.M
		ay = c
		az = e
		goto u
	}
aL:
	ay = c
	az = e
	goto u
aH:
	dF = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	t = dF
	goto aI
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bQ = 0
	bR = Fn8187(m, c, t)
	a = m.M
	if !(bQ <= bR) {
		q = c
		H = c
		I = e
		J = bQ
		r = f
		K = t
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if bR == 0 {
		goto aM
	}
	bU = 0
	bV = Fn8187(m, c, e)
	a = m.M
	if bU <= bV {
		goto aN
	}
	q = c
	H = c
	I = e
	J = bU
	r = f
	K = 0
	goto i
a:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd == dH {
		j = c
		k = f
		goto av
	}
	goto aD
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if bV == 0 {
		goto a
	}
	dG = m.Env.PyDict_SetItem(m, p, f, c)
	a = m.M
	if dG != 0 {
		goto K
	}
	goto a
	goto a
}
func Fn8205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aI, cD, Y, aJ, an, aK, ao, aL, cE, cF, ap, aM, aq, aN int32
	var Z, cG, cH, cI, cJ, cK, aO, ar, as, aP, cL, aQ, aR, at, y, z int32
	var cM, cN, cO, cP, aS, cQ, g, d, aT, aU, aV, cR, cS, cT, aa, aW int32
	var cU, aX, cV, aY, cW, cX, i, aZ, a0, au, cY, a1, cZ, a2, c0, c1 int32
	var A, a3, a4, a5, c2, c3, ab, a6, a7, a8, a9, ba, bb, p, bc, bd int32
	var be, c4, bf, j, k, c5, av, bg, c6, f, aw, bh, c7, c, bi, bj int32
	var bk, bl, bm, c8, ac, c9, B, bn, bo, da, db, dc, dd, de, df, bp int32
	var ax, dg, dh, di, dj, dk, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var l, dl, bA, dm, bB, dn, do, s, bC, bD, bE, e, bF, bG, bH, bI int32
	var dp, ad, dq, C, bJ, bK, dr, ds, dt, du, dv, dw, bL, dx, dy, dz int32
	var dA, dB, n, dC, bM, dD, bN, dE, dF, t, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, dG, b0, b1, b2, b3, dH, b4, b5, dI, dJ int32
	var dK, b6, ay, az, b7, D, E, F, G, b8, q, H, I, J, r, K int32
	var b9, ca, cb, cc, cd, ce, aA, aB, aC, L, aD, ae, aE, cf, cg, N int32
	var O, P, Q, R, S, T, ch, ci, u, v, w, af, U, x, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, aF, dL, aG, ag, aH, ah, cs, h, o int32
	var ai, ct, cu, aj, cv, cw, V, ak, dM, dN, dO, al, cx, cy, am, cz int32
	var cA, cB, W, X int32
	var dP int64
	_, _, _, _, _, _ = cI, df, dk, dw, dB, dO
	cC = m.G0
	b = cC - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aI = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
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
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto y
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 75469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 27185
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+122245, b+32)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if am == 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto j
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	cB = m.G1
	Fn8000(m, cB+75429, 677, cB+3548)
	a = m.M
	W = b
	X = 0
f:
	m.G0 = W + 128
	return X
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cx {
		goto e
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cy
	if cy != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 75469
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 27185
	dM = m.G10
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, ak+122245, b+64)
	a = m.M
	goto d
Y:
	V = y + 2
	goto b
Z:
	V = y + 3
	goto b
g:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aa
	}
	aT = m.G1
	Fn8000(m, aT+75429, 686, aT+3548)
	a = m.M
	h = b
	o = 0
c:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if ai == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if aj == 0 {
		W = h
		X = o
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cv {
		W = h
		X = o
		goto f
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
	if cw != 0 {
		W = h
		X = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	W = h
	X = o
	goto f
z:
	aO = (2 - l2) & 3
	if aO == 0 {
		at = l2
		goto ab
	}
	ar = l2
	as = b + 88 + l2<<2
	aP = aO
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(as)))
	if cL == 0 {
		V = ar
		goto b
	}
	aQ = ar + 1
	aR = aP + -1
	if aR != 0 {
		ar = aQ
		as = as + 4
		aP = aR
		goto ac
	}
	at = aQ
ab:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = at
	z = b + 88 + at<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(z)))
	if cM == 0 {
		V = y
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cN != 0 {
		goto ae
	}
	V = y + 1
	goto b
V:
	cJ = m.G1
	cK = Fn8137(m, l3, aJ, b+96, b+88, l2, Y, cJ+75469)
	a = m.M
	if cK < 0 {
		goto d
	}
	goto z
x:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aN {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aN + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	goto g
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cE = m.G1
	cF = Fn8137(m, l3, aJ, b+96, b+88, l2, Y, cE+75469)
	a = m.M
	if cF < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
W:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aK + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cO == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cP == 0 {
		goto Z
	}
	aS = y + 4
	if aS != 2 {
		y = aS
		z = z + 16
		goto ad
	}
	goto g
aa:
	aU = 0
	aV = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[116])))
	cS = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[125])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if aU <= cT {
		goto aj
	}
	aa = 0
	aA = aU
	aB = aa
	aC = aa
	L = aa
	aD = 686
	ae = d
	aE = aa
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto A
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if aA == 0 {
		u = aB
		v = aC
		w = L
		af = aD
		U = L
		x = aE
		goto l
	}
	N = aA
	O = aB
	P = aC
	Q = L
	R = aD
	S = L
	T = aE
B:
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ch {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ci
	if ci != 0 {
		u = O
		v = P
		w = Q
		af = R
		U = S
		x = T
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = O
	v = P
	w = Q
	af = R
	U = S
	x = T
l:
	if u == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cj {
		goto m
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ck
	if ck != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if x == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	cr = m.G1
	Fn8000(m, cr+75429, af, cr+3548)
	a = m.M
	if U != 0 {
		aF = U
		goto C
	}
	h = b
	o = 0
	goto c
D:
	if 1073741823 < aG {
		h = ag
		o = ah
		goto c
	}
	cs = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cs
	if cs != 0 {
		h = ag
		o = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	h = ag
	o = ah
	goto c
C:
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = dL
	ag = b
	aH = aF
	ah = 0
	goto D
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
al:
	cU = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aY == 0 {
		goto am
	}
	cW = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	i = cW
an:
	aZ = 687
	a0 = 0
	if i != 0 {
		goto ao
	}
	au = 0
	N = g
	O = au
	P = au
	Q = a0
	R = aZ
	S = d
	T = au
	goto B
am:
	cX = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	i = cX
	goto an
ao:
	cY = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[119])))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a2 == 0 {
		goto ap
	}
	c0 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, i, a1)
	a = m.M
	A = c0
aq:
	if A != 0 {
		goto ar
	}
	a3 = 0
	N = g
	O = i
	P = a3
	Q = a0
	R = aZ
	S = d
	T = a3
	goto B
ap:
	c1 = m.Env.PyObject_GetAttr(m, i, a1)
	a = m.M
	A = c1
	goto aq
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	ab = m.Env.PyObject_VectorcallMethod(m, c3, b+96, int32(-2147483644), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if ab != 0 {
		goto as
	}
	cd = 687
at:
	ce = m.G1
	Fn8000(m, ce+75429, cd, ce+3548)
	a = m.M
	aF = d
	goto C
as:
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cd = 688
		goto at
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = m.Env.PyDict_Size(m, d)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = be + 1
au:
	c4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd != c4 {
		b4 = bc
		b5 = 0
		goto I
	}
	bf = 0
	j = bf
	k = bf
av:
	c5 = m.Env.PyDict_Next(m, d, b+120, b+96, b+124)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bg {
		f = av
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bg + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = c6
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		c = aw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = c7
ay:
	if k == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bm = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[121])))
	ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[122])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ac, c9)
	a = m.M
	if B == 0 {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		l = B
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bn + 1
	l = B
J:
	dl = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[123])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bB == 0 {
		goto aA
	}
	dn = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	s = dn
aB:
	if s != 0 {
		goto aC
	}
	D = c
	E = 0
	F = l
	G = f
h:
	b8 = 0
	q = D
	H = E
	I = F
	J = b8
	r = G
	K = b8
i:
	if r == 0 {
		goto s
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto s
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto t
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aA = H
	aB = I
	aC = J
	L = d
	aD = 688
	ae = p
	aE = K
	goto ak
K:
	b7 = 0
	D = c
	E = b7
	F = b7
	G = f
	goto h
u:
	q = c
	H = ay
	I = az
	J = 0
	r = f
	K = bE
	goto i
I:
	dI = m.G1
	dJ = m.G6
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	m.Env.PyErr_SetString(m, dK, dI+48271)
	a = m.M
	b6 = 0
	D = b4
	E = b6
	F = b6
	G = b5
	goto h
aD:
	b4 = c
	b5 = f
	goto I
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		h = b
		o = p
		goto c
	}
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	aG = bz
	ag = b
	aH = p
	ah = p
	goto D
az:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto aE
	}
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bo, db)
	a = m.M
	if dc == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[124])))
	df = m.Env.PyObject_GetOptionalAttr(m, de, ac, b+96)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp != 0 {
		l = bp
		goto J
	}
	ax = 0
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != ax {
		D = c
		E = ax
		F = 0
		G = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	dh = m.G1
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, dh+70190, b)
	a = m.M
	D = c
	E = ax
	F = 0
	G = f
	goto h
aA:
	do = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	s = do
	goto aB
aC:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bE = 0
	e = m.Env.PyNumber_Negative(m, s)
	a = m.M
	if e == 0 {
		ay = s
		az = 0
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aF:
	bI = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[121])))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	dq = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dp, ad, dq)
	a = m.M
	if C == 0 {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		n = C
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ + 1
	n = C
P:
	dC = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[123])))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bN == 0 {
		goto aH
	}
	dE = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	t = dE
aI:
	if t != 0 {
		goto aJ
	}
	q = c
	H = c
	I = e
	J = n
	r = f
	K = bE
	goto i
aG:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aK
	}
	dr = m.G13
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bK, ds)
	a = m.M
	if dt == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[124])))
	dw = m.Env.PyObject_GetOptionalAttr(m, dv, ad, b+96)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != 0 {
		n = bL
		goto P
	}
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		dy = m.G1
		dz = m.G11
		dA = *(*int32)(unsafe.Add(a, uint32(dz)))
		dB = m.Env.PyErr_Format(m, dA, dy+70190, b+16)
		a = m.M
		ay = c
		az = e
		goto u
	}
aL:
	ay = c
	az = e
	goto u
aH:
	dF = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	t = dF
	goto aI
aJ:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto Q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	bQ = 0
	bR = Fn8187(m, c, t)
	a = m.M
	if !(bQ <= bR) {
		q = c
		H = c
		I = e
		J = bQ
		r = f
		K = t
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if bR == 0 {
		goto aM
	}
	bU = 0
	bV = Fn8187(m, c, e)
	a = m.M
	if bU <= bV {
		goto aN
	}
	q = c
	H = c
	I = e
	J = bU
	r = f
	K = 0
	goto i
a:
	dH = m.Env.PyDict_Size(m, d)
	a = m.M
	if bd == dH {
		j = c
		k = f
		goto av
	}
	goto aD
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b3
	if b3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
aN:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		goto U
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	if bV == 0 {
		goto a
	}
	dG = m.Env.PyDict_SetItem(m, p, f, c)
	a = m.M
	if dG != 0 {
		goto K
	}
	goto a
	goto a
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ai, b4, L, aj, X, ak, Y, al, b5, b6, Z, am, aa, an int32
	var N, b7, b8, b9, ca, cb, ao, ab, ac, ap, cc, aq, ar, ad, x, y int32
	var cd, ce, cf, cg, as, ch, d, c, at, au, av, ci, cj, ck, aw, cl int32
	var ax, cm, ay, cn, co, f, cp, az, cq, aA, cr, cs, z, aB, aC, ct int32
	var cu, O, aD, aE, aF, aG, aH, aI, aJ, cv, cw, aK, cx, aL, cy, aM int32
	var cz, cA, n, cB, aN, cC, aO, cD, cE, g, aP, aQ, cF, cG, cH, cI int32
	var aR, aS, aT, P, aU, aV, aW, aX, aY, cJ, aZ, cK, a0, cL, cM, o int32
	var cN, a1, cO, a2, cP, cQ, t, a3, a4, a5, cR, cS, cT, a6, a7, a8 int32
	var cU, cV, a9, cW, ba, cX, bb, cY, cZ, p, c0, bc, c1, bd, c2, c3 int32
	var A, be, bf, bg, bh, c4, c5, bi, c6, bj, c7, c8, q, c9, bk, da int32
	var bl, db, dc, u, bm, bn, bo, dd, de, df, bp, bq, dg, dh, br, di int32
	var dj, r, bs, bt, dk, ae, dl, E, bu, bv, dm, dn, do, bw, v, bx int32
	var by, bz, bA, bB, dp, dq, bC, dr, ds, h, bD, dt, bE, du, bF, dv int32
	var dw, w, bG, bH, bI, dx, dy, dz, bJ, bK, bL, bM, e, bN, i, j int32
	var k, l, bO, bP, F, G, H, B, C, D, bQ, bR, I, Q, bS, af int32
	var dA, ag, R, ah, bT, s, S, bU, bV, T, bW, bX, J, U, dB, dC int32
	var dD, V, bY, bZ, W, b0, b1, b2, K int32
	var dE int64
	_, _ = b9, dD
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	dE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dE
	if l3 == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto r
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 76677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 27185
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, N+122245, b)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	b2 = m.G1
	Fn8000(m, b2+76637, 816, b2+3548)
	a = m.M
	K = 0
i:
	m.G0 = b + 80
	return K
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 76677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	dB = m.G10
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_Format(m, dC, U+122245, b+32)
	a = m.M
	goto g
T:
	J = x + 2
	goto c
U:
	J = x + 3
	goto c
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto V
	}
	at = m.G1
	Fn8000(m, at+76637, 825, at+3548)
	a = m.M
	s = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto m
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		K = s
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		K = s
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bX
	if bX != 0 {
		K = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	K = s
	goto i
s:
	ao = (2 - l2) & 3
	if ao == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 56 + l2<<2
	ap = ao
X:
	cc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cc == 0 {
		J = ab
		goto c
	}
	aq = ab + 1
	ar = ap + -1
	if ar != 0 {
		ab = aq
		ac = ac + 4
		ap = ar
		goto X
	}
	ad = aq
W:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = ad
	y = b + 56 + ad<<2
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if cd == 0 {
		J = x
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ce != 0 {
		goto Z
	}
	J = x + 1
	goto c
Q:
	ca = m.G1
	cb = Fn8137(m, l3, aj, b+64, b+56, l2, L, ca+76677)
	a = m.M
	if cb < 0 {
		goto g
	}
	goto s
q:
	if l2 != 2 {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto j
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	b5 = m.G1
	b6 = Fn8137(m, l3, aj, b+64, b+56, l2, L, b5+76677)
	a = m.M
	if b6 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto r
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cf == 0 {
		goto T
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cg == 0 {
		goto U
	}
	as = x + 4
	if as != 2 {
		x = as
		y = y + 16
		goto Y
	}
	goto j
V:
	au = 0
	av = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[116])))
	cj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[126])))
	ck = m.Env.PyDict_SetItem(m, c, ci, cj)
	a = m.M
	if au <= ck {
		goto ae
	}
	i = 0
	j = 825
	k = au
	l = c
b:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		F = i
		G = j
		H = k
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		F = i
		G = j
		H = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	F = i
	G = j
	H = k
n:
	if H == 0 {
		I = F
		Q = G
		goto o
	}
	B = F
	C = G
	D = H
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		I = B
		Q = C
		goto o
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		I = B
		Q = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	I = B
	Q = C
o:
	bS = m.G1
	Fn8000(m, bS+76637, Q, bS+3548)
	a = m.M
	if I != 0 {
		af = I
		goto t
	}
	s = 0
	goto d
u:
	if 1073741823 < ah {
		s = R
		goto d
	}
	bT = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		s = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	s = R
	goto d
t:
	dA = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	R = 0
	ah = dA
	goto u
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
af:
	cl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[118])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ay == 0 {
		goto ag
	}
	cn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	f = cn
ah:
	if f == 0 {
		goto v
	}
	cp = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[126])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aA == 0 {
		goto ai
	}
	cr = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	z = cr
aj:
	if z == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	O = m.Env.PyObject_VectorcallMethod(m, cu, b+64, int32(-2147483644), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if O != 0 {
		goto ak
	}
	e = 826
a:
	bN = m.G1
	Fn8000(m, bN+76637, e, bN+3548)
	a = m.M
	af = c
	goto t
ag:
	co = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	f = co
	goto ah
z:
	i = c
	j = 831
	k = 0
	l = r
	goto b
e:
	a8 = 829
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[127])))
	a9 = m.Env.PyDict_Contains(m, c, cV)
	a = m.M
	if a9 < 0 {
		e = a8
		goto a
	}
	if a9 != 0 {
		goto f
	}
	cW = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[128])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bb == 0 {
		goto al
	}
	cY = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	p = cY
am:
	if p == 0 {
		e = a8
		goto a
	}
	c0 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[129])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c1)+72))
	if bd == 0 {
		goto an
	}
	c2 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, p, bc)
	a = m.M
	A = c2
ao:
	if A != 0 {
		goto ap
	}
	i = c
	j = 829
	k = 0
	l = p
	goto b
A:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if aW == 0 {
		goto e
	}
	cJ = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[128])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a0 == 0 {
		goto aq
	}
	cL = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	o = cL
ar:
	if o != 0 {
		goto as
	}
	e = 828
	goto a
v:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	P = 826
	if f == 0 {
		e = P
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		e = P
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		e = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = P
	goto a
ai:
	cs = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	z = cs
	goto aj
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	aJ = 827
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[130])))
	aK = m.Env.PyDict_Contains(m, c, cw)
	a = m.M
	if aK < 0 {
		e = aJ
		goto a
	}
	if aK != 0 {
		goto e
	}
	cx = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[128])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if aM == 0 {
		goto at
	}
	cz = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	n = cz
au:
	if n == 0 {
		e = aJ
		goto a
	}
	cB = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[131])))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aO == 0 {
		goto av
	}
	cD = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, aN)
	a = m.M
	g = cD
aw:
	if g != 0 {
		goto ax
	}
	i = c
	j = 827
	k = 0
	l = n
	goto b
at:
	cA = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	n = cA
	goto au
av:
	cE = m.Env.PyObject_GetAttr(m, n, aN)
	a = m.M
	g = cE
	goto aw
ax:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cF = m.G22
	if g == cF {
		goto F
	}
	cG = m.G21
	if g == cG {
		goto F
	}
	cH = m.G5
	if g != cH {
		goto ay
	}
F:
	cI = m.G22
	aW = base.B2i32(g == cI)
	goto A
ay:
	aR = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aR {
		aW = aR
		goto A
	}
	F = c
	G = 827
	H = g
	goto n
aq:
	cM = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	o = cM
	goto ar
as:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[131])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a2 == 0 {
		goto az
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, o, a1)
	a = m.M
	t = cP
aA:
	if t != 0 {
		goto aB
	}
	B = c
	C = 828
	D = o
	goto p
az:
	cQ = m.Env.PyObject_GetAttr(m, o, a1)
	a = m.M
	t = cQ
	goto aA
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	a5 = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[130])))
	cT = m.Env.PyDict_SetItem(m, c, cS, t)
	a = m.M
	if !(a5 <= cT) {
		i = c
		j = 828
		k = a5
		l = t
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
f:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[132])))
	br = m.Env.PyDict_GetItemWithError(m, c, dh)
	a = m.M
	if br != 0 {
		r = br
		goto H
	}
	di = m.G5
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		r = di
		goto H
	}
	e = 831
	goto a
al:
	cZ = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	p = cZ
	goto am
an:
	c3 = m.Env.PyObject_GetAttr(m, p, bc)
	a = m.M
	A = c3
	goto ao
ap:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	c4 = m.G5
	if A == c4 {
		goto f
	}
	c5 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[128])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bj == 0 {
		goto aC
	}
	c7 = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, d, bi)
	a = m.M
	q = c7
aD:
	if q != 0 {
		goto aE
	}
	e = 830
	goto a
aC:
	c8 = m.Env.PyObject_GetAttr(m, d, bi)
	a = m.M
	q = c8
	goto aD
aE:
	c9 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[129])))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bl == 0 {
		goto aF
	}
	db = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, q, bk)
	a = m.M
	u = db
aG:
	if u != 0 {
		goto aH
	}
	B = c
	C = 830
	D = q
	goto p
aF:
	dc = m.Env.PyObject_GetAttr(m, q, bk)
	a = m.M
	u = dc
	goto aG
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bo = 0
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	df = m.Env.PyDict_SetItem(m, c, de, u)
	a = m.M
	if !(bo <= df) {
		i = c
		j = 830
		k = bo
		l = u
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto f
H:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bs + 1
aI:
	bt = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[133])))
	dl = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ae, dl)
	a = m.M
	if E == 0 {
		goto aJ
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		v = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bu + 1
	v = E
L:
	bx = m.Env.PyObject_IsInstance(m, r, v)
	a = m.M
	if bx != -1 {
		goto aK
	}
	i = c
	j = 831
	k = v
	l = r
	goto b
aJ:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aL
	}
	dm = m.G13
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bv, dn)
	a = m.M
	if do == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bw = Fn8003(m, ae)
	a = m.M
	if bw == 0 {
		goto z
	}
	v = bw
	goto L
aK:
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	if bx == 0 {
		goto k
	}
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[132])))
	bC = m.Env.PyDict_GetItemWithError(m, c, dq)
	a = m.M
	if bC != 0 {
		h = bC
		goto O
	}
	dr = m.G5
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		h = dr
		goto O
	}
	e = 833
	goto a
k:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if bL <= 1073741823 {
		goto aM
	}
	s = c
	goto d
O:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bD + 1
aN:
	dt = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[132])))
	du = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bF == 0 {
		goto aO
	}
	dv = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	w = dv
aP:
	if w != 0 {
		goto aQ
	}
	B = c
	C = 833
	D = h
	goto p
aO:
	dw = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	w = dw
	goto aP
aQ:
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto P
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	bI = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[132])))
	dz = m.Env.PyDict_SetItem(m, c, dy, w)
	a = m.M
	if !(bI <= dz) {
		i = c
		j = 833
		k = bI
		l = w
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto k
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto k
aM:
	bM = bL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	ag = c
	R = c
	ah = bM
	goto u
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cd, b, aC, Q, aD, ah, aE, ai, aF, aj, aG, ce, cf, ak, aH int32
	var al, aI, am, aJ, R, cg, ch, ci, cj, ck, aK, aL, an, ao, cl, ap int32
	var aq, v, w, cm, cn, co, cp, aM, cq, x, d, aN, cr, cs, aO, ct int32
	var cu, cv, e, cw, E, cx, cy, ar, cz, cA, cB, aP, n, cC, cD, cE int32
	var cF, cG, as, aQ, aR, aS, cH, F, aT, aU, aV, aW, cI, cJ, aX, aY int32
	var aZ, a0, a1, cK, cL, a2, cM, cN, cO, o, a3, cP, cQ, a4, cR, cS int32
	var cT, h, a5, a6, cU, G, cV, cW, cX, at, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, a7, a8, a9, s, ba, bb, c, c6, bc, c7, bd, c8, c9, f int32
	var da, H, db, dc, au, dd, de, df, be, p, dg, dh, di, dj, dk, av int32
	var bf, bg, bh, dl, I, bi, bj, bk, bl, dm, dn, bm, t, bn, bo, bp int32
	var bq, do, dp, dq, g, br, dr, bs, ds, bt, dt, du, q, dv, bu, dw int32
	var bv, dx, dy, i, bw, bx, dz, dA, dB, dC, by, bz, bA, bB, bC, bD int32
	var dD, dE, dF, J, bE, dG, dH, dI, dJ, bF, bG, bH, bI, dK, dL, dM int32
	var K, bJ, bK, bL, S, T, U, V, bM, bN, aw, ax, ay, y, z, A int32
	var B, bO, bP, bQ, bR, bS, bT, bU, bV, j, k, l, bW, u, C, D int32
	var dN, az, aA, W, X, bX, L, N, Y, Z, bY, bZ, r, aa, b0, b1 int32
	var ab, b2, b3, ac, b4, b5, O, ad, dO, dP, dQ, ae, b6, b7, af, b8 int32
	var b9, ag, ca, cb, cc, P int32
	var dR, dS int64
	_, _ = ci, dQ
	aB = 0
	cd = m.G0
	b = cd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dS
	if l3 == aB {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto w
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 69991
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, R+122245, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	cc = m.G1
	Fn8000(m, cc+69951, 1917, cc+3548)
	a = m.M
	P = 0
e:
	m.G0 = b + 96
	return P
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b6 {
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7
	if b7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 69991
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 27185
	dO = m.G10
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+122245, b+32)
	a = m.M
	goto c
V:
	O = w + 2
	goto b
W:
	O = w + 3
	goto b
X:
	O = l2 + ao
	goto b
f:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = m.G9
	cs = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[116])))
	if aN == cr {
		goto Y
	}
	ct = m.G33
	if aN != ct {
		goto Z
	}
Y:
	cu = Fn8158(m, d, aO)
	a = m.M
	e = cu
aa:
	if e != 0 {
		goto ab
	}
	bU = 1934
ac:
	bV = 0
	j = bV
	k = bV
	l = bU
a:
	bW = m.G1
	Fn8000(m, bW+69951, l, bW+3548)
	a = m.M
	u = j
	C = k
	D = 0
g:
	if u == 0 {
		L = C
		N = D
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	az = dN
	aA = u
	W = C
	X = D
ad:
	if 1073741823 < az {
		L = W
		N = X
		goto s
	}
	bX = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bX
	if bX != 0 {
		L = W
		N = X
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	L = W
	N = X
s:
	if L == 0 {
		r = N
		goto h
	}
	Y = L
	Z = N
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bY {
		r = Z
		goto h
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bZ
	if bZ != 0 {
		r = Z
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto t
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto u
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b2 {
		goto u
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b3
	if b3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		P = r
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b4 {
		P = r
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b5
	if b5 != 0 {
		P = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = r
	goto e
z:
	aK = 3
	aL = l2 & aK
	if aL == aK {
		aq = l2
		goto af
	}
	an = b + 80 + l2<<2
	ao = 0
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(an)))
	if cl == 0 {
		goto X
	}
	ap = ao + 1
	if aL^ap != 3 {
		an = an + 4
		ao = ap
		goto ag
	}
	aq = l2 + ap
af:
	if uint32(l2) < 3 {
		goto f
	}
	v = b + 80 + aq<<2
	w = aq
ah:
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if cm == 0 {
		O = w
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if cn != 0 {
		goto ai
	}
	O = w + 1
	goto b
S:
	cj = m.G1
	ck = Fn8137(m, l3, aD, b+64, b+80, l2, Q, cj+69991)
	a = m.M
	if ck < 0 {
		goto c
	}
	goto z
w:
	if l2 != 3 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	goto f
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ce = m.G1
	cf = Fn8137(m, l3, aD, b+64, b+80, l2, Q, ce+69991)
	a = m.M
	if cf < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	goto x
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	goto y
ai:
	co = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if co == 0 {
		goto V
	}
	cp = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cp == 0 {
		goto W
	}
	aM = w + 4
	if aM != 3 {
		v = v + 16
		w = aM
		goto ah
	}
	goto f
Z:
	cv = m.Env.PyObject_GetItem(m, d, aO)
	a = m.M
	e = cv
	goto aa
ab:
	cw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[136])))
	cx = m.G5
	if E != cx {
		goto ap
	}
	cy = m.G5
	if e != cy {
		goto i
	}
	F = 1
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if F == 0 {
		goto aq
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	aW = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, cJ, b+64, int32(-2147483645), aX)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aY != 0 {
		c = aY
		goto k
	}
	j = 0
	k = aX
	l = 1935
	goto a
C:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	j = bR
	k = bS
	l = bT
	goto a
l:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		j = z
		k = A
		l = B
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		j = z
		k = A
		l = B
		goto a
	}
	bQ = y
	bR = z
	bS = A
	bT = B
	goto C
v:
	y = aw
	z = 0
	A = ax
	B = ay
	goto l
as:
	cH = m.Env.PyUnicode_Equal(m, e, E)
	a = m.M
	F = base.B2i32(cH != 0)
	goto j
i:
	aP = 1934
	n = m.Env.PyObject_RichCompare(m, e, E, int32(2))
	a = m.M
	if n != 0 {
		goto at
	}
	aw = e
	ax = 0
	ay = aP
	goto v
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G25
	if ar == cz {
		goto i
	}
	cA = m.G24
	if ar != cA {
		goto au
	}
	if e != E {
		goto i
	}
	F = 1
	goto j
au:
	cB = m.G26
	if ar != cB {
		goto i
	}
	if e != E {
		goto as
	}
	F = 1
	goto j
at:
	cC = m.G22
	if n == cC {
		goto D
	}
	cD = m.G21
	if n == cD {
		goto D
	}
	cE = m.G5
	if n != cE {
		goto av
	}
D:
	cF = m.G22
	as = base.B2i32(n == cF)
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	aS = 0
	if as < aS {
		aw = e
		ax = aS
		ay = aP
		goto v
	}
	F = as
	goto j
av:
	cG = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	as = cG
	goto aw
F:
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		j = T
		k = U
		l = V
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		j = T
		k = U
		l = V
		goto a
	}
	bQ = S
	bR = T
	bS = U
	bT = V
	goto C
k:
	c6 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bd == 0 {
		goto ax
	}
	c8 = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, x, bc)
	a = m.M
	f = c8
ay:
	if f != 0 {
		goto az
	}
	j = c
	k = 0
	l = 1939
	goto a
aq:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = m.G9
	cL = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[140])))
	if a1 == cK {
		goto aA
	}
	cM = m.G33
	if a1 != cM {
		goto aB
	}
aA:
	cN = Fn8158(m, d, a2)
	a = m.M
	o = cN
aC:
	if o != 0 {
		goto aD
	}
	bU = 1937
	goto ac
aB:
	cO = m.Env.PyObject_GetItem(m, d, a2)
	a = m.M
	o = cO
	goto aC
aD:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cP = m.G9
	cQ = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[116])))
	if a3 == cP {
		goto aE
	}
	cR = m.G33
	if a3 != cR {
		goto aF
	}
aE:
	cS = Fn8158(m, o, a4)
	a = m.M
	h = cS
aG:
	if h != 0 {
		goto aH
	}
	aw = o
	ax = 0
	ay = 1937
	goto v
aF:
	cT = m.Env.PyObject_GetItem(m, o, a4)
	a = m.M
	h = cT
	goto aG
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	cU = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[141])))
	cV = m.G5
	if G != cV {
		goto aI
	}
	cW = m.G5
	cX = m.G21
	if h != cW {
		goto m
	}
	s = cX
n:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		c = s
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		c = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = s
	goto k
m:
	a8 = m.Env.PyObject_RichCompare(m, h, G, int32(3))
	a = m.M
	if a8 != 0 {
		s = a8
		goto n
	}
	a9 = 0
	S = h
	T = a9
	U = a9
	V = 1937
	goto F
aI:
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G25
	if at == cY {
		goto m
	}
	cZ = m.G24
	if at != cZ {
		goto aJ
	}
	c0 = m.G21
	if h == G {
		s = c0
		goto n
	}
	goto m
aJ:
	c1 = m.G26
	if at != c1 {
		goto m
	}
	c2 = m.G21
	if h == G {
		s = c2
		goto n
	}
	c3 = m.G22
	c4 = m.G21
	c5 = m.Env.PyUnicode_Equal(m, h, G)
	a = m.M
	if c5 != 0 {
		goto aK
	}
	a7 = c3
aL:
	s = a7
	goto n
aK:
	a7 = c4
	goto aL
ax:
	c9 = m.Env.PyObject_GetAttr(m, x, bc)
	a = m.M
	f = c9
	goto ay
az:
	da = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[142])))
	db = m.G5
	if H != db {
		goto aM
	}
	dc = m.G5
	if f != dc {
		goto o
	}
	I = 1
p:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if I == 0 {
		goto aN
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
aO:
	bl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bm = 0
	t = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483646), bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if t != 0 {
		goto aP
	}
	j = c
	k = bm
	l = 1940
	goto a
aQ:
	dl = m.Env.PyUnicode_Equal(m, f, H)
	a = m.M
	I = base.B2i32(dl != 0)
	goto p
o:
	be = 1939
	p = m.Env.PyObject_RichCompare(m, f, H, int32(2))
	a = m.M
	if p != 0 {
		goto aR
	}
	y = f
	z = c
	A = 0
	B = be
	goto l
aM:
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = m.G25
	if au == dd {
		goto o
	}
	de = m.G24
	if au != de {
		goto aS
	}
	if f != H {
		goto o
	}
	I = 1
	goto p
aS:
	df = m.G26
	if au != df {
		goto o
	}
	if f != H {
		goto aQ
	}
	I = 1
	goto p
aR:
	dg = m.G22
	if p == dg {
		goto J
	}
	dh = m.G21
	if p == dh {
		goto J
	}
	di = m.G5
	if p != di {
		goto aT
	}
J:
	dj = m.G22
	av = base.B2i32(p == dj)
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto K
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	bh = 0
	if av < bh {
		y = f
		z = c
		A = bh
		B = be
		goto l
	}
	I = av
	goto p
aT:
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	av = dk
	goto aU
L:
	az = bK
	aA = c
	W = bL
	X = c
	goto ad
M:
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if bB == 0 {
		goto aV
	}
	dD = m.G5
	dE = m.G21
	dF = m.G22
	if t == dD {
		goto aW
	}
	J = dE
aX:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		u = c
		C = g
		D = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
	u = c
	C = g
	D = J
	goto g
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz <= 1073741823 {
		goto aY
	}
	r = c
	goto h
aP:
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto O
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	do = m.G5
	dp = m.G22
	dq = m.G21
	if t == do {
		goto aZ
	}
	g = dp
a0:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
a1:
	dr = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[128])))
	ds = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ds)+72))
	if bt == 0 {
		goto a2
	}
	dt = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, x, bs)
	a = m.M
	q = dt
a3:
	if q != 0 {
		goto a4
	}
	j = c
	k = g
	l = 1941
	goto a
aZ:
	g = dq
	goto a0
a2:
	du = m.Env.PyObject_GetAttr(m, x, bs)
	a = m.M
	q = du
	goto a3
a4:
	dv = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[144])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bv == 0 {
		goto a5
	}
	dx = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, q, bu)
	a = m.M
	i = dx
a6:
	if i != 0 {
		goto a7
	}
	y = q
	z = c
	A = g
	B = 1941
	goto l
a5:
	dy = m.Env.PyObject_GetAttr(m, q, bu)
	a = m.M
	i = dy
	goto a6
a7:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	dz = m.G22
	if i == dz {
		goto Q
	}
	dA = m.G21
	if i == dA {
		goto Q
	}
	dB = m.G5
	if i != dB {
		goto a8
	}
Q:
	dC = m.G22
	bB = base.B2i32(i == dC)
	goto M
a8:
	by = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= by {
		bB = by
		goto M
	}
	S = i
	T = c
	U = g
	V = 1941
	goto F
aY:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	bK = bA
	bL = 0
	goto L
aV:
	dG = m.G22
	if c == dG {
		goto R
	}
	dH = m.G21
	if c == dH {
		goto R
	}
	dI = m.G5
	if c != dI {
		goto a9
	}
R:
	dJ = m.G22
	bG = base.B2i32(c == dJ)
ba:
	if bG != 0 {
		goto bb
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH <= 1073741823 {
		goto bc
	}
	Y = g
	Z = c
	goto ae
aW:
	J = dF
	goto aX
a9:
	bF = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bF {
		bG = bF
		goto ba
	}
	j = c
	k = g
	l = 1944
	goto a
bb:
	dK = m.G5
	dL = m.G21
	dM = m.G22
	if t == dK {
		goto bd
	}
	K = dL
be:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		u = c
		C = g
		D = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bJ + 1
	u = c
	C = g
	D = K
	goto g
bc:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	bK = bI
	bL = g
	goto L
bd:
	K = dM
	goto be
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bk, b, V, v, W, E, X, F, Y, G, Z, bl, bm, H, aa int32
	var I, ab, J, ac, w, bn, bo, bp, bq, br, ad, ae, K, L, bs, N int32
	var O, j, k, bt, bu, bv, bw, af, bx, ag, d, by, c, bz, ah, bA int32
	var bB, l, x, ai, aj, bC, bD, ak, bE, al, bF, bG, h, bH, am, bI int32
	var an, bJ, bK, g, ao, ap, aq, ar, as, at, bL, bM, P, Q, au, av int32
	var aw, ax, r, n, ay, az, aA, aB, aC, aD, aE, bN, aF, bO, aG, bP int32
	var bQ, o, aH, aI, bR, aJ, bS, bT, s, R, aK, aL, aM, bU, aN, bV int32
	var aO, bW, bX, f, aP, aQ, aR, bY, bZ, aS, aT, S, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, T, p, q, a7, a8, i int32
	var y, a9, ba, z, bb, bc, t, A, b0, b1, b2, B, bd, be, C, bf int32
	var bg, D, bh, bi, bj, u int32
	var b3, b4 int64
	_, _ = bp, b2
	U = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == U {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27185
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+122245, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bj = m.G1
	Fn8000(m, bj+104993, 3056, bj+3548)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27185
	b0 = m.G10
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, A+122245, b+32)
	a = m.M
	goto c
E:
	t = k + 2
	goto b
F:
	t = k + 3
	goto b
G:
	t = l2 + L
	goto b
f:
	bx = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[139])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	by = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ah == 0 {
		goto H
	}
	bA = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	l = bA
I:
	x = 3059
	if l == 0 {
		e = x
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bC = m.G5
	if l == bC {
		goto r
	}
	bD = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[139])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if al == 0 {
		goto J
	}
	bF = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	h = bF
K:
	if h == 0 {
		e = x
		goto a
	}
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if an == 0 {
		goto L
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	g = bJ
M:
	if g == 0 {
		goto s
	}
	ao = Fn8187(m, h, g)
	a = m.M
	if ao < 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ao == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
N:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G27
	if bL == bM {
		goto O
	}
	r = d
	n = 0
	ay = b + 68
	az = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aA = Fn7993(m, r, ay, az)
	a = m.M
	if n == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if aA != 0 {
		p = c
		q = aA
		goto j
	}
	e = 3060
a:
	a2 = m.G1
	Fn8000(m, a2+104993, e, a2+3548)
	a = m.M
	p = c
	q = 0
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		i = q
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		i = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		u = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		u = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto e
w:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if bs == 0 {
		goto G
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto R
	}
	O = l2 + N
Q:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + O<<2
	k = O
S:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		t = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto T
	}
	t = k + 1
	goto b
B:
	bq = m.G1
	br = Fn8137(m, l3, W, b+64, b+80, l2, v, bq+105029)
	a = m.M
	if br < 0 {
		goto c
	}
	goto w
n:
	if l2 != 3 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bl = m.G1
	bm = Fn8137(m, l3, W, b+64, b+80, l2, v, bl+105029)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
T:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto F
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto S
	}
	goto f
H:
	bB = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	l = bB
	goto I
x:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8000(m, a5+104993, a4, a5+3548)
	a = m.M
	T = 0
	if a6 == T {
		i = T
		goto k
	}
	p = a6
	q = T
	goto j
s:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if g == 0 {
		e = x
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		e = x
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	a1 = 3059
	if a0 == 0 {
		a3 = g
		a4 = a1
		goto x
	}
	e = a1
	goto a
r:
	bN = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aG == 0 {
		goto aa
	}
	bP = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	o = bP
ab:
	if o != 0 {
		goto ac
	}
	e = 3061
	goto a
J:
	bG = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	h = bG
	goto K
L:
	bK = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	g = bK
	goto M
O:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = P
	n = Q
	ay = b + 64
	az = 2
	goto P
aa:
	bQ = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	o = bQ
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bR = m.G5
	if o != bR {
		goto af
	}
	aJ = 3063
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[148])))
	s = Fn7987(m, bT)
	a = m.M
	if s == 0 {
		e = aJ
		goto a
	}
	R = 0
	Fn8035(m, s, R, R, R)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		e = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	aM = 3063
	if aL != 0 {
		e = aM
		goto a
	}
	a3 = s
	a4 = aM
	goto x
af:
	bU = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[147])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aO == 0 {
		goto ag
	}
	bW = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = bW
ah:
	aP = 3065
	if f == 0 {
		e = aP
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aS = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto m
	}
	S = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aV = S
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
aj:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if aS == 0 {
		e = aP
		goto a
	}
	p = c
	q = aS
	goto j
ag:
	bX = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = bX
	goto ah
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, b, ak, cI, al, am, aI, cJ, cK, u, cL, aJ, cM, aK, an, aL int32
	var cN, aM, cO, aN, ao, aO, cP, aP, cQ, aQ, ap, aR, cR, aS, cS, aT int32
	var aq, aU, ar, aV, aW, as, P, cT, v, cU, aX, cV, aY, cW, Q, w int32
	var cX, aZ, a0, cY, cZ, c0, a1, a2, R, a3, a4, S, a5, a6, T, a7 int32
	var a8, a9, C, D, l, E, ba, U, bb, c1, bc, bd, x, c2, c3, be int32
	var bf, bg, bh, bi, c, bj, bk, bl, c4, c5, c6, c7, bm, bn, bo, c8 int32
	var at, c9, F, bp, bq, da, db, dc, br, i, bs, bt, dd, de, df, au int32
	var bu, dg, dh, di, G, dj, dk, dl, dm, g, H, I, av, bv, j, dn int32
	var do, aw, ax, bw, bx, by, bz, y, J, bA, bB, dp, d, bC, bD, bE int32
	var bF, bG, dq, ay, dr, K, bH, bI, ds, dt, du, bJ, k, bK, dv, az int32
	var dw, L, bL, bM, dx, dy, dz, bN, h, dA, bO, dB, bP, dC, dD, n int32
	var bQ, dE, dF, aA, aB, bR, bS, bT, bU, z, bV, o, bW, dG, p, bX int32
	var A, bY, bZ, b0, b1, b2, b3, b4, b5, aC, b6, b7, b8, dH, aD, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, aE, V, W, X, Y, B, ci, cj int32
	var ck, cl, Z, aa, ab, ac, ad, cm, cn, q, N, r, ae, co, cp, cq int32
	var cr, cs, aF, dI, af, aG, aH, ct, s, t, cu, e, f, cv, cw, ag int32
	var cx, cy, ah, cz, cA, ai, cB, cC, aj, cD, cE, O int32
	var cF, dJ, dK, cG, dL int64
	_, _ = c0, c2
	cH = m.G0
	b = cH - 80
	m.G0 = b
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cF
	ak = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	dJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dK
	if l3 == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al <= -1 {
		goto c
	}
	if al == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 36560
	cX = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	if -1 < l2 {
		goto X
	}
	aZ = w + 6849
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if -1 < l2 {
		goto Z
	}
	a0 = w + 27185
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	cY = m.G10
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, w+122245, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	a9 = m.G1
	Fn9291(m, a9+36531, 119, a9+1402)
	a = m.M
	O = 0
d:
	m.G0 = b + 80
	return O
i:
	ba = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[153])))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[154])))
	if bb < 1 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if c1 != 20 {
		goto w
	}
	bc = m.G1
	bd = bb + -1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[154]))) = bd
	x = *(*int32)(unsafe.Add(a, uint32(bc+989636+bd<<2)+1420))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(x))) = cG
	c2 = m.Env.PyObject_Init(m, x, U)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bk + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bl + 1
ae:
	c4 = m.G22
	if l == c4 {
		goto x
	}
	c5 = m.G21
	if l == c5 {
		goto x
	}
	c6 = m.G5
	if l != c6 {
		goto af
	}
x:
	c7 = m.G22
	bn = base.B2i32(l == c7)
ag:
	if bn == 0 {
		goto ah
	}
	bo = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[155])))
	at = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[156])))
	c9 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c8, at, c9)
	a = m.M
	if F == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		j = F
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bp + 1
	j = F
y:
	dn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = m.G27
	if dn == do {
		goto aj
	}
	y = 0
	J = j
	bA = b + 36
	bB = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	d = Fn9290(m, J, bA, bB)
	a = m.M
	if y == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto j
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if d != 0 {
		goto al
	}
	s = c
	t = 127
b:
	cu = m.G1
	Fn9291(m, cu+36531, t, cu+1402)
	a = m.M
	e = 0
	f = s
a:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		O = e
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cD {
		O = e
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cE
	if cE != 0 {
		O = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	O = e
	goto d
am:
	if u == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
u:
	switch l2 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		goto W
	}
v:
	cJ = m.G1
	cK = Fn9411(m, l3, l1+l2<<2, b+32, b+64, l2, al, cJ+36560)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK < 0 {
		goto am
	}
	if u != 0 {
		an = u
		goto ap
	}
	cL = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aJ {
		goto aq
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aJ + 1
aq:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	an = aK
ap:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aL != 0 {
		ao = aL
		goto ar
	}
	cN = m.G21
	aM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aM {
		goto as
	}
	cO = m.G21
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM + 1
as:
	aN = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	ao = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		ap = aO
		goto at
	}
	cP = m.G21
	aP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aP {
		goto au
	}
	cQ = m.G21
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aP + 1
au:
	aQ = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	ap = aQ
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR != 0 {
		C = ao
		D = aR
		l = an
		E = ap
		goto i
	}
	cR = m.G21
	aS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aS {
		goto av
	}
	cS = m.G21
	*(*int32)(unsafe.Add(a, uint32(cS))) = aS + 1
av:
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aT
	C = ao
	D = aT
	l = an
	E = ap
	goto i
V:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aI {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aI + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	cT = m.G21
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	if v < 1073741824 {
		goto ax
	}
	cU = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
ay:
	cV = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
B:
	Q = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	C = Q
	D = Q
	l = P
	E = Q
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
	P = as
	goto n
an:
	ar = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		P = ar
		goto n
	}
	aW = aV
	as = ar
	goto C
ao:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aU < 1073741824 {
		aW = aU
		as = aq
		goto C
	}
	P = aq
	goto n
az:
	aY = m.G21
	*(*int32)(unsafe.Add(a, uint32(aY))) = v + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if 1073741821 < v {
		goto B
	}
	cW = m.G21
	*(*int32)(unsafe.Add(a, uint32(cW))) = v + 3
	goto B
ax:
	aX = m.G21
	*(*int32)(unsafe.Add(a, uint32(aX))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if v != 1073741823 {
		goto az
	}
	goto ay
X:
	aZ = w + 6388
	goto Y
Z:
	a0 = w + 122704
	goto aa
w:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+152))
	be = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, U, 0)
	a = m.M
	if be != 0 {
		c = be
		goto ab
	}
	bf = 119
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		s = bg
		t = bf
		goto b
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	s = bi
	t = bf
	goto b
af:
	bm = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto ag
	}
	s = c
	t = 126
	goto b
D:
	if 1073741823 < aG {
		e = af
		f = c
		goto a
	}
	ct = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ct
	if ct != 0 {
		e = af
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	e = af
	f = c
	goto a
E:
	dI = *(*int32)(unsafe.Add(a, uint32(aF)))
	af = 0
	aG = dI
	aH = aF
	goto D
e:
	if q == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	cs = m.G1
	Fn9291(m, cs+36531, ae, cs+1402)
	a = m.M
	if N != 0 {
		aF = N
		goto E
	}
	e = 0
	f = c
	goto a
F:
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		q = Z
		N = ab
		r = ac
		ae = ad
		goto e
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		q = Z
		N = ab
		r = ac
		ae = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	q = Z
	N = ab
	r = ac
	ae = ad
	goto e
ah:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aA
	}
	s = c
	t = 133
	goto b
ai:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto G
	}
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bq, db)
	a = m.M
	if dc != 0 {
		goto aB
	}
	s = c
	t = 127
	goto b
G:
	br = Fn9294(m, at)
	a = m.M
	if br != 0 {
		j = br
		goto y
	}
	s = c
	t = 127
	goto b
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aA:
	bs = 0
	bt = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[157])))
	de = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[158])))
	df = m.Env.PyDict_SetItem(m, i, dd, de)
	a = m.M
	if df < bs {
		av = bs
		goto q
	}
	au = 0
	bu = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
	dh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[160])))
	di = m.Env.PyDict_SetItem(m, i, dg, dh)
	a = m.M
	if di < au {
		av = au
		goto q
	}
	G = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[161])))
	dk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[162])))
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[163])))
	g = Fn9286(m, G+870756, dj, c, dk, dl, dm)
	a = m.M
	if g == 0 {
		av = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	if H == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= I {
		e = g
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	if I == 1073741823 {
		e = g
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		e = g
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	f = c
	goto a
q:
	bv = 0
	Z = bv
	aa = i
	ab = av
	ac = bv
	ad = 133
	goto F
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bw {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bw + 1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bx {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bx + 1
aD:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	y = ax
	J = aw
	bA = b + 32
	bB = 3
	goto ak
al:
	bG = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[164])))
	dr = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ay, dr)
	a = m.M
	if K == 0 {
		goto aE
	}
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		k = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	k = K
I:
	bK = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[155])))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[165])))
	dw = *(*int32)(unsafe.Add(a, uint32(az)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dv, az, dw)
	a = m.M
	if L == 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		h = L
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bL + 1
	h = L
J:
	dA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[166])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bP == 0 {
		goto aG
	}
	dC = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	n = dC
aH:
	bQ = 129
	if n == 0 {
		cg = h
		ch = bQ
		goto K
	}
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G27
	if dE == dF {
		goto aI
	}
	z = h
	bV = b + 32 | 4
	o = 0
	bW = -2147483648
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	dL = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dL
	dG = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[167])))
	if p == 0 {
		b6 = z
		b7 = n
		b8 = o
		goto aK
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bX + 1
aL:
	A = m.Env.PyObject_Vectorcall(m, z, bV, bW, p)
	a = m.M
	if o == 0 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b2 {
		goto M
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b3
	if b3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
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
	if A != 0 {
		goto aM
	}
	aC = 0
	b6 = aC
	b7 = aC
	b8 = aC
aK:
	V = b6
	W = 0
	X = b7
	Y = bQ
	B = b8
O:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto P
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	if B == 0 {
		goto t
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if W == 0 {
		q = V
		N = d
		r = X
		ae = Y
		goto e
	}
	Z = V
	aa = W
	ab = d
	ac = X
	ad = Y
	goto F
K:
	aE = 0
	V = cg
	W = aE
	X = aE
	Y = ch
	B = aE
	goto O
Q:
	cg = 0
	ch = 129
	goto K
R:
	cf = m.G1
	Fn9291(m, cf+36531, 129, cf+1402)
	a = m.M
	aF = d
	goto E
aE:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aN
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bI, dt)
	a = m.M
	if du == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bJ = Fn9294(m, ay)
	a = m.M
	if bJ == 0 {
		goto R
	}
	k = bJ
	goto I
aF:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aO
	}
	dx = m.G13
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, bM, dy)
	a = m.M
	if dz == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bN = Fn9294(m, az)
	a = m.M
	if bN == 0 {
		goto Q
	}
	h = bN
	goto J
aG:
	dD = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	n = dD
	goto aH
aI:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR + 1
aP:
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	z = aA
	bV = b + 32
	o = aB
	bW = 1
	goto aJ
aM:
	dH = m.Env.PyObject_SetAttr(m, d, k, A)
	a = m.M
	if dH == -1 {
		aD = 0
		V = aD
		W = A
		X = aD
		Y = 128
		B = aD
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cb {
		goto U
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cc
	if cc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cd <= 1073741823) {
		e = d
		f = c
		goto a
	}
	ce = cd + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	af = d
	aG = ce
	aH = d
	goto D
}
func Fn9483(m *base.Module) int32 {
	a := m.M
	var aF, b, R, c, u, aG, aH, aI, aJ, aK, S, v, aL, aM, aN, aO int32
	var aP, T, w, aQ, aR, aS, aT, aU, U, x, aV, aW, aX, aY, aZ, V int32
	var y, a0, a1, a2, a3, a4, W, z, a5, a6, a7, a8, a9, X, A, ba int32
	var bb, bc, bd, be, Y, B, bf, bg, bh, bi, bj, Z, C, bk, bl, bm int32
	var bn, bo, aa, g, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, p, by int32
	var bz, bA, bB, bC, bD, ac, q, bE, bF, bG, bH, bI, bJ, ad, r, bK int32
	var bL, bM, bN, bO, bP, ae, D, bQ, bR, bS, bT, bU, af, k, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, ag, l, b3, b4, ah, b5, L, b6, b7, b8 int32
	var ai, E, b9, ca, cb, cc, cd, aj, f, ce, cf, cg, ch, ci, ak, cj int32
	var ck, cl, cm, al, h, cn, co, cp, cq, cr, cs, ct, cu, cv, am, i int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, an, F, cF, cG, cH, cI, cJ int32
	var ao, G, cK, cL, cM, cN, cO, ap, H, cP, cQ, cR, cS, cT, aq, s int32
	var cU, cV, cW, cX, cY, cZ, ar, I, c0, c1, c2, c3, c4, as, j, c5 int32
	var c6, c7, c8, N, c9, da, db, dc, at, d, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, O, do, dp, dq, dr, au, n, ds, dt, du, dv int32
	var dw, dx, dy, dz, av, o, dA, dB, dC, dD, dE, dF, dG, aw, t, dH int32
	var dI, dJ, dK, dL, dM, ax, e, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, ay, J, d0, d1, d2, d3, d4, az, aA, aB, P, aC int32
	var Q, aD, aE, K int32
	var d5, d6 int64
	aF = m.G0
	b = aF - 192
	m.G0 = b
	R = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = R
		goto b
	}
	u = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[171])))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	S = Fn9513(m, b+124, b+128, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	aO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	T = Fn9513(m, b+120, b+128, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177]))) = T
	if T == 0 {
		goto a
	}
	w = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[179])))
	U = Fn9513(m, b+116, b+128, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[171])))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	V = Fn9513(m, b+112, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183]))) = V
	if V == 0 {
		goto a
	}
	y = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	W = Fn9513(m, b+108, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188]))) = W
	if W == 0 {
		goto a
	}
	z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[170])))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[190])))
	X = Fn9513(m, b+104, b+128, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191]))) = X
	if X == 0 {
		goto a
	}
	A = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[170])))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	be = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[190])))
	Y = Fn9513(m, b+100, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[193]))) = Y
	if Y == 0 {
		goto a
	}
	B = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[170])))
	bi = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[171])))
	bj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	Z = Fn9513(m, b+96, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196]))) = Z
	if Z == 0 {
		goto a
	}
	C = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	bo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[195])))
	aa = Fn9513(m, b+92, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198]))) = aa
	if aa == 0 {
		goto a
	}
	g = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	ab = Fn9513(m, b+88, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	ac = Fn9513(m, b+84, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[170])))
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	ad = Fn9513(m, b+80, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[170])))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	ae = Fn9513(m, b+76, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[221]))) = ae
	if ae == 0 {
		goto a
	}
	D = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	bT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[223])))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[224])))
	af = Fn9513(m, b+72, b+128, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[225]))) = af
	if af == 0 {
		goto a
	}
	k = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[230])))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	ag = Fn9513(m, b+68, b+128, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	ai = Fn9513(m, b+64, b+128, b7, ah, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237]))) = ai
	if ai == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239])))
	cd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[240])))
	aj = Fn9513(m, b+60, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241]))) = aj
	if aj == 0 {
		goto a
	}
	f = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ci
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	al = Fn9513(m, b+56, b+128, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = al
	if al == 0 {
		goto a
	}
	h = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	am = Fn9513(m, b+52, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[253]))) = am
	if am == 0 {
		goto a
	}
	i = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[256])))
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	an = Fn9513(m, b+48, b+128, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258]))) = an
	if an == 0 {
		goto a
	}
	F = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170])))
	cI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[260])))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[261])))
	ao = Fn9513(m, b+44, b+128, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262]))) = ao
	if ao == 0 {
		goto a
	}
	G = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[170])))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[264])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265])))
	ap = Fn9513(m, b+40, b+128, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[266]))) = ap
	if ap == 0 {
		goto a
	}
	H = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[170])))
	cS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	cT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269])))
	aq = Fn9513(m, b+36, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[270]))) = aq
	if aq == 0 {
		goto a
	}
	s = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[273])))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[274])))
	ar = Fn9513(m, b+32, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[275]))) = ar
	if ar == 0 {
		goto a
	}
	I = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[170])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[277])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[278])))
	as = Fn9513(m, b+28, b+128, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[279]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	db = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	at = Fn9513(m, b+24, b+128, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283]))) = at
	if at == 0 {
		goto a
	}
	d = m.G1
	d5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d5
	dd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = de
	df = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = O
	do = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	au = Fn9513(m, b+20, b+128, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290]))) = au
	if au == 0 {
		goto a
	}
	n = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	dz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	av = Fn9513(m, b+16, b+128, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294]))) = av
	if av == 0 {
		goto a
	}
	o = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	dF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298])))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[299])))
	aw = Fn9513(m, b+12, b+128, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300]))) = aw
	if aw == 0 {
		goto a
	}
	t = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[170])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	ax = Fn9513(m, b+8, b+128, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304]))) = ax
	if ax == 0 {
		goto a
	}
	e = m.G1
	d6 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d6
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	ay = Fn9513(m, b+4, b+128, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313]))) = ay
	if ay == 0 {
		goto a
	}
	J = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[315])))
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[316])))
	az = Fn9513(m, b, b+128, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[317]))) = az
	if az == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		K = 0
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	P = 0
	if aB == P {
		aE = P
		goto c
	}
	K = P
b:
	m.G0 = b + 192
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aE
	goto b
a:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		K = R
		goto b
	}
	Q = -1
	aD = aC + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		K = Q
		goto b
	}
	aE = Q
	goto c
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cl, b, aP, cm, aq, ar, aQ, as, aR, cn, co, aS, cp, S, aT, at int32
	var cq, T, cr, cs, ct, U, aU, aV, V, aW, au, av, aX, cu, W, aY int32
	var c, X, aw, aZ, Y, cv, ax, q, cw, a0, ay, v, cx, a1, a2, a3 int32
	var cy, cz, cA, Z, a4, a5, a6, a7, az, a8, cB, w, x, y, a9, cC int32
	var cD, cE, cF, cG, cH, ba, bb, bc, bd, be, bf, d, aa, aA, z, cI int32
	var f, cJ, cK, aB, aC, bg, bh, bi, bj, A, bk, bl, ab, bm, cL, r int32
	var bn, J, bo, bp, bq, br, K, aD, bs, bt, B, C, bu, bv, bw, cM int32
	var cN, D, cO, aE, cP, bx, e, cQ, cR, cS, cT, cU, ac, by, bz, cV int32
	var cW, L, bA, cX, bB, cY, cZ, c0, c1, c2, aF, ad, g, bC, bD, E int32
	var bE, N, ae, bF, bG, bH, c3, c4, h, bI, aG, c5, bJ, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, af, s, ag, dh, di, F, bK, bL int32
	var bM, dj, dk, dl, G, aH, bN, bO, aI, aJ, bP, bQ, ah, O, ai, dm int32
	var t, bR, aj, H, bS, bT, bU, bV, bW, bX, bY, aK, aL, ak, bZ, b0 int32
	var aM, aN, aO, b1, b2, b3, i, j, k, l, al, b4, b5, P, n, o int32
	var p, am, b6, b7, an, b8, b9, ca, cb, cc, cd, ce, cf, cg, u, ao int32
	var ch, ci, ap, cj, ck, Q int32
	var dn int64
	var do, dp, dq, R, I, dr, ds float64
	_, _, _ = ct, cx, cA
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aP = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	dn = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dn
	if l3 == 0 {
		goto z
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto j
	}
	if aq == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 58296
	cx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto Y
	}
	a1 = v + 6388
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if l2 < 1 {
		goto aa
	}
	a2 = 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	if l2 < 1 {
		goto ac
	}
	a3 = v + 27185
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, v+122245, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	a6 = m.G1
	Fn9512(m, a6+58278, 284, a6+2533)
	a = m.M
	Q = 0
e:
	m.G0 = b + 96
	return Q
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cC = m.G25
	if a9 != cC {
		goto ae
	}
	do = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = do
D:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto E
	}
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto E
	}
	cF = m.G17
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn9655(m, Y, cG)
	a = m.M
	if cH != 0 {
		goto af
	}
	B = 290
	C = 0
c:
	bu = B
	bv = C
	bw = 0
ag:
	Fn9657(m, Y, x, y, w)
	a = m.M
	i = bu
	j = bv
	k = 0
	l = bw
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if al == 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		P = i
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = i
	n = j
	o = k
	p = l
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	cg = m.G1
	Fn9512(m, cg+58278, P, cg+2533)
	a = m.M
	u = 0
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		Q = u
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Q = u
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Q = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Q = u
	goto e
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aj:
	cB = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	w = cB
	x = az
	y = q
	goto C
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	aZ = b + 60
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ax = cv
ak:
	q = *(*int32)(unsafe.Add(a, uint32(ax)))
	if q == 0 {
		goto al
	}
	cw = m.G5
	if q != cw {
		goto ah
	}
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a0 != 0 {
		ax = a0
		goto ak
	}
	ay = 0
	w = ay
	x = ay
	y = ay
	goto C
z:
	switch l2 + -1 {
	case 0:
		au = 0
		goto F
	case 1:
		goto am
	default:
		goto X
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
A:
	cn = m.G1
	co = Fn9645(m, l3, l1+l2<<2, b+56, b+72, l2, aq, cn+58296)
	a = m.M
	if co < 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS != 0 {
		at = aS
		goto an
	}
	cp = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[320])))
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	at = S
an:
	if l2 != 0 {
		c = at
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cq != 0 {
		c = at
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122704
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, T+122245, b+32)
	a = m.M
	goto j
B:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	goto A
W:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto B
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if au != 0 {
		c = au
		goto h
	}
	cu = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[320])))
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	c = W
	goto h
am:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	au = V
	goto F
Y:
	a1 = v + 6849
	goto Z
aa:
	a2 = 1
	goto ab
ac:
	a3 = v + 122704
	goto ad
ae:
	cD = m.G24
	if a9 == cD {
		dp = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = dp
		goto D
	}
	dq = Fn9694(m, X)
	a = m.M
	R = dq
	goto D
G:
	i = b1
	j = b2
	k = 0
	l = b3
	goto f
s:
	b1 = aN
	b2 = 0
	b3 = aO
	goto G
t:
	aN = aM
	aO = 0
	goto s
au:
	cM = m.G5
	cN = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[321])))
	if d == cM {
		goto H
	}
	cO = m.G5
	if D == cO {
		goto H
	}
	if D == d {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(aE) {
		goto av
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_ge(I, base.F64_convert_i32_s(cP*(1-aE&3))) != 0 {
		goto b
	}
	g = 0
a:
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
	if g == 0 {
		goto aw
	}
	E = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	bE = 294
	if E == 0 {
		aM = bE
		goto t
	}
	N = m.Env.PyNumber_TrueDivide(m, E, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	ae = 0
	if N == ae {
		i = bE
		j = ae
		k = ae
		l = ae
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		u = N
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		u = N
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = N
	goto q
af:
	aA = m.G1
	Fn9512(m, aA+58278, 290, aA+2533)
	a = m.M
	Fn9656(m, Y, b+92, b+88, b+84)
	a = m.M
	z = 292
	cI = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[322])))
	f = Fn9498(m, cI)
	a = m.M
	if f != 0 {
		goto ax
	}
	B = z
	C = 0
	goto c
E:
	if x == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if w == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	d = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aa = 293
	if d != 0 {
		goto au
	}
	aM = aa
	goto t
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cK = m.G27
	if cJ == cK {
		goto ay
	}
	A = f
	bk = aZ
	bl = -2147483648
	ab = 0
az:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	bm = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[324])))
	if r == 0 {
		bu = z
		bv = A
		bw = ab
		goto ag
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bn + 1
aA:
	J = m.Env.PyObject_Vectorcall(m, A, bk, bl, r)
	a = m.M
	Fn9478(m, ab)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	K = 0
	if J == K {
		B = z
		C = K
		goto c
	}
	aD = 0
	Fn9550(m, J, aD, aD, aD)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		B = z
		C = K
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		B = z
		C = K
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	B = z
	C = K
	goto c
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto L
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	A = aB
	bk = b + 56
	bl = 1
	ab = aC
	goto az
aD:
	ak = 0
	Fn9550(m, H, ak, ak, ak)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aN = ag
	aO = ak
	goto s
x:
	b1 = aK
	b2 = aL
	b3 = 0
	goto G
N:
	ad = 0
	if aF < ad {
		i = aa
		j = ad
		k = ad
		l = ad
		goto f
	}
	g = aF
	goto a
O:
	c1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	c2 = Fn9695(m, c1)
	a = m.M
	aF = c2
	goto N
b:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = m.G25
	if bB != cY {
		goto aE
	}
	dr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ds = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(dr, ds) == 0 {
		goto aF
	}
	g = 1
	goto a
i:
	bA = 0
	if L < bA {
		aK = aa
		aL = bA
		goto x
	}
	if L != 0 {
		goto aG
	}
	g = 0
	goto a
H:
	cV = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	cW = Fn9695(m, cV)
	a = m.M
	L = cW
	goto i
av:
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_ge(I, float64(0)) != 0 {
		goto b
	}
	g = 0
	goto a
aH:
	bx = aE & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aI
	}
	if 1 < uint32(bx) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		g = 0
		goto a
	}
aJ:
	e = m.Env.PyObject_RichCompare(m, D, d, int32(1))
	a = m.M
	if e == 0 {
		aM = aa
		goto t
	}
	cQ = m.G22
	if e == cQ {
		goto P
	}
	cR = m.G21
	if e == cR {
		goto P
	}
	cS = m.G5
	if e != cS {
		goto aK
	}
P:
	cT = m.G22
	ac = base.B2i32(e == cT)
aL:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		L = ac
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		L = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = ac
	goto i
aI:
	if bx == 0 {
		g = 0
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	ac = cU
	goto aL
aG:
	cX = m.G5
	if d == cX {
		goto O
	}
	goto b
aF:
	g = 0
	goto a
aE:
	cZ = m.G24
	if bB != cZ {
		goto O
	}
	c0 = Fn9696(m, d, c)
	a = m.M
	aF = c0
	goto N
aw:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[322])))
	h = Fn9498(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if h == 0 {
		bI = 0
		P = 296
		n = bI
		o = bH
		p = bI
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = m.G26
	if aG != c5 {
		goto aM
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		s = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	s = c
Q:
	ag = 296
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[325])))
	F = m.Env.PyUnicode_Concat(m, di, s)
	a = m.M
	if F != 0 {
		goto aN
	}
	bK = 0
	i = ag
	j = bK
	k = s
	l = bK
	goto f
aM:
	c6 = m.G24
	if aG != c6 {
		goto aO
	}
	c7 = m.G24
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	af = c9
R:
	if af != 0 {
		s = af
		goto Q
	}
	aN = 296
	aO = 0
	goto s
aO:
	da = m.G25
	if aG == da {
		db = m.G25
		dc = *(*int32)(unsafe.Add(a, uint32(db)+44))
		dd = m.T0[dc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		af = dd
		goto R
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[326])))
	dg = m.Env.PyObject_Format(m, c, df)
	a = m.M
	af = dg
	goto R
aN:
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G27
	if dj == dk {
		goto aP
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = -2147483648
	O = dl
	ai = aZ
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	dm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[324])))
	if t == 0 {
		aK = ag
		aL = F
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bR + 1
aQ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	H = m.Env.PyObject_Vectorcall(m, aj, ai, ah, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	Fn9478(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	bW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bW {
		goto V
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bX
	if bX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if H != 0 {
		goto aD
	}
	aK = ag
	aL = bY
	goto x
aP:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bN {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bN + 1
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bO {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bO + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	aI = 1
	aJ = b + 56
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		ah = aI
		O = G
		ai = aJ
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ah = aI
	O = G
	ai = aJ
	goto y
}
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, cj, b, d, ao, ap, e, aq, ar, ck, V, W, as, at, au, cl int32
	var cm, f, av, aw, ax, ay, az, aA, aB, aC, aD, aE, G, aF, H, cn int32
	var co, cp, g, X, aG, cq, Y, cr, A, aH, aI, cs, ct, cu, Z, k int32
	var cv, aJ, cw, aK, cx, cy, w, cz, cA, I, J, aL, aM, aN, aO, aP int32
	var B, x, aQ, cB, aR, h, aS, aT, aU, aV, aW, aX, aY, cC, aZ, a0 int32
	var o, cD, a1, a2, a3, c, cE, a4, a5, p, a6, a7, a8, K, cF, q int32
	var a9, cG, L, aa, ba, bb, bc, bd, C, y, be, bf, ab, D, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, E, cH, ac, r, cI, bp, ad, bq, ae int32
	var br, cJ, N, s, t, cK, bs, cL, bt, cM, cN, i, af, u, cO, bu int32
	var cP, cQ, ag, cR, cS, cT, cU, bv, ah, bw, ai, aj, ak, F, j, bx int32
	var by, bz, bA, cV, cW, cX, cY, cZ, al, bB, bC, c0, am, c1, c2, bD int32
	var bE, bF, bG, bH, c3, c4, O, bI, bJ, bK, bL, bM, P, an, bN, bO int32
	var bP, bQ, bR, bS, c5, bT, c6, bU, c7, c8, c9, bV, da, db, dc, dd int32
	var z, bW, bX, bY, bZ, Q, b0, b1, R, b2, b3, S, b4, b5, b6, l int32
	var T, b7, b8, b9, ca, cb, cc, cd, U, de, df, dg, ce, cf, cg, ch int32
	var ci, v int32
	var dh int64
	_, _ = cp, dg
	n = 0
	cj = m.G0
	b = cj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == n {
		v = n
		goto c
	}
	ao = 1
	if ao < l2 {
		goto Q
	}
	ap = ao
R:
	e = m.Env.PyTuple_FromArray(m, l1+4, ap+-1)
	a = m.M
	if e != 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		v = n
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		cd = n
		goto s
	}
	v = n
c:
	m.G0 = b + 80
	return v
b:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto t
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto u
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ci = m.G1
	Fn9830(m, ci+100419, 258, ci+2063)
	a = m.M
	v = n
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 122704
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, U+122245, b+32)
	a = m.M
	goto b
s:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = cd
	goto c
S:
	ck = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dh
	if l3 == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto w
	}
	if l2 == 0 {
		goto T
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
T:
	at = 1
	if l2 < at {
		goto V
	}
	au = at
W:
	cl = m.G1
	cm = Fn9948(m, l3, l1+l2<<2, b+56, d, b+52, au, V, cl+102021, 1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cm < 0 {
		goto X
	}
	if 0 < l2 {
		g = f
		goto f
	}
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto Y
	}
	aw = l2
	ax = av
Z:
	if f == 0 {
		goto v
	}
	ay = aw + 1
	az = ax + -1
	if az != 0 {
		aw = ay
		ax = az
		goto Z
	}
	aA = ay
Y:
	if uint32(l2+6) < 7 {
		g = f
		goto f
	}
	aB = aA + -1
aa:
	if f == 0 {
		goto v
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto aa
	}
	g = f
f:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	aG = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[328])))
	Y = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[329])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if A == X {
		goto ab
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	k = A
ad:
	cv = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[330])))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aK == 0 {
		goto ae
	}
	cx = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	w = cx
af:
	if w == 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = m.G27
	if cz == cA {
		goto ag
	}
	aP = b + 60
	B = k
	x = 0
	aQ = -2147483646
ah:
	cB = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aR = 0
	h = Fn9827(m, B, aP, aQ, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	if x == aR {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	if h == aY {
		goto a
	}
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[331])))
	o = m.Env.X_PyType_Lookup(m, aZ, a0)
	a = m.M
	if o == 0 {
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cD)+136))
	if a1 != 0 {
		goto aj
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		c = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a2 + 1
	c = o
z:
	cE = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[332])))
	p = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if p == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+136))
	if a7 != 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = p
	a9 = a6
an:
	cG = m.G27
	if a9 == cG {
		goto ao
	}
	C = q
	y = 0
	be = b + 60
	bf = -2147483648
ap:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	D = Fn9827(m, C, be, bf, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	if y == ab {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	if D == bk {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ac = cH
aq:
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if r == 0 {
		goto ar
	}
	cI = m.G5
	if r != cI {
		goto as
	}
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bp != 0 {
		ac = bp
		goto aq
	}
	ad = 0
	N = ad
	s = ad
	t = ad
at:
	cK = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[330])))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bt == 0 {
		goto au
	}
	cM = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, g, bs)
	a = m.M
	i = cM
av:
	af = 0
	if i == af {
		ah = af
		goto j
	}
	u = m.Env.PyDict_Copy(m, d)
	a = m.M
	if u == 0 {
		ah = af
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cO)+64))
	if bu == 0 {
		goto aw
	}
	cP = m.G1
	cQ = m.Env.Py_EnterRecursiveCall(m, cP+12537)
	a = m.M
	if cQ != 0 {
		goto e
	}
	ag = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, i, e, u)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ag == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	O = ag
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(E)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = N
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	if P == an {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	if s == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	c5 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[333])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if bU != 0 {
		goto az
	}
	c7 = m.Env.PyObject_Call(m, c, bT, int32(0))
	a = m.M
	z = c7
F:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto G
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if z == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		l = O
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		l = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = O
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto H
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		v = l
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		v = l
		goto c
	}
	cd = l
	goto s
Q:
	ap = l2
	goto R
w:
	if l2 < 1 {
		goto aA
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto f
V:
	au = l2
	goto W
X:
	if f == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 122704
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, H+122245, b)
	a = m.M
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	b6 = m.G1
	Fn9830(m, b6+100419, 259, b6+2063)
	a = m.M
	l = 0
	goto d
ab:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto I
	}
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aI, ct)
	a = m.M
	if cu != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto a
I:
	Z = Fn9836(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	if Z == 0 {
		goto a
	}
	k = Z
	goto ad
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	cy = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	w = cy
	goto af
ag:
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aL + 1
aD:
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aM {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aM + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto J
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	aP = b + 56
	B = J
	x = I
	aQ = 3
	goto ah
ai:
	c3 = m.G4
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	m.Env.PyErr_SetObject(m, c4, a0)
	a = m.M
	goto a
aj:
	a3 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, o, h, aZ)
	a = m.M
	if a3 == 0 {
		goto a
	}
	c = a3
	goto z
aF:
	Fn9801(m, ai)
	a = m.M
	Fn9801(m, aj)
	a = m.M
	Fn9801(m, ak)
	a = m.M
	Fn9818(m, E, s, N, t)
	a = m.M
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		l = bF
		goto d
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	l = bH
	goto d
i:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	c1 = m.G4
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	m.Env.PyErr_SetObject(m, c2, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto i
al:
	K = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, p, h, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	if K == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	q = K
	a9 = cF
	goto an
ao:
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ba {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ba + 1
aG:
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	C = L
	y = aa
	be = b + 56
	bf = 1
	goto ap
as:
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bq + 1
aI:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
aJ:
	cJ = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	N = r
	s = ae
	t = cJ
	goto at
au:
	cN = m.Env.PyObject_GetAttr(m, g, bs)
	a = m.M
	i = cN
	goto av
j:
	Fn9801(m, i)
	a = m.M
	Fn9801(m, ah)
	a = m.M
	bw = m.G1
	Fn9830(m, bw+100419, 260, bw+2063)
	a = m.M
	Fn9964(m, E, b+72, b+68, b+76)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == 0 {
		goto r
	}
	j = Fn9868(m, c, F, 0)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if j == 0 {
		goto r
	}
	cV = m.G22
	if j == cV {
		goto N
	}
	cW = m.G21
	if j == cW {
		goto N
	}
	cX = m.G5
	if j != cX {
		goto aK
	}
N:
	cY = m.G22
	al = base.B2i32(j == cY)
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if al < 0 {
		goto r
	}
	if al != 0 {
		goto aF
	}
	c0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9835(m, c0, ai, aj, ak)
	a = m.M
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
r:
	Fn9818(m, E, s, N, t)
	a = m.M
	goto a
e:
	ah = u
	goto j
aw:
	bv = m.Env.PyObject_Call(m, i, e, u)
	a = m.M
	if bv != 0 {
		O = bv
		goto ay
	}
	goto e
ax:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR != 0 {
		goto e
	}
	cS = m.G1
	cT = m.G16
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+50997)
	a = m.M
	goto e
aK:
	cZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	al = cZ
	goto aL
az:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+12537)
	a = m.M
	if c9 != 0 {
		goto P
	}
	bV = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bV != 0 {
		z = bV
		goto F
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto P
	}
	db = m.G1
	dc = m.G16
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+50997)
	a = m.M
P:
	z = 0
	goto F
}
