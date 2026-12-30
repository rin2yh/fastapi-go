//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p76"
	"unsafe"
)

func Fn1126(m *base.Module, l0 int32) int32 {
	a := m.M
	var ct, h, cu, aI, cv, cw, cx, aJ, aK, J, K, aL, aM, aN, aO, aP int32
	var aQ, ab, cy, cz, cA, cB, ac, aR, ad, aS, cC, aT, ae, cD, af, cE int32
	var aU, ag, aV, aW, ah, aX, aY, ai, L, aj, ak, aZ, cF, a0, a1, N int32
	var cG, O, cH, a2, e, f, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var do, dp, al, dq, dr, ds, dt, am, du, dv, a3, dw, dx, P, dy, Q int32
	var a4, a5, a6, j, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dz, an int32
	var C, v, dA, bh, ao, bi, bj, w, bk, bl, bm, bn, R, o, dB, bo int32
	var x, dC, dD, dE, bp, bq, br, bs, ap, dF, dG, dH, dI, y, bt, bu int32
	var dJ, dK, dL, bv, bw, p, D, z, bx, by, bz, bA, bB, bC, bD, c int32
	var b, dM, dN, dO, dP, dQ, E, F, dR, S, bE, dS, T, aq, G, ar int32
	var as, at, dT, dU, dV, dW, dX, bF, bG, au, bH, dY, U, bI, k, av int32
	var q, bJ, i, bK, bL, aw, bM, bN, bO, bP, bQ, bR, dZ, d0, bS, bT int32
	var bU, A, d, B, V, bV, bW, bX, bY, bZ, b0, d1, r, W, b1, b2 int32
	var d2, l, b3, d3, X, ax, H, ay, az, aA, d4, b4, b5, I, aB, d5 int32
	var aC, b6, b7, b8, s, d6, d7, b9, aD, aE, d8, n, Y, aF, Z, ca int32
	var cb, aG, t, cc, cd, ce, cf, cg, d9, ea, ch, eb, ci, cj, g, ec int32
	var ed, ck, u, ee, cl, cm, cn, co, cp, ef, aa, eg, cq, cr, eh, ei int32
	var cs, aH int32
	var ej, ek, el, em, en int64
	_, _, _ = cC, d0, ee
	ct = m.G0
	h = ct - 240
	m.G0 = h
	cu = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[0])))
	if aI == 0 {
		goto C
	}
	if aI != l0 {
		goto D
	}
	aH = 0
p:
	m.G0 = h + 240
	return aH
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aJ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ + 1
E:
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[1]))) = J
	K = 0
	if J == K {
		p = K
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aL {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aL + 1
F:
	aM = m.G1
	aN = m.Env.PyImport_AddModuleRef(m, aM+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2]))) = aN
	if aN == 0 {
		p = K
		goto e
	}
	aO = m.G1
	aP = m.Env.PyImport_AddModuleRef(m, aO+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3]))) = aP
	if aP == 0 {
		p = K
		goto e
	}
	aQ = 0
	ab = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	cA = m.Env.PyObject_SetAttrString(m, cy, ab+104043, cz)
	a = m.M
	if cA < aQ {
		p = aQ
		goto e
	}
	cB = m.G7
	ac = *(*int32)(unsafe.Add(a, uint32(cB)))
	if ac&-65536 == 51314688 {
		goto G
	}
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(h+aR))) = int32(uint32(ac) >> 24)
	*(*int32)(unsafe.Add(a, uint32(h+20))) = int32(uint32(ac)>>(uint(aR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(h))) = 64424509443
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ad + 91129
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad + 60639
	aS = h + 32
	cC = m.Env.PyOS_snprintf(m, aS, int32(200), ad+90976, h)
	a = m.M
	aT = 1
	ae = 0
	cD = m.Env.PyErr_WarnEx(m, ae, aS, aT)
	a = m.M
	if cD < ae {
		c = ae
		b = aT
		goto a
	}
G:
	af = 0
	cE = m.G1
	aU = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[4]))) = aU
	if aU == af {
		p = af
		goto e
	}
	ag = 0
	aV = m.G1
	aW = m.Env.PyBytes_FromStringAndSize(m, aV+122975, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[5]))) = aW
	if aW == ag {
		p = ag
		goto e
	}
	ah = 0
	aX = m.G1
	aY = m.Env.PyUnicode_FromStringAndSize(m, aX+122975, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[6]))) = aY
	if aY == ah {
		c = ah
		b = 1
		goto a
	}
	ai = 0
	L = ai
	aj = ai
	ak = ai
H:
	aZ = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+253568+L))))
	a0 = cF & 31
	a1 = 0
	N = m.Env.PyUnicode_DecodeUTF8(m, aZ+253632+aj, a0, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	if N == a1 {
		O = N
		goto q
	}
	if uint32(ak) < 4 {
		O = N
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, h+32)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(h)+32))
	O = cG
q:
	if O == 0 {
		goto I
	}
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(cH+896996+L+24))) = O
	a2 = ak + 1
	if a2 != 14 {
		L = L + 4
		aj = aj + a0
		ak = a2
		goto H
	}
	e = 0
	f = 1
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[7])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		c = e
		b = f
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[8])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		c = e
		b = f
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[9])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		c = e
		b = f
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[10])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		c = e
		b = f
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[11])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		c = e
		b = f
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[12])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		c = e
		b = f
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		c = e
		b = f
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[14])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		c = e
		b = f
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[15])))
	c8 = m.Env.PyObject_Hash(m, c7)
	a = m.M
	if c8 == -1 {
		c = e
		b = f
		goto a
	}
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[16])))
	db = m.Env.PyObject_Hash(m, da)
	a = m.M
	if db == -1 {
		c = e
		b = f
		goto a
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[17])))
	de = m.Env.PyObject_Hash(m, dd)
	a = m.M
	if de == -1 {
		c = e
		b = f
		goto a
	}
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[18])))
	dh = m.Env.PyObject_Hash(m, dg)
	a = m.M
	if dh == -1 {
		c = e
		b = f
		goto a
	}
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[19])))
	dk = m.Env.PyObject_Hash(m, dj)
	a = m.M
	if dk == -1 {
		c = e
		b = f
		goto a
	}
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[20])))
	dn = m.Env.PyObject_Hash(m, dm)
	a = m.M
	if dn == -1 {
		c = e
		b = f
		goto a
	}
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[21])))
	if dp == 0 {
		goto J
	}
	al = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	dr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	ds = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	dt = m.Env.PyObject_SetAttr(m, dq, dr, ds)
	a = m.M
	if dt < 0 {
		goto f
	}
J:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto f
	}
	du = m.G1
	dv = m.Env.PyDict_GetItemString(m, am, du+91129)
	a = m.M
	if dv != 0 {
		goto K
	}
	a3 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	dx = m.Env.PyDict_SetItemString(m, am, a3+91129, dw)
	a = m.M
	if dx < 0 {
		goto f
	}
K:
	P = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	if a4 != 0 {
		goto L
	}
	a6 = a5
M:
	j = m.Env.PyImport_GetModule(m, a6)
	a = m.M
	if j == 0 {
		goto N
	}
	a7 = m.Env.PyObject_HasAttrWithError(m, j, Q)
	a = m.M
	if a7 != 0 {
		goto O
	}
	a8 = 6
P:
	if a7 == -1 {
		goto Q
	}
	a9 = a8
R:
	switch a9 {
	default:
		o = j
	case 1, 2, 3, 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	}
V:
	dB = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[11])))
	x = Fn1127(m, o, bo)
	a = m.M
	if x != 0 {
		goto W
	}
	D = o
	z = 0
r:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if z == 0 {
		goto f
	}
	bz = 1
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		c = bz
		b = bz
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	bC = 1
	if bB != 0 {
		c = bC
		b = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	bD = 1
	c = bD
	b = bD
a:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[0])))
	if dN == 0 {
		goto X
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	if c^1|base.B2i32(dP == 0) != 0 {
		goto c
	}
	dQ = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[22])))
	if F == 0 {
		goto g
	}
	dR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	if S < 1 {
		goto t
	}
	bE = S + -1
	dS = *(*int32)(unsafe.Add(a, uint32(F+bE<<3)+4))
	if dS < b {
		goto g
	}
	if S == 1 {
		goto t
	}
	T = 0
	aq = bE
Y:
	G = int32(uint32(aq-T)>>1) + T
	ar = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+4))
	if b < ar {
		as = T
		at = G
		goto Z
	}
	if b <= ar {
		au = G
		goto aa
	}
	as = G + 1
	at = aq
Z:
	if as < at {
		T = as
		aq = at
		goto Y
	}
	bF = G
	bG = ar
ab:
	au = bF + base.B2i32(bG < b)
aa:
	if S <= au {
		goto g
	}
	bH = F + au<<3
	dY = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dY != b {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		g = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
	g = U
b:
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[1])))
	ck = 0
	u = m.Env.PyFrame_New(m, E, g, ed, ck)
	a = m.M
	if u == ck {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	ee = m.Env.PyTraceBack_Here(m, u)
	a = m.M
ac:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cm
	if cm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if u == 0 {
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto c
	}
	cp = u
ad:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c:
	ef = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[0])))
	if aa == 0 {
		goto d
	}
	eg = m.G1
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[0]))) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
d:
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[0])))
	if ei != 0 {
		goto ae
	}
	cs = -1
af:
	aH = cs
	goto p
D:
	cv = m.G1
	cw = m.G6
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	m.Env.PyErr_SetString(m, cx, cv+121846)
	a = m.M
	aH = -1
	goto p
e:
	c = p
	b = 1
	goto a
I:
	p = 0
	goto e
i:
	if R == 0 {
		goto f
	}
	o = R
	goto V
v:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	R = bn
	goto i
h:
	an = 0
	C = m.Env.PyFrozenDict_New(m, an)
	a = m.M
	if C == an {
		goto f
	}
	v = m.Env.PyList_New(m, int32(1))
	a = m.M
	if v == 0 {
		w = an
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(dA))) = Q
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
ag:
	ao = m.Env.PyImport_ImportModuleLevelObject(m, a5, dy, C, v, int32(1))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		w = ao
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		w = ao
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = ao
j:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		R = w
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		R = w
		goto i
	}
	bm = C
	bn = w
	goto v
N:
	bg = 1
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz != 0 {
		c = bg
		b = bg
		goto a
	}
	goto h
L:
	a6 = a4
	goto M
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto h
T:
	ba = 1
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		c = ba
		b = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	bd = 1
	if bc != 0 {
		c = bd
		b = bd
		goto a
	}
	bm = j
	bn = 0
	goto v
O:
	a8 = 0
	goto P
Q:
	a9 = 5
	goto R
W:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	dE = m.Env.PyDict_SetItem(m, dD, bo, x)
	a = m.M
	if dE < 0 {
		D = o
		z = x
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	ap = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[1])))
	dG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[17])))
	dH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	dI = m.Env.PyDict_SetItem(m, dF, dG, dH)
	a = m.M
	if !(0 <= dI) {
		c = 1
		b = 3
		goto a
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		goto f
	}
	bt = 0
	bu = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	dL = m.Env.PyDict_SetItem(m, dJ, dK, y)
	a = m.M
	if dL < bt {
		D = y
		z = bt
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
g:
	k = *(*int32)(unsafe.Add(a, uint32(E)+88))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = av
	if k == av {
		goto ah
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ + 1
ai:
	i = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if i == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
y:
	bL = m.G1
	aw = m.Env.PyCode_NewEmpty(m, bL+2867, bL+91124, b)
	a = m.M
	if aw != 0 {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if i == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bQ {
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bR
	if bR == 0 {
		cp = i
		goto ad
	}
	goto c
t:
	dX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bF = 0
	bG = dX
	goto ab
X:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT != 0 {
		goto d
	}
	dU = m.G1
	dV = m.G3
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	m.Env.PyErr_SetString(m, dW, dU+91124)
	a = m.M
	goto d
k:
	V = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = k
	if V == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if A == 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bZ {
		goto n
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b0
	if b0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	d1 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[22])))
	if r != 0 {
		goto ak
	}
	W = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if W == 0 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[22]))) = W
	*(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[23]))) = 274877906945
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b2 + 1
	g = d
	goto b
ah:
	bS = 0
	bT = m.G1
	bU = m.Env.PyCode_NewEmpty(m, bT+2867, bT+91124, b)
	a = m.M
	if bU == bS {
		goto c
	}
	A = bS
	d = bU
	B = av
	goto k
aj:
	dZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if dZ == i {
		A = i
		d = aw
		B = q
		goto k
	}
	d0 = m.Env.PyException_SetTraceback(m, k, i)
	a = m.M
	A = i
	d = aw
	B = q
	goto k
ak:
	d2 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[23])))
	if l < 1 {
		goto B
	}
	b3 = l + -1
	d3 = *(*int32)(unsafe.Add(a, uint32(r+b3<<3)+4))
	if d3 < b {
		s = l
		goto o
	}
	if l == 1 {
		goto B
	}
	X = 0
	ax = b3
al:
	H = int32(uint32(ax-X)>>1) + X
	ay = *(*int32)(unsafe.Add(a, uint32(r+H<<3)+4))
	if b < ay {
		az = X
		aA = H
		goto am
	}
	if b <= ay {
		I = H
		goto an
	}
	az = H + 1
	aA = ax
am:
	if az < aA {
		X = az
		ax = aA
		goto al
	}
	b4 = H
	b5 = ay
ao:
	I = b4 + base.B2i32(b5 < b)
an:
	if l <= I {
		s = I
		goto o
	}
	aB = r + I<<3
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if d5 != b {
		s = I
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = d
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b6 + 1
ap:
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b7 {
		g = d
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = b8
	if b8 != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	g = d
	goto b
o:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[24])))
	if l != d7 {
		n = l
		Y = r
		goto aq
	}
	b9 = l + 64
	aD = m.Env.PyMem_Realloc(m, r, b9<<3)
	a = m.M
	if aD == 0 {
		g = d
		goto b
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[24]))) = b9
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[22]))) = aD
	d8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[23])))
	n = d8
	Y = aD
aq:
	if n <= s {
		ch = n
		goto ar
	}
	aF = (n - s) & 3
	if aF == 0 {
		aG = n
		goto as
	}
	Z = n<<3 + Y + -8
	ca = aF
at:
	ej = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z+8))) = ej
	cb = ca + -1
	if cb != 0 {
		Z = Z + -8
		ca = cb
		goto at
	}
	aG = n - aF
as:
	if 4294967292 < uint32(s-n) {
		goto au
	}
	t = aG<<3 + Y + -32
	cc = aG
av:
	cd = t + 24
	ek = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = ek
	ce = t + 16
	el = *(*int64)(unsafe.Add(a, uint32(ce)))
	cf = t + 8
	em = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(ce))) = em
	*(*int64)(unsafe.Add(a, uint32(cd))) = el
	en = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = en
	cg = cc + -4
	if s < cg {
		t = t + -32
		cc = cg
		goto av
	}
au:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[23])))
	ch = ea
ar:
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[23]))) = ch + 1
	ci = Y + s<<3
	*(*int32)(unsafe.Add(a, uint32(ci))) = d
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = b
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
	g = d
	goto b
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b4 = 0
	b5 = d4
	goto ao
ae:
	cs = 0
	goto af
}
func Fn2159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ds, d, a2, dt, ay, du, I, a3, dv, a4, a5, dw, dx, dy, dz, dA int32
	var az, dB, J, aA, a6, dC, dD, a7, dE, ad, b, s, dF, aB, x, dG int32
	var a8, aC, a9, aD, ba, dH, ae, f, g, bb, bc, dI, dJ, G, bd, be int32
	var dK, bf, bg, dL, aE, bh, dM, dN, K, bi, af, bj, bk, bl, bm, bn int32
	var bo, L, dO, y, t, dP, bp, dQ, dR, dS, dT, dU, aF, bq, aG, br int32
	var dV, bs, aH, bt, dW, dX, aI, dY, ag, bu, ah, bv, bw, bx, ai, by int32
	var bz, bA, bB, bC, bD, bE, aj, bF, bG, bH, bI, N, O, bJ, bK, bL int32
	var j, dZ, aJ, z, d0, bM, aK, bN, aL, bO, d1, ak, h, i, bP, d2 int32
	var aM, d3, P, bQ, bR, d4, d5, d6, bS, k, d7, bT, d8, bU, d9, ea int32
	var n, al, bV, eb, ec, Q, R, bW, bX, aN, aO, bY, bZ, am, u, an int32
	var A, b0, S, b1, b2, b3, b4, b5, ao, b6, b7, b8, b9, ca, cb, cc int32
	var v, cd, T, ce, U, cf, l, c, cg, ed, aP, ee, V, ch, ci, ef int32
	var eg, eh, cj, o, ei, ck, ej, cl, ek, el, e, cm, cn, em, en, eo int32
	var ep, co, eq, cp, aQ, cq, aR, aS, cr, cs, aT, ct, er, W, cu, aU int32
	var aV, cv, es, cw, aW, H, et, eu, ev, ap, aX, cx, aY, cy, ew, cz int32
	var aZ, cA, ex, cB, X, a0, ey, aq, cC, cD, ez, eA, ar, cE, cF, cG int32
	var cH, cI, cJ, as, at, cK, cL, cM, cN, au, cO, cP, cQ, cR, a1, cS int32
	var cT, cU, cV, cW, w, cX, cY, cZ, c0, Y, Z, aa, ab, ac, c1, av int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, eB, de, eC, df int32
	var dg, eD, dh, di, dj, dk, dl, dm, p, q, r, eE, aw, ax, B, C int32
	var D, dn, do, dp, dq, dr, E, F int32
	_ = eA
	ds = m.G0
	d = ds - 16
	m.G0 = d
	a2 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[25])))
	ay = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[26])))
	du = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ay, du)
	a = m.M
	if I == 0 {
		goto ak
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a3 < 1073741824 {
		goto al
	}
	dv = m.G5
	if I == dv {
		goto k
	}
M:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aJ = dZ
am:
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if z == 0 {
		goto an
	}
	d0 = m.G5
	if z != d0 {
		goto ao
	}
an:
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bM != 0 {
		aJ = bM
		goto am
	}
	aK = 0
	ak = aK
	h = aK
	i = aK
ap:
	bP = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	aM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[26])))
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, d2, aM, d3)
	a = m.M
	if P == 0 {
		goto aq
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bQ {
		k = P
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ + 1
	k = P
N:
	d7 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[27])))
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bU == 0 {
		goto ar
	}
	d9 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, k, bT)
	a = m.M
	n = d9
as:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == 0 {
		goto at
	}
	if 1073741823 < al {
		goto O
	}
	bV = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ec = m.G43
	if eb == ec {
		goto au
	}
	am = -2147483648
	u = 0
	an = d + 12
	A = n
l:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	S = Fn2021(m, A, an, am)
	a = m.M
	if u == b0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if S == 0 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ak
	if ao == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if h == 0 {
		E = d
		F = S
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		E = d
		F = S
		goto d
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb == 0 {
		dp = d
		dq = S
		dr = h
		goto Q
	}
	E = d
	F = S
d:
	m.G0 = E + 16
	return F
Q:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	E = dp
	F = dq
	goto d
e:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		E = B
		F = C
		goto d
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = do
	if do != 0 {
		E = B
		F = C
		goto d
	}
	dp = B
	dq = C
	dr = D
	goto Q
p:
	if ax == 0 {
		E = d
		F = aw
		goto d
	}
	B = d
	C = aw
	D = ax
	goto e
a:
	eE = m.G1
	Fn2018(m, eE+491, r, p)
	a = m.M
	aw = 0
	ax = q
	goto p
R:
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	p = dj
	q = dk
	r = dl
	goto a
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ak
	if av == 0 {
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		goto q
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto s
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if ab == 0 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if Z == 0 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < da {
		goto u
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = db
	if db != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	if Y == 0 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	eB = m.G1
	de = 0
	if ac != 0 {
		goto av
	}
	p = eB + 2120
	q = de
	r = aa
	goto a
T:
	Y = c0
	Z = l
	aa = 228
	ab = c
	ac = v
	goto S
U:
	c0 = 0
	goto T
b:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		aw = cX
		ax = w
		goto p
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	aw = cZ
	ax = w
	goto p
V:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	w = cV
	goto b
W:
	p = bL
	q = 0
	r = 216
	goto a
k:
	a7 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[28])))
	ad = 0
	b = Fn2012(m, dE, ad, ad, ad, ad)
	a = m.M
	if b != 0 {
		goto aw
	}
	p = a7 + 2120
	q = 0
	r = 218
	goto a
X:
	if 1073741823 < aA {
		goto Y
	}
	a6 = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a6
	if a6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	dC = m.G5
	if J != dC {
		goto M
	}
	goto k
ak:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto Z
	}
	dw = m.G1
	dx = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a5, dy)
	a = m.M
	if dz != 0 {
		goto ax
	}
	bL = dw + 2120
	goto W
al:
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = a4
	J = I
	aA = a4
	goto X
Z:
	dA = m.G1
	az = Fn2025(m, ay)
	a = m.M
	if az != 0 {
		goto ay
	}
	bL = dA + 2120
	goto W
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
ay:
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	J = az
	aA = dB
	goto X
Y:
	dD = m.G5
	if J != dD {
		goto M
	}
	goto k
aw:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aB = dF
az:
	x = *(*int32)(unsafe.Add(a, uint32(aB)))
	if x == 0 {
		goto aA
	}
	dG = m.G5
	if x != dG {
		goto aB
	}
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if a8 != 0 {
		aB = a8
		goto az
	}
	aC = 0
	ae = aC
	f = aC
	g = aC
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 1
aD:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bc
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	G = m.Env.PyObject_VectorcallMethod(m, dJ, d+8, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bd {
		goto aa
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	if be != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	dK = m.G1
	if G == 0 {
		goto aE
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		goto ab
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	dL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[28])))
	bh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bh {
		K = aE
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh + 1
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[28])))
	K = dN
aF:
	bi = *(*int32)(unsafe.Add(a, uint32(s)+92))
	af = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	if af == 0 {
		goto w
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto w
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if bk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if f == 0 {
		B = d
		C = K
		D = b
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		B = d
		C = K
		D = b
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		B = d
		C = K
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	B = d
	C = K
	D = b
	goto e
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a9 + 1
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aH:
	dH = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ae = x
	f = dH
	g = aD
	goto aC
aE:
	L = *(*int32)(unsafe.Add(a, uint32(s)+88))
	dO = m.G6
	if L == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(L)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dO)))
	if y != t {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	ah = L
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae
	if ai == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto z
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz
	if bz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	if g == 0 {
		goto A
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if f == 0 {
		w = b
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		w = b
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD == 0 {
		cV = b
		cW = f
		goto V
	}
	w = b
	goto b
i:
	bE = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ae
	if aj == 0 {
		goto B
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bH {
		goto C
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bI
	if bI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if G != 0 {
		goto aK
	}
	N = 221
aL:
	if G != 0 {
		goto aM
	}
	O = dK + 2120
aN:
	if f == 0 {
		p = O
		q = b
		r = N
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		p = O
		q = b
		r = N
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bK
	if bK == 0 {
		dj = O
		dk = b
		dl = N
		dm = f
		goto R
	}
	p = O
	q = b
	r = N
	goto a
aI:
	dP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dP)+84))
	if bp&67108864 == 0 {
		goto aO
	}
	dQ = Fn2026(m, y, t)
	a = m.M
	aI = dQ
ac:
	if aI == 0 {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(s)+88))
	ag = dY
ad:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bu
	if ag == bu {
		goto y
	}
	ah = ag
	goto aJ
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	if -1 < dS {
		goto j
	}
	if -1 < bp {
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dT&1073741824 == 0 {
		goto j
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if dU&64 == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aF == 0 {
		goto aP
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bq < 1 {
		goto i
	}
	aG = aF + 16
	br = bq
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dV == t {
		ag = L
		goto ad
	}
	bs = br + -1
	if bs == 0 {
		goto i
	}
	aG = aG + 4
	br = bs
	goto aQ
j:
	dX = m.Env.PyErr_GivenExceptionMatches(m, y, t)
	a = m.M
	aI = dX
	goto ac
aP:
	aH = y
aR:
	if aH == 0 {
		goto aS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if bt != t {
		aH = bt
		goto aR
	}
	ag = L
	goto ad
aS:
	dW = m.G14
	aI = base.B2i32(t == dW)
	goto ac
aK:
	N = 0
	goto aL
aM:
	O = 0
	goto aN
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aT:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO + 1
aU:
	d1 = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	ak = z
	h = d1
	i = aL
	goto ap
c:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	if v != 0 {
		goto aV
	}
	cd = 0
	l = cd
	c = cd
D:
	cg = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[25])))
	aP = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[26])))
	ee = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ed, aP, ee)
	a = m.M
	if V == 0 {
		goto aW
	}
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ch {
		o = V
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ch + 1
	o = V
ae:
	ei = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	ej = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if cl == 0 {
		goto aX
	}
	ek = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, o, ck)
	a = m.M
	e = ek
aY:
	if e == 0 {
		c0 = o
		goto T
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	if c == e {
		aq = 1
		goto E
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+84))
	if -1 < en {
		goto F
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if eo&64 == 0 {
		goto F
	}
	ep = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ep)+84))
	if -1 < co {
		goto ag
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if eq&64 == 0 {
		goto ag
	}
	cp = 1
	if c == e {
		W = cp
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aQ == 0 {
		goto aZ
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if 1 <= cq {
		goto a0
	}
	cu = 0
a1:
	aq = cu
E:
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if v == 0 {
		goto ai
	}
	ez = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ez == l {
		goto ai
	}
	eA = m.Env.PyException_SetTraceback(m, v, l)
	a = m.M
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = v
	if ar == 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if c == 0 {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if aq != 0 {
		goto a2
	}
	as = 0
	Y = as
	Z = as
	aa = 227
	ab = as
	ac = as
	goto S
aq:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto a3
	}
	d4 = m.G11
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = m.Env.PyErr_GivenExceptionMatches(m, bR, d5)
	a = m.M
	if d6 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bS = Fn2025(m, aM)
	a = m.M
	if bS == 0 {
		goto c
	}
	k = bS
	goto N
ar:
	ea = m.Env.PyObject_GetAttr(m, k, bT)
	a = m.M
	n = ea
	goto as
at:
	if 1073741823 < al {
		goto c
	}
	cc = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
au:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX + 1
a5:
	aN = 1
	aO = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		am = aN
		u = R
		an = aO
		A = Q
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		am = aN
		u = R
		an = aO
		A = Q
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	am = aN
	u = R
	an = aO
	A = Q
	goto l
aV:
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ce + 1
a6:
	U = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if U == 0 {
		l = 0
		c = T
		goto D
	}
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		l = U
		c = T
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cf + 1
	l = U
	c = T
	goto D
aW:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto a7
	}
	ef = m.G11
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_GivenExceptionMatches(m, ci, eg)
	a = m.M
	if eh == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cj = Fn2025(m, aP)
	a = m.M
	if cj == 0 {
		goto U
	}
	o = cj
	goto ae
aX:
	el = m.Env.PyObject_GetAttr(m, o, ck)
	a = m.M
	e = el
	goto aY
F:
	ey = m.Env.PyErr_GivenExceptionMatches(m, c, e)
	a = m.M
	aq = ey
	goto E
ag:
	if co&67108864 == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aU {
		goto a8
	}
	a0 = 0
aj:
	aq = a0
	goto E
f:
	cu = W
	goto a1
aZ:
	aT = c
a9:
	if aT == 0 {
		goto ba
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if ct != e {
		aT = ct
		goto a9
	}
	W = cp
	goto f
a0:
	aR = aQ + 16
	aS = cq + -1
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(aR)))
	cs = base.B2i32(cr == e)
	if cr == e {
		W = cs
		goto f
	}
	if aS != 0 {
		aR = aR + 4
		aS = aS + -1
		goto bb
	}
	W = cs
	goto f
ba:
	er = m.G14
	W = base.B2i32(e == er)
	goto f
a8:
	aV = e + 16
	cv = aU
bc:
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if c == es {
		goto bd
	}
	cw = cv + -1
	if cw != 0 {
		aV = aV + 4
		cv = cw
		goto bc
	}
	aW = 0
be:
	H = *(*int32)(unsafe.Add(a, uint32(e+16+aW<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et)+84))
	if -1 < eu {
		goto g
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if ev&64 == 0 {
		goto g
	}
	ap = 1
	if c == H {
		X = ap
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aX == 0 {
		goto bf
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if cx < 1 {
		goto g
	}
	aY = aX + 16
	cy = cx
bg:
	ew = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ew == H {
		X = ap
		goto h
	}
	cz = cy + -1
	if cz == 0 {
		goto g
	}
	aY = aY + 4
	cy = cz
	goto bg
bd:
	a0 = 1
	goto aj
h:
	a0 = X
	goto aj
bh:
	X = 0
	goto h
g:
	cB = aW + 1
	if cB != aU {
		aW = cB
		goto be
	}
	goto bh
bf:
	aZ = c
bi:
	if aZ == 0 {
		goto bj
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cA != H {
		aZ = cA
		goto bi
	}
	X = ap
	goto h
bj:
	ex = m.G14
	if H == ex {
		X = ap
		goto h
	}
	goto g
a2:
	at = *(*int32)(unsafe.Add(a, uint32(j)+88))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = cK
	if at == cK {
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cL {
		goto J
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cM
	if cM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	cN = *(*int32)(unsafe.Add(a, uint32(j)+92))
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ak
	if au == 0 {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cO {
		goto K
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cP
	if cP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	if i == 0 {
		goto L
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cQ {
		goto L
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cR
	if cR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	a1 = 0
	if h == a1 {
		w = a1
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		w = a1
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	cU = 0
	if cT != 0 {
		w = cU
		goto b
	}
	cV = cU
	cW = h
	goto V
av:
	eC = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(df <= 1073741823) {
		p = eC + 2120
		q = de
		r = aa
		goto a
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dg
	eD = m.G1
	dh = eD + 2120
	di = 0
	if dg != 0 {
		p = dh
		q = di
		r = aa
		goto a
	}
	dj = dh
	dk = di
	dl = aa
	dm = ac
	goto R
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cD, b, p, U, V, aB, W, aC, X, aD, Y, aE, Z, aF, aa int32
	var aG, ab, aH, ac, aI, cE, cF, cG, cH, ad, aJ, aK, cI, s, aL, ae int32
	var aM, cJ, aN, cK, aO, af, aP, cL, aQ, cM, aR, ag, aS, cN, aT, cO int32
	var aU, ah, aV, cP, aW, cQ, aX, ai, aY, cR, aZ, cS, a0, aj, a1, cT int32
	var a2, cU, a3, ak, cV, t, cW, cX, cY, u, a4, a5, al, a6, am, a7 int32
	var an, a8, ao, a9, ap, ba, aq, bb, v, bc, bd, ar, be, cZ, bf, c0 int32
	var as, bg, bh, c1, w, bi, at, bj, c2, bk, c3, bl, au, bm, c4, bn int32
	var c5, bo, av, bp, c6, bq, c7, br, aw, bs, c8, bt, c9, bu, ax, bv int32
	var da, bw, db, bx, ay, by, dc, bz, dd, bA, f, g, h, i, j, k int32
	var l, bB, x, az, aA, bC, de, bD, bE, d, df, n, dg, bF, bG, bH int32
	var dh, di, dj, y, bI, bJ, z, bK, bL, A, bM, bN, B, bO, bP, C int32
	var bQ, bR, D, bS, bT, E, bU, bV, F, bW, bX, bY, dk, bZ, b0, b1 int32
	var b2, c, b3, b4, b5, b6, b7, b8, b9, ca, cb, dl, G, dm, dn, cc int32
	var do, H, cd, ce, q, cf, cg, ch, ci, cj, ck, e, I, cl, cm, J int32
	var cn, co, K, cp, cq, L, cr, cs, N, ct, cu, O, cv, cw, P, cx int32
	var cy, Q, cz, cA, R, cB, cC, r int32
	var S, dp, dq, dr, ds, dt, o int64
	_, _, _, _ = cY, df, dg, dj
	T = 0
	cD = m.G0
	b = cD - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	p = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == T {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto e
	}
	if U == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 80052
	dg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto R
	}
	bF = n + 6181
S:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 1 {
		goto T
	}
	bG = 8
U:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	if l2 < 1 {
		goto V
	}
	bH = n + 30144
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, n+122397, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto f
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bK {
		goto g
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bL
	if bL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		goto h
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	if bN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	bY = m.G1
	Fn2373(m, bY+80032, 206, bY+2228)
	a = m.M
	r = 0
c:
	m.G0 = b + 160
	return r
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto o
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if N == 0 {
		goto r
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto r
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if P == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto t
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cy
	if cy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if R == 0 {
		r = e
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		r = e
		goto c
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = e
	goto c
F:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	e = ck
	goto a
v:
	cf = m.G1
	Fn2373(m, cf+80032, 206, cf+2228)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cg {
		e = 0
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ch
	ci = 0
	if ch != 0 {
		e = ci
		goto a
	}
	cj = q
	ck = ci
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	b3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b3 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b4 + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b5 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b6 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b8 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b9 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ca + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cb + 1
af:
	dl = m.G2
	G = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	cc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	do = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
	H = Fn2885(m, dm, dl+1386, dn, c, cc, cc, do)
	a = m.M
	if H == 0 {
		q = c
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		e = H
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce == 0 {
		cj = c
		ck = H
		goto F
	}
	e = H
	goto a
H:
	dk = *(*int32)(unsafe.Add(a, uint32(x)+152))
	bZ = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if bZ != 0 {
		c = bZ
		goto G
	}
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < b1 {
		q = b0
		goto v
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = b1 + 1
	q = b2
	goto v
d:
	bB = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[38])))
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[39])))
	if bC < 1 {
		goto H
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if de != 48 {
		goto H
	}
	bD = m.G1
	bE = bC + -1
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[39]))) = bE
	d = *(*int32)(unsafe.Add(a, uint32(bD+905908+bE<<2)+uint32(_consts[44])))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	df = m.Env.PyObject_Init(m, d, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto G
w:
	switch l2 + -1 {
	case 0:
		bd = T
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	case 6:
		goto O
	case 7:
		goto ag
	default:
		goto Q
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
x:
	cE = m.G1
	cF = Fn2868(m, l3, l1+l2<<2, b+64, b+112, l2, U, cE+80052)
	a = m.M
	if cF < 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cG != 0 {
		goto ah
	}
	cH = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[36])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK != 0 {
		ae = aK
		goto aj
	}
	cI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	ae = s
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM != 0 {
		af = aM
		goto al
	}
	cJ = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aN {
		goto am
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aN + 1
am:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	af = aO
al:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aP != 0 {
		ag = aP
		goto an
	}
	cL = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aQ {
		goto ao
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = aQ + 1
ao:
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	ag = aR
an:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS != 0 {
		ah = aS
		goto ap
	}
	cN = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aT {
		goto aq
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aT + 1
aq:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	ah = aU
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aV != 0 {
		ai = aV
		goto ar
	}
	cP = m.G31
	aW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < aW {
		goto as
	}
	cQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aW + 1
as:
	aX = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	ai = aX
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aY != 0 {
		aj = aY
		goto at
	}
	cR = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < aZ {
		goto au
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = aZ + 1
au:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	aj = a0
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a1 != 0 {
		ak = a1
		goto av
	}
	cT = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < a2 {
		goto aw
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = a2 + 1
aw:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	ak = a3
av:
	if l2 != 0 {
		f = ag
		g = af
		h = ae
		i = ah
		j = ai
		k = aj
		l = ak
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cV != 0 {
		f = ag
		g = af
		h = ae
		i = ah
		j = ai
		k = aj
		l = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 80052
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, t+122397, b+32)
	a = m.M
	goto e
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	goto x
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	goto z
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	goto A
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	goto B
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	goto C
E:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = W
	goto D
P:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	goto E
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < be {
		bf = bd
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = be + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bf = cZ
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	if bf != 0 {
		goto aG
	}
	c0 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[36])))
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
aG:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bh != 0 {
		at = bh
		goto aI
	}
	c1 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[37])))
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bi + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	at = w
aI:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj != 0 {
		au = bj
		goto aK
	}
	c2 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < bk {
		goto aL
	}
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c3))) = bk + 1
aL:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	au = bl
aK:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm != 0 {
		av = bm
		goto aM
	}
	c4 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < bn {
		goto aN
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = bn + 1
aN:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	av = bo
aM:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bp != 0 {
		aw = bp
		goto aO
	}
	c6 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < bq {
		goto aP
	}
	c7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c7))) = bq + 1
aP:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	aw = br
aO:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs != 0 {
		ax = bs
		goto aQ
	}
	c8 = m.G31
	bt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < bt {
		goto aR
	}
	c9 = m.G31
	*(*int32)(unsafe.Add(a, uint32(c9))) = bt + 1
aR:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	ax = bu
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bv != 0 {
		ay = bv
		goto aS
	}
	da = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < bw {
		goto aT
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = bw + 1
aT:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	ay = bx
aS:
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if by != 0 {
		f = av
		g = au
		h = at
		i = aw
		j = ax
		k = ay
		l = by
		goto d
	}
	dc = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < bz {
		goto aU
	}
	dd = m.G5
	*(*int32)(unsafe.Add(a, uint32(dd))) = bz + 1
aU:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	f = av
	g = au
	h = at
	i = aw
	j = ax
	k = ay
	l = bA
	goto d
J:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bc + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	bd = v
	goto I
K:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bb + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	goto J
L:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ba {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	goto K
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a9 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a9 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	goto L
N:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a8 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a8 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	goto M
O:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	goto N
ag:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a6 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	goto O
R:
	bF = n + 7131
	goto S
T:
	bG = 1
	goto U
V:
	bH = n + 122975
	goto W
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, dC, b, c, dD, dE, a8, dF, dG, dH, a9, dI, aD, dJ, X, ba int32
	var bb, dK, dL, dM, bc, aE, aF, aG, bd, be, e, dN, bf, aH, dO, bg int32
	var dP, dQ, g, dR, bh, dS, bi, dT, dU, u, bj, aI, bk, bl, dV, dW int32
	var aJ, aK, bm, bn, bo, bp, E, v, bq, br, dX, dY, dZ, w, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, aL, bC, bD, bE, al, d0, aM, bF int32
	var d1, d2, F, bG, d3, aN, d4, Y, bH, bI, d5, d6, d7, bJ, h, d8 int32
	var bK, d9, bL, ea, eb, d, bM, bN, bO, bP, ec, aO, ed, Z, bQ, bR int32
	var ee, ef, eg, bS, i, eh, bT, ei, bU, ej, ek, j, aP, bV, bW, el int32
	var em, aQ, aR, bX, bY, bZ, b0, aa, G, b1, b2, en, x, b3, b4, b5 int32
	var b6, b7, eo, b8, aS, ep, b9, eq, er, y, es, et, aT, aU, ca, cb int32
	var cc, cd, ce, z, H, cf, eu, ev, A, cg, ab, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, am, cr, cs, ct, cu, cv, ac, ad, ae, af, ag int32
	var ah, ai, aj, cw, cx, cy, cz, cA, an, cB, cC, ew, aV, s, f, ao int32
	var ap, ex, cD, aW, ey, cE, ez, eA, B, eB, eC, aX, aY, cF, cG, cH int32
	var cI, I, C, cJ, cK, eD, D, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, ak, cX, cY, cZ, c0, c1, J, K, L, N, O, P, c2 int32
	var aq, c3, c4, c5, c6, ar, c7, c8, c9, da, db, dc, dd, de, aZ, a0 int32
	var a1, a2, a3, a4, a5, Q, R, S, T, U, V, W, df, dg, dh, di int32
	var dj, dk, as, at, au, av, dl, aw, ax, ay, az, aA, aB, aC, a6, dm int32
	var dn, k, l, n, o, p, q, r, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, t, eE, dA, eF, dB int32
	a7 = 0
	dC = m.G0
	b = dC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dD {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		dB = a7
	}
Z:
	m.G0 = b + 32
	return dB
t:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dB = eF
	goto Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto t
a:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eE == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	dA = m.G1
	Fn2373(m, dA+690, t, dA+2228)
	a = m.M
	goto b
c:
	if l == 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if r == 0 {
		t = n
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		t = n
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		t = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = n
	goto a
u:
	a6 = 0
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dm {
		k = aw
		l = ax
		n = ay
		o = a6
		p = aA
		q = aB
		r = aC
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dn
	if dn != 0 {
		k = aw
		l = ax
		n = ay
		o = a6
		p = aA
		q = aB
		r = aC
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	k = aw
	l = ax
	n = ay
	o = a6
	p = aA
	q = aB
	r = aC
	goto c
e:
	dl = 0
	k = as
	l = F
	n = at
	o = dl
	p = au
	q = av
	r = dl
	goto c
v:
	as = di
	at = dj
	au = 0
	av = dk
	goto e
w:
	dh = 0
	di = dh
	dj = dg
	dk = dh
	goto v
x:
	dg = 518
	goto w
y:
	df = 0
	as = df
	at = 519
	au = d
	av = df
	goto e
d:
	if T != 0 {
		aw = Q
		ax = R
		ay = S
		az = T
		aA = U
		aB = V
		aC = W
		goto u
	}
	k = Q
	l = R
	n = S
	o = 0
	p = U
	q = V
	r = W
	goto c
k:
	Q = aZ
	R = a0
	S = a1
	T = a2
	U = a3
	V = a5
	W = a4
	goto d
z:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	aZ = c7
	a0 = c8
	a1 = c9
	a2 = da
	a3 = dc
	a4 = dd
	a5 = de
	goto k
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c5 <= 1073741823 {
		goto ab
	}
	Q = J
	R = K
	S = L
	T = N
	U = P
	V = 0
	W = c2
	goto d
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cM
	if aq == 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
l:
	c2 = 0
	if O != 0 {
		goto aa
	}
	Q = J
	R = K
	S = L
	T = N
	U = P
	V = 0
	W = c2
	goto d
m:
	ex = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[50])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cE == 0 {
		goto ad
	}
	ez = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, aW, cD)
	a = m.M
	B = ez
ae:
	if B != 0 {
		goto af
	}
	J = s
	K = f
	L = 521
	N = ao
	O = ap
	P = 0
	goto l
n:
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == 0 {
		goto ag
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, aH, bf)
	a = m.M
	g = dP
ah:
	if g != 0 {
		goto ai
	}
	bj = 0
aj:
	aI = 0
	aw = aI
	ax = bj
	ay = 513
	az = e
	aA = aI
	aB = 0
	aC = aI
	goto u
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd
	if l2 != 0 {
		goto ak
	}
	J = 0
	K = aG
	L = 518
	N = aE
	O = aF
	P = bd
	goto l
X:
	dE = m.G5
	if l2 == dE {
		goto al
	}
	a8 = 505
	if l2 == 0 {
		t = a8
		goto a
	}
	dF = m.G1
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+77816)
	a = m.M
	t = a8
	goto a
al:
	a9 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45])))
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aD, dJ)
	a = m.M
	if X == 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		e = X
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
	e = X
	goto n
am:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto A
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bb, dL)
	a = m.M
	if dM != 0 {
		goto an
	}
	t = 512
	goto a
A:
	bc = Fn2376(m, aD)
	a = m.M
	if bc != 0 {
		e = bc
		goto n
	}
	t = 512
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < be {
		s = l2
		f = aG
		ao = aE
		ap = aF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = be + 1
	s = l2
	f = aG
	ao = aE
	ap = aF
	goto m
ag:
	dQ = m.Env.PyObject_GetAttr(m, aH, bf)
	a = m.M
	g = dQ
	goto ah
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G43
	if dV == dW {
		goto ap
	}
	E = e
	v = 0
	bq = b | 4
	br = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	dZ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	if w == 0 {
		bC = u
		bD = E
		bE = v
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bs + 1
as:
	bt = m.Env.PyObject_Vectorcall(m, E, bq, br, w)
	a = m.M
	if v == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if bt != 0 {
		goto at
	}
	aL = 0
	bC = aL
	bD = aL
	bE = aL
ar:
	al = 0
	ac = bC
	ad = al
	ae = 512
	af = bD
	ag = bE
	ah = al
	ai = al
	aj = al
au:
	if ag == 0 {
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ah
		a4 = ai
		a5 = aj
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ah
		a4 = ai
		a5 = aj
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx == 0 {
		c7 = ac
		c8 = ad
		c9 = ae
		da = af
		db = ag
		dc = ah
		dd = ai
		de = aj
		goto z
	}
	Q = ac
	R = ad
	S = ae
	T = af
	U = ah
	V = aj
	W = ai
	goto d
ai:
	dR = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[48])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bi == 0 {
		goto av
	}
	dT = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	u = dT
aw:
	if u != 0 {
		goto ao
	}
	bj = g
	goto aj
av:
	dU = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	u = dU
	goto aw
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm + 1
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	E = aJ
	v = aK
	bq = b
	br = 2
	goto aq
az:
	cy = Fn2879(m, l0, ab, b+28)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	if cy == 1 {
		goto aA
	}
	if cy == 0 {
		goto aB
	}
	dg = bM
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bF {
		F = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	F = d2
aC:
	bG = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[45])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aN, d4)
	a = m.M
	if Y == 0 {
		goto aD
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		h = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH + 1
	h = Y
H:
	d8 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[52])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bL == 0 {
		goto aE
	}
	ea = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, h, bK)
	a = m.M
	d = ea
aF:
	bM = 518
	if d != 0 {
		goto aG
	}
	di = 0
	dj = bM
	dk = h
	goto v
aD:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aH
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bI, d6)
	a = m.M
	if d7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bJ = Fn2376(m, aN)
	a = m.M
	if bJ == 0 {
		goto x
	}
	h = bJ
	goto H
aE:
	eb = m.Env.PyObject_GetAttr(m, h, bK)
	a = m.M
	d = eb
	goto aF
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bP = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45])))
	aO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aO, ed)
	a = m.M
	if Z == 0 {
		goto aI
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		i = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ + 1
	i = Z
J:
	eh = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[54])))
	ei = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bU == 0 {
		goto aJ
	}
	ej = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, i, bT)
	a = m.M
	j = ej
aK:
	if j != 0 {
		goto aL
	}
	aP = 0
	k = aP
	l = F
	n = 519
	o = i
	p = d
	q = aP
	r = aP
	goto c
aI:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aM
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bR, ef)
	a = m.M
	if eg == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bS = Fn2376(m, aO)
	a = m.M
	if bS == 0 {
		goto y
	}
	i = bS
	goto J
aJ:
	ek = m.Env.PyObject_GetAttr(m, i, bT)
	a = m.M
	j = ek
	goto aK
aL:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	el = *(*int32)(unsafe.Add(a, uint32(j)+4))
	em = m.G43
	if el == em {
		goto aN
	}
	aa = j
	G = 0
	b1 = -2147483647
	b2 = b + 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	en = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	x = Fn2369(m, aa, b2, b1)
	a = m.M
	if G == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	b7 = 0
	if x != 0 {
		goto aP
	}
	as = b7
	at = 519
	au = d
	av = 0
	goto e
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY + 1
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	aa = aQ
	G = aR
	b1 = 2
	b2 = b
	goto aO
aP:
	eo = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b9 == 0 {
		goto aS
	}
	eq = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aS, b8)
	a = m.M
	y = eq
aT:
	if y != 0 {
		goto aU
	}
	as = b7
	at = 519
	au = d
	av = x
	goto e
aS:
	er = m.Env.PyObject_GetAttr(m, aS, b8)
	a = m.M
	y = er
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G43
	if es == et {
		goto aV
	}
	ce = b | 4
	z = 0
	H = d
	cf = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	eu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu
	ev = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[55])))
	if A == 0 {
		cr = z
		cs = H
		ct = y
		cu = x
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
aY:
	ab = m.Env.PyObject_Vectorcall(m, H, ce, cf, A)
	a = m.M
	if z == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if ab != 0 {
		goto az
	}
	am = 0
	cr = am
	cs = am
	ct = am
	cu = am
aX:
	cv = 0
	ac = cv
	ad = F
	ae = 518
	af = cv
	ag = cr
	ah = cs
	ai = ct
	aj = cu
	goto au
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ca {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ca + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cb {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	ce = b
	z = aU
	H = aT
	cf = 3
	goto aW
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	s = ew
	f = F
	ao = aV
	ap = aV
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
ad:
	eA = m.Env.PyObject_GetAttr(m, aW, cD)
	a = m.M
	B = eA
	goto ae
af:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eC = m.G43
	if eB == eC {
		goto a1
	}
	I = f
	C = ao
	cJ = b + 4
	cK = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	eD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[55])))
	if D == 0 {
		cX = s
		cY = I
		cZ = C
		c0 = ap
		c1 = B
		goto a3
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cL + 1
a4:
	cM = m.Env.PyObject_Vectorcall(m, I, cJ, cK, D)
	a = m.M
	if C == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto S
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if cM != 0 {
		goto ac
	}
	ak = 0
	cX = ak
	cY = ak
	cZ = ak
	c0 = ak
	c1 = ak
a3:
	J = cX
	K = cY
	L = 517
	N = cZ
	O = c0
	P = c1
	goto l
a1:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
a5:
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cG + 1
a6:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	I = aX
	C = aY
	cJ = b
	cK = 2
	goto a2
ab:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c6
	ar = 0
	if c6 != 0 {
		Q = J
		R = K
		S = L
		T = N
		U = P
		V = ar
		W = ar
		goto d
	}
	c7 = J
	c8 = K
	c9 = L
	da = N
	db = O
	dc = P
	dd = ar
	de = ar
	goto z
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, dC, b, c, dD, dE, a8, dF, dG, dH, a9, dI, aD, dJ, X, ba int32
	var bb, dK, dL, dM, bc, aE, aF, aG, bd, be, e, dN, bf, aH, dO, bg int32
	var dP, dQ, g, dR, bh, dS, bi, dT, dU, u, bj, aI, bk, bl, dV, dW int32
	var aJ, aK, bm, bn, bo, bp, E, v, bq, br, dX, dY, dZ, w, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, aL, bC, bD, bE, al, d0, aM, bF int32
	var d1, d2, F, bG, d3, aN, d4, Y, bH, bI, d5, d6, d7, bJ, h, d8 int32
	var bK, d9, bL, ea, eb, d, bM, bN, bO, bP, ec, aO, ed, Z, bQ, bR int32
	var ee, ef, eg, bS, i, eh, bT, ei, bU, ej, ek, j, aP, bV, bW, el int32
	var em, aQ, aR, bX, bY, bZ, b0, aa, G, b1, b2, en, x, b3, b4, b5 int32
	var b6, b7, eo, b8, aS, ep, b9, eq, er, y, es, et, aT, aU, ca, cb int32
	var cc, cd, ce, z, H, cf, eu, ev, A, cg, ab, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, am, cr, cs, ct, cu, cv, ac, ad, ae, af, ag int32
	var ah, ai, aj, cw, cx, cy, cz, cA, an, cB, cC, ew, aV, s, f, ao int32
	var ap, ex, cD, aW, ey, cE, ez, eA, B, eB, eC, aX, aY, cF, cG, cH int32
	var cI, I, C, cJ, cK, eD, D, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, ak, cX, cY, cZ, c0, c1, J, K, L, N, O, P, c2 int32
	var aq, c3, c4, c5, c6, ar, c7, c8, c9, da, db, dc, dd, de, aZ, a0 int32
	var a1, a2, a3, a4, a5, Q, R, S, T, U, V, W, df, dg, dh, di int32
	var dj, dk, as, at, au, av, dl, aw, ax, ay, az, aA, aB, aC, a6, dm int32
	var dn, k, l, n, o, p, q, r, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, t, eE, dA, eF, dB int32
	a7 = 0
	dC = m.G0
	b = dC - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dD {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		dB = a7
	}
Z:
	m.G0 = b + 32
	return dB
t:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dB = eF
	goto Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto t
a:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eE == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	dA = m.G1
	Fn2373(m, dA+45404, t, dA+2228)
	a = m.M
	goto b
c:
	if l == 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < do {
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if q == 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < du {
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dv
	if dv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if r == 0 {
		t = n
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		t = n
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		t = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	t = n
	goto a
u:
	a6 = 0
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dm {
		k = aw
		l = ax
		n = ay
		o = a6
		p = aA
		q = aB
		r = aC
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dn
	if dn != 0 {
		k = aw
		l = ax
		n = ay
		o = a6
		p = aA
		q = aB
		r = aC
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	k = aw
	l = ax
	n = ay
	o = a6
	p = aA
	q = aB
	r = aC
	goto c
e:
	dl = 0
	k = as
	l = F
	n = at
	o = dl
	p = au
	q = av
	r = dl
	goto c
v:
	as = di
	at = dj
	au = 0
	av = dk
	goto e
w:
	dh = 0
	di = dh
	dj = dg
	dk = dh
	goto v
x:
	dg = 537
	goto w
y:
	df = 0
	as = df
	at = 538
	au = d
	av = df
	goto e
d:
	if T != 0 {
		aw = Q
		ax = R
		ay = S
		az = T
		aA = U
		aB = V
		aC = W
		goto u
	}
	k = Q
	l = R
	n = S
	o = 0
	p = U
	q = V
	r = W
	goto c
k:
	Q = aZ
	R = a0
	S = a1
	T = a2
	U = a3
	V = a5
	W = a4
	goto d
z:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	aZ = c7
	a0 = c8
	a1 = c9
	a2 = da
	a3 = dc
	a4 = dd
	a5 = de
	goto k
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c5 <= 1073741823 {
		goto ab
	}
	Q = J
	R = K
	S = L
	T = N
	U = P
	V = 0
	W = c2
	goto d
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cM
	if aq == 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c3 {
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c4
	if c4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
l:
	c2 = 0
	if O != 0 {
		goto aa
	}
	Q = J
	R = K
	S = L
	T = N
	U = P
	V = 0
	W = c2
	goto d
m:
	ex = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[50])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if cE == 0 {
		goto ad
	}
	ez = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, aW, cD)
	a = m.M
	B = ez
ae:
	if B != 0 {
		goto af
	}
	J = s
	K = f
	L = 540
	N = ao
	O = ap
	P = 0
	goto l
n:
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[47])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == 0 {
		goto ag
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, aH, bf)
	a = m.M
	g = dP
ah:
	if g != 0 {
		goto ai
	}
	bj = 0
aj:
	aI = 0
	aw = aI
	ax = bj
	ay = 532
	az = e
	aA = aI
	aB = 0
	aC = aI
	goto u
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bd
	if l2 != 0 {
		goto ak
	}
	J = 0
	K = aG
	L = 537
	N = aE
	O = aF
	P = bd
	goto l
X:
	dE = m.G5
	if l2 == dE {
		goto al
	}
	a8 = 524
	if l2 == 0 {
		t = a8
		goto a
	}
	dF = m.G1
	dG = m.G10
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	m.Env.PyErr_SetString(m, dH, dF+77816)
	a = m.M
	t = a8
	goto a
al:
	a9 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45])))
	aD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aD, dJ)
	a = m.M
	if X == 0 {
		goto am
	}
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		e = X
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
	e = X
	goto n
am:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto A
	}
	dK = m.G11
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bb, dL)
	a = m.M
	if dM != 0 {
		goto an
	}
	t = 531
	goto a
A:
	bc = Fn2376(m, aD)
	a = m.M
	if bc != 0 {
		e = bc
		goto n
	}
	t = 531
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < be {
		s = l2
		f = aG
		ao = aE
		ap = aF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = be + 1
	s = l2
	f = aG
	ao = aE
	ap = aF
	goto m
ag:
	dQ = m.Env.PyObject_GetAttr(m, aH, bf)
	a = m.M
	g = dQ
	goto ah
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = m.G43
	if dV == dW {
		goto ap
	}
	E = e
	v = 0
	bq = b | 4
	br = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	dX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	dZ = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	if w == 0 {
		bC = u
		bD = E
		bE = v
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bs + 1
as:
	bt = m.Env.PyObject_Vectorcall(m, E, bq, br, w)
	a = m.M
	if v == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto C
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	if bt != 0 {
		goto at
	}
	aL = 0
	bC = aL
	bD = aL
	bE = aL
ar:
	al = 0
	ac = bC
	ad = al
	ae = 531
	af = bD
	ag = bE
	ah = al
	ai = al
	aj = al
au:
	if ag == 0 {
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ah
		a4 = ai
		a5 = aj
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		aZ = ac
		a0 = ad
		a1 = ae
		a2 = af
		a3 = ah
		a4 = ai
		a5 = aj
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx == 0 {
		c7 = ac
		c8 = ad
		c9 = ae
		da = af
		db = ag
		dc = ah
		dd = ai
		de = aj
		goto z
	}
	Q = ac
	R = ad
	S = ae
	T = af
	U = ah
	V = aj
	W = ai
	goto d
ai:
	dR = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[56])))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bi == 0 {
		goto av
	}
	dT = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	u = dT
aw:
	if u != 0 {
		goto ao
	}
	bj = g
	goto aj
av:
	dU = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	u = dU
	goto aw
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bm + 1
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bn + 1
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	E = aJ
	v = aK
	bq = b
	br = 2
	goto aq
az:
	cy = Fn2879(m, l0, ab, b+28)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		goto G
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	if cy == 1 {
		goto aA
	}
	if cy == 0 {
		goto aB
	}
	dg = bM
	goto w
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bF {
		F = aM
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bF + 1
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	F = d2
aC:
	bG = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[45])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aN, d4)
	a = m.M
	if Y == 0 {
		goto aD
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		h = Y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH + 1
	h = Y
H:
	d8 = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[52])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bL == 0 {
		goto aE
	}
	ea = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, h, bK)
	a = m.M
	d = ea
aF:
	bM = 537
	if d != 0 {
		goto aG
	}
	di = 0
	dj = bM
	dk = h
	goto v
aD:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aH
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, bI, d6)
	a = m.M
	if d7 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bJ = Fn2376(m, aN)
	a = m.M
	if bJ == 0 {
		goto x
	}
	h = bJ
	goto H
aE:
	eb = m.Env.PyObject_GetAttr(m, h, bK)
	a = m.M
	d = eb
	goto aF
aG:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	bP = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[45])))
	aO = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[53])))
	ed = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, ec, aO, ed)
	a = m.M
	if Z == 0 {
		goto aI
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bQ {
		i = Z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bQ + 1
	i = Z
J:
	eh = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[54])))
	ei = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bU == 0 {
		goto aJ
	}
	ej = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, i, bT)
	a = m.M
	j = ej
aK:
	if j != 0 {
		goto aL
	}
	aP = 0
	k = aP
	l = F
	n = 538
	o = i
	p = d
	q = aP
	r = aP
	goto c
aI:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto aM
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bR, ef)
	a = m.M
	if eg == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bS = Fn2376(m, aO)
	a = m.M
	if bS == 0 {
		goto y
	}
	i = bS
	goto J
aJ:
	ek = m.Env.PyObject_GetAttr(m, i, bT)
	a = m.M
	j = ek
	goto aK
aL:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bV {
		goto K
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	if bW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	el = *(*int32)(unsafe.Add(a, uint32(j)+4))
	em = m.G43
	if el == em {
		goto aN
	}
	aa = j
	G = 0
	b1 = -2147483647
	b2 = b + 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	en = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	x = Fn2369(m, aa, b2, b1)
	a = m.M
	if G == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto p
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	b7 = 0
	if x != 0 {
		goto aP
	}
	as = b7
	at = 538
	au = d
	av = 0
	goto e
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bX + 1
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bY + 1
aR:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	aa = aQ
	G = aR
	b1 = 2
	b2 = b
	goto aO
aP:
	eo = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[50])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ep = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b9 == 0 {
		goto aS
	}
	eq = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aS, b8)
	a = m.M
	y = eq
aT:
	if y != 0 {
		goto aU
	}
	as = b7
	at = 538
	au = d
	av = x
	goto e
aS:
	er = m.Env.PyObject_GetAttr(m, aS, b8)
	a = m.M
	y = er
	goto aT
aU:
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = m.G43
	if es == et {
		goto aV
	}
	ce = b | 4
	z = 0
	H = d
	cf = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	eu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eu
	ev = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[55])))
	if A == 0 {
		cr = z
		cs = H
		ct = y
		cu = x
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cg + 1
aY:
	ab = m.Env.PyObject_Vectorcall(m, H, ce, cf, A)
	a = m.M
	if z == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto N
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ck
	if ck != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	cn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	cp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cp {
		goto Q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cq
	if cq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if ab != 0 {
		goto az
	}
	am = 0
	cr = am
	cs = am
	ct = am
	cu = am
aX:
	cv = 0
	ac = cv
	ad = F
	ae = 537
	af = cv
	ag = cr
	ah = cs
	ai = ct
	aj = cu
	goto au
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ca {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ca + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cb {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
a0:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto R
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	ce = b
	z = aU
	H = aT
	cf = 3
	goto aW
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	s = ew
	f = F
	ao = aV
	ap = aV
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
ad:
	eA = m.Env.PyObject_GetAttr(m, aW, cD)
	a = m.M
	B = eA
	goto ae
af:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eC = m.G43
	if eB == eC {
		goto a1
	}
	I = f
	C = ao
	cJ = b + 4
	cK = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	eD = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[55])))
	if D == 0 {
		cX = s
		cY = I
		cZ = C
		c0 = ap
		c1 = B
		goto a3
	}
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cL + 1
a4:
	cM = m.Env.PyObject_Vectorcall(m, I, cJ, cK, D)
	a = m.M
	if C == 0 {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto S
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	cT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	if cM != 0 {
		goto ac
	}
	ak = 0
	cX = ak
	cY = ak
	cZ = ak
	c0 = ak
	c1 = ak
a3:
	J = cX
	K = cY
	L = 536
	N = cZ
	O = c0
	P = c1
	goto l
a1:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cF {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cF + 1
a5:
	cG = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cG + 1
a6:
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		goto W
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	I = aX
	C = aY
	cJ = b
	cK = 2
	goto a2
ab:
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c6
	ar = 0
	if c6 != 0 {
		Q = J
		R = K
		S = L
		T = N
		U = P
		V = ar
		W = ar
		goto d
	}
	c7 = J
	c8 = K
	c9 = L
	da = N
	db = O
	dc = P
	dd = ar
	de = ar
	goto z
}
func Fn3213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cw, b, cx, W, X, aC, cy, cz, z, T, cA, cB, cC, U, aD int32
	var h, cD, aE, cE, aF, cF, V, cG, cH, cI, aG, aH, cJ, c, aI, aJ int32
	var cK, Y, cL, E, aK, aL, cM, cN, cO, aM, i, cP, aN, cQ, aO, cR int32
	var cS, j, Z, aP, aQ, aR, cT, aS, cU, aT, cV, cW, A, aU, aV, aa int32
	var aW, aX, aY, cX, aZ, cY, a0, cZ, a1, c0, c1, a2, c2, ab, c3, F int32
	var a3, a4, c4, c5, c6, a5, k, c7, a6, c8, a7, c9, da, l, ac, a8 int32
	var a9, db, ba, dc, bb, dd, de, B, bc, bd, ad, be, bf, bg, ae, df int32
	var dg, s, dh, di, af, ag, bh, bi, bj, bk, bl, ah, G, bm, dj, dk int32
	var H, bn, bo, I, bp, bq, br, bs, bt, dl, ai, dm, J, bu, bv, dn int32
	var do, dp, bw, n, dq, bx, dr, by, ds, dt, o, aj, bz, bA, du, bB int32
	var dv, bC, dw, dx, C, bD, bE, ak, bF, bG, bH, al, dy, dz, t, dA int32
	var dB, am, an, bI, bJ, bK, bL, bM, ao, K, bN, dC, dD, L, bO, bP int32
	var N, bQ, bR, bS, ap, bT, dE, aq, dF, O, bU, bV, dG, dH, dI, bW int32
	var p, dJ, bX, dK, bY, dL, dM, q, ar, bZ, b0, dN, b1, dO, b2, dP int32
	var dQ, D, b3, b4, b5, b6, b7, b8, as, dR, dS, u, dT, dU, at, au int32
	var b9, ca, cb, cc, cd, av, P, ce, dV, dW, Q, cf, cg, R, ch, ci int32
	var cj, aw, ck, cl, cm, cn, co, ax, ay, az, aA, cp, r, v, w, cq int32
	var d, e, f, g, cr, cs, x, y, ct, cu, cv, S int32
	var dX int64
	_, _ = cC, cI
	aB = 0
	cw = m.G0
	b = cw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	cx = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	if l3 == aB {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 63450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 122975
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, V+122397, b)
	a = m.M
d:
	cv = m.G1
	Fn3107(m, cv+63422, 62, cv+1859)
	a = m.M
	S = 0
f:
	m.G0 = b + 64
	return S
k:
	aI = 0
	if c != 0 {
		goto P
	}
	r = 68
b:
	v = 0
	w = r
c:
	cq = 0
	d = cq
	e = cq
	f = v
	g = w
a:
	Fn3088(m, c)
	a = m.M
	Fn3088(m, e)
	a = m.M
	Fn3088(m, d)
	a = m.M
	Fn3088(m, f)
	a = m.M
	cr = m.G1
	Fn3107(m, cr+63422, g, cr+1859)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cs == 0 {
		S = aI
		goto f
	}
	x = cs
	y = aI
e:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		S = y
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		S = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	S = y
	goto f
Q:
	cJ = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	c = cJ
	goto k
R:
	if z == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
g:
	cD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[58])))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aF == 0 {
		goto Q
	}
	cF = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	c = cF
	goto k
i:
	if l2 != 1 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	h = U
	goto g
j:
	cy = m.G1
	cz = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, W, cy+63450)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cz < 0 {
		goto R
	}
	if l2 != 0 {
		h = z
		goto g
	}
	if z != 0 {
		h = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 63450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 122975
	cA = m.G10
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+122397, b+32)
	a = m.M
	goto d
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aC + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	goto j
P:
	aJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[59])))
	Y = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[60])))
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cK, Y, cL)
	a = m.M
	if E == 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		i = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aK + 1
	i = E
l:
	cP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[61])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aO == 0 {
		goto V
	}
	cR = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, i, aN)
	a = m.M
	j = cR
W:
	Z = 69
	if j != 0 {
		goto X
	}
	aP = 0
	d = aP
	e = i
	f = aP
	g = Z
	goto a
m:
	r = 69
	goto b
U:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto Y
	}
	cM = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, aL, cN)
	a = m.M
	if cO == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aM = Fn3110(m, Y)
	a = m.M
	if aM == 0 {
		goto m
	}
	i = aM
	goto l
V:
	cS = m.Env.PyObject_GetAttr(m, i, aN)
	a = m.M
	j = cS
	goto W
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto n
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	cT = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[62])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aT == 0 {
		goto Z
	}
	cV = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, j, aS)
	a = m.M
	A = cV
aa:
	if A == 0 {
		az = j
		aA = Z
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	aa = 0
	aW = Fn3214(m, c, A)
	a = m.M
	if aa <= aW {
		goto ab
	}
	d = 0
	e = A
	f = aa
	g = Z
	goto a
Z:
	cW = m.Env.PyObject_GetAttr(m, j, aS)
	a = m.M
	A = cW
	goto aa
p:
	v = 0
	w = 71
	goto c
h:
	cp = 0
	d = az
	e = cp
	f = cp
	g = aA
	goto a
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	if aW == 0 {
		goto ac
	}
	cX = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aZ {
		goto ad
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = aZ + 1
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	cZ = m.G5
	if 1073741823 < a0 {
		x = h
		y = cZ
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	c0 = m.G5
	if a1 != 0 {
		x = h
		y = c0
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c1 = m.G5
	x = h
	y = c1
	goto e
ac:
	a2 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[59])))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[60])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c2, ab, c3)
	a = m.M
	if F == 0 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		k = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a3 + 1
	k = F
r:
	c7 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[61])))
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a7 == 0 {
		goto af
	}
	c9 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, k, a6)
	a = m.M
	l = c9
ag:
	ac = 71
	if l != 0 {
		goto ah
	}
	d = 0
	e = k
	f = aa
	g = ac
	goto a
ae:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto ai
	}
	c4 = m.G11
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a4, c5)
	a = m.M
	if c6 == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	a5 = Fn3110(m, ab)
	a = m.M
	if a5 == 0 {
		goto p
	}
	k = a5
	goto r
af:
	da = m.Env.PyObject_GetAttr(m, k, a6)
	a = m.M
	l = da
	goto ag
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto s
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	db = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[63])))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bb == 0 {
		goto aj
	}
	dd = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l, ba)
	a = m.M
	B = dd
ak:
	if B == 0 {
		az = l
		aA = ac
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	ad = 0
	be = Fn3214(m, c, B)
	a = m.M
	if ad <= be {
		goto al
	}
	d = ad
	e = B
	f = 0
	g = ac
	goto a
aj:
	de = m.Env.PyObject_GetAttr(m, l, ba)
	a = m.M
	B = de
	goto ak
al:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto u
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	if be == 0 {
		goto am
	}
	ae = 72
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[64])))
	s = Fn3099(m, dg)
	a = m.M
	if s == 0 {
		r = ae
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	di = m.G43
	if dh == di {
		goto an
	}
	bl = b + 60
	ah = 0
	G = s
	bm = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	H = Fn3100(m, G, bl, bm)
	a = m.M
	Fn3088(m, ah)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		r = ae
		goto b
	}
	I = 0
	Fn3141(m, H, I, I, I)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		v = I
		w = ae
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	br = 72
	bs = 0
	if bq != 0 {
		d = bs
		e = bs
		f = I
		g = br
		goto a
	}
	ax = H
	ay = br
w:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	r = ay
	goto b
am:
	bt = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[59])))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[60])))
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dl, ai, dm)
	a = m.M
	if J == 0 {
		goto ap
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		n = J
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bu + 1
	n = J
x:
	dq = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[61])))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if by == 0 {
		goto aq
	}
	ds = m.T0[by].(func(*base.Module, int32, int32) int32)(m, n, bx)
	a = m.M
	o = ds
ar:
	aj = 73
	if o != 0 {
		goto as
	}
	d = ad
	e = n
	f = 0
	g = aj
	goto a
an:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
at:
	bi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bi + 1
au:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bl = b + 56
	ah = ag
	G = af
	bm = 2
	goto ao
z:
	v = 0
	w = 73
	goto c
ap:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto av
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, bv, do)
	a = m.M
	if dp == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bw = Fn3110(m, ai)
	a = m.M
	if bw == 0 {
		goto z
	}
	n = bw
	goto x
aq:
	dt = m.Env.PyObject_GetAttr(m, n, bx)
	a = m.M
	o = dt
	goto ar
as:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	du = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[66])))
	dv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bC == 0 {
		goto aw
	}
	dw = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, o, bB)
	a = m.M
	C = dw
ax:
	if C == 0 {
		v = o
		w = aj
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	ak = 0
	bF = Fn3214(m, c, C)
	a = m.M
	if ak <= bF {
		goto ay
	}
	d = 0
	e = C
	f = ak
	g = aj
	goto a
aw:
	dx = m.Env.PyObject_GetAttr(m, o, bB)
	a = m.M
	C = dx
	goto ax
ay:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto C
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if bF == 0 {
		goto az
	}
	al = 74
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[64])))
	t = Fn3099(m, dz)
	a = m.M
	if t == 0 {
		r = al
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = m.G43
	if dA == dB {
		goto aA
	}
	bM = b + 60
	ao = 0
	K = t
	bN = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	L = Fn3100(m, K, bM, bN)
	a = m.M
	Fn3088(m, ao)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto D
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if L == 0 {
		r = al
		goto b
	}
	N = 0
	Fn3141(m, L, N, N, N)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		v = N
		w = al
		goto c
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	bS = 74
	ap = 0
	if bR == ap {
		ax = L
		ay = bS
		goto w
	}
	d = ap
	e = ap
	f = N
	g = bS
	goto a
az:
	bT = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[59])))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[60])))
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aq, dF)
	a = m.M
	if O == 0 {
		goto aC
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		p = O
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bU + 1
	p = O
E:
	dJ = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[61])))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bY == 0 {
		goto aD
	}
	dL = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, p, bX)
	a = m.M
	q = dL
aE:
	ar = 75
	if q != 0 {
		goto aF
	}
	d = 0
	e = p
	f = ak
	g = ar
	goto a
aA:
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bI {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bI + 1
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bJ + 1
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	bM = b + 56
	ao = an
	K = am
	bN = 2
	goto aB
G:
	v = 0
	w = 75
	goto c
aC:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto aI
	}
	dG = m.G11
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bV, dH)
	a = m.M
	if dI == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bW = Fn3110(m, aq)
	a = m.M
	if bW == 0 {
		goto G
	}
	p = bW
	goto E
aD:
	dM = m.Env.PyObject_GetAttr(m, p, bX)
	a = m.M
	q = dM
	goto aE
aF:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto H
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	dN = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[68])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if b2 == 0 {
		goto aJ
	}
	dP = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, q, b1)
	a = m.M
	D = dP
aK:
	if D == 0 {
		az = q
		aA = ar
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	b5 = 0
	b6 = Fn3214(m, c, D)
	a = m.M
	if b5 <= b6 {
		goto aL
	}
	d = 0
	e = D
	f = b5
	g = ar
	goto a
aJ:
	dQ = m.Env.PyObject_GetAttr(m, q, b1)
	a = m.M
	D = dQ
	goto aK
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if b6 == 0 {
		goto aM
	}
	as = 76
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[69])))
	u = Fn3099(m, dS)
	a = m.M
	if u == 0 {
		r = as
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dU = m.G43
	if dT == dU {
		goto aN
	}
	cd = b + 60
	av = 0
	P = u
	ce = -2147483647
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dW
	Q = Fn3100(m, P, cd, ce)
	a = m.M
	Fn3088(m, av)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	if Q == 0 {
		r = as
		goto b
	}
	R = 0
	Fn3141(m, Q, R, R, R)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		v = R
		w = as
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	cj = 76
	aw = 0
	if ci == aw {
		ax = Q
		ay = cj
		goto w
	}
	d = aw
	e = aw
	f = R
	g = cj
	goto a
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto L
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	cm = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < cn {
		x = h
		y = cm
		goto e
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = cn + 1
	x = h
	y = co
	goto e
aN:
	at = *(*int32)(unsafe.Add(a, uint32(u)+8))
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b9 + 1
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ca + 1
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	cd = b + 56
	av = au
	P = at
	ce = 2
	goto aO
}
func Fn4311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aQ, cS, K, aR, ah, aS, ai, aT, cT, cU, aj, aU, ak, aV int32
	var L, cV, cW, cX, cY, cZ, aW, al, am, aX, c0, aY, aZ, an, r, s int32
	var c1, c2, c3, c4, a0, a1, ao, a2, i, c5, ap, p, c6, a3, aq, a4 int32
	var ar, a5, c7, N, e, f, a6, c8, as, c9, y, a7, a8, da, db, dc int32
	var a9, j, dd, de, z, A, ba, bb, at, au, bc, bd, n, q, O, P int32
	var be, df, bf, bg, bh, bi, h, bj, dg, dh, t, bk, av, bl, bm, bn int32
	var bo, bp, Q, bq, br, bs, bt, bu, bv, R, bw, bx, S, by, bz, o int32
	var aw, bA, u, bB, v, bC, k, c, bD, di, ax, dj, B, bE, bF, dk int32
	var dl, dm, bG, d, dn, do, dp, dq, bH, dr, bI, ay, bJ, az, aA, bK int32
	var bL, aB, bM, ds, C, bN, aC, aD, bO, dt, bP, aE, w, du, dv, dw int32
	var T, aF, bQ, aG, bR, dx, bS, aH, bT, dy, bU, D, aI, dz, U, bV int32
	var bW, dA, dB, V, bX, bY, bZ, b0, b1, b2, aJ, W, dC, aK, dD, E int32
	var b3, b4, dE, dF, dG, b5, l, dH, dI, aL, aM, b6, b7, b8, b9, ca int32
	var F, x, cb, G, cc, cd, ce, cf, aN, cg, ch, aO, ci, cj, aP, ck int32
	var cl, cm, X, cn, co, cp, cq, cr, cs, ct, H, cu, Y, cv, cw, cx int32
	var cy, cz, cA, Z, cB, cC, aa, cD, cE, ab, cF, cG, cH, g, ac, cI int32
	var cJ, ad, cK, cL, I, ae, dJ, dK, dL, af, cM, cN, ag, cO, cP, cQ int32
	var J int32
	var dM int64
	_, _, _ = cX, dB, dL
	cR = m.G0
	b = cR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aQ = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	dM = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dM
	if l3 == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto h
	}
	if K == 0 {
		goto I
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto J
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 30144
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, L+122397, b)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto l
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		goto l
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP
	if cP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cQ = m.G1
	Fn3995(m, cQ+93687, 539, cQ+2258)
	a = m.M
	J = 0
j:
	m.G0 = b + 96
	return J
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 30144
	dJ = m.G10
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ae+122397, b+32)
	a = m.M
	goto h
ad:
	I = r + 2
	goto c
ae:
	I = r + 3
	goto c
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	a2 = b + 60
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	ap = c5
af:
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	if p == 0 {
		goto ag
	}
	c6 = m.G5
	if p != c6 {
		goto ah
	}
ag:
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if a3 != 0 {
		ap = a3
		goto af
	}
	aq = 0
	N = aq
	e = aq
	f = aq
ai:
	a6 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
	as = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[74])))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c8, as, c9)
	a = m.M
	if y == 0 {
		goto aj
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		j = y
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	j = y
K:
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	de = m.G43
	if dd == de {
		goto ak
	}
	n = 0
	q = j
	O = a2
	P = -2147483648
m:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	df = Fn3987(m, q, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	if n == be {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if h == 0 {
		goto al
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, dh, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk < 1073741824 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
o:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	if t == bo {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	if Q == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = br
	if br != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		g = t
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		g = t
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		ct = t
		goto M
	}
	g = t
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto r
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto r
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		J = g
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cK {
		J = g
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cL
	if cL != 0 {
		J = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	J = g
	goto j
N:
	aW = (2 - l2) & 3
	if aW == 0 {
		an = l2
		goto ao
	}
	al = l2
	am = b + 72 + l2<<2
	aX = aW
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c0 == 0 {
		I = al
		goto c
	}
	aY = al + 1
	aZ = aX + -1
	if aZ != 0 {
		al = aY
		am = am + 4
		aX = aZ
		goto ap
	}
	an = aY
ao:
	if uint32(l2+1) < 3 {
		goto k
	}
	r = an
	s = b + 72 + an<<2
aq:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c1 == 0 {
		I = r
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if c2 != 0 {
		goto ar
	}
	I = r + 1
	goto c
aa:
	cY = m.G1
	cZ = Fn4207(m, l3, aR, b+56, b+72, l2, K, cY+94073)
	a = m.M
	if cZ < 0 {
		goto h
	}
	goto N
I:
	if l2 != 2 {
		goto ac
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	goto k
J:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	cT = m.G1
	cU = Fn4207(m, l3, aR, b+56, b+72, l2, K, cT+94073)
	a = m.M
	if cU < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto N
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto J
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c3 == 0 {
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if c4 == 0 {
		goto ae
	}
	a0 = r + 4
	if a0 != 2 {
		r = a0
		s = s + 16
		goto aq
	}
	goto k
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a4 + 1
aw:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
ax:
	c7 = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	N = p
	e = ar
	f = c7
	goto ai
d:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = N
	if Y == 0 {
		goto s
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto s
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto t
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Z == 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aa == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cD {
		goto w
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cE
	if cE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab == 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cF {
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG
	if cG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
x:
	cH = m.G1
	Fn3995(m, cH+93687, H, cH+2258)
	a = m.M
	g = 0
	goto b
M:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = ct
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	o = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o != 0 {
		goto ay
	}
	bA = 0
	k = bA
	c = bA
z:
	bD = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[73])))
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[76])))
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, di, ax, dj)
	a = m.M
	if B == 0 {
		goto az
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bE {
		d = B
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bE + 1
	d = B
O:
	if c == d {
		U = 1
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if -1 < do {
		goto B
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dp&64 == 0 {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dq)+84))
	if -1 < bH {
		goto P
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if dr&64 == 0 {
		goto P
	}
	bI = 1
	if c == d {
		C = bI
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if ay == 0 {
		goto aA
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if 1 <= bJ {
		goto aB
	}
	bN = 0
aC:
	U = bN
A:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	dA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if dA == k {
		goto R
	}
	dB = m.Env.PyException_SetTraceback(m, o, k)
	a = m.M
R:
	V = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = o
	if V == 0 {
		goto C
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto C
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	if c == 0 {
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto D
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	if U != 0 {
		goto aD
	}
	H = 541
	goto d
aj:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, a8, db)
	a = m.M
	if dc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn3998(m, as)
	a = m.M
	if a9 == 0 {
		goto a
	}
	j = a9
	goto K
ak:
	z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	A = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bb + 1
aG:
	at = 1
	au = b + 56
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		n = A
		q = z
		O = au
		P = at
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		n = A
		q = z
		O = au
		P = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = A
	q = z
	O = au
	P = at
	goto m
al:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if R == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
an:
	av = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = av
aI:
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto o
aH:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl
	goto aI
ay:
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bB + 1
aJ:
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	if v == 0 {
		k = 0
		c = u
		goto z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		k = v
		c = u
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bC + 1
	k = v
	c = u
	goto z
az:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aK
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bF, dl)
	a = m.M
	if dm == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bG = Fn3998(m, ax)
	a = m.M
	if bG != 0 {
		d = bG
		goto O
	}
aL:
	H = 542
	goto d
B:
	dz = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	U = dz
	goto A
P:
	if bH&67108864 == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aC {
		goto aM
	}
	aI = 0
S:
	U = aI
	goto A
e:
	bN = C
	goto aC
aA:
	aB = c
aN:
	if aB == 0 {
		goto aO
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bM != d {
		aB = bM
		goto aN
	}
	C = bI
	goto e
aB:
	az = ay + 16
	aA = bJ + -1
aP:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	bL = base.B2i32(bK == d)
	if bK == d {
		C = bL
		goto e
	}
	if aA != 0 {
		az = az + 4
		aA = aA + -1
		goto aP
	}
	C = bL
	goto e
aO:
	ds = m.G14
	C = base.B2i32(d == ds)
	goto e
aM:
	aD = d + 16
	bO = aC
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c == dt {
		goto aR
	}
	bP = bO + -1
	if bP != 0 {
		aD = aD + 4
		bO = bP
		goto aQ
	}
	aE = 0
aS:
	w = *(*int32)(unsafe.Add(a, uint32(d+16+aE<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if -1 < dv {
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if dw&64 == 0 {
		goto f
	}
	T = 1
	if c == w {
		D = T
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if aF == 0 {
		goto aT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bQ < 1 {
		goto f
	}
	aG = aF + 16
	bR = bQ
aU:
	dx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dx == w {
		D = T
		goto g
	}
	bS = bR + -1
	if bS == 0 {
		goto f
	}
	aG = aG + 4
	bR = bS
	goto aU
aR:
	aI = 1
	goto S
g:
	aI = D
	goto S
aV:
	D = 0
	goto g
f:
	bU = aE + 1
	if bU != aC {
		aE = bU
		goto aS
	}
	goto aV
aT:
	aH = c
aW:
	if aH == 0 {
		goto aX
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	if bT != w {
		aH = bT
		goto aW
	}
	D = T
	goto g
aX:
	dy = m.G14
	if w == dy {
		D = T
		goto g
	}
	goto f
aD:
	W = m.G1
	Fn3995(m, W+93687, 541, W+2258)
	a = m.M
	Fn4208(m, i, b+88, b+84, b+92)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[73])))
	aK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[77])))
	dD = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dC, aK, dD)
	a = m.M
	if E == 0 {
		goto aY
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		l = E
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b3 + 1
	l = E
T:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dI = m.G43
	if dH == dI {
		goto aZ
	}
	ca = -2147483647
	F = l
	x = 0
	cb = a2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	G = Fn3987(m, F, cb, ca)
	a = m.M
	if x == 0 {
		goto F
	}
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	ce = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if G != 0 {
		goto a1
	}
	H = 543
	goto d
aY:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto V
	}
	dE = m.G11
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_GivenExceptionMatches(m, b4, dF)
	a = m.M
	if dG != 0 {
		goto a2
	}
	H = 543
	goto d
V:
	b5 = Fn3998(m, aK)
	a = m.M
	if b5 != 0 {
		l = b5
		goto T
	}
	H = 543
	goto d
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b6 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
a3:
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b7 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 + 1
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	ca = 2
	F = aL
	x = aM
	cb = b + 56
	goto a0
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ci = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	X = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = N
	if X == 0 {
		goto G
	}
	cn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cn {
		goto G
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = co
	if co != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if e == 0 {
		goto H
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto H
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if f == 0 {
		g = G
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		g = G
		goto b
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		g = G
		goto b
	}
	ct = G
	goto M
}
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, cA, b, g, P, Q, au, R, av, S, aw, T, ax, U, ay, V int32
	var az, W, aA, X, aB, cB, cC, cD, cE, Y, aC, aD, cF, q, aE, Z int32
	var aF, cG, aG, cH, aH, aa, aI, cI, aJ, cJ, aK, ab, aL, cK, aM, cL int32
	var aN, ac, aO, cM, aP, cN, aQ, ad, aR, cO, aS, cP, aT, ae, aU, cQ int32
	var aV, cR, aW, af, cS, r, cT, cU, cV, s, aX, aY, ag, aZ, ah, a0 int32
	var ai, a1, aj, a2, ak, a3, al, a4, t, a5, a6, am, a7, cW, a8, cX int32
	var an, a9, ba, cY, u, bb, ao, bc, cZ, bd, c0, be, ap, bf, c1, bg int32
	var c2, bh, aq, bi, c3, bj, c4, bk, ar, bl, c5, bm, c6, bn, as, bo int32
	var c7, bp, c8, bq, at, br, c9, bs, da, bt, h, i, j, k, l, n int32
	var o, db, bu, bv, c, dc, bw, dd, e, de, bx, by, bz, df, dg, dh int32
	var v, bA, bB, w, bC, bD, x, bE, bF, y, bG, bH, z, bI, bJ, A int32
	var bK, bL, B, bM, bN, C, bO, bP, bQ, di, bR, bS, dj, bT, dk, bU int32
	var dl, dm, bV, dn, bW, do, bX, dp, dq, bY, dr, bZ, ds, b0, dt, du int32
	var b1, dv, b2, dw, b3, dx, dy, b4, dz, b5, dA, b6, dB, dC, b7, dD int32
	var b8, dE, b9, dF, dG, ca, dH, cb, dI, cc, dJ, dK, cd, ce, cf, cg int32
	var d, ch, f, D, ci, cj, E, ck, cl, F, cm, cn, G, co, cp, H int32
	var cq, cr, I, cs, ct, J, cu, cv, K, cw, cx, L, cy, cz, p int32
	var N, dL, dM, dN, dO, dP int64
	_, _, _ = cV, de, dh
	O = 0
	cA = m.G0
	b = cA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	g = m.G1
	dL = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	if l3 == O {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto e
	}
	if P == 0 {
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
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 102489
	de = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto P
	}
	bx = e + 6181
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	if l2 < 1 {
		goto R
	}
	by = 8
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	if l2 < 1 {
		goto T
	}
	bz = e + 30144
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bz
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, e+122397, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if C == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	bQ = m.G1
	Fn4407(m, bQ+102088, 75, bQ+2539)
	a = m.M
	p = 0
c:
	m.G0 = b + 160
	return p
E:
	bS = 0
	if bS <= bR {
		goto V
	}
	d = 87
a:
	ch = m.G1
	Fn4407(m, ch+102088, d, ch+2539)
	a = m.M
	f = bS
F:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cj
	if cj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto o
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F == 0 {
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto p
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if G == 0 {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H == 0 {
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto r
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cs {
		goto s
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ct
	if ct != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if J == 0 {
		goto t
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cu {
		goto t
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cv
	if cv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if K == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if L == 0 {
		p = f
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cy {
		p = f
		goto c
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cz
	if cz != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	p = f
	goto c
W:
	di = m.Env.PyObject_SetAttr(m, c, bu, bv)
	a = m.M
	bR = di
	goto E
d:
	db = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[85])))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bw == 0 {
		goto W
	}
	dd = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, bv)
	a = m.M
	bR = dd
	goto E
v:
	switch l2 + -1 {
	case 0:
		a6 = O
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	case 6:
		goto M
	case 7:
		goto X
	default:
		goto O
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
w:
	cB = m.G1
	cC = Fn4667(m, l3, l1+l2<<2, b+64, b+112, l2, P, cB+102489)
	a = m.M
	if cC < 0 {
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cD != 0 {
		goto Y
	}
	cE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[83])))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD != 0 {
		Z = aD
		goto aa
	}
	cF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[84])))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	Z = q
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF != 0 {
		aa = aF
		goto ac
	}
	cG = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < aG {
		goto ad
	}
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(cH))) = aG + 1
ad:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	aa = aH
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aI != 0 {
		ab = aI
		goto ae
	}
	cI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aJ {
		goto af
	}
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aJ + 1
af:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	ab = aK
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aL != 0 {
		ac = aL
		goto ag
	}
	cK = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aM {
		goto ah
	}
	cL = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL))) = aM + 1
ah:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	ac = aN
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO != 0 {
		ad = aO
		goto ai
	}
	cM = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < aP {
		goto aj
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = aP + 1
aj:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	ad = aQ
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aR != 0 {
		ae = aR
		goto ak
	}
	cO = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aS {
		goto al
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aS + 1
al:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	ae = aT
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aU != 0 {
		af = aU
		goto am
	}
	cQ = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < aV {
		goto an
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = aV + 1
an:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	af = aW
am:
	if l2 != 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		l = ad
		n = ae
		o = af
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cS != 0 {
		h = Z
		i = aa
		j = ab
		k = ac
		l = ad
		n = ae
		o = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	cT = m.G10
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, r+122397, b+32)
	a = m.M
	goto e
x:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aB {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aB + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto w
y:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto x
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto y
A:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto z
B:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto A
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	goto B
D:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto C
N:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto D
G:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a7 {
		a8 = a6
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a8 = cW
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	if a8 != 0 {
		goto ax
	}
	cX = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[83])))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
ax:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba != 0 {
		ao = ba
		goto az
	}
	cY = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[84])))
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bb + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	ao = u
az:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bc != 0 {
		ap = bc
		goto aB
	}
	cZ = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bd {
		goto aC
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = bd + 1
aC:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	ap = be
aB:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf != 0 {
		aq = bf
		goto aD
	}
	c1 = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bg {
		goto aE
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bg + 1
aE:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	aq = bh
aD:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bi != 0 {
		ar = bi
		goto aF
	}
	c3 = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bj {
		goto aG
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bj + 1
aG:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bk
	ar = bk
aF:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl != 0 {
		as = bl
		goto aH
	}
	c5 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bm {
		goto aI
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bm + 1
aI:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bn
	as = bn
aH:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo != 0 {
		at = bo
		goto aJ
	}
	c7 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bp {
		goto aK
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = bp + 1
aK:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	at = bq
aJ:
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if br != 0 {
		h = ao
		i = ap
		j = aq
		k = ar
		l = as
		n = at
		o = br
		goto d
	}
	c9 = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < bs {
		goto aL
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = bs + 1
aL:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	h = ao
	i = ap
	j = aq
	k = ar
	l = as
	n = at
	o = bt
	goto d
H:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a5 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a5 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	a6 = t
	goto G
I:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	goto H
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	goto I
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a2 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	goto J
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a1 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	goto K
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	goto L
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	goto M
P:
	bx = e + 7131
	goto Q
R:
	by = 1
	goto S
T:
	bz = e + 122975
	goto U
V:
	dj = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bU == 0 {
		goto aT
	}
	dl = m.T0[bU].(func(*base.Module, int32, int32, int32) int32)(m, c, bT, h)
	a = m.M
	bV = dl
aU:
	if 0 <= bV {
		goto aV
	}
	d = 88
	goto a
aT:
	dm = m.Env.PyObject_SetAttr(m, c, bT, h)
	a = m.M
	bV = dm
	goto aU
aV:
	dn = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[87])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bX == 0 {
		goto aW
	}
	dp = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, i)
	a = m.M
	bY = dp
aX:
	if 0 <= bY {
		goto aY
	}
	d = 89
	goto a
aW:
	dq = m.Env.PyObject_SetAttr(m, c, bW, i)
	a = m.M
	bY = dq
	goto aX
aY:
	dr = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[88])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if b0 == 0 {
		goto aZ
	}
	dt = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, c, bZ, j)
	a = m.M
	b1 = dt
a0:
	if 0 <= b1 {
		goto a1
	}
	d = 90
	goto a
aZ:
	du = m.Env.PyObject_SetAttr(m, c, bZ, j)
	a = m.M
	b1 = du
	goto a0
a1:
	dv = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[89])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dw)+76))
	if b3 == 0 {
		goto a2
	}
	dx = m.T0[b3].(func(*base.Module, int32, int32, int32) int32)(m, c, b2, k)
	a = m.M
	b4 = dx
a3:
	if 0 <= b4 {
		goto a4
	}
	d = 91
	goto a
a2:
	dy = m.Env.PyObject_SetAttr(m, c, b2, k)
	a = m.M
	b4 = dy
	goto a3
a4:
	dz = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[90])))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	if b6 == 0 {
		goto a5
	}
	dB = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, c, b5, l)
	a = m.M
	b7 = dB
a6:
	if 0 <= b7 {
		goto a7
	}
	d = 92
	goto a
a5:
	dC = m.Env.PyObject_SetAttr(m, c, b5, l)
	a = m.M
	b7 = dC
	goto a6
a7:
	dD = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[91])))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if b9 == 0 {
		goto a8
	}
	dF = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, c, b8, n)
	a = m.M
	ca = dF
a9:
	if 0 <= ca {
		goto ba
	}
	d = 93
	goto a
a8:
	dG = m.Env.PyObject_SetAttr(m, c, b8, n)
	a = m.M
	ca = dG
	goto a9
ba:
	dH = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[92])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dI)+76))
	if cc == 0 {
		goto bb
	}
	dJ = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, c, cb, o)
	a = m.M
	cd = dJ
bc:
	if 0 <= cd {
		goto bd
	}
	d = 94
	goto a
bb:
	dK = m.Env.PyObject_SetAttr(m, c, cb, o)
	a = m.M
	cd = dK
	goto bc
bd:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		f = ce
		goto F
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	f = cg
	goto F
}
func Fn7130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, cv, b, c, cw, cx, aJ, cy, cz, cA, aK, aL, cB, ae, cC, C int32
	var aM, aN, cD, cE, cF, af, aO, aP, aQ, aR, aS, aT, aU, aV, aW, cG int32
	var cH, aX, cI, aY, aZ, i, cJ, cK, S, T, a0, a1, a2, a3, D, u int32
	var a4, a5, cL, ag, a6, a7, a8, a9, ah, ba, cM, ai, cN, E, bb, bc int32
	var cO, cP, cQ, aj, j, cR, cS, U, V, bd, be, bf, bg, F, v, bh int32
	var bi, cT, ak, bj, bk, bl, bm, bn, al, am, an, ao, W, X, w, x int32
	var y, cU, ap, q, cV, bo, aq, bp, ar, bq, cW, r, s, t, br, cX int32
	var as, cY, G, bs, bt, cZ, c0, c1, bu, H, bv, c2, z, bw, bx, by int32
	var bz, bA, bB, c3, Y, bC, bD, c4, bE, at, c5, c6, I, bF, c7, A int32
	var bG, bH, bI, bJ, bK, bL, c8, Z, bM, bN, c9, J, da, db, dc, dd int32
	var bO, bP, au, bQ, de, bR, df, av, aw, ax, k, d, e, f, dg, B int32
	var dh, di, dj, bS, dk, dl, ay, dm, dn, l, do, dp, az, aA, bT, bU int32
	var bV, bW, K, bX, aB, bY, L, bZ, b0, b1, b2, b3, aC, aD, b4, b5 int32
	var dq, dr, ds, N, O, P, Q, g, aa, b6, b7, ab, b8, b9, ac, ca int32
	var cb, dt, cc, n, o, R, p, cd, ce, du, cf, cg, aE, ch, ci, aF int32
	var cj, ck, aG, cl, cm, cn, ad, co, cp, cq, cr, cs, ct, cu, dv, aH int32
	var aI int64
	h = 0
	cv = m.G0
	b = cv - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cw {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	default:
		aH = h
	}
t:
	m.G0 = b + 32
	return aH
f:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = dv
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto f
d:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		goto S
	}
	du = m.G5
	*(*int32)(unsafe.Add(a, uint32(du))) = ce + 1
S:
	if n == 0 {
		goto g
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ch {
		goto u
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci
	if ci != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cl {
		goto w
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cm
	if cm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
w:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = R
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	if ad == co {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cr {
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cs
	if cs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if p == 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dt == 0 {
		goto c
	}
	Fn7095(m, 1)
	a = m.M
	cc = m.G1
	Fn6832(m, cc+22784, g, cc+1435)
	a = m.M
	goto c
e:
	Fn7099(m, l1, O, P, Q)
	a = m.M
	g = N
	goto a
b:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6787(m, dg)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	Fn6787(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	Fn6787(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	dh = m.G63
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = Fn7093(m, l1, di)
	a = m.M
	if dj == B {
		N = k
		O = d
		P = e
		Q = f
		goto e
	}
	bS = m.G1
	Fn6832(m, bS+22768, k, bS+1435)
	a = m.M
	Fn7094(m, l1, b+24, b+20, b+16)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dk == 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = dl
	o = d
	R = e
	p = f
	goto d
m:
	k = 261
	d = av
	e = aw
	f = ax
	goto b
n:
	W = l2
	X = al
	w = am
	x = an
	y = ao
o:
	switch X {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
	Fn6787(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	Fn6787(m, w)
	a = m.M
	Fn6787(m, x)
	a = m.M
	Fn6787(m, y)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	da = m.G31
	if J == da {
		goto x
	}
	db = m.G30
	if J == db {
		goto x
	}
	dc = m.G5
	if J != dc {
		goto W
	}
x:
	dd = m.G31
	bP = base.B2i32(J == dd)
X:
	if bP == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bQ {
		bR = au
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bQ + 1
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bR = de
Z:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	df = Fn7113(m, bR)
	a = m.M
	aH = df
	goto t
y:
	al = 0
	am = h
	an = h
	ao = h
	goto n
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cK = m.G43
	if cJ == cK {
		goto aa
	}
	D = i
	u = 0
	a4 = b + 12
	a5 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	ag = Fn6824(m, D, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ag
	if u == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if ag != 0 {
		goto ac
	}
	g = 255
	goto a
R:
	if l2 != 0 {
		goto y
	}
	g = 271
	goto a
Q:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aI
	aX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aI
	aY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cI
	if l2 != 0 {
		n = 0
		o = aX
		R = aZ
		p = aY
		goto d
	}
	N = 265
	O = aX
	P = aZ
	Q = aY
	goto e
P:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	if l2 != 0 {
		goto ad
	}
	k = 262
	d = aU
	e = aT
	f = aV
	goto b
O:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	if l2 == aR {
		av = aP
		aw = aO
		ax = aQ
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aS {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aS + 1
ae:
	al = 1
	am = aP
	an = aO
	ao = aQ
	goto n
N:
	cx = m.G5
	if l2 == cx {
		goto af
	}
	aJ = 251
	if l2 == 0 {
		g = aJ
		goto a
	}
	cy = m.G1
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+34095)
	a = m.M
	g = aJ
	goto a
af:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[93])))
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[94])))
	cC = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cB, ae, cC)
	a = m.M
	if C == aK {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	i = C
	goto z
ag:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto B
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 255
	goto a
B:
	af = Fn6835(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	if af != 0 {
		i = af
		goto z
	}
	g = 255
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW + 1
aj:
	al = 2
	am = aU
	an = aT
	ao = aV
	goto n
aa:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	D = T
	u = S
	a4 = b + 8
	a5 = 2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ba = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[93])))
	ai = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[94])))
	cN = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ai, cN)
	a = m.M
	if E == ah {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bb + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	j = E
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cS = m.G43
	if cR == cS {
		goto ap
	}
	F = j
	v = 0
	bh = b + 12
	bi = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	cT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	ak = Fn6824(m, F, bh, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	if v == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ak != 0 {
		goto ar
	}
	g = 256
	goto a
am:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto E
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bc, cP)
	a = m.M
	if cQ != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	g = 256
	goto a
E:
	aj = Fn6835(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	if aj != 0 {
		j = aj
		goto ao
	}
	g = 256
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ap:
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bd {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bd + 1
at:
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < be {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = be + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	F = V
	v = U
	bh = b + 8
	bi = 2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bn
	goto y
av:
	W = c8
	X = 2
	goto o
aw:
	W = c3
	X = 1
	w = r
	x = s
	y = t
	goto o
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	Fn6787(m, c4)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bE
	at = 262
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[95])))
	I = Fn6822(m, c6)
	a = m.M
	if I == bE {
		k = at
		d = w
		e = x
		f = y
		goto b
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bF
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7
	A = Fn6824(m, I, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bI
	if A == bI {
		k = at
		d = w
		e = x
		f = y
		goto b
	}
	bJ = Fn7091(m, l0, A, b+28)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if bJ == 1 {
		goto ax
	}
	if bJ != 0 {
		k = at
		d = w
		e = x
		f = y
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto av
U:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ap = cU
ay:
	q = *(*int32)(unsafe.Add(a, uint32(ap)))
	if q == 0 {
		goto az
	}
	cV = m.G5
	if q != cV {
		goto aA
	}
az:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bo != 0 {
		ap = bo
		goto ay
	}
	aq = 0
	r = aq
	s = aq
	t = aq
aB:
	br = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[93])))
	as = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[95])))
	cY = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cX, as, cY)
	a = m.M
	if G == 0 {
		goto aC
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = G
aE:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c2
	z = Fn6824(m, H, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	by = 261
	if z == 0 {
		k = by
		d = r
		e = s
		f = t
		goto b
	}
	bz = Fn7091(m, l0, z, b+28)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bA {
		goto J
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bB
	if bB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if bz == 1 {
		goto aF
	}
	if bz != 0 {
		k = by
		d = r
		e = s
		f = t
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aw
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
aG:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bq + 1
aH:
	cW = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = ar
	s = q
	t = cW
	goto aB
aC:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aI
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, bt, c0)
	a = m.M
	if c1 == 0 {
		av = r
		aw = s
		ax = t
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bu = Fn6835(m, as)
	a = m.M
	if bu == 0 {
		av = r
		aw = s
		ax = t
		goto m
	}
	H = bu
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
Y:
	X = 0
	goto o
aJ:
	g = 269
	goto a
W:
	bO = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if bO < 0 {
		goto aJ
	}
	bP = bO
	goto X
T:
	ay = 265
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[96])))
	l = Fn6822(m, dn)
	a = m.M
	if l == 0 {
		N = ay
		O = d
		P = e
		Q = f
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dp = m.G43
	if do == dp {
		goto aK
	}
	K = l
	bX = b + 12
	aB = 0
	bY = -2147483648
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	L = Fn6824(m, K, bX, bY)
	a = m.M
	Fn6787(m, aB)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	if L == 0 {
		N = ay
		O = d
		P = e
		Q = f
		goto e
	}
	b1 = Fn7091(m, l0, L, b+28)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if b1 == 1 {
		goto aM
	}
	if b1 != 0 {
		N = ay
		O = d
		P = e
		Q = f
		goto e
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b4 {
		n = aC
		o = d
		R = e
		p = f
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = b5
	if b5 != 0 {
		n = aC
		o = d
		R = e
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	n = aC
	o = d
	R = e
	p = f
	goto d
aK:
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bT + 1
aN:
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bU + 1
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	K = az
	bX = b + 8
	aB = aA
	bY = 1
	goto aL
aM:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, cK, c, b, cL, cM, aO, cN, cO, cP, aP, aQ, cQ, ar, cR, S int32
	var aR, aS, cS, cT, cU, aT, v, H, T, aU, U, cV, aV, cW, cX, cY int32
	var cZ, c0, aW, A, B, C, aX, V, c1, aY, c2, c3, c4, c5, c6, aZ int32
	var as, a0, a1, a2, a3, w, c7, c8, at, au, a4, a5, a6, a7, W, I int32
	var a8, a9, c9, n, ba, bb, bc, bd, da, av, db, be, bf, bg, bh, bi int32
	var bj, aw, dc, ax, ag, bk, g, E, J, X, bl, bm, bn, dd, ah, bo int32
	var bp, ai, x, aj, bq, br, bs, F, bt, Y, de, bu, df, dg, dh, di int32
	var dj, bv, dk, ay, dl, Z, bw, bx, dm, dn, do, by, y, dp, dq, az int32
	var aA, bz, bA, bB, bC, bD, aa, bE, K, dr, h, bF, bG, bH, bI, bJ int32
	var ds, ak, dt, bK, bL, bM, bN, bO, bP, du, aB, al, bQ, am, bR, q int32
	var bS, o, p, bT, aC, ab, bU, bV, bW, dv, an, bX, bY, dw, dx, dy int32
	var bZ, ac, dz, b0, dA, dB, dC, dD, dE, G, ao, L, b1, b2, dF, dG int32
	var N, b3, dH, ad, b4, b5, b6, b7, b8, dI, O, aD, ap, b9, ca, dJ int32
	var cb, cc, cd, ce, dK, dL, cf, cg, ch, aq, i, j, k, ci, cj, P int32
	var ck, cl, dM, aE, dN, dO, D, dP, dQ, aF, aG, cm, cn, co, cp, cq int32
	var ae, aH, cr, af, cs, ct, cu, cv, cw, aI, cx, cy, cz, cA, dR, aJ int32
	var aK, aL, aM, aN, dS, dT, dU, dV, dW, r, s, t, z, u, cB, cC int32
	var cD, cE, d, e, f, cF, cG, cH, cI, l, dX, cJ, dY, Q int32
	_ = dW
	R = 0
	cK = m.G0
	c = cK - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cL {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto Z
	default:
		Q = R
	}
e:
	m.G0 = c + 16
	return Q
f:
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = dY
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6845(m, l0)
	a = m.M
	goto f
b:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dX == 0 {
		goto i
	}
	Fn7095(m, 1)
	a = m.M
	cJ = m.G1
	Fn6832(m, cJ+44734, l, cJ+1435)
	a = m.M
	goto i
a:
	if e == 0 {
		goto l
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		goto l
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		l = d
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cH {
		l = d
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI != 0 {
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto b
d:
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto x
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if u == 0 {
		d = r
		e = s
		f = t
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cD {
		d = r
		e = s
		f = t
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		d = r
		e = s
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = r
	e = s
	f = t
	goto a
m:
	dS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	dT = m.G1
	dU = m.G10
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+30007, c)
	a = m.M
	r = aJ
	s = aK
	t = 0
	z = aL
	u = aM
	goto d
y:
	aJ = 552
	aK = 0
	aL = n
	aM = bg
	aN = av
	goto m
aa:
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	goto f
g:
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < cA {
		goto i
	}
	dR = m.G5
	*(*int32)(unsafe.Add(a, uint32(dR))) = cA + 1
	goto i
j:
	m.Env.PyErr_Clear(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dM != 0 {
		goto g
	}
	aE = 558
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96])))
	D = Fn6822(m, dO)
	a = m.M
	if D == 0 {
		l = aE
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dQ = m.G43
	if dP == dQ {
		goto ab
	}
	cq = c + 8
	ae = D
	aH = 0
	cr = -2147483648
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	af = Fn6824(m, ae, cq, cr)
	a = m.M
	Fn6787(m, aH)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	if af == 0 {
		l = aE
		goto b
	}
	cu = Fn7091(m, l0, af, c+12)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
B:
	if cu == 1 {
		goto aa
	}
	if cu != 0 {
		l = aE
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cx {
		goto g
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cy
	if cy != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto g
C:
	cj = 0
	r = 553
	s = x
	t = cj
	z = F
	u = cj
	goto d
c:
	ci = 553
	if j != 0 {
		goto ad
	}
	d = ci
	e = i
	f = k
	goto a
D:
	d = 555
	e = G
	f = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	dJ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[97])))
	if cb == 0 {
		goto ae
	}
	cc = m.G1
	cd = cb + -1
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[97]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(cc+937076+cd<<2+2488)))
	m.Env.X_Py_NewReference(m, ce)
	a = m.M
	aq = ce
af:
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = O
	m.Env.PyObject_GC_Track(m, aq)
	a = m.M
	Q = aq
	goto e
k:
	m.Env.PyErr_Clear(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn6787(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = m.Env.PySequence_Tuple(m, dG)
	a = m.M
	if N == 0 {
		goto D
	}
	b3 = 0
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = Fn6872(m, dH, N, b3)
	a = m.M
	if ad != 0 {
		goto ag
	}
	r = 555
	s = G
	t = 0
	z = N
	u = b3
	goto d
F:
	bT = bR
	aC = bS
G:
	switch aC {
	case 0:
		goto ah
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	Fn6787(m, dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dy = Fn7126(m, o, dx)
	a = m.M
	if dy == 0 {
		goto ai
	}
	i = q
	j = o
	k = p
	goto c
aj:
	bv = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[93])))
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[94])))
	dl = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dk, ay, dl)
	a = m.M
	if Z == 0 {
		goto ak
	}
	bw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bw {
		y = Z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw + 1
	y = Z
H:
	dp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dq = m.G43
	if dp == dq {
		goto al
	}
	bD = -2147483647
	aa = y
	bE = c + 8
	K = 0
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dr
	h = Fn6824(m, aa, bE, bD)
	a = m.M
	if K == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	bJ = 0
	if h != 0 {
		goto an
	}
	r = 553
	s = x
	t = bJ
	z = F
	u = 0
	goto d
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		d = J
		e = g
		f = E
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if Y == 0 {
		d = J
		e = g
		f = E
		goto a
	}
	de = m.G63
	bu = *(*int32)(unsafe.Add(a, uint32(de)))
	if Y == bu {
		P = g
		goto j
	}
	df = m.G22
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.G29
	if Y == dg {
		d = J
		e = g
		f = E
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if Y == di {
		d = J
		e = g
		f = E
		goto a
	}
	dj = Fn6869(m, Y, bu)
	a = m.M
	if dj != 0 {
		P = g
		goto j
	}
	d = J
	e = g
	f = E
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	if aj == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = br
	if br != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	bs = 0
	F = m.Env.PyList_New(m, bs)
	a = m.M
	if F != 0 {
		goto aj
	}
	d = 553
	e = x
	f = bs
	goto a
h:
	E = 0
	J = 552
	X = Fn7112(m, g)
	a = m.M
	if X == E {
		d = J
		e = g
		f = E
		goto a
	}
	bl = Fn7091(m, l0, X, c+12)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto J
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	if bl == 1 {
		goto ap
	}
	if bl != 0 {
		goto ao
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ai = dd
	x = g
	goto q
s:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c8 = m.G43
	if c7 == c8 {
		goto aq
	}
	W = w
	I = 0
	a8 = -2147483647
	a9 = c + 8
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c9
	n = Fn6824(m, W, a9, a8)
	a = m.M
	if I == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bc {
		goto K
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bd
	if bd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	if n != 0 {
		goto as
	}
	l = 552
	goto b
Z:
	if l2 != 0 {
		goto g
	}
	l = 558
	goto b
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	if l2 != 0 {
		g = a2
		goto h
	}
	d = 555
	e = a2
	f = a3
	goto a
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	if l2 != 0 {
		goto at
	}
	d = 555
	e = as
	f = a0
	goto a
W:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if l2 != 0 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == 0 {
		i = A
		j = B
		k = C
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if V == 0 {
		i = A
		j = B
		k = C
		goto c
	}
	c1 = m.G63
	aY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if V == aY {
		G = A
		ao = B
		L = C
		goto k
	}
	c2 = m.G22
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.G29
	if V == c3 {
		i = A
		j = B
		k = C
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if V == c5 {
		i = A
		j = B
		k = C
		goto c
	}
	c6 = Fn6869(m, V, aY)
	a = m.M
	if c6 == 0 {
		i = A
		j = B
		k = C
		goto c
	}
	G = A
	ao = B
	L = C
	goto k
V:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	if l2 != 0 {
		goto av
	}
	T = 552
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == 0 {
		d = T
		e = v
		f = H
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if U == 0 {
		d = T
		e = v
		f = H
		goto a
	}
	cV = m.G63
	aV = *(*int32)(unsafe.Add(a, uint32(cV)))
	if U == aV {
		P = v
		goto j
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.G29
	if U == cX {
		d = T
		e = v
		f = H
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if U == cZ {
		d = T
		e = v
		f = H
		goto a
	}
	c0 = Fn6869(m, U, aV)
	a = m.M
	if c0 == 0 {
		d = T
		e = v
		f = H
		goto a
	}
	P = v
	goto j
U:
	cM = m.G5
	if l2 == cM {
		goto aw
	}
	aO = 543
	if l2 == 0 {
		l = aO
		goto b
	}
	cN = m.G1
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+34095)
	a = m.M
	l = aO
	goto b
aw:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	aQ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[93])))
	ar = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[94])))
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ar, cR)
	a = m.M
	if S == aP {
		goto ax
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aR {
		w = S
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aR + 1
	w = S
	goto s
ax:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto L
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aS, cT)
	a = m.M
	if cU != 0 {
		goto ay
	}
	l = 552
	goto b
L:
	aT = Fn6835(m, ar)
	a = m.M
	if aT != 0 {
		w = aT
		goto s
	}
	l = 552
	goto b
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
av:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aW {
		ai = l2
		x = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW + 1
	ai = l2
	x = v
	goto q
au:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aZ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aZ + 1
az:
	bR = l2
	q = A
	bS = 1
	o = B
	p = C
	goto F
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a1 {
		O = l2
		aD = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1 + 1
	O = l2
	aD = as
	goto n
aq:
	at = *(*int32)(unsafe.Add(a, uint32(w)+8))
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a4 + 1
aA:
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a5 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a5 + 1
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto M
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	W = at
	I = au
	a8 = 2
	a9 = c + 4
	goto ar
as:
	da = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[98])))
	if av != db {
		goto aC
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if be <= 1073741823 {
		goto aD
	}
	g = n
	goto h
N:
	if 1073741823 < ax {
		g = ag
		goto h
	}
	bk = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		g = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = ag
	goto h
aC:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if bh == bg {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi == 0 {
		goto y
	}
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bj != 0 {
		goto aE
	}
	aw = 0
	r = 552
	s = aw
	t = aw
	z = n
	u = aw
	goto d
aD:
	bf = be + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	ax = bf
	ag = n
	goto N
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = dc
	ag = bj
	goto N
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ah == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
ak:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aF
	}
	dm = m.G11
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_GivenExceptionMatches(m, bx, dn)
	a = m.M
	if do == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	by = Fn6835(m, ay)
	a = m.M
	if by == 0 {
		goto C
	}
	y = by
	goto H
al:
	az = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bz + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bA {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bA + 1
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	bD = 2
	aa = az
	bE = c + 4
	K = aA
	goto am
an:
	ds = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[98])))
	if ak != dt {
		goto aI
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if bK <= 1073741823 {
		goto aJ
	}
	am = h
v:
	bR = ai
	q = x
	bS = 0
	o = F
	p = am
	goto F
P:
	if 1073741823 < aB {
		am = al
		goto v
	}
	bQ = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bQ
	if bQ != 0 {
		am = al
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	am = al
	goto v
aI:
	bM = 553
	bN = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if bN == 0 {
		aJ = bM
		aK = x
		aL = F
		aM = h
		aN = ak
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if bO == 0 {
		aJ = bM
		aK = x
		aL = F
		aM = h
		aN = ak
		goto m
	}
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if bP != 0 {
		goto aK
	}
	r = 553
	s = x
	t = bJ
	z = F
	u = h
	goto d
aJ:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	aB = bL
	al = h
	goto P
aK:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = du
	al = bP
	goto P
aL:
	bT = dv
	aC = 1
	goto G
ai:
	aC = 0
	goto G
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bZ == 0 {
		i = q
		j = o
		k = p
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if ac == 0 {
		i = q
		j = o
		k = p
		goto c
	}
	dz = m.G63
	b0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ac == b0 {
		G = q
		ao = o
		L = p
		goto k
	}
	dA = m.G22
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.G29
	if ac == dB {
		i = q
		j = o
		k = p
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if ac == dD {
		i = q
		j = o
		k = p
		goto c
	}
	dE = Fn6869(m, ac, b0)
	a = m.M
	if dE == 0 {
		i = q
		j = o
		k = p
		goto c
	}
	G = q
	ao = o
	L = p
	goto k
ah:
	ab = Fn7112(m, p)
	a = m.M
	if ab == 0 {
		i = q
		j = o
		k = p
		goto c
	}
	bU = Fn7091(m, l0, ab, c+12)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if bU == 1 {
		goto aN
	}
	if bU != 0 {
		goto aM
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if an == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	b6 = Fn7091(m, l0, ad, c+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	if b6 == 1 {
		goto aO
	}
	if b6 != 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = dI
	aD = G
	goto n
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	Fn6856(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
ae:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[99])))
	cf = m.Env.X_PyObject_GC_New(m, dL)
	a = m.M
	if cf != 0 {
		aq = cf
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cg {
		Q = R
		goto e
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ch
	if ch != 0 {
		Q = R
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	Q = R
	goto e
ad:
	r = ci
	s = i
	t = k
	z = j
	u = 0
	goto d
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cm {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cm + 1
aP:
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cn + 1
aQ:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cq = c + 4
	ae = aF
	aH = aG
	cr = 1
	goto ac
}
func Fn7323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, v, am, p, an, i, w, x, ao, ap, aq, y, d, ar, as int32
	var q, r, z, A, B, C, j, D, E, f, F, c, G, H, I, J int32
	var K, L, at, au, g, N, O, P, av, s, aw, k, Q, R, ax, ay int32
	var az, S, e, aA, aB, t, u, T, U, V, W, l, X, h, Y, Z int32
	var aa, ab, ac, ad, ae, af, n, ag, ah, ai, aj, ak, o int32
	al = m.G0
	b = al - 16
	m.G0 = b
	v = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	p = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, am, p, an)
	a = m.M
	if i == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G43
	if ar == as {
		goto o
	}
	j = d
	D = b + 8
	E = -2147483648
	f = 0
p:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = Fn7199(m, j, D, E)
	a = m.M
	if f == F {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
q:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = m.Env.PyObject_VectorcallMethod(m, au, b+4, int32(-2147483647), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if g != 0 {
		goto r
	}
	ae = 95
s:
	af = m.G1
	Fn7208(m, af+51421, ae, af+2326)
	a = m.M
	n = 0
t:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if g == 0 {
		o = n
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		o = n
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		o = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = n
a:
	m.G0 = b + 16
	return o
c:
	ak = m.G1
	Fn7208(m, ak+51421, 94, ak+2326)
	a = m.M
	o = 0
	goto a
n:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto u
	}
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, x, ap)
	a = m.M
	if aq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	y = Fn7211(m, p)
	a = m.M
	if y == 0 {
		goto c
	}
	d = y
	goto e
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = q
	D = b + 4
	E = 1
	f = r
	goto p
r:
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[100])))
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, av, s, aw)
	a = m.M
	if k == 0 {
		goto x
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		e = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	e = k
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = m.G43
	if aA == aB {
		goto y
	}
	l = e
	X = b + 8
	h = 0
	Y = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	Z = Fn7199(m, l, X, Y)
	a = m.M
	if h == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if Z != 0 {
		n = Z
		goto t
	}
l:
	ae = 96
	goto s
x:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto A
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, R, ay)
	a = m.M
	if az == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	S = Fn7211(m, s)
	a = m.M
	if S == 0 {
		goto l
	}
	e = S
	goto j
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
C:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	l = t
	X = b + 4
	h = u
	Y = 3
	goto z
}
func Fn8816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var df, b, aZ, aq, dg, ar, dh, Q, a0, a1, di, dj, dk, a2, v, a3 int32
	var a4, a5, a6, dl, as, dm, R, a7, a8, dn, do, dp, a9, o, dq, ba int32
	var dr, ds, dt, at, du, dv, au, av, bb, bc, bd, be, w, t, bf, bg int32
	var dw, dx, x, bh, bi, bj, bk, bl, bm, bn, bo, y, dy, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, aa, aw, dz, dA, dB, by, bz, dC, dD, g int32
	var bA, dE, dF, bB, bC, bD, bE, bF, ab, bG, bH, bI, bJ, dG, bK, dH int32
	var ac, ad, ax, ae, bL, af, c, S, bM, z, h, i, dI, dJ, bN, dK int32
	var ay, bO, az, bP, aA, bQ, aB, bR, bS, dL, dM, dN, bT, bU, bV, bW int32
	var bX, bY, d, bZ, b0, dO, dP, b1, b2, ag, b3, dQ, b4, aC, b5, b6 int32
	var T, dR, dS, dT, dU, b7, b8, b9, dV, dW, dX, ah, ca, aD, cb, cc int32
	var aE, cd, U, V, ce, cf, j, cg, ch, dY, aF, A, W, dZ, d0, ci int32
	var cj, ck, cl, cm, k, l, cn, co, cp, cq, cr, cs, d1, d2, d3, p int32
	var d4, d5, d6, d7, ct, cu, cv, cw, d8, cx, d9, cy, ea, cz, eb, ec int32
	var cA, q, cB, cC, cD, cE, ai, cF, cG, cH, cI, ed, cJ, cK, cL, ee int32
	var ef, cM, eg, eh, ei, aj, aG, cN, cO, cP, cQ, X, ej, cR, aH, aI int32
	var aJ, ek, el, aK, cS, em, en, eo, ep, eq, aL, er, es, et, cT, eu int32
	var ev, ew, ex, cU, ey, ez, u, eA, aM, eB, eC, K, cV, cW, r, n int32
	var cX, cY, cZ, eD, c0, c1, eE, eF, eG, s, B, C, D, E, c2, c3 int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, F, ak, L, al, am, G, c4 int32
	var c5, c6, c7, c8, c9, Y, Z, an, ao, ap, da, aW, aX, aY, N, O int32
	var P, db, dc, H, I, J, dd, de, e, f int32
	var eH, eI float64
	_, _, _, _, _ = dt, dU, dX, d3, eG
	df = m.G0
	b = df - 96
	m.G0 = b
	aZ = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	ar = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, dg, ar, dh)
	a = m.M
	if Q == 0 {
		goto W
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a0 {
		v = Q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0 + 1
	v = Q
v:
	a3 = m.Env.PyObject_IsInstance(m, l1, v)
	a = m.M
	if a3 != -1 {
		goto X
	}
	bG = v
	bH = 0
	bI = 458
Y:
	bJ = 0
	s = bG
	B = bH
	C = bJ
	D = bI
	E = bJ
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c2 {
		goto w
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c3
	if c3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aN = C
	aO = D
	aP = E
	aQ = B
Z:
	if aN == 0 {
		an = aO
		ao = aP
		ap = aQ
		goto i
	}
	aR = 0
	aS = aQ
	aT = aN
	aU = aO
	aV = aP
x:
	F = aR
	ak = aS
	L = aT
	al = aU
	am = aV
	G = 0
j:
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	if F == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c7
	if c7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if G == 0 {
		goto l
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c8 {
		goto l
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c9
	if c9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	an = al
	ao = am
	ap = ak
i:
	da = m.G1
	Fn8628(m, da+75978, an, da+726)
	a = m.M
	aW = 0
	aX = ao
	aY = ap
aa:
	if aY == 0 {
		H = b
		I = aW
		J = aX
		goto m
	}
	N = aW
	O = aX
	P = aY
n:
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		H = b
		I = N
		J = O
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		H = b
		I = N
		J = O
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = b
	I = N
	J = O
m:
	if J == 0 {
		e = H
		f = I
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dd {
		e = H
		f = I
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = de
	if de != 0 {
		e = H
		f = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = H
	f = I
a:
	m.G0 = e + 96
	return f
d:
	an = Y
	ao = 0
	ap = Z
	goto i
z:
	Y = 458
	Z = 0
	goto d
W:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto ab
	}
	di = m.G11
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, a1, dj)
	a = m.M
	if dk == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	a2 = Fn8635(m, ar)
	a = m.M
	if a2 == 0 {
		goto z
	}
	v = a2
	goto v
o:
	Y = 459
	Z = 0
	goto d
A:
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	eD = Fn8751(m)
	a = m.M
	if eD != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cX
	c0 = m.G1
	if A != 0 {
		goto ad
	}
	c1 = 30144
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0 + c1
	eE = m.G25
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, c0+59132, b+48)
	a = m.M
ac:
	F = A
	ak = i
	L = c
	al = 469
	am = h
	G = 0
	goto j
C:
	aN = c
	aO = 470
	aP = k
	aQ = l
	goto Z
af:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if y == ed {
		goto ag
	}
	cJ = m.G30
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < cK {
		e = b
		f = cJ
		goto a
	}
	cL = m.G30
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK + 1
	e = b
	f = cL
	goto a
D:
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto E
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	F = cF
	ak = cD
	L = cC
	al = cE
	am = cB
	G = cG
	goto j
ah:
	cA = 459
	q = 0
	if t == q {
		F = q
		ak = q
		L = w
		al = cA
		am = q
		G = q
		goto j
	}
	cB = q
	cC = w
	cD = q
	cE = cA
	ai = t
	cF = q
	cG = q
	goto D
e:
	bM = 0
	z = af
	h = bM
	i = bM
ai:
	if S != 0 {
		goto aj
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G20
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dI != dJ {
		goto ak
	}
	if bN <= z {
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(dK+z<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bO < 1073741824 {
		aA = ay
		bQ = bO
		goto F
	}
	aB = ay
G:
	d = aB
	bZ = z + 1
al:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dO = m.G21
	if b0 == dO {
		goto am
	}
	dP = m.G20
	if b0 != dP {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b1 != 2 {
		T = b1
		goto H
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b3 {
		b4 = b2
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b3 + 1
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b4 = dQ
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b5 <= 1073741823 {
		cc = b5
		aE = aC
		cd = ag
		goto I
	}
	U = aC
	V = ag
J:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		k = U
		l = V
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf == 0 {
		ck = d
		cl = U
		cm = V
		goto K
	}
	k = U
	l = V
g:
	if i == 0 {
		goto p
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto p
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	if co != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if h == 0 {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cp {
		goto q
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cq
	if cq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if cr != 0 {
		goto ap
	}
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cs + 75990
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, cs+76502, b)
	a = m.M
	goto C
L:
	if 1073741823 < ax {
		af = ac
		c = ad
		S = ae
		goto e
	}
	bL = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		af = ac
		c = ad
		S = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	af = ac
	c = ad
	S = ae
	goto e
aq:
	dG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+112))
	if bK != 0 {
		goto ar
	}
	s = g
	B = bF
	C = ab
	D = bE
	E = 0
	goto c
X:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	if a3 == 0 {
		goto as
	}
	a6 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	as = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[106])))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dl, as, dm)
	a = m.M
	if R == 0 {
		goto at
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a7 {
		o = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = a7 + 1
	o = R
N:
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	if dq != 0 {
		goto au
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba + 26605
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, ba+76502, b+64)
	a = m.M
	at = 0
	aR = at
	aS = at
	aT = o
	aU = 462
	aV = at
	goto x
as:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if dy&2 == 0 {
		goto af
	}
	bp = 467
	bq = 0
	br = m.Env.PyObject_Size(m, l1)
	a = m.M
	if br == -1 {
		Y = bp
		Z = bq
		goto d
	}
	bs = m.Env.PyObject_Size(m, l2)
	a = m.M
	if bs == -1 {
		an = bp
		ao = 0
		ap = bq
		goto i
	}
	if br == bs {
		goto av
	}
	bt = m.G30
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < bu {
		e = b
		f = bt
		goto a
	}
	bv = m.G30
	*(*int32)(unsafe.Add(a, uint32(bv))) = bu + 1
	e = b
	f = bv
	goto a
at:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aw
	}
	dn = m.G11
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_GivenExceptionMatches(m, a8, do)
	a = m.M
	if dp == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a9 = Fn8635(m, as)
	a = m.M
	if a9 == 0 {
		goto o
	}
	o = a9
	goto N
au:
	du = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G43
	if du == dv {
		goto ax
	}
	w = o
	t = 0
	bf = -2147483646
	bg = b + 80 | 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	dw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	dx = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[107])))
	if x == 0 {
		goto ah
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bh + 1
az:
	bi = m.Env.PyObject_Vectorcall(m, w, bg, bf, x)
	a = m.M
	if t == 0 {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bj {
		goto r
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	if bk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto O
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto P
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	if bi == 0 {
		goto o
	}
	e = b
	f = bi
	goto a
ax:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
aA:
	bc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bc {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bc + 1
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto Q
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Q:
	w = au
	t = av
	bf = 3
	bg = b + 80
	goto ay
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	bw = b + 84
	bx = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[108])))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[109])))
	if aw != dz {
		goto aC
	}
	by = 24
aD:
	bz = *(*int32)(unsafe.Add(a, uint32(aa+by)))
	if bz == 0 {
		goto R
	}
	dC = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, bw, -2147483646, 0)
	a = m.M
	g = dC
aE:
	if g != 0 {
		goto aF
	}
	Y = 469
	Z = 0
	goto d
R:
	dD = m.Env.PyObject_VectorcallDict(m, aa, bw, int32(-2147483646), int32(0))
	a = m.M
	g = dD
	goto aE
aC:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+85)))
	if dA&8 == 0 {
		goto R
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	by = dB
	goto aD
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = m.G20
	if bA == dE {
		goto aG
	}
	dF = m.G21
	if bA != dF {
		goto aH
	}
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB <= 1073741823 {
		goto aI
	}
	af = 0
	c = g
	S = 0
	goto e
aH:
	bE = 469
	bF = 0
	ab = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ab != 0 {
		goto aq
	}
	bG = g
	bH = bF
	bI = bE
	goto Y
aI:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	bD = 0
	ac = bD
	ad = g
	ax = bC
	ae = bD
	goto L
ar:
	dH = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = -1
	ad = ab
	ax = dH
	ae = bK
	goto L
aJ:
	d8 = m.G30
	cx = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < cx {
		goto aK
	}
	d9 = m.G30
	*(*int32)(unsafe.Add(a, uint32(d9))) = cx + 1
aK:
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = m.G30
	if 1073741823 < cy {
		N = ea
		O = k
		P = l
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	eb = m.G30
	if cz != 0 {
		N = eb
		O = k
		P = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ec = m.G30
	N = ec
	O = k
	P = l
	goto n
f:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bV = m.G31
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		bY = bV
		goto aL
	}
	bX = m.G31
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	bY = bX
aL:
	aW = bY
	aX = h
	aY = i
	goto aa
aj:
	bR = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bR != 0 {
		d = bR
		bZ = z
		goto al
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto f
	}
	dL = m.G22
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn8650(m, bS, dM)
	a = m.M
	if dN != 0 {
		goto aM
	}
	aR = 0
	aS = i
	aT = c
	aU = 469
	aV = h
	goto x
F:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bQ + 1
	aB = aA
	goto G
ak:
	if bN <= z {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16+z<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bP {
		aB = az
		goto G
	}
	aA = az
	bQ = bP
	goto F
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
K:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	k = cl
	l = cm
	goto g
an:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aN
	}
	s = d
	B = i
	C = c
	D = 469
	E = h
	goto c
I:
	*(*int32)(unsafe.Add(a, uint32(aE))) = cc + 1
	U = aE
	V = cd
	goto J
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ca {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ca + 1
aP:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= cb {
		U = aD
		V = ah
		goto J
	}
	cc = cb
	aE = aD
	cd = ah
	goto I
H:
	if T < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	dR = m.G1
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+122481, b+16)
	a = m.M
	s = d
	B = i
	C = c
	D = 469
	E = h
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 == 2 {
		goto aO
	}
	T = b6
	goto H
aQ:
	b7 = 469
	if T < 0 {
		s = d
		B = i
		C = c
		D = b7
		E = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	b8 = m.G1
	if T != 0 {
		goto aR
	}
	b9 = 30144
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8 + b9
	dV = m.G25
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, b8+59132, b+32)
	a = m.M
	s = d
	B = i
	C = c
	D = b7
	E = h
	goto c
aR:
	b9 = 122975
	goto aS
aN:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	A = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if A == 0 {
		cX = 0
		goto A
	}
	W = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if W == 0 {
		cX = 1
		goto A
	}
	dZ = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	d0 = Fn8750(m, dZ)
	a = m.M
	if !(0 <= d0) {
		cB = h
		cC = c
		cD = i
		cE = 469
		ai = W
		cF = A
		cG = j
		goto D
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		k = W
		l = A
		goto g
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		k = W
		l = A
		goto g
	}
	ck = j
	cl = W
	cm = A
	goto K
ap:
	p = Fn8816(m, cr, l, k)
	a = m.M
	if p == 0 {
		goto C
	}
	d4 = m.G31
	if p == d4 {
		goto U
	}
	d5 = m.G30
	if p == d5 {
		goto U
	}
	d6 = m.G5
	if p != d6 {
		goto aT
	}
U:
	d7 = m.G31
	cu = base.B2i32(p == d7)
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	if cu != 0 {
		z = bZ
		h = k
		i = l
		goto ai
	}
	goto aJ
aT:
	ct = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aU
	}
	s = p
	B = l
	C = c
	D = 470
	E = k
	goto c
ag:
	ee = m.G35
	if y != ee {
		goto aV
	}
	eH = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ef = m.G31
	if base.F64_eq(eI, eH) != 0 {
		u = ef
		goto b
	}
	cM = m.G30
	eg = *(*int32)(unsafe.Add(a, uint32(cM)))
	r = eg
	n = cM
h:
	if 1073741823 < r {
		e = b
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
	if r == 1073741823 {
		e = b
		f = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	if r != 0 {
		e = b
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = b
	f = n
	goto a
s:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		e = b
		f = K
		goto a
	}
	cW = cV + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	r = cW
	n = K
	goto h
t:
	eC = m.G30
	K = eC
	goto s
u:
	eB = m.G31
	if aM == 0 {
		K = eB
		goto s
	}
	goto t
b:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	r = eA
	n = u
	goto h
aV:
	eh = m.G36
	if y != eh {
		goto aW
	}
	ei = m.G31
	if l1 == l2 {
		u = ei
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj != aG {
		goto aX
	}
	X = int32(uint32(aj) >> 3)
aY:
	ej = m.G31
	if X == 0 {
		K = ej
		goto s
	}
	if X == 1 {
		goto aZ
	}
	cR = X<<2 + 8
	aH = X
	aI = l1 + cR
	aJ = l2 + cR
a0:
	ek = *(*int32)(unsafe.Add(a, uint32(aI)))
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = ek - el
	if uint32(aH) < 2 {
		aM = aK
		goto u
	}
	cS = -4
	if aK == 0 {
		aH = aH + -1
		aI = aI + cS
		aJ = aJ + cS
		goto a0
	}
	aM = aK
	goto u
aZ:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aM = ey - ez
	goto u
aW:
	em = m.G17
	if y != em {
		goto a1
	}
	en = m.G31
	if l1 == l2 {
		u = en
		goto b
	}
	eo = m.G30
	ep = m.G31
	eq = m.Env.PyUnicode_Equal(m, l1, l2)
	a = m.M
	if eq != 0 {
		goto a2
	}
	aL = eo
a3:
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	r = er
	n = aL
	goto h
aX:
	cN = 3
	cO = aj & cN
	if cO != aG&cN {
		goto t
	}
	cP = 3
	cQ = int32(uint32(aj) >> (uint(cP) % 32))
	if base.B2i32(cQ-int32(uint32(aG)>>(uint(cP)%32)) != 0)&base.B2i32(cO != 1) != 0 {
		goto t
	}
	X = cQ
	goto aY
a1:
	es = m.G37
	if y != es {
		goto a4
	}
	et = m.G31
	if l1 == l2 {
		u = et
		goto b
	}
	cT = Fn8818(m, l1, l2)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(cT)))
	r = eu
	n = cT
	goto h
a2:
	aL = ep
	goto a3
a4:
	ev = m.G38
	if y != ev {
		goto a5
	}
	ew = m.G31
	if l1 == l2 {
		u = ew
		goto b
	}
	ex = Fn8819(m, l1, l2)
	a = m.M
	u = ex
	goto b
a5:
	cU = m.Env.PyObject_RichCompare(m, l1, l2, int32(2))
	a = m.M
	if cU != 0 {
		u = cU
		goto b
	}
	Y = 475
	Z = 0
	goto d
ad:
	c1 = 122975
	goto ae
}
func Fn10242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, cA, b, cB, av, aw, aP, cC, cD, A, R, cE, cF, cG, S, aQ int32
	var c, B, cH, cI, cJ, T, cK, cL, cM, aR, aS, aT, aU, aV, U, ax int32
	var cN, cO, cP, aW, aX, cQ, cR, h, aY, aZ, a0, a1, cS, cT, i, a2 int32
	var ay, a3, a4, a5, a6, V, cU, cV, k, a7, a8, a9, cW, cX, cY, cZ int32
	var ba, bb, bc, bd, c0, az, be, c1, c2, c3, bf, c4, bg, c5, c6, d int32
	var aA, c7, bh, bi, c8, c9, da, db, dc, dd, de, df, dg, dh, di, W int32
	var dj, aB, X, bj, s, dk, dl, Y, bk, bl, bm, e, dm, bn, dn, bo int32
	var do, dp, j, dq, dr, ds, dt, bp, bq, br, bs, bt, du, dv, dw, f int32
	var bu, dx, bv, dy, bw, dz, dA, C, aC, I, aD, bx, by, J, Z, dB int32
	var bz, bA, bB, bC, aa, dC, bD, bE, dD, aE, bF, aF, dE, l, ab, aG int32
	var ac, D, ad, bG, bH, dF, ae, bI, af, ag, ah, dG, bJ, dH, bK, dI int32
	var bL, dJ, aH, aI, aJ, aK, bM, dK, bN, bO, dL, bP, p, dM, dN, bQ int32
	var dO, dP, bR, bS, bT, bU, bV, bW, bX, q, bY, bZ, b0, dQ, dR, dS int32
	var dT, dU, dV, dW, g, aL, dX, b1, b2, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, ai, d9, aj, aM, b3, n, ea, eb, ec, o, b4, aN int32
	var ed, ee, ef, b5, b6, eg, eh, b7, b8, b9, ca, cb, ak, cc, cd, ce int32
	var cf, al, am, cg, t, u, v, ch, ci, K, L, N, O, cj, ck, cl int32
	var cm, cn, co, E, F, G, an, ao, ap, cp, cq, aq, ar, as, at, cr int32
	var w, x, y, H, cs, ct, cu, cv, cw, cx, z, r, au, cy, cz, P int32
	var Q int32
	var ei int64
	_, _, _, _ = cG, cM, dD, dU
	aO = 0
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	cB = m.G1
	ei = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ei
	if l3 == aO {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto a
	}
	if av == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 122975
	cK = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_Format(m, cL, T+122397, b+16)
	a = m.M
a:
	cw = m.G1
	Fn10022(m, cw+105966, 373, cw+1667)
	a = m.M
	P = 0
	Q = b
e:
	m.G0 = Q + 112
	return P
d:
	au = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if au == 0 {
		P = z
		Q = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		P = z
		Q = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cz
	if cz != 0 {
		P = z
		Q = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	P = z
	Q = r
	goto e
i:
	cx = m.G1
	Fn10022(m, cx+105966, 374, cx+1667)
	a = m.M
	z = 0
	r = b
	goto d
P:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aT + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aU = b + 84
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[112])))
	if ax != cN {
		goto R
	}
	aW = 24
S:
	aX = *(*int32)(unsafe.Add(a, uint32(U+aW)))
	if aX == 0 {
		goto s
	}
	cQ = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, U, aU, -2147483646, 0)
	a = m.M
	h = cQ
T:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if h == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
U:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	i = m.Env.PyObject_VectorcallMethod(m, cT, b+80, int32(-2147483647), a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto j
	}
	ay = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		a4 = ay
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3
V:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if i == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
W:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483647), V)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto u
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	a9 = 375
	if k == 0 {
		al = a9
		am = V
		goto k
	}
	cW = m.G31
	if k == cW {
		goto v
	}
	cX = m.G30
	if k == cX {
		goto v
	}
	cY = m.G5
	if k != cY {
		goto X
	}
v:
	cZ = m.G31
	bb = base.B2i32(k == cZ)
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto w
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if bb == 0 {
		goto Z
	}
	c0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[114])))
	be = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < be {
		e = az
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = be + 1
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[114])))
	e = c2
f:
	dm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[115])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bo == 0 {
		goto aa
	}
	do = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	j = do
ab:
	if j != 0 {
		goto ac
	}
	al = 376
	am = e
k:
	cg = m.G1
	Fn10022(m, cg+105966, al, cg+1667)
	a = m.M
	w = 0
	x = b
	y = am
	H = i
g:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto x
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if y == 0 {
		z = w
		r = x
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		z = w
		r = x
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		z = w
		r = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	z = w
	r = x
	goto d
ad:
	if A == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto P
	}
	cH = m.G1
	cI = m.G6
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	m.Env.PyErr_SetString(m, cJ, cH+54429)
	a = m.M
	goto i
q:
	if l2 != 1 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	c = S
	goto l
r:
	cC = m.G1
	cD = Fn10194(m, l3, l1+l2<<2, b+80, b+76, l2, av, cC+106022)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cD < 0 {
		goto ad
	}
	if l2 != 0 {
		c = A
		goto l
	}
	if A != 0 {
		c = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R + 122975
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, R+122397, b+48)
	a = m.M
	goto a
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aP + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	goto r
s:
	cR = m.Env.PyObject_VectorcallDict(m, U, aU, int32(-2147483646), int32(0))
	a = m.M
	h = cR
	goto T
R:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+85)))
	if cO&8 == 0 {
		goto s
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	aW = cP
	goto S
h:
	cr = m.G1
	Fn10022(m, cr+105966, at, cr+1667)
	a = m.M
	w = 0
	x = aq
	y = ar
	H = as
	goto g
y:
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		aq = b
		ar = ao
		as = i
		at = ap
		goto h
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		aq = b
		ar = ao
		as = i
		at = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aq = b
	ar = ao
	as = i
	at = ap
	goto h
b:
	if E == 0 {
		aq = b
		ar = F
		as = i
		at = G
		goto h
	}
	an = E
	ao = F
	ap = G
	goto y
z:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	E = cl
	F = cn
	G = co
	goto b
m:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		E = K
		F = N
		G = O
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		E = K
		F = N
		G = O
		goto b
	}
	cl = K
	cm = L
	cn = N
	co = O
	goto z
c:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		E = t
		F = e
		G = v
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		E = t
		F = e
		G = v
		goto b
	}
	cl = t
	cm = u
	cn = e
	co = v
	goto z
X:
	ba = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto Y
	}
	E = k
	F = 0
	G = 375
	goto b
Z:
	c3 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[116])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bg == 0 {
		goto ag
	}
	c5 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, bf)
	a = m.M
	d = c5
ah:
	if d == 0 {
		al = a9
		am = V
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = m.G17
	if aA != c7 {
		goto ai
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh <= 1073741823 {
		goto aj
	}
	s = d
n:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[117])))
	Y = m.Env.PyUnicode_Concat(m, dl, s)
	a = m.M
	if Y != 0 {
		goto ak
	}
	bk = 0
	K = bk
	L = s
	N = bk
	O = 375
	goto m
ag:
	c6 = m.Env.PyObject_GetAttr(m, c, bf)
	a = m.M
	d = c6
	goto ah
A:
	if 1073741823 < aB {
		s = X
		goto n
	}
	bj = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		s = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = X
	goto n
ai:
	c8 = m.G36
	if aA != c8 {
		goto al
	}
	c9 = m.G36
	da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
	db = m.T0[da].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	W = db
B:
	if W != 0 {
		goto am
	}
	an = d
	ao = 0
	ap = 375
	goto y
aj:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	aB = bi
	X = d
	goto A
al:
	dc = m.G35
	if aA == dc {
		dd = m.G35
		de = *(*int32)(unsafe.Add(a, uint32(dd)+44))
		df = m.T0[de].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		W = df
		goto B
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[118])))
	di = m.Env.PyObject_Format(m, d, dh)
	a = m.M
	W = di
	goto B
am:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = dj
	X = W
	goto A
ak:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		e = Y
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		e = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = Y
	goto f
aa:
	dp = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	j = dp
	goto ab
ac:
	dq = m.G31
	if j == dq {
		goto C
	}
	dr = m.G30
	if j == dr {
		goto C
	}
	ds = m.G5
	if j != ds {
		goto an
	}
C:
	dt = m.G31
	br = base.B2i32(j == dt)
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if br == 0 {
		q = e
		goto E
	}
	du = m.G5
	if e != du {
		f = e
		goto ap
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[119])))
	f = dw
ap:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aq:
	dx = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[115])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bw == 0 {
		goto ar
	}
	dz = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	C = dz
as:
	aC = 0
	I = 377
	if C == aC {
		t = aC
		u = f
		v = I
		goto c
	}
	aD = m.Env.PyObject_Size(m, C)
	a = m.M
	if aD != -1 {
		goto at
	}
	t = C
	u = f
	v = I
	goto c
an:
	bp = 0
	bq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bp <= bq {
		br = bq
		goto ao
	}
	t = bp
	u = j
	v = 376
	goto c
E:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	if bZ == 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 != 0 {
		goto av
	}
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	dR = m.G1
	dS = m.G10
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, dR+81188, b)
	a = m.M
aw:
	al = 378
	am = q
	goto k
ar:
	dA = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	C = dA
	goto as
at:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	J = b + 95
	Z = aD
ax:
	dB = m.G1
	bz = 100
	bA = base.I32_div_s(Z, bz)
	bB = Z - bA*bz
	bC = bB >> 31
	aa = bB ^ bC - bC
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(dB+483104+aa<<1))))
	*(*uint16)(unsafe.Add(a, uint32(J+-3))) = uint16(dC)
	bD = J + -2
	if 198 < uint32(Z+99) {
		J = bD
		Z = bA
		goto ax
	}
	bE = J + -3
	dD = base.B2i32(uint32(aa) < 10)
	if uint32(aa) < 10 {
		goto ay
	}
	aE = bE
az:
	bF = b + 94 - aE
	if -1 < aD {
		l = bF
		ab = aE
		goto aA
	}
	if uint32(aa) < 10 {
		goto aB
	}
	aF = J + -4
aC:
	dE = 45
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(dE)
	l = bF + 1
	ab = aF
aA:
	if l == 1 {
		goto aD
	}
	aG = 0
	if aG < l {
		goto aE
	}
	ac = aG
aF:
	D = m.Env.PyUnicode_New(m, ac, int32(127))
	a = m.M
	if D == 0 {
		t = aG
		u = f
		v = I
		goto c
	}
	ad = ac - l
	bG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bG&32 == 0 {
		goto aG
	}
	if bG&64 != 0 {
		goto aH
	}
	bH = 28
aI:
	ae = D + bH
aJ:
	if ad < 1 {
		goto G
	}
	if ad == 0 {
		goto G
	}
	base.MemoryFill(m, ae, int32(32), ad)
G:
	if l < 1 {
		p = D
		goto o
	}
	bI = l & 3
	if uint32(l) < 4 {
		aI = 0
		goto aK
	}
	af = 0
aL:
	ag = ae + ad + af
	ah = ab + af
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(dG)
	bJ = 1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bJ))) = uint8(dH)
	bK = 2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bK))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bK))) = uint8(dI)
	bL = 3
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bL))))
	*(*uint8)(unsafe.Add(a, uint32(ag+bL))) = uint8(dJ)
	aH = af + 4
	if l&2147483644 != aH {
		af = aH
		goto aL
	}
	if bI == 0 {
		p = D
		goto o
	}
	aI = aH
aK:
	aJ = ae + (aI + ac - l)
	aK = ab + aI
	bM = bI
aM:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(dK)
	bN = 1
	bO = bM + -1
	if bO != 0 {
		aJ = aJ + bN
		aK = aK + bN
		bM = bO
		goto aM
	}
	p = D
o:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	dO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bR = Fn10209(m, b+100, 3, dO+dP+10, bQ<<25>>31+int32(uint32(bQ)>>2)&7)
	a = m.M
	if bR != 0 {
		goto aN
	}
	t = p
	u = f
	v = I
	goto c
ay:
	aE = bD
	goto az
aB:
	aF = bE
	goto aC
aD:
	dL = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	bP = m.Env.PyUnicode_FromOrdinal(m, dL)
	a = m.M
	if bP == 0 {
		t = aC
		u = f
		v = I
		goto c
	}
	p = bP
	goto o
aE:
	ac = l
	goto aF
aG:
	dF = *(*int32)(unsafe.Add(a, uint32(D)+28))
	ae = dF
	goto aJ
aH:
	bH = 20
	goto aI
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto H
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto I
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	q = bR
	goto E
av:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[121])))
	g = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, i, dW)
	a = m.M
	if g == 0 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dX = m.G17
	if aL != dX {
		goto aO
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b1 <= 1073741823 {
		goto aP
	}
	n = g
p:
	ea = m.G5
	if q != ea {
		o = q
		goto aQ
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[119])))
	o = ec
aQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b4 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b4 + 1
aR:
	aN = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	b6 = 5
	eg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b8 = 25
	b9 = 31
	ca = 2
	cb = 7
	ak = Fn10209(m, b+80, b6, eg+eh+b6, b7<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b7)>>(uint(ca)%32))&cb|(b5<<(uint(b8)%32)>>(uint(b9)%32)+int32(uint32(b5)>>(uint(ca)%32))&cb))
	a = m.M
	if ak != 0 {
		goto aS
	}
	K = n
	L = o
	N = q
	O = 378
	goto m
K:
	if 1073741823 < aM {
		n = aj
		goto p
	}
	b3 = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		n = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = aj
	goto p
aO:
	dY = m.G36
	if aL != dY {
		goto aT
	}
	dZ = m.G36
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+44))
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ai = d1
L:
	if ai != 0 {
		goto aU
	}
	K = 0
	L = g
	N = q
	O = 378
	goto m
aP:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	aj = g
	aM = b2
	goto K
aT:
	d2 = m.G35
	if aL == d2 {
		d3 = m.G35
		d4 = *(*int32)(unsafe.Add(a, uint32(d3)+44))
		d5 = m.T0[d4].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ai = d5
		goto L
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[118])))
	d8 = m.Env.PyObject_Format(m, g, d7)
	a = m.M
	ai = d8
	goto L
aU:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = ai
	aM = d9
	goto K
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ce {
		w = ak
		x = b
		y = q
		H = i
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cf
	if cf != 0 {
		w = ak
		x = b
		y = q
		H = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = ak
	x = b
	y = q
	H = i
	goto g
}
func Fn10256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cc, b, cd, ag, ah, az, ce, cf, t, E, cg, ch, ci, F, aA int32
	var d, u, cj, ck, cl, G, cm, cn, co, aB, aC, aD, aE, aF, H, ai int32
	var cp, cq, cr, aG, aH, cs, ct, j, aI, aJ, aK, aL, cu, cv, x, aM int32
	var aj, aN, aO, aP, cw, aQ, cx, aR, cy, cz, p, cA, aS, cB, aT, cC int32
	var cD, e, I, aU, aV, ak, cE, aW, aX, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, J, cQ, K, al, aY, L, cR, aZ, cS, a0, cT, cU int32
	var k, cV, cW, cX, cY, a1, a2, a3, a4, cZ, a5, c0, a6, c1, c2, f int32
	var am, c3, a7, a8, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, N int32
	var df, O, an, a9, i, dg, ba, dh, bb, di, dj, g, ao, dk, bc, bd int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, P, dw, Q, ap, be int32
	var n, bf, dx, dy, bg, dz, dA, bh, bi, bj, bk, bl, c, bm, bn, bo int32
	var bp, l, R, bq, br, S, bs, dB, dC, dD, dE, dF, dG, dH, aq, dI int32
	var dJ, bt, bu, bv, bw, dK, dL, bx, dM, ar, by, bz, bA, T, A, dN int32
	var U, as, bB, V, at, bC, bD, bE, bF, bG, dO, dP, dQ, dR, dS, dT int32
	var dU, h, au, dV, bH, bI, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, W, d7, X, av, bJ, o, aw, d8, ax, d9, ea, bK, bL, eb, ec int32
	var bM, bN, bO, bP, bQ, Y, bR, bS, q, r, s, bT, bU, Z, aa, ab int32
	var bV, bW, bX, bY, bZ, y, z, B, C, b0, b1, ac, b2, ad, b3, v int32
	var b4, b5, b6, b7, w, ae, b8, b9, af, ca, cb, D int32
	var ed int64
	_, _, _ = ci, co, dS
	ay = 0
	cc = m.G0
	b = cc - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cd = m.G1
	ed = *(*int64)(unsafe.Add(a, uint32(cd)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ed
	if l3 == ay {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto b
	}
	if ag == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 122975
	cm = m.G10
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, G+122397, b+16)
	a = m.M
b:
	b6 = m.G1
	Fn10022(m, b6+105146, 496, b6+1667)
	a = m.M
	D = 0
e:
	m.G0 = b + 144
	return D
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ae == 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		goto l
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	if b9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		D = w
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		D = w
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		D = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	D = w
	goto e
m:
	b7 = m.G1
	Fn10022(m, b7+105146, 497, b7+1667)
	a = m.M
	w = 0
	goto f
T:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aD + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = b + 84
	aF = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[111])))
	ai = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[112])))
	if ai != cp {
		goto V
	}
	aG = 24
W:
	aH = *(*int32)(unsafe.Add(a, uint32(H+aG)))
	if aH == 0 {
		goto x
	}
	cs = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, aE, -2147483646, 0)
	a = m.M
	j = cs
X:
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if j == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 1
Y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	x = m.Env.PyObject_VectorcallMethod(m, cv, b+80, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto n
	}
	aj = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		aO = aj
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN
Z:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if x == 0 {
		goto m
	}
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[125])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto aa
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	p = cy
ab:
	if p != 0 {
		goto ac
	}
	ad = 498
o:
	b3 = m.G1
	Fn10022(m, b3+105146, ad, b3+1667)
	a = m.M
	v = 0
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b4 {
		w = v
		goto f
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b5
	if b5 != 0 {
		w = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	w = v
	goto f
ad:
	if t == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto T
	}
	cj = m.G1
	ck = m.G6
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetString(m, cl, cj+54429)
	a = m.M
	goto m
v:
	if l2 != 1 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aA + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	d = F
	goto p
w:
	ce = m.G1
	cf = Fn10194(m, l3, l1+l2<<2, b+80, b+76, l2, ag, ce+106022)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cf < 0 {
		goto ad
	}
	if l2 != 0 {
		d = t
		goto p
	}
	if t != 0 {
		d = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 122975
	cg = m.G10
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, E+122397, b+48)
	a = m.M
	goto b
R:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	goto w
x:
	ct = m.Env.PyObject_VectorcallDict(m, H, aE, int32(-2147483646), int32(0))
	a = m.M
	j = ct
	goto X
V:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cq&8 == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aG = cr
	goto W
aa:
	cz = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	p = cz
	goto ab
ac:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[126])))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto ag
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, aS)
	a = m.M
	e = cC
ah:
	I = 0
	if e != 0 {
		goto ai
	}
	q = p
	r = I
	s = 498
c:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bT {
		y = r
		z = s
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bU
	if bU == 0 {
		bX = q
		bY = r
		bZ = s
		goto z
	}
	y = r
	z = s
h:
	if y == 0 {
		ac = z
		goto q
	}
	B = y
	C = z
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		ac = C
		goto q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b1
	if b1 != 0 {
		ac = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	ac = C
q:
	b2 = m.G1
	Fn10022(m, b2+105146, ac, b2+1667)
	a = m.M
	v = 0
	goto g
ag:
	cD = m.Env.PyObject_GetAttr(m, p, aS)
	a = m.M
	e = cD
	goto ah
B:
	ad = 501
	goto o
z:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	y = bY
	z = bZ
	goto h
C:
	bV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bV {
		y = aa
		z = ab
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bW
	if bW != 0 {
		y = aa
		z = ab
		goto h
	}
	bX = Z
	bY = aa
	bZ = ab
	goto z
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cE = m.G17
	if ak != cE {
		goto aj
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW <= 1073741823 {
		goto ak
	}
	L = e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	cR = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[127])))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a0 == 0 {
		goto al
	}
	cT = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	k = cT
am:
	if k != 0 {
		goto an
	}
	ad = 499
	goto o
E:
	if 1073741823 < al {
		L = K
		goto r
	}
	aY = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		L = K
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = K
	goto r
aj:
	cF = m.G36
	if ak != cF {
		goto ao
	}
	cG = m.G36
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
	cI = m.T0[cH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	J = cI
F:
	if J != 0 {
		goto ap
	}
	B = e
	C = 498
	goto A
ak:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	K = e
	al = aX
	goto E
ao:
	cJ = m.G35
	if ak == cJ {
		cK = m.G35
		cL = *(*int32)(unsafe.Add(a, uint32(cK)+44))
		cM = m.T0[cL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		J = cM
		goto F
	}
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[118])))
	cP = m.Env.PyObject_Format(m, e, cO)
	a = m.M
	J = cP
	goto F
ap:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J
	al = cQ
	goto E
al:
	cU = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	k = cU
	goto am
an:
	cV = m.G31
	if k == cV {
		goto G
	}
	cW = m.G30
	if k == cW {
		goto G
	}
	cX = m.G5
	if k != cX {
		goto aq
	}
G:
	cY = m.G31
	a2 = base.B2i32(k == cY)
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if a2 != 0 {
		goto i
	}
	cZ = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[128])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if a6 == 0 {
		goto as
	}
	c1 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	f = c1
at:
	if f != 0 {
		goto au
	}
	ad = 500
	goto o
aq:
	a1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= a1 {
		a2 = a1
		goto ar
	}
	q = k
	r = 0
	s = 499
	goto c
i:
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	if bF == 0 {
		goto av
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if bG != 0 {
		goto aw
	}
av:
	dO = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_Format(m, dR, dP+81188, b)
	a = m.M
	goto B
as:
	c2 = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	f = c2
	goto at
au:
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = m.G17
	if am != c3 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 <= 1073741823 {
		goto ay
	}
	i = f
s:
	dg = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[129])))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bb == 0 {
		goto az
	}
	di = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	g = di
aA:
	if g != 0 {
		goto aB
	}
	B = i
	C = 500
	goto A
j:
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto i
I:
	if 1073741823 < as {
		V = U
		goto j
	}
	bB = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		V = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	V = U
	goto j
d:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	U = A
	as = dN
	goto I
k:
	q = T
	r = I
	s = 500
	goto c
J:
	if 1073741823 < an {
		i = O
		goto s
	}
	a9 = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		i = O
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = O
	goto s
ax:
	c4 = m.G36
	if am != c4 {
		goto aC
	}
	c5 = m.G36
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+44))
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	N = c7
K:
	if N == 0 {
		T = f
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	O = N
	an = df
	goto J
ay:
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	O = f
	an = a8
	goto J
aC:
	c8 = m.G35
	if am == c8 {
		c9 = m.G35
		da = *(*int32)(unsafe.Add(a, uint32(c9)+44))
		db = m.T0[da].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		N = db
		goto K
	}
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[118])))
	de = m.Env.PyObject_Format(m, f, dd)
	a = m.M
	N = de
	goto K
az:
	dj = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	g = dj
	goto aA
aB:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = m.G17
	if ao != dk {
		goto aD
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc <= 1073741823 {
		goto aE
	}
	n = g
t:
	bf = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	dz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bi = 25
	bj = 31
	bk = 2
	bl = 7
	c = Fn10209(m, b+112, 4, dz+dA+11, bh<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bh)>>(uint(bk)%32))&bl|(bg<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(bg)>>(uint(bk)%32))&bl))
	a = m.M
	if c != 0 {
		goto aF
	}
	Z = n
	aa = i
	ab = 500
	goto C
L:
	if 1073741823 < ap {
		n = Q
		goto t
	}
	be = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		n = Q
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = Q
	goto t
aD:
	dl = m.G36
	if ao != dl {
		goto aG
	}
	dm = m.G36
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+44))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	P = do
M:
	if P != 0 {
		goto aH
	}
	q = g
	r = i
	s = 500
	goto c
aE:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	Q = g
	ap = bd
	goto L
aG:
	dp = m.G35
	if ao == dp {
		dq = m.G35
		dr = *(*int32)(unsafe.Add(a, uint32(dq)+44))
		ds = m.T0[dr].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		P = ds
		goto M
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[118])))
	dv = m.Env.PyObject_Format(m, g, du)
	a = m.M
	P = dv
	goto M
aH:
	dw = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = P
	ap = dw
	goto L
aF:
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto N
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if R != 0 {
		goto aI
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq <= 1073741823 {
		goto aJ
	}
	V = c
	goto j
aI:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S != 0 {
		goto aK
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		A = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bs + 1
	A = l
	goto d
aJ:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	U = c
	as = br
	goto I
aK:
	if !(R <= S^2147483647) {
		dB = m.G1
		dC = m.G44
		dD = *(*int32)(unsafe.Add(a, uint32(dC)))
		m.Env.PyErr_SetString(m, dD, dB+19920)
		a = m.M
		T = c
		goto k
	}
	if l == c {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l)))
	if dE != 1 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dF != -1 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dH = m.G17
	if dG != dH {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aq&3 != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G17
	if dI != dJ {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = 2
	bv = 7
	if uint32(int32(uint32(aq)>>(uint(bu)%32))&bv) < uint32(int32(uint32(bt)>>(uint(bu)%32))&bv) {
		goto a
	}
	if aq&64 == 0 {
		goto aL
	}
	if bt&64 == 0 {
		goto a
	}
aL:
	bw = 500
	dK = m.Env.PyUnicode_Resize(m, b+140, S+R)
	a = m.M
	if dK != 0 {
		q = c
		r = I
		s = bw
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bx = 0
	dM = m.Env.PyUnicode_CopyCharacters(m, dL, R, c, bx, S)
	a = m.M
	if bx <= dM {
		goto aM
	}
	q = c
	r = 0
	s = bw
	goto c
a:
	bA = m.Env.PyUnicode_Concat(m, l, c)
	a = m.M
	if bA != 0 {
		A = bA
		goto d
	}
	T = c
	goto k
aM:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		A = ar
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = by + 1
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bz != 0 {
		A = bz
		goto d
	}
	T = c
	goto k
aw:
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[121])))
	h = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, x, dU)
	a = m.M
	if h == 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dV = m.G17
	if au != dV {
		goto aN
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bH <= 1073741823 {
		goto aO
	}
	o = h
u:
	aw = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ea
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bL = 5
	eb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = Fn10209(m, b+80, bL, eb+ec+bL, bK<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bK)>>(uint(bO)%32))&bP|(bQ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bQ)>>(uint(bO)%32))&bP))
	a = m.M
	if Y != 0 {
		goto aP
	}
	q = o
	r = I
	s = 501
	goto c
P:
	if 1073741823 < av {
		o = X
		goto u
	}
	bJ = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		o = X
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = X
	goto u
aN:
	dW = m.G36
	if au != dW {
		goto aQ
	}
	dX = m.G36
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+44))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	W = dZ
Q:
	if W != 0 {
		goto aR
	}
	Z = h
	aa = 0
	ab = 501
	goto C
aO:
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	X = h
	av = bI
	goto P
aQ:
	d0 = m.G35
	if au == d0 {
		d1 = m.G35
		d2 = *(*int32)(unsafe.Add(a, uint32(d1)+44))
		d3 = m.T0[d2].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		W = d3
		goto Q
	}
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[118])))
	d6 = m.Env.PyObject_Format(m, h, d5)
	a = m.M
	W = d6
	goto Q
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(h)))
	X = W
	av = d7
	goto P
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bR {
		v = Y
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bS
	if bS != 0 {
		v = Y
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	v = Y
	goto g
}
func Fn13365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, co, b, f, cp, cq, au, X, cr, cs, ct, D, cu, cv, cw, cx int32
	var av, aw, ax, cy, Y, ay, x, az, cz, cA, aA, aB, I, cB, aC, aD int32
	var aE, aF, aG, n, Z, o, cC, cD, aH, cE, aa, aI, ab, aJ, aK, ac int32
	var ad, aL, ae, aM, cF, cG, cH, aN, aO, cI, aP, af, cJ, aQ, cK, cL int32
	var i, cM, aR, aS, p, cN, aT, aU, cO, cP, aV, e, cQ, aW, aX, q int32
	var aY, aZ, a0, J, cR, r, a1, cS, K, ag, a2, a3, a4, a5, E, y int32
	var a6, a7, a8, F, a9, ba, bb, bc, bd, be, bf, bg, bh, cT, ah, s int32
	var cU, bi, ai, bj, aj, bk, cV, t, j, k, cW, bl, ak, cX, bm, cY int32
	var cZ, g, bn, c0, c1, c2, L, bo, al, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, c3, bC, c4, bD, c5, bE, am, z, an, A int32
	var c6, bF, c7, c8, c9, bG, da, db, dc, dd, h, bH, bI, bJ, bK, de int32
	var df, dg, dh, di, ao, bL, bM, dj, N, u, bN, O, bO, bP, bQ, bR int32
	var P, bS, bT, dk, dl, bU, dm, dn, do, dp, B, bV, bW, bX, bY, dq int32
	var dr, ap, aq, bZ, b0, b1, ar, b2, b3, v, ds, dt, b4, du, b5, dv int32
	var dw, dx, dy, G, Q, b6, b7, R, b8, S, b9, ca, C, cb, dz, dA int32
	var dB, T, cc, cd, ce, cf, cg, c, d, U, ch, ci, w, l, V, cj int32
	var ck, cl, cm, as, dC, cn, W, at int32
	H = 0
	co = m.G0
	b = co - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cp {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		at = H
	}
u:
	m.G0 = b + 32
	return at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13214(m, l0)
	a = m.M
	at = W
	goto u
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == 0 {
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
d:
	if l == 0 {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	as = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dC == as {
		W = as
		goto c
	}
	cn = m.G1
	Fn13359(m)
	a = m.M
	Fn13203(m, cn+27556, w, cn+2479)
	a = m.M
	W = as
	goto c
a:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U == 0 {
		w = c
		l = d
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ch {
		w = c
		l = d
		goto b
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ci
	if ci != 0 {
		w = c
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	w = c
	l = d
	goto b
v:
	c = 190
	d = 0
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cu = m.G31
	if D == cu {
		goto x
	}
	cv = m.G30
	if D == cv {
		goto x
	}
	cw = m.G5
	if D != cw {
		goto Z
	}
x:
	cx = m.G31
	ax = base.B2i32(D == cx)
aa:
	if ax == 0 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = Fn13366(m, cy, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ay = 0
	if Y != 0 {
		goto ac
	}
	w = 183
	l = ay
	goto b
Y:
	if l2 == 0 {
		goto v
	}
	goto w
X:
	cq = m.G5
	if l2 == cq {
		goto w
	}
	au = 171
	X = 0
	if l2 == X {
		c = au
		d = X
		goto a
	}
	cr = m.G1
	cs = m.G10
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+34003)
	a = m.M
	c = au
	d = X
	goto a
Z:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if av <= aw {
		ax = aw
		goto aa
	}
	c = 182
	d = av
	goto a
y:
	o = aG
f:
	if Z != 0 {
		goto ad
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = m.G20
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cC != cD {
		goto ae
	}
	if aH <= o {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(cE+o<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aI < 1073741824 {
		aK = aI
		ac = aa
		goto A
	}
	ad = aa
B:
	R = o + 1
	b8 = ad
af:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b8
	if S == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cb {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cb + 1
ag:
	dz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	T = m.Env.PyObject_VectorcallMethod(m, dB, b+8, int32(-2147483646), int32(0))
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto C
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cd
	if cd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if T == 0 {
		goto D
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		o = R
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cf
	if cf != 0 {
		o = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	o = R
	goto f
ab:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		W = aD
		goto c
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	W = aF
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cz = m.G20
	if az == cz {
		goto ah
	}
	cA = m.G21
	if az != cA {
		goto ai
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		aB = 0
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	aB = 0
aj:
	aG = 0
	n = x
	Z = aB
	goto y
ai:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	if I == 0 {
		w = 184
		l = ay
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)+112))
	if aC != 0 {
		aG = -1
		n = I
		Z = aC
		goto y
	}
	c = 184
	d = 0
	goto a
D:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg
	c = 185
	d = cg
	goto a
h:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cI = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[132])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aQ == 0 {
		goto ak
	}
	cK = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, af, aP)
	a = m.M
	i = cK
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto am
	}
	w = 186
	l = 0
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto h
ad:
	aL = m.T0[Z].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aL != 0 {
		R = o
		b8 = aL
		goto af
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == ae {
		goto h
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = Fn13226(m, aM, cG)
	a = m.M
	if cH != 0 {
		goto an
	}
	c = 184
	d = ae
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
	ad = ac
	goto B
ae:
	if aH <= o {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+16+o<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		ad = ab
		goto B
	}
	aK = aJ
	ac = ab
	goto A
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
ak:
	cL = m.Env.PyObject_GetAttr(m, af, aP)
	a = m.M
	i = cL
	goto al
am:
	cM = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[133])))
	p = m.Env.X_PyType_Lookup(m, aR, aS)
	a = m.M
	if p == 0 {
		goto ao
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cN)+136))
	if aT != 0 {
		goto ap
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		e = p
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
	e = p
F:
	cQ = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[134])))
	q = m.Env.X_PyType_Lookup(m, aW, aX)
	a = m.M
	if q == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+136))
	if aZ != 0 {
		goto ar
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	r = q
	a1 = aY
at:
	cS = m.G43
	if a1 == cS {
		goto au
	}
	E = r
	y = 0
	a6 = -2147483648
	a7 = b + 12
av:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	F = Fn13193(m, E, a7, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if y == a8 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	if F == bd {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ah = cT
aw:
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto ax
	}
	cU = m.G5
	if s != cU {
		goto ay
	}
ax:
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if bi != 0 {
		ah = bi
		goto aw
	}
	ai = 0
	t = ai
	j = ai
	k = ai
az:
	cW = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[135])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bm == 0 {
		goto aA
	}
	cY = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, ak, bl)
	a = m.M
	g = cY
aB:
	if g == 0 {
		goto J
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bn + 1
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	L = m.Env.PyObject_VectorcallMethod(m, c2, b+8, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo < 1073741824 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
k:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bs
	if L == bs {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	if j == bv {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	c3 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[136])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c4)+64))
	if bD != 0 {
		goto aE
	}
	c5 = m.Env.PyObject_Call(m, e, bC, int32(0))
	a = m.M
	B = c5
L:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if B == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bX {
		goto p
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bY
	if bY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = m.G20
	if ds != dt {
		goto aF
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	du = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if b4 <= du>>1 {
		goto aG
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b5
	dv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+b5<<2)))
	G = dw
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if G == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		goto q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b7
	if b7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = G
	goto u
o:
	c = 186
	d = 0
	goto a
ap:
	aV = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, p, i, aR)
	a = m.M
	if aV == 0 {
		goto o
	}
	e = aV
	goto F
ao:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aS)
	a = m.M
	goto o
aH:
	Fn13174(m, am)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	Fn13174(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	Fn13174(m, an)
	a = m.M
	Fn13335(m, l1, j, t, k)
	a = m.M
	goto p
j:
	ap = 186
	aq = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		c = ap
		d = aq
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		c = ap
		d = aq
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = ap
	d = aq
	goto a
aq:
	dq = m.G4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetObject(m, dr, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto j
ar:
	J = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, q, i, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J == 0 {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	r = J
	a1 = cR
	goto at
au:
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a2 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + 1
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto P
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	E = K
	y = ag
	a6 = 1
	a7 = b + 8
	goto av
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bj + 1
aK:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + 1
aL:
	cV = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	j = aj
	k = cV
	goto az
aA:
	cZ = m.Env.PyObject_GetAttr(m, ak, bl)
	a = m.M
	g = cZ
	goto aB
aE:
	dk = m.G1
	dl = m.Env.Py_EnterRecursiveCall(m, dk+19140)
	a = m.M
	if dl != 0 {
		goto Q
	}
	bU = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, e, bC, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		B = bU
		goto L
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm != 0 {
		goto Q
	}
	dn = m.G1
	do = m.G12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, dp, dn+55227)
	a = m.M
Q:
	B = 0
	goto L
J:
	bE = m.G1
	Fn13203(m, bE+27531, 187, bE+2479)
	a = m.M
	Fn13334(m, l1, b+28, b+20, b+24)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	A = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if A == 0 {
		u = z
		goto r
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c6)+64))
	if bF != 0 {
		goto aM
	}
	c7 = m.Env.PyObject_Call(m, e, A, int32(0))
	a = m.M
	h = c7
R:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		goto S
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto T
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if h == 0 {
		u = z
		goto r
	}
	de = m.G31
	if h == de {
		goto U
	}
	df = m.G30
	if h == df {
		goto U
	}
	dg = m.G5
	if h != dg {
		goto aN
	}
U:
	dh = m.G31
	ao = base.B2i32(h == dh)
aO:
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if ao < 0 {
		u = z
		goto r
	}
	if ao != 0 {
		goto aH
	}
	dj = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, dj, am, z, an)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	u = N
r:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = t
	if O == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	P = 186
	if k == 0 {
		c = P
		d = u
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bS {
		c = P
		d = u
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		c = P
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = P
	d = u
	goto a
aD:
	al = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = al
aQ:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto k
aP:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp
	goto aQ
aM:
	c8 = m.G1
	c9 = m.Env.Py_EnterRecursiveCall(m, c8+19140)
	a = m.M
	if c9 != 0 {
		goto W
	}
	bG = m.T0[bF].(func(*base.Module, int32, int32, int32) int32)(m, e, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		h = bG
		goto R
	}
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da != 0 {
		goto W
	}
	db = m.G1
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+55227)
	a = m.M
W:
	h = 0
	goto R
aN:
	di = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ao = di
	goto aO
aF:
	dy = Fn13368(m, v)
	a = m.M
	G = dy
	goto O
aG:
	dx = Fn13367(m, v)
	a = m.M
	G = dx
	goto O
	goto D
}
func Fn13399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b9, b, ca, Z, aa, ax, cb, ay, cc, o, K, cd, ce, cf, L int32
	var az, k, ab, cg, aA, ch, aB, ci, N, cj, ck, cl, aC, aD, cm, g int32
	var cn, aE, aF, p, co, aG, aH, aI, f, cp, aJ, aK, q, aL, aM, aN int32
	var O, cq, r, aO, cr, P, ac, aP, aQ, aR, aS, z, v, aT, aU, aV int32
	var A, aW, aX, aY, aZ, a0, a1, a2, a3, a4, B, cs, ad, s, ct, a5 int32
	var ae, a6, af, a7, cu, Q, t, u, cv, a8, cw, a9, cx, cy, d, ba int32
	var bb, cz, ag, cA, C, bc, bd, cB, cC, cD, be, ah, bf, c, D, cE int32
	var bg, cF, cG, cH, ai, cI, cJ, bh, cK, cL, bi, cM, R, aj, bj, bk int32
	var bl, bm, E, cN, bn, ak, al, am, cO, cP, an, bo, cQ, ao, cR, cS int32
	var bp, cT, cU, cV, cW, cX, cY, cZ, c0, bq, c1, c2, br, c3, c4, c5 int32
	var c6, c7, c8, bs, c9, da, db, dc, dd, de, ap, bt, bu, df, dg, dh int32
	var di, aq, ar, dj, dk, w, bv, e, bw, bx, by, bz, bA, S, as, bB int32
	var bC, bD, bE, bF, bG, dl, bH, dm, bI, dn, do, dp, bJ, dq, dr, ds int32
	var dt, x, bK, bL, bM, bN, T, bO, du, bP, y, at, au, F, i, bQ int32
	var bR, bS, bT, dv, dw, dx, dy, dz, av, bU, bV, dA, U, V, bW, bX int32
	var bY, l, W, bZ, b0, n, X, b1, b2, b3, b4, b5, h, j, Y, b6 int32
	var b7, b8, G, H int32
	var dB int64
	var dC, dD, I, J float64
	_, _ = cf, cl
	aw = 0
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ca = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dB
	if l3 == aw {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto d
	}
	if Z == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 63147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 122975
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, N+122397, b)
	a = m.M
d:
	b8 = m.G1
	Fn13203(m, b8+63066, 383, b8+2479)
	a = m.M
	G = b
	H = 0
g:
	m.G0 = G + 80
	return H
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g != 0 {
		goto Q
	}
	n = 0
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	b5 = m.G1
	Fn13203(m, b5+63066, 385, b5+2479)
	a = m.M
	h = b
	j = 0
e:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if Y == 0 {
		G = h
		H = j
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b6 {
		G = h
		H = j
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b7
	if b7 != 0 {
		G = h
		H = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	G = h
	H = j
	goto g
R:
	cm = m.Env.PyObject_GetAttr(m, k, aA)
	a = m.M
	g = cm
	goto y
S:
	if o == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
l:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	cg = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[132])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aB == ab {
		goto R
	}
	ci = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, k, aA)
	a = m.M
	g = ci
	goto y
w:
	if l2 != 1 {
		goto P
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	k = L
	goto l
x:
	cb = m.G1
	ay = 0
	cc = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, Z, cb+63147, ay)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cc < ay {
		goto S
	}
	if l2 != 0 {
		k = o
		goto l
	}
	if o != 0 {
		k = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 63147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 122975
	cd = m.G10
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, K+122397, b+32)
	a = m.M
	goto d
O:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	goto x
Q:
	cn = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[133])))
	p = m.Env.X_PyType_Lookup(m, aE, aF)
	a = m.M
	if p == 0 {
		goto V
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if aG != 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		f = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
	f = p
z:
	cp = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[134])))
	q = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if q == 0 {
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+136))
	if aM != 0 {
		goto Y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aN + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	aO = aL
aa:
	cr = m.G43
	if aO == cr {
		goto ab
	}
	z = r
	v = 0
	aT = b + 60
	aU = -2147483648
ac:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	A = Fn13193(m, z, aT, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if v == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if A == a0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ad = cs
ad:
	s = *(*int32)(unsafe.Add(a, uint32(ad)))
	if s == 0 {
		goto ae
	}
	ct = m.G5
	if s != ct {
		goto af
	}
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if a5 != 0 {
		ad = a5
		goto ad
	}
	ae = 0
	Q = ae
	t = ae
	u = ae
ag:
	cv = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[138])))
	cw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if a9 == 0 {
		goto ah
	}
	cx = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, k, a8)
	a = m.M
	d = cx
ai:
	ba = 0
	if d == ba {
		T = ba
		goto i
	}
	bb = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[139])))
	ag = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[140])))
	cA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ag, cA)
	a = m.M
	if C == 0 {
		goto aj
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bc + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = C
al:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G35
	if D != cE {
		goto am
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G35
	if bg != cF {
		goto an
	}
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dD = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cG = m.G31
	if base.F64_ne(dD, dC) != 0 {
		goto b
	}
	e = cG
a:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto E
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = Q
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	if S == as {
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto o
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto p
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	dl = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[136])))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(dm)+64))
	if bI != 0 {
		goto ao
	}
	dn = m.Env.PyObject_Call(m, f, bH, int32(0))
	a = m.M
	x = dn
F:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto G
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	if x == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		h = b
		j = e
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		h = b
		j = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = b
	j = e
	goto e
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		n = l
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		n = l
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		n = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	n = l
	goto h
i:
	Fn13174(m, d)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	Fn13174(m, T)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13174(m, du)
	a = m.M
	bP = m.G1
	Fn13203(m, bP+63066, 386, bP+2479)
	a = m.M
	Fn13334(m, B, b+68, b+72, b+76)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	F = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if F == bO {
		V = y
		goto s
	}
	i = Fn13200(m, f, F)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bS {
		goto I
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bT
	if bT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	if i == 0 {
		V = y
		goto s
	}
	dv = m.G31
	if i == dv {
		goto J
	}
	dw = m.G30
	if i == dw {
		goto J
	}
	dx = m.G5
	if i != dx {
		goto ap
	}
J:
	dy = m.G31
	av = base.B2i32(i == dy)
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if av < 0 {
		V = y
		goto s
	}
	if av != 0 {
		goto ar
	}
	dA = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, dA, y, at, au)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
s:
	Fn13335(m, B, t, Q, u)
	a = m.M
	l = V
	goto f
r:
	l = 0
	goto f
t:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		e = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
	e = w
	goto a
u:
	dk = m.G30
	w = dk
	goto t
v:
	dj = m.G31
	if ar == 0 {
		w = dj
		goto t
	}
	goto u
c:
	aq = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	if aq != 0 {
		e = aq
		goto a
	}
	T = c
	goto i
as:
	dh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = dh - di
	goto v
V:
	df = m.G4
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	m.Env.PyErr_SetObject(m, dg, aF)
	a = m.M
	goto r
W:
	aI = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, p, g, aE)
	a = m.M
	if aI == 0 {
		goto r
	}
	f = aI
	goto z
n:
	ap = 0
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		l = ap
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		l = ap
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = ap
	goto f
X:
	dd = m.G4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	m.Env.PyErr_SetObject(m, de, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
Y:
	O = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, q, g, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	if O == 0 {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	r = O
	aO = cq
	goto aa
ab:
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aP {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP + 1
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto L
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	z = P
	v = ac
	aT = b + 56
	aU = 1
	goto ac
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a6 + 1
av:
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a7 + 1
aw:
	cu = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	Q = s
	t = af
	u = cu
	goto ag
ah:
	cy = m.Env.PyObject_GetAttr(m, k, a8)
	a = m.M
	d = cy
	goto ai
aj:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto M
	}
	cB = m.G11
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, bd, cC)
	a = m.M
	if cD != 0 {
		goto ax
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	T = be
	goto i
M:
	ah = Fn13206(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bf = 0
	if ah == bf {
		T = bf
		goto i
	}
	c = ah
	goto al
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ay:
	cU = m.G17
	if D != cU {
		goto az
	}
	cV = m.G31
	if d == c {
		e = cV
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cX = m.G17
	if cW != cX {
		goto c
	}
	cY = m.G30
	cZ = m.G31
	c0 = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if c0 != 0 {
		goto aA
	}
	bq = cY
aB:
	e = bq
	goto a
b:
	cT = m.G30
	e = cT
	goto a
am:
	cK = m.G36
	if D != cK {
		goto ay
	}
	cL = m.G31
	if d == c {
		e = cL
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G36
	if bi != cM {
		goto aC
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != aj {
		goto aD
	}
	E = int32(uint32(R) >> 3)
aE:
	cN = m.G31
	if E == 0 {
		w = cN
		goto t
	}
	if E == 1 {
		goto as
	}
	bn = E<<2 + 8
	ak = d + bn
	al = E
	am = c + bn
aF:
	cO = *(*int32)(unsafe.Add(a, uint32(ak)))
	cP = *(*int32)(unsafe.Add(a, uint32(am)))
	an = cO - cP
	if uint32(al) < 2 {
		ar = an
		goto v
	}
	bo = -4
	if an == 0 {
		ak = ak + bo
		al = al + -1
		am = am + bo
		goto aF
	}
	ar = an
	goto v
an:
	cH = m.G36
	if bg != cH {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ai) {
		goto aG
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = m.G31
	if base.F64_ne(I, base.F64_convert_i32_s(cI*(1-ai&3))) != 0 {
		goto b
	}
	e = cJ
	goto a
aG:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto b
	}
	bh = ai & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aH
	}
	if 1 < uint32(bh) {
		goto b
	}
	if base.F64_lt(I, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aH:
	if bh == 0 {
		goto b
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aC:
	cQ = m.G35
	if bi != cQ {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ao) {
		goto aI
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = m.G31
	if base.F64_ne(J, base.F64_convert_i32_s(cR*(1-ao&3))) != 0 {
		goto b
	}
	e = cS
	goto a
aD:
	bj = 3
	bk = R & bj
	if bk != aj&bj {
		goto u
	}
	bl = 3
	bm = int32(uint32(R) >> (uint(bl) % 32))
	if base.B2i32(bm-int32(uint32(aj)>>(uint(bl)%32)) != 0)&base.B2i32(bk != 1) != 0 {
		goto u
	}
	E = bm
	goto aE
aI:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(J)<<1) {
		goto b
	}
	bp = ao & 3
	if base.F64_ge(J, float64(0)) == 0 {
		goto aJ
	}
	if 1 < uint32(bp) {
		goto b
	}
	if base.F64_lt(J, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
aJ:
	if bp == 0 {
		goto b
	}
	if base.F64_gt(J, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
az:
	c1 = m.G37
	if D != c1 {
		goto aK
	}
	c2 = m.G31
	if d == c {
		e = c2
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G37
	if br != c3 {
		goto aL
	}
	c4 = Fn13400(m, d, c)
	a = m.M
	e = c4
	goto a
aA:
	bq = cZ
	goto aB
aK:
	c7 = m.G38
	if D != c7 {
		goto c
	}
	c8 = m.G31
	if d == c {
		e = c8
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G38
	if bs != c9 {
		goto aM
	}
	da = Fn13402(m, d, c)
	a = m.M
	e = da
	goto a
aL:
	c5 = m.G38
	if br != c5 {
		goto c
	}
	c6 = Fn13401(m, d, c)
	a = m.M
	e = c6
	goto a
aM:
	db = m.G37
	if bs != db {
		goto c
	}
	dc = Fn13403(m, d, c)
	a = m.M
	e = dc
	goto a
ao:
	do = m.G1
	dp = m.Env.Py_EnterRecursiveCall(m, do+19140)
	a = m.M
	if dp != 0 {
		goto N
	}
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, f, bH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bJ != 0 {
		x = bJ
		goto F
	}
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq != 0 {
		goto N
	}
	dr = m.G1
	ds = m.G12
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	m.Env.PyErr_SetString(m, dt, dr+55227)
	a = m.M
N:
	x = 0
	goto F
ar:
	Fn13174(m, y)
	a = m.M
	Fn13174(m, at)
	a = m.M
	Fn13174(m, au)
	a = m.M
	Fn13335(m, B, t, Q, u)
	a = m.M
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		h = b
		j = bW
		goto e
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	h = b
	j = bY
	goto e
ap:
	dz = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	av = dz
	goto aq
}
func Fn13631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aO, cr, S, aP, an, aQ, ao, aR, cs, ct, ap, aS, aq, aT int32
	var T, cu, cv, cw, cx, cy, aU, ar, as, aV, cz, aW, aX, at, s, t int32
	var cA, cB, cC, cD, aY, i, U, au, B, cE, av, k, cF, aZ, aw, a0 int32
	var ax, a1, cG, l, n, o, a2, cH, ay, cI, C, a3, a4, cJ, cK, cL int32
	var a5, g, a6, a7, a8, a9, cM, cN, cO, cP, c, ba, bb, az, bc, bd int32
	var be, bf, bg, bh, bi, cQ, aA, cR, D, bj, bk, bl, cS, cT, cU, bm int32
	var V, cV, E, aB, bn, cW, cX, bo, cY, aC, cZ, F, bp, bq, br, c0 int32
	var c1, c2, bs, W, c3, G, aD, bt, bu, c4, c5, u, v, bv, bw, aE int32
	var aF, bx, by, p, X, H, Y, c6, c7, w, bz, bA, bB, bC, bD, bE int32
	var bF, c8, aG, c9, I, bG, bH, bI, da, db, dc, bJ, Z, dd, J, aH int32
	var bK, bL, de, aI, df, K, bM, bN, dg, dh, di, bO, aJ, aK, bP, x int32
	var aL, dj, dk, y, bQ, bR, bS, bT, bU, bV, bW, bX, aa, dl, dm, dn int32
	var bY, aM, ab, do, dp, dq, bZ, z, dr, ds, L, b0, b1, N, dt, du int32
	var O, b2, b3, b4, b5, h, ac, P, ad, b6, b7, d, e, f, ae, b8 int32
	var b9, A, q, j, af, ca, cb, cc, cd, ce, aN, ag, ah, cf, cg, r int32
	var ai, ch, ci, aj, cj, ck, Q, ak, dv, dw, dx, al, cl, cm, am, cn int32
	var co, cp, R int32
	var dy int64
	_, _ = cw, dx
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aO = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	dy = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dy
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
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 84721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 30144
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, T+122397, b)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
i:
	cp = m.G1
	Fn13562(m, cp+84684, 94, cp+2073)
	a = m.M
	R = 0
g:
	m.G0 = b + 96
	return R
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 84721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak + 30144
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ak+122397, b+32)
	a = m.M
	goto e
Z:
	Q = s + 2
	goto c
aa:
	Q = s + 3
	goto c
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(B)+92))
	av = cE
ab:
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	if k == 0 {
		goto ac
	}
	cF = m.G5
	if k != cF {
		goto ad
	}
ac:
	aZ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aZ != 0 {
		av = aZ
		goto ab
	}
	aw = 0
	l = aw
	n = aw
	o = aw
ae:
	a2 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[143])))
	ay = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	cI = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ay, cI)
	a = m.M
	if C == 0 {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		g = C
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a3 + 1
	g = C
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if a8 == 0 {
		goto x
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		goto x
	}
	cM = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	c = cM
y:
	if c == 0 {
		bX = g
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	if n == az {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[143])))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[145])))
	cR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aA, cR)
	a = m.M
	if D == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if bj < 1073741824 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c == D {
		goto m
	}
B:
	bo = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[143])))
	aC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[146])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aC, cZ)
	a = m.M
	if F == 0 {
		goto ai
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if bp < 1073741824 {
		goto aj
	}
	if c == F {
		goto n
	}
C:
	bF = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[143])))
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[147])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, c8, aG, c9)
	a = m.M
	if I == 0 {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if bG < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c == I {
		goto o
	}
D:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	x = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto am
	}
	A = 107
	q = c
	j = bP
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cc {
		goto q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cd
	if cd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ce = m.G1
	Fn13562(m, ce+84684, A, ce+2073)
	a = m.M
	aN = 0
	if q == aN {
		r = aN
		goto r
	}
	ag = aN
	ah = q
an:
	cf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cf {
		r = ag
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cg
	if cg != 0 {
		r = ag
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	r = ag
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj == 0 {
		R = r
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		R = r
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		R = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = r
	goto g
E:
	aU = (2 - l2) & 3
	if aU == 0 {
		at = l2
		goto ao
	}
	ar = l2
	as = b + 72 + l2<<2
	aV = aU
ap:
	cz = *(*int32)(unsafe.Add(a, uint32(as)))
	if cz == 0 {
		Q = ar
		goto c
	}
	aW = ar + 1
	aX = aV + -1
	if aX != 0 {
		ar = aW
		as = as + 4
		aV = aX
		goto ap
	}
	at = aW
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = at
	t = b + 72 + at<<2
aq:
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA == 0 {
		Q = s
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cB != 0 {
		goto ar
	}
	Q = s + 1
	goto c
W:
	cx = m.G1
	cy = Fn13605(m, l3, aP, b+56, b+72, l2, S, cx+84721)
	a = m.M
	if cy < 0 {
		goto e
	}
	goto E
u:
	if l2 != 2 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto h
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	cs = m.G1
	ct = Fn13605(m, l3, aP, b+56, b+72, l2, S, cs+84721)
	a = m.M
	if ct < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
X:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	goto v
ar:
	cC = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cC == 0 {
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cD == 0 {
		goto aa
	}
	aY = s + 4
	if aY != 2 {
		s = aY
		t = t + 16
		goto aq
	}
	goto h
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a0 + 1
aw:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a1 + 1
ax:
	cG = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	n = ax
	o = cG
	goto ae
a:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		A = d
		q = e
		j = f
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b8 {
		A = d
		q = e
		j = f
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b9
	if b9 != 0 {
		A = d
		q = e
		j = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	A = d
	q = e
	j = f
	goto d
z:
	Fn13546(m, bX)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	dl = m.G54
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = Fn13623(m, B, dm)
	a = m.M
	if dn != 0 {
		goto ay
	}
	Fn13624(m, B, n, l, o)
	a = m.M
	bY = 0
	d = 96
	e = bY
	f = bY
	goto a
af:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto az
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, a4, cK)
	a = m.M
	if cL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a5 = Fn13568(m, ay)
	a = m.M
	if a5 != 0 {
		g = a5
		goto w
	}
aA:
	bX = 0
	goto z
x:
	if a7 == 0 {
		goto aB
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if cN != 0 {
		cO = Fn13621(m, g, U)
		a = m.M
		c = cO
		goto y
	}
aB:
	cP = Fn13622(m, g, U)
	a = m.M
	c = cP
	goto y
m:
	cW = m.G57
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	Fn13611(m, cX)
	a = m.M
	d = 101
	e = c
	f = 0
	goto a
F:
	if 1073741823 < aB {
		goto G
	}
	bn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != E {
		goto B
	}
	goto m
ag:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto H
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, bl, cT)
	a = m.M
	if cU != 0 {
		goto aC
	}
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	d = 99
	e = c
	f = bm
	goto a
ah:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	E = D
	aB = bk
	goto F
H:
	V = Fn13568(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	if V != 0 {
		goto aD
	}
	d = 99
	e = c
	f = 0
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	E = V
	aB = cV
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != E {
		goto B
	}
	goto m
n:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bu + 1
aE:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c5 = m.G43
	if c4 == c5 {
		goto aF
	}
	p = i
	X = -2147483647
	H = 0
	Y = b + 60
t:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	w = Fn13558(m, p, Y, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	Fn13546(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if w != 0 {
		goto aG
	}
	A = 103
	q = c
	j = bB
	goto d
J:
	if 1073741823 < aD {
		goto K
	}
	bt = aD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	if c != G {
		goto C
	}
	goto n
ai:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto L
	}
	c0 = m.G11
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, br, c1)
	a = m.M
	if c2 != 0 {
		goto aH
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	d = 102
	e = c
	f = bs
	goto a
aj:
	bq = bp + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	G = F
	aD = bq
	goto J
L:
	W = Fn13568(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	if W != 0 {
		goto aI
	}
	d = 102
	e = c
	f = 0
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)))
	G = W
	aD = c3
	goto J
K:
	if c != G {
		goto C
	}
	goto n
aF:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bv + 1
aJ:
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bw + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	aE = 2
	aF = b + 56
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		p = v
		X = aE
		H = u
		Y = aF
		goto t
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		p = v
		X = aE
		H = u
		Y = aF
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = v
	X = aE
	H = u
	Y = aF
	goto t
aG:
	Fn13611(m, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	d = 103
	e = c
	f = bE
	goto a
o:
	bL = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[143])))
	aI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[147])))
	df = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, de, aI, df)
	a = m.M
	if K == 0 {
		goto aL
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bM {
		aK = K
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bM + 1
	aK = K
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ag = aK
	ah = c
	goto an
O:
	if 1073741823 < aH {
		goto P
	}
	bK = aH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != J {
		goto D
	}
	goto o
ak:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto Q
	}
	da = m.G11
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bI, db)
	a = m.M
	if dc != 0 {
		goto aM
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	d = 104
	e = c
	f = bJ
	goto a
al:
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	J = I
	aH = bH
	goto O
Q:
	Z = Fn13568(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z != 0 {
		goto aN
	}
	d = 104
	e = c
	f = 0
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(Z)))
	J = Z
	aH = dd
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if c != J {
		goto D
	}
	goto o
aL:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto R
	}
	dg = m.G11
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bN, dh)
	a = m.M
	if di != 0 {
		goto aO
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	d = 105
	e = c
	f = bO
	goto a
R:
	aJ = Fn13568(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	if aJ != 0 {
		aK = aJ
		goto N
	}
	d = 105
	e = c
	f = 0
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
am:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	dj = m.G57
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	y = Fn13558(m, dk, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	bT = 107
	if y == bS {
		d = bT
		e = c
		f = aL
		goto a
	}
	Fn13611(m, y)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto T
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	d = bT
	e = c
	f = bW
	goto a
ay:
	aM = m.G1
	Fn13562(m, aM+84684, 96, aM+2073)
	a = m.M
	Fn13625(m, B, b+88, b+92, b+84)
	a = m.M
	ab = m.Env.PyObject_Repr(m, U)
	a = m.M
	if ab == 0 {
		h = aa
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[149])))
	dp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dq = m.G17
	if dp == dq {
		z = ab
		goto aP
	}
	bZ = Fn13626(m, ab, do)
	a = m.M
	if bZ == 0 {
		h = aa
		goto b
	}
	z = bZ
aP:
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[150])))
	L = m.Env.PyUnicode_Concat(m, ds, z)
	a = m.M
	if L != 0 {
		goto aQ
	}
	h = z
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn13624(m, B, n, l, o)
	a = m.M
	P = 0
	ad = 98
	if ac == P {
		d = ad
		e = P
		f = h
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		d = ad
		e = P
		f = h
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		d = ad
		e = P
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = ad
	e = P
	f = h
	goto a
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto U
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	dt = m.G57
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	O = Fn13558(m, du, b+60, -2147483647)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto V
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	if O == 0 {
		h = N
		goto b
	}
	Fn13611(m, O)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		h = N
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		h = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = N
	goto b
}
