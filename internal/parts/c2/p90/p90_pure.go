//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p89"
	"unsafe"
)

func Fn2350(m *base.Module, l0 int32) int32 {
	a := m.M
	var cc, b, cd, ao, ce, cf, cg, ap, aq, O, W, ar, as, at, au, av int32
	var aw, X, ch, ci, cj, ck, Y, ax, Z, ay, cl, az, aa, cm, aA, cn int32
	var aB, aC, aD, aE, ab, aF, aG, ac, P, ad, ae, aH, co, aI, aJ, Q int32
	var cp, R, cq, aK, aL, aM, aN, aO, af, ag, cr, cs, ct, aP, cu, aQ int32
	var J, aR, aS, aT, aU, cv, cw, aV, cx, cy, cz, cA, ah, cB, cC, cD int32
	var cE, ai, cF, cG, aW, cH, cI, k, aj, cJ, cK, cL, aX, cM, v, cN int32
	var p, aY, cO, aZ, w, cP, cQ, cR, a0, a1, a2, a3, a4, cS, cT, q int32
	var a5, cU, a6, x, cV, cW, cX, a7, a8, a9, ba, S, cY, cZ, c0, c1 int32
	var e, ak, bb, bc, y, bd, z, c2, c3, c4, be, bf, A, c5, c6, c7 int32
	var bg, bh, B, c8, c9, da, bi, bj, bk, bl, db, dc, j, dd, de, df int32
	var dg, bm, bn, bo, bp, bq, br, dh, di, r, bs, dj, bt, C, dk, dl int32
	var dm, bu, bv, bw, bx, by, dn, do, s, bz, dp, bA, D, dq, dr, ds int32
	var bB, bC, bD, bE, dt, du, E, dv, dw, F, bF, bG, bH, dx, dy, dz int32
	var bI, bJ, dA, dB, G, dC, dD, K, H, bK, bL, bM, bN, bO, dE, dF int32
	var dG, bP, bQ, f, T, bR, dH, dI, dJ, bS, dK, dL, dM, bT, dN, dO int32
	var dP, U, dQ, dR, dS, dT, o, dU, L, bU, dV, dW, dX, bV, bW, I int32
	var bX, dY, dZ, d0, bY, bZ, N, al, b0, b1, t, u, g, h, i, b2 int32
	var b3, l, n, b4, b5, b6, c, d, d1, b7, d2, d3, am, b8, V, d4 int32
	var b9, ca, d5, d6, d7, d8, d9, ea, cb, an int32
	_, _ = cl, dU
	cc = m.G0
	b = cc - 256
	m.G0 = b
	cd = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[0])))
	if ao == 0 {
		goto I
	}
	if ao != l0 {
		goto J
	}
	an = 0
i:
	m.G0 = b + 256
	return an
I:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
K:
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[1]))) = O
	W = 0
	if O != 0 {
		goto L
	}
	c = W
	d = 1
a:
	d1 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[0])))
	if b7 == 0 {
		goto M
	}
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	if c^1|base.B2i32(d3 == 0) != 0 {
		V = b7
		goto N
	}
	am = m.G1
	Fn2361(m, am+18489, d, am+1653)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	if b8 == 0 {
		goto c
	}
	V = b8
N:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[0]))) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
c:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[0])))
	if ea != 0 {
		goto O
	}
	cb = -1
P:
	an = cb
	goto i
J:
	ce = m.G1
	cf = m.G6
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+117214)
	a = m.M
	an = -1
	goto i
L:
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
Q:
	as = m.G1
	at = m.Env.PyImport_AddModuleRef(m, as+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2]))) = at
	if at == 0 {
		c = W
		d = 1
		goto a
	}
	au = m.G1
	av = m.Env.PyImport_AddModuleRef(m, au+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3]))) = av
	if av == 0 {
		c = W
		d = 1
		goto a
	}
	aw = 0
	X = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	ci = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	cj = m.Env.PyObject_SetAttrString(m, ch, X+93996, ci)
	a = m.M
	if !(aw <= cj) {
		c = aw
		d = 1
		goto a
	}
	ck = m.G7
	Y = *(*int32)(unsafe.Add(a, uint32(ck)))
	if Y&-65536 == 51314688 {
		goto R
	}
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(Y) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(Y)>>(uint(ax)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z + 18494
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z + 53884
	ay = b + 48
	cl = m.Env.PyOS_snprintf(m, ay, int32(200), Z+71310, b+ax)
	a = m.M
	az = 1
	aa = 0
	cm = m.Env.PyErr_WarnEx(m, aa, ay, az)
	a = m.M
	if cm < aa {
		c = aa
		d = az
		goto a
	}
R:
	aA = 0
	cn = m.G1
	aB = m.Env.PyTuple_New(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[4]))) = aB
	if aB == 0 {
		c = aA
		d = 1
		goto a
	}
	aC = 0
	aD = m.G1
	aE = m.Env.PyBytes_FromStringAndSize(m, aD+122704, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5]))) = aE
	if aE == 0 {
		c = aC
		d = 1
		goto a
	}
	ab = 0
	aF = m.G1
	aG = m.Env.PyUnicode_FromStringAndSize(m, aF+122704, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))) = aG
	if aG == ab {
		c = ab
		d = 1
		goto a
	}
	ac = 0
	P = ac
	ad = ac
	ae = ac
S:
	aH = m.G1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aH+216368+P))))
	aI = co & 63
	aJ = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, aH+216576+ad, aI, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	if Q == aJ {
		R = Q
		goto j
	}
	if uint32(ae) < 4 {
		R = Q
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = cp
j:
	if R != 0 {
		goto T
	}
	c = 0
	d = 1
	goto a
U:
	aM = m.G1
	aN = m.Env.PyBytes_FromStringAndSize(m, aM+216576+aK, int32(117))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7]))) = aN
	aO = 1
	af = 0
	if aN == af {
		c = af
		d = aO
		goto a
	}
	ag = 96
V:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr+915300+ag)))
	ct = m.Env.PyObject_Hash(m, cs)
	a = m.M
	if ct == -1 {
		c = af
		d = aO
		goto a
	}
	aP = ag + 4
	if aP != 300 {
		ag = aP
		goto V
	}
	cu = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	aQ = 1
	J = m.Env.PyTuple_Pack(m, aQ, b)
	a = m.M
	if J == 0 {
		goto W
	}
	aR = m.G1
	aS = Fn2351(m, 0, aR+764368, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[8]))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		aV = aS
		goto X
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[8])))
	aV = cw
X:
	if aV != 0 {
		goto k
	}
W:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto k
	}
	c = aQ
	d = 1
	goto a
T:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq+915300+P+96))) = R
	aK = ad + aI
	aL = ae + 1
	if aL != 50 {
		P = P + 4
		ad = aK
		ae = aL
		goto S
	}
	goto U
k:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto d
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[9])))
	if cA == 0 {
		goto Z
	}
	ah = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
	cE = m.Env.PyObject_SetAttr(m, cB, cC, cD)
	a = m.M
	if cE < 0 {
		goto d
	}
Z:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto d
	}
	cF = m.G1
	cG = m.Env.PyDict_GetItemString(m, ai, cF+18494)
	a = m.M
	if cG != 0 {
		goto aa
	}
	aW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[0])))
	cI = m.Env.PyDict_SetItemString(m, ai, aW+18494, cH)
	a = m.M
	if cI < 0 {
		goto d
	}
aa:
	k = m.G1
	aj = m.G9
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = k + 915592
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = k + 915560
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = k + 915512
	cJ = Fn2352(m)
	a = m.M
	if cJ < 0 {
		goto d
	}
	cK = Fn2353(m)
	a = m.M
	if cK < 0 {
		goto d
	}
	cL = Fn2354(m)
	a = m.M
	if cL < 0 {
		goto d
	}
	aX = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	v = 1
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[19])))
	p = Fn2355(m, cN, b+48, v)
	a = m.M
	if p != 0 {
		goto ab
	}
	c = v
	d = 4
	goto a
d:
	b6 = 1
	c = b6
	d = b6
	goto a
ab:
	aY = 4
	cO = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[18])))
	w = Fn2356(m, p, aZ)
	a = m.M
	if w == 0 {
		t = p
		u = aY
		goto e
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	cR = m.Env.PyDict_SetItem(m, cQ, aZ, w)
	a = m.M
	if cR < 0 {
		g = p
		h = aY
		i = w
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	a4 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[21])))
	q = Fn2355(m, cT, b+48, 1)
	a = m.M
	if q != 0 {
		goto ac
	}
	c = 1
	d = 5
	goto a
f:
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		c = v
		d = l
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		c = v
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = v
	d = l
	goto a
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		c = v
		d = h
		goto a
	}
	l = h
	n = i
	goto f
e:
	g = t
	h = u
	i = 0
	goto b
ac:
	a5 = 5
	cU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[20])))
	x = Fn2356(m, q, a6)
	a = m.M
	if x == 0 {
		t = q
		u = a5
		goto e
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	cX = m.Env.PyDict_SetItem(m, cW, a6, x)
	a = m.M
	if cX < 0 {
		g = q
		h = a5
		i = x
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	S = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	e = Fn2355(m, c1, b+48, 3)
	a = m.M
	if e == 0 {
		c = 1
		d = 6
		goto a
	}
	ak = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	y = 6
	bd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	z = Fn2356(m, e, bd)
	a = m.M
	if z == 0 {
		t = e
		u = y
		goto e
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	c4 = m.Env.PyDict_SetItem(m, c3, bd, z)
	a = m.M
	if c4 < 0 {
		g = e
		h = y
		i = z
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	A = Fn2356(m, e, bc)
	a = m.M
	if A == 0 {
		t = e
		u = y
		goto e
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	c7 = m.Env.PyDict_SetItem(m, c6, bc, A)
	a = m.M
	if c7 < 0 {
		g = e
		h = y
		i = A
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	B = Fn2356(m, e, bb)
	a = m.M
	if B == 0 {
		t = e
		u = y
		goto e
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[1])))
	da = m.Env.PyDict_SetItem(m, c9, bb, B)
	a = m.M
	if da < 0 {
		g = e
		h = y
		i = B
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[22])))
	j = Fn2357(m, dc)
	a = m.M
	if j == 0 {
		c = 1
		d = 8
		goto a
	}
	dd = m.G22
	if j == dd {
		goto u
	}
	de = m.G21
	if j == de {
		goto u
	}
	df = m.G5
	if j != df {
		goto ad
	}
u:
	dg = m.G22
	bo = base.B2i32(j == dg)
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if bo == 0 {
		goto g
	}
	br = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[27])))
	r = Fn2355(m, di, b+48, 1)
	a = m.M
	if r != 0 {
		goto af
	}
	c = 1
	d = 9
	goto a
ad:
	bm = 0
	bn = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bm <= bn {
		bo = bn
		goto ae
	}
	g = j
	h = 8
	i = bm
	goto b
g:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[23])))
	E = Fn2357(m, du)
	a = m.M
	if E != 0 {
		goto ag
	}
	c = 1
	d = 12
	goto a
af:
	bs = 9
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	C = Fn2356(m, r, bt)
	a = m.M
	if C == 0 {
		t = r
		u = bs
		goto e
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	dm = m.Env.PyDict_SetItem(m, dl, bt, C)
	a = m.M
	if dm < 0 {
		g = r
		h = bs
		i = C
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto w
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto x
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bx
	if bx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	by = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[29])))
	s = Fn2355(m, do, b+48, 1)
	a = m.M
	if s == 0 {
		c = 1
		d = 10
		goto a
	}
	bz = 10
	dp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[28])))
	D = Fn2356(m, s, bA)
	a = m.M
	if D == 0 {
		t = s
		u = bz
		goto e
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	ds = m.Env.PyDict_SetItem(m, dr, bA, D)
	a = m.M
	if ds < 0 {
		g = s
		h = bz
		i = D
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
ag:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[30])))
	F = Fn2358(m, E, dw)
	a = m.M
	if F == 0 {
		g = E
		h = 12
		i = 0
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	bH = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[1])))
	dy = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[31])))
	dz = m.Env.PyDict_SetItem(m, dx, dy, F)
	a = m.M
	if !(0 <= dz) {
		l = 12
		n = F
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[18])))
	G = Fn2357(m, dB)
	a = m.M
	if G == 0 {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[10])))
	K = Fn2357(m, dD)
	a = m.M
	if K != 0 {
		goto ah
	}
	N = G
	al = 14
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b0 {
		goto D
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b1
	if b1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c = 1
	d = al
	goto a
B:
	c = 1
	d = 14
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	H = Fn2359(m, G, b+52, -2147483647)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if H == 0 {
		goto B
	}
	bO = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[1])))
	dF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	dG = m.Env.PyDict_SetItem(m, dE, dF, H)
	a = m.M
	if !(0 <= dG) {
		l = 14
		n = H
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		goto G
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	if bQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		c = 1
		d = 17
		goto a
	}
	T = 17
	bR = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[33])))
	dI = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[34])))
	dJ = m.Env.PyDict_SetItem(m, f, dH, dI)
	a = m.M
	if dJ < 0 {
		l = T
		n = f
		goto f
	}
	bS = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34])))
	dM = m.Env.PyDict_SetItem(m, f, dK, dL)
	a = m.M
	if dM < 0 {
		l = T
		n = f
		goto f
	}
	bT = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[36])))
	dO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[31])))
	dP = m.Env.PyDict_SetItem(m, f, dN, dO)
	a = m.M
	if dP < 0 {
		l = T
		n = f
		goto f
	}
	U = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[37])))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	o = Fn2360(m, dQ, dR, dS, dT)
	a = m.M
	if o == 0 {
		l = T
		n = f
		goto f
	}
	dU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = f
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 1
	if L == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	bU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[1])))
	dW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[37])))
	dX = m.Env.PyDict_SetItem(m, dV, dW, o)
	a = m.M
	if !(0 <= dX) {
		N = o
		al = 17
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto H
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bW
	if bW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		goto d
	}
	bX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[1])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, I)
	a = m.M
	if !(0 <= d0) {
		N = I
		al = 1
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto c
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
M:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		goto c
	}
	d6 = m.G1
	d7 = m.G3
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+18489)
	a = m.M
	goto c
O:
	cb = 0
	goto P
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aJ, cC, T, aK, ar, aL, as, aM, at, cD, cE, au, aN, av int32
	var aO, U, cF, cG, cH, aw, cI, cJ, aP, ax, ay, aQ, cK, aR, aS, az int32
	var B, C, cL, cM, cN, cO, aT, n, e, aU, aV, cP, cQ, f, aW, aX int32
	var aY, cR, aZ, L, cS, aA, r, cT, a0, aB, a1, aC, a2, cU, s, g int32
	var h, a3, a4, cV, cW, t, a5, a6, cX, a7, a8, a9, ba, bb, bc, bd int32
	var be, cY, bf, cZ, V, W, u, o, c0, bg, c1, c2, c3, c4, c5, aD int32
	var c6, bh, bi, aE, c7, bj, aF, bk, c8, c9, aG, da, bl, db, dc, i int32
	var bm, bn, dd, bo, bp, bq, de, df, N, br, aH, bs, bt, bu, dg, X int32
	var bv, bw, bx, Y, by, bz, bA, Z, bB, bC, bD, aa, bE, bF, bG, bH int32
	var bI, bJ, bK, D, E, bL, ab, bM, bN, bO, bP, bQ, bR, bS, bT, c int32
	var dh, bU, di, bV, dj, dk, v, dl, dm, bW, dn, bX, do, dp, p, dq int32
	var dr, d, bY, bZ, b0, b1, ds, dt, du, dv, dw, b2, b3, w, b4, dx int32
	var b5, dy, b6, dz, dA, q, dB, dC, b7, dD, b8, dE, dF, x, dG, j int32
	var dH, b9, ca, cb, cc, O, P, cd, ce, F, G, H, I, cf, ac, ad int32
	var ae, af, ag, cg, ch, y, k, J, K, ah, ci, cj, ai, ck, cl, cm int32
	var cn, dI, aI, aj, ak, al, co, cp, z, A, l, cq, cr, am, cs, ct int32
	var an, cu, cv, Q, ao, dJ, dK, dL, ap, cw, cx, aq, cy, cz, cA, R int32
	var S int32
	var dM int64
	_, _ = cH, dL
	cB = m.G0
	b = cB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	dM = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	if l3 == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto f
	}
	if T == 0 {
		goto F
	}
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto G
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 64319
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 27185
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, U+122245, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto m
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	cA = m.G1
	Fn2709(m, cA+64306, 950, cA+4148)
	a = m.M
	R = 0
	S = b
h:
	m.G0 = S + 96
	return R
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cw {
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cx
	if cx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 64319
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 27185
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ao+122245, b+32)
	a = m.M
	goto f
V:
	Q = B + 2
	goto b
W:
	Q = B + 3
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
X:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, cQ, b+56, int32(-2147483647), aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	cR = m.G1
	if f != 0 {
		goto Y
	}
	F = 0
	G = aY
	H = 954
	I = cR + 4148
j:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cf == 0 {
		y = F
		k = G
		J = H
		K = I
		goto c
	}
	ac = cf
	ad = F
	ae = G
	af = H
	ag = I
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		y = ad
		k = ae
		J = af
		K = ag
		goto c
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		y = ad
		k = ae
		J = af
		K = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	y = ad
	k = ae
	J = af
	K = ag
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	if k == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	dI = m.G1
	Fn2709(m, dI+64306, J, K)
	a = m.M
	aI = 0
	if f == aI {
		z = y
		A = aI
		l = b
		goto q
	}
	aj = y
	ak = aI
	al = b
aa:
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < co {
		z = aj
		A = ak
		l = al
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		z = aj
		A = ak
		l = al
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	z = aj
	A = ak
	l = al
q:
	if z == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if am == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if an == 0 {
		R = A
		S = l
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cu {
		R = A
		S = l
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cv
	if cv != 0 {
		R = A
		S = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = A
	S = l
	goto h
I:
	aP = (2 - l2) & 3
	if aP == 0 {
		az = l2
		goto ab
	}
	ax = l2
	ay = b + 72 + l2<<2
	aQ = aP
ac:
	cK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cK == 0 {
		Q = ax
		goto b
	}
	aR = ax + 1
	aS = aQ + -1
	if aS != 0 {
		ax = aR
		ay = ay + 4
		aQ = aS
		goto ac
	}
	az = aR
ab:
	if uint32(l2+1) < 3 {
		goto i
	}
	B = az
	C = b + 72 + az<<2
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	if cL == 0 {
		Q = B
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cM != 0 {
		goto ae
	}
	Q = B + 1
	goto b
S:
	aw = 0
	cI = m.G1
	cJ = Fn2835(m, l3, aK, b+56, aw, b+72, l2, T, cI+64319, aw)
	a = m.M
	if cJ < aw {
		goto f
	}
	goto I
F:
	if l2 != 2 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aN {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aN + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aO {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aO + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto i
G:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	at = 0
	cD = m.G1
	cE = Fn2835(m, l3, aK, b+56, at, b+72, l2, T, cD+64319, at)
	a = m.M
	if cE < at {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto I
T:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aL + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	goto G
ae:
	cN = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cN == 0 {
		goto V
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cO == 0 {
		goto W
	}
	aT = B + 4
	if aT != 2 {
		B = aT
		C = C + 16
		goto ad
	}
	goto i
Y:
	if f != 0 {
		goto aj
	}
	aZ = 954
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aA = cS
al:
	r = *(*int32)(unsafe.Add(a, uint32(aA)))
	if r == 0 {
		goto am
	}
	cT = m.G5
	if r != cT {
		goto an
	}
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if a0 != 0 {
		aA = a0
		goto al
	}
	aB = 0
	s = aB
	g = aB
	h = aB
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a3 + 1
ap:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	t = m.Env.PyObject_VectorcallMethod(m, cW, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	cX = m.G1
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	if t == a7 {
		goto aq
	}
	if g == 0 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if h == 0 {
		c = t
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		c = t
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		c = t
		goto a
	}
	bT = t
ar:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = bT
a:
	dh = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[44])))
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if bV == 0 {
		goto as
	}
	dj = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, f, bU)
	a = m.M
	v = dj
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	dl = m.G1
	if v != 0 {
		goto au
	}
	cd = 959
	ce = dl + 4148
av:
	F = c
	G = 0
	H = cd
	I = ce
	goto j
aj:
	aZ = 0
	goto ak
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a1 + 1
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
ax:
	cU = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	g = aC
	h = cU
	goto ao
aq:
	be = 956
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cY = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(L)+88))
	cZ = m.G4
	if bf != 0 {
		goto ay
	}
	D = be
	E = cY + 4148
d:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = s
	if ab == 0 {
		goto v
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bQ = 0
	if h == bQ {
		goto x
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	F = 0
	G = bQ
	H = D
	I = E
	goto j
ay:
	if t != 0 {
		goto az
	}
	V = 956
aA:
	if t != 0 {
		goto aB
	}
	W = cX + 4148
aC:
	u = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	o = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if u == o {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c0)+84))
	if bg&67108864 == 0 {
		goto aD
	}
	c1 = Fn2726(m, u, o)
	a = m.M
	aG = c1
K:
	if aG != 0 {
		goto k
	}
	D = V
	E = W
	goto d
az:
	V = aZ
	goto aA
aB:
	W = 0
	goto aC
k:
	da = m.G1
	Fn2709(m, da+64306, V, W)
	a = m.M
	Fn2710(m, L, b+92, b+88, b+84)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, dc, b+56, int32(-2147483646), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dd = m.G1
	bo = 958
	if i != 0 {
		goto aF
	}
	D = bo
	E = dd + 4148
	goto d
aD:
	c2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto l
	}
	if -1 < bg {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if c4&1073741824 == 0 {
		goto l
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if c5&64 == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if aD == 0 {
		goto aG
	}
	c6 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if 1 <= bh {
		goto aH
	}
	D = be
	E = c6 + 4148
	goto d
l:
	c9 = m.Env.PyErr_GivenExceptionMatches(m, u, o)
	a = m.M
	aG = c9
	goto K
aG:
	aF = u
aI:
	if aF == 0 {
		goto aJ
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if bk == o {
		goto k
	}
	aF = bk
	goto aI
aH:
	bi = bh
	aE = aD + 16
aK:
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if c7 == o {
		goto k
	}
	bj = bi + -1
	if bj != 0 {
		bi = bj
		aE = aE + 4
		goto aK
	}
	D = V
	E = W
	goto d
aJ:
	c8 = m.G15
	aG = base.B2i32(o == c8)
	goto K
aF:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bp + 1
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	N = m.Env.PyObject_VectorcallMethod(m, df, b+56, int32(-2147483647), bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto y
	}
	aH = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		bt = aH
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto y
	}
	bt = bs
aM:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	dg = m.G1
	if N == 0 {
		D = bo
		E = dg + 4148
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if X == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == bx {
		goto A
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Z == bA {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = s
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	if aa == bE {
		goto C
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if h == 0 {
		c = N
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		c = N
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK == 0 {
		bT = N
		goto ar
	}
	c = N
	goto a
as:
	dk = m.Env.PyObject_GetAttr(m, f, bU)
	a = m.M
	v = dk
	goto at
au:
	dm = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[44])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bX == 0 {
		goto aN
	}
	do = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, c, bW)
	a = m.M
	p = do
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	dq = m.G1
	if p != 0 {
		goto aP
	}
	y = c
	k = 0
	J = 959
	K = dq + 4148
	goto c
aN:
	dp = m.Env.PyObject_GetAttr(m, c, bW)
	a = m.M
	p = dp
	goto aO
aP:
	dr = m.G1
	d = Fn2871(m, v, p)
	a = m.M
	if d == 0 {
		ac = p
		ad = c
		ae = 0
		af = 959
		ag = dr + 4148
		goto Z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ds = m.G22
	if d == ds {
		goto O
	}
	dt = m.G21
	if d == dt {
		goto O
	}
	du = m.G5
	if d != du {
		goto aQ
	}
O:
	dv = m.G22
	b3 = base.B2i32(d == dv)
aR:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 == 0 {
		goto aS
	}
	if 1073741823 < w {
		goto P
	}
	b4 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	dx = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[46])))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if b6 == 0 {
		goto aT
	}
	dz = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, f, b5)
	a = m.M
	q = dz
aU:
	dB = m.G1
	if q != 0 {
		goto aV
	}
	cd = 960
	ce = dB + 4148
	goto av
aQ:
	dw = m.G1
	b2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b2 {
		b3 = b2
		goto aR
	}
	F = c
	G = d
	H = 959
	I = dw + 4148
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aj = c
	ak = P
	al = b
	goto aa
aV:
	dC = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[46])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if b8 == 0 {
		goto aW
	}
	dE = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	x = dE
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	dG = m.G1
	if x != 0 {
		goto aY
	}
	y = c
	k = q
	J = 960
	K = dG + 4148
	goto c
aS:
	if 1073741823 < w {
		P = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
	if w == 1073741823 {
		P = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = d
	goto e
aT:
	dA = m.Env.PyObject_GetAttr(m, f, b5)
	a = m.M
	q = dA
	goto aU
aW:
	dF = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	x = dF
	goto aX
aY:
	j = Fn2871(m, q, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	dH = m.G1
	if j == 0 {
		F = c
		G = q
		H = 960
		I = dH + 4148
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto Q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ca
	if ca != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto R
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if O < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	P = j
	goto e
aZ:
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	if O == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto E
}
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, aw, cw, K, ax, ad, ay, ae, az, af, cx, cy, ag, aA, ah int32
	var aB, L, cz, cA, cB, ai, cC, cD, aC, aj, ak, aD, cE, aE, aF, al int32
	var v, w, cF, cG, cH, cI, aG, o, cJ, am, p, aH, aI, cK, n, aJ int32
	var cL, cM, h, aK, aL, aM, aN, an, cN, aO, aP, q, cO, aQ, aR, cP int32
	var cQ, aS, d, cR, aT, aU, r, aV, aW, aX, N, cS, s, aY, cT, O int32
	var ao, aZ, a0, a1, a2, D, x, a3, a4, ap, c, a5, a6, a7, a8, a9 int32
	var ba, bb, E, cU, aq, t, cV, bc, ar, bd, as, be, cW, P, e, f int32
	var bf, cX, cY, Q, bg, bh, bi, bj, R, bk, bl, bm, bn, bo, bp, bq int32
	var cZ, br, c0, bs, c1, bt, y, z, A, B, c2, bu, c3, c4, c5, bv int32
	var c6, c7, c8, c9, g, bw, bx, by, bz, da, db, dc, dd, de, at, bA int32
	var bB, df, au, bC, S, bD, bE, bF, bG, F, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, T, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var dg, dh, b2, di, dj, dk, dl, C, b3, b4, b5, b6, dm, dn, av, b7 int32
	var b8, u, i, j, U, b9, ca, V, cb, cc, G, H, W, cd, ce, X int32
	var cf, cg, ch, k, l, ci, cj, ck, cl, Y, cm, cn, Z, co, cp, I int32
	var aa, do, dp, dq, ab, cq, cr, ac, cs, ct, cu, J int32
	var dr int64
	_, _ = cB, dq
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aw = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	dr = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	if l3 == 0 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto E
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto F
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 22902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27185
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, L+122245, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	cu = m.G1
	Fn2709(m, cu+22889, 989, cu+4148)
	a = m.M
	J = 0
g:
	m.G0 = b + 96
	return J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab == 0 {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto f
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 22902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, aa+122245, b+32)
	a = m.M
	goto e
aa:
	I = v + 2
	goto b
ab:
	I = v + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	p = m.Env.PyMemoryView_FromObject(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p != 0 {
		goto ac
	}
	G = 994
	H = am
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	ch = m.G1
	Fn2709(m, ch+22889, G, ch+4148)
	a = m.M
	k = 0
	l = H
c:
	if p == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto m
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto n
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z == 0 {
		J = k
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		J = k
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		J = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	J = k
	goto g
G:
	aC = (2 - l2) & 3
	if aC == 0 {
		al = l2
		goto ad
	}
	aj = l2
	ak = b + 64 + l2<<2
	aD = aC
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if cE == 0 {
		I = aj
		goto b
	}
	aE = aj + 1
	aF = aD + -1
	if aF != 0 {
		aj = aE
		ak = ak + 4
		aD = aF
		goto ae
	}
	al = aE
ad:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = al
	w = b + 64 + al<<2
af:
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	if cF == 0 {
		I = v
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cG != 0 {
		goto ag
	}
	I = v + 1
	goto b
X:
	ai = 0
	cC = m.G1
	cD = Fn2835(m, l3, ax, b+72, ai, b+64, l2, K, cC+22902, ai)
	a = m.M
	if cD < ai {
		goto e
	}
	goto G
E:
	if l2 != 2 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aA + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
F:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = 0
	cx = m.G1
	cy = Fn2835(m, l3, ax, b+72, af, b+64, l2, K, cx+22902, af)
	a = m.M
	if cy < af {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto G
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	goto F
ag:
	cH = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cH == 0 {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cI == 0 {
		goto ab
	}
	aG = v + 4
	if aG != 2 {
		v = aG
		w = w + 16
		goto af
	}
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	aI = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	n = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n == 0 {
		u = o
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
am:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[51])))
	h = m.Env.PyObject_VectorcallMethod(m, cM, b+72, int32(-2147483647), n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto H
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto I
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	if h == an {
		u = an
		goto a
	}
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[52])))
	q = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if q == 0 {
		goto an
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cO)+136))
	if aQ != 0 {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		d = q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	d = q
J:
	cR = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	r = m.Env.X_PyType_Lookup(m, aT, aU)
	a = m.M
	if r == 0 {
		goto ap
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+136))
	if aW != 0 {
		goto aq
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	s = r
	aY = aV
as:
	cT = m.G27
	if aY == cT {
		goto at
	}
	D = s
	x = 0
	a3 = b + 76
	a4 = -2147483648
au:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	c = Fn2720(m, D, a3, a4, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	if x == ap {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	if c == a9 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto L
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aq = cU
av:
	t = *(*int32)(unsafe.Add(a, uint32(aq)))
	if t == 0 {
		goto aw
	}
	cV = m.G5
	if t != cV {
		goto ax
	}
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bc != 0 {
		aq = bc
		goto av
	}
	ar = 0
	P = ar
	e = ar
	f = ar
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, cY, b+72, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if Q == bi {
		goto aA
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = P
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	if R == bk {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[55])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bs != 0 {
		goto aB
	}
	c1 = m.Env.PyObject_Call(m, d, br, int32(0))
	a = m.M
	C = c1
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto O
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if C != 0 {
		goto aC
	}
	i = 0
	j = c
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if U == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
u:
	V = 995
	if i == 0 {
		G = V
		H = j
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		G = V
		H = j
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		G = V
		H = j
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = V
	H = j
	goto i
a:
	i = u
	j = 0
	goto d
ao:
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, q, h, aO)
	a = m.M
	if aS != 0 {
		d = aS
		goto J
	}
	u = 0
	goto a
an:
	cP = m.G4
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	m.Env.PyErr_SetObject(m, cQ, aP)
	a = m.M
	u = 0
	goto a
q:
	av = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b7 {
		u = av
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	if b8 != 0 {
		u = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	u = av
	goto a
ap:
	dm = m.G4
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.Env.PyErr_SetObject(m, dn, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aq:
	N = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, r, h, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	if N == 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	s = N
	aY = cS
	goto as
at:
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a0 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto P
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	D = O
	x = ao
	a3 = b + 72
	a4 = 1
	goto au
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bd {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bd + 1
aF:
	as = *(*int32)(unsafe.Add(a, uint32(t)+4))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aG:
	cW = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	P = t
	e = as
	f = cW
	goto ay
aB:
	dg = m.G1
	dh = m.Env.Py_EnterRecursiveCall(m, dg+12537)
	a = m.M
	if dh != 0 {
		goto Q
	}
	b2 = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, d, br, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b2 != 0 {
		C = b2
		goto N
	}
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di != 0 {
		goto Q
	}
	dj = m.G1
	dk = m.G16
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.Env.PyErr_SetString(m, dl, dj+50997)
	a = m.M
Q:
	C = 0
	goto N
aA:
	bt = m.G1
	Fn2709(m, bt+22889, 996, bt+4148)
	a = m.M
	Fn2710(m, E, b+84, b+92, b+88)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if B == 0 {
		goto v
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c2)+64))
	if bu != 0 {
		goto aH
	}
	c3 = m.Env.PyObject_Call(m, d, B, int32(0))
	a = m.M
	g = c3
R:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto T
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bz
	if bz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if g == 0 {
		goto v
	}
	da = m.G22
	if g == da {
		goto U
	}
	db = m.G21
	if g == db {
		goto U
	}
	dc = m.G5
	if g != dc {
		goto aI
	}
U:
	dd = m.G22
	at = base.B2i32(g == dd)
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto V
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if at < 0 {
		goto v
	}
	if at != 0 {
		goto aK
	}
	df = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2748(m, df, y, z, A)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
v:
	bC = *(*int32)(unsafe.Add(a, uint32(E)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = P
	if S == 0 {
		goto w
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		goto w
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto x
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bG
	if bG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	F = 0
	if f == F {
		i = F
		j = c
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		i = F
		j = c
		goto d
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		i = F
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = F
	j = c
	goto d
aK:
	if y == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto y
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if z == bL {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	if A == bO {
		goto A
	}
	bP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bP {
		goto A
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = P
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	if T == bS {
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto B
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto C
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto D
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		k = bZ
		l = c
		goto c
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	k = b1
	l = c
	goto c
aH:
	c4 = m.G1
	c5 = m.Env.Py_EnterRecursiveCall(m, c4+12537)
	a = m.M
	if c5 != 0 {
		goto W
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, d, B, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		g = bv
		goto R
	}
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 != 0 {
		goto W
	}
	c7 = m.G1
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	m.Env.PyErr_SetString(m, c9, c7+50997)
	a = m.M
W:
	g = 0
	goto R
aI:
	de = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	at = de
	goto aJ
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		k = Q
		l = c
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		k = Q
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = Q
	l = c
	goto c
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, b, bs, d2, am, bt, aW, bu, aX, bv, aY, d3, d4, aZ, bw, a0 int32
	var bx, an, d5, d6, d7, a1, d8, d9, by, a2, a3, bz, ea, bA, bB, a4 int32
	var I, J, eb, ec, ed, ee, bC, d, i, bD, bE, ef, eg, R, S, bF int32
	var bG, a5, a6, bH, bI, o, ao, ap, y, bJ, e, bK, bL, bM, bN, bO int32
	var bP, eh, ei, bQ, bR, aq, bS, ej, bT, a7, bU, bV, T, ek, el, em int32
	var en, a8, bW, bX, bY, eo, ep, eq, ar, bZ, a9, b0, b1, b2, ba, U int32
	var V, b3, b4, j, b5, b6, er, bb, p, W, b7, es, et, b8, b9, ca int32
	var cb, cc, cd, q, z, bc, g, ce, cf, cg, c, bd, ch, be, n, bf int32
	var h, bg, ci, as, cj, eu, ev, at, ck, cl, cm, cn, co, cp, cq, ew int32
	var ex, X, Y, cr, cs, bh, bi, ct, cu, r, au, A, av, cv, f, cw int32
	var cx, cy, cz, cA, ey, ez, cB, cC, aw, cD, eA, cE, bj, cF, cG, Z int32
	var eB, eC, eD, eE, cH, cI, cJ, eF, eG, eH, ax, cK, bk, cL, cM, cN int32
	var bl, aa, ab, cO, cP, k, cQ, cR, eI, bm, s, ac, eJ, eK, cS, cT int32
	var cU, cV, cW, B, K, cX, cY, cZ, c0, c1, c2, c3, c4, c5, eL, ay int32
	var az, aA, aB, aC, c6, c7, c8, c9, da, db, aD, dc, dd, de, df, dg int32
	var dh, di, bn, dj, eM, dk, bo, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, eN, eO, eP, aE, aF, aG, aH, aI, aJ, dv, aK, ad, ae, af, ag int32
	var ah, ai, dw, dx, dy, dz, bp, bq, dA, aL, aM, aN, aO, aP, aQ, dB int32
	var dC, dD, dE, dF, dG, dH, dI, t, u, v, w, C, dJ, br, L, N int32
	var O, P, Q, dK, dL, D, E, F, G, dM, dN, dO, dP, x, l, H int32
	var dQ, dR, aR, dS, dT, aS, dU, dV, aj, aT, eQ, eR, eS, aU, dW, dX int32
	var aV, dY, dZ, d0, ak, al int32
	var eT int64
	_, _, _, _, _, _, _ = d7, en, eq, eE, eH, eP, eS
	d1 = m.G0
	b = d1 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	bs = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2
	eT = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eT
	if l3 == 0 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto c
	}
	if am == 0 {
		goto w
	}
	bt = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto x
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 53131
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 27185
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, an+122245, b+80)
	a = m.M
d:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aV == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
k:
	d0 = m.G1
	Fn3186(m, d0+53117, 22, d0+2222)
	a = m.M
	ak = 0
	al = b
e:
	m.G0 = al + 160
	return ak
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dW {
		goto d
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dX
	if dX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT + 53131
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT + 27185
	eQ = m.G10
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_Format(m, eR, aT+122245, b+112)
	a = m.M
	goto c
ag:
	aj = I + 2
	goto b
ah:
	aj = I + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
ai:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = m.G27
	if ef == eg {
		goto ak
	}
	o = 0
	ao = -2147483647
	ap = b + 140
	y = d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	bJ = 0
	e = Fn3185(m, y, ap, ao, bJ)
	a = m.M
	if o == bJ {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if e != 0 {
		goto al
	}
	bO = m.G1
	Fn3186(m, bO+53117, 28, bO+2222)
	a = m.M
	x = 0
	l = b
	H = i
g:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto z
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dR
	if dR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+152))
	if aR == 0 {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dS {
		goto n
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dT
	if dT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+156))
	if aS == 0 {
		ak = x
		al = l
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		ak = x
		al = l
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		ak = x
		al = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ak = x
	al = l
	goto e
A:
	by = (2 - l2) & 3
	if by == 0 {
		a4 = l2
		goto am
	}
	a2 = l2
	a3 = b + 152 + l2<<2
	bz = by
an:
	ea = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ea == 0 {
		aj = a2
		goto b
	}
	bA = a2 + 1
	bB = bz + -1
	if bB != 0 {
		a2 = bA
		a3 = a3 + 4
		bz = bB
		goto an
	}
	a4 = bA
am:
	if uint32(l2+1) < 3 {
		goto f
	}
	I = a4
	J = b + 152 + a4<<2
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if eb == 0 {
		aj = I
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ec != 0 {
		goto ap
	}
	aj = I + 1
	goto b
ad:
	a1 = 0
	d8 = m.G1
	d9 = Fn3269(m, l3, bt, b+136, a1, b+152, l2, am, d8+53131, a1)
	a = m.M
	if d9 < a1 {
		goto c
	}
	goto A
w:
	if l2 != 2 {
		goto af
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bx + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	goto f
x:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bv + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	aY = 0
	d3 = m.G1
	d4 = Fn3269(m, l3, bt, b+136, aY, b+152, l2, am, d3+53131, aY)
	a = m.M
	if d4 < aY {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	goto x
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if ed == 0 {
		goto ag
	}
	ee = *(*int32)(unsafe.Add(a, uint32(J+12)))
	if ee == 0 {
		goto ah
	}
	bC = I + 4
	if bC != 2 {
		I = bC
		J = J + 16
		goto ao
	}
	goto f
ak:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bF + 1
au:
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bG + 1
av:
	a5 = 2
	a6 = b + 136
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		o = S
		ao = a5
		ap = a6
		y = R
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		o = S
		ao = a5
		ap = a6
		y = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = S
	ao = a5
	ap = a6
	y = R
	goto l
al:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eh = m.G29
	if bP == eh {
		goto aw
	}
	ei = m.G28
	if bP != ei {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bQ != 2 {
		T = bQ
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bS {
		bT = bR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bT = ej
ay:
	a7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if bU <= 1073741823 {
		b1 = bU
		b2 = aq
		ba = a7
		goto C
	}
	U = aq
	V = a7
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		q = U
		z = V
		goto h
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 == 0 {
		cb = U
		cc = e
		cd = V
		goto E
	}
	q = U
	z = V
h:
	bc = 0
	g = m.Env.PyList_New(m, bc)
	a = m.M
	if g == bc {
		goto az
	}
	ce = 30
	cf = Fn3271(m, i, q)
	a = m.M
	if 0 <= cf {
		goto aA
	}
	az = z
	aA = q
	aB = i
	aC = ce
o:
	c6 = m.G1
	Fn3186(m, c6+53117, aC, c6+2222)
	a = m.M
	L = 0
	N = az
	O = aA
	P = g
	Q = aB
p:
	dK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dK {
		D = L
		E = N
		F = P
		G = Q
		goto q
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	if dL != 0 {
		D = L
		E = N
		F = P
		G = Q
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = L
	E = N
	F = P
	G = Q
q:
	if E == 0 {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto r
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	if dN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if F == 0 {
		x = D
		l = b
		H = G
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dO {
		x = D
		l = b
		H = G
		goto g
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dP
	if dP != 0 {
		x = D
		l = b
		H = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = D
	l = b
	H = G
	goto g
a:
	dJ = m.G1
	Fn3186(m, dJ+53117, C, dJ+2222)
	a = m.M
	br = 0
	if u == br {
		D = br
		E = t
		F = v
		G = w
		goto q
	}
	L = br
	N = t
	O = u
	P = v
	Q = w
	goto p
F:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	t = dE
	u = dF
	v = dG
	w = dH
	C = dI
	goto a
G:
	dB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dB {
		t = aM
		u = aN
		v = aO
		w = aP
		C = aQ
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dC
	if dC != 0 {
		t = aM
		u = aN
		v = aO
		w = aP
		C = aQ
		goto a
	}
	dD = aL
	dE = aM
	dF = aN
	dG = aO
	dH = aP
	dI = aQ
	goto F
s:
	dA = 0
	aL = e
	aM = dA
	aN = bp
	aO = dA
	aP = i
	aQ = bq
	goto G
H:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
I:
	if ad == 0 {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dy {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dz
	if dz != 0 {
		t = ae
		u = af
		v = ag
		w = ah
		C = ai
		goto a
	}
	dD = ad
	dE = ae
	dF = af
	dG = ag
	dH = ah
	dI = ai
	goto F
t:
	dv = 0
	if aE == dv {
		t = aF
		u = aG
		v = aH
		w = aI
		C = aJ
		goto a
	}
	aK = aE
	ad = dv
	ae = aF
	af = aG
	ag = aH
	ah = aI
	ai = aJ
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	dt = m.G1
	if dm != 0 {
		goto aB
	}
	du = 122704
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt + du
	eN = m.G17
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_Format(m, eO, dt+52540, b+32)
	a = m.M
	aE = dl
	aF = dn
	aG = do
	aH = dp
	aI = dq
	aJ = ds
	goto t
K:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bn = 0
	dj = 28
	eM = Fn3272(m)
	a = m.M
	if eM == bn {
		goto aD
	}
	dk = 0
	aE = p
	aF = dk
	aG = dk
	aH = bn
	aI = i
	aJ = dj
	goto t
M:
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
N:
	aK = c8
	ad = dd
	ae = c9
	af = c7
	ag = da
	ah = db
	ai = dc
	goto H
E:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	q = cb
	z = cd
	goto h
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	er = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(er)+112))
	p = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if p != 0 {
		goto aF
	}
	dg = 0
	goto K
P:
	bp = 0
	bq = 28
	goto s
ax:
	j = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if j != 0 {
		goto aE
	}
	goto P
C:
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
	U = b2
	V = ba
	goto D
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ + 1
aH:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= b0 {
		U = ar
		V = a9
		goto D
	}
	b1 = b0
	b2 = ar
	ba = a9
	goto C
B:
	if T < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ek = m.G1
	el = m.G17
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ek+122329, b+48)
	a = m.M
	goto P
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bV == 2 {
		goto aG
	}
	T = bV
	goto B
aI:
	a8 = 0
	bW = 28
	if T < a8 {
		bp = a8
		bq = bW
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	bX = m.G1
	if T != 0 {
		goto aJ
	}
	bY = 27185
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX + bY
	eo = m.G17
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, bX+52540, b+64)
	a = m.M
	bp = a8
	bq = bW
	goto s
aJ:
	bY = 122704
	goto aK
aF:
	W = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if W == 0 {
		dg = 1
		goto K
	}
	b7 = 0
	es = m.T0[bb].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	et = Fn3270(m, es)
	a = m.M
	if !(b7 <= et) {
		b8 = 0
		c7 = b8
		c8 = p
		c9 = b8
		da = b7
		db = i
		aD = W
		dc = 28
		dd = j
		goto M
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		q = p
		z = W
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		q = p
		z = W
		goto h
	}
	cb = p
	cc = j
	cd = W
	goto E
aA:
	bd = q
	be = cf
	bf = i
	bg = z
	c = bd
	ch = be
	n = bf
	h = bg
aL:
	if ch == 0 {
		goto aM
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ci <= as {
		goto Q
	}
	if as <= ci>>1 {
		goto Q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cj + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = as + 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(eu+as<<2))) = h
aO:
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aP:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cq + 1
aQ:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G27
	if ew == ex {
		goto aR
	}
	r = 0
	au = -2147483647
	A = d
	av = b + 140
u:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	cv = 0
	f = Fn3185(m, A, av, au, cv)
	a = m.M
	if r == cv {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto v
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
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
	if f != 0 {
		goto aS
	}
	az = h
	aA = c
	aB = c
	aC = 33
	goto o
az:
	cg = m.G1
	Fn3186(m, cg+53117, 29, cg+2222)
	a = m.M
	L = bc
	N = z
	O = q
	P = 0
	Q = i
	goto p
i:
	aL = f
	aM = h
	aN = c
	aO = g
	aP = c
	aQ = ay
	goto G
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	c5 = 33
	eL = Fn3272(m)
	a = m.M
	if eL == 0 {
		goto aT
	}
	aE = s
	aF = h
	aG = c
	aH = g
	aI = c
	aJ = c5
	goto t
aU:
	az = K
	aA = B
	aB = c
	aC = ce
	goto o
V:
	az = h
	aA = c
	aB = n
	aC = cm
	goto o
aM:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto aV
	}
	cm = 34
	goto V
Q:
	ev = m.Env.PyList_Append(m, g, h)
	a = m.M
	if ev != -1 {
		goto aO
	}
	cm = 31
	goto V
aV:
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ck {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ck + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = n
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = g
	L = at
	N = h
	O = c
	P = g
	Q = n
	goto p
aR:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr + 1
aY:
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cs + 1
aZ:
	bh = 2
	bi = b + 136
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		r = Y
		au = bh
		A = X
		av = bi
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cu
	if cu != 0 {
		r = Y
		au = bh
		A = X
		av = bi
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = Y
	au = bh
	A = X
	av = bi
	goto u
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ey = m.G29
	if cA == ey {
		goto a0
	}
	ez = m.G28
	if cA != ez {
		goto a1
	}
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cB != 2 {
		Z = cB
		goto W
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		cE = cC
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cD + 1
	eA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cE = eA
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cF <= 1073741823 {
		cM = aw
		cN = cF
		bl = bj
		goto X
	}
	aa = aw
	ab = bj
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cO {
		B = aa
		K = ab
		goto j
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cP
	if cP == 0 {
		cU = aa
		cV = f
		cW = ab
		goto Z
	}
	B = aa
	K = ab
j:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	c1 = Fn3271(m, c, B)
	a = m.M
	if 0 <= c1 {
		bd = B
		be = c1
		bf = c
		bg = K
		c = bd
		ch = be
		n = bf
		h = bg
		goto aL
	}
	goto aU
Z:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	B = cU
	K = cW
	goto j
a1:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto a3
	}
	ay = 33
	goto i
X:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cN + 1
	aa = cM
	ab = bl
	goto Y
a4:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cK + 1
a5:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741824 <= cL {
		aa = ax
		ab = bk
		goto Y
	}
	cM = ax
	cN = cL
	bl = bk
	goto X
W:
	if Z < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eB = m.G1
	eC = m.G17
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, eB+122329, b)
	a = m.M
	ay = 33
	goto i
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cG == 2 {
		goto a4
	}
	Z = cG
	goto W
a6:
	cH = 33
	if Z < 0 {
		ay = cH
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	cI = m.G1
	if Z != 0 {
		goto a7
	}
	cJ = 27185
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI + cJ
	eF = m.G17
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cI+52540, b+16)
	a = m.M
	ay = cH
	goto i
a7:
	cJ = 122704
	goto a8
a3:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto ac
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cR
	if cR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(eI)+112))
	s = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		c2 = 0
		goto T
	}
	ac = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ac == 0 {
		c2 = 1
		goto T
	}
	eJ = m.T0[bm].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eK = Fn3270(m, eJ)
	a = m.M
	if !(0 <= eK) {
		c7 = c
		c8 = s
		c9 = h
		da = g
		db = c
		aD = ac
		dc = 33
		dd = k
		goto M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		B = s
		K = ac
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	if cT != 0 {
		B = s
		K = ac
		goto j
	}
	cU = s
	cV = k
	cW = ac
	goto Z
aT:
	dl = s
	dm = base.B2i32(s == 0)
	dn = h
	do = c
	dp = g
	dq = c
	dr = c2
	ds = c5
	goto J
aD:
	bo = 0
	dl = p
	dm = base.B2i32(p == bo)
	dn = bo
	do = bo
	dp = bn
	dq = i
	dr = dg
	ds = dj
	goto J
aB:
	du = 27185
	goto aC
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, dM, b, dN, a6, a7, bz, a8, dO, dP, s, ar, dQ, dR, dS, as int32
	var bA, n, dT, bB, dU, bC, dV, at, dW, dX, dY, bD, bE, dZ, k, bF int32
	var d0, bG, d1, bH, d2, d3, c, L, bI, bJ, bK, d4, bL, d5, bM, d6 int32
	var d7, I, au, d8, d9, N, O, bN, bO, a9, ba, bP, bQ, t, av, o int32
	var aw, bR, e, bS, bT, bU, bV, bW, bX, bb, bY, ea, eb, bZ, b0, ax int32
	var b1, ec, b2, bc, b3, b4, P, ed, ee, ef, eg, bd, b5, b6, b7, eh int32
	var ei, ej, ay, b8, be, b9, ca, cb, bf, Q, R, cc, cd, h, ce, cf int32
	var ek, bg, u, S, cg, el, em, ch, ci, cj, ck, cl, cm, J, K, cn int32
	var f, co, cp, i, d, en, eo, ep, eq, cq, cr, cs, az, ct, er, es int32
	var et, bh, cu, cv, cw, cx, eu, ev, ew, ex, aA, cy, ey, ez, T, U int32
	var cz, cA, bi, bj, cB, cC, aB, v, p, aC, cD, g, cE, cF, cG, cH int32
	var cI, eA, eB, cJ, cK, aD, cL, eC, cM, bk, cN, cO, V, eD, eE, eF int32
	var eG, cP, cQ, cR, eH, eI, eJ, aE, cS, bl, cT, cU, bm, cV, W, X int32
	var cW, cX, j, cY, cZ, eK, bn, q, Y, eL, eM, c0, c1, c2, c3, c4 int32
	var w, x, c5, c6, c7, c8, c9, da, db, dc, dd, eN, de, df, eO, eP int32
	var eQ, aF, aG, dg, dh, di, eR, dj, dk, eS, eT, eU, bo, bp, bq, dl int32
	var aH, aI, aJ, aK, aL, dm, dn, Z, aa, ab, ac, do, aM, aN, aO, aP int32
	var ad, aQ, aR, dp, dq, aS, aT, aU, aV, aW, aX, br, bs, bt, bu, bv int32
	var bw, aY, aZ, a0, a1, a2, a3, dr, ds, y, z, A, B, C, dt, du int32
	var dv, dw, dx, dy, dz, ae, af, ag, ah, ai, a4, dA, bx, aj, ak, al int32
	var am, an, ao, dB, dC, D, E, F, G, H, dD, dE, dF, dG, dH, dI int32
	var l, r, a5, dJ, dK, dL, ap, aq int32
	var eV int64
	_, _, _, _, _, _, _, _ = dS, dY, eg, ej, eG, eJ, eQ, eU
	by = 0
	dM = m.G0
	b = dM - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	dN = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eV
	if l3 == by {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto a
	}
	if a6 == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at + 122704
	dW = m.G10
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, at+122245, b+96)
	a = m.M
a:
	dL = m.G1
	Fn3186(m, dL+22265, 132, dL+2222)
	a = m.M
	ap = b
	aq = 0
b:
	m.G0 = ap + 160
	return aq
w:
	if k != 0 {
		goto ac
	}
	bF = m.G1
	Fn3186(m, bF+22265, 139, bF+2222)
	a = m.M
	l = b
	r = 0
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+148))
	if a5 == 0 {
		ap = l
		aq = r
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dJ {
		ap = l
		aq = r
		goto b
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dK
	if dK != 0 {
		ap = l
		aq = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	ap = l
	aq = r
	goto b
ad:
	dZ = m.Env.PyObject_GetAttr(m, n, bB)
	a = m.M
	k = dZ
	goto w
ae:
	if s == 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
h:
	dT = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[59])))
	dU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bC == 0 {
		goto ad
	}
	dV = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, n, bB)
	a = m.M
	k = dV
	goto w
u:
	if l2 != 1 {
		goto ab
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	n = as
	goto h
v:
	a8 = 0
	dO = m.G1
	dP = Fn3269(m, l3, l1+l2<<2, b+152, a8, b+148, l2, a6, dO+22293, a8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dP < a8 {
		goto ae
	}
	if l2 != 0 {
		n = s
		goto h
	}
	if s != 0 {
		n = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar + 122704
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, ar+122245, b+128)
	a = m.M
	goto a
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bz {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	goto v
ac:
	d0 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[60])))
	d1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bH == 0 {
		goto ah
	}
	d2 = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, k, bG)
	a = m.M
	c = d2
ai:
	if c != 0 {
		goto aj
	}
	L = 0
	aM = L
	aN = L
	aO = L
	aP = L
	ad = k
	aQ = 139
	aR = L
x:
	dp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dp {
		goto y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dq
	if dq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
i:
	br = aT
	bs = aU
	bt = aV
	bu = aS
	bv = aX
	bw = aW
ak:
	if bs == 0 {
		y = br
		z = bt
		A = bu
		B = bv
		C = bw
		goto j
	}
	aY = br
	aZ = bs
	a0 = bt
	a1 = bu
	a2 = bv
	a3 = bw
al:
	dr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dr {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ds
	if ds != 0 {
		y = aY
		z = a0
		A = a1
		B = a2
		C = a3
		goto j
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	y = aY
	z = a0
	A = a1
	B = a2
	C = a3
j:
	if y == 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = du
	if du != 0 {
		ae = c
		af = b
		ag = z
		ah = A
		ai = B
		a4 = C
		goto k
	}
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
am:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	ae = c
	af = b
	ag = dw
	ah = dx
	ai = dy
	a4 = dz
k:
	dA = m.G1
	Fn3186(m, dA+22265, a4, dA+2222)
	a = m.M
	bx = 0
	if ae == bx {
		D = af
		E = ag
		F = ah
		G = ai
		H = bx
		goto l
	}
	aj = ae
	ak = af
	al = ag
	am = ah
	an = ai
	ao = bx
z:
	dB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dB {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC
	if dC != 0 {
		D = ak
		E = al
		F = am
		G = an
		H = ao
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = ak
	E = al
	F = am
	G = an
	H = ao
l:
	if E == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	dF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dF {
		goto n
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dG
	if dG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	if G == 0 {
		l = D
		r = H
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		l = D
		r = H
		goto c
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		l = D
		r = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = D
	r = H
	goto c
ah:
	d3 = m.Env.PyObject_GetAttr(m, k, bG)
	a = m.M
	c = d3
	goto ai
aj:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bK + 1
an:
	d4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[61])))
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+72))
	if bM == 0 {
		goto ao
	}
	d6 = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, n, bL)
	a = m.M
	I = d6
ap:
	if I != 0 {
		goto aq
	}
	au = 0
	aY = au
	aZ = c
	a0 = au
	a1 = au
	a2 = au
	a3 = 140
	goto al
ao:
	d7 = m.Env.PyObject_GetAttr(m, n, bL)
	a = m.M
	I = d7
	goto ap
aq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = m.G27
	if d8 == d9 {
		goto ar
	}
	t = c
	av = b + 156
	o = 0
	aw = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	bR = 0
	e = Fn3185(m, t, av, aw, bR)
	a = m.M
	if o == bR {
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto p
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	if e != 0 {
		goto as
	}
	bb = 0
	Z = bb
	aa = bb
	ab = bb
	ac = 140
d:
	do = m.G1
	Fn3186(m, do+22265, ac, do+2222)
	a = m.M
	aj = c
	ak = b
	al = Z
	am = aa
	an = ab
	ao = 0
	goto z
ar:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bN + 1
at:
	bO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bO + 1
au:
	a9 = 2
	ba = b + 152
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		t = N
		av = ba
		o = O
		aw = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = N
	av = ba
	o = O
	aw = a9
	goto o
as:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ea = m.G29
	if bY == ea {
		goto av
	}
	eb = m.G28
	if bY != eb {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bZ != 2 {
		P = bZ
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b1 + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = ec
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if b3 <= 1073741823 {
		ca = b3
		cb = ax
		bf = bc
		goto E
	}
	Q = ax
	R = bc
F:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		J = Q
		K = R
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd == 0 {
		ck = e
		cl = Q
		cm = R
		goto G
	}
	J = Q
	K = R
e:
	cn = 0
	f = m.Env.PyList_New(m, cn)
	a = m.M
	if f != 0 {
		goto ay
	}
	Z = J
	aa = K
	ab = cn
	ac = 141
	goto d
H:
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dm {
		Z = aI
		aa = aJ
		ab = aK
		ac = aL
		goto d
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dn
	if dn == 0 {
		dv = aH
		dw = aI
		dx = aJ
		dy = aK
		dz = aL
		goto am
	}
	Z = aI
	aa = aJ
	ab = aK
	ac = aL
	goto d
q:
	dl = 0
	aH = e
	aI = dl
	aJ = dl
	aK = bp
	aL = bq
	goto H
I:
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto J
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	eR = Fn3272(m)
	a = m.M
	if eR != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	dj = m.G1
	if u != 0 {
		goto aA
	}
	dk = 27185
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj + dk
	eS = m.G17
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_Format(m, eT, dj+52540, b+80)
	a = m.M
az:
	bo = 0
	br = 0
	bs = u
	bt = bo
	bu = bo
	bv = bo
	bw = 140
	goto ak
G:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	J = cl
	K = cm
	goto e
aC:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	ek = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ek)+112))
	u = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u != 0 {
		goto aD
	}
	dg = 0
	goto I
L:
	bp = 0
	bq = 140
	goto q
aw:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aC
	}
	goto L
E:
	*(*int32)(unsafe.Add(a, uint32(bf))) = ca + 1
	Q = cb
	R = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < b8 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = b8 + 1
aF:
	be = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= b9 {
		Q = ay
		R = be
		goto F
	}
	ca = b9
	cb = ay
	bf = be
	goto E
D:
	if P < 3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ed = m.G1
	ee = m.G17
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ed+122329, b+48)
	a = m.M
	goto L
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 == 2 {
		goto aE
	}
	P = b4
	goto D
aG:
	bd = 0
	b5 = 140
	if P < bd {
		bp = bd
		bq = b5
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	b6 = m.G1
	if P != 0 {
		goto aH
	}
	b7 = 27185
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6 + b7
	eh = m.G17
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, b6+52540, b+64)
	a = m.M
	bp = bd
	bq = b5
	goto q
aH:
	b7 = 122704
	goto aI
aD:
	S = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if S == 0 {
		dg = 1
		goto I
	}
	cg = 0
	el = m.T0[bg].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	em = Fn3270(m, el)
	a = m.M
	if !(cg <= em) {
		ch = 0
		aM = ch
		aN = u
		aO = cg
		aP = S
		ad = h
		aQ = 140
		aR = ch
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ci {
		J = u
		K = S
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	if cj != 0 {
		J = u
		K = S
		goto e
	}
	ck = h
	cl = u
	cm = S
	goto G
ay:
	co = J
	cp = K
aJ:
	i = co
	d = cp
M:
	en = m.G22
	if d == en {
		goto N
	}
	eo = m.G21
	if d == eo {
		goto N
	}
	ep = m.G5
	if d != ep {
		goto aK
	}
N:
	eq = m.G22
	cr = base.B2i32(d == eq)
aL:
	if cr == 0 {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cs <= az {
		goto O
	}
	if az <= cs>>1 {
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ct {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ct + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = az + 1
	er = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(er+az<<2))) = d
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aP:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = m.G27
	if ey == ez {
		goto aQ
	}
	aB = -2147483647
	v = c
	p = 0
	aC = b + 156
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	cD = 0
	g = Fn3185(m, v, aC, aB, cD)
	a = m.M
	if p == cD {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	cG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if g != 0 {
		goto aR
	}
	aG = 144
t:
	Z = i
	aa = d
	ab = f
	ac = aG
	goto d
f:
	aH = g
	aI = i
	aJ = d
	aK = f
	aL = aF
	goto H
aS:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto Q
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dc = 0
	dd = 144
	eN = Fn3272(m)
	a = m.M
	if eN != 0 {
		aS = d
		aT = dc
		aU = q
		aV = i
		aW = dd
		aX = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	de = m.G1
	if q != 0 {
		goto aT
	}
	df = 27185
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = de + df
	eO = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, de+52540, b+32)
	a = m.M
	aS = d
	aT = dc
	aU = q
	aV = i
	aW = dd
	aX = f
	goto i
R:
	goto aS
aV:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	co = w
	cp = x
	goto aJ
aK:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto aL
	}
	aG = 142
	goto t
aM:
	et = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[62])))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	if cw == 0 {
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto S
	}
	eu = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, f, bh)
	a = m.M
	aA = eu
T:
	if aA == 0 {
		goto aW
	}
	aj = c
	ak = b
	al = i
	am = d
	an = f
	ao = aA
	goto z
O:
	es = m.Env.PyList_Append(m, f, d)
	a = m.M
	if es != -1 {
		goto aO
	}
	aG = 143
	goto t
S:
	if cv == 0 {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ev != 0 {
		ew = Fn3308(m, f, bh)
		a = m.M
		aA = ew
		goto T
	}
aX:
	ex = Fn3309(m, f, bh)
	a = m.M
	aA = ex
	goto T
aW:
	aG = 145
	goto t
aQ:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cz + 1
aY:
	cA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cA + 1
aZ:
	bi = 2
	bj = b + 152
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cC
	if cC != 0 {
		aB = bi
		v = T
		p = U
		aC = bj
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = bi
	v = T
	p = U
	aC = bj
	goto r
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = m.G29
	if cI == eA {
		goto a0
	}
	eB = m.G28
	if cI != eB {
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cJ != 2 {
		V = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cL {
		cM = cK
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cL + 1
	eC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cM = eC
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cN <= 1073741823 {
		cU = aD
		bm = bk
		cV = cN
		goto V
	}
	W = aD
	X = bk
W:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		w = W
		x = X
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX == 0 {
		c2 = g
		c3 = W
		c4 = X
		goto X
	}
	w = W
	x = X
g:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto Y
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		i = w
		d = x
		goto M
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 != 0 {
		i = w
		d = x
		goto M
	}
	goto aV
X:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	w = c3
	x = c4
	goto g
a1:
	j = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if j != 0 {
		goto a3
	}
	aF = 144
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cV + 1
	W = cU
	X = bm
	goto W
a4:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cS {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS + 1
a5:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= cT {
		W = aE
		X = bl
		goto W
	}
	cU = aE
	bm = bl
	cV = cT
	goto V
U:
	if V < 3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eD = m.G1
	eE = m.G17
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, eD+122329, b)
	a = m.M
	aF = 144
	goto f
a0:
	cO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cO == 2 {
		goto a4
	}
	V = cO
	goto U
a6:
	cP = 144
	if V < 0 {
		aF = cP
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	cQ = m.G1
	if V != 0 {
		goto a7
	}
	cR = 27185
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, cQ+52540, b+16)
	a = m.M
	aF = cP
	goto f
a7:
	cR = 122704
	goto a8
a3:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto Z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(eK)+112))
	q = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if q == 0 {
		c9 = 0
		goto R
	}
	Y = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Y == 0 {
		c9 = 1
		goto R
	}
	eL = m.T0[bn].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eM = Fn3270(m, eL)
	a = m.M
	if !(0 <= eM) {
		aM = d
		aN = q
		aO = i
		aP = Y
		ad = j
		aQ = 144
		aR = f
		goto x
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		w = q
		x = Y
		goto g
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		w = q
		x = Y
		goto g
	}
	c2 = j
	c3 = q
	c4 = Y
	goto X
aT:
	df = 122704
	goto aU
aA:
	dk = 122704
	goto aB
y:
	aS = aM
	aT = aP
	aU = aN
	aV = aO
	aW = aQ
	aX = aR
	goto i
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cS, b, aQ, cT, L, aR, af, aS, ag, aT, cU, cV, ah, aU, ai, aV int32
	var N, cW, cX, cY, cZ, c0, aW, aj, ak, aX, c1, aY, aZ, al, r, s int32
	var c2, c3, c4, c5, a0, am, c, a1, c6, c7, c8, a2, c9, a3, da, db int32
	var i, an, a4, dc, dd, a5, a6, a7, a8, de, df, ao, ap, a9, O, dg int32
	var dh, j, di, dj, h, dk, ba, dl, bb, dm, aq, ar, as, A, dn, d int32
	var at, do, bc, dp, bd, dq, dr, k, be, bf, au, bg, av, bh, bi, bj int32
	var bk, ds, aw, dt, B, bl, bm, du, dv, dw, bn, e, bo, dx, ax, dy int32
	var C, bp, bq, dz, dA, dB, br, f, dC, dD, ay, az, bs, bt, bu, bv int32
	var bw, t, D, bx, dE, dF, u, by, bz, bA, bB, aA, aB, E, bC, bD int32
	var bE, bF, F, dG, dH, bG, P, bH, bI, bJ, bK, bL, bM, bN, bO, dI int32
	var aC, dJ, Q, bP, bQ, dK, dL, dM, aD, bR, bS, dN, aE, dO, G, bT int32
	var bU, dP, dQ, dR, bV, g, dS, dT, aF, aG, bW, bX, bY, bZ, b0, H int32
	var v, b1, dU, dV, w, b2, b3, b4, b5, R, aH, S, x, b6, b7, b8 int32
	var b9, ca, I, cb, cc, dW, dX, T, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, aI, aJ, aK, U, V, W, cp, cq, cr, cs, ct, aL int32
	var aM, aN, aO, aP, l, X, n, o, Y, p, q, Z, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, y, z, cH, cI, aa, cJ, cK int32
	var ab, cL, cM, J, ac, dY, dZ, d0, ad, cN, cO, ae, cP, cQ, cR, K int32
	var d1 int64
	_, _ = cY, d0
	cS = m.G0
	b = cS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aQ = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	d1 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d1
	if l3 == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto z
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto A
	case 2:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 45660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 27185
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, N+122245, b)
	a = m.M
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		goto i
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto i
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
i:
	cR = m.G1
	Fn3370(m, cR+45644, 886, cR+3301)
	a = m.M
	K = 0
d:
	m.G0 = b + 80
	return K
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 45660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 27185
	dY = m.G10
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, ac+122245, b+32)
	a = m.M
	goto b
ah:
	J = r + 2
	goto a
ai:
	J = r + 3
	goto a
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[65])))
	if c7 == a1 {
		goto B
	}
	c8 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[66])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a3 == 0 {
		goto aj
	}
	da = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, c, a2)
	a = m.M
	i = da
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	an = 889
	if i == 0 {
		aq = an
		goto j
	}
	a4 = 0
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[67])))
	a5 = Fn3541(m, i, dd)
	a = m.M
	if a5 < a4 {
		ar = a4
		as = an
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	if a5 != 0 {
		goto B
	}
	de = m.G55
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ao = 0
	Fn3418(m, df, ao, ao, ao)
	a = m.M
	ar = a8
	as = an
C:
	A = 0
	l = A
	X = A
	n = A
	o = ar
	Y = as
	p = A
	q = A
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		goto l
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if l == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cB
	if cB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if p == 0 {
		goto p
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cD
	if cD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cG = m.G1
	Fn3370(m, cG+45644, Y, cG+3301)
	a = m.M
	y = 0
	z = X
E:
	if z == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cH {
		goto r
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cI
	if cI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa == 0 {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto s
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		K = y
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		K = y
		goto d
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		K = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	K = y
	goto d
F:
	aW = (2 - l2) & 3
	if aW == 0 {
		al = l2
		goto al
	}
	aj = l2
	ak = b + 56 + l2<<2
	aX = aW
am:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c1 == 0 {
		J = aj
		goto a
	}
	aY = aj + 1
	aZ = aX + -1
	if aZ != 0 {
		aj = aY
		ak = ak + 4
		aX = aZ
		goto am
	}
	al = aY
al:
	if uint32(l2+1) < 3 {
		goto e
	}
	r = al
	s = b + 56 + al<<2
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c2 == 0 {
		J = r
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if c3 != 0 {
		goto ao
	}
	J = r + 1
	goto a
ae:
	cZ = m.G1
	c0 = Fn3462(m, l3, aR, b+64, b+56, l2, L, cZ+45660)
	a = m.M
	if c0 < 0 {
		goto b
	}
	goto F
z:
	if l2 != 2 {
		goto ag
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto e
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	cU = m.G1
	cV = Fn3462(m, l3, aR, b+64, b+56, l2, L, cU+45660)
	a = m.M
	if cV < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto F
af:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto A
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c4 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if c5 == 0 {
		goto ai
	}
	a0 = r + 4
	if a0 != 2 {
		r = a0
		s = s + 16
		goto an
	}
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	at = 891
	if d == 0 {
		U = at
		goto f
	}
	do = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[68])))
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bd == 0 {
		goto at
	}
	dq = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	k = dq
au:
	if k == 0 {
		U = at
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bg = Fn3480(m, h, k)
	a = m.M
	if au <= bg {
		goto av
	}
	av = 0
	l = av
	X = h
	n = k
	o = av
	Y = at
	p = av
	q = au
	goto k
aw:
	dn = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	d = dn
	goto G
j:
	ar = 0
	as = aq
	goto C
B:
	ap = 890
	a9 = m.Env.PyObject_Size(m, am)
	a = m.M
	if a9 == -1 {
		aq = ap
		goto j
	}
	O = m.Env.PyLong_FromSsize_t(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	if O == 0 {
		aq = ap
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dh = m.G24
	if dg == dh {
		h = O
		goto ax
	}
	j = 0
	di = Fn3554(m, b+76)
	a = m.M
	if di < j {
		l = j
		X = j
		n = j
		o = j
		Y = ap
		p = j
		q = j
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = dj
ax:
	dk = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[69])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if bb == 0 {
		goto aw
	}
	dm = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	d = dm
	goto G
aj:
	db = m.Env.PyObject_GetAttr(m, c, a2)
	a = m.M
	i = db
	goto ak
t:
	l = aL
	X = h
	n = 0
	o = aM
	Y = aN
	p = aO
	q = aP
	goto k
I:
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = 0
	goto t
g:
	cp = 0
	cq = cp
	cr = V
	cs = W
	ct = cp
	goto I
J:
	V = 0
	W = 892
	goto g
K:
	V = e
	W = 892
	goto g
f:
	V = 0
	W = U
	goto g
at:
	dr = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	k = dr
	goto au
av:
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if bg == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
az:
	bk = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[70])))
	aw = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[71])))
	dt = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aw, dt)
	a = m.M
	if B == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		e = B
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bl + 1
	e = B
M:
	bo = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[70])))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[72])))
	dy = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dx, ax, dy)
	a = m.M
	if C == 0 {
		goto aB
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		f = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bp + 1
	f = C
N:
	dC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dD = m.G27
	if dC == dD {
		goto aC
	}
	bw = b + 68
	t = 0
	D = f
	bx = -2147483646
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	u = Fn3379(m, D, bw, bx)
	a = m.M
	if t == 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto u
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	aA = 892
	if u == 0 {
		V = e
		W = aA
		goto g
	}
	aB = 0
	E = Fn3481(m, e, u, aB)
	a = m.M
	if E == aB {
		cq = u
		cr = e
		cs = aA
		ct = aB
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto P
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[74])))
	bG = 0
	P = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483645), bG)
	a = m.M
	if F == bG {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	if P == 0 {
		U = aA
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM == 0 {
		cj = P
		goto S
	}
h:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		y = ck
		z = h
		goto E
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	y = cm
	z = h
	goto E
w:
	aL = aI
	aM = aJ
	aN = aK
	aO = 0
	aP = c
	goto t
T:
	co = 0
	aI = co
	aJ = co
	aK = cn
	goto w
x:
	cn = 894
	goto T
S:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto h
ay:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aE:
	bO = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[70])))
	aC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[71])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aC, dJ)
	a = m.M
	if Q == 0 {
		goto aF
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
aH:
	bS = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[70])))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[72])))
	dO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dN, aE, dO)
	a = m.M
	if G == 0 {
		goto aI
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bT {
		g = G
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bT + 1
	g = G
U:
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G27
	if dS == dT {
		goto aJ
	}
	b0 = b + 68
	H = g
	v = 0
	b1 = -2147483646
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	w = Fn3379(m, H, b0, b1)
	a = m.M
	if v == 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto y
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto V
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	R = 894
	if w == 0 {
		cn = R
		goto T
	}
	aH = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = Fn3481(m, S, w, aH)
	a = m.M
	if x == aH {
		aI = w
		aJ = aH
		aK = R
		goto w
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b6 {
		goto W
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b7
	if b7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto X
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	I = Fn3481(m, x, am, 0)
	a = m.M
	if I != 0 {
		goto aL
	}
	aL = 0
	aM = b8
	aN = R
	aO = x
	aP = c
	goto t
aA:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	du = m.G13
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bm, dv)
	a = m.M
	if dw == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn3383(m, aw)
	a = m.M
	if bn == 0 {
		goto J
	}
	e = bn
	goto M
aB:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aN
	}
	dz = m.G13
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bq, dA)
	a = m.M
	if dB == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	br = Fn3383(m, ax)
	a = m.M
	if br == 0 {
		goto K
	}
	f = br
	goto N
aC:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bt {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bt + 1
aP:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto Y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	bw = b + 64
	t = az
	D = ay
	bx = 3
	goto aD
aF:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto Z
	}
	dK = m.G13
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bQ, dL)
	a = m.M
	if dM != 0 {
		goto aQ
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	aI = aD
	aJ = aD
	aK = 894
	goto w
Z:
	bR = Fn3383(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if bR == 0 {
		goto x
	}
	goto aH
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aI:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aR
	}
	dP = m.G13
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bU, dQ)
	a = m.M
	if dR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bV = Fn3383(m, aE)
	a = m.M
	if bV == 0 {
		goto x
	}
	g = bV
	goto U
aJ:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bX + 1
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	b0 = b + 64
	H = aF
	v = aG
	b1 = 3
	goto aK
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto ab
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, dX, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ac
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto ad
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	if T == 0 {
		U = R
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto h
	}
	cj = T
	goto S
}
func Fn4607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, v, I, w, J, az, aA, x, K, y, L int32
	var p, aB, aC, aD, aE, aF, N, z, A, O, aG, P, Q, B, i, j int32
	var aH, aI, aJ, aK, R, k, d, f, aL, aM, aN, S, T, U, q, C int32
	var aO, aP, aQ, V, W, aR, aS, c, X, Y, Z, aT, aU, e, aa, D int32
	var ab, ac, ad, aV, ae, af, aW, ag, aX, aY, ah, ai, aj, ak, al, aZ int32
	var E, r, am, an, F, g, ao, ap, h, aq, ar, l, s, a0, a1, a2 int32
	var t, as, at, u, au, av, aw, n int32
	var a3 int64
	_, _ = aD, a2
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a3 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 9780
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122245, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aw = m.G1
	Fn4561(m, aw+9727, 20, aw+2802)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9780
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+122245, b+32)
	a = m.M
	goto b
t:
	l = i + 2
	goto a
u:
	l = i + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aL = m.G1
	aM = m.G6
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+50908)
	a = m.M
l:
	an = m.G1
	Fn4561(m, an+9727, 21, an+2802)
	a = m.M
	F = 0
	if d == F {
		h = F
		goto h
	}
	g = F
f:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = g
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		h = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = g
h:
	if k == 0 {
		n = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		n = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = h
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
x:
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG == 0 {
		l = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = B
	j = b + 56 + B<<2
y:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH == 0 {
		l = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aI != 0 {
		goto z
	}
	l = i + 1
	goto a
q:
	aE = m.G1
	aF = Fn4602(m, l3, H, b+64, b+56, l2, o, aE+9780)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	az = m.G1
	aA = Fn4602(m, l3, H, b+64, b+56, l2, o, az+9780)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aJ == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aK == 0 {
		goto u
	}
	R = i + 4
	if R != 2 {
		i = R
		j = j + 16
		goto y
	}
	goto e
v:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	T = b + 68
	U = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[78])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[79])))
	if C != aO {
		goto F
	}
	V = 24
G:
	W = *(*int32)(unsafe.Add(a, uint32(q+V)))
	if W == 0 {
		goto n
	}
	aR = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, T, -2147483646, 0)
	a = m.M
	c = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto i
	}
	D = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ac = D
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab
J:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto l
	}
	aV = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[81])))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ag == 0 {
		goto K
	}
	aX = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, d, ae, af)
	a = m.M
	ah = aX
L:
	ai = 0
	if ah < ai {
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj <= 1073741823 {
		goto N
	}
	g = e
	goto f
n:
	aS = m.Env.PyObject_VectorcallDict(m, q, T, int32(-2147483646), int32(0))
	a = m.M
	c = aS
	goto H
F:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aP&8 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+28))
	V = aQ
	goto G
K:
	aY = m.Env.PyObject_SetAttr(m, d, ae, af)
	a = m.M
	ah = aY
	goto L
p:
	if 1073741823 < E {
		g = r
		goto f
	}
	am = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto f
M:
	al = m.G1
	Fn4561(m, al+9727, 22, al+2802)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aZ
	r = ai
	goto p
N:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	E = ak
	r = e
	goto p
}
func Fn4823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c0, b, c1, an, ao, aO, c2, c3, v, W, c4, c5, c6, X, aP int32
	var ap, aQ, D, c7, aq, w, c8, aR, ar, Y, c9, da, db, aS, aT, aU int32
	var as, aV, dc, x, f, g, aW, dd, at, de, L, aX, aY, df, dg, dh int32
	var aZ, n, di, a0, dj, a1, dk, dl, r, Z, a2, dm, dn, au, av, a3 int32
	var a4, a5, a6, N, E, a7, a8, y, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, do, bj, dp, bk, dq, bl, bm, dr, d, ds, z, dt, k, du int32
	var dv, dw, O, aw, ax, bn, bo, ay, az, bp, aA, dx, aB, bq, dy, br int32
	var aC, bs, aD, aE, bt, bu, aF, bv, dz, h, aa, dA, dB, bw, ab, bx int32
	var by, bz, dC, bA, dD, bB, ac, bC, bD, bE, bF, dE, bG, dF, bH, dG int32
	var dH, bI, ad, bJ, bK, bL, bM, bN, bO, bP, dI, l, bQ, bR, aG, dJ int32
	var dK, i, bS, aH, bT, bU, bV, dL, dM, dN, bW, bX, bY, dO, ae, aI int32
	var bZ, c, P, dP, b0, b1, b2, b3, dQ, aJ, dR, Q, b4, b5, dS, dT int32
	var dU, b6, o, dV, dW, af, b7, b8, F, dX, dY, aK, aL, b9, ca, cb int32
	var cc, R, cd, ce, G, e, cf, cg, ch, ci, cj, ck, dZ, d0, d1, d2 int32
	var cl, cm, cn, A, co, d3, d4, ag, cp, cq, cr, s, d5, cs, d6, ct int32
	var d7, d8, t, cu, cv, cw, cx, d9, aM, ea, S, cy, cz, eb, ec, ed int32
	var cA, u, ee, cB, ef, cC, eg, eh, H, cD, cE, cF, cG, cH, cI, ei int32
	var ej, T, cJ, cK, cL, cM, ah, ai, U, aj, cN, cO, I, J, K, cP int32
	var cQ, ak, al, cR, B, C, cS, p, q, cT, cU, cV, cW, j, am, cX int32
	var cY, cZ, V int32
	var ek int64
	_, _ = c6, db
	aN = 0
	c0 = m.G0
	b = c0 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	c1 = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(c1)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ek
	if l3 == aN {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto c
	}
	if an == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 8567
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 122704
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Y+122245, b)
	a = m.M
c:
	cZ = m.G1
	Fn4655(m, cZ+8540, 871, cZ+2246)
	a = m.M
	V = 0
g:
	m.G0 = b + 64
	return V
D:
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[83])))
	at = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	de = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dd, at, de)
	a = m.M
	if L == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		n = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
	n = L
E:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[85])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto af
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, n, a0)
	a = m.M
	r = dk
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if r == 0 {
		goto ah
	}
	if 1073741823 < Z {
		goto F
	}
	a2 = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dn = m.G27
	if dm == dn {
		goto ai
	}
	N = r
	E = 0
	a7 = aQ
	a8 = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	y = Fn4652(m, N, a7, a8)
	a = m.M
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
G:
	if y == 0 {
		goto d
	}
	if f == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	do = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[86])))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bk == 0 {
		goto ak
	}
	dq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	l = dq
al:
	bQ = 882
	if l != 0 {
		goto am
	}
	B = 0
	C = bQ
e:
	cS = m.G1
	Fn4655(m, cS+8540, C, cS+2246)
	a = m.M
	p = B
	q = 0
f:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto H
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if p == 0 {
		j = q
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		j = q
		goto b
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		V = j
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		V = j
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		V = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = j
	goto g
an:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
ao:
	as = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
ap:
	dc = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = as
	g = dc
	goto D
aq:
	if v == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	aQ = b + 60
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aq = c7
ar:
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	if w == 0 {
		goto as
	}
	c8 = m.G5
	if w != c8 {
		goto an
	}
as:
	aR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aR != 0 {
		aq = aR
		goto ar
	}
	ar = 0
	x = ar
	f = ar
	g = ar
	goto D
B:
	if l2 != 1 {
		goto ad
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	ap = X
	goto n
C:
	c2 = m.G1
	c3 = Fn4764(m, l3, l1+l2<<2, b+56, b+52, l2, an, c2+8567)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c3 < 0 {
		goto aq
	}
	if l2 != 0 {
		ap = v
		goto n
	}
	if v != 0 {
		ap = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 8567
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 122704
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, W+122245, b+32)
	a = m.M
	goto c
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aO {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aO + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto C
ak:
	dI = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	l = dI
	goto al
d:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if bm != 0 {
		goto av
	}
	d = 0
aw:
	ds = m.G17
	z = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = m.G10
	if d == z {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(dt)))
	if d == k {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto I
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dw&64 == 0 {
		goto I
	}
	if z == 0 {
		goto ax
	}
	O = 1
	if d == z {
		h = O
		goto a
	}
	if d == k {
		h = O
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aw != 0 {
		goto ay
	}
	ax = d
az:
	if ax == 0 {
		goto aA
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bn != z {
		ax = bn
		goto az
	}
	h = O
a:
	aa = h
p:
	bw = aa
aB:
	if bw == 0 {
		goto aC
	}
o:
	ab = *(*int32)(unsafe.Add(a, uint32(D)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bx
	if ab == bx {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	dC = m.G21
	bA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < bA {
		goto aD
	}
	dD = m.G21
	*(*int32)(unsafe.Add(a, uint32(dD))) = bA + 1
aD:
	bB = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = x
	if ac == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	dE = m.G21
	if g == 0 {
		j = dE
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	dF = m.G21
	if 1073741823 < bG {
		j = dF
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bH
	dG = m.G21
	if bH != 0 {
		j = dG
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dH = m.G21
	j = dH
	goto b
ae:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aE
	}
	df = m.G13
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	aZ = Fn4658(m, at)
	a = m.M
	if aZ == 0 {
		goto d
	}
	n = aZ
	goto E
af:
	dl = m.Env.PyObject_GetAttr(m, n, a0)
	a = m.M
	r = dl
	goto ag
ah:
	if 1073741823 < Z {
		goto d
	}
	bl = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
ai:
	au = *(*int32)(unsafe.Add(a, uint32(r)+8))
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	N = au
	E = av
	a7 = b + 56
	a8 = 2
	goto aj
av:
	dr = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	d = dr
	goto aw
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = x
	if ad == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bP = m.G1
	Fn4655(m, bP+8540, 876, bP+2246)
	a = m.M
	j = 0
	goto b
I:
	dA = m.Env.PyErr_GivenExceptionMatches(m, d, z)
	a = m.M
	if dA != 0 {
		goto o
	}
	dB = m.Env.PyErr_GivenExceptionMatches(m, d, k)
	a = m.M
	bw = dB
	goto aB
ax:
	br = 1
	if d == k {
		h = br
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aC == 0 {
		goto aH
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if 1 <= bs {
		goto aI
	}
	aa = 0
	goto p
aA:
	dx = m.G15
	if z == dx {
		h = O
		goto a
	}
	aB = d
aJ:
	if aB == 0 {
		goto aK
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bq != k {
		aB = bq
		goto aJ
	}
	h = O
	goto a
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if !(1 <= bo) {
		aa = 0
		goto p
	}
	ay = aw + 16
	az = bo + -1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = base.B2i32(bp == z) | base.B2i32(bp == k)
	if aA != 0 {
		h = aA
		goto a
	}
	if az != 0 {
		ay = ay + 4
		az = az + -1
		goto aL
	}
	h = aA
	goto a
aK:
	dy = m.G15
	aa = base.B2i32(k == dy)
	goto p
aH:
	aF = d
aM:
	if aF == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if bv != k {
		aF = bv
		goto aM
	}
	h = br
	goto a
aI:
	aD = aC + 16
	aE = bs + -1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(aD)))
	bu = base.B2i32(bt == k)
	if bt == k {
		h = bu
		goto a
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE + -1
		goto aO
	}
	h = bu
	goto a
aN:
	dz = m.G15
	h = base.B2i32(k == dz)
	goto a
am:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bR + 1
aP:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	i = m.Env.PyObject_VectorcallMethod(m, dK, b+56, int32(-2147483647), aG)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto w
	}
	aH = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		bU = aH
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT
aQ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if i == 0 {
		B = aG
		C = bQ
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dM = m.G28
	if dL != dM {
		goto K
	}
	dN = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, i)
	a = m.M
	if dN == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if bW <= 1073741823 {
		goto aR
	}
	c = i
x:
	P = 884
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch dP + 1 {
	case 0:
		B = c
		C = P
		goto e
	default:
	case 2:
		goto aS
	}
	b0 = m.G21
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		p = c
		q = b0
		goto f
	}
	b2 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	p = c
	q = b2
	goto f
h:
	cR = m.G1
	Fn4655(m, cR+8540, al, cR+2246)
	a = m.M
	p = ak
	q = 0
	goto f
i:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		ak = I
		al = K
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		ak = I
		al = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ak = I
	al = K
	goto h
y:
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto L
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if ai == 0 {
		ak = ah
		al = aj
		goto h
	}
	I = ah
	J = ai
	K = aj
	goto i
M:
	ah = cK
	ai = 0
	U = cL
	aj = cM
	goto y
N:
	if 1073741823 < aI {
		c = ae
		goto x
	}
	bZ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ
	if bZ != 0 {
		c = ae
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = ae
	goto x
K:
	bY = m.Env.PySequence_List(m, i)
	a = m.M
	if bY != 0 {
		goto aT
	}
	cK = 0
	cL = i
	cM = 882
	goto M
aR:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	ae = i
	aI = bX
	goto N
aT:
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bY
	aI = dO
	goto N
aS:
	b3 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[83])))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[88])))
	dR = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, aJ, dR)
	a = m.M
	if Q == 0 {
		goto aU
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		o = Q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4 + 1
	o = Q
O:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dV == 0 {
		goto aV
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(dW)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		F = af
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	F = af
P:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dY = m.G27
	if dX == dY {
		goto aW
	}
	R = o
	cd = -2147483647
	ce = aQ
	G = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	e = Fn4652(m, R, ce, cd)
	a = m.M
	if G == 0 {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ch {
		goto Q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ci
	if ci != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if e == 0 {
		B = c
		C = P
		goto e
	}
	dZ = m.G22
	if e == dZ {
		goto S
	}
	d0 = m.G21
	if e == d0 {
		goto S
	}
	d1 = m.G5
	if e != d1 {
		goto aY
	}
S:
	d2 = m.G22
	cn = base.B2i32(e == d2)
aZ:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn == 0 {
		goto a0
	}
	if 1073741823 < A {
		goto T
	}
	co = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d3 == 0 {
		goto a1
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d4)))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		s = ag
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cp + 1
	s = ag
U:
	d5 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[89])))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if ct == 0 {
		goto a2
	}
	d7 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, s, cs)
	a = m.M
	t = d7
a3:
	cu = 884
	if t == 0 {
		cK = c
		cL = s
		cM = cu
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
V:
	cx = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[83])))
	aM = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[90])))
	ea = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aM, ea)
	a = m.M
	if S == 0 {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cy {
		u = S
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cy + 1
	u = S
W:
	ee = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[91])))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if cC == 0 {
		goto a5
	}
	eg = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, u, cB)
	a = m.M
	H = eg
a6:
	if H == 0 {
		ah = c
		ai = t
		U = u
		aj = cu
		goto y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto Y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		goto Z
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cI
	if cI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	ei = m.G21
	ej = m.G22
	if t == H {
		goto a7
	}
	T = ei
a8:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		p = c
		q = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cJ + 1
	p = c
	q = T
	goto f
aU:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto a9
	}
	dS = m.G13
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, b5, dT)
	a = m.M
	if dU == 0 {
		B = c
		C = P
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	b6 = Fn4658(m, aJ)
	a = m.M
	if b6 == 0 {
		B = c
		C = P
		goto e
	}
	o = b6
	goto O
aV:
	b8 = Fn4787(m, c, 0)
	a = m.M
	if b8 != 0 {
		F = b8
		goto P
	}
	I = c
	J = o
	K = 884
	goto i
aW:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9 + 1
ba:
	ca = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ca + 1
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	R = aK
	cd = 2
	ce = b + 56
	G = aL
	goto aX
aY:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aZ
	}
	ah = c
	ai = cl
	U = e
	aj = 884
	goto y
a1:
	cq = 0
	cr = Fn4787(m, c, cq)
	a = m.M
	if cr == cq {
		B = c
		C = P
		goto e
	}
	s = cr
	goto U
a0:
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	p = c
	q = e
	goto f
a2:
	d8 = m.Env.PyObject_GetAttr(m, s, cs)
	a = m.M
	t = d8
	goto a3
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto ab
	}
	eb = m.G13
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, cz, ec)
	a = m.M
	if ed != 0 {
		goto bc
	}
	I = c
	J = t
	K = 884
	goto i
ab:
	cA = Fn4658(m, aM)
	a = m.M
	if cA != 0 {
		u = cA
		goto W
	}
	I = c
	J = t
	K = 884
	goto i
bc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a5:
	eh = m.Env.PyObject_GetAttr(m, u, cB)
	a = m.M
	H = eh
	goto a6
a7:
	T = ej
	goto a8
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cu, b, aD, N, aE, ae, aF, af, aG, ag, aH, ah, cv, cw, ai int32
	var aI, aj, aJ, ak, aK, O, cx, cy, cz, al, cA, cB, aL, aM, am, an int32
	var cC, ao, ap, w, x, cD, cE, cF, cG, aN, i, p, aO, aP, cH, cI int32
	var cJ, d, aQ, aR, cK, cL, cM, cN, aS, aT, aU, aV, cO, aq, cP, B int32
	var aW, aX, cQ, cR, cS, aY, o, aZ, P, a0, a1, cT, ar, cU, C, a2 int32
	var a3, cV, cW, cX, a4, as, a5, l, cY, a6, cZ, a7, c0, c1, f, at int32
	var a8, a9, au, c2, ba, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var Q, bb, g, de, bc, df, bd, dg, dh, n, R, di, be, dj, bf, dk int32
	var dl, e, bg, bh, av, dm, bi, bj, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, S, dy, T, aw, bk, j, ax, dz, dA, dB, bl, dC, dD int32
	var bm, bn, bo, bp, bq, y, br, bs, bt, bu, dE, dF, ay, az, bv, bw int32
	var bx, by, bz, bA, k, z, bB, dG, q, bC, U, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, r, dH, dI, dJ, bN, bO, bP, V, aA, dK, dL int32
	var dM, bQ, bR, dN, dO, h, bS, bT, bU, bV, dP, dQ, bW, bX, aB, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, A, D, E, F, b6, b7, G, H, I int32
	var J, b8, b9, s, t, u, ca, cb, cc, cd, c, ce, W, cf, cg, v int32
	var X, ch, ci, Y, cj, ck, Z, cl, cm, K, aa, dR, dS, dT, ab, cn int32
	var co, ac, cp, cq, ad, cr, cs, ct, L int32
	var dU, dV int64
	_, _ = cz, dT
	aC = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dV
	if l3 == aC {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
		goto t
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 99666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27185
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, O+122245, b)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ct = m.G1
	Fn5788(m, ct+99607, 62, ct+2753)
	a = m.M
	L = 0
f:
	m.G0 = b + 112
	return L
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ab == 0 {
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 99666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27185
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, aa+122245, b+32)
	a = m.M
	goto d
X:
	K = x + 2
	goto c
Y:
	K = x + 3
	goto c
Z:
	K = l2 + an
	goto c
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+80, int32(-2147483645), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if d == 0 {
		goto ab
	}
	cK = m.G22
	if d == cK {
		goto x
	}
	cL = m.G21
	if d == cL {
		goto x
	}
	cM = m.G5
	if d != cM {
		goto ac
	}
x:
	cN = m.G22
	aU = base.B2i32(d == cN)
ad:
	if aU == 0 {
		goto b
	}
	if aP == d {
		goto b
	}
	aV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[95])))
	aq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[96])))
	cP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cO, aq, cP)
	a = m.M
	if B == 0 {
		goto ae
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		o = B
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aW + 1
	o = B
y:
	aZ = m.Env.PyObject_IsInstance(m, d, o)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if aZ == -1 {
		goto af
	}
	if 1073741823 < P {
		goto z
	}
	a0 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aZ == 0 {
		goto b
	}
	a1 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[95])))
	ar = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[97])))
	cU = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ar, cU)
	a = m.M
	if C == 0 {
		goto ag
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		l = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
	l = C
A:
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[98])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a7 == 0 {
		goto ah
	}
	c0 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c0
ai:
	at = 0
	if f != 0 {
		goto aj
	}
	b4 = l
	b5 = 65
ak:
	A = b4
	D = 0
	E = b5
	F = at
j:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto B
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if f == 0 {
		s = D
		t = E
		u = F
		goto k
	}
	G = D
	H = E
	I = f
	J = F
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b8 {
		s = G
		t = H
		u = J
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 != 0 {
		s = G
		t = H
		u = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = G
	t = H
	u = J
k:
	if s == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	if u == 0 {
		c = t
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		c = t
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
a:
	ce = m.G1
	Fn5788(m, ce+99607, c, ce+2753)
	a = m.M
	W = 0
al:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		v = W
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		v = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = W
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if X == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Y == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		L = v
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		L = v
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		L = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	L = v
	goto f
D:
	aL = 3
	aM = l2 & aL
	if aM == aL {
		ap = l2
		goto am
	}
	am = b + 56 + l2<<2
	an = 0
an:
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	if cC == 0 {
		goto Z
	}
	ao = an + 1
	if aM^ao != 3 {
		am = am + 4
		an = ao
		goto an
	}
	ap = l2 + ao
am:
	if uint32(l2) < 3 {
		goto g
	}
	w = b + 56 + ap<<2
	x = ap
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if cD == 0 {
		K = x
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cE != 0 {
		goto ap
	}
	K = x + 1
	goto c
U:
	al = 0
	cA = m.G1
	cB = Fn5889(m, l3, aE, b+80, al, b+56, l2, N, cA+99666, al)
	a = m.M
	if cB < al {
		goto d
	}
	goto D
t:
	if l2 != 3 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aI {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aI + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aK {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	goto g
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = 0
	cv = m.G1
	cw = Fn5889(m, l3, aE, b+80, ah, b+56, l2, N, cv+99666, ah)
	a = m.M
	if cw < ah {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto D
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto u
V:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	goto v
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cF == 0 {
		goto X
	}
	cG = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cG == 0 {
		goto Y
	}
	aN = x + 4
	if aN != 3 {
		w = w + 16
		x = aN
		goto ao
	}
	goto g
ab:
	aT = m.G1
	Fn5788(m, aT+99607, 63, aT+2753)
	a = m.M
	v = 0
	goto m
ac:
	aS = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aS {
		aU = aS
		goto ad
	}
	c = 64
	goto a
aw:
	b1 = 0
	if k == b1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		goto p
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	if b3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	G = b1
	H = 65
	I = z
	J = y
	goto C
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto ax
	}
	dH = m.G1
	dI = m.G6
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	m.Env.PyErr_SetString(m, dJ, dH+50908)
	a = m.M
	c = 70
	goto a
ae:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto E
	}
	cQ = m.G13
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, aX, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = 64
	goto a
E:
	aY = Fn5791(m, aq)
	a = m.M
	if aY != 0 {
		o = aY
		goto y
	}
	c = 64
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
af:
	as = 64
	if 1073741823 < P {
		c = as
		goto a
	}
	a5 = P + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		c = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = as
	goto a
ag:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto F
	}
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, a3, cW)
	a = m.M
	if cX != 0 {
		goto az
	}
	c = 65
	goto a
F:
	a4 = Fn5791(m, ar)
	a = m.M
	if a4 != 0 {
		l = a4
		goto A
	}
	c = 65
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	c1 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c1
	goto ai
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c2 = m.G26
	if au != c2 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		g = i
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ba + 1
	g = i
H:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[99])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aB
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, d, bc)
	a = m.M
	n = dg
aC:
	R = 66
	if n == 0 {
		b4 = g
		b5 = R
		goto ak
	}
	di = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[100])))
	dj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bf == 0 {
		goto aD
	}
	dk = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	e = dk
aE:
	if e == 0 {
		A = g
		D = n
		E = R
		F = at
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G26
	if av != dm {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if bi <= 1073741823 {
		goto aG
	}
	j = e
q:
	ax = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dC = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	y = Fn5890(m, b+80, 5, dC+dD+46, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if y == 0 {
		A = g
		D = j
		E = R
		F = at
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G27
	if dE == dF {
		goto aH
	}
	bz = b + 72
	bA = -2147483647
	k = 0
	z = f
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bB = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dG
	q = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[105])))
	if q == 0 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC + 1
aJ:
	U = m.Env.PyObject_Vectorcall(m, z, bz, bA, q)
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
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	if U != 0 {
		goto aK
	}
	c = 65
	goto a
aA:
	c3 = m.G24
	if au != c3 {
		goto aL
	}
	c4 = m.G24
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+44))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	Q = c6
O:
	if Q != 0 {
		g = Q
		goto H
	}
	bb = 0
	G = bb
	H = 66
	I = f
	J = bb
	goto C
aL:
	c7 = m.G25
	if au == c7 {
		c8 = m.G25
		c9 = *(*int32)(unsafe.Add(a, uint32(c8)+44))
		da = m.T0[c9].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		Q = da
		goto O
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[106])))
	dd = m.Env.PyObject_Format(m, i, dc)
	a = m.M
	Q = dd
	goto O
aB:
	dh = m.Env.PyObject_GetAttr(m, d, bc)
	a = m.M
	n = dh
	goto aC
aD:
	dl = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	e = dl
	goto aE
P:
	if 1073741823 < aw {
		j = T
		goto q
	}
	bk = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		j = T
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = T
	goto q
aF:
	dn = m.G24
	if av != dn {
		goto aM
	}
	do = m.G24
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	S = dq
Q:
	if S != 0 {
		goto aN
	}
	A = g
	D = 0
	E = R
	F = e
	goto j
aG:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	T = e
	aw = bj
	goto P
aM:
	dr = m.G25
	if av == dr {
		ds = m.G25
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		S = du
		goto Q
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	dx = m.Env.PyObject_Format(m, e, dw)
	a = m.M
	S = dx
	goto Q
aN:
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	T = S
	aw = dy
	goto P
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bw + 1
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	bz = b + 68
	bA = 2
	k = az
	z = ay
	goto aI
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bN + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bO = b + 72
	bP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[107])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	if aA != dK {
		goto aR
	}
	bQ = 24
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(V+bQ)))
	if bR == 0 {
		goto S
	}
	dN = m.T0[bR].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, bO, -2147483646, 0)
	a = m.M
	h = dN
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto T
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	bU = 70
	if h == 0 {
		c = bU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bV + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, dQ, b+68, int32(-2147483645), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto s
	}
	aB = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		bZ = aB
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto s
	}
	bZ = bY
aV:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if bW == 0 {
		c = bU
		goto a
	}
	W = bW
	goto al
S:
	dO = m.Env.PyObject_VectorcallDict(m, V, bO, int32(-2147483646), int32(0))
	a = m.M
	h = dO
	goto aT
aR:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+85)))
	if dL&8 == 0 {
		goto S
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	bQ = dM
	goto aS
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aW, cJ, Y, aX, ax, aY, ay, aZ, cK, cL, az, a0, aA, a1 int32
	var Z, cM, cN, cO, cP, cQ, a2, aB, aC, a3, cR, a4, a5, aD, B, C int32
	var cS, cT, cU, cV, a6, cW, aa, ab, a7, a8, a9, aE, i, ba, cX, aF int32
	var cY, K, bb, bc, cZ, c0, c1, bd, j, be, bf, c2, c3, D, aG, c4 int32
	var bg, c5, bh, c6, c7, E, bi, c8, c9, aH, aI, bj, bk, bl, bm, bn int32
	var L, F, bo, aJ, bp, bq, br, bs, bt, bu, bv, bw, da, db, aK, bx int32
	var dc, dd, ac, de, by, df, bz, dg, c, aL, dh, bA, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, ad, k, dt, bB, du, bC, dv, dw, f int32
	var aM, dx, bD, bE, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, ae int32
	var bF, bG, dJ, aN, af, bH, d, dK, dL, o, g, bI, aO, dM, bJ, bK int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ag, dY, ah, aP, bL int32
	var e, bM, dZ, aQ, d0, N, bN, bO, d1, d2, d3, bP, l, bQ, d4, aR int32
	var d5, O, bR, bS, d6, d7, d8, bT, p, aS, G, bU, bV, h, bW, bX int32
	var bY, bZ, aT, d9, b0, b1, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, ai, b2, el, aU, aj, b3, n, b4, em, en, b5, eo, ep, eq, er int32
	var P, b6, ak, al, am, b7, b8, an, aV, q, r, s, t, ao, ap, H int32
	var aq, ar, b9, ca, cb, cc, cd, Q, R, S, T, U, V, ce, cf, u int32
	var v, w, x, y, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, I, J, cu, z, A, cv, cw, cx, cy, as, cz, cA, at, cB int32
	var cC, W, au, es, et, eu, av, cD, cE, aw, cF, cG, cH, X int32
	var ev int64
	_, _ = cO, eu
	cI = m.G0
	b = cI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aW = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto d
	}
	if Y == 0 {
		goto w
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto x
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 56965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 27185
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, Z+122245, b)
	a = m.M
e:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw == 0 {
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	cH = m.G1
	Fn6502(m, cH+56935, 57, cH+1981)
	a = m.M
	X = 0
f:
	m.G0 = b + 96
	return X
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av == 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cD {
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cE
	if cE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au + 56965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au + 27185
	es = m.G10
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_Format(m, et, au+122245, b+32)
	a = m.M
	goto d
ad:
	W = B + 2
	goto b
ae:
	W = B + 3
	goto b
g:
	cW = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cW == ab {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a7 < 1073741824 {
		a9 = a7
		aE = ab
		goto y
	}
	i = ab
z:
	ba = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	aF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[113])))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aF, cY)
	a = m.M
	if K == 0 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		j = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bb + 1
	j = K
A:
	be = 62
	bf = 0
	c2 = m.G5
	c3 = m.G26
	D = m.Env.PyNumber_Or(m, c3, c2)
	a = m.M
	if D != 0 {
		goto ah
	}
	aG = 0
	Q = bf
	R = aG
	S = j
	T = aG
	U = be
	V = aG
B:
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		u = Q
		v = R
		w = T
		x = U
		y = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	u = Q
	v = R
	w = T
	x = U
	y = V
j:
	if v == 0 {
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cg {
		goto k
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ch
	if ch != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if w == 0 {
		I = u
		J = x
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		I = u
		J = x
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		I = u
		J = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = u
	J = x
c:
	cu = m.G1
	Fn6502(m, cu+56935, J, cu+1981)
	a = m.M
	z = I
	A = 0
m:
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto C
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if z == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if as == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
o:
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at == 0 {
		X = A
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cB {
		X = A
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cC
	if cC != 0 {
		X = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	X = A
	goto f
D:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		aD = l2
		goto ai
	}
	aB = l2
	aC = b + 56 + l2<<2
	a3 = a2
aj:
	cR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cR == 0 {
		W = aB
		goto b
	}
	a4 = aB + 1
	a5 = a3 + -1
	if a5 != 0 {
		aB = a4
		aC = aC + 4
		a3 = a5
		goto aj
	}
	aD = a4
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	B = aD
	C = b + 56 + aD<<2
ak:
	cS = *(*int32)(unsafe.Add(a, uint32(C)))
	if cS == 0 {
		W = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cT != 0 {
		goto al
	}
	W = B + 1
	goto b
aa:
	cP = m.G1
	cQ = Fn6548(m, l3, aX, b+64, b+56, l2, Y, cP+56965)
	a = m.M
	if cQ < 0 {
		goto d
	}
	goto D
w:
	if l2 != 2 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto g
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	cK = m.G1
	cL = Fn6548(m, l3, aX, b+64, b+56, l2, Y, cK+56965)
	a = m.M
	if cL < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto D
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	goto x
al:
	cU = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cU == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cV == 0 {
		goto ae
	}
	a6 = B + 4
	if a6 != 2 {
		B = a6
		C = C + 16
		goto ak
	}
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
	i = aE
	goto z
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a8 {
		i = aa
		goto z
	}
	a9 = a8
	aE = aa
	goto y
p:
	I = 0
	J = 62
	goto c
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aq
	}
	cZ = m.G13
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bc, c0)
	a = m.M
	if c1 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bd = Fn6504(m, aF)
	a = m.M
	if bd == 0 {
		goto p
	}
	j = bd
	goto A
ar:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto E
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	cs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cs {
		z = c
		A = an
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ct
	if ct != 0 {
		z = c
		A = an
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = c
	A = an
	goto m
ah:
	c4 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[114])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bh == 0 {
		goto as
	}
	c6 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	E = c6
at:
	if E != 0 {
		goto au
	}
	bi = 0
	Q = bf
	R = D
	S = j
	T = bi
	U = be
	V = bi
	goto B
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	E = c7
	goto at
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c9 = m.G27
	if c8 == c9 {
		goto av
	}
	bn = b + 68
	L = j
	F = 0
	bo = -2147483646
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	aJ = Fn6499(m, L, bn, bo)
	a = m.M
	if F == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if aJ == 0 {
		goto p
	}
	da = m.G5
	if aJ != da {
		c = aJ
		goto r
	}
	db = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[115])))
	bx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bx {
		ac = aK
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bx + 1
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[115])))
	ac = dd
ax:
	de = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < by {
		c = ac
		goto r
	}
	df = m.G5
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = bz
	if bz != 0 {
		c = ac
		goto r
	}
	dg = m.G5
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	c = ac
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = m.G26
	if aL != dh {
		goto ay
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		k = c
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
	k = c
K:
	dt = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[116])))
	du = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bC == 0 {
		goto az
	}
	dv = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	f = dv
aA:
	if f != 0 {
		goto aB
	}
	bF = 0
aC:
	bG = 0
	q = 0
	r = bF
	s = bG
	t = bG
a:
	ao = q
	ap = r
	H = 0
	aq = s
	ar = t
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if H == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cb {
		goto s
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cc
	if cc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	cd = 66
	if ap == 0 {
		u = c
		v = ao
		w = aq
		x = cd
		y = ar
		goto j
	}
	Q = c
	R = ao
	S = ap
	T = aq
	U = cd
	V = ar
	goto B
av:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	bn = b + 64
	L = aH
	F = aI
	bo = 3
	goto aw
ay:
	di = m.G24
	if aL != di {
		goto aF
	}
	dj = m.G24
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
	dl = m.T0[dk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ad = dl
O:
	if ad != 0 {
		k = ad
		goto K
	}
	I = c
	J = 66
	goto c
aF:
	dm = m.G25
	if aL == dm {
		dn = m.G25
		do = *(*int32)(unsafe.Add(a, uint32(dn)+44))
		dp = m.T0[do].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ad = dp
		goto O
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[117])))
	ds = m.Env.PyObject_Format(m, c, dr)
	a = m.M
	ad = ds
	goto O
az:
	dw = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	f = dw
	goto aA
h:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	g = Fn6499(m, dL, b+68, -2147483647)
	a = m.M
	if g != 0 {
		goto aG
	}
	bI = 0
	q = bI
	r = bI
	s = o
	t = d
	goto a
P:
	if 1073741823 < aN {
		d = af
		goto h
	}
	bH = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		d = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = af
	goto h
aH:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = dJ
	af = ae
	goto P
aB:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dx = m.G26
	if aM != dx {
		goto aI
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if bD <= 1073741823 {
		goto aJ
	}
	d = f
	goto h
aI:
	dy = m.G24
	if aM != dy {
		goto aK
	}
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+44))
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ae = dB
Q:
	if ae != 0 {
		goto aH
	}
	bF = f
	goto aC
aJ:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	aN = bE
	af = f
	goto P
aK:
	dC = m.G25
	if aM == dC {
		dD = m.G25
		dE = *(*int32)(unsafe.Add(a, uint32(dD)+44))
		dF = m.T0[dE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ae = dF
		goto Q
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[117])))
	dI = m.Env.PyObject_Format(m, f, dH)
	a = m.M
	ae = dI
	goto Q
aG:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dM = m.G26
	if aO != dM {
		goto aL
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if bJ <= 1073741823 {
		goto aM
	}
	e = g
t:
	bM = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[112])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[119])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, aQ, d0)
	a = m.M
	if N == 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		l = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bN + 1
	l = N
R:
	bQ = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
	aR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[120])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aR, d5)
	a = m.M
	if O == 0 {
		goto aO
	}
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bR {
		p = O
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bR + 1
	p = O
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	G = Fn6499(m, p, b+68, -2147483647)
	a = m.M
	if G == aS {
		ao = e
		ap = l
		H = p
		aq = aS
		ar = d
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	h = Fn6499(m, l, b+68, -2147483647)
	a = m.M
	if h != 0 {
		goto aP
	}
	q = e
	r = l
	s = G
	t = d
	goto a
U:
	if 1073741823 < aP {
		e = ah
		goto t
	}
	bL = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		e = ah
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = ah
	goto t
aL:
	dN = m.G24
	if aO != dN {
		goto aQ
	}
	dO = m.G24
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+44))
	dQ = m.T0[dP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ag = dQ
V:
	if ag != 0 {
		goto aR
	}
	q = 0
	r = g
	s = o
	t = d
	goto a
aM:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	ah = g
	aP = bK
	goto U
aQ:
	dR = m.G25
	if aO == dR {
		dS = m.G25
		dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
		dU = m.T0[dT].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ag = dU
		goto V
	}
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[117])))
	dX = m.Env.PyObject_Format(m, g, dW)
	a = m.M
	ag = dX
	goto V
aR:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag
	aP = dY
	goto U
u:
	q = e
	r = 0
	s = aV
	t = d
	goto a
aN:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aS
	}
	d1 = m.G13
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bO, d2)
	a = m.M
	if d3 == 0 {
		aV = o
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bP = Fn6504(m, aQ)
	a = m.M
	if bP == 0 {
		aV = o
		goto u
	}
	l = bP
	goto R
aO:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto aT
	}
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bS, d7)
	a = m.M
	if d8 == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bT = Fn6504(m, aR)
	a = m.M
	if bT == 0 {
		q = e
		r = l
		s = o
		t = d
		goto a
	}
	p = bT
	goto S
aP:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto W
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bX
	if bX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto X
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
X:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G26
	if aT != d9 {
		goto aU
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b0 <= 1073741823 {
		goto aV
	}
	n = h
v:
	b4 = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	eo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(n)+8))
	P = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = 25
	al = 31
	am = 7
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	an = Fn6550(m, b+64, 6, eo+ep+eq+er+P, b6<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b6)>>(uint(P)%32))&am|(b5<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b5)>>(uint(P)%32))&am)|(b7<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b7)>>(uint(P)%32))&am)|(b8<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(b8)>>(uint(P)%32))&am))
	a = m.M
	if an != 0 {
		goto ar
	}
	aV = n
	goto u
Y:
	if 1073741823 < aU {
		n = aj
		goto v
	}
	b3 = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		n = aj
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = aj
	goto v
aU:
	ea = m.G24
	if aT != ea {
		goto aW
	}
	eb = m.G24
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ai = ed
Z:
	if ai != 0 {
		goto aX
	}
	b2 = 0
	ao = e
	ap = b2
	H = h
	aq = b2
	ar = d
	goto L
aV:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	aU = b1
	aj = h
	goto Y
aW:
	ee = m.G25
	if aT == ee {
		ef = m.G25
		eg = *(*int32)(unsafe.Add(a, uint32(ef)+44))
		eh = m.T0[eg].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ai = eh
		goto Z
	}
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[117])))
	ek = m.Env.PyObject_Format(m, h, ej)
	a = m.M
	ai = ek
	goto Z
aX:
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = el
	aj = ai
	goto Y
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 64222
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 122704
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+122245, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn7159(m, a8+64164, 167, a8+2508)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn7159(m, a9+64164, 181, a9+2508)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[125])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn7287(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+64222)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 64222
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 122704
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+122245, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+64768, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 181
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn7159(m, cS+64164, H, cS+2508)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 181
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 181
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[126])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[127])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[128])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[128]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+963492+bj<<2)+3268))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	c = Fn7304(m, dx, dw+3874, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G29
	if bt == dC {
		goto ag
	}
	dD = m.G28
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[125])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 183
c:
	cr = m.G1
	Fn7159(m, cr+64164, B, cr+2508)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn7169(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+52540, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 27185
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G17
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+122329, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn7159(m, bA+33871, 181, bA+2508)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 27185
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+52540, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 122704
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 122704
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 27185
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn7311(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G22
	if n == d5 {
		goto aw
	}
	d6 = m.G21
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G22
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 188
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[135])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 183
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 184
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 186
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 186
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 187
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 191
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 188
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cD, b, aC, cE, J, aD, ai, aE, aj, aF, cF, cG, ak, aG, al, aH int32
	var K, cH, cI, cJ, cK, cL, aI, am, an, aJ, cM, aK, aL, ao, x, y int32
	var cN, cO, cP, cQ, aM, l, g, ap, z, cR, aq, q, cS, aN, ar, aO int32
	var as, aP, cT, L, d, e, cU, aQ, cV, aR, cW, cX, h, aS, aT, aU int32
	var aV, cY, cZ, c0, c1, c, N, aW, c2, aX, c3, aY, c4, c5, n, aZ int32
	var a0, a1, c6, O, c7, a2, c8, c9, o, F, a3, a4, P, a5, da, a6 int32
	var db, dc, f, a7, a8, dd, de, df, G, a9, at, ba, bb, bc, bd, be int32
	var Q, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, au, bp, bq, br, bs int32
	var bt, A, B, R, S, bu, bv, bw, r, i, C, T, bx, by, bz, bA int32
	var dg, s, p, dh, bB, di, dj, dk, dl, dm, av, bC, aw, bD, dn, bE int32
	var ax, bF, do, dp, ay, bG, bH, bI, dq, dr, j, bJ, bK, bL, ds, dt int32
	var du, dv, bM, bN, bO, bP, dw, bQ, dx, az, bR, bS, aA, bT, bU, aB int32
	var bV, bW, bX, U, bY, bZ, b0, b1, b2, dy, b3, dz, b4, dA, dB, b5 int32
	var D, V, W, dC, dD, X, b6, b7, b8, b9, ca, cb, Y, t, k, cc int32
	var Z, cd, ce, cf, cg, ch, ci, aa, cj, ck, ab, cl, cm, ac, cn, co int32
	var cp, cq, cr, E, u, v, cs, ct, w, ad, cu, cv, ae, cw, cx, H int32
	var af, dE, dF, dG, ag, cy, cz, ah, cA, cB, cC, I int32
	var dH int64
	_, _, _ = cJ, dD, dG
	cD = m.G0
	b = cD - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cE
	dH = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dH
	if l3 == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto F
	}
	aD = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto G
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 18976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27185
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, K+122245, b)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cC = m.G1
	Fn8000(m, cC+18936, 2529, cC+3548)
	a = m.M
	I = 0
g:
	m.G0 = b + 96
	return I
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 18976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27185
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, af+122245, b+32)
	a = m.M
	goto e
ac:
	H = x + 2
	goto b
ad:
	H = x + 3
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aq = cR
ae:
	q = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q == 0 {
		goto af
	}
	cS = m.G5
	if q != cS {
		goto ag
	}
af:
	aN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if aN != 0 {
		aq = aN
		goto ae
	}
	ar = 0
	L = ar
	d = ar
	e = ar
ah:
	cU = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[138])))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aR == 0 {
		goto ai
	}
	cW = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	h = cW
aj:
	if h != 0 {
		goto ak
	}
	A = 0
	B = 2531
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = A
	i = B
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == C {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dg = m.G39
	if bA == bz {
		t = i
		k = C
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	p = *(*int32)(unsafe.Add(a, uint32(dg)))
	if s == p {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if bB&67108864 == 0 {
		goto al
	}
	di = Fn8176(m, s, p)
	a = m.M
	ay = di
H:
	if ay == 0 {
		t = i
		k = C
		goto a
	}
n:
	bG = m.G1
	Fn8000(m, bG+18936, i, bG+3548)
	a = m.M
	Fn8152(m, z, b+92, b+84, b+88)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bH + 1
am:
	bI = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	j = m.Env.PyObject_VectorcallMethod(m, dr, b+72, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto I
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bL = 2536
	if j != 0 {
		goto an
	}
	t = bL
	k = 0
a:
	cc = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = L
	if Z == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab == 0 {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto s
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cp {
		goto u
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	if cq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cr = m.G1
	Fn8000(m, cr+18936, t, cr+3548)
	a = m.M
	E = 0
i:
	if r == 0 {
		w = E
		goto v
	}
	u = r
	v = E
j:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		w = v
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		w = v
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = v
v:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		I = w
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		I = w
		goto g
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		I = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = w
	goto g
J:
	aI = (2 - l2) & 3
	if aI == 0 {
		ao = l2
		goto ao
	}
	am = l2
	an = b + 64 + l2<<2
	aJ = aI
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if cM == 0 {
		H = am
		goto b
	}
	aK = am + 1
	aL = aJ + -1
	if aL != 0 {
		am = aK
		an = an + 4
		aJ = aL
		goto ap
	}
	ao = aK
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ao
	y = b + 64 + ao<<2
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN == 0 {
		H = x
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cO != 0 {
		goto ar
	}
	H = x + 1
	goto b
Z:
	cK = m.G1
	cL = Fn8137(m, l3, aD, b+72, b+64, l2, J, cK+18976)
	a = m.M
	if cL < 0 {
		goto e
	}
	goto J
F:
	if l2 != 2 {
		goto ab
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aG + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto h
G:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cF = m.G1
	cG = Fn8137(m, l3, aD, b+72, b+64, l2, J, cF+18976)
	a = m.M
	if cG < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	goto G
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cP == 0 {
		goto ac
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cQ == 0 {
		goto ad
	}
	aM = x + 4
	if aM != 2 {
		x = aM
		y = y + 16
		goto aq
	}
	goto h
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
aw:
	as = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aP + 1
ax:
	cT = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	L = q
	d = as
	e = cT
	goto ah
ai:
	cX = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	h = cX
	goto aj
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bw
	goto d
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		r = c
		i = S
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		r = c
		i = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = c
	i = S
	goto d
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+56))
	if aU == 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto M
	}
	cY = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	c = cY
N:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto ay
	}
	if 1073741823 < N {
		goto O
	}
	aW = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	c2 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[141])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if aY == 0 {
		goto az
	}
	c4 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, g, aX)
	a = m.M
	n = c4
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	if n != 0 {
		goto aB
	}
	bw = 2532
	goto K
M:
	if aT == 0 {
		goto aC
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cZ != 0 {
		c0 = Fn8004(m, h, l)
		a = m.M
		c = c0
		goto N
	}
aC:
	c1 = Fn8005(m, h, l)
	a = m.M
	c = c1
	goto N
P:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	A = br
	B = bt
	goto c
aD:
	bp = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bp
	bq = 2533
	if bp != 0 {
		A = c
		B = bq
		goto c
	}
	br = c
	bs = F
	bt = bq
	goto P
aE:
	bn = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	bo = 2531
	au = 0
	if bn == au {
		br = au
		bs = h
		bt = bo
		goto P
	}
	A = au
	B = bo
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	r = c
	i = bm
	goto d
ay:
	if N <= 1073741823 {
		goto aE
	}
	bm = 2531
	goto Q
az:
	c5 = m.Env.PyObject_GetAttr(m, g, aX)
	a = m.M
	n = c5
	goto aA
aB:
	aZ = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if !(0 <= aZ) {
		R = n
		S = 2532
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto R
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aZ != 1 {
		goto aF
	}
	c7 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[141])))
	if O == 0 {
		goto aG
	}
	c8 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	o = c8
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o != 0 {
		goto aI
	}
	bw = 2533
	goto K
aF:
	da = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[142])))
	if O == 0 {
		goto aJ
	}
	db = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, a6)
	a = m.M
	f = db
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	a7 = 2534
	if f == 0 {
		A = c
		B = a7
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a8 + 1
aL:
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	G = m.Env.PyObject_VectorcallMethod(m, df, b+72, int32(-2147483645), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a9 < 1073741824 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
x:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	if G == bd {
		A = c
		B = a7
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = L
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	if Q == bf {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto y
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		u = c
		v = G
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		u = c
		v = G
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		u = c
		v = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = c
	v = G
	goto j
aG:
	c9 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	o = c9
	goto aH
aI:
	F = Fn7988(m, o, c)
	a = m.M
	if F == 0 {
		R = o
		S = 2533
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto S
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	Fn8035(m, F, P, P, P)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a5 <= 1073741823 {
		goto aD
	}
	bm = 2533
	goto Q
aJ:
	dc = m.Env.PyObject_GetAttr(m, g, a6)
	a = m.M
	f = dc
	goto aK
aM:
	at = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bb = at
aO:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto x
aN:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba
	goto aO
al:
	dj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+84))
	if -1 < dk {
		goto k
	}
	if -1 < bB {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if dl&1073741824 == 0 {
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if dm&64 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if av == 0 {
		goto aP
	}
	bC = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if bC < 1 {
		t = i
		k = C
		goto a
	}
	aw = av + 16
	bD = bC
aQ:
	dn = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dn == p {
		goto n
	}
	bE = bD + -1
	if bE == 0 {
		t = i
		k = C
		goto a
	}
	aw = aw + 4
	bD = bE
	goto aQ
k:
	dp = m.Env.PyErr_GivenExceptionMatches(m, s, p)
	a = m.M
	ay = dp
	goto H
aP:
	ax = s
aR:
	if ax == 0 {
		goto aS
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	if bF != p {
		ax = bF
		goto aR
	}
	goto n
aS:
	do = m.G15
	ay = base.B2i32(p == do)
	goto H
an:
	ds = m.G22
	if j == ds {
		goto T
	}
	dt = m.G21
	if j == dt {
		goto T
	}
	du = m.G5
	if j != du {
		goto aT
	}
T:
	dv = m.G22
	bN = base.B2i32(j == dv)
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if bN == 0 {
		goto aV
	}
	dw = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < bQ {
		goto aW
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = bQ + 1
aW:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bR {
		goto V
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bS
	if bS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto W
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto X
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bW
	if bW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
X:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = L
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if U == bY {
		goto A
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto A
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if d == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto B
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	dy = m.G5
	if e == 0 {
		E = dy
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	dz = m.G5
	if 1073741823 < b3 {
		E = dz
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	dA = m.G5
	if b4 != 0 {
		E = dA
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dB = m.G5
	E = dB
	goto i
aT:
	bM = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bM < 0 {
		t = bL
		k = j
		goto a
	}
	bN = bM
	goto aU
aV:
	b5 = m.Env.PyThreadState_Get(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if dC == D {
		goto Y
	}
	dD = m.Env.PyException_SetTraceback(m, W, D)
	a = m.M
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	*(*int32)(unsafe.Add(a, uint32(b5)+88)) = W
	if X == 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto C
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
C:
	if V == 0 {
		goto D
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto D
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	if D == 0 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ca {
		goto E
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	t = 2538
	k = Y
	goto a
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, Q, dc, ag, aE, dd, de, q, df, aF, dg, aG, ah, aH, dh int32
	var aI, di, aJ, ai, aK, dj, aL, dk, aM, aj, aN, dl, aO, dm, aP, ak int32
	var aQ, dn, aR, do, aS, al, aT, dp, aU, dq, aV, dr, c, ds, aW, dt int32
	var aX, du, aY, dv, aZ, dw, a0, dx, l, R, dy, dz, dA, a1, a2, S int32
	var a3, a4, T, a5, a6, U, a7, a8, V, a9, ba, W, bb, bc, bd, X int32
	var Y, am, an, ao, ap, be, dB, aq, dC, E, bf, bg, dD, dE, dF, bh int32
	var d, dG, bi, dH, ar, dI, F, bj, bk, dJ, dK, dL, bl, f, dM, dN int32
	var as, at, bm, bn, bo, bp, G, bq, r, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, g, bA, dO, au, dP, H, bB, bC, dQ, dR, dS, bD, h, dT int32
	var bE, dU, bF, dV, dW, i, bG, bH, bI, dX, dY, av, aw, bJ, bK, bL int32
	var bM, s, n, bN, bO, dZ, o, bP, t, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, d0, b0, d1, ax, d2, I, b1, b2, d3, d4, d5, b3, j int32
	var d6, b4, d7, b5, d8, d9, k, b6, ay, b7, b8, ea, eb, az, aA, b9 int32
	var ca, cb, cc, cd, J, ce, u, cf, cg, ch, ci, cj, ck, cl, cm, Z int32
	var cn, e, co, ec, cp, ed, ee, cq, cr, cs, ct, ef, eg, eh, ei, v int32
	var aB, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aC, K, L, N, O int32
	var cE, cF, cG, cH, cI, cJ, w, x, y, z, A, B, C, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, D, cY, p, aa, cZ int32
	var c0, ab, c1, c2, ac, c3, c4, ad, c5, c6, ae, c7, c8, af, c9, da int32
	var P int32
	var aD, ej, ek, el int64
	_ = dA
	db = m.G0
	b = db - 96
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	Q = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	ej = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = el
	if l3 == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag <= -1 {
		goto a
	}
	if ag == 0 {
		goto z
	}
	if l2 != 0 {
		goto A
	}
	aE = 0
	dd = m.G1
	de = Fn8994(m, l3, l1+l2<<2, b+32, b+64, aE, ag, dd+7266)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if de < aE {
		goto Z
	}
	if q != 0 {
		ah = q
		goto aa
	}
	df = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < aF {
		goto ab
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = aF + 1
ab:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	ah = aG
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aH != 0 {
		ai = aH
		goto ac
	}
	dh = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < aI {
		goto ad
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = aI + 1
ad:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	ai = aJ
ac:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		aj = aK
		goto ae
	}
	dj = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < aL {
		goto af
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = aL + 1
af:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aj = aM
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN != 0 {
		ak = aN
		goto ag
	}
	dl = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < aO {
		goto ah
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = aO + 1
ah:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	ak = aP
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		al = aQ
		goto ai
	}
	dn = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < aR {
		goto aj
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = aR + 1
aj:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	al = aS
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aT != 0 {
		X = aT
		Y = ah
		am = ai
		an = aj
		ao = ak
		ap = al
		goto B
	}
	dp = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < aU {
		goto ak
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = aU + 1
ak:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	X = aV
	Y = ah
	am = ai
	an = aj
	ao = ak
	ap = al
B:
	be = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[148])))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[149])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dB, aq, dC)
	a = m.M
	if E == 0 {
		goto al
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		d = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bf + 1
	d = E
C:
	dG = m.G5
	if Y == dG {
		goto am
	}
	bi = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[148])))
	ar = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[150])))
	dI = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dH, ar, dI)
	a = m.M
	if F == 0 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		f = F
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bj + 1
	f = F
D:
	dM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dN = m.G27
	if dM == dN {
		goto ao
	}
	G = f
	bq = -2147483647
	r = 0
	br = b + 36
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	bs = Fn8876(m, G, br, bq)
	a = m.M
	if r == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if bs == 0 {
		goto f
	}
	g = bs
F:
	bA = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[148])))
	au = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[151])))
	dP = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dO, au, dP)
	a = m.M
	if H == 0 {
		goto aq
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bB {
		h = H
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bB + 1
	h = H
G:
	dT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[152])))
	dU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dU)+72))
	if bF == 0 {
		goto ar
	}
	dV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, h, bE)
	a = m.M
	i = dV
as:
	bG = 239
	if i != 0 {
		goto at
	}
	K = h
	L = 0
	N = bG
	O = g
c:
	cE = K
	cF = L
	cG = N
	cH = 0
	cI = O
au:
	cJ = 0
	w = cJ
	x = cE
	y = cJ
	z = cF
	A = cG
	B = cH
	C = cI
H:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if C == 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto g
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	if z == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	if x == 0 {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cQ {
		goto i
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cR
	if cR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	if B == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cU {
		goto k
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cV
	if cV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if y == 0 {
		D = A
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		D = A
		goto b
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cX
	if cX != 0 {
		D = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = A
b:
	cY = m.G1
	Fn8890(m, cY+7251, D, cY+2197)
	a = m.M
	p = 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aa == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c1 {
		goto n
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c2
	if c2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto o
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto o
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		goto p
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		goto p
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	if c6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		P = p
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c9 {
		P = p
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = da
	if da != 0 {
		P = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	P = p
d:
	m.G0 = b + 96
	return P
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a7 {
		goto t
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	bd = m.G1
	Fn8890(m, bd+7251, 157, bd+2197)
	a = m.M
	P = 0
	goto d
Z:
	if q == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7266
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27185
	dy = m.G10
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, R+122245, b)
	a = m.M
	goto a
z:
	if l2 != 0 {
		goto A
	}
	dr = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(dr)))
	if c < 1073741824 {
		goto av
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
aw:
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
ax:
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
ay:
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
az:
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
J:
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	X = l
	Y = l
	am = l
	an = l
	ao = l
	ap = l
	goto B
aA:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	if c == 1073741819 {
		goto J
	}
	dx = m.G5
	*(*int32)(unsafe.Add(a, uint32(dx))) = c + 6
	goto J
aB:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	if c < 1073741820 {
		goto aA
	}
	goto az
aC:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	if c != 1073741821 {
		goto aB
	}
	goto ay
aD:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if c < 1073741822 {
		goto aC
	}
	goto ax
av:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	if c != 1073741823 {
		goto aD
	}
	goto aw
al:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto K
	}
	dD = m.G13
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bg, dE)
	a = m.M
	if dF != 0 {
		goto aE
	}
	D = 236
	goto b
K:
	bh = Fn8893(m, aq)
	a = m.M
	if bh != 0 {
		d = bh
		goto C
	}
	D = 236
	goto b
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
f:
	aC = 0
	K = aC
	L = aC
	N = 238
	O = aC
	goto c
am:
	bx = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < by {
		g = bx
		goto F
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = by + 1
	g = bz
	goto F
an:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto aF
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, bk, dK)
	a = m.M
	if dL == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bl = Fn8893(m, ar)
	a = m.M
	if bl == 0 {
		goto f
	}
	f = bl
	goto D
ao:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bm {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bm + 1
aG:
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bn + 1
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	G = as
	bq = 2
	r = at
	br = b + 32
	goto ap
M:
	cD = 0
	K = cD
	L = cD
	N = 239
	O = g
	goto c
aq:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aI
	}
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bC, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bD = Fn8893(m, au)
	a = m.M
	if bD == 0 {
		goto M
	}
	h = bD
	goto G
ar:
	dW = m.Env.PyObject_GetAttr(m, h, bE)
	a = m.M
	i = dW
	goto as
at:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dY = m.G27
	if dX == dY {
		goto aJ
	}
	s = i
	n = 0
	bN = b + 32 | 4
	bO = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	dZ = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[153])))
	if o == 0 {
		bX = s
		bY = n
		goto aL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bP + 1
aM:
	t = m.Env.PyObject_Vectorcall(m, s, bN, bO, o)
	a = m.M
	if n == 0 {
		goto w
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto w
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	if t != 0 {
		goto aN
	}
	bW = 0
	bX = bW
	bY = bW
aL:
	bZ = 0
	cy = bX
	cz = bZ
	cA = bZ
	cB = bG
	cC = bY
aO:
	w = cy
	x = cz
	y = 0
	z = cA
	A = cB
	B = cC
	C = g
	goto H
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bJ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bJ + 1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bK + 1
aQ:
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	s = av
	n = aw
	bN = b + 32
	bO = 1
	goto aK
aN:
	d0 = m.G5
	if X == d0 {
		goto aR
	}
	b0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[148])))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[151])))
	d2 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, d1, ax, d2)
	a = m.M
	if I == 0 {
		goto aS
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		j = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	j = I
R:
	d6 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[154])))
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if b5 == 0 {
		goto aT
	}
	d8 = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, j, b4)
	a = m.M
	k = d8
aU:
	b6 = 240
	if k != 0 {
		goto aV
	}
	ay = 0
	w = ay
	x = ay
	y = j
	z = t
	A = b6
	B = ay
	C = g
	goto H
S:
	K = 0
	L = t
	N = 240
	O = g
	goto c
x:
	cn = 236
	e = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if e != 0 {
		goto aW
	}
	co = 0
	cy = Z
	cz = co
	cA = t
	cB = cn
	cC = co
	goto aO
aR:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		Z = ck
		goto x
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	Z = cm
	goto x
aS:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, b2, d4)
	a = m.M
	if d5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn8893(m, ax)
	a = m.M
	if b3 == 0 {
		goto S
	}
	j = b3
	goto R
aT:
	d9 = m.Env.PyObject_GetAttr(m, j, b4)
	a = m.M
	k = d9
	goto aU
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eb = m.G27
	if ea == eb {
		goto aY
	}
	cd = b + 36
	J = k
	ce = -2147483647
	u = 0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	cf = Fn8876(m, J, cd, ce)
	a = m.M
	if u == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	if cf != 0 {
		Z = cf
		goto x
	}
	K = 0
	L = t
	N = b6
	O = g
	goto c
aY:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b9 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b9 + 1
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ca {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ca + 1
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cd = b + 32
	J = az
	ce = 2
	u = aA
	goto aZ
aW:
	ec = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < cp {
		goto a2
	}
	ed = m.G24
	*(*int32)(unsafe.Add(a, uint32(ed))) = cp + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	ee = m.G24
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ee
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+52))
	cs = *(*int32)(unsafe.Add(a, uint32(cq)+56))
	if cs == 0 {
		goto W
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if ct == 0 {
		goto W
	}
	ef = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	v = ef
X:
	if v != 0 {
		goto a3
	}
	aB = 0
	cE = e
	cF = aB
	cG = cn
	cH = aB
	cI = aB
	goto au
W:
	if cr == 0 {
		goto a4
	}
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if eg != 0 {
		eh = Fn8898(m, d, e)
		a = m.M
		v = eh
		goto X
	}
a4:
	ei = Fn8899(m, d, e)
	a = m.M
	v = ei
	goto X
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		p = v
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cx
	if cx != 0 {
		p = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = v
	goto l
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, c4, b, a0, al, a1, ax, a2, ay, a3, az, a4, c5, c6, aA, a5 int32
	var aB, a6, aC, a7, am, c7, c8, c9, da, db, a8, a9, aD, aE, dc, aF int32
	var aG, H, I, dd, de, df, dg, ba, bb, an, aH, aI, bc, dh, bd, be int32
	var L, di, dj, bf, bg, bh, bi, bj, h, bk, bl, f, aJ, aK, bm, bn int32
	var dk, dl, dm, bo, dn, do, dp, bp, dq, dr, ds, N, bq, dt, du, dv int32
	var dw, w, O, j, br, bs, dx, dy, dz, bt, bu, dA, dB, dC, bv, P int32
	var dD, dE, dF, dG, c, Q, bw, dH, aL, dI, R, bx, by, dJ, dK, dL int32
	var bz, k, dM, bA, dN, bB, dO, dP, d, ao, bC, bD, i, aM, dQ, dR int32
	var dS, dT, dU, bE, dV, bF, dW, dX, bG, aN, bH, dY, bI, e, bJ, bK int32
	var g, bL, bM, bN, aO, dZ, d0, d1, d2, d3, bO, d4, bP, d5, d6, bQ int32
	var bR, d7, bS, bT, bU, d8, d9, ea, bV, l, bW, bX, n, bY, z, bZ int32
	var eb, ec, ed, ee, b0, b1, ef, eg, aP, aQ, b2, b3, b4, b5, x, A int32
	var b6, b7, eh, B, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, S, T, U, cs, ct, cu, cv, cw int32
	var aR, aS, aT, ap, aU, aV, aW, aX, cx, cy, aY, o, p, q, r, s int32
	var t, u, cz, cA, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var cB, cC, C, D, E, F, G, cD, cE, cF, cG, cH, cI, J, K, cJ int32
	var ah, ai, cK, cL, cM, cN, y, v, cO, cP, aq, cQ, cR, ar, cS, cT int32
	var as, cU, cV, aj, at, ei, ej, ek, au, cW, cX, av, cY, cZ, aw, c0 int32
	var c1, c2, ak int32
	var el, em, c3 int64
	_, _, _ = c9, di, ek
	aZ = 0
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a0 = m.G1
	el = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	if l3 == aZ {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto f
	}
	if al == 0 {
		goto y
	}
	a1 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 27185
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, am+122245, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if av == 0 {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aw == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	c2 = m.G1
	Fn8890(m, c2+107506, 1768, c2+2197)
	a = m.M
	ak = 0
h:
	m.G0 = b + 96
	return ak
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if au == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 107534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 27185
	ei = m.G10
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, at+122245, b+32)
	a = m.M
	goto f
ad:
	aj = I + 2
	goto b
ae:
	aj = I + 3
	goto b
af:
	aj = l2 + aE
	goto b
i:
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[157])))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[158])))
	if bc < 1 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if dh != 16 {
		goto B
	}
	bd = m.G1
	be = bc + -1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[158]))) = be
	L = *(*int32)(unsafe.Add(a, uint32(bd+984164+be<<2)+uint32(_consts[159])))
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = c3
	*(*int64)(unsafe.Add(a, uint32(L))) = c3
	di = m.Env.PyObject_Init(m, L, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	h = L
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aI
	bk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bk {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bk + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bl {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bl + 1
ai:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aj
	}
	aJ = h
	aK = 1770
C:
	bm = m.G1
	Fn8890(m, bm+107506, aK, bm+2197)
	a = m.M
	y = aJ
	v = 0
c:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ar == 0 {
		goto p
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cS {
		goto p
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cT
	if cT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		ak = v
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		ak = v
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		ak = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	ak = v
	goto h
E:
	a8 = 3
	a9 = l2 & a8
	if a9 == a8 {
		aG = l2
		goto ak
	}
	aD = b + 64 + l2<<2
	aE = 0
al:
	dc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dc == 0 {
		goto af
	}
	aF = aE + 1
	if a9^aF != 3 {
		aD = aD + 4
		aE = aF
		goto al
	}
	aG = l2 + aF
ak:
	if uint32(l2) < 3 {
		goto i
	}
	H = b + 64 + aG<<2
	I = aG
am:
	dd = *(*int32)(unsafe.Add(a, uint32(H)))
	if dd == 0 {
		aj = I
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if de != 0 {
		goto an
	}
	aj = I + 1
	goto b
aa:
	da = m.G1
	db = Fn8994(m, l3, a1, b+80, b+64, l2, al, da+107534)
	a = m.M
	if db < 0 {
		goto f
	}
	goto E
y:
	if l2 != 3 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a5 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a5 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a7 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a7 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	goto i
z:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	c5 = m.G1
	c6 = Fn8994(m, l3, a1, b+80, b+64, l2, al, c5+107534)
	a = m.M
	if c6 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto E
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a3 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a3 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	goto z
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a2 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a2 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	goto A
an:
	df = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if df == 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if dg == 0 {
		goto ae
	}
	ba = I + 4
	if ba != 3 {
		H = H + 16
		I = ba
		goto am
	}
	goto i
aj:
	bn = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[160])))
	dl = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[161])))
	dm = m.Env.PyDict_SetItem(m, f, dk, dl)
	a = m.M
	if dm < 0 {
		goto j
	}
	bo = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[162])))
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[163])))
	dp = m.Env.PyDict_SetItem(m, f, dn, do)
	a = m.M
	if dp < 0 {
		goto j
	}
	bp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[164])))
	dr = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[165])))
	ds = m.Env.PyDict_SetItem(m, f, dq, dr)
	a = m.M
	if ds < 0 {
		goto j
	}
	N = m.G1
	bq = 0
	dt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	du = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	w = Fn8880(m, N+865404, bq, dt, h, du, dv, dw)
	a = m.M
	if w == bq {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = f
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	if O == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto au
	}
	J = 0
	K = 1780
d:
	cJ = m.G1
	Fn8890(m, cJ+107506, K, cJ+2197)
	a = m.M
	ah = 0
	ai = J
av:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if ai == 0 {
		y = h
		v = ah
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cM {
		y = h
		v = ah
		goto c
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cN
	if cN != 0 {
		y = h
		v = ah
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	y = h
	v = ah
	goto c
B:
	dj = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bf = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bf != 0 {
		h = bf
		goto ag
	}
	bg = 1768
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		aJ = bh
		aK = bg
		goto C
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	aJ = bj
	aK = bg
	goto C
k:
	if G == 0 {
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto r
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if E == 0 {
		goto s
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto s
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if D == 0 {
		J = C
		K = F
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cH {
		J = C
		K = F
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cI
	if cI != 0 {
		J = C
		K = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	J = C
	K = F
	goto d
t:
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		C = ab
		D = ac
		E = ad
		F = ae
		G = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	C = ab
	D = ac
	E = ad
	F = ae
	G = ag
	goto k
l:
	if Z == 0 {
		C = V
		D = W
		E = X
		F = Y
		G = aa
		goto k
	}
	ab = V
	ac = W
	ad = X
	ae = Y
	af = Z
	ag = aa
	goto t
a:
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cz {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	if cA != 0 {
		V = p
		W = q
		X = r
		Y = s
		Z = t
		aa = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	V = p
	W = q
	X = r
	Y = s
	Z = t
	aa = u
	goto l
G:
	cx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cx {
		goto H
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cy
	if cy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	aY = 0
	if aS == aY {
		V = aT
		W = aY
		X = aU
		Y = aV
		Z = aW
		aa = aX
		goto l
	}
	o = aS
	p = aT
	q = aY
	r = aU
	s = aV
	t = aW
	u = aX
	goto a
I:
	aR = 0
	aS = aR
	aT = cv
	ap = j
	aU = cw
	aV = 1780
	aW = aR
	aX = aR
	goto G
J:
	cv = cu
	cw = 0
	goto I
u:
	ct = 0
	o = i
	p = c
	q = aM
	r = ct
	s = 1803
	t = d
	u = ct
	goto a
e:
	cs = 0
	o = S
	p = c
	q = cs
	r = cs
	s = T
	t = d
	u = U
	goto a
v:
	J = c
	K = 1802
	goto d
K:
	o = n
	p = c
	q = 0
	r = l
	s = cq
	t = cr
	u = e
	goto a
aw:
	cp = 1802
	if x != 0 {
		aS = n
		aT = c
		ap = x
		aU = l
		aV = cp
		aW = A
		aX = e
		goto G
	}
	cq = cp
	cr = A
	goto K
j:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	co = m.G1
	Fn8890(m, co+107506, 1770, co+2197)
	a = m.M
	y = h
	v = 0
	goto c
au:
	br = 0
	bs = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[169])))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[170])))
	dz = m.Env.PyDict_SetItem(m, j, dx, dy)
	a = m.M
	if dz < br {
		cu = br
		goto J
	}
	bt = 0
	bu = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[164])))
	dB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[171])))
	dC = m.Env.PyDict_SetItem(m, j, dA, dB)
	a = m.M
	if dC < bt {
		cu = bt
		goto J
	}
	bv = 0
	P = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	c = Fn8880(m, P+865420, bv, dD, h, dE, dF, dG)
	a = m.M
	if c == 0 {
		cv = 0
		cw = bv
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	if Q == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	bw = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[148])))
	aL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[174])))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dH, aL, dI)
	a = m.M
	if R == 0 {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		k = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	k = R
M:
	dM = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[175])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bB == 0 {
		goto ay
	}
	dO = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, k, bA)
	a = m.M
	d = dO
az:
	if d != 0 {
		goto aA
	}
	ao = 0
	o = k
	p = c
	q = ao
	r = ao
	s = 1802
	t = ao
	u = ao
	goto a
ax:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aB
	}
	dJ = m.G13
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_GivenExceptionMatches(m, by, dK)
	a = m.M
	if dL == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bz = Fn8893(m, aL)
	a = m.M
	if bz == 0 {
		goto v
	}
	k = bz
	goto M
ay:
	dP = m.Env.PyObject_GetAttr(m, k, bA)
	a = m.M
	d = dP
	goto az
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto aC
	}
	bL = 1803
	bM = 0
aD:
	bN = 0
	ab = c
	ac = bN
	ad = bN
	ae = bL
	af = d
	ag = bM
	goto t
O:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto aE
	}
	ab = c
	ac = 0
	ad = l
	ae = 1805
	af = d
	ag = e
	goto t
aF:
	bV = m.Env.PyObject_Call(m, c, bO, g)
	a = m.M
	if bV == 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	l = bV
	goto O
Q:
	d8 = m.G1
	d9 = m.G16
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	m.Env.PyErr_SetString(m, ea, d8+50997)
	a = m.M
	o = bS
	p = c
	q = aM
	r = 0
	s = bT
	t = d
	u = bU
	goto a
aG:
	aO = 1804
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[169])))
	d1 = m.G22
	d2 = m.Env.PyDict_SetItem(m, g, d0, d1)
	a = m.M
	if d2 < 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	d3 = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[176])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(d4)+64))
	if bP == 0 {
		goto aF
	}
	d5 = m.G1
	d6 = m.Env.Py_EnterRecursiveCall(m, d5+12537)
	a = m.M
	if d6 != 0 {
		S = g
		T = aO
		U = e
		goto e
	}
	bQ = m.T0[bP].(func(*base.Module, int32, int32, int32) int32)(m, c, bO, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ != 0 {
		l = bQ
		goto O
	}
	bR = 1804
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 != 0 {
		S = g
		T = bR
		U = e
		goto e
	}
	bS = g
	bT = bR
	bU = e
	goto Q
aC:
	aM = 0
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[169])))
	dS = m.G21
	dT = m.Env.PyDict_SetItem(m, i, dR, dS)
	a = m.M
	if dT < aM {
		goto u
	}
	dU = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[176])))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+64))
	if bF == 0 {
		goto aH
	}
	dW = m.G1
	dX = m.Env.Py_EnterRecursiveCall(m, dW+12537)
	a = m.M
	if dX != 0 {
		goto u
	}
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, c, bE, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		e = bG
		goto R
	}
	aN = 0
	bH = 1803
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == aN {
		bS = i
		bT = bH
		bU = aN
		goto Q
	}
	S = i
	T = bH
	U = aN
	goto e
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto aG
	}
	bL = 1804
	bM = e
	goto aD
aH:
	bI = m.Env.PyObject_Call(m, c, bE, i)
	a = m.M
	if bI == 0 {
		goto u
	}
	e = bI
	goto R
aE:
	bY = 1805
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		cq = bY
		cr = d
		goto K
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ + 1
aI:
	eb = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(eb))) = w
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[177])))
	ee = m.Env.PyDict_SetItem(m, n, ed, z)
	a = m.M
	if ee < 0 {
		o = n
		p = c
		q = z
		r = l
		s = bY
		t = d
		u = e
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eg = m.G27
	if ef == eg {
		goto aJ
	}
	x = 0
	A = d
	b6 = b + 80 | 4
	b7 = -2147483648
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	eh = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[178])))
	if B == 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b8 + 1
aL:
	b9 = m.Env.PyObject_Vectorcall(m, A, b6, b7, B)
	a = m.M
	if x == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if b9 == 0 {
		goto v
	}
	ah = b9
	ai = c
	goto av
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b2 + 1
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b3 + 1
aN:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto Z
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	x = aQ
	A = aP
	b6 = b + 80
	b7 = 1
	goto aK
}
func Fn9667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c3, b, aU, c4, av, aw, aV, c5, c6, aW, c7, aX, c8, aY, ax, c9 int32
	var ah, da, db, dc, ai, aZ, a0, ay, a1, dd, a2, de, a3, n, df, a4 int32
	var f, dg, a5, dh, aj, di, dj, dk, ak, a6, a7, a8, dl, i, a9, ba int32
	var bb, bc, dm, dn, do, dp, dq, az, bd, dr, ds, k, be, bf, bg, al int32
	var bh, dt, bi, bj, o, du, dv, bk, bl, bm, bn, p, bo, dw, I, dx int32
	var dy, dz, dA, dB, c, bp, bq, br, bs, bt, dC, dD, bu, bv, am, bw int32
	var dE, aA, an, bx, dF, by, aB, bz, J, bA, bB, bC, bD, K, dG, dH int32
	var dI, dJ, aC, bE, bF, dK, dL, dM, ao, bG, ap, bH, aD, bI, aE, bJ int32
	var bK, bL, L, N, O, bM, bN, h, bO, bP, dN, dO, aq, q, bQ, dP int32
	var z, dQ, P, dR, dS, bR, bS, bT, bU, bV, bW, g, d, e, dT, dU int32
	var bX, dV, bY, dW, dX, j, dY, bZ, dZ, b0, d0, d1, A, b1, b2, b3 int32
	var b4, d2, Q, b5, b6, b7, b8, b9, d3, d4, aF, ca, cb, R, cc, cd int32
	var ce, d5, d6, d7, cf, cg, ch, ci, d8, d9, aG, cj, ck, S, cl, cm int32
	var cn, T, co, cp, cq, r, B, cr, aH, ar, aI, cs, ct, ea, eb, ec int32
	var ed, ee, U, aJ, aK, aL, cu, cv, V, aM, aN, aO, cw, cx, aP, W int32
	var aQ, cy, cz, s, cA, cB, cC, cD, as, cE, cF, cG, cH, X, Y, Z int32
	var aa, ab, cI, cJ, aR, cK, C, D, E, F, G, cL, cM, cN, cO, cP int32
	var cQ, cR, t, u, v, H, cS, aS, ac, ad, ae, af, cT, cU, w, x int32
	var y, cV, cW, cX, cY, l, at, cZ, c0, au, c1, c2, ag int32
	var ef, aT int64
	_, _, _, _, _, _, _ = dc, dk, dq, du, dJ, dM, ee
	c3 = m.G0
	b = c3 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	aU = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	ef = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	if l3 == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto h
	}
	if av == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 64222
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 122704
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, aj+122245, b+64)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ak == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	a8 = m.G1
	Fn9512(m, a8+64198, 131, a8+2533)
	a = m.M
	ag = 0
e:
	m.G0 = b + 144
	return ag
w:
	if i != 0 {
		goto U
	}
	a9 = m.G1
	Fn9512(m, a9+64198, 141, a9+2533)
	a = m.M
	l = 0
f:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at == 0 {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto j
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if au == 0 {
		ag = l
		goto e
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		ag = l
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		ag = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ag = l
	goto e
V:
	dl = m.Env.PyObject_GetAttr(m, f, a4)
	a = m.M
	i = dl
	goto w
k:
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[181])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if a5 == 0 {
		goto V
	}
	dh = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, f, a4)
	a = m.M
	i = dh
	goto w
u:
	if l2 != 1 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a1 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a1 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	dd = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < a2 {
		goto X
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = a2 + 1
X:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	n = a3
	goto k
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ai == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
v:
	c5 = m.G1
	c6 = Fn9645(m, l3, l1+l2<<2, b+120, b+136, l2, av, c5+64222)
	a = m.M
	if c6 < 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW != 0 {
		ax = aW
		goto Y
	}
	c7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < aX {
		goto Z
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX + 1
Z:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	ax = aY
Y:
	if l2 != 0 {
		n = ax
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c9 != 0 {
		n = ax
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 64222
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 122704
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, ah+122245, b+96)
	a = m.M
	goto h
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aV + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	goto v
U:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bb == 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc != 0 {
		goto ac
	}
ab:
	dm = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dm
	dn = m.G1
	do = m.G10
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, dn+64768, b)
	a = m.M
	aJ = 0
	aK = i
	aL = 141
x:
	cu = 0
	C = cu
	D = aJ
	E = aK
	F = cu
	G = aL
l:
	cL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cL {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cM
	if cM != 0 {
		t = C
		u = D
		v = F
		H = G
		goto b
	}
	cN = C
	cO = D
	cP = E
	cQ = F
	cR = G
ad:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	t = cN
	u = cO
	v = cQ
	H = cR
b:
	cS = m.G1
	Fn9512(m, cS+64198, H, cS+2533)
	a = m.M
	aS = 0
	if u == aS {
		w = t
		x = v
		y = aS
		goto m
	}
	ac = t
	ad = u
	ae = v
	af = aS
y:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		w = ac
		x = ae
		y = af
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		w = ac
		x = ae
		y = af
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	w = ac
	x = ae
	y = af
m:
	if x == 0 {
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cV {
		goto n
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cW
	if cW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if w == 0 {
		l = y
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		l = y
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		l = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = y
	goto f
o:
	cK = 0
	C = cK
	D = cK
	E = aR
	F = bd
	G = az
	goto l
z:
	if Z == 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		t = X
		u = Y
		v = aa
		H = ab
		goto b
	}
	cN = X
	cO = Y
	cP = Z
	cQ = aa
	cR = ab
	goto ad
A:
	cG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cH
	if cH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	X = cB
	Y = cF
	Z = cC
	aa = cD
	ab = cE
	goto z
C:
	if W == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto p
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	s = 0
	cA = 141
	if aQ == s {
		X = s
		Y = s
		Z = aP
		aa = s
		ab = cA
		goto z
	}
	cB = s
	cC = aP
	cD = s
	as = aQ
	cE = cA
	cF = s
	goto A
q:
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	aP = aO
	W = aM
	aQ = aN
	goto C
r:
	cv = 0
	V = k
	aM = 0
	aN = cv
	aO = cv
	goto q
ac:
	az = 141
	bd = 0
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[182])))
	k = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, i, ds)
	a = m.M
	if k == bd {
		aR = i
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[183])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[184])))
	if bh < 1 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dt != 28 {
		goto F
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[184]))) = bj
	o = *(*int32)(unsafe.Add(a, uint32(bi+991332+bj<<2)+3136))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 0
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(o))) = aT
	du = m.Env.PyObject_Init(m, o, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	p = o
ae:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bo + 1
af:
	dw = m.G2
	I = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[186])))
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[187])))
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[188])))
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	c = Fn9662(m, dx, dw+5276, dy, p, dz, dA, dB)
	a = m.M
	if c == 0 {
		J = p
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = m.G29
	if bt == dC {
		goto ag
	}
	dD = m.G28
	if bt != dD {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != 3 {
		K = bu
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		aA = bv
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = dE
ai:
	an = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bx {
		by = aA
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bx + 1
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = dF
aj:
	aB = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bz <= 1073741823 {
		aE = aB
		bJ = am
		bK = an
		bL = bz
		goto J
	}
	L = aB
	N = am
	O = an
K:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		g = L
		d = N
		e = O
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN == 0 {
		bT = L
		bU = N
		bV = c
		bW = O
		goto L
	}
	g = L
	d = N
	e = O
g:
	dT = m.G5
	if n != dT {
		goto ak
	}
	dU = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[181])))
	dV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bY == 0 {
		goto al
	}
	dW = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, f, bX)
	a = m.M
	j = dW
am:
	if j != 0 {
		goto an
	}
	B = 143
c:
	cr = m.G1
	Fn9512(m, cr+64198, B, cr+2533)
	a = m.M
	ac = g
	ad = d
	ae = e
	af = 0
	goto y
t:
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	ea = Fn9522(m)
	a = m.M
	if ea != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	eb = m.G1
	ec = m.G17
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, eb+52540, b+48)
	a = m.M
ao:
	U = 0
	if q == U {
		aP = U
		W = ar
		aQ = U
		goto C
	}
	V = q
	aM = ar
	aN = U
	aO = U
	goto q
L:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	g = bT
	d = bU
	e = bW
	goto g
ah:
	h = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if h == 0 {
		aR = c
		goto o
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dO)+112))
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q != 0 {
		goto ap
	}
	bQ = 0
	aH = dN + 27185
	ar = bQ
	aI = bQ
	goto t
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL + 1
	L = aE
	N = bJ
	O = bK
	goto K
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bG + 1
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bH + 1
as:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= bI {
		L = aD
		N = ao
		O = ap
		goto K
	}
	aE = aD
	bJ = ao
	bK = ap
	bL = bI
	goto J
I:
	if K < 4 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	dG = m.G1
	dH = m.G17
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+122329, b+16)
	a = m.M
	aR = c
	goto o
ag:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == 3 {
		goto aq
	}
	K = bD
	goto I
s:
	bA = m.G1
	Fn9512(m, bA+33913, 141, bA+2533)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto r
F:
	dv = *(*int32)(unsafe.Add(a, uint32(al)+152))
	bk = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if bk != 0 {
		p = bk
		goto ae
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		J = bl
		goto s
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	J = bn
	goto s
at:
	aC = 0
	if K < aC {
		aJ = aC
		aK = c
		aL = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	bE = m.G1
	if K == 1 {
		goto au
	}
	bF = 27185
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bE + bF
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bE+52540, b+32)
	a = m.M
	aJ = aC
	aK = c
	aL = az
	goto x
au:
	bF = 122704
	goto av
ap:
	dP = m.G1
	z = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		aH = dP + 122704
		ar = 0
		aI = 1
		goto t
	}
	dQ = m.G1
	P = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if P == 0 {
		aH = dQ + 27185
		ar = z
		aI = 2
		goto t
	}
	dR = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dS = Fn9669(m, dR, 3)
	a = m.M
	if !(0 <= dS) {
		V = q
		aM = z
		aN = P
		aO = h
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		g = P
		d = q
		e = z
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		g = P
		d = q
		e = z
		goto g
	}
	bT = P
	bU = q
	bV = h
	bW = z
	goto L
a:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = g
	ac = g
	ad = d
	ae = e
	af = r
	goto y
ak:
	d5 = m.G22
	if n == d5 {
		goto aw
	}
	d6 = m.G21
	if n != d6 {
		goto ax
	}
aw:
	d7 = m.G22
	cg = base.B2i32(n == d7)
ay:
	if cg == 0 {
		goto az
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
aA:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aG = m.Env.PyObject_VectorcallMethod(m, d9, b+120, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if aG != 0 {
		goto aB
	}
	B = 148
	goto c
al:
	dX = m.Env.PyObject_GetAttr(m, f, bX)
	a = m.M
	j = dX
	goto am
an:
	dY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[191])))
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+72))
	if b0 == 0 {
		goto aC
	}
	d0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, j, bZ)
	a = m.M
	A = d0
aD:
	if A != 0 {
		goto aE
	}
	C = g
	D = d
	E = j
	F = e
	G = 143
	goto l
aC:
	d1 = m.Env.PyObject_GetAttr(m, j, bZ)
	a = m.M
	A = d1
	goto aD
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	d2 = m.G5
	if A != d2 {
		goto aF
	}
	Q = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Q != 0 {
		goto aG
	}
	B = 144
	goto c
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b8 + 1
aH:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b9
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	aF = m.Env.PyObject_VectorcallMethod(m, d4, b+120, int32(-2147483647), b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aF != 0 {
		goto aI
	}
	B = 146
	goto c
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = e
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		r = Q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b7 + 1
	r = Q
	goto a
aI:
	R = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if R == 0 {
		cB = g
		cC = 0
		cD = e
		as = aF
		cE = 146
		cF = d
		goto A
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = e
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ce + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = aF
	r = R
	goto a
ax:
	cf = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= cf {
		cg = cf
		goto ay
	}
	B = 147
	goto c
az:
	T = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if T != 0 {
		goto aO
	}
	B = 151
	goto c
aB:
	S = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if S == 0 {
		C = g
		D = d
		E = aG
		F = e
		G = 148
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cl + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = d
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = e
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cn + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+28)) = aG
	r = S
	goto a
aO:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = d
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cp + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = e
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cq {
		r = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cq + 1
	r = T
	goto a
}
func Fn11315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, dZ, b, d0, aR, aS, by, aT, d1, d2, x, aq, d3, d4, d5, ar int32
	var bz, S, bA, as, bB, d6, bC, bD, V, d7, at, d8, d9, ea, bE, bF int32
	var aU, eb, bG, bH, bI, bJ, bK, bL, e, bM, ec, au, ed, bN, ee, bO int32
	var ef, eg, o, bP, av, bQ, eh, bR, bS, y, ei, ej, bT, bU, bV, bW int32
	var r, bX, bY, ek, W, el, em, en, eo, ep, c, bZ, b0, b1, b2, f int32
	var X, b3, b4, b5, b6, eq, b7, aV, er, b8, es, et, z, b9, eu, ev int32
	var ew, ca, cb, ex, cc, aW, ey, cd, ez, eA, A, ce, eB, eC, eD, cf int32
	var cg, k, ch, eE, eF, ci, cj, ck, cl, aw, eG, cm, cn, co, g, aX int32
	var ax, h, cp, i, p, j, eH, eI, cq, eJ, aY, cr, aZ, cs, ct, a0 int32
	var a1, cu, cv, eK, eL, eM, cw, cx, cy, cz, cA, cB, cC, cD, eN, eO int32
	var eP, cE, cF, d, Y, cG, eQ, eR, cH, cI, ay, cJ, eS, cK, a2, cL int32
	var cM, Z, eT, eU, eV, eW, a3, cN, cO, eX, eY, eZ, az, cP, a4, cQ int32
	var a5, cR, cS, aa, ab, cT, cU, n, cV, cW, e0, a6, s, ac, cX, e1 int32
	var e2, cY, cZ, c0, c1, c2, l, q, c3, c4, c5, c6, c7, e3, a7, e4 int32
	var ad, c8, c9, da, e5, e6, e7, a8, e8, a9, ae, db, e9, aA, dc, dd int32
	var de, df, fa, dg, dh, fb, fc, fd, B, C, di, ba, bb, bc, bd, aB int32
	var aC, aD, aE, aF, aG, dj, dk, D, E, F, G, H, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, dz, dA, dB, dC, dD, bp, bq, br, bs, bt, bu int32
	var bv, af, ag, ah, ai, T, aj, ak, al, am, dE, dF, bw, an, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, dG, dH, I, J, K, L, N, O, P, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, t, u, v, dS, w, U, Q int32
	var R, dT, dU, dV, dW, aP, dX, dY, ao, ap int32
	var fe, aQ int64
	_, _, _, _, _, _, _ = d5, d7, ea, ei, eW, eZ, fd
	bx = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	d0 = m.G1
	fe = *(*int64)(unsafe.Add(a, uint32(d0)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	if l3 == bx {
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto c
	}
	if aR == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + 103212
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + 122704
	d8 = m.G10
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, at+122245, b+48)
	a = m.M
c:
	bL = m.G1
	Fn11121(m, bL+103185, 430, bL+2982)
	a = m.M
	ao = b
	ap = 0
d:
	m.G0 = ao + 128
	return ap
e:
	if Q == 0 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	dV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	if dW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if aP == 0 {
		ao = w
		ap = R
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dX {
		ao = w
		ap = R
		goto d
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dY
	if dY != 0 {
		ao = w
		ap = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ao = w
	ap = R
	goto d
a:
	dS = m.G1
	Fn11121(m, dS+103185, v, dS+2982)
	a = m.M
	w = b
	U = t
	Q = u
	R = 0
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		au = S
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bM + 1
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = ec
ag:
	ed = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[193])))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if bO == 0 {
		goto ah
	}
	ef = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, au, bN)
	a = m.M
	o = ef
ai:
	if o != 0 {
		goto aj
	}
	t = e
	u = 0
	v = 431
	goto a
F:
	aU = 0
	eb = *(*int32)(unsafe.Add(a, uint32(as)+152))
	bG = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, as, aU)
	a = m.M
	if bG != 0 {
		e = bG
		goto E
	}
	bH = 430
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		t = bI
		u = aU
		v = bH
		goto a
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	t = bK
	u = aU
	v = bH
	goto a
ak:
	if x == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
l:
	bA = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[194])))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[195])))
	if bB < 1 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if d6 != 12 {
		goto F
	}
	bC = m.G1
	bD = bB + -1
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[195]))) = bD
	V = *(*int32)(unsafe.Add(a, uint32(bC+1007444+bD<<2)+2880))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(V))) = 0
	d7 = m.Env.PyObject_Init(m, V, as)
	a = m.M
	m.Env.PyObject_GC_Track(m, V)
	a = m.M
	e = V
	goto E
B:
	if l2 != 1 {
		goto af
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	S = ar
	goto l
C:
	aT = 0
	d1 = m.G1
	d2 = Fn11252(m, l3, l1+l2<<2, b+112, aT, b+124, l2, aR, d1+103212, aT)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if d2 < aT {
		goto ak
	}
	if l2 != 0 {
		S = x
		goto l
	}
	if x != 0 {
		S = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq + 103212
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq + 122704
	d3 = m.G10
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, aq+122245, b+80)
	a = m.M
	goto c
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < by {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = by + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	goto C
ah:
	eg = m.Env.PyObject_GetAttr(m, au, bN)
	a = m.M
	o = eg
	goto ai
aj:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[196])))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[197])))
	if bQ < 1 {
		goto G
	}
	eh = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if eh != 32 {
		goto G
	}
	bR = m.G1
	bS = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[197]))) = bS
	y = *(*int32)(unsafe.Add(a, uint32(bR+1007444+bS<<2)+2916))
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(y))) = aQ
	ei = m.Env.PyObject_Init(m, y, av)
	a = m.M
	m.Env.PyObject_GC_Track(m, y)
	a = m.M
	r = y
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bY + 1
ap:
	ek = m.G2
	W = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[198])))
	em = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[199])))
	en = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[200])))
	eo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[201])))
	ep = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[202])))
	c = Fn11288(m, el, ek+6115, em, r, en, eo, ep)
	a = m.M
	if c == 0 {
		X = r
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b2
	if b2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aq
	}
	t = e
	u = c
	v = 433
	goto a
f:
	if I == 0 {
		goto n
	}
	dI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto o
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto p
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	if O == 0 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dO {
		goto q
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dP
	if dP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	if J == 0 {
		t = e
		u = K
		v = L
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dQ {
		t = e
		u = K
		v = L
		goto a
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	if dR != 0 {
		t = e
		u = K
		v = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = e
	u = K
	v = L
	goto a
J:
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		I = aH
		J = aI
		K = aJ
		L = aK
		N = aM
		O = aN
		P = aO
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	I = aH
	J = aI
	K = aJ
	L = aK
	N = aM
	O = aN
	P = aO
	goto f
r:
	an = 0
	aH = an
	aI = an
	aJ = c
	aK = bw
	aL = f
	aM = an
	aN = an
	aO = an
	goto J
g:
	dE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dE {
		goto K
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dF
	if dF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if aj == 0 {
		I = af
		J = ag
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	aH = af
	aI = ag
	aJ = ah
	aK = ai
	aL = aj
	aM = ak
	aN = al
	aO = am
	goto J
s:
	bv = 0
	af = bp
	ag = bq
	ah = br
	ai = bs
	T = bt
	aj = bu
	ak = bv
	al = bv
	am = bv
	goto g
L:
	bp = dz
	bq = 0
	br = dA
	bs = dB
	bt = dC
	bu = dD
	goto s
t:
	dz = bn
	dA = c
	dB = 433
	dC = bo
	dD = f
	goto L
u:
	af = bl
	ag = bm
	ah = bh
	ai = bi
	T = bk
	aj = bj
	ak = bg
	al = be
	am = bf
	goto g
M:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	bl = dx
	bm = dy
	goto u
v:
	cp = 0
	i = cp
	p = aX
	j = cp
h:
	if ax != 0 {
		goto ar
	}
	eH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eI = m.G28
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if eH != eI {
		goto as
	}
	if cq <= p {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(eJ+p<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cr < 1073741824 {
		ct = cr
		a0 = aY
		goto N
	}
	a1 = aY
O:
	d = a1
	Y = p + 1
at:
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = m.G29
	if cG == eQ {
		goto au
	}
	eR = m.G28
	if cG != eR {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cH != 2 {
		Z = cH
		goto P
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cJ {
		cK = cI
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ + 1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cK = eS
aw:
	a2 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cL <= 1073741823 {
		a5 = a2
		cR = ay
		cS = cL
		goto Q
	}
	aa = a2
	ab = ay
R:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		l = aa
		q = ab
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU == 0 {
		c0 = aa
		c1 = d
		c2 = ab
		goto S
	}
	l = aa
	q = ab
j:
	if j == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto x
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	c7 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[203])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[204])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a7, e4)
	a = m.M
	if ad == 0 {
		goto ax
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c8 < 1073741824 {
		goto ay
	}
	if l == ad {
		i = l
		p = Y
		j = q
		goto h
	}
T:
	e9 = m.Env.PyDict_SetItem(m, k, q, l)
	a = m.M
	if e9 == 0 {
		i = l
		p = Y
		j = q
		goto h
	}
U:
	aA = 0
	aB = l
	aC = aA
	aD = aA
	aE = q
	aF = aA
	aG = aA
az:
	dj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dj {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dk
	if dk != 0 {
		D = aB
		E = aC
		F = aD
		G = aF
		H = aG
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	D = aB
	E = aC
	F = aD
	G = aF
	H = aG
y:
	dl = 435
	if D == 0 {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		be = E
		bf = F
		bg = G
		bh = c
		bi = dl
		bj = f
		bk = k
		bl = h
		bm = H
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	do = 435
	if dn != 0 {
		af = h
		ag = H
		ah = c
		ai = do
		T = k
		aj = f
		ak = G
		al = E
		am = F
		goto g
	}
	dp = D
	dq = E
	dr = F
	ds = G
	dt = c
	du = do
	dv = f
	dw = k
	dx = h
	dy = H
	goto M
aA:
	cn = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cn
	co = 431
	g = 0
	if cn != 0 {
		af = g
		ag = g
		ah = g
		ai = co
		T = o
		aj = g
		ak = g
		al = g
		am = g
		goto g
	}
	dp = X
	dq = g
	dr = g
	ds = g
	dt = g
	du = co
	dv = g
	dw = o
	dx = g
	dy = g
	goto M
aq:
	eq = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[205])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if b8 == 0 {
		goto aB
	}
	es = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, aV, b7)
	a = m.M
	z = es
aC:
	if z != 0 {
		goto aD
	}
	bw = 433
	goto r
m:
	b3 = 431
	b4 = m.G1
	Fn11121(m, b4+35456, b3, b4+2982)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 <= 1073741823 {
		goto aA
	}
	b6 = 0
	dz = b6
	dA = 0
	dB = b3
	dC = o
	dD = b6
	goto L
G:
	ej = *(*int32)(unsafe.Add(a, uint32(av)+152))
	bT = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, av, 0)
	a = m.M
	if bT != 0 {
		r = bT
		goto an
	}
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		X = bU
		goto m
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	X = bW
	goto m
aB:
	et = m.Env.PyObject_GetAttr(m, aV, b7)
	a = m.M
	z = et
	goto aC
aD:
	b9 = 0
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[205])))
	ew = m.Env.PyDict_SetItem(m, f, ev, z)
	a = m.M
	if ew < b9 {
		bn = b9
		bo = z
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
V:
	ex = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[206])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cd == 0 {
		goto aE
	}
	ez = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aW, cc)
	a = m.M
	A = ez
aF:
	if A != 0 {
		goto aG
	}
	bw = 434
	goto r
aE:
	eA = m.Env.PyObject_GetAttr(m, aW, cc)
	a = m.M
	A = eA
	goto aF
aG:
	ce = 0
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[206])))
	eD = m.Env.PyDict_SetItem(m, f, eC, A)
	a = m.M
	if eD < ce {
		bn = ce
		bo = A
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bw = 435
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = m.G28
	if ch == eE {
		goto aH
	}
	eF = m.G29
	if ch != eF {
		goto aI
	}
aH:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		aX = ci
		ax = ci
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	ck = 0
	aX = ck
	ax = ck
	h = c
	goto v
aI:
	cl = 0
	aw = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aw == 0 {
		bp = 0
		bq = cl
		br = c
		bs = 435
		bt = k
		bu = f
		goto s
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(eG)+112))
	if cm != 0 {
		aX = -1
		ax = cm
		h = aw
		goto v
	}
	bp = aw
	bq = cl
	br = c
	bs = 435
	bt = k
	bu = f
	goto s
X:
	if j == 0 {
		D = i
		E = ba
		F = bb
		G = bc
		H = bd
		goto y
	}
	aB = i
	aC = ba
	aD = bb
	aE = j
	aF = bc
	aG = bd
	goto az
b:
	di = 0
	ba = di
	bb = B
	bc = C
	bd = di
	goto X
Y:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	df = 0
	fa = Fn11275(m)
	a = m.M
	if fa != 0 {
		B = df
		C = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dc
	dg = m.G1
	if s != 0 {
		goto aJ
	}
	dh = 27185
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg + dh
	fb = m.G17
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, dg+52540, b+32)
	a = m.M
	B = df
	C = s
	goto b
i:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if j == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if i == 0 {
		goto A
	}
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto A
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cD = 0
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[207])))
	eP = m.Env.PyDict_SetItem(m, f, eO, k)
	a = m.M
	if eP < cD {
		bn = cD
		bo = k
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cF
	if cF != 0 {
		w = b
		U = e
		Q = c
		R = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	w = b
	U = e
	Q = c
	R = f
	goto e
ar:
	cu = m.T0[ax].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cu != 0 {
		d = cu
		Y = p
		goto at
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto i
	}
	eK = m.G18
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = Fn11145(m, cv, eL)
	a = m.M
	if eM != 0 {
		goto aL
	}
	cw = 0
	B = cw
	C = cw
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct + 1
	a1 = a0
	goto O
as:
	if cq <= p {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+16+p<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		a1 = aZ
		goto O
	}
	ct = cs
	a0 = aZ
	goto N
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
S:
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	l = c0
	q = c2
	goto j
av:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aM
	}
	B = d
	C = 0
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cS + 1
	aa = a5
	ab = cR
	goto R
aN:
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cP + 1
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= cQ {
		aa = a4
		ab = az
		goto R
	}
	a5 = a4
	cR = az
	cS = cQ
	goto Q
P:
	if Z < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eT = m.G1
	eU = m.G17
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_Format(m, eV, eT+122329, b)
	a = m.M
	B = d
	C = 0
	goto b
au:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cM == 2 {
		goto aN
	}
	Z = cM
	goto P
aP:
	a3 = 0
	if Z < a3 {
		B = d
		C = a3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	cN = m.G1
	if Z == 1 {
		goto aQ
	}
	cO = 27185
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cN + cO
	eX = m.G17
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_Format(m, eY, cN+52540, b+16)
	a = m.M
	B = d
	C = a3
	goto b
aQ:
	cO = 122704
	goto aR
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	s = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if s == 0 {
		dc = 0
		goto Y
	}
	ac = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dc = 1
		goto Y
	}
	cX = 0
	e1 = m.T0[a6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	e2 = Fn11276(m, e1, 2)
	a = m.M
	if e2 < cX {
		ba = ac
		bb = cX
		bc = s
		bd = n
		goto X
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		l = ac
		q = s
		goto j
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		l = ac
		q = s
		goto j
	}
	c0 = ac
	c1 = n
	c2 = s
	goto S
ac:
	if 1073741823 < a9 {
		goto ad
	}
	db = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
ax:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto aS
	}
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, da, e6)
	a = m.M
	if e7 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	a8 = Fn11124(m, a7)
	a = m.M
	if a8 == 0 {
		goto U
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = e8
	ae = a8
	goto ac
ay:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c9
	a9 = c9
	ae = ad
	goto ac
ad:
	if l == ae {
		i = l
		p = Y
		j = q
		goto h
	}
	goto T
aJ:
	dh = 122704
	goto aK
}
