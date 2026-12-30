//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p79"
	"unsafe"
)

func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, aE, cp, R, aF, ai, aG, aj, aH, cq, cr, ak, aI, al, aJ int32
	var S, cs, ct, cu, cv, cw, aK, am, an, aL, cx, aM, aN, ao, x, y int32
	var cy, cz, cA, cB, aO, k, cC, aP, T, cD, ap, s, cE, aQ, aq, aR int32
	var ar, aS, cF, z, e, f, aT, cG, as, cH, D, aU, aV, cI, cJ, cK int32
	var aW, d, aX, aY, cL, cM, c, aZ, a0, a1, a2, a3, a4, a5, cN, cO int32
	var cP, cQ, A, a6, a7, a8, a9, at, ba, bb, bc, bd, be, bf, au, av int32
	var bg, bh, bi, bj, bk, g, bl, cR, U, t, l, cS, bm, cT, cU, cV int32
	var cW, cX, aw, bn, bo, ax, cY, bp, ay, bq, cZ, c0, az, V, c1, aA int32
	var c2, E, br, bs, c3, c4, c5, bt, h, c6, bu, c7, bv, c8, c9, i int32
	var F, bw, bx, da, db, aB, aC, by, bz, bA, bB, B, bC, u, bD, dc int32
	var v, bE, G, bF, bG, bH, bI, bJ, bK, W, bL, bM, bN, bO, bP, n int32
	var o, bQ, bR, bS, H, I, J, K, bT, X, bU, bV, bW, bX, bY, bZ int32
	var L, Y, b0, b1, p, q, C, r, N, Z, b2, b3, aa, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, aD, ab, ac, cd, ce, w, j, ad, cf, cg int32
	var ae, ch, ci, O, af, dd, de, df, ag, cj, ck, ah, cl, cm, cn, P int32
	var Q int32
	var dg int64
	_, _ = cu, df
	co = m.G0
	b = co - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aE = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	dg = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto d
	}
	if R == 0 {
		goto z
	}
	aF = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto A
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 30345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 18628
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, S+88888, b)
	a = m.M
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cn = m.G1
	Fn363(m, cn+30318, 1145, cn+1587)
	a = m.M
	P = 0
	Q = b
f:
	m.G0 = Q + 96
	return P
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto e
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 30345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 18628
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, af+88888, b+32)
	a = m.M
	goto d
V:
	O = x + 2
	goto b
W:
	O = x + 3
	goto b
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	T = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(T)+92))
	ap = cD
X:
	s = *(*int32)(unsafe.Add(a, uint32(ap)))
	if s == 0 {
		goto Y
	}
	cE = m.G5
	if s != cE {
		goto Z
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aQ != 0 {
		ap = aQ
		goto X
	}
	aq = 0
	z = aq
	e = aq
	f = aq
aa:
	aT = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[3])))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cG, as, cH)
	a = m.M
	if D == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	d = D
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aX + 1
ae:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	if c == a1 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	if a4 == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto D
	}
	cN = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	A = cN
E:
	if A == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	if e == at {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	au = m.Env.PyNumber_TrueDivide(m, cC, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto af
	}
	av = 0
	p = av
	q = av
	C = A
	r = av
	N = 1151
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Z == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b3
	if b3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		goto q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if p == 0 {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	cc = m.G1
	Fn363(m, cc+30318, N, cc+1587)
	a = m.M
	aD = 0
	if C == aD {
		w = aD
		j = b
		goto s
	}
	ab = aD
	ac = C
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		w = ab
		j = b
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce
	if ce != 0 {
		w = ab
		j = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	w = ab
	j = b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if ad == 0 {
		goto t
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		goto t
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if ae == 0 {
		P = w
		Q = j
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		P = w
		Q = j
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		P = w
		Q = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	P = w
	Q = j
	goto f
H:
	aK = (2 - l2) & 3
	if aK == 0 {
		ao = l2
		goto ah
	}
	am = l2
	an = b + 72 + l2<<2
	aL = aK
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cx == 0 {
		O = am
		goto b
	}
	aM = am + 1
	aN = aL + -1
	if aN != 0 {
		am = aM
		an = an + 4
		aL = aN
		goto ai
	}
	ao = aM
ah:
	if uint32(l2+1) < 3 {
		goto g
	}
	x = ao
	y = b + 72 + ao<<2
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if cy == 0 {
		O = x
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cz != 0 {
		goto ak
	}
	O = x + 1
	goto b
S:
	cv = m.G1
	cw = Fn574(m, l3, aF, b+56, b+72, l2, R, cv+30345)
	a = m.M
	if cw < 0 {
		goto d
	}
	goto H
z:
	if l2 != 2 {
		goto U
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aI {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aJ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	goto g
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aH {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aH + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	cq = m.G1
	cr = Fn574(m, l3, aF, b+56, b+72, l2, R, cq+30345)
	a = m.M
	if cr < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto H
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	goto A
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cA == 0 {
		goto V
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cB == 0 {
		goto W
	}
	aO = x + 4
	if aO != 2 {
		x = aO
		y = y + 16
		goto aj
	}
	goto g
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aR + 1
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aS + 1
aq:
	cF = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	z = s
	e = ar
	f = cF
	goto aa
c:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(T)+88))
	cR = m.G46
	U = 1147
	if bl == g {
		n = g
		o = U
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cR)))
	if t == l {
		goto u
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cS)+84))
	if bm&67108864 == 0 {
		goto ar
	}
	cT = Fn642(m, t, l)
	a = m.M
	az = cT
I:
	if az == 0 {
		n = g
		o = U
		goto a
	}
u:
	V = m.G1
	Fn363(m, V+30318, 1147, V+1587)
	a = m.M
	Fn587(m, T, b+84, b+88, b+92)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aA, c2)
	a = m.M
	if E == 0 {
		goto as
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		h = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = br + 1
	h = E
J:
	c6 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bv == 0 {
		goto at
	}
	c8 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, h, bu)
	a = m.M
	i = c8
au:
	F = 1149
	if i == 0 {
		bQ = h
		bR = g
		bS = F
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	db = m.G28
	if da == db {
		goto av
	}
	B = i
	bC = -2147483648
	u = 0
	bD = b + 60
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	dc = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[7])))
	if v == 0 {
		bL = B
		bM = u
		goto ax
	}
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bE + 1
ay:
	G = m.Env.PyObject_Vectorcall(m, B, bD, bC, v)
	a = m.M
	if u == 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	W = 0
	if G != 0 {
		goto az
	}
	bL = 0
	bM = W
ax:
	H = bL
	I = 0
	J = bM
	K = F
aA:
	bT = *(*int32)(unsafe.Add(a, uint32(T)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = z
	if X == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	L = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == L {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		p = H
		q = I
		C = L
		r = J
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	p = H
	q = I
	C = L
	r = J
	N = K
	goto h
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ab = au
	ac = A
	goto ag
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto c
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto aB
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aV, cJ)
	a = m.M
	if cK == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	aW = Fn366(m, as)
	a = m.M
	if aW == 0 {
		goto O
	}
	d = aW
	goto ad
C:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto P
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi
	if c == bi {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto c
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
D:
	if a3 == 0 {
		goto aC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if cO != 0 {
		cP = Fn367(m, d, c)
		a = m.M
		A = cP
		goto E
	}
aC:
	cQ = Fn368(m, d, c)
	a = m.M
	A = cQ
	goto E
K:
	H = 0
	I = bQ
	J = bR
	K = bS
	goto aA
a:
	bQ = 0
	bR = n
	bS = o
	goto K
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if -1 < cV {
		goto i
	}
	if -1 < bm {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cW&1073741824 == 0 {
		goto i
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if cX&64 == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if aw == 0 {
		goto aD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if bn < 1 {
		n = g
		o = U
		goto a
	}
	bo = bn
	ax = aw + 16
aE:
	cY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cY == l {
		goto u
	}
	bp = bo + -1
	if bp == 0 {
		n = g
		o = U
		goto a
	}
	bo = bp
	ax = ax + 4
	goto aE
i:
	c0 = m.Env.PyErr_GivenExceptionMatches(m, t, l)
	a = m.M
	az = c0
	goto I
aD:
	ay = t
aF:
	if ay == 0 {
		goto aG
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	if bq != l {
		ay = bq
		goto aF
	}
	goto u
aG:
	cZ = m.G18
	az = base.B2i32(l == cZ)
	goto I
Q:
	n = g
	o = 1149
	goto a
as:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aH
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bs, c4)
	a = m.M
	if c5 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bt = Fn366(m, aA)
	a = m.M
	if bt == 0 {
		goto Q
	}
	h = bt
	goto J
at:
	c9 = m.Env.PyObject_GetAttr(m, h, bu)
	a = m.M
	i = c9
	goto au
av:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
aI:
	bz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bz {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz + 1
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	B = aB
	bC = 1
	u = aC
	bD = b + 56
	goto aw
az:
	bN = 0
	Fn404(m, G, bN, bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bO {
		n = W
		o = F
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bP
	if bP != 0 {
		n = W
		o = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	n = W
	o = F
	goto a
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bC, b, am, O, P, an, Q, ao, R, bD, bE, ap, bF, v, aq int32
	var w, bG, S, bH, T, ar, U, as, bI, x, at, y, bJ, bK, bL, d int32
	var g, e, au, bM, z, bN, bO, bP, av, bQ, aw, ax, bR, bS, bT, bU int32
	var bV, ay, az, bW, aA, aB, bX, aC, bY, aD, bZ, aE, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, V, ca, p, aF, cb, aG, aH, cc, cd, ce int32
	var aI, cf, aJ, aK, cg, ch, aL, ci, cj, ck, aM, aN, cl, aO, cm, aP int32
	var cn, aQ, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, h, cy, cz, cA int32
	var cB, aR, i, A, aS, aT, cC, l, B, W, X, C, Y, aU, c, q int32
	var cD, aV, cE, cF, cG, Z, cH, cI, cJ, aW, cK, cL, cM, cN, aX, cO int32
	var r, aa, cP, aY, ab, aZ, a0, a1, a2, s, cQ, a3, ac, ad, ae, cR int32
	var cS, af, a4, cT, ag, cU, cV, cW, a5, cX, cY, cZ, c0, c1, c2, a6 int32
	var c3, c4, c5, a7, c6, c7, a8, c8, D, ah, E, c9, da, db, ai, a9 int32
	var dc, F, dd, ba, de, df, dg, dh, di, bb, dj, dk, dl, dm, bc, dn int32
	var do, bd, be, bf, bg, t, dp, bh, bi, dq, dr, j, bj, f, bk, bl int32
	var k, G, bm, bn, H, bo, bp, I, bq, br, bs, J, ds, dt, du, K int32
	var bt, bu, L, bv, bw, N, bx, by, bz, u int32
	var dv, dw int64
	var dx, dy, bA, aj, dz, bB, ak, dA, dB, dC, n, o float64
	_, _, _, _ = bL, b8, cw, du
	al = 0
	bC = m.G0
	b = bC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	dv = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dw
	if l3 == al {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto m
	}
	if O == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 11832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 18628
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, y+88888, b+32)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	bz = m.G1
	Fn956(m, bz+11814, 229, bz+1451)
	a = m.M
	u = 0
h:
	m.G0 = b + 128
	return u
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J + 11832
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J + 18628
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, J+88888, b+64)
	a = m.M
	goto m
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G27
	if au != bM {
		goto L
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G27
	if z != bN {
		goto M
	}
	dx = *(*float64)(unsafe.Add(a, uint32(e)+8))
	dy = *(*float64)(unsafe.Add(a, uint32(g)+8))
	bO = m.Env.PyFloat_FromDouble(m, base.F64_sub(dx, dy))
	a = m.M
	h = bO
e:
	if h == 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G26
	if cy == cz {
		goto N
	}
	cA = m.Env.PyNumber_Absolute(m, h)
	a = m.M
	l = h
	B = cA
B:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == 0 {
		goto O
	}
	X = l
	C = B
	Y = W
P:
	if 1073741823 < Y {
		c = C
		goto p
	}
	aU = Y + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		c = C
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	c = C
p:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G27
	if q != cD {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G27
	if aV != cE {
		goto R
	}
	dB = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = m.G11
	if base.F64_le(dC, dB) == 0 {
		goto c
	}
	f = cF
a:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		k = f
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		k = f
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto r
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto r
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		u = k
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		u = k
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		u = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = k
	goto h
x:
	if l2 != 2 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	bI = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[10])))
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	d = x
	goto i
y:
	R = 0
	bD = m.G1
	bE = Fn1094(m, l3, l1+l2<<2, b+96, R, b+112, l2, O, bD+11832, R)
	a = m.M
	if bE < R {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap != 0 {
		w = ap
		goto V
	}
	bF = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[10])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	w = v
V:
	if 1 < uint32(l2) {
		d = w
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bG == 0 {
		bs = l2
		goto A
	}
	S = l2 + 1
	if S == 2 {
		d = w
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+112+S<<2)))
	if bH == 0 {
		bs = S
		goto A
	}
	d = w
	goto i
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	goto y
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto z
f:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		f = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bj + 1
	f = j
	goto a
C:
	dr = m.G12
	j = dr
	goto f
D:
	dq = m.G11
	if bi < 1 {
		j = dq
		goto f
	}
	goto C
t:
	dp = m.G11
	if t == 0 {
		j = dp
		goto f
	}
	if r&2 != 0 {
		goto Z
	}
	bh = t
aa:
	bi = bh
	goto D
b:
	bg = m.G1
	Fn956(m, bg+11814, 233, bg+1451)
	a = m.M
	k = 0
	goto q
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
d:
	bd = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	if bd != 0 {
		f = bd
		goto a
	}
	goto E
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = dn - do
	goto t
O:
	if 1073741823 < W {
		goto b
	}
	bc = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	if A&2 != 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if aS <= 1073741823 {
		goto ad
	}
	c = i
	goto p
F:
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
	i = e
	A = p
	goto j
L:
	b9 = m.G26
	if au != b9 {
		goto ae
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G26
	if V != ca {
		goto af
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(p) {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(aF) {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aG = cb * (1 - aF&3)
	if aG != 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aH {
		i = e
		A = p
		goto j
	}
	aR = aH
	goto F
M:
	bP = m.G26
	if z != bP {
		goto ai
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(av) {
		goto aj
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = bQ * (1 - av&3)
	if aw != 0 {
		goto ak
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
al:
	bR = m.Env.PyNumber_Absolute(m, e)
	a = m.M
	l = e
	B = bR
	goto B
ai:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if bU&1 == 0 {
		goto u
	}
	bV = m.G27
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+48))
	if ay == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if az == 0 {
		goto u
	}
	bW = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = bW
	goto e
v:
	dz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bT = m.Env.PyFloat_FromDouble(m, base.F64_sub(dz, aj))
	a = m.M
	h = bT
	goto e
aj:
	bA = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(bA, float64(-1)) != 0 {
		aj = bA
		goto v
	}
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto b
	}
	aj = float64(-1)
	goto v
ak:
	aj = base.F64_convert_i32_s(aw)
	goto v
u:
	aA = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if aA == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto k
	}
	bX = m.G43
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if bX != aC {
		h = aC
		goto e
	}
	bY = m.G43
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aD {
		goto k
	}
	bZ = m.G43
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aE
	if aE != 0 {
		goto k
	}
	b0 = m.G43
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	b6 = m.G13
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+89279, b)
	a = m.M
	goto b
ae:
	cx = m.Env.PyNumber_Subtract(m, e, g)
	a = m.M
	h = cx
	goto e
w:
	aM = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if aM == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto l
	}
	cl = m.G43
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	if cl != aO {
		h = aO
		goto e
	}
	cm = m.G43
	aP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aP {
		goto l
	}
	cn = m.G43
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aQ
	if aQ != 0 {
		goto l
	}
	co = m.G43
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	cp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cq
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	cu = m.G13
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+89279, b+16)
	a = m.M
	goto b
af:
	ch = m.G27
	if V != ch {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(aL) {
		goto am
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = base.F64_convert_i32_s(ci * (1 - aL&3))
H:
	dA = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ck = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, dA))
	a = m.M
	h = ck
	goto e
G:
	cf = m.G26
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)+48))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK == 0 {
		goto w
	}
	cg = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, g)
	a = m.M
	h = cg
	goto e
ag:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ce&1 == 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI < 1073741824 {
		aR = aI
		goto F
	}
	i = e
	A = p
	goto j
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = m.Env.PyLong_FromSsize_t(m, cc*(1-p&3)-aG)
	a = m.M
	h = cd
	goto e
am:
	bB = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(bB, float64(-1)) != 0 {
		ak = bB
		goto H
	}
	cj = m.Env.PyErr_Occurred(m)
	a = m.M
	if cj != 0 {
		goto b
	}
	ak = float64(-1)
	goto H
N:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = h
	A = cB
	goto j
ac:
	cC = Fn1125(m, i)
	a = m.M
	l = i
	B = cC
	goto B
ad:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	X = i
	C = i
	Y = aT
	goto P
an:
	dh = m.G41
	if q != dh {
		goto d
	}
	di = m.G11
	if c == d {
		f = di
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G41
	if bb != dj {
		goto ao
	}
	dk = Fn1127(m, c, d)
	a = m.M
	f = dk
	goto a
ap:
	df = m.G41
	if a8 != df {
		goto d
	}
	dg = Fn1126(m, c, d)
	a = m.M
	f = dg
	goto a
c:
	de = m.G12
	f = de
	goto a
Q:
	cM = m.G26
	if q != cM {
		goto aq
	}
	cN = m.G11
	if c == d {
		f = cN
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G26
	if aX != cO {
		goto ar
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != aa {
		goto as
	}
	s = int32(uint32(r) >> 3)
at:
	cQ = m.G11
	if s == 0 {
		j = cQ
		goto f
	}
	if s == 1 {
		goto ab
	}
	a3 = s<<2 + 8
	ac = d + a3
	ad = c + a3
	ae = s
au:
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	af = cR - cS
	if uint32(ae) < 2 {
		t = af
		goto t
	}
	a4 = -4
	if af == 0 {
		ac = ac + a4
		ad = ad + a4
		ae = ae + -1
		goto au
	}
	t = af
	goto t
R:
	cG = m.G26
	if aV != cG {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Z) {
		goto av
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = m.G11
	if base.F64_le(n, base.F64_convert_i32_s(cH*(1-Z&3))) == 0 {
		goto c
	}
	f = cI
	goto a
av:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto aw
	}
	cJ = m.G11
	if base.F64_le(n, float64(0)) == 0 {
		goto c
	}
	f = cJ
	goto a
aw:
	aW = Z & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aW) {
		goto c
	}
	cK = m.G11
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto d
	}
	f = cK
	goto a
ax:
	cL = m.G11
	if aW == 0 {
		f = cL
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	goto c
aq:
	cZ = m.G10
	if q != cZ {
		goto ay
	}
	c0 = m.G11
	if c == d {
		f = c0
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G10
	if c1 != c2 {
		goto d
	}
	a6 = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if a6 != -1 {
		goto az
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		goto E
	}
az:
	c4 = m.G12
	c5 = m.G11
	if a6 < 1 {
		goto aA
	}
	a7 = c4
aB:
	f = a7
	goto a
ar:
	cT = m.G27
	if aX != cT {
		goto d
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ag) {
		goto aC
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = m.G11
	if base.F64_ge(o, base.F64_convert_i32_s(cU*(1-ag&3))) == 0 {
		goto c
	}
	f = cV
	goto a
as:
	cP = m.G11
	aY = 3
	ab = r & aY
	aZ = aa & aY
	if uint32(aZ) < uint32(ab) {
		j = cP
		goto f
	}
	if uint32(ab) < uint32(aZ) {
		goto C
	}
	a0 = 3
	a1 = int32(uint32(r) >> (uint(a0) % 32))
	a2 = (a1 - int32(uint32(aa)>>(uint(a0)%32))) * (1 - ab)
	if a2 != 0 {
		bi = a2
		goto D
	}
	s = a1
	goto at
aC:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto aD
	}
	cW = m.G11
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	f = cW
	goto a
aD:
	a5 = ag & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto aE
	}
	cX = m.G11
	if 1 < uint32(a5) {
		f = cX
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
aE:
	if a5 == 0 {
		goto c
	}
	cY = m.G11
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	f = cY
	goto a
ay:
	c6 = m.G32
	if q != c6 {
		goto an
	}
	c7 = m.G11
	if c == d {
		f = c7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G32
	if a8 != c8 {
		goto ap
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < ah {
		goto aF
	}
	E = ah
aG:
	if E != 0 {
		goto aH
	}
	c9 = m.G11
	if D != 0 {
		goto c
	}
	f = c9
	goto a
aA:
	a7 = c5
	goto aB
aH:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	ai = da - db
	if E < 2 {
		F = ai
		goto I
	}
	if ai != 0 {
		F = ai
		goto I
	}
	a9 = 16
	dc = m.Env.Memcmp(m, c+a9, d+a9, E)
	a = m.M
	F = dc
I:
	dd = m.G11
	if F != 0 {
		goto aI
	}
	ba = D - ah
aJ:
	if ba < 1 {
		f = dd
		goto a
	}
	goto c
aF:
	E = D
	goto aG
aI:
	ba = F
	goto aJ
ao:
	dl = m.G32
	if bb != dl {
		goto d
	}
	dm = Fn1128(m, c, d)
	a = m.M
	f = dm
	goto a
Z:
	bh = 0 - t
	goto aa
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b2, b, aj, ak, i, X, b3, Y, Z, al, aa, am, an, ao, b4 int32
	var b5, ap, b6, aq, b7, ar, p, as, ab, ac, at, b8, au, av, ad, q int32
	var r, b9, ca, cb, cc, aw, H, ax, cd, ce, cf, cg, ch, ae, ci, cj int32
	var ck, cl, l, cm, cn, co, e, ay, f, az, aA, I, af, cp, cq, cr int32
	var aB, aC, cs, ct, g, aD, aE, cu, aF, cv, aG, cw, cx, d, aH, aI int32
	var n, aJ, j, aK, aL, cy, aM, cz, cA, aN, cB, cC, cD, cE, aO, J int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, cF, cG, o, aX, aY, cH, aZ, cI int32
	var a0, cJ, cK, a1, a2, a3, a4, cL, a5, cM, a6, cN, cO, a7, cP, a8 int32
	var c, a9, cQ, cR, s, ag, ba, bb, bc, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, K, c0, c1, c2, bd, be, c3, t, w, x, y, bf, bg, L, bh int32
	var bi, N, c4, ah, bj, c5, c6, bk, k, c7, bl, c8, bm, c9, da, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, z, A, B, bw, bx, by, bz, bA int32
	var u, v, C, D, bB, bC, h, bD, E, O, bE, bF, P, bG, bH, Q int32
	var bI, bJ, R, bK, bL, bM, bN, F, S, db, dc, dd, T, bO, bP, U int32
	var bQ, bR, V, bS, bT, W, bU, bV, bW, bX, bY, G int32
	var bZ, de, df, dg, dh, b0, b1 int64
	var di float64
	_, _, _, _ = ch, cl, c2, dd
	ai = 0
	bZ = 0
	b2 = m.G0
	b = b2 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bZ
	aj = 2
	if aj < l2 {
		goto M
	}
	ak = aj
N:
	i = m.Env.PyTuple_FromArray(m, l1+8, ak+-2)
	a = m.M
	if i == 0 {
		G = ai
		goto d
	}
	X = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	de = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = df
	if l3 == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
P:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
O:
	an = 2
	if l2 < an {
		goto S
	}
	ao = an
T:
	b4 = m.G1
	b5 = Fn1734(m, l3, l1+l2<<2, b+96, b+128, ao, Y, b4+68419)
	a = m.M
	if b5 < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ap != 0 {
		p = ap
		goto U
	}
	b6 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aq {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aq + 1
V:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	p = ar
U:
	if 1 < l2 {
		goto h
	}
	as = (2 - l2) & 3
	if as == 0 {
		ad = l2
		goto W
	}
	ab = l2
	ac = b + 128 + l2<<2
	at = as
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b8 == 0 {
		F = ab
		goto f
	}
	au = ab + 1
	av = at + -1
	if av != 0 {
		ab = au
		ac = ac + 4
		at = av
		goto X
	}
	ad = au
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = ad
	r = b + 128 + ad<<2
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b9 == 0 {
		F = q
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ca != 0 {
		goto Z
	}
	F = q + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 18628
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, S+88888, b+64)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if T == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if V == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
k:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bW {
		goto w
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	bY = m.G1
	Fn1693(m, bY+66234, 39, bY+1498)
	a = m.M
	G = ai
d:
	m.G0 = b + 144
	return G
M:
	ak = l2
	goto N
aa:
	F = q + 2
	goto f
ab:
	F = q + 3
	goto f
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= bM {
		G = E
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		G = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = E
	goto d
a:
	bD = m.G1
	Fn1693(m, bD+66234, h, bD+1498)
	a = m.M
	E = 0
	goto l
q:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		h = D
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bC
	if bC != 0 {
		h = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	h = D
	goto a
b:
	if u == 0 {
		h = v
		goto a
	}
	C = u
	D = v
	goto q
x:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	u = by
	v = bz
	goto b
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		u = z
		v = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		u = z
		v = A
		goto b
	}
	by = z
	bz = A
	bA = B
	goto x
y:
	z = bu
	A = 42
	B = bv
	goto r
s:
	c7 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[14])))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bm == 0 {
		goto ac
	}
	c9 = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, e, bl, k)
	a = m.M
	bn = c9
ad:
	bo = 0
	if bo <= bn {
		goto ae
	}
	z = bo
	A = 45
	B = k
	goto r
t:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N != 0 {
		goto af
	}
	C = L
	D = 45
	goto q
u:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		u = w
		v = x
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		u = w
		v = x
		goto b
	}
	by = w
	bz = x
	bA = y
	goto x
c:
	if t != 0 {
		L = t
		goto t
	}
	w = 0
	x = 45
	y = c
	goto u
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb != 0 {
		goto ah
	}
	be = bd
ai:
	c3 = m.Env.PyLong_FromLong(m, be+1)
	a = m.M
	t = c3
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 18628
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, K+88888, b)
	a = m.M
	goto g
ak:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto al
	}
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+36336)
	a = m.M
	h = 42
	goto a
v:
	if l2 < 2 {
		goto aj
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 68419
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	cj = m.G13
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, ae+81565, b+32)
	a = m.M
	goto e
S:
	ao = l2
	goto T
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H != 0 {
		goto ak
	}
	ax = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, ax+81565, b+48)
	a = m.M
	goto e
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cb == 0 {
		goto aa
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cc == 0 {
		goto ab
	}
	aw = q + 4
	if aw != 2 {
		q = aw
		r = r + 16
		goto Y
	}
	goto h
al:
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
am:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	az = b + 100
	aA = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[16])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	if af != cp {
		goto an
	}
	aB = 24
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(I+aB)))
	if aC == 0 {
		goto A
	}
	cs = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, az, -2147483646, 0)
	a = m.M
	g = cs
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if g != 0 {
		goto aq
	}
	h = 42
	goto a
A:
	ct = m.Env.PyObject_VectorcallDict(m, I, az, int32(-2147483646), int32(0))
	a = m.M
	g = ct
	goto ap
an:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cq&8 == 0 {
		goto A
	}
	cr = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aB = cr
	goto ao
aq:
	cu = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[18])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aG == 0 {
		goto ar
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = cw
as:
	if d != 0 {
		goto at
	}
	bu = 0
	bv = g
	goto y
ar:
	cx = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = cx
	goto as
at:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	n = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if n == 0 {
		C = d
		D = 42
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	j = m.Env.PyNumber_Add(m, n, i)
	a = m.M
	if j == 0 {
		bu = d
		bv = n
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		goto D
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if aM == 0 {
		goto av
	}
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+9520)
	a = m.M
	if cA != 0 {
		goto E
	}
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, d, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN != 0 {
		J = aN
		goto F
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		goto E
	}
	cC = m.G1
	cD = m.G16
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+36487)
	a = m.M
E:
	w = d
	x = 42
	y = j
	goto u
F:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aT {
		goto I
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aU
	if aU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aV + 1
aw:
	aW = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	o = m.Env.PyObject_VectorcallMethod(m, cG, b+96, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if o != 0 {
		goto ax
	}
	h = 43
	goto a
av:
	aO = m.Env.PyObject_Call(m, d, j, int32(0))
	a = m.M
	if aO != 0 {
		J = aO
		goto F
	}
	w = d
	x = 42
	y = j
	goto u
ax:
	cH = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[21])))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if a0 == 0 {
		goto ay
	}
	cJ = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, o)
	a = m.M
	a1 = cJ
az:
	a2 = 0
	if a2 <= a1 {
		goto aA
	}
	z = a2
	A = 43
	B = o
	goto r
ay:
	cK = m.Env.PyObject_SetAttr(m, e, aZ, o)
	a = m.M
	a1 = cK
	goto az
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[15])))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if a6 == 0 {
		goto aB
	}
	cN = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, e, a5, H)
	a = m.M
	a7 = cN
aC:
	if 0 <= a7 {
		goto aD
	}
	h = 44
	goto a
aB:
	cO = m.Env.PyObject_SetAttr(m, e, a5, H)
	a = m.M
	a7 = cO
	goto aC
aD:
	cP = m.G5
	if p == cP {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		k = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a8 + 1
	k = p
	goto s
aE:
	c = Fn1735(m, H, 0)
	a = m.M
	if c == 0 {
		h = 45
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = m.G26
	cR = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[22])))
	if a9 != cQ {
		goto aF
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag&1 == 0 {
		goto aG
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		L = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ba + 1
	L = s
	goto t
aF:
	cX = m.G27
	if a9 != cX {
		goto aH
	}
	di = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cY = m.Env.PyFloat_FromDouble(m, base.F64_add(di, float64(1)))
	a = m.M
	t = cY
	goto c
aG:
	bb = ag & 2
	bc = int32(uint32(ag) >> 3)
	if bc == 1 {
		goto ag
	}
	if bc != 2 {
		goto aI
	}
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	b0 = dg<<30 | dh
	if bb != 0 {
		goto aJ
	}
	b1 = b0
aK:
	cS = m.Env.PyLong_FromLongLong(m, b1+1)
	a = m.M
	t = cS
	goto c
aI:
	cT = m.G26
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+48))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	t = cW
	goto c
aJ:
	b1 = 0 - b0
	goto aK
aH:
	cZ = m.Env.PyNumber_Add(m, c, s)
	a = m.M
	t = cZ
	goto c
ah:
	be = 0 - bd
	goto ai
af:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	c4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[23])))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bj {
		bk = ah
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bj + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[23])))
	bk = c6
aL:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bk
	k = N
	goto s
ac:
	da = m.Env.PyObject_SetAttr(m, e, bl, k)
	a = m.M
	bn = da
	goto ad
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		E = br
		goto l
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	E = bt
	goto l
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cn, b, C, T, U, az, V, co, cp, s, cq, aA, cr, aB, W int32
	var aC, cs, aD, ct, aE, X, aF, cu, aG, cv, aH, Y, aI, cw, aJ, cx int32
	var aK, Z, aL, cy, aM, cz, aN, aa, aO, cA, aP, cB, aQ, ab, aR, cC int32
	var aS, cD, aT, ac, aU, cE, cF, cG, aV, ad, aW, aX, ae, D, cH, aY int32
	var cI, cJ, af, cK, cL, aZ, t, cM, a0, a1, cN, cO, cP, a2, a3, E int32
	var a4, a5, F, a6, a7, G, a8, a9, H, ba, bb, I, bc, bd, J, be int32
	var bf, bg, bh, cQ, cR, ag, bi, cS, cT, bj, cU, cV, ah, cW, cX, bk int32
	var cY, cZ, ai, c0, c1, bl, c2, c3, aj, c4, c5, o, ak, d, al, am int32
	var an, ao, ap, bm, c6, aq, c7, v, bn, bo, c8, c9, da, bp, c, db int32
	var dc, dd, de, bq, br, bs, bt, bu, df, ar, dg, w, bv, bw, dh, di int32
	var dj, bx, j, dk, dl, as, at, by, bz, bA, bB, x, bC, u, bD, au int32
	var k, bE, bF, bG, bH, y, p, e, dm, dn, do, av, aw, bI, bJ, bK int32
	var bL, l, f, bM, bN, bO, dp, q, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, z, K, bZ, b0, b1, g, n, h, i, b2, b3, b4, b5, b6 int32
	var b7, r, b8, A, L, b9, ca, N, cb, cc, O, cd, ce, P, cf, cg int32
	var Q, ch, ci, R, cj, ck, S, cl, cm, B int32
	var ax, dq, dr, ds, dt int64
	_ = cP
	ay = 0
	cn = m.G0
	b = cn - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	C = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	if l3 == ay {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T <= -1 {
		goto c
	}
	if T == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61915
	cM = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	if -1 < l2 {
		goto O
	}
	a0 = t + 5029
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if -1 < l2 {
		goto Q
	}
	a1 = t + 18628
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	cN = m.G13
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, t+88888, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bg = m.G1
	Fn1783(m, bg+61889, 1875, bg+2303)
	a = m.M
	B = 0
e:
	m.G0 = b + 112
	return B
l:
	bm = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[28])))
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[29])))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c6, aq, c7)
	a = m.M
	if v == 0 {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		c = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
	c = v
y:
	db = m.G11
	if d == db {
		goto z
	}
	dc = m.G12
	if d == dc {
		goto z
	}
	dd = m.G5
	if d != dd {
		goto T
	}
z:
	de = m.G11
	bs = base.B2i32(d == de)
U:
	if bs == 0 {
		goto V
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		p = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bt + 1
	p = d
d:
	e = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e != 0 {
		goto W
	}
	g = 0
	n = c
	h = 1908
	i = p
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b2 {
		goto A
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b3
	if b3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	if i == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if g == 0 {
		r = h
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		r = h
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		r = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = h
b:
	b8 = m.G1
	Fn1783(m, b8+61889, r, b8+2303)
	a = m.M
	A = 0
X:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto r
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto s
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		B = A
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cl {
		B = A
		goto e
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cm
	if cm != 0 {
		B = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = A
	goto e
B:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if 1073741823 < ag {
		goto Y
	}
	cT = m.G5
	bj = ag + 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = bj
	ah = bj
Z:
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cW
	if 1073741823 < ah {
		goto aa
	}
	cX = m.G5
	bk = ah + 1
	*(*int32)(unsafe.Add(a, uint32(cX))) = bk
	ai = bk
ab:
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	if 1073741823 < ai {
		goto ac
	}
	c1 = m.G5
	bl = ai + 1
	*(*int32)(unsafe.Add(a, uint32(c1))) = bl
	aj = bl
ad:
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	if 1073741823 < aj {
		goto ae
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = aj + 1
ae:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	ak = o
	d = bi
	al = o
	am = o
	an = o
	ao = o
	ap = o
	goto l
C:
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ag = cR
	bi = bh
	goto B
af:
	if s == 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
w:
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
		goto N
	}
x:
	V = 0
	co = m.G1
	cp = Fn1888(m, l3, l1+l2<<2, b+64, V, b+32, l2, T, co+61915, V)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cp < V {
		goto af
	}
	if s != 0 {
		W = s
		goto ai
	}
	cq = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aA {
		goto aj
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aA + 1
aj:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	W = aB
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aC != 0 {
		X = aC
		goto ak
	}
	cs = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aD {
		goto al
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aD + 1
al:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	X = aE
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aF != 0 {
		Y = aF
		goto am
	}
	cu = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aG {
		goto an
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aG + 1
an:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	Y = aH
am:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aI != 0 {
		Z = aI
		goto ao
	}
	cw = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aJ {
		goto ap
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aJ + 1
ap:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	Z = aK
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aL != 0 {
		aa = aL
		goto aq
	}
	cy = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aM {
		goto ar
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aM + 1
ar:
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aa = aN
aq:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO != 0 {
		ab = aO
		goto as
	}
	cA = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aP {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aP + 1
at:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	ab = aQ
as:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR != 0 {
		ak = aR
		d = W
		al = X
		am = Y
		an = Z
		ao = aa
		ap = ab
		goto l
	}
	cC = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aS {
		goto au
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = aS + 1
au:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	ak = aT
	d = W
	al = X
	am = Y
	an = Z
	ao = aa
	ap = ab
	goto l
M:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	if 1073741823 < ae {
		goto aw
	}
	cH = m.G5
	aY = ae + 1
	*(*int32)(unsafe.Add(a, uint32(cH))) = aY
	af = aY
ax:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK
	if 1073741823 < af {
		bh = D
		goto C
	}
	cL = m.G5
	aZ = af + 1
	*(*int32)(unsafe.Add(a, uint32(cL))) = aZ
	ag = aZ
	bi = D
	goto B
ag:
	cG = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cG)))
	if aV < 1073741824 {
		goto ay
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	bh = ad
	goto C
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
az:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ae = cF
	D = ac
	goto D
ay:
	aW = m.G5
	aX = aV + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	ae = aX
	D = aW
	goto D
aw:
	cI = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	af = cJ
	goto ax
O:
	a0 = t + 4318
	goto P
Q:
	a1 = t + 89434
	goto R
Y:
	cU = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ah = cV
	goto Z
aa:
	cY = m.G5
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ai = cZ
	goto ab
ac:
	c2 = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aj = c3
	goto ad
S:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto E
	}
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_GivenExceptionMatches(m, bo, c9)
	a = m.M
	if da != 0 {
		goto aA
	}
	r = 1907
	goto b
E:
	bp = Fn1799(m, aq)
	a = m.M
	if bp != 0 {
		c = bp
		goto y
	}
	r = 1907
	goto b
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
T:
	bq = 0
	br = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if bq <= br {
		bs = br
		goto U
	}
	g = bq
	n = c
	h = 1908
	i = 0
	goto a
t:
	b1 = 0
	g = b1
	n = c
	h = 1908
	i = b1
	goto a
V:
	bu = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[28])))
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[30])))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, df, ar, dg)
	a = m.M
	if w == 0 {
		goto aB
	}
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		j = w
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
	j = w
F:
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dl = m.G28
	if dk == dl {
		goto aC
	}
	x = j
	bC = b + 68
	u = 0
	bD = -2147483648
aD:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	k = Fn1785(m, x, bC, bD, au)
	a = m.M
	if u == au {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto u
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto G
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	if k == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y + 1
	if y == 1073741823 {
		p = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	if y != 0 {
		p = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = k
	goto d
aB:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aE
	}
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, bw, di)
	a = m.M
	if dj == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bx = Fn1799(m, ar)
	a = m.M
	if bx == 0 {
		goto t
	}
	j = bx
	goto F
aC:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = by + 1
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bz + 1
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	x = as
	bC = b + 64
	u = at
	bD = 1
	goto aD
W:
	dm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = p
	dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = m.G28
	if dn == do {
		goto aH
	}
	l = c
	f = 0
	bM = b + 64 | 4
	bN = -2147483648
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	bO = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	if q == 0 {
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bP + 1
aK:
	bQ = m.Env.PyObject_Vectorcall(m, l, bM, bN, q)
	a = m.M
	if f == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto I
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if bQ != 0 {
		A = bQ
		goto X
	}
	r = 1907
	goto b
aH:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bJ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bJ + 1
aM:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	l = av
	f = aw
	bM = b + 64
	bN = 1
	goto aI
aJ:
	z = 0
	K = 1907
	if f == z {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		g = e
		n = l
		h = K
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = e
	n = l
	h = K
	i = z
	goto a
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, b, P, b9, aj, Q, R, ak, S, al, T, am, U, an, ca, cb int32
	var ao, cc, ap, cd, aq, V, ar, ce, as, cf, at, W, au, y, av, X int32
	var cg, z, ch, ci, cj, A, aw, ax, l, B, ay, az, C, aA, aB, aC int32
	var D, aD, Y, Z, aa, ab, aE, ck, aF, cl, aG, ac, cm, aH, cn, aI int32
	var ad, E, aJ, f, g, q, j, co, cp, cq, n, cr, aK, aL, aM, cs int32
	var ct, cu, F, aN, aO, G, aP, aQ, H, aR, aS, aT, d, aU, aV, aW int32
	var I, ae, cv, cw, cx, aX, aY, cy, cz, e, aZ, a0, a1, a2, a3, cA int32
	var cB, J, a4, af, a5, a6, a7, a8, a9, ba, cC, ag, cD, r, bb, bc int32
	var cE, cF, cG, bd, h, cH, be, cI, bf, cJ, cK, bg, bh, bi, cL, bj int32
	var cM, bk, cN, cO, cP, cQ, bl, cR, bm, bn, i, cS, bo, cT, bp, cU int32
	var cV, bq, br, bs, bt, cW, ah, cX, s, bu, bv, cY, cZ, c0, bw, k int32
	var bx, by, bz, c1, c2, bA, c3, ai, c4, bB, c5, c6, c7, c8, o, t int32
	var bC, c9, da, u, bD, bE, bF, bG, bH, db, bI, dc, bJ, dd, de, bK int32
	var bL, bM, bN, df, bO, dg, dh, bP, di, bQ, dj, bR, dk, dl, bS, bT int32
	var bU, bV, v, w, bW, bX, c, bY, p, K, bZ, b0, L, b1, b2, N int32
	var b3, b4, O, b5, b6, x int32
	var b7, dm, dn int64
	_, _, _ = cj, cr, cu
	b8 = m.G0
	b = b8 - 112
	m.G0 = b
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	P = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	dm = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dn
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68419
	cr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	aK = n + 4318
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 1 {
		goto O
	}
	aL = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = n + 18628
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, n+88888, b)
	a = m.M
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aT = m.G1
	Fn2215(m, aT+64980, 824, aT+741)
	a = m.M
	x = 0
c:
	m.G0 = b + 112
	return x
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		goto k
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto l
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		x = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		x = p
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		x = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = p
	goto c
a:
	bY = m.G1
	Fn2215(m, bY+64980, c, bY+741)
	a = m.M
	p = 0
	goto i
S:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aU + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aV = b + 68
	aW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[36])))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	if ae != cv {
		goto U
	}
	aX = 24
V:
	aY = *(*int32)(unsafe.Add(a, uint32(I+aX)))
	if aY == 0 {
		goto t
	}
	cy = m.T0[aY].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aV, -2147483646, 0)
	a = m.M
	e = cy
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	a1 = 830
	if e == 0 {
		c = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto m
	}
	af = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		a6 = af
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5
Y:
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if J == 0 {
		c = a1
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	ba = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if r == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bb {
		h = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 1
	h = r
w:
	cH = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[41])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bf == 0 {
		goto aa
	}
	cJ = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, d, be, h)
	a = m.M
	bg = cJ
ab:
	if 0 <= bg {
		goto ac
	}
	v = 831
	w = h
x:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		c = v
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto S
	}
	co = m.G1
	cp = m.G6
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	m.Env.PyErr_SetString(m, cq, co+36336)
	a = m.M
	c = 830
	goto a
o:
	l = 0
	switch l2 + -1 {
	case 0:
		Y = l
		Z = l
		aa = l
		goto y
	case 1:
		aB = l
		aC = l
		goto z
	case 2:
		az = l
		goto A
	case 3:
		goto ad
	default:
		goto L
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	ca = m.G1
	cb = Fn2322(m, l3, l1+l2<<2, b+64, b+96, l2, Q, ca+68419)
	a = m.M
	if cb < 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ao != 0 {
		V = ao
		goto ae
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto af
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
af:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	V = aq
ae:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar != 0 {
		W = ar
		goto ag
	}
	ce = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < as {
		goto ah
	}
	cf = m.G12
	*(*int32)(unsafe.Add(a, uint32(cf))) = as + 1
ah:
	at = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	W = at
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au != 0 {
		X = au
		goto ai
	}
	y = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = av + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	X = y
ai:
	if l2 != 0 {
		f = X
		g = V
		q = W
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cg != 0 {
		f = X
		g = V
		q = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 89434
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, z+88888, b+32)
	a = m.M
	goto e
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto p
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto q
s:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	goto r
K:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	goto s
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if Z != 0 {
		ac = Z
		goto ap
	}
	ck = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aF {
		goto aq
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aF + 1
aq:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	ac = aG
ap:
	if aa != 0 {
		ad = aa
		goto ar
	}
	cm = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < aH {
		goto as
	}
	cn = m.G12
	*(*int32)(unsafe.Add(a, uint32(cn))) = aH + 1
as:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	ad = aI
ar:
	if Y != 0 {
		f = Y
		g = ac
		q = ad
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	f = E
	g = ac
	q = ad
	goto d
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aD + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Y = aB
	Z = D
	aa = aC
	goto y
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	aB = az
	aC = C
	goto z
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	az = B
	goto A
M:
	aK = n + 5029
	goto N
O:
	aL = 1
	goto P
Q:
	aM = n + 89434
	goto R
t:
	cz = m.Env.PyObject_VectorcallDict(m, I, aV, int32(-2147483646), int32(0))
	a = m.M
	e = cz
	goto W
U:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if cw&8 == 0 {
		goto t
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aX = cx
	goto V
Z:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, bc, cF)
	a = m.M
	if cG != 0 {
		goto ax
	}
	c = 831
	goto a
B:
	bd = Fn2218(m, ag)
	a = m.M
	if bd != 0 {
		h = bd
		goto w
	}
	c = 831
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aa:
	cK = m.Env.PyObject_SetAttr(m, d, be, h)
	a = m.M
	bg = cK
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[42])))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if bk == 0 {
		goto ay
	}
	cN = m.G12
	cO = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, d, bj, cN)
	a = m.M
	bl = cO
az:
	if 0 <= bl {
		goto aA
	}
	c = 832
	goto a
ay:
	cP = m.G12
	cQ = m.Env.PyObject_SetAttr(m, d, bj, cP)
	a = m.M
	bl = cQ
	goto az
aA:
	cR = m.G5
	if g != cR {
		goto aB
	}
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm != 0 {
		i = bm
		goto n
	}
	c = 834
	goto a
n:
	cS = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bp == 0 {
		goto aC
	}
	cU = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, d, bo, i)
	a = m.M
	bq = cU
aD:
	if 0 <= bq {
		goto aE
	}
	v = 834
	w = i
	goto x
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		i = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bn + 1
	i = g
	goto n
aC:
	cV = m.Env.PyObject_SetAttr(m, d, bo, i)
	a = m.M
	bq = cV
	goto aD
aE:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bt = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[39])))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[44])))
	cX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cW, ah, cX)
	a = m.M
	if s == 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		k = s
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bu + 1
	k = s
E:
	bx = m.Env.PyObject_IsInstance(m, f, k)
	a = m.M
	if bx != -1 {
		goto aG
	}
	v = 837
	w = k
	goto x
aF:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto F
	}
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_GivenExceptionMatches(m, bv, cZ)
	a = m.M
	if c0 != 0 {
		goto aH
	}
	c = 837
	goto a
F:
	bw = Fn2218(m, ah)
	a = m.M
	if bw != 0 {
		k = bw
		goto E
	}
	c = 837
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aG:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if bx == 0 {
		goto H
	}
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[45])))
	bA = Fn2409(m, f, c2)
	a = m.M
	if 0 <= bA {
		goto aI
	}
	c = 837
	goto a
aJ:
	db = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[46])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bJ == 0 {
		goto aK
	}
	dd = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, f)
	a = m.M
	bK = dd
aL:
	if 0 <= bK {
		goto aM
	}
	c = 839
	goto a
H:
	c3 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[47])))
	c4 = m.G5
	if ai == c4 {
		goto aN
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	c6 = m.G10
	if bB == c6 {
		goto I
	}
	if c5&268435456 == 0 {
		goto I
	}
aN:
	c7 = m.Env.PyNumber_Remainder(m, ai, f)
	a = m.M
	o = c7
aO:
	t = 838
	if o == 0 {
		c = t
		goto a
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	c9 = m.G38
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	u = Fn2205(m, da, b+68, -2147483647, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	if u == 0 {
		c = t
		goto a
	}
	bF = 0
	Fn2252(m, u, bF, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		c = t
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = t
	goto a
aI:
	if bA == 0 {
		goto aJ
	}
	goto H
I:
	c8 = m.Env.PyUnicode_Format(m, ai, f)
	a = m.M
	o = c8
	goto aO
aK:
	de = m.Env.PyObject_SetAttr(m, d, bI, f)
	a = m.M
	bK = de
	goto aL
aM:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48])))
	bN = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[49])))
	df = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if bO == 0 {
		goto aP
	}
	dg = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, d, bN, bM)
	a = m.M
	bP = dg
aQ:
	if 0 <= bP {
		goto aR
	}
	c = 840
	goto a
aP:
	dh = m.Env.PyObject_SetAttr(m, d, bN, bM)
	a = m.M
	bP = dh
	goto aQ
aR:
	di = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[50])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(dj)+76))
	if bR == 0 {
		goto aS
	}
	dk = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, d, bQ, q)
	a = m.M
	bS = dk
aT:
	if 0 <= bS {
		goto aU
	}
	c = 843
	goto a
aS:
	dl = m.Env.PyObject_SetAttr(m, d, bQ, q)
	a = m.M
	bS = dl
	goto aT
aU:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		p = bT
		goto i
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	p = bV
	goto i
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bV, b, bW, S, T, ac, bX, bY, o, E, bZ, b0, b1, F, ad int32
	var g, U, b2, ae, b3, af, b4, G, b5, b6, b7, ag, ah, b8, j, b9 int32
	var ai, aj, p, ca, ak, al, am, c, cb, an, ao, q, ap, aq, ar, H int32
	var cc, r, as, cd, I, V, at, au, av, aw, A, u, ax, ay, az, B int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, C, ce, W, s, cf, aJ, X int32
	var aK, Y, aL, cg, J, d, e, aM, aN, ch, ci, f, aO, aP, aQ, cj int32
	var ck, cl, cm, aR, aS, aT, aU, cn, co, v, aV, aW, K, aX, aY, aZ int32
	var a0, a1, a2, a3, cp, a4, cq, a5, cr, a6, a7, a8, w, x, k, y int32
	var cs, a9, ct, cu, cv, ba, cw, cx, cy, cz, h, bb, bc, bd, be, cA int32
	var cB, cC, cD, cE, Z, bf, bg, cF, L, t, bh, N, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, O, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, cG, cH, bE, cI, cJ, cK, cL, z, bF, bG, bH, bI, cM int32
	var cN, aa, bJ, bK, cO, cP, i, P, bL, bM, n, Q, bN, bO, bP, bQ int32
	var bR, l, R, bS, bT, bU, D int32
	var cQ int64
	_, _ = b1, b7
	ab = 0
	bV = m.G0
	b = bV - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bW = m.G1
	cQ = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == ab {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 89434
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, G+88888, b)
	a = m.M
b:
	bU = m.G1
	Fn2503(m, bU+109, 112, bU+2152)
	a = m.M
	D = 0
d:
	m.G0 = b + 80
	return D
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto U
	}
	n = 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto g
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto h
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	bR = m.G1
	Fn2503(m, bR+109, 123, bR+2152)
	a = m.M
	l = 0
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		D = l
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		D = l
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		D = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = l
	goto d
V:
	b8 = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	j = b8
	goto A
W:
	if o == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
i:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b2 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[52])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if af == U {
		goto V
	}
	b4 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	j = b4
	goto A
y:
	if l2 != 1 {
		goto T
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	g = F
	goto i
z:
	bX = m.G1
	bY = Fn2558(m, l3, l1+l2<<2, b+56, b+52, l2, S, bX+121)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY < 0 {
		goto W
	}
	if l2 != 0 {
		g = o
		goto i
	}
	if o != 0 {
		g = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bZ = m.G13
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, E+88888, b+32)
	a = m.M
	goto b
S:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto z
U:
	b9 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[53])))
	p = m.Env.X_PyType_Lookup(m, ai, aj)
	a = m.M
	if p == 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ca)+136))
	if ak != 0 {
		goto aa
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		c = p
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	c = p
B:
	cb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[54])))
	q = m.Env.X_PyType_Lookup(m, an, ao)
	a = m.M
	if q == 0 {
		goto ab
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+136))
	if aq != 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	as = ap
ae:
	cd = m.G28
	if as == cd {
		goto af
	}
	A = r
	u = 0
	ax = b + 60
	ay = -2147483648
ag:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn2517(m, A, ax, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == az {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	if B == aE {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto D
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = ce
ah:
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	if s == 0 {
		goto ai
	}
	cf = m.G5
	if s != cf {
		goto aj
	}
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aJ != 0 {
		W = aJ
		goto ah
	}
	X = 0
	J = X
	d = X
	e = X
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
al:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	f = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483647), aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	if f == aQ {
		goto f
	}
	cj = m.G11
	if f == cj {
		goto G
	}
	ck = m.G12
	if f == ck {
		goto G
	}
	cl = m.G5
	if f != cl {
		goto am
	}
G:
	cm = m.G11
	aS = base.B2i32(f == cm)
an:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto H
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	cn = m.G11
	co = m.G12
	if aS != 0 {
		goto ao
	}
	v = cn
ap:
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+92))
	K = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = J
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	if K == aX {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[56])))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+64))
	if a5 != 0 {
		goto ar
	}
	cr = m.Env.PyObject_Call(m, c, a4, int32(0))
	a = m.M
	z = cr
I:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if z == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		l = v
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		l = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = v
	goto c
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		n = i
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		n = i
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = i
	goto e
o:
	i = 0
	goto a
Z:
	cO = m.G4
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetObject(m, cP, aj)
	a = m.M
	goto o
aa:
	am = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, p, j, ai)
	a = m.M
	if am == 0 {
		goto o
	}
	c = am
	goto B
k:
	aa = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		i = aa
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aa
	goto a
ab:
	cM = m.G4
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	m.Env.PyErr_SetObject(m, cN, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
ac:
	H = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, q, j, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	if H == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = H
	as = cc
	goto ae
af:
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
as:
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto K
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	A = I
	u = V
	ax = b + 56
	ay = 1
	goto ag
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aK + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + 1
av:
	cg = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	J = s
	d = Y
	e = cg
	goto ak
ar:
	cG = m.G1
	cH = m.Env.Py_EnterRecursiveCall(m, cG+9520)
	a = m.M
	if cH != 0 {
		goto L
	}
	bE = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bE != 0 {
		z = bE
		goto I
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	cJ = m.G1
	cK = m.G16
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	m.Env.PyErr_SetString(m, cL, cJ+36487)
	a = m.M
L:
	z = 0
	goto I
f:
	a8 = m.G1
	Fn2503(m, a8+109, 124, a8+2152)
	a = m.M
	Fn2504(m, C, b+76, b+72, b+68)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		t = k
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+64))
	if a9 != 0 {
		goto aw
	}
	ct = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = ct
M:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto O
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if h == 0 {
		t = k
		goto p
	}
	cA = m.G11
	if h == cA {
		goto P
	}
	cB = m.G12
	if h == cB {
		goto P
	}
	cC = m.G5
	if h != cC {
		goto ax
	}
P:
	cD = m.G11
	Z = base.B2i32(h == cD)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto Q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if Z < 0 {
		t = k
		goto p
	}
	if Z != 0 {
		goto az
	}
	cF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2556(m, cF, w, x, k)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	t = L
p:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	if N == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if e == 0 {
		i = t
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		i = t
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = t
	goto a
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
am:
	aR = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aR < 0 {
		goto aA
	}
	aS = aR
	goto an
ao:
	v = co
	goto ap
az:
	if w == 0 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto s
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto t
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(C)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = J
	if O == 0 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		l = bB
		goto c
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	l = bD
	goto c
aw:
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+9520)
	a = m.M
	if cv != 0 {
		goto R
	}
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ba != 0 {
		h = ba
		goto M
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto R
	}
	cx = m.G1
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+36487)
	a = m.M
R:
	h = 0
	goto M
ax:
	cE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	Z = cE
	goto ay
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, ai, bS, F, aj, R, ak, S, al, bT, bU, T, am, U, an int32
	var G, bV, bW, bX, bY, bZ, ao, V, W, ap, b0, aq, ar, X, q, r int32
	var b1, b2, b3, b4, as, f, at, s, H, b5, b6, g, c, b7, au, Y int32
	var b8, b9, ca, cb, y, Z, av, aw, cc, ax, cd, ce, cf, cg, ch, ay int32
	var ci, az, cj, z, ck, aA, aB, A, aC, aD, aE, aF, aG, cl, cm, cn int32
	var co, cp, cq, cr, aH, aI, aJ, e, cs, aK, ct, aL, cu, cv, t, aa int32
	var cw, cx, aM, aN, cy, aO, cz, aP, cA, cB, i, aQ, cC, cD, j, aR int32
	var ab, aS, aT, aU, cE, cF, cG, cH, aV, aW, aX, aY, cI, aZ, cJ, a0 int32
	var cK, cL, d, a1, a2, cM, a3, cN, a4, cO, cP, h, a5, cQ, a6, cR int32
	var a7, cS, cT, u, cU, cV, B, a8, a9, ba, bb, bc, bd, cW, cX, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, k, ac, cY, bn, I, ad, cZ, c0 int32
	var c1, bo, bp, c2, c3, J, K, bq, l, br, ae, bs, bt, bu, bv, af int32
	var bw, bx, by, bz, ag, C, ah, bA, bB, bC, n, o, bD, v, w, bE int32
	var bF, x, p, bG, bH, L, bI, bJ, N, bK, bL, D, O, c4, c5, c6 int32
	var P, bM, bN, Q, bO, bP, bQ, E int32
	var c7 int64
	_, _, _ = bX, cp, c6
	bR = m.G0
	b = bR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	c7 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c7
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto r
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 37394
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 18628
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, G+88888, b+16)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	bQ = m.G1
	Fn3332(m, bQ+37382, 277, bQ+682)
	a = m.M
	E = 0
f:
	m.G0 = b + 96
	return E
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 37394
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O + 18628
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, O+88888, b+48)
	a = m.M
	goto d
R:
	D = q + 2
	goto b
S:
	D = q + 3
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
T:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = 0
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[59])))
	g = Fn3319(m, b6, H, H)
	a = m.M
	if g == H {
		goto U
	}
	c = Fn3328(m, f, 0)
	a = m.M
	if c != 0 {
		goto V
	}
	n = f
	o = 280
a:
	bD = m.G1
	Fn3332(m, bD+37382, o, bD+682)
	a = m.M
	v = n
	w = 0
k:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		x = v
		p = w
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	if bF != 0 {
		x = v
		p = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	x = v
	p = w
l:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto m
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		E = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		E = p
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		E = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = p
	goto f
t:
	ao = (2 - l2) & 3
	if ao == 0 {
		X = l2
		goto W
	}
	V = l2
	W = b + 72 + l2<<2
	ap = ao
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b0 == 0 {
		D = V
		goto b
	}
	aq = V + 1
	ar = ap + -1
	if ar != 0 {
		V = aq
		W = W + 4
		ap = ar
		goto X
	}
	X = aq
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = X
	r = b + 72 + X<<2
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b1 == 0 {
		D = q
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if b2 != 0 {
		goto Z
	}
	D = q + 1
	goto b
O:
	bY = m.G1
	bZ = Fn3411(m, l3, aj, b+80, b+72, l2, F, bY+37394)
	a = m.M
	if bZ < 0 {
		goto d
	}
	goto t
q:
	if l2 != 2 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto g
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	bT = m.G1
	bU = Fn3411(m, l3, aj, b+80, b+72, l2, F, bT+37394)
	a = m.M
	if bU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
P:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto r
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b3 == 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if b4 == 0 {
		goto S
	}
	as = q + 4
	if as != 2 {
		q = as
		r = r + 16
		goto Y
	}
	goto g
u:
	n = f
	o = 281
	goto a
n:
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto v
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bC = m.G1
	Fn3332(m, bC+37382, ah, bC+682)
	a = m.M
	v = ag
	w = 0
	goto k
c:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if A == 0 {
		e = f
		goto x
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aF == 0 {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG != 0 {
		goto af
	}
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = m.G1
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+52105, b)
	a = m.M
	goto u
y:
	A = 1
	goto c
U:
	aB = m.G1
	Fn3332(m, aB+37382, 279, aB+682)
	a = m.M
	x = f
	p = H
	goto l
V:
	b7 = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[60])))
	if c == au {
		goto y
	}
	Y = 0
	b8 = m.G5
	if c == b8 {
		A = Y
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G10
	if b9 != ca {
		goto ag
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cb != 1 {
		A = Y
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = y & 32
	av = int32(uint32(y)>>2) & 7
	if av == 1 {
		goto ah
	}
	if av != 2 {
		goto ai
	}
	if Z == 0 {
		goto aj
	}
	if y&64 != 0 {
		goto ak
	}
	aw = 28
al:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+aw))))
	z = cc
h:
	if z == 34 {
		goto y
	}
	A = Y
	goto c
ag:
	ck = m.Env.PyObject_RichCompare(m, c, au, int32(2))
	a = m.M
	aA = Fn3419(m, ck)
	a = m.M
	if 0 <= aA {
		A = aA
		goto c
	}
	ag = f
	C = c
	ah = 280
	goto n
ai:
	if Z == 0 {
		goto am
	}
	if y&64 != 0 {
		goto an
	}
	ay = 28
ao:
	az = c + ay
ap:
	cj = *(*int32)(unsafe.Add(a, uint32(az)))
	z = cj
	goto h
aj:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	z = ch
	goto h
ah:
	if Z == 0 {
		goto aq
	}
	if y&64 != 0 {
		goto ar
	}
	ax = 28
as:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	z = cd
	goto h
ak:
	aw = 20
	goto al
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	z = cf
	goto h
ar:
	ax = 20
	goto as
am:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = ci
	goto ap
an:
	ay = 20
	goto ao
x:
	cs = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[61])))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aL == 0 {
		goto at
	}
	cu = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, s, aK)
	a = m.M
	t = cu
au:
	aa = 283
	if t == 0 {
		n = e
		o = aa
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if cx&268435456 == 0 {
		k = e
		goto A
	}
	cy = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[62])))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aP == 0 {
		goto av
	}
	cA = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	i = cA
aw:
	if i == 0 {
		n = e
		o = aa
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto o
	}
	ab = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		aT = ab
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS
ay:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		n = e
		o = aa
		goto a
	}
	cE = m.G11
	if j == cE {
		goto B
	}
	cF = m.G12
	if j == cF {
		goto B
	}
	cG = m.G5
	if j != cG {
		goto az
	}
B:
	cH = m.G11
	aW = base.B2i32(j == cH)
aA:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if aW != 0 {
		k = e
		goto A
	}
	cI = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[62])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a0 == 0 {
		goto aB
	}
	cK = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, g, aZ)
	a = m.M
	d = cK
aC:
	a1 = 284
	if d == 0 {
		n = e
		o = a1
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 + 1
aD:
	cM = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[62])))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if a4 == 0 {
		goto aE
	}
	cO = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, g, a3)
	a = m.M
	h = cO
aF:
	if h == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
aG:
	cQ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[61])))
	cR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a7 == 0 {
		goto aH
	}
	cS = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, s, a6)
	a = m.M
	u = cS
aI:
	if u == 0 {
		l = h
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	B = m.Env.PyObject_VectorcallMethod(m, cV, b+80, int32(-2147483646), int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ba {
		goto G
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if B == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	be = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483645), int32(0))
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto J
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto K
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if be == 0 {
		n = e
		o = a1
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto L
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	k = be
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cY
	bn = b + 84
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	ad = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	if ad != cZ {
		goto aJ
	}
	bo = 24
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(I+bo)))
	if bp == 0 {
		goto M
	}
	c2 = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, bn, -2147483646, 0)
	a = m.M
	J = c2
aL:
	if J != 0 {
		goto aM
	}
	n = k
	o = 285
	goto a
af:
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[69])))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, f, cr)
	a = m.M
	if aH == 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto N
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	e = aH
	goto x
at:
	cv = m.Env.PyObject_GetAttr(m, s, aK)
	a = m.M
	t = cv
	goto au
E:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto p
	}
	ae = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		bt = ae
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
aN:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bv {
		goto i
	}
	af = bv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		bx = af
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw
aO:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bz = m.G1
	Fn3332(m, bz+37382, 284, bz+682)
	a = m.M
	v = e
	w = 0
	goto k
D:
	l = 0
	goto E
av:
	cB = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	i = cB
	goto aw
az:
	aV = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aV {
		aW = aV
		goto aA
	}
	ag = e
	C = j
	ah = 283
	goto n
aB:
	cL = m.Env.PyObject_GetAttr(m, g, aZ)
	a = m.M
	d = cL
	goto aC
aE:
	cP = m.Env.PyObject_GetAttr(m, g, a3)
	a = m.M
	h = cP
	goto aF
aH:
	cT = m.Env.PyObject_GetAttr(m, s, a6)
	a = m.M
	u = cT
	goto aI
M:
	c3 = m.Env.PyObject_VectorcallDict(m, I, bn, int32(-2147483646), int32(0))
	a = m.M
	J = c3
	goto aL
aJ:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if c0&8 == 0 {
		goto M
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	bo = c1
	goto aK
aM:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		ag = k
		C = J
		ah = 285
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = k
	v = k
	w = K
	goto k
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cs, b, ct, am, an, aL, cu, aM, cv, o, Q, cw, cx, cy, R int32
	var aN, S, cz, aO, aP, aQ, T, cA, cB, cC, aR, aS, p, cD, ao, q int32
	var cE, aT, ap, aU, aq, aV, cF, r, e, f, aW, cG, cH, j, cI, cJ int32
	var c, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, s, cK, ar, t, cL int32
	var a6, as, a7, a8, H, cM, u, k, cN, a9, cO, cP, cQ, cR, cS, at int32
	var ba, bb, au, cT, bc, av, bd, cU, cV, aw, cW, U, be, V, bf, bg int32
	var cX, bh, cY, bi, W, bj, bk, bl, bm, cZ, bn, c0, bo, c1, c2, bp int32
	var X, bq, br, bs, bt, c3, bu, bv, c4, bw, bx, ax, by, c5, v, g int32
	var h, bz, c6, c7, I, J, bA, bB, ay, az, bC, bD, l, w, Y, Z int32
	var bE, x, bF, bG, bH, bI, c8, bJ, bK, bL, bM, bN, bO, c9, da, bP int32
	var K, db, y, n, dc, bQ, dd, de, df, dg, dh, aA, bR, aB, bS, di int32
	var bT, aC, bU, dj, dk, aD, dl, aa, bV, ab, bW, bX, dm, bY, dn, bZ int32
	var ac, b0, b1, b2, b3, b4, b5, aE, b6, b7, ad, b8, b9, ca, cb, L int32
	var N, ae, cc, cd, aF, ce, do, cf, cg, aG, ch, ci, cj, ck, aH, aI int32
	var aJ, C, D, E, F, dp, af, ag, ah, ai, aj, ak, cl, cm, z, A int32
	var B, cn, co, i, d, al, cp, cq, cr, O, P int32
	var dq int64
	_, _ = cy, cC
	aK = 0
	cs = m.G0
	b = cs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	ct = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 56647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 89434
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+88888, b)
	a = m.M
b:
	cr = m.G1
	Fn3477(m, cr+56640, 967, cr+1979)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 64
	return O
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if al == 0 {
		O = i
		P = d
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		O = i
		P = d
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		O = i
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = i
	P = d
	goto e
S:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ao = cD
T:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if q == 0 {
		goto U
	}
	cE = m.G5
	if q != cE {
		goto V
	}
U:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aT != 0 {
		ao = aT
		goto T
	}
	ap = 0
	r = ap
	e = ap
	f = ap
W:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[72])))
	j = Fn3474(m, cH, b+56, 1)
	a = m.M
	if j == 0 {
		goto f
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[71])))
	c = Fn3480(m, j, cJ)
	a = m.M
	if c == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if f == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j != 0 {
		goto Y
	}
	a5 = 973
Z:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ar = cK
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto ab
	}
	cL = m.G5
	if t != cL {
		goto ac
	}
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto aa
	}
	as = 0
	v = as
	g = as
	h = as
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G28
	if c6 != c7 {
		l = 0
		w = c
		Y = b + 60
		Z = -2147483647
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bA + 1
af:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
ag:
	ay = 2
	az = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	w = I
	Y = az
	Z = ay
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bE = 0
	x = Fn3502(m, w, Y, Z, bE)
	a = m.M
	if l == bE {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	c8 = m.G1
	if x == 0 {
		goto ah
	}
	if h == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	c9 = m.G5
	if x == c9 {
		goto c
	}
	da = m.G1
	bP = Fn3680(m, x, 2, 0)
	a = m.M
	if bP != 0 {
		ai = x
		aj = bP
		ak = c
		goto ai
	}
	C = x
	D = da + 1979
	E = 982
	F = c
d:
	dp = m.G1
	Fn3477(m, dp+56640, E, D)
	a = m.M
	af = C
	ag = 0
	ah = F
K:
	if ah == 0 {
		z = af
		A = ag
		B = b
		goto t
	}
	ai = af
	aj = ag
	ak = ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		z = ai
		A = aj
		B = b
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		z = ai
		A = aj
		B = b
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ai
	A = aj
	B = b
t:
	if z == 0 {
		i = A
		d = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		i = A
		d = B
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		i = A
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	d = B
	goto a
aj:
	if o == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	cz = m.G5
	if S != cz {
		goto S
	}
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		i = aO
		d = b
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	i = aQ
	d = b
	goto a
G:
	if l2 != 1 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = R
	goto u
H:
	cu = m.G1
	aM = 0
	cv = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, am, cu+56647, aM)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < aM {
		goto aj
	}
	if l2 != 0 {
		S = o
		goto u
	}
	if o != 0 {
		S = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 56647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 89434
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, Q+88888, b+32)
	a = m.M
	goto b
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto H
V:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
an:
	cF = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cF
	f = aq
	goto W
v:
	C = 0
	D = aH
	E = aI
	F = aJ
	goto d
L:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	aH = ch
	aI = ci
	aJ = cj
	goto v
ao:
	ce = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	do = m.G1
	cf = do + 1979
	cg = 973
	aG = 0
	if ce != 0 {
		C = aG
		D = cf
		E = cg
		F = aG
		goto d
	}
	ch = cf
	ci = cg
	cj = aG
	ck = e
	goto L
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = by + 1
aq:
	c5 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	v = t
	g = c5
	h = ax
	goto ad
f:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cM = m.G3
	if H == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if u != k {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	V = H
as:
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	cX = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bh {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bh + 1
at:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	if W == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cZ = m.G5
	if e == 0 {
		i = cZ
		d = b
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = m.G5
	if 1073741823 < bn {
		i = c0
		d = b
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	c1 = m.G5
	if bo != 0 {
		i = c1
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c2 = m.G5
	i = c2
	d = b
	goto a
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
Y:
	a5 = 0
	goto Z
g:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	if X == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	c3 = m.G1
	bu = 973
	bv = 0
	if e != 0 {
		goto au
	}
	aH = c3 + 1979
	aI = bu
	aJ = bv
	goto v
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if a9&67108864 == 0 {
		goto av
	}
	cO = Fn3499(m, u, k)
	a = m.M
	aw = cO
M:
	if aw == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	U = cW
N:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = be
	if U == be {
		goto w
	}
	V = U
	goto as
av:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < a9 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ba < 1 {
		goto g
	}
	bb = ba
	au = at + 16
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == k {
		U = H
		goto N
	}
	bc = bb + -1
	if bc == 0 {
		goto g
	}
	bb = bc
	au = au + 4
	goto ax
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	aw = cV
	goto M
aw:
	av = u
ay:
	if av == 0 {
		goto az
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bd != k {
		av = bd
		goto ay
	}
	U = H
	goto N
az:
	cU = m.G18
	aw = base.B2i32(k == cU)
	goto M
au:
	c4 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto ao
	}
	aH = c4 + 1979
	aI = bu
	aJ = bv
	goto v
aA:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	af = aF
	ag = aF
	ah = c
	goto K
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	if ad == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if x != 0 {
		goto aB
	}
	L = 978
aC:
	if x != 0 {
		goto aD
	}
	N = c8 + 1979
aE:
	ae = 0
	if g == ae {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == 0 {
		ch = N
		ci = L
		cj = c
		ck = g
		goto L
	}
	C = ae
	D = N
	E = L
	F = c
	goto d
c:
	aE = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b6 <= 1073741823 {
		goto aA
	}
	af = aE
	ag = aE
	ah = c
	goto K
ah:
	K = *(*int32)(unsafe.Add(a, uint32(s)+88))
	db = m.G46
	if K == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if y != n {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	ab = K
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	dm = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bY {
		goto aH
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bY + 1
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ac == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dc)+84))
	if bQ&67108864 == 0 {
		goto aI
	}
	dd = Fn3499(m, y, n)
	a = m.M
	aD = dd
O:
	if aD == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+88))
	aa = dl
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bV
	if aa == bV {
		goto D
	}
	ab = aa
	goto aG
aI:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	if -1 < bQ {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dg&1073741824 == 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dh&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aA == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bR < 1 {
		goto i
	}
	aB = aA + 16
	bS = bR
aK:
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if di == n {
		aa = K
		goto P
	}
	bT = bS + -1
	if bT == 0 {
		goto i
	}
	aB = aB + 4
	bS = bT
	goto aK
j:
	dk = m.Env.PyErr_GivenExceptionMatches(m, y, n)
	a = m.M
	aD = dk
	goto O
aJ:
	aC = y
aL:
	if aC == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bU != n {
		aC = bU
		goto aL
	}
	aa = K
	goto P
aM:
	dj = m.G18
	aD = base.B2i32(n == dj)
	goto O
aB:
	L = a5
	goto aC
aD:
	N = 0
	goto aE
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cs, b, ct, am, an, aL, cu, aM, cv, o, Q, cw, cx, cy, R int32
	var aN, S, cz, aO, aP, aQ, T, cA, cB, cC, aR, aS, p, cD, ao, q int32
	var cE, aT, ap, aU, aq, aV, cF, r, e, f, aW, cG, cH, j, cI, cJ int32
	var c, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, s, cK, ar, t, cL int32
	var a6, as, a7, a8, H, cM, u, k, cN, a9, cO, cP, cQ, cR, cS, at int32
	var ba, bb, au, cT, bc, av, bd, cU, cV, aw, cW, U, be, V, bf, bg int32
	var cX, bh, cY, bi, W, bj, bk, bl, bm, cZ, bn, c0, bo, c1, c2, bp int32
	var X, bq, br, bs, bt, c3, bu, bv, c4, bw, bx, ax, by, c5, v, g int32
	var h, bz, c6, c7, I, J, bA, bB, ay, az, bC, bD, l, w, Y, Z int32
	var bE, x, bF, bG, bH, bI, c8, bJ, bK, bL, bM, bN, bO, c9, da, bP int32
	var K, db, y, n, dc, bQ, dd, de, df, dg, dh, aA, bR, aB, bS, di int32
	var bT, aC, bU, dj, dk, aD, dl, aa, bV, ab, bW, bX, dm, bY, dn, bZ int32
	var ac, b0, b1, b2, b3, b4, b5, aE, b6, b7, ad, b8, b9, ca, cb, L int32
	var N, ae, cc, cd, aF, ce, do, cf, cg, aG, ch, ci, cj, ck, aH, aI int32
	var aJ, C, D, E, F, dp, af, ag, ah, ai, aj, ak, cl, cm, z, A int32
	var B, cn, co, i, d, al, cp, cq, cr, O, P int32
	var dq int64
	_, _ = cy, cC
	aK = 0
	cs = m.G0
	b = cs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	ct = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto b
	}
	if am == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 56562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 89434
	cA = m.G13
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, T+88888, b)
	a = m.M
b:
	cr = m.G1
	Fn3477(m, cr+56555, 985, cr+1979)
	a = m.M
	O = 0
	P = b
e:
	m.G0 = P + 64
	return O
a:
	al = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if al == 0 {
		O = i
		P = d
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cp {
		O = i
		P = d
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cq
	if cq != 0 {
		O = i
		P = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	O = i
	P = d
	goto e
S:
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ao = cD
T:
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	if q == 0 {
		goto U
	}
	cE = m.G5
	if q != cE {
		goto V
	}
U:
	aT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aT != 0 {
		ao = aT
		goto T
	}
	ap = 0
	r = ap
	e = ap
	f = ap
W:
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[74])))
	j = Fn3474(m, cH, b+56, 1)
	a = m.M
	if j == 0 {
		goto f
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	c = Fn3480(m, j, cJ)
	a = m.M
	if c == 0 {
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	if f == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if r == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j != 0 {
		goto Y
	}
	a5 = 991
Z:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ar = cK
aa:
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	if t == 0 {
		goto ab
	}
	cL = m.G5
	if t != cL {
		goto ac
	}
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if a6 != 0 {
		ar = a6
		goto aa
	}
	as = 0
	v = as
	g = as
	h = as
ad:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
ae:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c7 = m.G28
	if c6 != c7 {
		l = 0
		w = c
		Y = b + 60
		Z = -2147483647
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bA + 1
af:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
ag:
	ay = 2
	az = b + 56
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		l = J
		w = I
		Y = az
		Z = ay
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	w = I
	Y = az
	Z = ay
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	bE = 0
	x = Fn3502(m, w, Y, Z, bE)
	a = m.M
	if l == bE {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	c8 = m.G1
	if x == 0 {
		goto ah
	}
	if h == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto s
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	c9 = m.G5
	if x == c9 {
		goto c
	}
	da = m.G1
	bP = Fn3680(m, x, 2, 0)
	a = m.M
	if bP != 0 {
		ai = x
		aj = bP
		ak = c
		goto ai
	}
	C = x
	D = da + 1979
	E = 1000
	F = c
d:
	dp = m.G1
	Fn3477(m, dp+56555, E, D)
	a = m.M
	af = C
	ag = 0
	ah = F
K:
	if ah == 0 {
		z = af
		A = ag
		B = b
		goto t
	}
	ai = af
	aj = ag
	ak = ah
ai:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cl {
		z = ai
		A = aj
		B = b
		goto t
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cm
	if cm != 0 {
		z = ai
		A = aj
		B = b
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	z = ai
	A = aj
	B = b
t:
	if z == 0 {
		i = A
		d = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		i = A
		d = B
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		i = A
		d = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = A
	d = B
	goto a
aj:
	if o == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	cz = m.G5
	if S != cz {
		goto S
	}
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		i = aO
		d = b
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	i = aQ
	d = b
	goto a
G:
	if l2 != 1 {
		goto R
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = R
	goto u
H:
	cu = m.G1
	aM = 0
	cv = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, am, cu+56562, aM)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < aM {
		goto aj
	}
	if l2 != 0 {
		S = o
		goto u
	}
	if o != 0 {
		S = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 56562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 89434
	cw = m.G13
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, Q+88888, b+32)
	a = m.M
	goto b
Q:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aL {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aL + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto H
V:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
an:
	cF = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	e = cF
	f = aq
	goto W
v:
	C = 0
	D = aH
	E = aI
	F = aJ
	goto d
L:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	aH = ch
	aI = ci
	aJ = cj
	goto v
ao:
	ce = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	do = m.G1
	cf = do + 1979
	cg = 991
	aG = 0
	if ce != 0 {
		C = aG
		D = cf
		E = cg
		F = aG
		goto d
	}
	ch = cf
	ci = cg
	cj = aG
	ck = e
	goto L
ac:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bx + 1
ap:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = by + 1
aq:
	c5 = m.Env.PyException_GetTraceback(m, t)
	a = m.M
	v = t
	g = c5
	h = ax
	goto ad
f:
	H = *(*int32)(unsafe.Add(a, uint32(p)+88))
	cM = m.G3
	if H == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	if u != k {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	V = H
as:
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	cX = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bh {
		goto at
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bh + 1
at:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	if W == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if f == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	cZ = m.G5
	if e == 0 {
		i = cZ
		d = b
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	c0 = m.G5
	if 1073741823 < bn {
		i = c0
		d = b
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	c1 = m.G5
	if bo != 0 {
		i = c1
		d = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c2 = m.G5
	i = c2
	d = b
	goto a
X:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto f
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
Y:
	a5 = 0
	goto Z
g:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	if X == 0 {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if f == 0 {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	c3 = m.G1
	bu = 991
	bv = 0
	if e != 0 {
		goto au
	}
	aH = c3 + 1979
	aI = bu
	aJ = bv
	goto v
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if a9&67108864 == 0 {
		goto av
	}
	cO = Fn3499(m, u, k)
	a = m.M
	aw = cO
M:
	if aw == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(p)+88))
	U = cW
N:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = be
	if U == be {
		goto w
	}
	V = U
	goto as
av:
	cP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if -1 < cQ {
		goto h
	}
	if -1 < a9 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cR&1073741824 == 0 {
		goto h
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cS&64 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if at == 0 {
		goto aw
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if ba < 1 {
		goto g
	}
	bb = ba
	au = at + 16
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == k {
		U = H
		goto N
	}
	bc = bb + -1
	if bc == 0 {
		goto g
	}
	bb = bc
	au = au + 4
	goto ax
h:
	cV = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	aw = cV
	goto M
aw:
	av = u
ay:
	if av == 0 {
		goto az
	}
	bd = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bd != k {
		av = bd
		goto ay
	}
	U = H
	goto N
az:
	cU = m.G18
	aw = base.B2i32(k == cU)
	goto M
au:
	c4 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto ao
	}
	aH = c4 + 1979
	aI = bu
	aJ = bv
	goto v
aA:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = b6 + 1
	af = aF
	ag = aF
	ah = c
	goto K
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = v
	if ad == 0 {
		goto B
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b8 {
		goto B
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b9
	if b9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	if h == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if x != 0 {
		goto aB
	}
	L = 996
aC:
	if x != 0 {
		goto aD
	}
	N = c8 + 1979
aE:
	ae = 0
	if g == ae {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		C = ae
		D = N
		E = L
		F = c
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cd
	if cd == 0 {
		ch = N
		ci = L
		cj = c
		ck = g
		goto L
	}
	C = ae
	D = N
	E = L
	F = c
	goto d
c:
	aE = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b6 <= 1073741823 {
		goto aA
	}
	af = aE
	ag = aE
	ah = c
	goto K
ah:
	K = *(*int32)(unsafe.Add(a, uint32(s)+88))
	db = m.G46
	if K == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	if y != n {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	ab = K
aG:
	bW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	dm = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < bY {
		goto aH
	}
	dn = m.G5
	*(*int32)(unsafe.Add(a, uint32(dn))) = bY + 1
aH:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = v
	if ac == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto E
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto F
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if g == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
aF:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dc)+84))
	if bQ&67108864 == 0 {
		goto aI
	}
	dd = Fn3499(m, y, n)
	a = m.M
	aD = dd
O:
	if aD == 0 {
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)+88))
	aa = dl
P:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = bV
	if aa == bV {
		goto D
	}
	ab = aa
	goto aG
aI:
	de = *(*int32)(unsafe.Add(a, uint32(y)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+84))
	if -1 < df {
		goto j
	}
	if -1 < bQ {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(y)+84))
	if dg&1073741824 == 0 {
		goto j
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if dh&64 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+172))
	if aA == 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bR < 1 {
		goto i
	}
	aB = aA + 16
	bS = bR
aK:
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if di == n {
		aa = K
		goto P
	}
	bT = bS + -1
	if bT == 0 {
		goto i
	}
	aB = aB + 4
	bS = bT
	goto aK
j:
	dk = m.Env.PyErr_GivenExceptionMatches(m, y, n)
	a = m.M
	aD = dk
	goto O
aJ:
	aC = y
aL:
	if aC == 0 {
		goto aM
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if bU != n {
		aC = bU
		goto aL
	}
	aa = K
	goto P
aM:
	dj = m.G18
	aD = base.B2i32(n == dj)
	goto O
aB:
	L = a5
	goto aC
aD:
	N = 0
	goto aE
}
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[75])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cR, b, aT, cS, R, aU, aq, aV, ar, aW, as, cT, cU, at, aX, au int32
	var aY, S, cV, cW, cX, av, cY, cZ, aZ, aw, ax, a0, c0, a1, a2, ay int32
	var z, A, c1, c2, c3, c4, a3, a4, l, a5, c, c5, a6, c6, a7, c7 int32
	var c8, f, p, az, a8, a9, c9, da, ba, bb, bc, T, db, bd, dc, aA int32
	var U, V, W, be, X, e, D, bf, n, g, h, dd, de, bg, df, aB int32
	var bh, aC, bi, bj, aD, aE, bk, bl, dg, dh, di, bm, bn, bo, bp, bq int32
	var br, bs, dj, bt, dk, bu, dl, dm, bv, bw, bx, by, dn, bz, do, bA int32
	var dp, dq, w, bB, dr, bC, bD, bE, bF, bG, bH, bI, bJ, bK, Y, d int32
	var bL, ds, dt, bM, bN, Z, bO, du, bP, aF, bQ, bR, E, dv, dw, dx int32
	var dy, aG, bS, bT, dz, dA, dB, aa, bU, aH, bV, bW, aI, bX, F, G int32
	var bY, bZ, j, b0, b1, dC, aJ, x, H, b2, dD, dE, b3, b4, b5, b6 int32
	var b7, i, k, b8, b9, ca, cb, aK, cc, o, cd, ce, dF, aL, dG, dH int32
	var cf, cg, aM, aN, ch, ci, cj, dI, ck, cl, dJ, dK, dL, cm, cn, co int32
	var ab, cp, ac, ad, ae, af, I, aO, aP, aQ, aR, aS, cq, cr, J, K int32
	var L, N, O, cs, ct, ag, ah, ai, aj, ak, cu, q, r, y, s, t int32
	var u, v, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, B, cH int32
	var C, al, cI, cJ, am, cK, cL, P, an, dM, dN, dO, ao, cM, cN, ap int32
	var cO, cP, cQ, Q int32
	var dP int64
	_, _, _, _, _ = cX, dy, dB, dL, dO
	cR = m.G0
	b = cR - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aT = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	dP = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dP
	if l3 == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto z
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto A
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S + 18628
	cV = m.G13
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, S+88888, b+48)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ap == 0 {
		goto k
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cO {
		goto k
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cP
	if cP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	cQ = m.G1
	Fn4649(m, cQ+77701, 350, cQ+1526)
	a = m.M
	Q = 0
e:
	m.G0 = b + 128
	return Q
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cM {
		goto d
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 77831
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 18628
	dM = m.G13
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, an+88888, b+80)
	a = m.M
	goto c
aa:
	P = z + 2
	goto a
ab:
	P = z + 3
	goto a
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a5 = 0
	c = m.Env.PyList_New(m, a5)
	a = m.M
	if c != 0 {
		goto ac
	}
	B = 351
b:
	cH = m.G1
	Fn4649(m, cH+77701, B, cH+1526)
	a = m.M
	C = a5
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if am == 0 {
		Q = C
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		Q = C
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		Q = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = C
	goto e
C:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		ay = l2
		goto ad
	}
	aw = l2
	ax = b + 120 + l2<<2
	a0 = aZ
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c0 == 0 {
		P = aw
		goto a
	}
	a1 = aw + 1
	a2 = a0 + -1
	if a2 != 0 {
		aw = a1
		ax = ax + 4
		a0 = a2
		goto ae
	}
	ay = a1
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	z = ay
	A = b + 120 + ay<<2
af:
	c1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1 == 0 {
		P = z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if c2 != 0 {
		goto ag
	}
	P = z + 1
	goto a
X:
	av = 0
	cY = m.G1
	cZ = Fn4767(m, l3, aU, b+104, av, b+120, l2, R, cY+77831, av)
	a = m.M
	if cZ < av {
		goto c
	}
	goto C
z:
	if l2 != 2 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aY + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	goto f
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	as = 0
	cT = m.G1
	cU = Fn4767(m, l3, aU, b+104, as, b+120, l2, R, cT+77831, as)
	a = m.M
	if cU < as {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto C
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aq
	goto A
ag:
	c3 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if c3 == 0 {
		goto aa
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if c4 == 0 {
		goto ab
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto af
	}
	goto f
ac:
	c5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[78])))
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if a7 == 0 {
		goto al
	}
	c7 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	f = c7
am:
	p = 351
	az = 0
	if f != 0 {
		goto an
	}
	a8 = 0
	ag = a8
	ah = a8
	ai = c
	aj = p
	ak = az
m:
	cu = 0
	q = ag
	r = ah
	y = ai
	s = aj
	t = ak
	u = cu
	v = cu
g:
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cv {
		goto D
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cw
	if cw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if q == 0 {
		goto n
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto n
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if r == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto o
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if t == 0 {
		B = s
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		B = s
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		B = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	B = s
	goto b
al:
	c8 = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	f = c8
	goto am
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G20
	if a9 == c9 {
		goto ao
	}
	da = m.G21
	if a9 != da {
		goto ap
	}
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba <= 1073741823 {
		goto aq
	}
	X = 0
	e = f
	D = 0
r:
	bf = 0
	n = X
	g = bf
	h = bf
s:
	if D != 0 {
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = m.G20
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dd != de {
		goto as
	}
	if bg <= n {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(df+n<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bh < 1073741824 {
		bj = bh
		aD = aB
		goto E
	}
	aE = aB
F:
	Y = n + 1
	d = aE
at:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G21
	if bL == ds {
		goto au
	}
	dt = m.G20
	if bL != dt {
		goto av
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != 2 {
		E = bM
		goto G
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		bP = bN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = du
aw:
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bQ <= 1073741823 {
		bW = Z
		aI = aF
		bX = bQ
		goto H
	}
	F = Z
	G = aF
I:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = F
		k = G
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		b5 = F
		b6 = d
		b7 = G
		goto J
	}
	i = F
	k = G
i:
	if h == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto u
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aK = 0
	cc = Fn4853(m, i, a4)
	a = m.M
	if cc < aK {
		goto K
	}
	if cc == 0 {
		n = Y
		g = k
		h = i
		goto s
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o == 0 {
		goto K
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cd + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = i
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ce {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ce + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	dF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF <= aL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 1
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dG+aL<<2))) = o
	n = Y
	g = k
	h = i
	goto s
L:
	if 1073741823 < aA {
		X = U
		e = V
		D = W
		goto r
	}
	be = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		X = U
		e = V
		D = W
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = U
	e = V
	D = W
	goto r
ap:
	T = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if T != 0 {
		goto aA
	}
	ag = f
	ah = 0
	ai = c
	aj = p
	ak = az
	goto m
aq:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	bc = 0
	aA = bb
	U = bc
	V = f
	W = bc
	goto L
aA:
	db = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(db)+112))
	if bd == 0 {
		ag = f
		ah = T
		ai = c
		aj = p
		ak = az
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = dc
	U = -1
	V = T
	W = bd
	goto L
M:
	if K == 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		q = J
		r = e
		y = c
		s = p
		t = L
		u = N
		v = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	q = J
	r = e
	y = c
	s = p
	t = L
	u = N
	v = O
	goto g
v:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = aO
	K = aP
	L = aQ
	N = aR
	O = aS
	goto M
w:
	if h == 0 {
		J = ac
		K = g
		L = ad
		N = ae
		O = af
		goto M
	}
	I = h
	aO = ac
	aP = g
	aQ = ad
	aR = ae
	aS = af
	goto v
j:
	cp = 0
	ac = d
	ad = cp
	ae = ab
	af = cp
	goto w
O:
	co = 0
	ac = co
	ad = co
	ae = cm
	af = cn
	goto w
P:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	dI = Fn4776(m)
	a = m.M
	if dI != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ch
	ck = m.G1
	if x != 0 {
		goto aC
	}
	cl = 18628
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck + cl
	dJ = m.G38
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, ck+37992, b+32)
	a = m.M
aB:
	cm = x
	cn = 0
	goto O
aE:
	aN = 0
	I = i
	aO = aN
	aP = k
	aQ = aK
	aR = aN
	aS = aN
	goto v
h:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto R
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	if h == 0 {
		goto x
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	dj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[78])))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bu == 0 {
		goto aF
	}
	dl = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, l, bt, c)
	a = m.M
	bv = dl
aG:
	bw = 0
	if bv < bw {
		bH = bw
		bI = c
		bJ = p
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	dn = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[79])))
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bA == 0 {
		goto aH
	}
	dp = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, l, bz)
	a = m.M
	w = dp
aI:
	if w != 0 {
		goto aJ
	}
	B = 352
	goto b
ar:
	bk = m.T0[D].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		Y = n
		d = bk
		goto at
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	dg = m.G37
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = Fn4684(m, bl, dh)
	a = m.M
	if di != 0 {
		goto aK
	}
	bm = 0
	cm = bm
	cn = bm
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bj + 1
	aE = aD
	goto F
as:
	if bg <= n {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		aE = aC
		goto F
	}
	bj = bi
	aD = aC
	goto E
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aF:
	dm = m.Env.PyObject_SetAttr(m, l, bt, c)
	a = m.M
	bv = dm
	goto aG
S:
	bK = 0
	ag = bH
	ah = bK
	ai = bI
	aj = bJ
	ak = bK
	goto m
aH:
	dq = m.Env.PyObject_GetAttr(m, l, bz)
	a = m.M
	w = dq
	goto aI
aJ:
	bB = 0
	dr = m.Env.PyObject_DelItem(m, w, a4)
	a = m.M
	if !(bB <= dr) {
		bH = bB
		bI = w
		bJ = 352
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		C = bE
		goto B
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	C = bG
	goto B
J:
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	i = b5
	k = b7
	goto i
av:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aL
	}
	ab = 0
	goto j
H:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bX + 1
	F = bW
	G = aI
	goto I
aM:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		F = aa
		G = aH
		goto I
	}
	bW = aa
	aI = aH
	bX = bV
	goto H
G:
	if E < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G38
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+88972, b)
	a = m.M
	ab = 0
	goto j
au:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bR == 2 {
		goto aM
	}
	E = bR
	goto G
aO:
	aG = 0
	if E < aG {
		ab = aG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	bS = m.G1
	if E == 1 {
		goto aP
	}
	bT = 18628
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	dz = m.G38
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bS+37992, b+16)
	a = m.M
	ab = aG
	goto j
aP:
	bT = 89434
	goto aQ
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto V
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	dC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	x = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if x == 0 {
		ch = 0
		goto P
	}
	H = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if H == 0 {
		ch = 1
		goto P
	}
	b2 = 0
	dD = m.T0[aJ].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dE = Fn4773(m, dD, 2)
	a = m.M
	if !(b2 <= dE) {
		ac = b2
		ad = j
		ae = x
		af = H
		goto w
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		i = x
		k = H
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		i = x
		k = H
		goto i
	}
	b5 = x
	b6 = j
	b7 = H
	goto J
K:
	goto aE
az:
	dH = m.Env.PyList_Append(m, c, o)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	aM = 0
	if dH == aM {
		n = Y
		g = k
		h = i
		goto s
	}
	I = i
	aO = o
	aP = k
	aQ = aK
	aR = aM
	aS = aM
	goto v
aC:
	cl = 89434
	goto aD
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cz, b, aN, cA, K, aO, ai, aP, aj, aQ, ak, cB, cC, al, aR, am int32
	var aS, L, cD, cE, cF, an, cG, cH, aT, ao, ap, aU, cI, aV, aW, aq int32
	var v, w, cJ, cK, cL, cM, aX, aY, l, aZ, c, a0, cN, a1, cO, a2 int32
	var cP, cQ, f, a3, a4, cR, cS, a5, a6, a7, N, cT, a8, ar, as, a9 int32
	var cU, at, O, P, Q, ba, R, e, x, bb, n, g, h, cV, cW, bc int32
	var cX, au, bd, av, be, bf, aw, ax, bg, bh, cY, cZ, c0, ay, bi, bj int32
	var bk, bl, bm, bn, bo, c1, c2, S, bp, bq, br, bs, bt, bu, bv, c3 int32
	var az, T, bw, U, d, bx, c4, c5, by, bz, V, bA, c6, bB, aA, bC int32
	var bD, y, c7, c8, c9, da, aB, bE, bF, db, dc, dd, W, bG, aC, bH int32
	var aD, bI, bJ, z, A, bK, bL, j, bM, bN, de, aE, u, B, bO, df int32
	var dg, bP, bQ, bR, bS, bT, i, k, bU, bV, bW, bX, aF, bY, aG, dh int32
	var aH, bZ, di, X, dj, b0, b1, b2, dk, b3, b4, dl, dm, dn, Y, b5 int32
	var b6, b7, b8, Z, aa, ab, ac, aI, aJ, C, aK, aL, aM, b9, ca, D int32
	var E, F, G, H, cb, cc, p, q, r, s, t, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, o, ad, cq, cr, ae, cs, ct, I int32
	var af, do, dp, dq, ag, cu, cv, ah, cw, cx, cy, J int32
	var dr int64
	_, _, _, _, _ = cF, da, dd, dn, dq
	cz = m.G0
	b = cz - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aN = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cA
	dr = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	if l3 == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto y
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto z
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 4685
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 18628
	cD = m.G13
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, L+88888, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	cy = m.G1
	Fn4649(m, cy+4650, 363, cy+1526)
	a = m.M
	J = 0
e:
	m.G0 = b + 128
	return J
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ag == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 4685
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 18628
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, af+88888, b+80)
	a = m.M
	goto c
X:
	I = v + 2
	goto a
Y:
	I = v + 3
	goto a
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = 0
	c = m.Env.PyList_New(m, aZ)
	a = m.M
	if c != 0 {
		goto Z
	}
	a0 = m.G1
	Fn4649(m, a0+4650, 364, a0+1526)
	a = m.M
	o = aZ
b:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad == 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cq {
		goto m
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cr
	if cr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae == 0 {
		J = o
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		J = o
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	J = o
	goto e
A:
	aT = (2 - l2) & 3
	if aT == 0 {
		aq = l2
		goto aa
	}
	ao = l2
	ap = b + 120 + l2<<2
	aU = aT
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cI == 0 {
		I = ao
		goto a
	}
	aV = ao + 1
	aW = aU + -1
	if aW != 0 {
		ao = aV
		ap = ap + 4
		aU = aW
		goto ab
	}
	aq = aV
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	v = aq
	w = b + 120 + aq<<2
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if cJ == 0 {
		I = v
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if cK != 0 {
		goto ad
	}
	I = v + 1
	goto a
U:
	an = 0
	cG = m.G1
	cH = Fn4767(m, l3, aO, b+104, an, b+120, l2, K, cG+4685, an)
	a = m.M
	if cH < an {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto W
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	goto f
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = 0
	cB = m.G1
	cC = Fn4767(m, l3, aO, b+104, ak, b+120, l2, K, cB+4685, ak)
	a = m.M
	if cC < ak {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
V:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aP + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	goto z
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if cM == 0 {
		goto Y
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ac
	}
	goto f
Z:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[78])))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if a2 == 0 {
		goto ai
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	f = cP
aj:
	if f != 0 {
		goto ak
	}
	a3 = 0
	ar = a3
	as = a3
B:
	a9 = 0
	p = ar
	q = as
	r = 0
	s = a9
	t = a9
g:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto C
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if p == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto n
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if t == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = m.G1
	Fn4649(m, cp+4650, 364, cp+1526)
	a = m.M
	o = 0
	goto b
ai:
	cQ = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	f = cQ
	goto aj
h:
	bb = 0
	n = R
	g = bb
	h = bb
s:
	if x != 0 {
		goto al
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cV != cW {
		goto am
	}
	if bc <= n {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cX+n<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(au)))
	if bd < 1073741824 {
		bf = bd
		aw = au
		goto D
	}
	ax = au
E:
	U = n + 1
	d = ax
an:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = m.G21
	if bx == c4 {
		goto ao
	}
	c5 = m.G20
	if bx != c5 {
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if by != 2 {
		y = by
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		bB = bz
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bA + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bB = c6
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bC <= 1073741823 {
		aD = aA
		bI = V
		bJ = bC
		goto G
	}
	z = aA
	A = V
H:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		i = z
		k = A
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL == 0 {
		bR = z
		bS = d
		bT = A
		goto I
	}
	i = z
	k = A
j:
	if h == 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aF = 0
	bY = Fn4775(m, k, aY)
	a = m.M
	if aF <= bY {
		goto ar
	}
	aG = 0
	aI = i
	aJ = aF
	C = k
	aK = aG
	aL = aG
	aM = aG
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	D = aJ
	E = aI
	F = aK
	G = aL
	H = aM
as:
	if E == 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cc
	if cc != 0 {
		p = D
		q = e
		r = F
		s = G
		t = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	p = D
	q = e
	r = F
	s = G
	t = H
	goto g
L:
	if 1073741823 < at {
		R = O
		e = P
		x = Q
		goto h
	}
	ba = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		R = O
		e = P
		x = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = O
	e = P
	x = Q
	goto h
at:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	at = cU
	O = -1
	P = N
	Q = a8
	goto L
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = m.G20
	if a4 == cR {
		goto au
	}
	cS = m.G21
	if a4 != cS {
		goto av
	}
au:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 <= 1073741823 {
		goto aw
	}
	R = 0
	e = f
	x = 0
	goto h
av:
	N = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if N != 0 {
		goto ax
	}
	ar = f
	as = 0
	goto B
aw:
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	a7 = 0
	at = a6
	O = a7
	P = f
	Q = a7
	goto L
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+112))
	if a8 != 0 {
		goto at
	}
	ar = f
	as = N
	goto B
v:
	if h == 0 {
		D = Z
		E = g
		F = aa
		G = ab
		H = ac
		goto as
	}
	aI = g
	aJ = Z
	C = h
	aK = aa
	aL = ab
	aM = ac
	goto J
M:
	Z = 0
	aa = b6
	ab = b7
	ac = b8
	goto v
k:
	b5 = 0
	Z = d
	aa = b5
	ab = b5
	ac = Y
	goto v
ay:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dk = Fn4776(m)
	a = m.M
	if dk != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b0
	b3 = m.G1
	if u != 0 {
		goto aA
	}
	b4 = 18628
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b3 + b4
	dl = m.G38
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, b3+37992, b+32)
	a = m.M
az:
	b6 = u
	b7 = 0
	b8 = 0
	goto M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		goto O
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if h == 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bo + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	S = m.Env.PyObject_VectorcallMethod(m, c2, b+104, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto P
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if S == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto aE
	}
	o = c
	goto b
al:
	bg = m.T0[x].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bg != 0 {
		U = n
		d = bg
		goto an
	}
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto i
	}
	cY = m.G37
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = Fn4684(m, bh, cZ)
	a = m.M
	if c0 != 0 {
		goto aF
	}
	ay = 0
	b6 = ay
	b7 = ay
	b8 = ay
	goto M
D:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bf + 1
	ax = aw
	goto E
am:
	if bc <= n {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+16+n<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < be {
		ax = av
		goto E
	}
	bf = be
	aw = av
	goto D
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
R:
	if 1073741823 < az {
		o = T
		goto b
	}
	bw = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		o = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = T
	goto b
aD:
	bv = m.G1
	Fn4649(m, bv+4650, 365, bv+1526)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	az = c3
	T = 0
	goto R
aE:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	az = bu
	T = c
	goto R
S:
	goto ay
I:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	i = bR
	k = bT
	goto j
ap:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto aG
	}
	Y = 0
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
	z = aD
	A = bI
	goto H
aH:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bG + 1
aI:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= bH {
		z = aC
		A = W
		goto H
	}
	aD = aC
	bI = W
	bJ = bH
	goto G
F:
	if y < 3 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c7 = m.G1
	c8 = m.G38
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, c7+88972, b)
	a = m.M
	Y = 0
	goto k
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bD == 2 {
		goto aH
	}
	y = bD
	goto F
aJ:
	aB = 0
	if y < aB {
		Y = aB
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	bE = m.G1
	if y == 1 {
		goto aK
	}
	bF = 18628
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE + bF
	db = m.G38
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, bE+37992, b+16)
	a = m.M
	Y = aB
	goto k
aK:
	bF = 89434
	goto aL
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto T
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(de)+112))
	u = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		b0 = 0
		goto S
	}
	B = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if B == 0 {
		b0 = 1
		goto S
	}
	bO = 0
	df = m.T0[aE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dg = Fn4773(m, df, 2)
	a = m.M
	if !(bO <= dg) {
		Z = bO
		aa = u
		ab = j
		ac = B
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		i = B
		k = u
		goto j
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		i = B
		k = u
		goto j
	}
	bR = B
	bS = j
	bT = u
	goto I
ar:
	if bY == 0 {
		n = U
		g = i
		h = k
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dh <= aH {
		goto aM
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(di+aH<<2))) = i
	n = U
	g = i
	h = k
	goto s
aM:
	X = 0
	dj = m.Env.PyList_Append(m, c, i)
	a = m.M
	if dj == X {
		n = U
		g = i
		h = k
		goto s
	}
	aI = i
	aJ = aF
	C = k
	aK = X
	aL = X
	aM = X
	goto J
aA:
	b4 = 89434
	goto aB
}
func Fn4872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bO, b, ap, bP, G, aq, S, ar, T, as, U, bQ, bR, V, at, W int32
	var au, H, bS, bT, bU, X, bV, bW, av, Y, Z, aw, bX, ax, ay, aa int32
	var u, v, bY, bZ, b0, b1, az, b2, aA, b3, f, b4, aB, b5, b6, g int32
	var b7, b8, b9, ca, aC, aD, aE, aF, aG, aH, aI, aJ, cb, aK, cc, aL int32
	var cd, ce, h, aM, aN, aO, cf, cg, w, aP, ab, aQ, aR, aS, d, aT int32
	var aU, ch, aV, ci, aW, cj, ck, i, cl, cm, cn, co, aX, aY, aZ, a0 int32
	var cp, a1, cq, a2, cr, cs, c, z, ct, a3, cu, cv, ac, a4, cw, a5 int32
	var a6, cx, a7, cy, A, ad, a8, ae, a9, ba, bb, bc, B, af, bd, ag int32
	var ah, ai, cz, cA, aj, be, cB, ak, bf, cC, bg, bh, l, cD, cE, cF int32
	var cG, cH, I, bi, bj, cI, cJ, cK, bk, cL, cM, bl, cN, cO, cP, cQ int32
	var cR, bm, cS, cT, cU, cV, n, cW, cX, cY, cZ, c0, J, bn, bo, bp int32
	var bq, br, bs, c1, c2, C, bt, K, o, c3, c4, c5, c6, c7, L, bu int32
	var bv, al, am, q, e, bw, bx, c8, c9, D, by, r, j, p, bz, bA int32
	var bB, an, s, t, bC, bD, ao, bE, k, N, bF, bG, O, bH, bI, E int32
	var P, da, db, dc, Q, bJ, bK, R, bL, bM, bN, F int32
	var dd int64
	var de, df, x, y float64
	_, _ = bU, dc
	bO = m.G0
	b = bO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	dd = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto i
	}
	if G == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto t
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 36178
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 18628
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+88888, b)
	a = m.M
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	bN = m.G1
	Fn4649(m, bN+36142, 466, bN+1526)
	a = m.M
	F = 0
k:
	m.G0 = b + 80
	return F
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 36178
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 18628
	da = m.G13
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, P+88888, b+32)
	a = m.M
	goto i
M:
	E = u + 2
	goto h
N:
	E = u + 3
	goto h
l:
	b2 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[83])))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aB == 0 {
		goto O
	}
	b5 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, f, aA)
	a = m.M
	g = b5
P:
	if g != 0 {
		goto Q
	}
	ao = 468
u:
	bE = m.G1
	Fn4649(m, bE+36142, ao, bE+1526)
	a = m.M
	k = 0
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if N == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		F = k
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		F = k
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		F = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = k
	goto k
v:
	av = (2 - l2) & 3
	if av == 0 {
		aa = l2
		goto R
	}
	Y = l2
	Z = b + 72 + l2<<2
	aw = av
S:
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bX == 0 {
		E = Y
		goto h
	}
	ax = Y + 1
	ay = aw + -1
	if ay != 0 {
		Y = ax
		Z = Z + 4
		aw = ay
		goto S
	}
	aa = ax
R:
	if uint32(l2+1) < 3 {
		goto l
	}
	u = aa
	v = b + 72 + aa<<2
T:
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if bY == 0 {
		E = u
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bZ != 0 {
		goto U
	}
	E = u + 1
	goto h
J:
	X = 0
	bV = m.G1
	bW = Fn4767(m, l3, aq, b+56, X, b+72, l2, G, bV+36178, X)
	a = m.M
	if bW < X {
		goto i
	}
	goto v
s:
	if l2 != 2 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto l
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	U = 0
	bQ = m.G1
	bR = Fn4767(m, l3, aq, b+56, U, b+72, l2, G, bQ+36178, U)
	a = m.M
	if bR < U {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto v
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto t
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if b0 == 0 {
		goto M
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if b1 == 0 {
		goto N
	}
	az = u + 4
	if az != 2 {
		u = az
		v = v + 16
		goto T
	}
	goto l
O:
	b6 = m.Env.PyObject_GetAttr(m, f, aA)
	a = m.M
	g = b6
	goto P
Q:
	b7 = m.G11
	if g == b7 {
		goto w
	}
	b8 = m.G12
	if g == b8 {
		goto w
	}
	b9 = m.G5
	if g != b9 {
		goto Z
	}
w:
	ca = m.G11
	aE = base.B2i32(g == ca)
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aE != 0 {
		goto ab
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		k = aH
		goto e
	}
	aJ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	k = aJ
	goto e
f:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		k = s
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		k = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = s
	goto e
c:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		goto y
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	bB = m.G1
	Fn4649(m, bB+36142, r, bB+1526)
	a = m.M
	an = 0
	if p == an {
		k = an
		goto e
	}
	s = an
	t = p
	goto f
Z:
	aC = 0
	aD = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aC <= aD {
		aE = aD
		goto aa
	}
	r = 468
	j = g
	p = aC
	goto c
ab:
	cb = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[84])))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aL == 0 {
		goto ac
	}
	cd = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, f, aK)
	a = m.M
	h = cd
ad:
	aM = 472
	if h == 0 {
		ao = aM
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ae:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	w = m.Env.PyObject_VectorcallMethod(m, cg, b+56, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto p
	}
	ab = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		aR = ab
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ
af:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if w == 0 {
		ao = aM
		goto u
	}
	d = Fn4834(m, w, b3)
	a = m.M
	if d != 0 {
		goto ag
	}
	r = 472
	j = w
	p = 0
	goto c
ac:
	ce = m.Env.PyObject_GetAttr(m, f, aK)
	a = m.M
	h = ce
	goto ad
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	ch = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[86])))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aW == 0 {
		goto ah
	}
	cj = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, f, aV)
	a = m.M
	i = cj
ai:
	if i == 0 {
		goto A
	}
	cl = m.G11
	if i == cl {
		goto B
	}
	cm = m.G12
	if i == cm {
		goto B
	}
	cn = m.G5
	if i != cn {
		goto aj
	}
B:
	co = m.G11
	aY = base.B2i32(i == co)
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if aY == 0 {
		goto al
	}
	cp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[86])))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a2 == 0 {
		goto am
	}
	cr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	c = cr
an:
	if c == 0 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = m.G27
	if z != ct {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G27
	if a3 != cu {
		goto ap
	}
	de = *(*float64)(unsafe.Add(a, uint32(d)+8))
	df = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_gt(de, df) == 0 {
		goto b
	}
	e = 1
a:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto D
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	c8 = m.G12
	c9 = m.G11
	if e != 0 {
		goto aq
	}
	D = c8
ar:
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		s = D
		t = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = by + 1
	s = D
	t = d
	goto f
ah:
	ck = m.Env.PyObject_GetAttr(m, f, aV)
	a = m.M
	i = ck
	goto ai
d:
	if 0 <= q {
		e = q
		goto a
	}
	r = 473
	j = c
	p = d
	goto c
q:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	q = am
	goto d
E:
	o = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if o != 0 {
		goto as
	}
	r = 473
	j = c
	p = d
	goto c
m:
	e = base.B2i32(0 < K)
	goto a
r:
	if C == 0 {
		e = af
		goto a
	}
	if A&2 != 0 {
		goto at
	}
	bt = C
au:
	K = bt
	goto m
b:
	e = 0
	goto a
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = c1 - c2
	goto r
A:
	bs = m.G1
	Fn4649(m, bs+36142, 473, bs+1526)
	a = m.M
	s = 0
	t = d
	goto f
aj:
	aX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto ak
	}
	r = 473
	j = i
	p = d
	goto c
al:
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		s = bp
		t = d
		goto f
	}
	br = m.G12
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	s = br
	t = d
	goto f
am:
	cs = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	c = cs
	goto an
F:
	e = base.B2i32(0 < bk)
	goto a
g:
	n = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if n != 0 {
		goto aw
	}
	r = 473
	j = c
	p = d
	goto c
ao:
	cx = m.G26
	if z != cx {
		goto ax
	}
	if d == c {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G26
	if a7 != cy {
		goto ay
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != ad {
		goto az
	}
	B = int32(uint32(A) >> 3)
aA:
	af = 0
	if B == af {
		e = af
		goto a
	}
	if B == 1 {
		goto av
	}
	bd = B<<2 + 8
	ag = B
	ah = d + bd
	ai = c + bd
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = cz - cA
	if uint32(ag) < 2 {
		C = aj
		goto r
	}
	be = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + be
		ai = ai + be
		goto aB
	}
	C = aj
	goto r
ap:
	cv = m.G26
	if a3 != cv {
		goto g
	}
	x = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ac) {
		goto aC
	}
	a4 = 1
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_gt(x, base.F64_convert_i32_s(cw*(a4-ac&3))) == 0 {
		goto b
	}
	e = a4
	goto a
aC:
	if uint64(base.I64_reinterpret_f64(x)<<1) < 18437736874454810624 {
		goto aD
	}
	if base.F64_gt(x, float64(0)) == 0 {
		goto b
	}
	e = 1
	goto a
aD:
	a5 = ac & 3
	if base.F64_ge(x, float64(0)) == 0 {
		goto aE
	}
	a6 = 1
	if uint32(a6) < uint32(a5) {
		e = a6
		goto a
	}
	if base.F64_lt(x, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto E
aE:
	if a5 == 0 {
		goto b
	}
	if base.F64_gt(x, float64(-1.073741824e+09)) == 0 {
		goto E
	}
	e = 1
	goto a
ax:
	cI = m.G10
	if z != cI {
		goto aF
	}
	if d == c {
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = m.G10
	if cJ != cK {
		goto g
	}
	bk = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if bk != -1 {
		goto F
	}
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto F
	}
	r = 473
	j = c
	p = d
	goto c
ay:
	cB = m.G27
	if a7 != cB {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ak) {
		goto aG
	}
	bf = 1
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_lt(y, base.F64_convert_i32_s(cC*(bf-ak&3))) != 0 {
		e = bf
		goto a
	}
	goto b
az:
	a8 = 3
	ae = A & a8
	a9 = ad & a8
	if !(uint32(ae) <= uint32(a9)) {
		K = -1
		goto m
	}
	if !(uint32(a9) <= uint32(ae)) {
		K = 1
		goto m
	}
	ba = 3
	bb = int32(uint32(A) >> (uint(ba) % 32))
	bc = (bb - int32(uint32(ad)>>(uint(ba)%32))) * (1 - ae)
	if bc != 0 {
		K = bc
		goto m
	}
	B = bb
	goto aA
aG:
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto aH
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto b
	}
	e = 1
	goto a
aH:
	bg = ak & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto aI
	}
	bh = 1
	if uint32(bh) < uint32(bg) {
		goto b
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		e = bh
		goto a
	}
aJ:
	l = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if l != 0 {
		goto aK
	}
	r = 473
	j = c
	p = d
	goto c
aI:
	if bg == 0 {
		e = 1
		goto a
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto aJ
aK:
	cD = m.G11
	if l == cD {
		goto G
	}
	cE = m.G12
	if l == cE {
		goto G
	}
	cF = m.G5
	if l != cF {
		goto aL
	}
G:
	cG = m.G11
	I = base.B2i32(l == cG)
aM:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		q = I
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj == 0 {
		al = l
		am = I
		goto q
	}
	q = I
	goto d
aL:
	cH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	I = cH
	goto aM
aF:
	cM = m.G32
	if z != cM {
		goto aN
	}
	if d == c {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G32
	if bl != cN {
		goto aO
	}
	cO = Fn4873(m, d, c)
	a = m.M
	e = cO
	goto a
aN:
	cR = m.G41
	if z != cR {
		goto g
	}
	if d == c {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G41
	if bm != cS {
		goto aP
	}
	cT = Fn4875(m, d, c)
	a = m.M
	e = cT
	goto a
aO:
	cP = m.G41
	if bl != cP {
		goto g
	}
	cQ = Fn4874(m, d, c)
	a = m.M
	e = cQ
	goto a
aP:
	cU = m.G32
	if bm != cU {
		goto g
	}
	cV = Fn4876(m, d, c)
	a = m.M
	e = cV
	goto a
aw:
	cW = m.G11
	if n == cW {
		goto H
	}
	cX = m.G12
	if n == cX {
		goto H
	}
	cY = m.G5
	if n != cY {
		goto aQ
	}
H:
	cZ = m.G11
	J = base.B2i32(n == cZ)
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		q = J
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		q = J
		goto d
	}
	al = n
	am = J
	goto q
aQ:
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	J = c0
	goto aR
at:
	bt = 0 - C
	goto au
as:
	c3 = m.G11
	if o == c3 {
		goto I
	}
	c4 = m.G12
	if o == c4 {
		goto I
	}
	c5 = m.G5
	if o != c5 {
		goto aS
	}
I:
	c6 = m.G11
	L = base.B2i32(o == c6)
aT:
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bu {
		q = L
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	if bv != 0 {
		q = L
		goto d
	}
	al = o
	am = L
	goto q
aS:
	c7 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	L = c7
	goto aT
aq:
	D = c9
	goto ar
}
func Fn6003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, cB, b, ad, v, cC, ae, r, cD, aA, af, aB, ag, aC, cE, K int32
	var c, d, aD, aE, cF, ah, cG, C, aF, aG, cH, cI, cJ, aH, g, cK int32
	var aI, cL, aJ, cM, cN, e, aK, aL, cO, cP, w, x, aM, aN, ai, aj int32
	var aO, aP, L, l, s, N, aQ, y, aR, aS, aT, aU, aV, aW, O, aX int32
	var aY, aZ, a0, a1, a2, D, P, a3, a4, f, a5, Q, a6, a7, a8, a9 int32
	var ba, R, bb, bc, S, bd, cQ, T, t, n, cR, be, cS, cT, cU, cV int32
	var cW, ak, bf, al, bg, cX, bh, am, bi, cY, cZ, an, U, c0, ao, c1 int32
	var E, bj, bk, c2, c3, c4, bl, h, c5, bm, c6, bn, c7, c8, i, bo int32
	var bp, bq, c9, da, ap, aq, br, bs, bt, bu, bv, z, F, bw, db, dc int32
	var o, bx, by, bz, bA, ar, bB, bC, dd, as, de, G, bD, bE, df, dg int32
	var dh, bF, j, di, bG, dj, bH, dk, dl, k, bI, bJ, bK, dm, dn, at int32
	var au, bL, bM, bN, bO, bP, bQ, A, H, V, bR, bS, bT, bU, bV, bW int32
	var bX, av, bY, bZ, aw, b0, b1, ax, b2, b3, b4, W, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, I, ce, p, q, B, J, cf, X, cg, ch, ci int32
	var cj, ck, cl, Y, cm, cn, Z, co, cp, aa, cq, cr, cs, ct, cu, cv int32
	var cw, ay, ab, ac, cx, cy, cz, cA, u int32
	az = 0
	cB = m.G0
	b = cB - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	ad = b + 16
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ae = cC
U:
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 0 {
		goto V
	}
	cD = m.G5
	if r != cD {
		goto W
	}
V:
	aA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aA != 0 {
		ae = aA
		goto U
	}
	af = 0
	K = af
	c = af
	d = af
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[87])))
	ah = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[88])))
	cG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ah, cG)
	a = m.M
	if C == aD {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		g = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aF + 1
	g = C
A:
	cK = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[89])))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aJ == 0 {
		goto Z
	}
	cM = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	e = cM
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if e == 0 {
		f = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = m.G28
	if cO == cP {
		goto ab
	}
	L = ad
	l = 0
	s = e
	N = -2147483648
f:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	y = Fn5873(m, s, L, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	if l == aQ {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	if y == aV {
		goto ac
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	O = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = K
	if O == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if c == 0 {
		u = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		u = y
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		cz = c
		cA = y
		goto D
	}
	u = y
b:
	m.G0 = b + 32
	return u
W:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aB + 1
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ae:
	cE = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	K = r
	c = cE
	d = ag
	goto X
D:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	u = cA
	goto b
a:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q == a5 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	if f == a8 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if R == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	bd = *(*int32)(unsafe.Add(a, uint32(v)+88))
	cQ = m.G68
	T = 36
	if bd == S {
		I = T
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	n = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if t == n {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if be&67108864 == 0 {
		goto af
	}
	cS = Fn6004(m, t, n)
	a = m.M
	an = cS
E:
	if an == 0 {
		I = T
		goto c
	}
m:
	U = m.G1
	Fn5875(m, U+27025, 36, U+1686)
	a = m.M
	Fn6005(m, v, b+28, b+20, b+24)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[87])))
	ao = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[90])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if E == 0 {
		goto ag
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		h = E
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
	h = E
F:
	c5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[91])))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bn == 0 {
		goto ah
	}
	c7 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, h, bm)
	a = m.M
	i = c7
ai:
	bo = 40
	if i != 0 {
		goto aj
	}
	p = S
	q = h
	B = 0
	J = bo
d:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+92))
	X = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = K
	if X == 0 {
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto p
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Y == 0 {
		goto q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
s:
	if p == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cw = m.G1
	Fn5875(m, cw+27025, J, cw+1686)
	a = m.M
	ay = 0
	if B == ay {
		u = ay
		goto b
	}
	ab = ay
	ac = B
ak:
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cx {
		u = ab
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cy
	if cy != 0 {
		u = ab
		goto b
	}
	cz = ac
	cA = ab
	goto D
Y:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto G
	}
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aG, cI)
	a = m.M
	if cJ != 0 {
		goto al
	}
	f = 0
	goto a
G:
	aH = Fn5878(m, ah)
	a = m.M
	if aH != 0 {
		g = aH
		goto A
	}
	f = 0
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
Z:
	cN = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	e = cN
	goto aa
ab:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
am:
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	ai = 1
	aj = b + 12
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		L = aj
		l = w
		s = x
		N = ai
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		L = aj
		l = w
		s = x
		N = ai
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = aj
	l = w
	s = x
	N = ai
	goto f
ac:
	D = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P == D {
		f = D
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		f = D
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		f = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = D
	goto a
c:
	ce = 0
	p = S
	q = ce
	B = ce
	J = I
	goto d
af:
	cT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+84))
	if -1 < cU {
		goto e
	}
	if -1 < be {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if cV&1073741824 == 0 {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if cW&64 == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)+172))
	if ak == 0 {
		goto ao
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if bf < 1 {
		I = T
		goto c
	}
	al = ak + 16
	bg = bf
ap:
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if cX == n {
		goto m
	}
	bh = bg + -1
	if bh == 0 {
		I = T
		goto c
	}
	al = al + 4
	bg = bh
	goto ap
e:
	cZ = m.Env.PyErr_GivenExceptionMatches(m, t, n)
	a = m.M
	an = cZ
	goto E
ao:
	am = t
aq:
	if am == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if bi != n {
		am = bi
		goto aq
	}
	goto m
ar:
	cY = m.G18
	an = base.B2i32(n == cY)
	goto E
H:
	I = 40
	goto c
ag:
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk == 0 {
		goto as
	}
	c2 = m.G15
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bk, c3)
	a = m.M
	if c4 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bl = Fn5878(m, ao)
	a = m.M
	if bl == 0 {
		goto H
	}
	h = bl
	goto F
ah:
	c8 = m.Env.PyObject_GetAttr(m, h, bm)
	a = m.M
	i = c8
	goto ai
aj:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	da = m.G28
	if c9 == da {
		goto at
	}
	bv = ad
	z = 0
	F = i
	bw = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	o = Fn5873(m, F, bv, bw)
	a = m.M
	if z == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	ar = 0
	if o != 0 {
		goto av
	}
	bB = 0
	p = bB
	q = ar
	B = bB
	J = bo
	goto d
at:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < br {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = br + 1
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bs + 1
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bv = b + 12
	z = aq
	F = ap
	bw = 2
	goto au
av:
	bC = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[88])))
	de = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dd, as, de)
	a = m.M
	if G == 0 {
		goto ay
	}
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		j = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bD + 1
	j = G
L:
	di = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[93])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bH == 0 {
		goto az
	}
	dk = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, j, bG)
	a = m.M
	k = dk
aA:
	bI = 41
	if k == 0 {
		p = j
		q = ar
		B = o
		J = bI
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = m.G28
	if dm == dn {
		goto aB
	}
	bP = -2147483647
	bQ = ad
	A = 0
	H = k
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	V = Fn5873(m, H, bQ, bP)
	a = m.M
	if A == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	if V != 0 {
		goto aD
	}
	cc = 0
	cd = bI
aE:
	p = 0
	q = cc
	B = o
	J = cd
	goto d
O:
	cc = ar
	cd = 41
	goto aE
ay:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aF
	}
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bE, dg)
	a = m.M
	if dh == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bF = Fn5878(m, as)
	a = m.M
	if bF == 0 {
		goto O
	}
	j = bF
	goto L
az:
	dl = m.Env.PyObject_GetAttr(m, j, bG)
	a = m.M
	k = dl
	goto aA
aB:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bM + 1
aH:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	bP = 2
	bQ = b + 12
	A = au
	H = at
	goto aC
aD:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
aI:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b0 {
		goto S
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b1
	if b1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	W = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b5
	if W == b5 {
		goto x
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto x
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	if d == 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		goto y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b9
	if b9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		goto z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cb
	if cb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	ab = o
	ac = o
	goto ak
}
func Fn6640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, cc, b, e, cd, ce, an, cf, cg, ch, S, ao, ci, cj, ap, ck int32
	var cl, cm, d, N, cn, y, co, cp, T, cq, cr, cs, ct, f, cu, cv int32
	var cw, cx, cy, U, aq, ar, z, as, at, au, cz, V, cA, A, av, aw int32
	var cB, cC, cD, ax, cE, cF, cG, ay, B, cH, cI, g, cJ, cK, s, n int32
	var az, aA, aB, aC, aD, cL, aE, W, aF, cM, aG, aH, aI, o, C, aJ int32
	var aK, D, aL, aM, aN, aO, aP, aQ, aR, aS, cN, X, cO, E, aT, aU int32
	var cP, cQ, cR, aV, aW, aX, Y, Z, aY, aZ, h, cS, cT, aa, ab, a0 int32
	var a1, a2, a3, p, a4, j, a5, ac, cU, cV, q, a6, F, a7, a8, a9 int32
	var ba, bb, bc, bd, cW, k, cX, cY, ad, ae, be, bf, bg, bh, t, G int32
	var bi, bj, cZ, c0, c1, bk, H, bl, bm, bn, bo, bp, bq, br, bs, af int32
	var bt, bu, bv, bw, c2, O, bx, by, bz, u, v, r, bA, bB, P, Q int32
	var bC, bD, i, c3, c4, ag, ah, bE, bF, bG, bH, bI, I, bJ, w, ai int32
	var J, bK, bL, bM, bN, bO, c5, l, c6, c7, aj, ak, bP, bQ, bR, bS int32
	var K, x, bT, bU, c8, c9, da, bV, L, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, al, b4, b5, b6, b7, db, R, b8, b9, c, dc, ca, dd, cb int32
	am = 0
	cc = m.G0
	b = cc - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cd {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
		cb = am
	}
P:
	m.G0 = b + 32
	return cb
h:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cb = dd
	goto P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6341(m, l0)
	a = m.M
	goto h
a:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dc == 0 {
		goto b
	}
	ca = m.G1
	Fn6537(m)
	a = m.M
	Fn6328(m, ca+54592, c, ca+2057)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
d:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < b7 {
		goto b
	}
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(db))) = b7 + 1
	goto b
j:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G28
	if c3 == c4 {
		goto R
	}
	bI = b + 4
	I = i
	bJ = -2147483648
	w = 0
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	J = Fn6326(m, I, bI, bJ, ai)
	a = m.M
	if w == ai {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if J != 0 {
		goto T
	}
	c = 645
	goto a
r:
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		c = Q
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		c = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	c = Q
	goto a
c:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto s
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if u == 0 {
		c = v
		goto a
	}
	P = u
	Q = v
	goto r
U:
	bz = 655
	if j == 0 {
		P = p
		Q = bz
		goto r
	}
	u = p
	v = bz
	r = j
	goto c
V:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto h
e:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		goto b
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bw + 1
	goto b
m:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G28
	if cS == cT {
		goto W
	}
	p = h
	a4 = b + 4
	j = 0
	a5 = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	ac = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	q = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[97])))
	if q == 0 {
		goto U
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a6 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a6 + 1
Y:
	F = m.Env.PyObject_Vectorcall(m, p, a4, a5, q)
	a = m.M
	if j == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if F != 0 {
		goto Z
	}
	c = 655
	goto a
aa:
	u = 0
	v = 653
	r = g
	goto c
ab:
	Y = 653
	Z = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY <= 1073741823 {
		goto ac
	}
	u = Z
	v = Y
	r = s
	goto c
v:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		c = N
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		c = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = N
	goto a
O:
	if l2 != 0 {
		goto e
	}
	c = 656
	goto a
ad:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[98])))
	ay = m.Env.PySequence_Contains(m, cF, cG)
	a = m.M
	if 0 <= ay {
		goto ae
	}
	c = 652
	goto a
N:
	if l2 != 0 {
		goto d
	}
	c = 646
	goto a
M:
	ce = m.G5
	if l2 == ce {
		goto af
	}
	an = 643
	if l2 == 0 {
		c = an
		goto a
	}
	cf = m.G1
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+48817)
	a = m.M
	c = an
	goto a
af:
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ci = m.G9
	cj = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94])))
	if ao == ci {
		goto ag
	}
	ck = m.G22
	if ao != ck {
		goto ah
	}
ag:
	cl = Fn6569(m, S, ap)
	a = m.M
	d = cl
ai:
	N = 644
	if d == 0 {
		c = N
		goto a
	}
	cn = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[99])))
	co = m.G5
	if y != co {
		goto aj
	}
	cp = m.G5
	if d != cp {
		goto f
	}
	z = 1
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if z == 0 {
		goto ad
	}
	au = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[100])))
	V = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[101])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cz, V, cA)
	a = m.M
	if A == 0 {
		goto ak
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		i = A
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = av + 1
	i = A
	goto j
ah:
	cm = m.Env.PyObject_GetItem(m, S, ap)
	a = m.M
	d = cm
	goto ai
f:
	f = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	cu = m.G11
	if f == cu {
		goto x
	}
	cv = m.G12
	if f == cv {
		goto x
	}
	cw = m.G5
	if f != cw {
		goto al
	}
x:
	cx = m.G11
	U = base.B2i32(f == cx)
am:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	if U < 0 {
		goto v
	}
	z = U
	goto g
aj:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G27
	if T == cq {
		goto f
	}
	cr = m.G26
	if T != cr {
		goto an
	}
	if d != y {
		goto f
	}
	z = 1
	goto g
an:
	cs = m.G10
	if T != cs {
		goto f
	}
	if d == y {
		z = 1
		goto g
	}
	ct = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(ct != 0)
	goto g
al:
	cy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = cy
	goto am
ak:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto z
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aw, cC)
	a = m.M
	if cD != 0 {
		goto ao
	}
	c = 645
	goto a
z:
	ax = Fn6335(m, V)
	a = m.M
	if ax != 0 {
		i = ax
		goto j
	}
	c = 645
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ae:
	if ay != 1 {
		goto ap
	}
	B = 653
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[102])))
	g = Fn6325(m, cI)
	a = m.M
	if g == 0 {
		c = B
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cK = m.G28
	if cJ != cK {
		goto aq
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aA + 1
as:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	aD = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[97])))
	if aE == 0 {
		goto ab
	}
	aH = 1
	aI = b
	o = aE
	C = s
	aJ = n
at:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
au:
	D = m.Env.PyObject_Vectorcall(m, C, aI, aH, o)
	a = m.M
	Fn6289(m, aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if D == 0 {
		c = B
		goto a
	}
	aP = 0
	Fn6363(m, D, aP, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		c = B
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	goto a
ap:
	aS = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[100])))
	X = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[103])))
	cO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cN, X, cO)
	a = m.M
	if E == 0 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		h = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aT + 1
	h = E
	goto m
aq:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	aF = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cM
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[97])))
	if aG == W {
		goto aa
	}
	aH = -2147483648
	aI = b + 4
	o = aG
	C = g
	aJ = W
	goto at
av:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto D
	}
	cP = m.G15
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, aU, cQ)
	a = m.M
	if cR != 0 {
		goto aw
	}
	c = 655
	goto a
D:
	aV = Fn6335(m, X)
	a = m.M
	if aV != 0 {
		h = aV
		goto m
	}
	c = 655
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ac:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		u = Z
		v = Y
		r = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = Z
	v = Y
	r = s
	goto c
W:
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1 + 1
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	p = aa
	a4 = b
	j = ab
	a5 = 2
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		k = F
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bd + 1
	cW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = cW
az:
	cX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cY = m.G28
	if cX == cY {
		goto aA
	}
	t = 0
	G = k
	bi = -2147483645
	bj = b | 4
aB:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1
	bk = 0
	H = Fn6326(m, G, bj, bi, bk)
	a = m.M
	if t == bk {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto o
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bp = 656
	if H == 0 {
		c = bp
		goto a
	}
	bq = Fn6536(m, l0, H, b+28)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		goto G
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if bq == 1 {
		goto V
	}
	if bq != 0 {
		c = bp
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto e
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	t = ae
	G = ad
	bi = 4
	bj = b
	goto aB
R:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bE + 1
aE:
	bF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bI = b
	I = ag
	bJ = 1
	w = ah
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		l = J
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bO + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l = c5
aG:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c7 = m.G28
	if c6 == c7 {
		goto aH
	}
	K = l
	x = 0
	bT = -2147483645
	bU = b | 4
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = da
	bV = 0
	L = Fn6326(m, K, bU, bT, bV)
	a = m.M
	if x == bV {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto J
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	b0 = 646
	if L == 0 {
		c = b0
		goto a
	}
	b1 = Fn6536(m, l0, L, b+28)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto K
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	if b3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	if b1 == 1 {
		goto Q
	}
	if b1 != 0 {
		c = b0
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto d
aH:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bP {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + 1
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bQ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bQ + 1
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	K = aj
	x = ak
	bT = 4
	bU = b
	goto aI
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cg, b, ch, ah, ai, aD, aj, ci, cj, w, R, ck, cl, cm, S int32
	var aE, s, aF, o, aG, T, cn, co, cp, aH, aI, cq, aJ, cr, aK, cs int32
	var ct, f, aL, aM, aN, cu, aO, cv, aP, cw, cx, C, cy, cz, p, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, cA, cB, aY, aZ, a0, I, cC, a1, cD int32
	var U, ak, V, W, a2, X, d, J, a3, r, g, q, cE, cF, a4, cG int32
	var al, a5, am, a6, an, a7, ao, a8, a9, cH, cI, cJ, ba, bb, bc, bd int32
	var x, c, be, bf, bg, bh, cK, cL, h, bi, bj, D, ap, cM, cN, cO int32
	var cP, bk, bl, y, bm, bn, bo, cQ, cR, u, bp, bq, K, aq, e, br int32
	var bs, cS, ar, bt, bu, Y, bv, cT, cU, bw, bx, cV, cW, L, by, bz int32
	var cX, bA, bB, cY, bC, bD, cZ, c0, E, bE, bF, c1, bG, bH, c2, c3 int32
	var c4, bI, c5, bJ, c6, c7, F, c8, Z, c9, da, db, dc, N, bK, bL int32
	var bM, dd, bN, de, bO, bP, bQ, bR, bS, as, bT, O, bU, bV, bW, bX int32
	var bY, bZ, b0, G, b1, i, j, k, l, n, b2, b3, at, au, av, aw int32
	var ax, b4, ay, az, aA, H, b5, b6, aa, ab, ac, b7, df, ad, ae, aB int32
	var af, b8, z, A, B, b9, ca, cb, cc, t, v, ag, cd, ce, cf, P int32
	var Q int32
	var dg int64
	_, _ = cm, cp
	aC = 0
	cg = m.G0
	b = cg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	ch = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == aC {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto b
	}
	if ah == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 12502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 89434
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, T+88888, b)
	a = m.M
b:
	cf = m.G1
	Fn7211(m, cf+12486, 183, cf+2436)
	a = m.M
	P = b
	Q = 0
f:
	m.G0 = P + 80
	return Q
e:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if ag == 0 {
		P = t
		Q = v
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cd {
		P = t
		Q = v
		goto f
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce
	if ce != 0 {
		P = t
		Q = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	P = t
	Q = v
	goto f
Q:
	cq = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[105])))
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aK == 0 {
		goto R
	}
	cs = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, s, aJ)
	a = m.M
	f = cs
S:
	aL = 0
	aM = 185
	if f == aL {
		goto T
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aN + 1
U:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[106])))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aP == 0 {
		goto V
	}
	cw = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, s, aO)
	a = m.M
	C = cw
W:
	if C == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	p = m.Env.PyObject_VectorcallMethod(m, cz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aT
	if aT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p != 0 {
		goto Y
	}
T:
	aW = 0
	aa = aW
	ab = aW
	ac = aM
h:
	b7 = m.G1
	Fn7211(m, b7+12486, ac, b7+2436)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aa
	ae = ab
	aB = df
	af = aL
Z:
	if 1073741823 < aB {
		z = ad
		A = ae
		B = af
		goto i
	}
	b8 = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b8
	if b8 != 0 {
		z = ad
		A = ae
		B = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	z = ad
	A = ae
	B = af
i:
	if A == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	if z == 0 {
		t = b
		v = B
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cb {
		t = b
		v = B
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	if cc != 0 {
		t = b
		v = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = b
	v = B
	goto e
aa:
	if w == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
k:
	aF = 0
	o = m.Env.PyList_New(m, aF)
	a = m.M
	if o != 0 {
		goto Q
	}
	aG = m.G1
	Fn7211(m, aG+12486, 184, aG+2436)
	a = m.M
	t = b
	v = aF
	goto e
q:
	if l2 != 1 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	s = S
	goto k
r:
	aj = 0
	ci = m.G1
	cj = Fn7273(m, l3, l1+l2<<2, b+64, aj, b+60, l2, ah, ci+12502, aj)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cj < aj {
		goto aa
	}
	if l2 != 0 {
		s = w
		goto k
	}
	if w != 0 {
		s = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 12502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 89434
	ck = m.G13
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, R+88888, b+32)
	a = m.M
	goto b
O:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	goto r
R:
	ct = m.Env.PyObject_GetAttr(m, s, aJ)
	a = m.M
	f = ct
	goto S
l:
	if H == 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto m
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	aa = az
	ab = ay
	ac = aA
	goto h
v:
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b4
	if b4 != 0 {
		ay = at
		az = au
		aA = aw
		H = ax
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ay = at
	az = au
	aA = aw
	H = ax
	goto l
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b2 {
		ay = i
		az = j
		aA = l
		H = n
		goto l
	}
	b3 = b2
	at = i
	au = j
	av = k
	aw = l
	ax = n
	goto v
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	G = 0
	b1 = 185
	if I == G {
		aa = G
		ab = G
		ac = b1
		goto h
	}
	i = G
	j = G
	k = I
	l = b1
	n = G
	goto a
y:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	i = bU
	j = bW
	k = bX
	l = bY
	n = 0
	goto a
X:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		aa = bR
		ab = bR
		ac = aM
		goto h
	}
	as = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	bT = 185
	O = 0
	if as != 0 {
		b3 = as
		at = O
		au = O
		av = f
		aw = bT
		ax = O
		goto v
	}
	bU = O
	bV = f
	bW = O
	bX = f
	bY = bT
	goto y
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cA = m.G20
	if aX == cA {
		goto ad
	}
	cB = m.G21
	if aX != cB {
		goto ae
	}
ad:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY <= 1073741823 {
		goto af
	}
	X = 0
	d = p
	J = 0
n:
	a3 = 0
	r = X
	g = a3
	q = a3
c:
	if J != 0 {
		goto ag
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G20
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cE != cF {
		goto ah
	}
	if a4 <= r {
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(cG+r<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a5 < 1073741824 {
		an = al
		a7 = a5
		goto z
	}
	ao = al
A:
	x = r + 1
	c = ao
ai:
	if q == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
aj:
	bh = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, cL, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	D = 0
	ap = 186
	if h == D {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	cM = m.G11
	if h == cM {
		goto C
	}
	cN = m.G12
	if h == cN {
		goto C
	}
	cO = m.G5
	if h != cO {
		goto ak
	}
C:
	cP = m.G11
	bl = base.B2i32(h == cP)
al:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if bl != 0 {
		goto am
	}
	if 1073741823 < y {
		goto D
	}
	bm = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
an:
	bo = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, cR, b+64, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if u == 0 {
		i = c
		j = g
		k = d
		l = ap
		n = D
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	if K == 1073741823 {
		e = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	if K == 0 {
		aq = u
		goto F
	}
	e = u
d:
	if g == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto p
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bs
	if bs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	cS = m.G5
	if e == cS {
		goto ao
	}
	ar = 0
	bt = m.Env.PySequence_Contains(m, o, e)
	a = m.M
	if ar <= bt {
		goto ap
	}
	i = c
	j = e
	k = d
	l = 187
	n = ar
	goto a
V:
	cx = m.Env.PyObject_GetAttr(m, s, aO)
	a = m.M
	C = cx
	goto W
G:
	if 1073741823 < ak {
		X = U
		d = V
		J = W
		goto n
	}
	a2 = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		X = U
		d = V
		J = W
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	X = U
	d = V
	J = W
	goto n
ae:
	I = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if I == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	if a1 == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	U = -1
	ak = cD
	V = I
	W = a1
	goto G
af:
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a0 = 0
	U = a0
	ak = aZ
	V = p
	W = a0
	goto G
aq:
	c4 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[105])))
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bJ == 0 {
		goto ar
	}
	c6 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, s, bI)
	a = m.M
	F = c6
as:
	c8 = m.G5
	if F != 0 {
		goto at
	}
	i = c
	j = c8
	k = d
	l = 196
	n = D
	goto a
g:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if bc <= 1073741823 {
		goto au
	}
	z = g
	A = q
	B = o
	goto i
ag:
	a8 = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if a8 != 0 {
		x = r
		c = a8
		goto ai
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto g
	}
	cH = m.G37
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn7303(m, a9, cI)
	a = m.M
	if cJ != 0 {
		goto av
	}
	i = q
	j = g
	k = d
	l = 185
	n = 0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(an))) = a7 + 1
	ao = an
	goto A
ah:
	if a4 <= r {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16+r<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		ao = am
		goto A
	}
	an = am
	a7 = a6
	goto z
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
au:
	bd = bc + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	ad = g
	ae = q
	aB = bd
	af = o
	goto Z
ak:
	bk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto al
	}
	i = c
	j = g
	k = d
	l = ap
	n = h
	goto a
F:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = aq
	goto d
am:
	if 1073741823 < y {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y + 1
	if y == 1073741823 {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		e = h
		goto d
	}
	aq = h
	goto F
ao:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aw:
	bx = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	cX = m.G5
	if L != 0 {
		goto ax
	}
	i = c
	j = cX
	k = d
	l = 191
	n = D
	goto a
ap:
	if bt != 0 {
		r = x
		g = e
		q = c
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu <= Y {
		goto J
	}
	if Y <= bu>>1 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bv + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y + 1
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(cT+Y<<2))) = e
	r = x
	g = e
	q = c
	goto c
J:
	cU = m.Env.PyList_Append(m, o, e)
	a = m.M
	if cU != -1 {
		r = x
		g = e
		q = c
		goto c
	}
	i = c
	j = e
	k = d
	l = 189
	n = ar
	goto a
ax:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	cY = m.G5
	if L != cY {
		r = x
		g = e
		q = c
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
az:
	bD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto L
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	c1 = m.G5
	if E == 0 {
		i = c
		j = c1
		k = d
		l = 192
		n = D
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c2 = m.G5
	if E != c2 {
		r = x
		g = e
		q = c
		goto c
	}
aA:
	goto aq
M:
	c3 = m.G5
	if E != c3 {
		r = x
		g = e
		q = c
		goto c
	}
	goto aA
ar:
	c7 = m.Env.PyObject_GetAttr(m, s, bI)
	a = m.M
	F = c7
	goto as
at:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	db = m.G38
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	N = Fn7206(m, dc, b+68, -2147483646)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	bM = 195
	dd = m.G5
	if N == 0 {
		i = c
		j = dd
		k = d
		l = bM
		n = Z
		goto a
	}
	Fn7286(m, N)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	de = m.G5
	if 1073741823 < bN {
		i = c
		j = de
		k = d
		l = bM
		n = Z
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	bP = 195
	bQ = m.G5
	if bO == 0 {
		bU = c
		bV = N
		bW = bQ
		bX = d
		bY = bP
		goto y
	}
	i = c
	j = bQ
	k = d
	l = bP
	n = Z
	goto a
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b0, b, b1, R, S, ae, T, b2, b3, n, D, b4, b5, b6, E int32
	var af, f, U, b7, ag, b8, ah, b9, F, ca, cb, cc, ai, aj, cd, j int32
	var ce, ak, al, o, cf, am, an, ao, c, cg, ap, aq, p, ar, as, at int32
	var G, ch, q, au, ci, H, V, av, aw, ax, ay, A, u, az, aA, aB int32
	var B, aC, aD, aE, aF, aG, aH, aI, aJ, aK, I, cj, W, r, ck, aL int32
	var X, aM, Y, aN, cl, s, d, e, cm, aO, cn, aP, co, cp, cq, cr int32
	var aQ, cs, aR, ct, aS, cu, cv, g, aT, aU, aV, cw, cx, J, aW, Z int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, cy, ba, cz int32
	var bb, cA, cB, cC, bc, cD, cE, cF, cG, v, bd, be, bf, bg, cH, cI int32
	var aa, bh, bi, cJ, cK, ab, bj, w, k, x, y, cL, bk, cM, cN, cO int32
	var bl, cP, cQ, cR, cS, h, bm, bn, bo, bp, cT, cU, cV, cW, cX, ac int32
	var bq, br, cY, K, t, bs, L, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, N, bG, bH, bI, bJ, bK, bL, bM, i, O, bN, bO int32
	var l, P, bP, bQ, bR, bS, bT, bU, bV, bW, z, Q, bX, bY, bZ, C int32
	var cZ int64
	_, _ = b6, cc
	ad = 0
	b0 = m.G0
	b = b0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	b1 = m.G1
	cZ = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	if l3 == ad {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 8657
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 89434
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+88888, b)
	a = m.M
b:
	bZ = m.G1
	Fn7925(m, bZ+8641, 625, bZ+2114)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto U
	}
	l = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if l == 0 {
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	bT = m.G1
	Fn7925(m, bT+8641, 632, bT+2114)
	a = m.M
	z = 0
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		C = z
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bX {
		C = z
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bY
	if bY != 0 {
		C = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = z
	goto d
V:
	cd = m.Env.PyObject_GetAttr(m, f, ag)
	a = m.M
	j = cd
	goto z
W:
	if n == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	b7 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[115])))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if ah == U {
		goto V
	}
	b9 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, f, ag)
	a = m.M
	j = b9
	goto z
x:
	if l2 != 1 {
		goto T
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	f = E
	goto h
y:
	T = 0
	b2 = m.G1
	b3 = Fn8017(m, l3, l1+l2<<2, b+56, T, b+52, l2, R, b2+8657, T)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b3 < T {
		goto W
	}
	if l2 != 0 {
		f = n
		goto h
	}
	if n != 0 {
		f = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 8657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 89434
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, D+88888, b+32)
	a = m.M
	goto b
S:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto y
c:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		z = bU
		goto A
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	z = bW
	goto A
U:
	ce = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[116])))
	o = m.Env.X_PyType_Lookup(m, ak, al)
	a = m.M
	if o == 0 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cf)+136))
	if am != 0 {
		goto aa
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		c = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	c = o
B:
	cg = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[117])))
	p = m.Env.X_PyType_Lookup(m, ap, aq)
	a = m.M
	if p == 0 {
		goto ab
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+136))
	if as != 0 {
		goto ac
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	q = p
	au = ar
ae:
	ci = m.G28
	if au == ci {
		goto af
	}
	A = q
	u = 0
	az = b + 60
	aA = -2147483648
ag:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn7937(m, A, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	if B == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto E
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(I)+92))
	W = cj
ah:
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	if r == 0 {
		goto ai
	}
	ck = m.G5
	if r != ck {
		goto aj
	}
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aL != 0 {
		W = aL
		goto ah
	}
	X = 0
	s = X
	d = X
	e = X
ak:
	cm = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aP == 0 {
		goto al
	}
	co = m.G11
	cp = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, f, aO, co)
	a = m.M
	aQ = cp
am:
	if 0 <= aQ {
		goto an
	}
	ab = 633
F:
	bj = m.G1
	Fn7925(m, bj+8641, ab, bj+2114)
	a = m.M
	Fn7926(m, I, b+76, b+68, b+72)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	y = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if y == 0 {
		t = k
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cL)+64))
	if bk != 0 {
		goto ao
	}
	cM = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = cM
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if h == 0 {
		t = k
		goto k
	}
	cT = m.G11
	if h == cT {
		goto J
	}
	cU = m.G12
	if h == cU {
		goto J
	}
	cV = m.G5
	if h != cV {
		goto ap
	}
J:
	cW = m.G11
	ac = base.B2i32(h == cW)
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if ac < 0 {
		t = k
		goto k
	}
	if ac != 0 {
		goto ar
	}
	cY = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8015(m, cY, w, k, x)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	t = K
k:
	bs = *(*int32)(unsafe.Add(a, uint32(I)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = s
	if L == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if d == 0 {
		i = t
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		i = t
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by != 0 {
		i = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = t
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		l = i
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bN {
		l = i
		goto e
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bO
	if bO != 0 {
		l = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	l = i
	goto e
L:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto c
n:
	i = 0
	goto a
Z:
	cJ = m.G4
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.Env.PyErr_SetObject(m, cK, al)
	a = m.M
	goto n
aa:
	ao = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, o, j, ak)
	a = m.M
	if ao == 0 {
		goto n
	}
	c = ao
	goto B
j:
	aa = 0
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		i = aa
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = aa
	goto a
ab:
	cH = m.G4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetObject(m, cI, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto j
ac:
	G = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, p, j, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	if G == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q = G
	au = ch
	goto ae
af:
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
as:
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto M
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	A = H
	u = V
	az = b + 56
	aA = 1
	goto ag
aj:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
au:
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
av:
	cl = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	d = cl
	e = Y
	goto ak
al:
	cq = m.G11
	cr = m.Env.PyObject_SetAttr(m, f, aO, cq)
	a = m.M
	aQ = cr
	goto am
an:
	cs = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[115])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aS == 0 {
		goto aw
	}
	cu = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	g = cu
ax:
	aT = 634
	if g == 0 {
		ab = aT
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ay:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	J = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483647), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW < 1073741824 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
o:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	if J == a0 {
		ab = aT
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto N
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	if e == a3 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	cy = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[120])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cz)+64))
	if bb != 0 {
		goto aA
	}
	cA = m.Env.PyObject_Call(m, c, ba, int32(0))
	a = m.M
	v = cA
O:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto P
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	if v == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto c
	}
	bM = v
	goto L
aw:
	cv = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	g = cv
	goto ax
az:
	Z = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = Z
aC:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto o
aB:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX
	goto aC
aA:
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+9520)
	a = m.M
	if cC != 0 {
		goto Q
	}
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bc != 0 {
		v = bc
		goto O
	}
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD != 0 {
		goto Q
	}
	cE = m.G1
	cF = m.G16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	m.Env.PyErr_SetString(m, cG, cE+36487)
	a = m.M
Q:
	v = 0
	goto O
ar:
	if w == 0 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bz {
		goto s
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bA
	if bA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if k == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if x == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(I)+92))
	N = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = s
	if N == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
v:
	if e == 0 {
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto w
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if d == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto c
	}
	bM = d
	goto L
ao:
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+9520)
	a = m.M
	if cO != 0 {
		goto R
	}
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bl != 0 {
		h = bl
		goto G
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto R
	}
	cQ = m.G1
	cR = m.G16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+36487)
	a = m.M
R:
	h = 0
	goto G
ap:
	cX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	ac = cX
	goto aq
}
func Fn9770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, av, cf, P, aw, ag, ax, ah, ay, cg, ch, ai, az, aj, aA int32
	var Q, ci, cj, ck, cl, cm, aB, ak, al, aC, cn, aD, aE, am, y, z int32
	var co, cp, cq, cr, aF, c, e, aG, cs, aH, ct, aI, cu, cv, s, aJ int32
	var cw, cx, aK, aL, aM, cy, an, aN, cz, cA, cB, aO, cC, aP, cD, cE int32
	var j, aQ, aR, aS, aT, cF, aU, aV, R, ao, aW, d, aX, aY, D, aZ int32
	var a0, cG, a1, cH, a2, cI, cJ, k, a3, a4, a5, a6, cK, a7, a8, S int32
	var ap, a9, f, ba, bb, E, bc, bd, cL, be, cM, bf, cN, cO, h, bg int32
	var bh, cP, cQ, g, bi, aq, bj, bk, bl, cR, bm, cS, bn, cT, cU, p int32
	var bo, bp, bq, A, t, br, bs, bt, bu, cV, bv, cW, bw, cX, cY, bx int32
	var by, bz, bA, cZ, c0, c1, c2, bB, bC, c3, c4, ar, c5, bD, c6, bE int32
	var c7, c8, B, bF, bG, c9, bH, da, db, T, bI, bJ, bK, bL, q, bM int32
	var bN, bO, bP, bQ, bR, bS, F, G, C, H, I, J, bT, bU, U, V int32
	var W, X, Y, bV, bW, u, v, w, x, bX, bY, n, o, r, bZ, b0 int32
	var as, dc, Z, aa, at, au, b1, K, L, b2, l, i, b3, b4, ab, b5 int32
	var b6, ac, b7, b8, N, ad, dd, de, df, ae, b9, ca, af, cb, cc, cd int32
	var O int32
	var dg int64
	_, _ = ck, df
	ce = m.G0
	b = ce - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	av = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	dg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	if l3 == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto d
	}
	if P == 0 {
		goto s
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto t
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 82161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	ci = m.G13
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, Q+88888, b)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	cd = m.G1
	Fn9467(m, cd+82142, 1223, cd+2593)
	a = m.M
	O = 0
f:
	m.G0 = b + 80
	return O
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ca
	if ca != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 82161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 18628
	dd = m.G13
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, ad+88888, b+32)
	a = m.M
	goto d
O:
	N = y + 2
	goto c
P:
	N = y + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aG + 1
Q:
	cs = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[123])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aI == 0 {
		goto R
	}
	cu = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	s = cu
S:
	if s != 0 {
		goto T
	}
	K = e
	L = 1224
h:
	b2 = m.G1
	Fn9467(m, b2+82142, L, b2+2593)
	a = m.M
	l = K
	i = 0
a:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto u
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		O = i
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		O = i
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		O = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = i
	goto f
v:
	aB = (2 - l2) & 3
	if aB == 0 {
		am = l2
		goto U
	}
	ak = l2
	al = b + 72 + l2<<2
	aC = aB
V:
	cn = *(*int32)(unsafe.Add(a, uint32(al)))
	if cn == 0 {
		N = ak
		goto c
	}
	aD = ak + 1
	aE = aC + -1
	if aE != 0 {
		ak = aD
		al = al + 4
		aC = aE
		goto V
	}
	am = aD
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	y = am
	z = b + 72 + am<<2
W:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if co == 0 {
		N = y
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cp != 0 {
		goto X
	}
	N = y + 1
	goto c
L:
	cl = m.G1
	cm = Fn9620(m, l3, aw, b+56, b+72, l2, P, cl+82161)
	a = m.M
	if cm < 0 {
		goto d
	}
	goto v
s:
	if l2 != 2 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	goto g
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	cg = m.G1
	ch = Fn9620(m, l3, aw, b+56, b+72, l2, P, cg+82161)
	a = m.M
	if ch < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto t
X:
	cq = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cq == 0 {
		goto O
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cr == 0 {
		goto P
	}
	aF = y + 4
	if aF != 2 {
		y = aF
		z = z + 16
		goto W
	}
	goto g
R:
	cv = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	s = cv
	goto S
T:
	aJ = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[124])))
	aK = Fn9767(m, s, cx)
	a = m.M
	if aJ <= aK {
		goto ac
	}
	bP = aJ
	bQ = s
	bR = 0
	bS = 1224
ad:
	F = e
	G = bP
	C = bQ
	H = 0
	I = bR
	J = bS
k:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if I == 0 {
		u = F
		v = G
		w = H
		x = J
		goto l
	}
	U = F
	V = G
	W = H
	X = I
	Y = J
ae:
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bV {
		u = U
		v = V
		w = W
		x = Y
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bW
	if bW != 0 {
		u = U
		v = V
		w = W
		x = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	u = U
	v = V
	w = W
	x = Y
l:
	if v == 0 {
		n = u
		o = w
		r = x
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		n = u
		o = w
		r = x
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		n = u
		o = w
		r = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = u
	o = w
	r = x
b:
	bZ = m.G1
	Fn9467(m, bZ+82142, r, bZ+2593)
	a = m.M
	if o != 0 {
		b0 = n
		as = o
		goto x
	}
	l = n
	i = 0
	goto a
y:
	if 1073741823 < at {
		l = Z
		i = aa
		goto a
	}
	b1 = at + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b1
	if b1 != 0 {
		l = Z
		i = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	l = Z
	i = aa
	goto a
x:
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	Z = b0
	aa = 0
	at = dc
	au = as
	goto y
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if aK == 0 {
		goto af
	}
	cy = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[125])))
	aN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aN {
		l = e
		i = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aN + 1
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[125])))
	l = e
	i = cA
	goto a
af:
	cB = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[126])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aP == 0 {
		goto ag
	}
	cD = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	j = cD
ah:
	if j != 0 {
		goto ai
	}
	K = e
	L = 1227
	goto h
ag:
	cE = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	j = cE
	goto ah
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
aj:
	aR = 0
	aS = Fn9677(m, j, e)
	a = m.M
	if !(aR <= aS) {
		bP = aR
		bQ = j
		bR = e
		bS = 1227
		goto ad
	}
	if aS == 0 {
		goto ak
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
al:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	R = j
	ao = cF
am:
	if 1073741823 < ao {
		d = R
		goto m
	}
	aW = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		d = R
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = R
m:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
	if D == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[123])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if a2 == 0 {
		goto an
	}
	cI = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	k = cI
ao:
	if k != 0 {
		goto ap
	}
	K = d
	L = 1228
	goto h
ak:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		d = e
		goto m
	}
	aV = aU + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	R = e
	ao = aV
	goto am
an:
	cJ = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	k = cJ
	goto ao
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
aq:
	a4 = 0
	a5 = Fn9771(m, k, d)
	a = m.M
	if !(a4 <= a5) {
		F = d
		G = d
		C = k
		H = 0
		I = a4
		J = 1228
		goto k
	}
	if a5 == 0 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a6 + 1
as:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	S = k
	ap = cK
at:
	if 1073741823 < ap {
		f = S
		goto o
	}
	a9 = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		f = S
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = S
o:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
	if E == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cL = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[127])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bf == 0 {
		goto au
	}
	cN = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, c, be)
	a = m.M
	h = cN
av:
	bg = 1230
	if h == 0 {
		K = f
		L = bg
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bh + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto q
	}
	aq = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		bk = aq
		goto ax
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj
ax:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if g == 0 {
		K = f
		L = bg
		goto h
	}
	cR = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[123])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bn == 0 {
		goto ay
	}
	cT = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	p = cT
az:
	if p != 0 {
		goto aA
	}
	bo = m.G1
	Fn9467(m, bo+82142, 1231, bo+2593)
	a = m.M
	b0 = f
	as = g
	goto x
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		f = d
		goto o
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	S = d
	ap = a8
	goto at
au:
	cO = m.Env.PyObject_GetAttr(m, c, be)
	a = m.M
	h = cO
	goto av
ay:
	cU = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	p = cU
	goto az
aA:
	bp = 1231
	bq = m.Env.PyObject_Size(m, g)
	a = m.M
	if bq == -1 {
		goto E
	}
	A = m.Env.PyLong_FromSsize_t(m, bq)
	a = m.M
	if A == 0 {
		goto E
	}
	t = Fn9761(m, p, A, 1)
	a = m.M
	if t != 0 {
		goto aB
	}
	F = f
	G = A
	C = p
	H = g
	I = 0
	J = bp
	goto k
E:
	bO = 0
	F = f
	G = bO
	C = p
	H = g
	I = bO
	J = bp
	goto k
aB:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	cV = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[123])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(cW)+76))
	if bw == 0 {
		goto aC
	}
	cX = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, t)
	a = m.M
	bx = cX
aD:
	by = 0
	if by <= bx {
		goto aE
	}
	U = f
	V = by
	W = g
	X = t
	Y = 1231
	goto ae
aC:
	cY = m.Env.PyObject_SetAttr(m, c, bv, t)
	a = m.M
	bx = cY
	goto aD
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	cZ = m.G11
	if g == cZ {
		goto I
	}
	c0 = m.G12
	if g == c0 {
		goto I
	}
	c1 = m.G5
	if g != c1 {
		goto aF
	}
I:
	c2 = m.G11
	bC = base.B2i32(g == c2)
aG:
	if bC != 0 {
		goto aH
	}
	c3 = m.G86
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ar = 0
	Fn9517(m, c4, ar, ar, ar)
	a = m.M
	n = f
	o = g
	r = 1233
	goto b
aF:
	bB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aG
	}
	n = f
	o = g
	r = 1232
	goto b
aH:
	c5 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[129])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bE == 0 {
		goto aI
	}
	c7 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = c7
aJ:
	if B != 0 {
		goto aK
	}
	n = f
	o = g
	r = 1235
	goto b
aI:
	c8 = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = c8
	goto aJ
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	c9 = m.G5
	if B != c9 {
		goto aL
	}
	q = g
r:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bM {
		l = f
		i = q
		goto a
	}
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	Z = f
	aa = q
	at = bN
	au = q
	goto y
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	T = m.Env.PyObject_VectorcallMethod(m, db, b+56, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if T == 0 {
		n = f
		o = g
		r = 1236
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		q = T
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		q = T
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = T
	goto r
}
func Fn9795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, bZ, c, b0, ab, ac, ap, b1, b2, s, D, b3, b4, b5, E, aq int32
	var d, b6, ar, b7, as, b8, F, b9, ca, cb, at, au, cc, j, av, aw int32
	var G, cd, ax, ce, ay, cf, cg, t, az, aA, ch, H, ci, cj, ck, aB int32
	var e, aC, aD, cl, aE, cm, aF, cn, co, k, I, cp, aG, cq, aH, cr int32
	var cs, q, aI, aJ, aK, ct, J, cu, cv, cw, aL, r, aM, aN, aO, cx int32
	var cy, aP, cz, cA, ad, aQ, aR, aS, aT, ae, aU, aV, aW, aX, b, cB int32
	var cC, aY, cD, aZ, cE, cF, v, a0, a1, cG, cH, a2, cI, a3, cJ, cK int32
	var f, a4, cL, cM, cN, cO, a5, a6, a7, a8, a9, cP, K, cQ, ba, cR int32
	var cS, l, af, cT, ag, cU, bb, cV, cW, cX, cY, g, bc, bd, be, L int32
	var bf, cZ, c0, c1, bg, c2, c3, w, bh, bi, c4, c5, bj, c6, bk, c7 int32
	var c8, n, ah, c9, ai, da, bl, db, dc, dd, de, h, bm, bn, bo, N int32
	var bp, df, dg, bq, O, dh, P, br, di, dj, bs, bt, bu, bv, bw, dk int32
	var bx, dl, by, dm, dn, o, aj, do, ak, dp, bz, dq, dr, ds, dt, i int32
	var bA, bB, bC, Q, bD, du, dv, bE, bF, bG, R, dw, S, bH, dx, dy int32
	var dz, dA, bI, p, T, U, bJ, bK, V, W, X, bL, bM, bN, bO, bP int32
	var bQ, bR, al, am, an, bS, x, y, z, A, B, bT, Y, Z, bU, bV int32
	var u, aa, bW, bX, bY, C int32
	var dB int64
	_, _ = b5, cb
	ao = 0
	bZ = m.G0
	c = bZ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	b0 = m.G1
	dB = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dB
	if l3 == ao {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto b
	}
	if ab == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 74669
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F + 89434
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+88888, c)
	a = m.M
b:
	bY = m.G1
	Fn9467(m, bY+74442, 1550, bY+2593)
	a = m.M
	C = 0
d:
	m.G0 = c + 80
	return C
n:
	av = 1551
	aw = 0
	if j != 0 {
		goto R
	}
	G = 0
	x = G
	y = G
	z = G
	A = G
	B = av
e:
	Fn9445(m, z)
	a = m.M
	Fn9445(m, y)
	a = m.M
	Fn9445(m, A)
	a = m.M
	bT = m.G1
	Fn9467(m, bT+74442, B, bT+2593)
	a = m.M
	if x == 0 {
		u = aw
		goto g
	}
	Y = x
	Z = aw
S:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		u = Z
		goto g
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		u = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	u = Z
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aa == 0 {
		C = u
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		C = u
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		C = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	C = u
	goto d
T:
	cc = m.Env.PyObject_GetAttr(m, d, ar)
	a = m.M
	j = cc
	goto n
U:
	if s == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
h:
	b6 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[131])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if as == 0 {
		goto T
	}
	b8 = m.T0[as].(func(*base.Module, int32, int32) int32)(m, d, ar)
	a = m.M
	j = b8
	goto n
l:
	if l2 != 1 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	d = E
	goto h
m:
	b1 = m.G1
	b2 = Fn9620(m, l3, l1+l2<<2, c+64, c+60, l2, ab, b1+74669)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b2 < 0 {
		goto U
	}
	if l2 != 0 {
		d = s
		goto h
	}
	if s != 0 {
		d = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 74669
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 89434
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, D+88888, c+32)
	a = m.M
	goto b
P:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ap + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	goto m
R:
	cd = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[132])))
	ce = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if ay == 0 {
		goto X
	}
	cf = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, j, ax)
	a = m.M
	t = cf
Y:
	if t == 0 {
		bQ = j
		bR = av
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	ch = m.G1
	H = m.Env.PyObject_Str(m, t)
	a = m.M
	if H == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[133])))
	cj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ck = m.G10
	if cj == ck {
		e = H
		goto Z
	}
	aB = Fn9702(m, H, ci)
	a = m.M
	if aB == 0 {
		goto q
	}
	e = aB
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[131])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto aa
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	k = cn
ab:
	I = 1552
	if k == 0 {
		bQ = e
		bR = I
		goto o
	}
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[134])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto ac
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, k, aG)
	a = m.M
	q = cr
ad:
	if q != 0 {
		goto ae
	}
	aI = 0
	x = aI
	y = k
	z = e
	A = aI
	B = I
	goto e
X:
	cg = m.Env.PyObject_GetAttr(m, j, ax)
	a = m.M
	t = cg
	goto Y
i:
	bS = 0
	x = bS
	y = bS
	z = al
	A = am
	B = an
	goto e
o:
	al = bQ
	am = 0
	an = bR
	goto i
s:
	x = 0
	y = bN
	z = bO
	A = bP
	B = 1551
	goto e
t:
	bN = bL
	bO = 0
	bP = bM
	goto s
q:
	bL = t
	bM = 0
	goto t
aa:
	co = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	k = co
	goto ab
ac:
	cs = m.Env.PyObject_GetAttr(m, k, aG)
	a = m.M
	q = cs
	goto ad
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ct = m.G1
	J = m.Env.PyObject_Str(m, q)
	a = m.M
	if J == 0 {
		al = e
		am = q
		an = I
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[133])))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cw = m.G10
	if cv == cw {
		r = J
		goto af
	}
	aL = Fn9702(m, J, cu)
	a = m.M
	if aL == 0 {
		al = e
		am = q
		an = I
		goto i
	}
	r = aL
af:
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	aO = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = r
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = 25
	aS = 31
	aT = 7
	ae = Fn9703(m, c+64, 4, cz+cA+ad, aQ<<(uint(aR)%32)>>(uint(aS)%32)+int32(uint32(aQ)>>(uint(ad)%32))&aT|(aP<<(uint(aR)%32)>>(uint(aS)%32)+int32(uint32(aP)>>(uint(ad)%32))&aT))
	a = m.M
	if ae == 0 {
		bN = r
		bO = e
		bP = 0
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b == 0 {
		bL = 0
		bM = ae
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ae
	cC = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[137])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aZ == 0 {
		goto ag
	}
	cE = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	v = cE
ah:
	if v != 0 {
		goto ai
	}
	p = 1553
a:
	T = 0
	U = p
j:
	V = 0
	W = T
	X = U
k:
	x = b
	y = V
	z = 0
	A = W
	B = X
	goto e
ag:
	cF = m.Env.PyObject_GetAttr(m, d, aY)
	a = m.M
	v = cF
	goto ah
y:
	V = bJ
	W = 0
	X = bK
	goto k
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	cG = m.G5
	if v == cG {
		goto aj
	}
	cH = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[138])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a3 == 0 {
		goto ak
	}
	cJ = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	f = cJ
al:
	a4 = 1554
	if f == 0 {
		p = a4
		goto a
	}
	cL = m.G11
	if f == cL {
		goto A
	}
	cM = m.G12
	if f == cM {
		goto A
	}
	cN = m.G5
	if f != cN {
		goto am
	}
A:
	cO = m.G11
	a7 = base.B2i32(f == cO)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if a7 == 0 {
		goto ao
	}
	cQ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[137])))
	if K == 0 {
		goto ap
	}
	cR = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, ba)
	a = m.M
	l = cR
aq:
	af = 1555
	if l == 0 {
		p = af
		goto a
	}
	cT = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[139])))
	cU = m.G5
	if ag == cU {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)+84))
	cW = m.G10
	if bb == cW {
		goto C
	}
	if cV&268435456 == 0 {
		goto C
	}
ar:
	cX = m.Env.PyNumber_Remainder(m, ag, l)
	a = m.M
	g = cX
as:
	if g == 0 {
		bJ = l
		bK = af
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if be <= L {
		goto E
	}
	if L <= be>>1 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bf + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cZ+L<<2))) = g
au:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto c
	}
	bw = g
av:
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
c:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[140])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if by == 0 {
		goto aw
	}
	dm = m.T0[by].(func(*base.Module, int32, int32) int32)(m, d, bx)
	a = m.M
	o = dm
ax:
	aj = 1558
	if o == 0 {
		p = aj
		goto a
	}
	do = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[141])))
	dp = m.G5
	if ak == dp {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bz)+84))
	dr = m.G10
	if bz == dr {
		goto F
	}
	if dq&268435456 == 0 {
		goto F
	}
ay:
	ds = m.Env.PyNumber_Remainder(m, ak, o)
	a = m.M
	i = ds
az:
	if i == 0 {
		bJ = o
		bK = aj
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bC <= Q {
		goto H
	}
	if Q <= bC>>1 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q + 1
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(du+Q<<2))) = i
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto f
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[142])))
	if bG <= R {
		goto I
	}
	if R <= bG>>1 {
		goto I
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dx+R<<2))) = S
aD:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[143])))
	bI = m.Env.PyUnicode_Join(m, dA, b)
	a = m.M
	if bI == 0 {
		goto aE
	}
	Y = b
	Z = bI
	goto S
J:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt == 0 {
		bw = h
		goto av
	}
	goto c
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dh = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[144])))
	if bq <= O {
		goto K
	}
	if O <= bq>>1 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(di+O<<2))) = P
	goto f
ak:
	cK = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	f = cK
	goto al
am:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a6 < a5 {
		V = f
		W = a5
		X = a4
		goto k
	}
	a7 = a6
	goto an
ao:
	c1 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[145])))
	if K == 0 {
		goto aG
	}
	c2 = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, bg)
	a = m.M
	w = c2
aH:
	if w != 0 {
		goto aI
	}
	p = 1556
	goto a
ap:
	cS = m.Env.PyObject_GetAttr(m, d, ba)
	a = m.M
	l = cS
	goto aq
C:
	cY = m.Env.PyUnicode_Format(m, ag, l)
	a = m.M
	g = cY
	goto as
E:
	c0 = m.Env.PyList_Append(m, b, g)
	a = m.M
	if c0 != -1 {
		goto au
	}
	T = g
	U = af
	goto j
aG:
	c3 = m.Env.PyObject_GetAttr(m, d, bg)
	a = m.M
	w = c3
	goto aH
aI:
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bh {
		goto L
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bi
	if bi != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	c4 = m.G5
	if w == c4 {
		goto c
	}
	c5 = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[145])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bk == 0 {
		goto aJ
	}
	c7 = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	n = c7
aK:
	ah = 1557
	if n == 0 {
		p = ah
		goto a
	}
	c9 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[146])))
	da = m.G5
	if ai == da {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	dc = m.G10
	if bl == dc {
		goto M
	}
	if db&268435456 == 0 {
		goto M
	}
aL:
	dd = m.Env.PyNumber_Remainder(m, ai, n)
	a = m.M
	h = dd
aM:
	if h == 0 {
		T = n
		U = ah
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto N
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bo <= N {
		goto O
	}
	if N <= bo>>1 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bp + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N + 1
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(df+N<<2))) = h
	goto J
aJ:
	c8 = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	n = c8
	goto aK
M:
	de = m.Env.PyUnicode_Format(m, ai, n)
	a = m.M
	h = de
	goto aM
O:
	dg = m.Env.PyList_Append(m, b, h)
	a = m.M
	if dg != -1 {
		goto J
	}
	V = h
	W = 0
	X = ah
	goto k
K:
	dj = m.Env.PyList_Append(m, b, P)
	a = m.M
	if dj != -1 {
		goto f
	}
	p = 1560
	goto a
aw:
	dn = m.Env.PyObject_GetAttr(m, d, bx)
	a = m.M
	o = dn
	goto ax
F:
	dt = m.Env.PyUnicode_Format(m, ak, o)
	a = m.M
	i = dt
	goto az
H:
	dv = m.Env.PyList_Append(m, b, i)
	a = m.M
	if dv == -1 {
		T = i
		U = aj
		goto j
	}
	goto aB
I:
	dy = m.Env.PyList_Append(m, b, S)
	a = m.M
	if dy != -1 {
		goto aD
	}
	p = 1561
	goto a
aE:
	p = 1562
	goto a
}
