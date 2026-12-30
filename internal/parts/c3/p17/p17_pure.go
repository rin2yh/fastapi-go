//go:build !arm64 && !amd64

package p17

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p16"
	"unsafe"
)

func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bF, b, bG, Q, R, ah, bH, bI, k, J, bJ, bK, bL, K, ai int32
	var d, aj, bM, bN, bO, bP, ak, bQ, bR, L, bS, bT, bU, al, am, bV int32
	var bW, S, an, bX, bY, bZ, b0, q, T, ao, b1, ap, b2, b3, b4, aq int32
	var b5, b6, b7, b8, N, b9, ca, r, c, ar, as, at, cb, U, cc, s int32
	var au, av, cd, ce, cf, aw, g, ax, cg, V, ch, t, ay, az, ci, cj int32
	var ck, aA, e, cl, cm, cn, aB, W, aC, aD, aE, co, cp, cq, cr, cs int32
	var ct, aF, X, aG, cu, u, h, aH, aI, aJ, aK, cv, cw, cx, cy, j int32
	var aL, aM, aN, aO, aP, aQ, cz, Y, cA, v, aR, aS, cB, cC, cD, aT int32
	var f, cE, cF, cG, aU, Z, aV, aW, aX, cH, cI, cJ, cK, cL, cM, aY int32
	var aZ, cN, w, a0, i, a1, a2, a3, a4, cO, cP, cQ, cR, x, a5, a6 int32
	var a7, a8, l, aa, ab, cS, p, a9, ba, bb, bc, bd, be, bf, ac, bg int32
	var bh, ad, ae, bi, y, z, A, B, C, D, E, F, G, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, n, o, bv, H, O, bw, bx int32
	var P, by, bz, bA, I int32
	var cT, cU, cV, bB, af, bC, bD, bE int64
	_, _, _ = bL, bU, b0
	ag = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	bG = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cT
	if l3 == ag {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L + 42629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L + 89434
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, L+88888, b+16)
	a = m.M
b:
	bA = m.G1
	Fn2629(m, bA+42603, 34, bA+2013)
	a = m.M
	I = 0
d:
	m.G0 = b + 80
	return I
r:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		I = H
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < by {
		I = H
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bz
	if bz != 0 {
		I = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = H
	goto d
a:
	bv = m.G1
	Fn2629(m, bv+42603, o, bv+2013)
	a = m.M
	H = 0
	O = n
	goto r
t:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 == 0 {
		goto S
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 1 {
		goto T
	}
	an = 37
	if S < 0 {
		n = d
		o = an
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	bX = m.G1
	bY = m.G38
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, bX+54077, b)
	a = m.M
	n = d
	o = an
	goto a
U:
	if k == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
V:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[1])))
	if bN == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+87)))
	if bP&8 == 0 {
		goto W
	}
	ak = m.Env.PyObject_Size(m, d)
	a = m.M
	if ak == 1 {
		goto t
	}
	if ak == -1 {
		goto X
	}
W:
	bQ = m.G50
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	Fn2686(m, bR, 0)
	a = m.M
X:
	n = d
	o = 36
	goto a
p:
	if l2 != 1 {
		goto R
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	d = K
	goto h
q:
	bH = m.G1
	bI = Fn2685(m, l3, l1+l2<<2, b+72, b+68, l2, Q, bH+42629)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bI < 0 {
		goto U
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 42629
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, J+88888, b+48)
	a = m.M
	goto b
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto q
c:
	c = m.Env.PyLong_FromLong(m, r)
	a = m.M
	if c != 0 {
		goto aa
	}
	n = d
	o = 37
	goto a
ab:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	r = ca
	goto c
i:
	if N != -1 {
		r = N
		goto c
	}
	n = d
	o = 37
	goto a
S:
	b8 = Fn2700(m, d)
	a = m.M
	N = b8
	goto i
T:
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = q & 32
	switch int32(uint32(q)>>2)&7 + -1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	if T == 0 {
		goto ae
	}
	if q&64 != 0 {
		goto af
	}
	aq = 28
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+aq)))
	N = b5
	goto i
ad:
	if T == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	ap = 28
aj:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d+ap))))
	r = b2
	goto c
ac:
	if T == 0 {
		goto ab
	}
	if q&64 != 0 {
		goto ak
	}
	ao = 28
al:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ao))))
	r = b1
	goto c
ak:
	ao = 20
	goto al
ah:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	r = b4
	goto c
ai:
	ap = 20
	goto aj
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	N = b7
	goto i
af:
	aq = 20
	goto ag
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	at = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cb, U, cc)
	a = m.M
	if s == 0 {
		goto am
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		g = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	g = s
v:
	ax = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if t == 0 {
		goto an
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		e = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	e = t
w:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G26
	cn = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[5])))
	if cl != cm {
		goto ao
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W&1 == 0 {
		goto ap
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		h = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
	h = c
x:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(aH)+56))
	if aJ == 0 {
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK == 0 {
		goto y
	}
	cv = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	j = cv
z:
	aL = 0
	if j != 0 {
		goto aq
	}
	y = h
	z = e
	A = aL
	B = 0
e:
	C = y
	D = z
	E = A
	F = B
	G = 0
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto A
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if E == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if F == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if G == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	n = c
	o = 38
	goto a
B:
	n = c
	o = 38
	goto a
am:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto as
	}
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, av, ce)
	a = m.M
	if cf == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aw = Fn2643(m, U)
	a = m.M
	if aw == 0 {
		goto B
	}
	g = aw
	goto v
o:
	bi = 0
	y = bi
	z = ad
	A = ae
	B = bi
	goto e
C:
	bh = 0
	ad = bh
	ae = bh
	goto o
an:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto at
	}
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, az, cj)
	a = m.M
	if ck == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aA = Fn2643(m, V)
	a = m.M
	if aA == 0 {
		goto C
	}
	e = aA
	goto w
D:
	ad = bg
	ae = 0
	goto o
f:
	if u == 0 {
		bg = e
		goto D
	}
	h = u
	goto x
au:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD != 0 {
		goto av
	}
	X = aF
aw:
	aG = base.I32_div_s(X, int32(16))
	cu = m.Env.PyLong_FromLong(m, aG-base.B2i32(X < aG<<4))
	a = m.M
	u = cu
	goto f
ao:
	ct = m.Env.PyNumber_FloorDivide(m, c, aB)
	a = m.M
	u = ct
	goto f
ap:
	aD = W & 2
	aE = int32(uint32(W) >> 3)
	if aE == 1 {
		goto au
	}
	if aE != 2 {
		goto ax
	}
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bB = cU<<30 | cV
	if aD != 0 {
		goto ay
	}
	af = bB
az:
	bC = base.I64_div_s(af, int64(16))
	co = m.Env.PyLong_FromLongLong(m, bC-base.I64_extend_i32_u(base.B2i32(af < bC<<4)))
	a = m.M
	u = co
	goto f
ax:
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+116))
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	u = cs
	goto f
ay:
	af = 0 - bB
	goto az
av:
	X = 0 - aF
	goto aw
y:
	if aI == 0 {
		goto aA
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if cw != 0 {
		cx = Fn2701(m, e, h)
		a = m.M
		j = cx
		goto z
	}
aA:
	cy = Fn2702(m, e, h)
	a = m.M
	j = cy
	goto z
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto E
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto F
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aQ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[4])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cz, Y, cA)
	a = m.M
	if v == 0 {
		goto aB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		f = v
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
	f = v
G:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G26
	cG = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[5])))
	if cE != cF {
		goto aC
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Z&1 == 0 {
		goto aD
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = c
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	i = c
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a3 == 0 {
		goto I
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto I
	}
	cO = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, f, i)
	a = m.M
	x = cO
J:
	if x == 0 {
		y = f
		z = i
		A = aL
		B = j
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto K
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto L
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto aE
	}
	aa = 0
	C = aa
	D = aa
	E = aa
	F = j
	G = x
	goto ar
M:
	ac = 0
	y = ac
	z = ac
	A = ac
	B = j
	goto e
aB:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aF
	}
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aS, cC)
	a = m.M
	if cD == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aT = Fn2643(m, Y)
	a = m.M
	if aT == 0 {
		goto M
	}
	f = aT
	goto G
g:
	if w != 0 {
		i = w
		goto H
	}
	a0 = 0
	y = f
	z = a0
	A = a0
	B = j
	goto e
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aW != 0 {
		goto aH
	}
	aZ = aY
aI:
	cN = m.Env.PyLong_FromLong(m, aZ&15)
	a = m.M
	w = cN
	goto g
aC:
	cM = m.Env.PyNumber_Remainder(m, c, aU)
	a = m.M
	w = cM
	goto g
aD:
	aW = Z & 2
	aX = int32(uint32(Z) >> 3)
	if aX == 1 {
		goto aG
	}
	if aX != 2 {
		goto aJ
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	if aW != 0 {
		goto aK
	}
	bE = bD
aL:
	cH = m.Env.PyLong_FromLongLong(m, bE&15)
	a = m.M
	w = cH
	goto g
aJ:
	cI = m.G26
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	cL = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	w = cL
	goto g
aK:
	bE = 0 - bD
	goto aL
aH:
	aZ = 0 - aY
	goto aI
I:
	if a2 == 0 {
		goto aM
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cP != 0 {
		cQ = Fn2701(m, f, i)
		a = m.M
		x = cQ
		goto J
	}
aM:
	cR = Fn2702(m, f, i)
	a = m.M
	x = cR
	goto J
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	cS = m.G32
	p = Fn2635(m, cS, b+76, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	if p == 0 {
		bg = ab
		goto D
	}
	bb = m.Env.PyNumber_Add(m, g, p)
	a = m.M
	if bb == 0 {
		ad = ab
		ae = p
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto O
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	H = bb
	O = c
	goto r
}
func Fn3167(m *base.Module, l0 int32) int32 {
	a := m.M
	var wg, d, wh, hx, wi, wj, wk, hy, hz, eP, fx, hA, hB, hC, hD, hE int32
	var hF, fy, wl, wm, wn, wo, fz, hG, fA, hH, wp, hI, fB, wq, hJ, wr int32
	var hK, hL, hM, hN, hO, hP, hQ, fC, as, dB, hR, hS, fD, ws, wt, cC int32
	var eQ, ca, wu, wv, hT, hU, ww, hV, hW, fE, dC, wx, wy, fF, eR, fG int32
	var fH, eS, eT, fI, fJ, eU, fK, wz, wA, hX, hY, eV, wB, eW, hZ, h0 int32
	var wC, h1, h2, fL, eX, h3, h4, h5, fM, fN, h6, h7, h8, h9, ia, fO int32
	var dD, fP, wD, wE, wF, ib, wG, ic, wH, id, cD, wI, ie, wJ, ig, fQ int32
	var wK, ih, wL, ii, wM, wN, ij, dE, ik, il, im, in, wO, wP, io, wQ int32
	var wR, wS, wT, fR, wU, wV, wW, wX, fS, wY, wZ, ip, w0, w1, w2, w3 int32
	var w4, w5, fT, w6, w7, dF, w8, aH, iq, ir, eY, is, cE, it, w9, xa int32
	var xb, iu, iv, cF, iw, xc, xd, xe, ix, iy, iz, iA, iB, xf, xg, cb int32
	var iC, xh, iD, cG, iE, xi, xj, xk, iF, iG, iH, iI, iJ, xl, xm, cc int32
	var iK, xn, iL, cH, iM, xo, xp, xq, iN, iO, iP, iQ, fU, xr, xs, cI int32
	var iR, xt, xu, xv, iS, iT, fV, xw, xx, cJ, iU, xy, xz, xA, iV, iW int32
	var fW, xB, xC, cK, iX, xD, xE, xF, iY, iZ, fX, xG, xH, xI, xJ, fY int32
	var xK, xL, xM, xN, dG, xO, xP, xQ, xR, cd, xS, i0, i1, xT, xU, xV int32
	var i2, i3, xW, xX, cL, eZ, xY, xZ, x0, x1, dH, i4, x2, x3, cM, i5 int32
	var i6, i7, i8, i9, ja, x4, x5, x6, jb, jc, x7, x8, bn, jd, je, jf int32
	var x9, jg, ya, yb, jh, fZ, ji, jj, yc, yd, bo, ye, jk, yf, jl, yg int32
	var yh, aZ, jm, jn, jo, jp, jq, yi, jr, yj, yk, js, f0, jt, ju, yl int32
	var ym, bp, yn, jv, yo, jw, yp, yq, a0, jx, jy, jz, jA, jB, yr, jC int32
	var ys, yt, jD, f1, jE, jF, yu, yv, bq, yw, jG, yx, jH, yy, yz, a1 int32
	var jI, jJ, jK, jL, jM, yA, jN, yB, yC, jO, f2, jP, jQ, yD, yE, br int32
	var yF, jR, yG, jS, yH, yI, a2, jT, jU, jV, jW, jX, yJ, jY, yK, yL int32
	var jZ, e0, j0, j1, yM, yN, cN, j2, Z, j3, j4, j5, F, j6, j7, j8 int32
	var S, j9, f3, ka, yO, yP, u, f4, kb, yQ, yR, kc, kd, ke, dI, yS int32
	var yT, yU, yV, bs, yW, yX, yY, yZ, kf, y0, y1, kg, kh, ki, kj, kk int32
	var dJ, y2, y3, y4, y5, bt, y6, y7, y8, y9, kl, za, zb, km, kn, ko int32
	var kp, kq, dK, zc, zd, ze, zf, a3, zg, zh, f5, kr, zi, zj, zk, ks int32
	var zl, zm, kt, ku, kv, kw, kx, dL, zn, zo, zp, zq, bu, zr, zs, zt int32
	var zu, ky, zv, zw, kz, kA, kB, kC, kD, dM, zx, zy, zz, zA, bv, zB int32
	var zC, zD, zE, kE, zF, zG, kF, kG, kH, kI, f6, zH, zI, ce, zJ, kJ int32
	var kK, zK, zL, zM, kL, kM, kN, kO, kP, kQ, kR, kS, s, zN, zO, t int32
	var f7, e1, zP, kT, zQ, zR, e, e2, zS, zT, cO, dN, zU, zV, zW, zX int32
	var cf, zY, zZ, f8, kU, kV, cg, kW, kX, kY, kZ, z0, z1, z2, k0, z3 int32
	var z4, k1, k2, k3, k4, f9, e3, z5, z6, cP, dO, z7, z8, z9, Aa, cQ int32
	var Ab, k5, ch, k6, k7, k8, k9, Ac, Ad, Ae, la, Af, Ag, lb, lc, ld int32
	var le, lf, dP, Ah, Ai, Aj, Ak, a4, Al, Am, ga, lg, An, Ao, Ap, lh int32
	var Aq, Ar, li, lj, lk, ll, gb, e4, As, At, cR, dQ, Au, Av, Aw, Ax int32
	var ci, Ay, Az, gc, lm, ln, cj, lo, lp, lq, lr, AA, AB, AC, ls, AD int32
	var AE, lt, lu, lv, lw, lx, dR, AF, AG, AH, AI, bw, AJ, AK, AL, AM int32
	var ly, AN, AO, lz, lA, lB, lC, lD, dS, AP, AQ, AR, AS, bx, AT, AU int32
	var AV, AW, lE, AX, AY, lF, lG, lH, lI, gd, e5, AZ, A0, cS, dT, A1 int32
	var A2, A3, A4, cT, A5, lJ, ck, lK, lL, lM, lN, A6, A7, A8, lO, A9 int32
	var Ba, lP, lQ, lR, lS, lT, dU, Bb, Bc, Bd, Be, by, Bf, Bg, Bh, Bi int32
	var lU, Bj, Bk, lV, lW, lX, lY, lZ, dV, Bl, Bm, Bn, Bo, bz, Bp, Bq int32
	var Br, Bs, l1, Bt, Bu, l2, l3, l4, l5, l6, Bv, Bw, cl, Bx, l7, l8 int32
	var By, Bz, BA, l9, ma, mb, mc, md, me, mf, mg, BB, BC, cU, U, mh int32
	var mi, mj, e6, w, ge, mk, ml, gf, B, gg, gh, mm, BD, BE, f, mn int32
	var BF, BG, mo, mp, dW, BH, BI, BJ, BK, bA, BL, BM, BN, BO, mq, BP int32
	var BQ, mr, ms, mt, mu, dX, BR, BS, BT, BU, bB, BV, BW, BX, BY, mv int32
	var BZ, B0, mw, mx, my, mz, dY, B1, B2, B3, B4, a5, B5, B6, gi, mA int32
	var B7, B8, B9, mB, Ca, Cb, mC, mD, mE, mF, dZ, Cc, Cd, Ce, Cf, bC int32
	var Cg, Ch, Ci, Cj, mG, Ck, Cl, mH, mI, mJ, mK, d0, Cm, Cn, Co, Cp int32
	var a6, Cq, Cr, gj, mL, Cs, Ct, Cu, mM, Cv, Cw, mN, mO, mP, mQ, d1 int32
	var Cx, Cy, Cz, CA, bD, CB, CC, CD, CE, mR, CF, CG, mS, mT, mU, mV int32
	var d2, CH, CI, CJ, CK, bE, CL, CM, CN, CO, mW, CP, CQ, mX, mY, mZ int32
	var m0, gk, CR, CS, cm, CT, m1, m2, CU, CV, CW, m3, m4, m5, m6, m7 int32
	var m8, m9, na, CX, CY, cV, nb, nc, V, nd, ne, nf, ng, x, nh, ni int32
	var nj, C, nk, gl, nl, CZ, C0, q, nm, C1, C2, nn, no, gm, G, np int32
	var d3, C3, C4, C5, C6, a7, C7, C8, C9, Da, Db, nq, Dc, Dd, nr, ns int32
	var nt, nu, nv, d4, De, Df, Dg, Dh, aI, Di, Dj, Dk, gn, nw, Dl, Dm int32
	var Dn, nx, Do, Dp, ny, nz, nA, nB, nC, d5, Dq, Dr, Ds, Dt, a8, Du int32
	var Dv, Dw, Dx, Dy, nD, Dz, DA, nE, nF, nG, nH, nI, gp, DB, DC, bF int32
	var nJ, DD, nK, DE, nL, DF, DG, cn, nM, nN, nO, DH, DI, nP, nQ, nR int32
	var nS, d6, DJ, DK, DL, DM, a9, DN, DO, gq, nT, DP, DQ, DR, nU, DS int32
	var DT, nV, nW, nX, nY, gr, gs, DU, DV, bG, DW, nZ, DX, n0, DY, DZ int32
	var bH, n1, n2, D0, D1, D2, n3, D3, D4, n4, n5, n6, n7, n8, n9, d7 int32
	var D5, D6, D7, D8, ba, D9, Ea, gt, oa, Eb, Ec, Ed, ob, Ee, Ef, oc int32
	var od, oe, of, gu, Eg, Eh, bI, Ei, og, oh, oi, oj, Ej, Ek, El, ok int32
	var ol, om, on, oo, op, oq, or, os, Em, En, cW, W, ot, ou, ov, E int32
	var ow, ox, oy, I, oz, gv, oA, Eo, Ep, g, gw, oB, Eq, Er, oC, oD int32
	var oE, J, Es, Et, Eu, oF, Ev, Ew, Ex, Ey, oG, oH, Ez, EA, EB, oI int32
	var EC, ED, EE, EF, oJ, oK, EG, EH, EI, oL, EJ, EK, EL, EM, oM, gx int32
	var oN, d8, EN, EO, EP, EQ, bb, ER, ES, ET, EU, EV, oO, EW, EX, oP int32
	var oQ, oR, oS, oT, d9, EY, EZ, E0, E1, aJ, E2, E3, E4, gy, oU, E5 int32
	var E6, E7, oV, E8, E9, oW, oX, oY, oZ, o0, ea, Fa, Fb, Fc, Fd, bc int32
	var Fe, Ff, Fg, Fh, Fi, o1, Fj, Fk, o2, o3, o4, o5, o6, eb, Fl, Fm int32
	var Fn, Fo, aK, Fp, Fq, Fr, gz, o7, Fs, Ft, Fu, o8, Fv, Fw, o9, pa int32
	var pb, pc, pd, ec, Fx, Fy, Fz, FA, bd, FB, FC, gA, pe, FD, FE, FF int32
	var pf, FG, FH, pg, ph, pi, pj, e7, FI, FJ, bJ, FK, pk, pl, pm, pn int32
	var FL, FM, FN, po, pp, pq, pr, ps, pt, pu, pv, FO, FP, cX, gB, FQ int32
	var FR, pw, px, py, FS, FT, cY, pz, aa, pA, pB, pC, H, pD, pE, pF int32
	var T, pG, pH, e8, gC, pI, FU, FV, y, pJ, pK, pL, pM, pN, gD, pO int32
	var FW, FX, pP, pQ, pR, FY, FZ, bK, F0, pS, F1, pT, F2, F3, bL, pU int32
	var pV, F4, F5, F6, pW, F7, F8, pX, pY, pZ, p0, p1, F9, Ga, bM, Gb int32
	var p2, Gc, p3, Gd, Ge, bN, p4, p5, Gf, Gg, Gh, p6, Gi, Gj, p7, p8 int32
	var p9, qa, qb, Gk, Gl, bO, Gm, qc, Gn, qd, Go, Gp, bP, qe, qf, Gq int32
	var Gr, Gs, qg, Gt, Gu, qh, qi, qj, qk, e9, Gv, Gw, co, Gx, ql, qm int32
	var Gy, Gz, GA, qn, qo, qp, qq, qr, qs, qt, qu, GB, GC, cZ, GD, GE int32
	var qv, qw, qx, GF, GG, bQ, GH, qy, GI, qz, GJ, GK, cp, qA, qB, c0 int32
	var qC, qD, qE, GL, GM, GN, qF, qG, GO, GP, bR, GQ, qH, GR, qI, GS int32
	var GT, cq, qJ, qK, c1, qL, qM, qN, GU, GV, GW, qO, qP, GX, GY, c2 int32
	var X, qQ, qR, qS, fa, z, qT, qU, qV, qW, D, qX, qY, qZ, q0, q1 int32
	var gE, gF, q2, GZ, G2, r, q3, G4, Ha, q4, q5, q6, K, gG, gH, gI int32
	var gJ, gK, q7, gL, gM, Hb, Hc, bS, Hd, q8, He, q9, Hf, Hg, bT, ra int32
	var rb, Hh, Hi, Hj, rc, Hk, Hl, rd, re, rf, rg, gN, gO, Hm, Hn, bU int32
	var Ho, rh, Hp, ri, Hq, Hr, bV, rj, rk, Hs, Ht, Hu, rl, Hv, Hw, rm int32
	var rn, ro, rp, gP, gQ, Hx, Hy, bW, Hz, rq, HA, rr, HB, HC, bX, rs int32
	var rt, HD, HE, HF, ru, HG, HH, rv, rw, rx, ry, rz, ed, HI, HJ, HK int32
	var HL, bY, HM, HN, HO, HP, rA, HQ, HR, rB, rC, rD, rE, rF, ee, HS int32
	var HT, HU, HV, be, HW, HX, gR, rG, HY, HZ, H0, rH, H1, H2, rI, rJ int32
	var rK, rL, rM, ef, H3, H4, H5, H6, bf, H7, H8, H9, Ia, Ib, rN, Ic int32
	var Id, rO, rP, rQ, rR, gS, Ie, If, bZ, Ig, rS, rT, rU, rV, Ih, Ii int32
	var Ij, rW, rX, rY, rZ, r0, r1, r2, r3, Ik, Il, c3, gT, Im, In, r4 int32
	var r5, r6, Io, Ip, c4, r7, ab, fb, fc, fd, r8, r9, sa, sb, aj, sc int32
	var sd, se, aB, sf, gU, sg, Iq, Ir, A, sh, si, sj, sk, Is, It, sl int32
	var sm, gV, aC, sn, Iu, Iv, b0, Iw, so, Ix, sp, Iy, Iz, b1, sq, sr int32
	var IA, IB, IC, ss, ID, IE, st, su, sv, sw, sx, IF, IG, b2, IH, sy int32
	var II, sz, IJ, IK, b3, sA, sB, IL, IM, IN, sC, IO, IP, sD, sE, sF int32
	var sG, IQ, IR, b4, IS, sH, IT, sI, IU, IV, b5, sJ, sK, IW, IX, IY int32
	var sL, IZ, I0, sM, sN, sO, sP, sQ, eg, I1, I2, I3, I4, b6, I5, I6 int32
	var I7, I8, sR, I9, Ja, sS, sT, sU, sV, eh, Jb, Jc, Jd, Je, bg, Jf int32
	var Jg, Jh, Ji, Jj, sW, Jk, Jl, sX, sY, sZ, fe, Jm, Jn, b7, Jo, s0 int32
	var s1, s2, s3, Jp, Jq, Jr, s4, s5, s6, s7, s8, s9, ta, tb, Js, Jt int32
	var c5, gW, Ju, Jv, tc, td, te, Jw, Jx, c6, tf, Y, tg, th, ti, at int32
	var tj, tk, tl, aL, tm, gX, tn, Jy, Jz, v, to, JA, JB, tp, tq, gY int32
	var au, tr, ei, JC, JD, JE, JF, bh, JG, JH, JI, JJ, JK, ts, JL, JM int32
	var tt, tu, tv, tw, ej, JN, JO, JP, JQ, b8, JR, JS, JT, JU, tx, JV int32
	var JW, ty, tz, tA, tB, ek, JX, JY, JZ, J0, aM, J1, J2, J3, gZ, tC int32
	var J4, J5, J6, tD, J7, J8, tE, tF, tG, tH, el, J9, Ka, Kb, Kc, bi int32
	var Kd, Ke, Kf, Kg, Kh, tI, Ki, Kj, tJ, tK, tL, tM, em, Kk, Kl, Km int32
	var Kn, bj, Ko, Kp, g0, tN, Kq, Kr, Ks, tO, Kt, Ku, tP, tQ, tR, tS int32
	var en, Kv, Kw, Kx, Ky, bk, Kz, KA, KB, KC, KD, tT, KE, KF, tU, tV int32
	var tW, ff, KG, KH, b9, KI, tX, tY, tZ, t0, KJ, KK, KL, t1, t2, t3 int32
	var t4, t5, t6, t7, t8, eo, KM, KN, KO, KP, cr, KQ, t9, KR, KS, KT int32
	var ua, ub, uc, KU, KV, ep, ud, KW, KX, aN, ue, uf, KY, KZ, K0, K1 int32
	var ug, uh, ui, uj, K2, K3, c7, uk, K4, K5, K6, ul, um, un, K7, K8 int32
	var eq, uo, K9, La, aO, up, uq, Lb, Lc, Ld, Le, ur, us, ut, uu, Lf int32
	var Lg, c8, uv, Lh, Li, Lj, uw, ux, uy, Lk, Ll, er, uz, Lm, Ln, aP int32
	var uA, uB, Lo, Lp, Lq, Lr, uC, uD, uE, uF, Ls, Lt, c9, uG, Lu, Lv int32
	var Lw, uH, uI, uJ, Lx, Ly, es, uK, Lz, LA, aQ, uL, uM, LB, LC, LD int32
	var LE, uN, uO, uP, uQ, LF, LG, da, uR, LH, LI, LJ, uS, uT, LK, LL int32
	var db, uU, LM, LN, LO, uV, uW, et, dc, uX, LP, LQ, LR, uY, uZ, eu int32
	var u0, dd, de, fg, fh, fi, u1, u2, u3, u4, g1, g2, g3, g4, df, dg int32
	var g5, g6, u5, u6, u7, g7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh int32
	var ev, ew, ex, ey, ez, eA, vi, fj, dh, di, dj, dk, dl, dm, vj, vk int32
	var vl, vm, fk, aR, aS, aT, aU, aV, aW, vn, aD, aE, aF, aG, g8, g9 int32
	var ha, hb, hc, vo, hd, he, hf, hg, hh, av, aw, ax, ay, az, aA, vp int32
	var vq, vr, hi, ak, al, am, an, vs, vt, vu, vv, vw, fl, fm, fn, fo int32
	var fp, fq, vx, vy, vz, L, N, O, P, Q, R, vA, vB, vC, vD, vE int32
	var vF, vG, vH, hj, fr, vI, vJ, vK, dn, do, dp, hk, hl, hm, hn, ho int32
	var fs, hp, hq, hr, hs, ft, fu, fv, vL, ao, ap, aq, ar, vM, vN, vO int32
	var vP, vQ, cs, ct, cu, cv, cw, cx, vR, i, j, k, h, l, n, o int32
	var p, vS, vT, ac, ad, ae, af, ag, ah, ai, vU, vV, eB, eC, eD, eE int32
	var eF, eG, dq, dr, ds, dt, du, dv, vW, vX, eH, eI, eJ, eK, eL, dw int32
	var dx, dy, dz, dA, vY, vZ, eM, cy, eN, eO, v0, v1, cz, cA, cB, v2 int32
	var v3, bl, bm, aX, aY, v4, v5, v6, LS, LT, LU, ht, hu, v7, v8, v9 int32
	var wa, b, c, LV, wb, LW, LX, hv, wc, fw, LY, wd, we, LZ, L0, L3 int32
	var L5, L7, Ma, wf, hw int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wp, xS, yW, y6, zg, zr, zB, zJ, zY, Ab, Al, Ay, AJ, AT, A5, Bf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, Bx, BL, BV, B5, Cg, Cq, CB, CL, CT, C7, C8, Di, Dj, Du, Dv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DN, D9, Ei, ER, ES, E2, E3, Fe, Ff, Fp, Fq, FB, FK, Gx, HM, HW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H7, H8, Ig, I5, Jf, Jg, Jo, JG, JH, JR, J1, J2, Kd, Ke, Ko, Kz
	_, _, _ = KA, KI, KQ
	wg = m.G0
	d = wg - 256
	m.G0 = d
	wh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[6])))
	if hx == 0 {
		goto dl
	}
	if hx != l0 {
		goto dm
	}
	hw = 0
X:
	m.G0 = d + 256
	return hw
dl:
	hy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hy {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hy + 1
dn:
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[6]))) = l0
	eP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[7]))) = eP
	fx = 0
	if eP != 0 {
		goto do
	}
	b = fx
	c = 1
a:
	LV = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[6])))
	if wb == 0 {
		goto dp
	}
	LW = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[7])))
	if b^1|base.B2i32(LX == 0) != 0 {
		fw = wb
		goto dq
	}
	hv = m.G1
	Fn3185(m, hv+12085, c, hv+1049)
	a = m.M
	wc = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[6])))
	if wc == 0 {
		goto l
	}
	fw = wc
dq:
	LY = m.G1
	*(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[6]))) = 0
	wd = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < wd {
		goto l
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = we
	if we != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
l:
	L7 = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[6])))
	if Ma != 0 {
		goto dr
	}
	wf = -1
ds:
	hw = wf
	goto X
dm:
	wi = m.G1
	wj = m.G6
	wk = *(*int32)(unsafe.Add(a, uint32(wj)))
	m.Env.PyErr_SetString(m, wk, wi+84841)
	a = m.M
	hw = -1
	goto X
do:
	hA = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < hA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = hA + 1
dt:
	hB = m.G1
	hC = m.Env.PyImport_AddModuleRef(m, hB+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[8]))) = hC
	if hC == 0 {
		b = fx
		c = 1
		goto a
	}
	hD = m.G1
	hE = m.Env.PyImport_AddModuleRef(m, hD+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[9]))) = hE
	if hE == 0 {
		b = fx
		c = 1
		goto a
	}
	hF = 0
	fy = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[6])))
	wm = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[8])))
	wn = m.Env.PyObject_SetAttrString(m, wl, fy+71284, wm)
	a = m.M
	if !(hF <= wn) {
		b = hF
		c = 1
		goto a
	}
	wo = m.G7
	fz = *(*int32)(unsafe.Add(a, uint32(wo)))
	if fz&-65536 == 51314688 {
		goto du
	}
	hG = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(fz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(fz)>>(uint(hG)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fA + 12090
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fA + 38923
	hH = d + 48
	wp = m.Env.PyOS_snprintf(m, hH, int32(200), fA+58098, d+hG)
	a = m.M
	hI = 1
	fB = 0
	wq = m.Env.PyErr_WarnEx(m, fB, hH, hI)
	a = m.M
	if wq < fB {
		b = fB
		c = hI
		goto a
	}
du:
	hJ = 0
	wr = m.G1
	hK = m.Env.PyTuple_New(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[10]))) = hK
	if hK == 0 {
		b = hJ
		c = 1
		goto a
	}
	hL = 0
	hM = m.G1
	hN = m.Env.PyBytes_FromStringAndSize(m, hM+89434, hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[11]))) = hN
	if hN == 0 {
		b = hL
		c = 1
		goto a
	}
	hO = 0
	hP = m.G1
	hQ = m.Env.PyUnicode_FromStringAndSize(m, hP+89434, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[12]))) = hQ
	if hQ == 0 {
		b = hO
		c = 1
		goto a
	}
	fC = 0
	as = m.Env.PyBytes_FromStringAndSize(m, fC, int32(5852))
	a = m.M
	if as == fC {
		b = fC
		c = 1
		goto a
	}
	dB = as + 16
	hR = 0
	hS = hR
	fD = hR
dv:
	ws = m.G1
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ws+297920+fD))))
	cC = hS
	eQ = wt | 65280
	ca = fD + 1
dw:
	if eQ&1 == 0 {
		goto dx
	}
	wu = m.G1
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(wu+297920+ca))))
	*(*uint8)(unsafe.Add(a, uint32(dB+cC))) = uint8(wv)
	hT = 1
	eS = cC + hT
	eT = ca + hT
dy:
	if 5852 <= uint32(eS) {
		goto dz
	}
	if eQ&512 == 0 {
		hS = eS
		fD = eT
		goto dv
	}
	cC = eS
	eQ = int32(uint32(eQ) >> 1)
	ca = eT
	goto dw
dz:
	if eT != 3628 {
		goto dA
	}
	fI = 0
	fJ = fI
	eU = fI
	fK = fI
dB:
	wz = m.G1
	wA = int32(*(*uint16)(unsafe.Add(a, uint32(wz+296976+eU))))
	hX = wA & 1023
	hY = 0
	eV = m.Env.PyUnicode_DecodeUTF8(m, dB+fJ, hX, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eV
	if eV == hY {
		eW = eV
		goto Y
	}
	if uint32(fK) < 24 {
		eW = eV
		goto Y
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	eW = wB
Y:
	if eW != 0 {
		goto dC
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hZ {
		goto Z
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h0
	if h0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	b = 0
	c = 1
	goto a
dx:
	hU = ca + 2
	ww = m.G1
	hV = ww + 297920 + ca
	hW = int32(*(*int8)(unsafe.Add(a, uint32(hV))))
	fE = hW & 255
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(hV+1))))
	if hW <= -1 {
		goto dD
	}
	fF = hU
	eR = dC
	fG = fE
aa:
	fH = eR + 3
	if fH == 0 {
		goto dE
	}
	base.MemoryCopy(m, dB+cC, dB+(cC-(fG+eR))+-3, fH)
dE:
	eS = fH + cC
	eT = fF
	goto dy
dD:
	if !(base.I32_extend8_s(dC) < 0) {
		fF = hU
		eR = dC & 31
		fG = dC<<2&384 + fE
		goto aa
	}
	wx = m.G1
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(wx+297920+ca+2))))
	fF = ca + 3
	eR = wy
	fG = dC<<7&16256 + fE
	goto aa
ab:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	b = v9
	c = wa
	goto a
dA:
	LS = m.G1
	LT = m.G6
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	m.Env.PyErr_SetString(m, LU, LS+57320)
	a = m.M
	ht = 1
	hu = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v7 {
		b = hu
		c = ht
		goto a
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = v8
	if v8 != 0 {
		b = hu
		c = ht
		goto a
	}
	v9 = hu
	wa = ht
	goto ab
dF:
	fL = h1
	eX = -160
dG:
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+297760+eX+160))))
	h5 = m.Env.PyBytes_FromStringAndSize(m, dB+fL, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3+782532+eX+1208))) = h5
	if h5 != 0 {
		goto dH
	}
	fM = 1
	fN = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h6 {
		b = fN
		c = fM
		goto a
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h7
	if h7 == 0 {
		v9 = fN
		wa = fM
		goto ab
	}
	b = fN
	c = fM
	goto a
dC:
	wC = m.G1
	*(*int32)(unsafe.Add(a, uint32(wC+782532+eU+272))) = eW
	h1 = fJ + hX
	h2 = fK + 1
	if h2 != 194 {
		fJ = h1
		eU = eU + 4
		fK = h2
		goto dB
	}
	goto dF
dI:
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	fO = 272
dJ:
	dD = 1
	fP = 0
	wD = m.G1
	wE = *(*int32)(unsafe.Add(a, uint32(wD+782532+fO)))
	wF = m.Env.PyObject_Hash(m, wE)
	a = m.M
	if wF == -1 {
		b = fP
		c = dD
		goto a
	}
	ib = fO + 4
	if ib != 1208 {
		fO = ib
		goto dJ
	}
	wG = m.G1
	ic = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[13]))) = ic
	if ic == 0 {
		b = fP
		c = dD
		goto a
	}
	wH = m.G1
	id = m.Env.PyFloat_FromDouble(m, float64(0.001))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[14]))) = id
	if id == 0 {
		b = fP
		c = dD
		goto a
	}
	cD = 0
	wI = m.G1
	ie = m.Env.PyLong_FromLong(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[15]))) = ie
	if ie == cD {
		b = cD
		c = dD
		goto a
	}
	wJ = m.G1
	ig = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[16]))) = ig
	if ig == 0 {
		b = cD
		c = dD
		goto a
	}
	fQ = 1
	wK = m.G1
	ih = m.Env.PyLong_FromLong(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[17]))) = ih
	if ih == 0 {
		b = cD
		c = fQ
		goto a
	}
	wL = m.G1
	ii = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[18]))) = ii
	if ii == 0 {
		b = cD
		c = fQ
		goto a
	}
	wM = m.Env.PyErr_Occurred(m)
	a = m.M
	if wM != 0 {
		goto j
	}
	wN = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = wN
	ij = 1
	dE = m.Env.PyTuple_Pack(m, ij, d)
	a = m.M
	if dE == 0 {
		goto dK
	}
	ik = m.G1
	il = Fn3168(m, 0, ik+641616, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[19]))) = il
	im = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < im {
		io = il
		goto dL
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = in
	if in != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
dM:
	wO = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[19])))
	io = wP
dL:
	if io != 0 {
		goto ad
	}
dK:
	wQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wQ == 0 {
		goto ad
	}
	b = ij
	c = 1
	goto a
dH:
	h8 = eX + 4
	if h8 != 0 {
		fL = fL + h4
		eX = h8
		goto dG
	}
	goto dI
j:
	v6 = 1
	b = v6
	c = v6
	goto a
ad:
	wR = m.Env.PyErr_Occurred(m)
	a = m.M
	if wR != 0 {
		goto j
	}
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[20])))
	if wT == 0 {
		goto dN
	}
	fR = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[6])))
	wV = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[21])))
	wW = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[22])))
	wX = m.Env.PyObject_SetAttr(m, wU, wV, wW)
	a = m.M
	if wX < 0 {
		goto j
	}
dN:
	fS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if fS == 0 {
		goto j
	}
	wY = m.G1
	wZ = m.Env.PyDict_GetItemString(m, fS, wY+12090)
	a = m.M
	if wZ != 0 {
		goto dO
	}
	ip = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[6])))
	w1 = m.Env.PyDict_SetItemString(m, fS, ip+12090, w0)
	a = m.M
	if w1 < 0 {
		goto j
	}
dO:
	w2 = Fn3169(m)
	a = m.M
	if w2 < 0 {
		goto j
	}
	w3 = Fn3170(m)
	a = m.M
	if w3 < 0 {
		goto j
	}
	w4 = Fn3171(m)
	a = m.M
	if w4 < 0 {
		goto j
	}
	w5 = Fn3172(m)
	a = m.M
	if w5 < 0 {
		goto j
	}
	fT = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = w6
	w7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w7
	dF = 1
	w8 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[25])))
	aH = Fn3173(m, w8, d+48, 2)
	a = m.M
	if aH == 0 {
		b = dF
		c = 8
		goto a
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[24])))
	eY = 8
	is = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[23])))
	cE = Fn3174(m, aH, is)
	a = m.M
	if cE == 0 {
		fu = eY
		fv = aH
		goto y
	}
	it = 0
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[7])))
	xb = m.Env.PyDict_SetItem(m, xa, is, cE)
	a = m.M
	if xb < it {
		hp = cE
		hq = eY
		hr = aH
		hs = it
		goto L
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iu {
		goto ae
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iv
	if iv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
ae:
	cF = Fn3174(m, aH, ir)
	a = m.M
	if cF == 0 {
		fu = eY
		fv = aH
		goto y
	}
	iw = 0
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[7])))
	xe = m.Env.PyDict_SetItem(m, xd, ir, cF)
	a = m.M
	if xe < iw {
		hl = cF
		hm = eY
		hn = aH
		ho = iw
		goto M
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ix {
		goto af
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iy
	if iy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
af:
	iz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iz {
		goto ag
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iA
	if iA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ag:
	iB = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xf
	xg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[27])))
	cb = Fn3173(m, xg, d+48, 1)
	a = m.M
	if cb != 0 {
		goto dP
	}
	b = 1
	c = 9
	goto a
m:
	v4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < v4 {
		b = dF
		c = aX
		goto a
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = v5
	if v5 != 0 {
		b = dF
		c = aX
		goto a
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	b = dF
	c = aX
	goto a
n:
	if bm == 0 {
		b = dF
		c = bl
		goto a
	}
	aX = bl
	aY = bm
	goto m
s:
	v2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < v2 {
		bl = cz
		bm = cB
		goto n
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = v3
	if v3 != 0 {
		bl = cz
		bm = cB
		goto n
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bl = cz
	bm = cB
	goto n
z:
	if cy == 0 {
		goto N
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < v0 {
		goto N
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = v1
	if v1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
N:
	if eN == 0 {
		bl = eM
		bm = eO
		goto n
	}
	cz = eM
	cA = eN
	cB = eO
	goto s
A:
	vY = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < vY {
		eM = dw
		cy = dx
		eN = dz
		eO = dA
		goto z
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = vZ
	if vZ != 0 {
		eM = dw
		cy = dx
		eN = dz
		eO = dA
		goto z
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	eM = dw
	cy = dx
	eN = dz
	eO = dA
	goto z
B:
	if eJ == 0 {
		eM = eH
		cy = eI
		eN = eK
		eO = eL
		goto z
	}
	dw = eH
	dx = eI
	dy = eJ
	dz = eK
	dA = eL
	goto A
C:
	vW = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < vW {
		eH = dq
		eI = dr
		eJ = ds
		eK = dt
		eL = du
		goto B
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = vX
	if vX != 0 {
		eH = dq
		eI = dr
		eJ = ds
		eK = dt
		eL = du
		goto B
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	eH = dq
	eI = dr
	eJ = ds
	eK = dt
	eL = du
	goto B
D:
	if eG == 0 {
		eH = eB
		eI = eC
		eJ = eD
		eK = eE
		eL = eF
		goto B
	}
	dq = eB
	dr = eC
	ds = eD
	dt = eE
	du = eF
	dv = eG
	goto C
f:
	vU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < vU {
		eB = ad
		eC = ae
		eD = af
		eE = ag
		eF = ah
		eG = ai
		goto D
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = vV
	if vV != 0 {
		eB = ad
		eC = ae
		eD = af
		eE = ag
		eF = ah
		eG = ai
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	eB = ad
	eC = ae
	eD = af
	eE = ag
	eF = ah
	eG = ai
	goto D
b:
	vS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < vS {
		goto ah
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vT
	if vT != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	if i == 0 {
		eB = j
		eC = k
		eD = l
		eE = n
		eF = o
		eG = p
		goto D
	}
	ac = i
	ad = j
	ae = k
	af = l
	ag = n
	ah = o
	ai = p
	goto f
o:
	vR = 0
	i = vR
	j = cs
	k = ct
	h = cu
	l = cv
	n = cw
	o = cx
	p = vR
	goto b
ai:
	cs = vM
	ct = vN
	cu = vO
	cv = 0
	cw = vP
	cx = vQ
	goto o
d:
	vM = ao
	vN = 0
	vO = ap
	vP = aq
	vQ = ar
	goto ai
y:
	vL = 0
	ao = fu
	ap = fv
	aq = vL
	ar = vL
	goto d
L:
	ft = 0
	i = hp
	j = hq
	k = ft
	h = hr
	l = ft
	n = hs
	o = ft
	p = ft
	goto b
M:
	fs = 0
	i = hl
	j = hm
	k = fs
	h = hn
	l = fs
	n = ho
	o = fs
	p = fs
	goto b
dP:
	iC = 9
	xh = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[26])))
	cG = Fn3174(m, cb, iD)
	a = m.M
	if cG == 0 {
		fu = iC
		fv = cb
		goto y
	}
	iE = 0
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[7])))
	xk = m.Env.PyDict_SetItem(m, xj, iD, cG)
	a = m.M
	if xk < iE {
		hl = cG
		hm = iC
		hn = cb
		ho = iE
		goto M
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < iF {
		goto aj
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = iG
	if iG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aj:
	iH = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iH {
		goto ak
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iI
	if iI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ak:
	iJ = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xl
	xm = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[29])))
	cc = Fn3173(m, xm, d+48, 1)
	a = m.M
	if cc == 0 {
		b = 1
		c = 10
		goto a
	}
	iK = 10
	xn = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[28])))
	cH = Fn3174(m, cc, iL)
	a = m.M
	if cH == 0 {
		fu = iK
		fv = cc
		goto y
	}
	iM = 0
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[7])))
	xq = m.Env.PyDict_SetItem(m, xp, iL, cH)
	a = m.M
	if xq < iM {
		hl = cH
		hm = iK
		hn = cc
		ho = iM
		goto M
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < iN {
		goto al
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = iO
	if iO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
al:
	iP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iP {
		goto am
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iQ
	if iQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
am:
	fU = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[30])))
	cI = Fn3173(m, xs, fU, fU)
	a = m.M
	if cI == 0 {
		b = 1
		c = 11
		goto a
	}
	iR = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[7])))
	xu = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[30])))
	xv = m.Env.PyDict_SetItem(m, xt, xu, cI)
	a = m.M
	if !(0 <= xv) {
		ao = 11
		ap = cI
		aq = 0
		ar = fU
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iS {
		goto an
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iT
	if iT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
an:
	fV = 0
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[31])))
	cJ = Fn3173(m, xx, fV, fV)
	a = m.M
	if cJ == 0 {
		b = 1
		c = 12
		goto a
	}
	iU = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[7])))
	xz = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[31])))
	xA = m.Env.PyDict_SetItem(m, xy, xz, cJ)
	a = m.M
	if !(0 <= xA) {
		ao = 12
		ap = cJ
		aq = 0
		ar = fV
		goto d
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iV {
		goto ao
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iW
	if iW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ao:
	fW = 0
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[32])))
	cK = Fn3173(m, xC, fW, fW)
	a = m.M
	if cK == 0 {
		b = 1
		c = 13
		goto a
	}
	iX = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[7])))
	xE = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[32])))
	xF = m.Env.PyDict_SetItem(m, xD, xE, cK)
	a = m.M
	if !(0 <= xF) {
		ao = 13
		ap = cK
		aq = 0
		ar = fW
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto ap
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iZ
	if iZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ap:
	fX = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[7])))
	xH = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[33])))
	xI = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[17])))
	xJ = m.Env.PyDict_SetItem(m, xG, xH, xI)
	a = m.M
	if !(0 <= xJ) {
		b = 1
		c = 17
		goto a
	}
	fY = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[7])))
	xL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[34])))
	xM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[18])))
	xN = m.Env.PyDict_SetItem(m, xK, xL, xM)
	a = m.M
	if !(0 <= xN) {
		b = 1
		c = 18
		goto a
	}
	dG = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[35])))
	xP = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[36])))
	xQ = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[7])))
	xR = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[37])))
	cd = Fn3175(m, dG+640912, xO, xP, xQ, xR)
	a = m.M
	if cd == 0 {
		b = 1
		c = 21
		goto a
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	i0 = 0
	i1 = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[7])))
	xU = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[35])))
	xV = m.Env.PyDict_SetItem(m, xT, xU, cd)
	a = m.M
	if !(i0 <= xV) {
		ao = 21
		ap = cd
		aq = 0
		ar = i0
		goto d
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i2 {
		goto aq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i3
	if i3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aq:
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[26])))
	cL = Fn3176(m, xX)
	a = m.M
	if cL == 0 {
		goto ar
	}
	eZ = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = x1
	dH = Fn3177(m, d+48, 4)
	a = m.M
	if dH != 0 {
		goto dQ
	}
	dn = 46
	do = 0
	dp = cL
t:
	hk = 0
	dq = dn
	dr = hk
	ds = hk
	dt = hk
	du = do
	dv = dp
	goto C
ar:
	b = 1
	c = 46
	goto a
dQ:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = i4
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = x3
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = dH
	cM = Fn3178(m, cL, d+52, -2147483646, i4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < i5 {
		goto as
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = i6
	if i6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
as:
	i7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < i7 {
		goto at
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = i8
	if i8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
at:
	if cM == 0 {
		goto ar
	}
	i9 = 0
	ja = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[7])))
	x5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[42])))
	x6 = m.Env.PyDict_SetItem(m, x4, x5, cM)
	a = m.M
	if !(i9 <= x6) {
		ao = 46
		ap = cM
		aq = 0
		ar = i9
		goto d
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jb {
		goto au
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jc
	if jc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
au:
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[42])))
	bn = Fn3176(m, x8)
	a = m.M
	if bn == 0 {
		b = 1
		c = 48
		goto a
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[43])))
	jf = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[44])))
	x9 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(x9)+76))
	if jg == 0 {
		goto dR
	}
	ya = m.T0[jg].(func(*base.Module, int32, int32, int32) int32)(m, bn, jf, je)
	a = m.M
	jh = ya
dS:
	fZ = 0
	if fZ <= jh {
		goto dT
	}
	ao = 48
	ap = bn
	aq = 0
	ar = fZ
	goto d
dR:
	yb = m.Env.PyObject_SetAttr(m, bn, jf, je)
	a = m.M
	jh = yb
	goto dS
dT:
	ji = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ji {
		goto av
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jj
	if jj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
av:
	yc = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[42])))
	bo = Fn3176(m, yd)
	a = m.M
	if bo == 0 {
		b = 1
		c = 53
		goto a
	}
	ye = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[38])))
	yf = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(yf)+72))
	if jl == 0 {
		goto dU
	}
	yg = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, bo, jk)
	a = m.M
	aZ = yg
dV:
	if aZ != 0 {
		goto dW
	}
	ao = 53
	ap = bo
	aq = 0
	ar = fZ
	goto d
dU:
	yh = m.Env.PyObject_GetAttr(m, bo, jk)
	a = m.M
	aZ = yh
	goto dV
dW:
	jm = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jm {
		goto aw
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jn
	if jn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[45])))
	jq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[44])))
	yi = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(yi)+76))
	if jr == 0 {
		goto dX
	}
	yj = m.T0[jr].(func(*base.Module, int32, int32, int32) int32)(m, aZ, jq, jp)
	a = m.M
	js = yj
dY:
	f0 = 0
	if f0 <= js {
		goto dZ
	}
	dn = 53
	do = f0
	dp = aZ
	goto t
dX:
	yk = m.Env.PyObject_SetAttr(m, aZ, jq, jp)
	a = m.M
	js = yk
	goto dY
dZ:
	jt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jt {
		goto ax
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ju
	if ju != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ax:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[42])))
	bp = Fn3176(m, ym)
	a = m.M
	if bp == 0 {
		b = 1
		c = 54
		goto a
	}
	yn = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[39])))
	yo = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(yo)+72))
	if jw == 0 {
		goto d0
	}
	yp = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, bp, jv)
	a = m.M
	a0 = yp
d1:
	if a0 != 0 {
		goto d2
	}
	dn = 54
	do = f0
	dp = bp
	goto t
d0:
	yq = m.Env.PyObject_GetAttr(m, bp, jv)
	a = m.M
	a0 = yq
	goto d1
d2:
	jx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jx {
		goto ay
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jy
	if jy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[46])))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[44])))
	yr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(yr)+76))
	if jC == 0 {
		goto d3
	}
	ys = m.T0[jC].(func(*base.Module, int32, int32, int32) int32)(m, a0, jB, jA)
	a = m.M
	jD = ys
d4:
	f1 = 0
	if f1 <= jD {
		goto d5
	}
	ao = 54
	ap = a0
	aq = 0
	ar = f1
	goto d
d3:
	yt = m.Env.PyObject_SetAttr(m, a0, jB, jA)
	a = m.M
	jD = yt
	goto d4
d5:
	jE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jE {
		goto az
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jF
	if jF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
az:
	yu = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[42])))
	bq = Fn3176(m, yv)
	a = m.M
	if bq == 0 {
		b = 1
		c = 55
		goto a
	}
	yw = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[40])))
	yx = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(yx)+72))
	if jH == 0 {
		goto d6
	}
	yy = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, bq, jG)
	a = m.M
	a1 = yy
d7:
	if a1 != 0 {
		goto d8
	}
	ao = 55
	ap = bq
	aq = 0
	ar = f1
	goto d
d6:
	yz = m.Env.PyObject_GetAttr(m, bq, jG)
	a = m.M
	a1 = yz
	goto d7
d8:
	jI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jI {
		goto aA
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jJ
	if jJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aA:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[47])))
	jM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[44])))
	yA = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(yA)+76))
	if jN == 0 {
		goto d9
	}
	yB = m.T0[jN].(func(*base.Module, int32, int32, int32) int32)(m, a1, jM, jL)
	a = m.M
	jO = yB
ea:
	f2 = 0
	if f2 <= jO {
		goto eb
	}
	dn = 55
	do = f2
	dp = a1
	goto t
d9:
	yC = m.Env.PyObject_SetAttr(m, a1, jM, jL)
	a = m.M
	jO = yC
	goto ea
eb:
	jP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jP {
		goto aB
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jQ
	if jQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aB:
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[42])))
	br = Fn3176(m, yE)
	a = m.M
	if br == 0 {
		b = 1
		c = 56
		goto a
	}
	yF = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(yF)+uint32(_consts[41])))
	yG = *(*int32)(unsafe.Add(a, uint32(br)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(yG)+72))
	if jS == 0 {
		goto ec
	}
	yH = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, br, jR)
	a = m.M
	a2 = yH
ed:
	if a2 != 0 {
		goto ee
	}
	dn = 56
	do = f2
	dp = br
	goto t
ec:
	yI = m.Env.PyObject_GetAttr(m, br, jR)
	a = m.M
	a2 = yI
	goto ed
ee:
	jT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jT {
		goto aC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jU
	if jU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aC:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[48])))
	jX = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[44])))
	yJ = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(yJ)+76))
	if jY == 0 {
		goto ef
	}
	yK = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, a2, jX, jW)
	a = m.M
	jZ = yK
eg:
	e0 = 0
	if e0 <= jZ {
		goto eh
	}
	ao = 56
	ap = a2
	aq = 0
	ar = e0
	goto d
ef:
	yL = m.Env.PyObject_SetAttr(m, a2, jX, jW)
	a = m.M
	jZ = yL
	goto eg
eh:
	j0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j0 {
		goto aD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j1
	if j1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[28])))
	cN = Fn3176(m, yN)
	a = m.M
	if cN == 0 {
		b = 1
		c = 60
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cN
	j2 = 60
	Z = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Z == 0 {
		vI = j2
		vJ = cN
		vK = e0
		goto aE
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j3 {
		goto aF
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j4
	if j4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aF:
	j5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j5 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = j5 + 1
ei:
	F = Fn3179(m, Z)
	a = m.M
	if F == 0 {
		vG = j2
		vH = e0
		hj = Z
		goto aG
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < j6 {
		goto aH
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = j7
	if j7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	j8 = 0
	S = Fn3180(m, j8, F)
	a = m.M
	if S != 0 {
		goto ej
	}
	vB = 60
	vC = F
	vD = j8
	vE = Z
ek:
	vF = 0
	dq = vB
	dr = vF
	ds = vC
	dt = vF
	du = vD
	dv = vE
	goto C
aE:
	ao = vI
	ap = vJ
	aq = 0
	ar = vK
	goto d
aG:
	fr = 0
	i = fr
	j = vG
	k = fr
	h = hj
	l = fr
	n = fr
	o = vH
	p = hj
	goto b
ej:
	j9 = 0
	f3 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[49])))
	yO = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[36])))
	yP = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[50])))
	u = Fn3181(m, S, F, ka, ka, j9, yO, yP)
	a = m.M
	if u == 0 {
		f4 = 0
		i = f4
		j = 60
		k = f4
		h = S
		l = F
		n = j9
		o = f4
		p = Z
		goto b
	}
	if F == Z {
		goto el
	}
	kb = 0
	yQ = m.G1
	yR = m.Env.PyDict_SetItemString(m, u, yQ+71720, Z)
	a = m.M
	if yR < kb {
		vy = kb
		vz = Z
		goto aI
	}
el:
	kc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kc {
		goto aJ
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kd
	if kd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	ke = 63
	dI = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[51])))
	yT = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[36])))
	yU = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[7])))
	yV = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[52])))
	bs = Fn3175(m, dI+640928, yS, yT, yU, yV)
	a = m.M
	if bs == 0 {
		ak = u
		al = ke
		am = S
		an = F
		goto e
	}
	yW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	yX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	yY = m.G9
	yZ = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[53])))
	if yX != yY {
		goto em
	}
	y0 = m.Env.PyDict_SetItem(m, u, kf, bs)
	a = m.M
	kg = y0
en:
	kh = 0
	if kg < kh {
		L = u
		N = ke
		O = S
		P = F
		Q = kh
		R = bs
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ki {
		goto aK
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kj
	if kj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aK:
	kk = 66
	dJ = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[54])))
	y3 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[36])))
	y4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[7])))
	y5 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[55])))
	bt = Fn3175(m, dJ+640944, y2, y3, y4, y5)
	a = m.M
	if bt == 0 {
		ak = u
		al = kk
		am = S
		an = F
		goto e
	}
	y6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	y7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y8 = m.G9
	y9 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[56])))
	if y7 != y8 {
		goto eo
	}
	za = m.Env.PyDict_SetItem(m, u, kl, bt)
	a = m.M
	km = za
ep:
	kn = 0
	if km < kn {
		L = u
		N = kk
		O = S
		P = F
		Q = kn
		R = bt
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ko {
		goto aL
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kp
	if kp != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aL:
	kq = 69
	dK = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[57])))
	zd = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[36])))
	ze = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[7])))
	zf = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[58])))
	a3 = Fn3175(m, dK+640960, zc, zd, ze, zf)
	a = m.M
	if a3 == 0 {
		ak = u
		al = kq
		am = S
		an = F
		goto e
	}
	zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	zh = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = f5
	kr = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kr {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = kr + 1
eq:
	zi = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zj = m.G9
	zk = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[60])))
	if zi != zj {
		goto er
	}
	zl = m.Env.PyDict_SetItem(m, u, ks, a3)
	a = m.M
	kt = zl
es:
	ku = 0
	if kt < ku {
		L = u
		N = kq
		O = S
		P = F
		Q = ku
		R = a3
		goto c
	}
	kv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kv {
		goto aM
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kw
	if kw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aM:
	kx = 73
	dL = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[61])))
	zo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[36])))
	zp = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[7])))
	zq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[62])))
	bu = Fn3175(m, dL+640976, zn, zo, zp, zq)
	a = m.M
	if bu == 0 {
		ak = u
		al = kx
		am = S
		an = F
		goto e
	}
	zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	zs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zt = m.G9
	zu = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[63])))
	if zs != zt {
		goto et
	}
	zv = m.Env.PyDict_SetItem(m, u, ky, bu)
	a = m.M
	kz = zv
eu:
	kA = 0
	if kz < kA {
		L = u
		N = kx
		O = S
		P = F
		Q = kA
		R = bu
		goto c
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kB {
		goto aN
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kC
	if kC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aN:
	kD = 80
	dM = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[64])))
	zy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[36])))
	zz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[7])))
	zA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[65])))
	bv = Fn3175(m, dM+640992, zx, zy, zz, zA)
	a = m.M
	if bv == 0 {
		ak = u
		al = kD
		am = S
		an = F
		goto e
	}
	zB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	zC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	zD = m.G9
	zE = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[66])))
	if zC != zD {
		goto ev
	}
	zF = m.Env.PyDict_SetItem(m, u, kE, bv)
	a = m.M
	kF = zF
ew:
	kG = 0
	if kF < kG {
		L = u
		N = kD
		O = S
		P = F
		Q = kG
		R = bv
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kH {
		goto aO
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kI
	if kI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aO:
	f6 = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[49])))
	ce = Fn3182(m, S, zI, F, u, f6, f6)
	a = m.M
	if ce != 0 {
		goto ex
	}
	fl = u
	fm = 60
	fn = S
	fo = F
	fp = f6
	fq = 0
O:
	vx = 0
	i = fl
	j = fm
	k = vx
	h = fn
	l = fo
	n = fp
	o = fq
	p = vx
	goto b
c:
	vA = 0
	i = L
	j = N
	k = vA
	h = O
	l = P
	n = Q
	o = vA
	p = R
	goto b
aI:
	L = u
	N = 60
	O = S
	P = F
	Q = vy
	R = vz
	goto c
aP:
	fl = vs
	fm = vt
	fn = vu
	fo = vv
	fp = 0
	fq = vw
	goto O
e:
	vs = ak
	vt = al
	vu = am
	vv = an
	vw = 0
	goto aP
em:
	y1 = m.Env.PyObject_SetItem(m, u, kf, bs)
	a = m.M
	kg = y1
	goto en
eo:
	zb = m.Env.PyObject_SetItem(m, u, kl, bt)
	a = m.M
	km = zb
	goto ep
er:
	zm = m.Env.PyObject_SetItem(m, u, ks, a3)
	a = m.M
	kt = zm
	goto es
et:
	zw = m.Env.PyObject_SetItem(m, u, ky, bu)
	a = m.M
	kz = zw
	goto eu
ev:
	zG = m.Env.PyObject_SetItem(m, u, kE, bv)
	a = m.M
	kF = zG
	goto ew
ex:
	zJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ce)
	a = m.M
	kJ = 0
	kK = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[7])))
	zL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[49])))
	zM = m.Env.PyDict_SetItem(m, zK, zL, ce)
	a = m.M
	if zM < kJ {
		vy = kJ
		vz = ce
		goto aI
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kL {
		goto aQ
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kM
	if kM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	kN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kN {
		goto aR
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kO
	if kO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aR:
	kP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kP {
		goto aS
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kQ
	if kQ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	kR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kR {
		goto aT
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kS
	if kS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		b = 1
		c = 84
		goto a
	}
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[23])))
	t = Fn3176(m, zO)
	a = m.M
	if t != 0 {
		goto ey
	}
	fb = 84
	fc = 0
	fd = s
P:
	r8 = 0
	dw = fb
	dx = fc
	dy = fd
	dz = r8
	dA = r8
	goto A
aU:
	hi = 0
	i = e
	j = vq
	k = vr
	h = t
	l = s
	n = hi
	o = hi
	p = hi
	goto b
g:
	vp = 0
	i = av
	j = aw
	k = ax
	h = ay
	l = az
	n = aA
	o = vp
	p = vp
	goto b
Q:
	fl = hd
	fm = he
	fn = hf
	fo = hg
	fp = hh
	fq = 0
	goto O
R:
	vo = 0
	ac = g8
	ad = g9
	ae = ha
	af = hb
	ag = vo
	ah = vo
	ai = hc
	goto f
h:
	g8 = aD
	g9 = aE
	ha = 0
	hb = aF
	hc = aG
	goto R
k:
	vn = 0
	i = aR
	j = aS
	k = vn
	h = aT
	l = aU
	n = vn
	o = aV
	p = aW
	goto b
E:
	aR = C
	aS = fk
	aT = q
	aU = G
	aV = 0
	aW = x
	goto k
aV:
	vm = 0
	i = vk
	j = 330
	k = vl
	h = E
	l = vm
	n = g
	o = vm
	p = I
	goto b
p:
	vj = 0
	i = dh
	j = di
	k = vj
	h = dj
	l = vj
	n = dk
	o = dl
	p = dm
	goto b
F:
	dh = J
	di = fj
	dj = E
	dk = g
	dl = 0
	dm = I
	goto p
u:
	vi = 0
	i = vi
	j = ev
	k = ew
	h = ex
	l = ey
	n = ez
	o = vi
	p = eA
	goto b
aW:
	cs = vd
	ct = ve
	cu = vf
	cv = vg
	cw = vh
	cx = 0
	goto o
aX:
	cz = 423
	cA = vc
	cB = 0
	goto s
aY:
	ao = u9
	ap = va
	aq = vb
	ar = 0
	goto d
aZ:
	cz = 424
	cA = u8
	cB = 0
	goto s
S:
	av = r
	aw = g7
	ax = 0
	ay = K
	az = z
	aA = D
	goto g
a0:
	ac = aj
	ad = 472
	ae = u5
	af = aB
	ag = u6
	ah = A
	ai = u7
	goto f
T:
	u5 = 0
	u6 = g5
	u7 = g6
	goto a0
q:
	ac = aj
	ad = df
	ae = 0
	af = aB
	ag = aC
	ah = A
	ai = dg
	goto f
U:
	i = aj
	j = g2
	k = g3
	h = g4
	l = aB
	n = aC
	o = A
	p = 0
	goto b
V:
	df = g1
	dg = 0
	goto q
G:
	Js = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[31])))
	c5 = Fn3176(m, Jt)
	a = m.M
	if c5 != 0 {
		goto ez
	}
	b = 1
	c = 486
	goto a
eA:
	r9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r9 {
		goto a1
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = sa
	if sa != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
a1:
	sb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sb {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = sb + 1
eB:
	aj = Fn3179(m, ab)
	a = m.M
	if aj != 0 {
		goto eC
	}
	dw = r7
	dx = gT
	dy = ab
	dz = ab
	dA = 0
	goto A
ey:
	f7 = 0
	e1 = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[10])))
	kT = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[67])))
	zQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[36])))
	zR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[68])))
	e = Fn3181(m, t, zP, kT, kT, s, zQ, zR)
	a = m.M
	if e != 0 {
		goto eD
	}
	qX = 84
	qY = f7
	qZ = t
	q0 = s
eE:
	q1 = 0
	cs = qX
	ct = qY
	cu = qZ
	cv = q0
	cw = q1
	cx = q1
	goto o
H:
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[31])))
	c3 = Fn3176(m, Il)
	a = m.M
	if c3 != 0 {
		goto eF
	}
	b = 1
	c = 470
	goto a
eG:
	gL = 0
	gM = 428
	Hb = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[31])))
	bS = Fn3176(m, Hc)
	a = m.M
	if bS == gL {
		av = r
		aw = gM
		ax = gL
		ay = K
		az = z
		aA = D
		goto g
	}
	Hd = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[69])))
	He = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	q9 = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if q9 == 0 {
		goto eH
	}
	Hf = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, bS, q8)
	a = m.M
	bT = Hf
eI:
	if bT != 0 {
		goto eJ
	}
	i = r
	j = gM
	k = gL
	h = K
	l = z
	n = D
	o = 0
	p = bS
	goto b
W:
	q7 = 0
	ac = gG
	ad = gH
	ae = q7
	af = gI
	ag = gJ
	ah = q7
	ai = gK
	goto f
eK:
	gE = 0
	gF = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[70])))
	GZ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[36])))
	G2 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[71])))
	r = Fn3181(m, D, z, q2, q2, gE, GZ, G2)
	a = m.M
	if r == gE {
		vd = fa
		ve = gE
		vf = X
		vg = z
		vh = D
		goto aW
	}
	if z == X {
		goto eL
	}
	q3 = 0
	G4 = m.G1
	Ha = m.Env.PyDict_SetItemString(m, r, G4+71720, X)
	a = m.M
	if Ha < q3 {
		av = r
		aw = fa
		ax = q3
		ay = X
		az = z
		aA = D
		goto g
	}
eL:
	q4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < q4 {
		goto a2
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = q5
	if q5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	q6 = 0
	K = m.Env.PyList_New(m, q6)
	a = m.M
	if K != 0 {
		goto eG
	}
	gG = r
	gH = 426
	gI = z
	gJ = D
	gK = q6
	goto W
eD:
	e2 = 99
	zS = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[24])))
	cO = Fn3176(m, zT)
	a = m.M
	if cO == 0 {
		vq = e2
		vr = f7
		goto aU
	}
	dN = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[72])))
	zV = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[36])))
	zW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[7])))
	zX = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[73])))
	cf = Fn3175(m, dN+641008, zU, zV, zW, zX)
	a = m.M
	if cf == 0 {
		av = e
		aw = e2
		ax = f7
		ay = t
		az = s
		aA = cO
		goto g
	}
	zY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	zZ = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(cf)+64)) = f8
	kU = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < kU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = kU + 1
eM:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kV
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cf
	cg = Fn3178(m, cO, d+52, -2147483647, kV)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < kW {
		goto a3
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kX
	if kX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
a3:
	kY = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kY {
		goto a4
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kZ
	if kZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a4:
	if cg == 0 {
		ak = e
		al = e2
		am = t
		an = s
		goto e
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z1 = m.G9
	z2 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[74])))
	if z0 != z1 {
		goto eN
	}
	z3 = m.Env.PyDict_SetItem(m, e, k0, cg)
	a = m.M
	k1 = z3
eO:
	k2 = 0
	if k1 < k2 {
		L = e
		N = e2
		O = t
		P = s
		Q = k2
		R = cg
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < k3 {
		goto a5
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = k4
	if k4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a5:
	f9 = 0
	e3 = 122
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[24])))
	cP = Fn3176(m, z6)
	a = m.M
	if cP == f9 {
		hd = e
		he = e3
		hf = t
		hg = s
		hh = f9
		goto Q
	}
	dO = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[75])))
	z8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[36])))
	z9 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[7])))
	Aa = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[76])))
	cQ = Fn3175(m, dO+641024, z7, z8, z9, Aa)
	a = m.M
	if cQ != 0 {
		goto eP
	}
	fl = e
	fm = e3
	fn = t
	fo = s
	fp = f9
	fq = cP
	goto O
eN:
	z4 = m.Env.PyObject_SetItem(m, e, k0, cg)
	a = m.M
	k1 = z4
	goto eO
eP:
	Ab = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cQ
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = k5
	ch = Fn3178(m, cP, d+52, -2147483647, k5)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k6 {
		goto a6
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k7
	if k7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
a6:
	k8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < k8 {
		goto a7
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = k9
	if k9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a7:
	if ch == 0 {
		ak = e
		al = e3
		am = t
		an = s
		goto e
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ad = m.G9
	Ae = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[77])))
	if Ac != Ad {
		goto eQ
	}
	Af = m.Env.PyDict_SetItem(m, e, la, ch)
	a = m.M
	lb = Af
eR:
	lc = 0
	if lb < lc {
		L = e
		N = e3
		O = t
		P = s
		Q = lc
		R = ch
		goto c
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ld {
		goto a8
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = le
	if le != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
a8:
	lf = 141
	dP = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[78])))
	Ai = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[36])))
	Aj = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[7])))
	Ak = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[79])))
	a4 = Fn3175(m, dP+641040, Ah, Ai, Aj, Ak)
	a = m.M
	if a4 == 0 {
		ak = e
		al = lf
		am = t
		an = s
		goto e
	}
	Al = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	Am = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = ga
	lg = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < lg {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = lg + 1
eS:
	An = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ao = m.G9
	Ap = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[80])))
	if An != Ao {
		goto eT
	}
	Aq = m.Env.PyDict_SetItem(m, e, lh, a4)
	a = m.M
	li = Aq
eU:
	lj = 0
	if li < lj {
		L = e
		N = lf
		O = t
		P = s
		Q = lj
		R = a4
		goto c
	}
	lk = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lk {
		goto a9
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ll
	if ll != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a9:
	gb = 0
	e4 = 158
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[24])))
	cR = Fn3176(m, At)
	a = m.M
	if cR == gb {
		hd = e
		he = e4
		hf = t
		hg = s
		hh = gb
		goto Q
	}
	dQ = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[81])))
	Av = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[36])))
	Aw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	Ax = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[82])))
	ci = Fn3175(m, dQ+641056, Au, Av, Aw, Ax)
	a = m.M
	if ci == 0 {
		av = e
		aw = e4
		ax = cR
		ay = t
		az = s
		aA = gb
		goto g
	}
	Ay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	Az = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = gc
	lm = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < lm {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = lm + 1
eV:
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ln
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ci
	cj = Fn3178(m, cR, d+52, -2147483647, ln)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lo {
		goto ba
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lp
	if lp != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ba:
	lq = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lq {
		goto bb
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lr
	if lr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bb:
	if cj == 0 {
		ak = e
		al = e4
		am = t
		an = s
		goto e
	}
	AA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AB = m.G9
	AC = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[31])))
	if AA != AB {
		goto eW
	}
	AD = m.Env.PyDict_SetItem(m, e, ls, cj)
	a = m.M
	lt = AD
eX:
	lu = 0
	if lt < lu {
		L = e
		N = e4
		O = t
		P = s
		Q = lu
		R = cj
		goto c
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lv {
		goto bc
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lw
	if lw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bc:
	lx = 177
	dR = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[83])))
	AG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36])))
	AH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	AI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[84])))
	bw = Fn3175(m, dR+641072, AF, AG, AH, AI)
	a = m.M
	if bw == 0 {
		ak = e
		al = lx
		am = t
		an = s
		goto e
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	AK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AL = m.G9
	AM = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[85])))
	if AK != AL {
		goto eY
	}
	AN = m.Env.PyDict_SetItem(m, e, ly, bw)
	a = m.M
	lz = AN
eZ:
	lA = 0
	if lz < lA {
		L = e
		N = lx
		O = t
		P = s
		Q = lA
		R = bw
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lB {
		goto bd
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lC
	if lC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bd:
	lD = 184
	dS = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[86])))
	AQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[36])))
	AR = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[7])))
	AS = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[87])))
	bx = Fn3175(m, dS+641088, AP, AQ, AR, AS)
	a = m.M
	if bx == 0 {
		ak = e
		al = lD
		am = t
		an = s
		goto e
	}
	AT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	AV = m.G9
	AW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[88])))
	if AU != AV {
		goto e0
	}
	AX = m.Env.PyDict_SetItem(m, e, lE, bx)
	a = m.M
	lF = AX
e1:
	lG = 0
	if lF < lG {
		L = e
		N = lD
		O = t
		P = s
		Q = lG
		R = bx
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lH {
		goto be
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lI
	if lI != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	gd = 0
	e5 = 198
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[24])))
	cS = Fn3176(m, A0)
	a = m.M
	if cS == gd {
		vq = e5
		vr = gd
		goto aU
	}
	dT = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[89])))
	A2 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[36])))
	A3 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[7])))
	A4 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[90])))
	cT = Fn3175(m, dT+641104, A1, A2, A3, A4)
	a = m.M
	if cT == 0 {
		av = e
		aw = e5
		ax = gd
		ay = t
		az = s
		aA = cS
		goto g
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = cT
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = lJ
	ck = Fn3178(m, cS, d+52, -2147483647, lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lK {
		goto bf
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lL
	if lL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bf:
	lM = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lM {
		goto bg
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lN
	if lN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bg:
	if ck == 0 {
		ak = e
		al = e5
		am = t
		an = s
		goto e
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A7 = m.G9
	A8 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[91])))
	if A6 != A7 {
		goto e2
	}
	A9 = m.Env.PyDict_SetItem(m, e, lO, ck)
	a = m.M
	lP = A9
e3:
	lQ = 0
	if lP < lQ {
		L = e
		N = e5
		O = t
		P = s
		Q = lQ
		R = ck
		goto c
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lR {
		goto bh
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lS
	if lS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bh:
	lT = 203
	dU = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[92])))
	Bc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[36])))
	Bd = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[7])))
	Be = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[93])))
	by = Fn3175(m, dU+641120, Bb, Bc, Bd, Be)
	a = m.M
	if by == 0 {
		ak = e
		al = lT
		am = t
		an = s
		goto e
	}
	Bf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	Bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Bh = m.G9
	Bi = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[94])))
	if Bg != Bh {
		goto e4
	}
	Bj = m.Env.PyDict_SetItem(m, e, lU, by)
	a = m.M
	lV = Bj
e5:
	lW = 0
	if lV < lW {
		L = e
		N = lT
		O = t
		P = s
		Q = lW
		R = by
		goto c
	}
	lX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lX {
		goto bi
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = lY
	if lY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bi:
	lZ = 206
	dV = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[95])))
	Bm = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[36])))
	Bn = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	Bo = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[96])))
	bz = Fn3175(m, dV+641136, Bl, Bm, Bn, Bo)
	a = m.M
	if bz == 0 {
		ak = e
		al = lZ
		am = t
		an = s
		goto e
	}
	Bp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	Bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Br = m.G9
	Bs = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[97])))
	if Bq != Br {
		goto e6
	}
	Bt = m.Env.PyDict_SetItem(m, e, l1, bz)
	a = m.M
	l2 = Bt
e7:
	l3 = 0
	if l2 < l3 {
		L = e
		N = lZ
		O = t
		P = s
		Q = l3
		R = bz
		goto c
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < l4 {
		goto bj
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l5
	if l5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bj:
	l6 = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[67])))
	Bw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[10])))
	cl = Fn3182(m, t, Bv, Bw, e, s, 1)
	a = m.M
	if cl != 0 {
		goto e8
	}
	vs = e
	vt = 84
	vu = t
	vv = s
	vw = 0
	goto aP
eQ:
	Ag = m.Env.PyObject_SetItem(m, e, la, ch)
	a = m.M
	lb = Ag
	goto eR
eT:
	Ar = m.Env.PyObject_SetItem(m, e, lh, a4)
	a = m.M
	li = Ar
	goto eU
eW:
	AE = m.Env.PyObject_SetItem(m, e, ls, cj)
	a = m.M
	lt = AE
	goto eX
eY:
	AO = m.Env.PyObject_SetItem(m, e, ly, bw)
	a = m.M
	lz = AO
	goto eZ
e0:
	AY = m.Env.PyObject_SetItem(m, e, lE, bx)
	a = m.M
	lF = AY
	goto e1
e2:
	Ba = m.Env.PyObject_SetItem(m, e, lO, ck)
	a = m.M
	lP = Ba
	goto e3
e4:
	Bk = m.Env.PyObject_SetItem(m, e, lU, by)
	a = m.M
	lV = Bk
	goto e5
e6:
	Bu = m.Env.PyObject_SetItem(m, e, l1, bz)
	a = m.M
	l2 = Bu
	goto e7
e8:
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	l7 = 0
	l8 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[7])))
	Bz = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[67])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, cl)
	a = m.M
	if !(l7 <= BA) {
		L = e
		N = 84
		O = t
		P = s
		Q = l7
		R = cl
		goto c
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < l9 {
		goto bk
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ma
	if ma != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bk:
	mb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mb {
		goto bl
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mc
	if mc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	md = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < md {
		goto bm
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = me
	if me != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bm:
	mf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mf {
		goto bn
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mg
	if mg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bn:
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[67])))
	cU = Fn3176(m, BC)
	a = m.M
	if cU == 0 {
		b = 1
		c = 210
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cU
	U = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if U == 0 {
		fb = 210
		fc = 0
		fd = cU
		goto P
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mh {
		goto bo
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mi
	if mi != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bo:
	mj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mj {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = mj + 1
e9:
	e6 = 210
	w = Fn3179(m, U)
	a = m.M
	if w == 0 {
		ge = 0
		cs = e6
		ct = ge
		cu = U
		cv = U
		cw = ge
		cx = ge
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mk {
		goto bp
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ml
	if ml != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bp:
	gf = 0
	B = Fn3180(m, gf, w)
	a = m.M
	if B == gf {
		hp = w
		hq = e6
		hr = U
		hs = gf
		goto L
	}
	gg = 0
	gh = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[98])))
	BD = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[36])))
	BE = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[99])))
	f = Fn3181(m, B, w, mm, mm, gg, BD, BE)
	a = m.M
	if f == gg {
		hd = w
		he = e6
		hf = U
		hg = B
		hh = gg
		goto Q
	}
	if w == U {
		goto fa
	}
	mn = 0
	BF = m.G1
	BG = m.Env.PyDict_SetItemString(m, f, BF+71720, U)
	a = m.M
	if BG < mn {
		L = w
		N = e6
		O = U
		P = B
		Q = mn
		R = f
		goto c
	}
fa:
	mo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mo {
		goto bq
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mp
	if mp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bq:
	dW = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[100])))
	BI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[36])))
	BJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[7])))
	BK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[101])))
	bA = Fn3175(m, dW+641152, BH, BI, BJ, BK)
	a = m.M
	if bA == 0 {
		aD = w
		aE = 213
		aF = B
		aG = f
		goto h
	}
	BL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	BM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BN = m.G9
	BO = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[53])))
	if BM != BN {
		goto fb
	}
	BP = m.Env.PyDict_SetItem(m, f, mq, bA)
	a = m.M
	mr = BP
fc:
	ms = 0
	if ms <= mr {
		goto fd
	}
	aR = w
	aS = 213
	aT = bA
	aU = B
	aV = ms
	aW = f
	goto k
fb:
	BQ = m.Env.PyObject_SetItem(m, f, mq, bA)
	a = m.M
	mr = BQ
	goto fc
fd:
	mt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mt {
		goto br
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mu
	if mu != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
br:
	dX = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[102])))
	BS = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[36])))
	BT = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[7])))
	BU = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[103])))
	bB = Fn3175(m, dX+641168, BR, BS, BT, BU)
	a = m.M
	if bB == 0 {
		aD = w
		aE = 219
		aF = B
		aG = f
		goto h
	}
	BV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	BW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	BX = m.G9
	BY = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[104])))
	if BW != BX {
		goto fe
	}
	BZ = m.Env.PyDict_SetItem(m, f, mv, bB)
	a = m.M
	mw = BZ
ff:
	mx = 0
	if mx <= mw {
		goto fg
	}
	aR = w
	aS = 219
	aT = bB
	aU = B
	aV = mx
	aW = f
	goto k
fe:
	B0 = m.Env.PyObject_SetItem(m, f, mv, bB)
	a = m.M
	mw = B0
	goto ff
fg:
	my = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < my {
		goto bs
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = mz
	if mz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bs:
	dY = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[105])))
	B2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[36])))
	B3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[7])))
	B4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[106])))
	a5 = Fn3175(m, dY+641184, B1, B2, B3, B4)
	a = m.M
	if a5 == 0 {
		aD = w
		aE = 238
		aF = B
		aG = f
		goto h
	}
	B5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	B6 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(a5)+64)) = gi
	mA = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < mA {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = mA + 1
fh:
	B7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B8 = m.G9
	B9 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[74])))
	if B7 != B8 {
		goto fi
	}
	Ca = m.Env.PyDict_SetItem(m, f, mB, a5)
	a = m.M
	mC = Ca
fj:
	mD = 0
	if mD <= mC {
		goto fk
	}
	aR = w
	aS = 238
	aT = a5
	aU = B
	aV = mD
	aW = f
	goto k
fi:
	Cb = m.Env.PyObject_SetItem(m, f, mB, a5)
	a = m.M
	mC = Cb
	goto fj
fk:
	mE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mE {
		goto bt
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mF
	if mF != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bt:
	dZ = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[107])))
	Cd = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[36])))
	Ce = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[7])))
	Cf = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[108])))
	bC = Fn3175(m, dZ+641200, Cc, Cd, Ce, Cf)
	a = m.M
	if bC == 0 {
		aD = w
		aE = 251
		aF = B
		aG = f
		goto h
	}
	Cg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ci = m.G9
	Cj = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[77])))
	if Ch != Ci {
		goto fl
	}
	Ck = m.Env.PyDict_SetItem(m, f, mG, bC)
	a = m.M
	mH = Ck
fm:
	mI = 0
	if mI <= mH {
		goto fn
	}
	aR = w
	aS = 251
	aT = bC
	aU = B
	aV = mI
	aW = f
	goto k
fl:
	Cl = m.Env.PyObject_SetItem(m, f, mG, bC)
	a = m.M
	mH = Cl
	goto fm
fn:
	mJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mJ {
		goto bu
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = mK
	if mK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bu:
	d0 = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[109])))
	Cn = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[36])))
	Co = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[7])))
	Cp = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[110])))
	a6 = Fn3175(m, d0+641216, Cm, Cn, Co, Cp)
	a = m.M
	if a6 == 0 {
		aD = w
		aE = 258
		aF = B
		aG = f
		goto h
	}
	Cq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	Cr = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(a6)+64)) = gj
	mL = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = mL + 1
fo:
	Cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ct = m.G9
	Cu = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[80])))
	if Cs != Ct {
		goto fp
	}
	Cv = m.Env.PyDict_SetItem(m, f, mM, a6)
	a = m.M
	mN = Cv
fq:
	mO = 0
	if mO <= mN {
		goto fr
	}
	aR = w
	aS = 258
	aT = a6
	aU = B
	aV = mO
	aW = f
	goto k
fp:
	Cw = m.Env.PyObject_SetItem(m, f, mM, a6)
	a = m.M
	mN = Cw
	goto fq
fr:
	mP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < mP {
		goto bv
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mQ
	if mQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	d1 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[111])))
	Cy = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[36])))
	Cz = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[7])))
	CA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[112])))
	bD = Fn3175(m, d1+641232, Cx, Cy, Cz, CA)
	a = m.M
	if bD == 0 {
		aD = w
		aE = 272
		aF = B
		aG = f
		goto h
	}
	CB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	CC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CD = m.G9
	CE = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[85])))
	if CC != CD {
		goto fs
	}
	CF = m.Env.PyDict_SetItem(m, f, mR, bD)
	a = m.M
	mS = CF
ft:
	mT = 0
	if mT <= mS {
		goto fu
	}
	aR = w
	aS = 272
	aT = bD
	aU = B
	aV = mT
	aW = f
	goto k
fs:
	CG = m.Env.PyObject_SetItem(m, f, mR, bD)
	a = m.M
	mS = CG
	goto ft
fu:
	mU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mU {
		goto bw
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mV
	if mV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bw:
	d2 = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[113])))
	CI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[36])))
	CJ = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7])))
	CK = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[114])))
	bE = Fn3175(m, d2+641248, CH, CI, CJ, CK)
	a = m.M
	if bE == 0 {
		aD = w
		aE = 276
		aF = B
		aG = f
		goto h
	}
	CL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	CN = m.G9
	CO = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[91])))
	if CM != CN {
		goto fv
	}
	CP = m.Env.PyDict_SetItem(m, f, mW, bE)
	a = m.M
	mX = CP
fw:
	mY = 0
	if mY <= mX {
		goto fx
	}
	aR = w
	aS = 276
	aT = bE
	aU = B
	aV = mY
	aW = f
	goto k
fv:
	CQ = m.Env.PyObject_SetItem(m, f, mW, bE)
	a = m.M
	mX = CQ
	goto fw
fx:
	mZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mZ {
		goto bx
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = m0
	if m0 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bx:
	gk = 0
	CR = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[98])))
	cm = Fn3182(m, B, CS, w, f, gk, gk)
	a = m.M
	if cm == 0 {
		g8 = w
		g9 = 210
		ha = gk
		hb = B
		hc = f
		goto R
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	m1 = 0
	m2 = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[7])))
	CV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[98])))
	CW = m.Env.PyDict_SetItem(m, CU, CV, cm)
	a = m.M
	if !(m1 <= CW) {
		aR = w
		aS = 210
		aT = cm
		aU = B
		aV = m1
		aW = f
		goto k
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m3 {
		goto by
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = m4
	if m4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
by:
	m5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m5 {
		goto bz
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m6
	if m6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bz:
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto bA
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m8
	if m8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	m9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < m9 {
		goto bB
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = na
	if na != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bB:
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[98])))
	cV = Fn3176(m, CY)
	a = m.M
	if cV == 0 {
		b = 1
		c = 281
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cV
	nb = 281
	nc = 0
	V = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if V == 0 {
		nd = 0
		gG = cV
		gH = nb
		gI = nd
		gJ = nc
		gK = nd
		goto W
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ne {
		goto bC
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = nf
	if nf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bC:
	ng = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ng {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ng + 1
fy:
	x = Fn3179(m, V)
	a = m.M
	if x == 0 {
		gG = V
		gH = nb
		gI = V
		gJ = nc
		gK = 0
		goto W
	}
	nh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nh {
		goto bD
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ni
	if ni != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	nj = 0
	C = Fn3180(m, nj, x)
	a = m.M
	if C == 0 {
		vB = 281
		vC = V
		vD = nj
		vE = x
		goto ek
	}
	nk = 0
	gl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[115])))
	CZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[36])))
	C0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[116])))
	q = Fn3181(m, C, x, nl, nl, nk, CZ, C0)
	a = m.M
	if q == 0 {
		g8 = C
		g9 = 281
		ha = nk
		hb = V
		hc = x
		goto R
	}
	if x == V {
		goto fz
	}
	nm = 0
	C1 = m.G1
	C2 = m.Env.PyDict_SetItemString(m, q, C1+71720, V)
	a = m.M
	if !(nm <= C2) {
		aR = C
		aS = 281
		aT = q
		aU = V
		aV = nm
		aW = x
		goto k
	}
fz:
	nn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nn {
		goto bE
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = no
	if no != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bE:
	gm = 0
	G = m.Env.PyList_New(m, gm)
	a = m.M
	if G == 0 {
		dh = C
		di = 281
		dj = q
		dk = gm
		dl = 0
		dm = x
		goto p
	}
	np = 284
	d3 = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[117])))
	C4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[36])))
	C5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[7])))
	C6 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[118])))
	a7 = Fn3175(m, d3+641264, C3, C4, C5, C6)
	a = m.M
	if a7 == 0 {
		L = C
		N = np
		O = q
		P = G
		Q = gm
		R = x
		goto c
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	C8 = m.Env.PyList_Append(m, G, a7)
	a = m.M
	C9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Da = m.G9
	Db = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[53])))
	if C9 != Da {
		goto fA
	}
	Dc = m.Env.PyDict_SetItem(m, q, nq, a7)
	a = m.M
	nr = Dc
fB:
	ns = 0
	if ns <= nr {
		goto fC
	}
	i = C
	j = np
	k = ns
	h = q
	l = G
	n = a7
	o = 0
	p = x
	goto b
fA:
	Dd = m.Env.PyObject_SetItem(m, q, nq, a7)
	a = m.M
	nr = Dd
	goto fB
fC:
	nt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nt {
		goto bF
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nu
	if nu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bF:
	nv = 289
	d4 = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[119])))
	Df = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[36])))
	Dg = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[7])))
	Dh = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[120])))
	aI = Fn3175(m, d4+641280, De, Df, Dg, Dh)
	a = m.M
	if aI == 0 {
		fk = nv
		goto E
	}
	Di = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	Dj = m.Env.PyList_Append(m, G, aI)
	a = m.M
	Dk = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aI)+64)) = gn
	nw = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < nw {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = nw + 1
fD:
	Dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Dm = m.G9
	Dn = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[74])))
	if Dl != Dm {
		goto fE
	}
	Do = m.Env.PyDict_SetItem(m, q, nx, aI)
	a = m.M
	ny = Do
fF:
	nz = 0
	if nz <= ny {
		goto fG
	}
	i = C
	j = nv
	k = nz
	h = q
	l = G
	n = aI
	o = 0
	p = x
	goto b
fE:
	Dp = m.Env.PyObject_SetItem(m, q, nx, aI)
	a = m.M
	ny = Dp
	goto fF
fG:
	nA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < nA {
		goto bG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = nB
	if nB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bG:
	nC = 297
	d5 = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121])))
	Dr = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[36])))
	Ds = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[7])))
	Dt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[122])))
	a8 = Fn3175(m, d5+641296, Dq, Dr, Ds, Dt)
	a = m.M
	if a8 == 0 {
		fk = nC
		goto E
	}
	Du = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	Dv = m.Env.PyList_Append(m, G, a8)
	a = m.M
	Dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Dx = m.G9
	Dy = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[77])))
	if Dw != Dx {
		goto fH
	}
	Dz = m.Env.PyDict_SetItem(m, q, nD, a8)
	a = m.M
	nE = Dz
fI:
	nF = 0
	if nF <= nE {
		goto fJ
	}
	i = C
	j = nC
	k = nF
	h = q
	l = G
	n = a8
	o = 0
	p = x
	goto b
fH:
	DA = m.Env.PyObject_SetItem(m, q, nD, a8)
	a = m.M
	nE = DA
	goto fI
fJ:
	nG = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nG {
		goto bH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nH
	if nH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bH:
	nI = 0
	gp = 303
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[32])))
	bF = Fn3176(m, DC)
	a = m.M
	if bF == 0 {
		nJ = 0
		i = C
		j = gp
		k = nI
		h = q
		l = G
		n = nJ
		o = nJ
		p = x
		goto b
	}
	DD = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[123])))
	DE = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(DE)+72))
	if nL == 0 {
		goto fK
	}
	DF = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, bF, nK)
	a = m.M
	cn = DF
fL:
	if cn != 0 {
		goto fM
	}
	i = C
	j = gp
	k = nI
	h = q
	l = G
	n = bF
	o = 0
	p = x
	goto b
fK:
	DG = m.Env.PyObject_GetAttr(m, bF, nK)
	a = m.M
	cn = DG
	goto fL
fM:
	nM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nM {
		goto bI
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nN
	if nN != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	nO = 0
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[124])))
	nP = Fn3183(m, cn, DI)
	a = m.M
	if !(nO <= nP) {
		i = C
		j = gp
		k = 0
		h = q
		l = G
		n = nO
		o = cn
		p = x
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nQ {
		goto bJ
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nR
	if nR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bJ:
	if nP == 0 {
		goto fN
	}
	nS = 304
	d6 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[125])))
	DK = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[36])))
	DL = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	DM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[126])))
	a9 = Fn3175(m, d6+641312, DJ, DK, DL, DM)
	a = m.M
	if a9 == 0 {
		fk = nS
		goto E
	}
	DN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	DO = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(a9)+64)) = gq
	nT = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nT {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = nT + 1
fO:
	DP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	DQ = m.G9
	DR = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[127])))
	if DP != DQ {
		goto fP
	}
	DS = m.Env.PyDict_SetItem(m, q, nU, a9)
	a = m.M
	nV = DS
fQ:
	nW = 0
	if nW <= nV {
		goto fR
	}
	i = C
	j = nS
	k = 0
	h = q
	l = G
	n = nW
	o = a9
	p = x
	goto b
v:
	n9 = 310
	d7 = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[128])))
	D6 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[36])))
	D7 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
	D8 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[129])))
	ba = Fn3175(m, d7+641328, D5, D6, D7, D8)
	a = m.M
	if ba == 0 {
		fk = n9
		goto E
	}
	D9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	Ea = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(ba)+64)) = gt
	oa = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < oa {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = oa + 1
fS:
	Eb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ec = m.G9
	Ed = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[31])))
	if Eb != Ec {
		goto fT
	}
	Ee = m.Env.PyDict_SetItem(m, q, ob, ba)
	a = m.M
	oc = Ee
fU:
	od = 0
	if od <= oc {
		goto fV
	}
	i = C
	j = n9
	k = od
	h = q
	l = G
	n = ba
	o = 0
	p = x
	goto b
bK:
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
	goto v
fN:
	gr = 0
	gs = 308
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[31])))
	bG = Fn3176(m, DV)
	a = m.M
	if bG == gr {
		L = C
		N = gs
		O = q
		P = G
		Q = gr
		R = x
		goto c
	}
	DW = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[31])))
	DX = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(DX)+72))
	if n0 == 0 {
		goto fW
	}
	DY = m.T0[n0].(func(*base.Module, int32, int32) int32)(m, bG, nZ)
	a = m.M
	bH = DY
fX:
	if bH != 0 {
		goto fY
	}
	i = C
	j = gs
	k = 0
	h = q
	l = G
	n = gr
	o = bG
	p = x
	goto b
fP:
	DT = m.Env.PyObject_SetItem(m, q, nU, a9)
	a = m.M
	nV = DT
	goto fQ
fR:
	nX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nX {
		goto v
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nY
	if nY == 0 {
		n8 = a9
		goto bK
	}
	goto v
fW:
	DZ = m.Env.PyObject_GetAttr(m, bG, nZ)
	a = m.M
	bH = DZ
	goto fX
fY:
	n1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < n1 {
		goto bL
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = n2
	if n2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bL:
	D0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D1 = m.G9
	D2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[127])))
	if D0 != D1 {
		goto fZ
	}
	D3 = m.Env.PyDict_SetItem(m, q, n3, bH)
	a = m.M
	n4 = D3
f0:
	n5 = 0
	if n5 <= n4 {
		goto f1
	}
	i = C
	j = gs
	k = n5
	h = q
	l = G
	n = bH
	o = 0
	p = x
	goto b
fZ:
	D4 = m.Env.PyObject_SetItem(m, q, n3, bH)
	a = m.M
	n4 = D4
	goto f0
f1:
	n6 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < n6 {
		goto v
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = n7
	if n7 != 0 {
		goto v
	}
	n8 = bH
	goto bK
fT:
	Ef = m.Env.PyObject_SetItem(m, q, ob, ba)
	a = m.M
	oc = Ef
	goto fU
fV:
	oe = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < oe {
		goto bM
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = of
	if of != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bM:
	gu = 0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[115])))
	bI = Fn3182(m, C, Eh, x, q, gu, gu)
	a = m.M
	if bI == 0 {
		L = C
		N = 281
		O = q
		P = G
		Q = gu
		R = x
		goto c
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	Fn3184(m, G, bI)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < og {
		goto bN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oh
	if oh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bN:
	oi = 0
	oj = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[7])))
	Ek = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[115])))
	El = m.Env.PyDict_SetItem(m, Ej, Ek, bI)
	a = m.M
	if !(oi <= El) {
		ok = 0
		i = C
		j = 281
		k = oi
		h = q
		l = ok
		n = bI
		o = ok
		p = x
		goto b
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ol {
		goto bO
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = om
	if om != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bO:
	on = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < on {
		goto bP
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oo
	if oo != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bP:
	op = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < op {
		goto bQ
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = oq
	if oq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bQ:
	or = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < or {
		goto bR
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = os
	if os != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bR:
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[98])))
	cW = Fn3176(m, En)
	a = m.M
	if cW == 0 {
		b = 1
		c = 330
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cW
	W = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if W == 0 {
		dn = 330
		do = 0
		dp = cW
		goto t
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ot {
		goto bS
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ou
	if ou != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bS:
	ov = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ov {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ov + 1
f2:
	E = Fn3179(m, W)
	a = m.M
	if E == 0 {
		aD = W
		aE = 330
		aF = 0
		aG = W
		goto h
	}
	ow = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ow {
		goto bT
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ox
	if ox != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bT:
	oy = 0
	I = Fn3180(m, oy, E)
	a = m.M
	if I == 0 {
		hp = W
		hq = 330
		hr = E
		hs = oy
		goto L
	}
	oz = 0
	gv = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[130])))
	Eo = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[36])))
	Ep = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[131])))
	g = Fn3181(m, I, E, oA, oA, oz, Eo, Ep)
	a = m.M
	if g == 0 {
		gw = 0
		i = W
		j = 330
		k = oz
		h = E
		l = gw
		n = gw
		o = gw
		p = I
		goto b
	}
	if E == W {
		goto f3
	}
	oB = 0
	Eq = m.G1
	Er = m.Env.PyDict_SetItemString(m, g, Eq+71720, W)
	a = m.M
	if Er < oB {
		vk = W
		vl = oB
		goto aV
	}
f3:
	oC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oC {
		goto bU
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oD
	if oD != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bU:
	oE = 0
	J = m.Env.PyList_New(m, oE)
	a = m.M
	if J != 0 {
		goto f4
	}
	pJ = 330
	pK = oE
	pL = E
	pM = g
	pN = I
f5:
	gD = 0
	i = gD
	j = pJ
	k = pK
	h = pL
	l = gD
	n = pM
	o = gD
	p = pN
	goto b
I:
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[31])))
	cZ = Fn3176(m, GC)
	a = m.M
	if cZ != 0 {
		goto f6
	}
	b = 1
	c = 421
	goto a
f7:
	if H == aa {
		goto f8
	}
	pO = 0
	FW = m.G1
	FX = m.Env.PyDict_SetItemString(m, y, FW+71720, aa)
	a = m.M
	if FX < pO {
		ev = e8
		ew = pO
		ex = T
		ey = y
		ez = H
		eA = aa
		goto u
	}
f8:
	pP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pP {
		goto bV
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pQ
	if pQ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bV:
	pR = 0
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[31])))
	bK = Fn3176(m, FZ)
	a = m.M
	if bK != 0 {
		goto f9
	}
	cs = 416
	ct = pR
	cu = T
	cv = y
	cw = H
	cx = 0
	goto o
f4:
	Es = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Et = m.G9
	Eu = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[132])))
	if Es != Et {
		goto ga
	}
	Ev = m.G5
	Ew = m.Env.PyDict_SetItem(m, g, oF, Ev)
	a = m.M
	oG = Ew
gb:
	oH = 0
	if oH <= oG {
		goto gc
	}
	dh = J
	di = 332
	dj = E
	dk = g
	dl = oH
	dm = I
	goto p
ga:
	Ex = m.G5
	Ey = m.Env.PyObject_SetItem(m, g, oF, Ex)
	a = m.M
	oG = Ey
	goto gb
gc:
	Ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EA = m.G9
	EB = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[133])))
	if Ez != EA {
		goto gd
	}
	EC = m.G5
	ED = m.Env.PyDict_SetItem(m, g, oI, EC)
	a = m.M
	oJ = ED
ge:
	oK = 0
	if oK <= oJ {
		goto gf
	}
	dh = J
	di = 333
	dj = E
	dk = g
	dl = oK
	dm = I
	goto p
gd:
	EE = m.G5
	EF = m.Env.PyObject_SetItem(m, g, oI, EE)
	a = m.M
	oJ = EF
	goto ge
gf:
	EG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EH = m.G9
	EI = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[134])))
	if EG != EH {
		goto gg
	}
	EJ = m.G5
	EK = m.Env.PyDict_SetItem(m, g, oL, EJ)
	a = m.M
	oM = EK
gh:
	gx = 0
	if gx <= oM {
		goto gi
	}
	dh = J
	di = 334
	dj = E
	dk = g
	dl = gx
	dm = I
	goto p
gg:
	EL = m.G5
	EM = m.Env.PyObject_SetItem(m, g, oL, EL)
	a = m.M
	oM = EM
	goto gh
gi:
	oN = 336
	d8 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[135])))
	EO = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[36])))
	EP = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[7])))
	EQ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[136])))
	bb = Fn3175(m, d8+641344, EN, EO, EP, EQ)
	a = m.M
	if bb == 0 {
		dh = J
		di = oN
		dj = E
		dk = g
		dl = gx
		dm = I
		goto p
	}
	ER = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	ES = m.Env.PyList_Append(m, J, bb)
	a = m.M
	ET = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EU = m.G9
	EV = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[53])))
	if ET != EU {
		goto gj
	}
	EW = m.Env.PyDict_SetItem(m, g, oO, bb)
	a = m.M
	oP = EW
gk:
	oQ = 0
	if oQ <= oP {
		goto gl
	}
	i = J
	j = oN
	k = oQ
	h = E
	l = bb
	n = g
	o = 0
	p = I
	goto b
gj:
	EX = m.Env.PyObject_SetItem(m, g, oO, bb)
	a = m.M
	oP = EX
	goto gk
gl:
	oR = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oR {
		goto bW
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oS
	if oS != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bW:
	oT = 340
	d9 = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[137])))
	EZ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[36])))
	E0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[7])))
	E1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[138])))
	aJ = Fn3175(m, d9+641360, EY, EZ, E0, E1)
	a = m.M
	if aJ == 0 {
		fj = oT
		goto F
	}
	E2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	E3 = m.Env.PyList_Append(m, J, aJ)
	a = m.M
	E4 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = gy
	oU = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < oU {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = oU + 1
gm:
	E5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E6 = m.G9
	E7 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[74])))
	if E5 != E6 {
		goto gn
	}
	E8 = m.Env.PyDict_SetItem(m, g, oV, aJ)
	a = m.M
	oW = E8
gp:
	oX = 0
	if oX <= oW {
		goto gq
	}
	i = J
	j = oT
	k = oX
	h = E
	l = aJ
	n = g
	o = 0
	p = I
	goto b
gn:
	E9 = m.Env.PyObject_SetItem(m, g, oV, aJ)
	a = m.M
	oW = E9
	goto gp
gq:
	oY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oY {
		goto bX
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oZ
	if oZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bX:
	o0 = 351
	ea = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[139])))
	Fb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[36])))
	Fc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[7])))
	Fd = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[140])))
	bc = Fn3175(m, ea+641376, Fa, Fb, Fc, Fd)
	a = m.M
	if bc == 0 {
		fj = o0
		goto F
	}
	Fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Ff = m.Env.PyList_Append(m, J, bc)
	a = m.M
	Fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fh = m.G9
	Fi = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[77])))
	if Fg != Fh {
		goto gr
	}
	Fj = m.Env.PyDict_SetItem(m, g, o1, bc)
	a = m.M
	o2 = Fj
gs:
	o3 = 0
	if o3 <= o2 {
		goto gt
	}
	i = J
	j = o0
	k = o3
	h = E
	l = bc
	n = g
	o = 0
	p = I
	goto b
gr:
	Fk = m.Env.PyObject_SetItem(m, g, o1, bc)
	a = m.M
	o2 = Fk
	goto gs
gt:
	o4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < o4 {
		goto bY
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = o5
	if o5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bY:
	o6 = 361
	eb = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[141])))
	Fm = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[36])))
	Fn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[7])))
	Fo = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[142])))
	aK = Fn3175(m, eb+641392, Fl, Fm, Fn, Fo)
	a = m.M
	if aK == 0 {
		fj = o6
		goto F
	}
	Fp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Fq = m.Env.PyList_Append(m, J, aK)
	a = m.M
	Fr = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aK)+64)) = gz
	o7 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < o7 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = o7 + 1
gu:
	Fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ft = m.G9
	Fu = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[80])))
	if Fs != Ft {
		goto gv
	}
	Fv = m.Env.PyDict_SetItem(m, g, o8, aK)
	a = m.M
	o9 = Fv
gw:
	pa = 0
	if pa <= o9 {
		goto gx
	}
	i = J
	j = o6
	k = pa
	h = E
	l = aK
	n = g
	o = 0
	p = I
	goto b
gv:
	Fw = m.Env.PyObject_SetItem(m, g, o8, aK)
	a = m.M
	o9 = Fw
	goto gw
gx:
	pb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pb {
		goto bZ
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pc
	if pc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	pd = 385
	ec = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[143])))
	Fy = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[36])))
	Fz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[7])))
	FA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[144])))
	bd = Fn3175(m, ec+641408, Fx, Fy, Fz, FA)
	a = m.M
	if bd == 0 {
		fj = pd
		goto F
	}
	FB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	FC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = gA
	pe = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < pe {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = pe + 1
gy:
	FD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FE = m.G9
	FF = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[31])))
	if FD != FE {
		goto gz
	}
	FG = m.Env.PyDict_SetItem(m, g, pf, bd)
	a = m.M
	pg = FG
gA:
	ph = 0
	if ph <= pg {
		goto gB
	}
	i = J
	j = pd
	k = ph
	h = E
	l = bd
	n = g
	o = 0
	p = I
	goto b
gz:
	FH = m.Env.PyObject_SetItem(m, g, pf, bd)
	a = m.M
	pg = FH
	goto gA
gB:
	pi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pi {
		goto b0
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pj
	if pj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b0:
	e7 = 0
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[130])))
	bJ = Fn3182(m, I, FJ, E, g, e7, e7)
	a = m.M
	if bJ == e7 {
		vk = J
		vl = e7
		goto aV
	}
	FK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Fn3184(m, J, bJ)
	a = m.M
	pk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pk {
		goto b1
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pl
	if pl != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b1:
	pm = 0
	pn = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[7])))
	FM = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[130])))
	FN = m.Env.PyDict_SetItem(m, FL, FM, bJ)
	a = m.M
	if !(pm <= FN) {
		ev = 330
		ew = pm
		ex = E
		ey = bJ
		ez = g
		eA = I
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < po {
		goto b2
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pp
	if pp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b2:
	pq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pq {
		goto b3
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pr
	if pr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b3:
	ps = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ps {
		goto b4
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pt
	if pt != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b4:
	pu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pu {
		goto b5
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pv
	if pv != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
b5:
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[31])))
	cX = Fn3176(m, FP)
	a = m.M
	if cX == 0 {
		b = 1
		c = 412
		goto a
	}
	gB = 0
	FQ = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[145])))
	pw = m.Env.PyObject_HasAttrWithError(m, cX, FR)
	a = m.M
	if pw == -1 {
		ao = 412
		ap = cX
		aq = 0
		ar = gB
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < px {
		goto b6
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = py
	if py != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b6:
	if pw == 0 {
		goto I
	}
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[130])))
	cY = Fn3176(m, FT)
	a = m.M
	if cY == 0 {
		b = 1
		c = 414
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cY
	pz = 414
	aa = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if aa == 0 {
		vI = pz
		vJ = cY
		vK = gB
		goto aE
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pA {
		goto b7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pB
	if pB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
b7:
	pC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pC {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = pC + 1
gC:
	H = Fn3179(m, aa)
	a = m.M
	if H == 0 {
		vG = pz
		vH = gB
		hj = aa
		goto aG
	}
	pD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pD {
		goto b8
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pE
	if pE != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b8:
	pF = 0
	T = Fn3180(m, pF, H)
	a = m.M
	if T == 0 {
		pG = 0
		dq = 414
		dr = pF
		ds = pG
		dt = H
		du = pG
		dv = aa
		goto C
	}
	pH = 0
	e8 = 414
	gC = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[146])))
	FU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[36])))
	FV = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[147])))
	y = Fn3181(m, T, H, pI, pI, pH, FU, FV)
	a = m.M
	if y != 0 {
		goto f7
	}
	pJ = e8
	pK = pH
	pL = T
	pM = H
	pN = aa
	goto f5
f9:
	F0 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[145])))
	F1 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(F1)+72))
	if pT == 0 {
		goto gD
	}
	F2 = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, bK, pS)
	a = m.M
	bL = F2
gE:
	if bL != 0 {
		goto gF
	}
	ev = 416
	ew = pR
	ex = T
	ey = y
	ez = H
	eA = bK
	goto u
gD:
	F3 = m.Env.PyObject_GetAttr(m, bK, pS)
	a = m.M
	bL = F3
	goto gE
gF:
	pU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pU {
		goto b9
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pV
	if pV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b9:
	F4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	F5 = m.G9
	F6 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[132])))
	if F4 != F5 {
		goto gG
	}
	F7 = m.Env.PyDict_SetItem(m, y, pW, bL)
	a = m.M
	pX = F7
gH:
	pY = 0
	if pY <= pX {
		goto gI
	}
	av = bL
	aw = 416
	ax = pY
	ay = T
	az = y
	aA = H
	goto g
gG:
	F8 = m.Env.PyObject_SetItem(m, y, pW, bL)
	a = m.M
	pX = F8
	goto gH
gI:
	pZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < pZ {
		goto ca
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = p0
	if p0 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ca:
	p1 = 0
	F9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[31])))
	bM = Fn3176(m, Ga)
	a = m.M
	if bM == 0 {
		cs = 417
		ct = p1
		cu = T
		cv = y
		cw = H
		cx = 0
		goto o
	}
	Gb = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[148])))
	Gc = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Gc)+72))
	if p3 == 0 {
		goto gJ
	}
	Gd = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, bM, p2)
	a = m.M
	bN = Gd
gK:
	if bN != 0 {
		goto gL
	}
	av = bM
	aw = 417
	ax = p1
	ay = T
	az = y
	aA = H
	goto g
gJ:
	Ge = m.Env.PyObject_GetAttr(m, bM, p2)
	a = m.M
	bN = Ge
	goto gK
gL:
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < p4 {
		goto cb
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = p5
	if p5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cb:
	Gf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Gg = m.G9
	Gh = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Gh)+uint32(_consts[133])))
	if Gf != Gg {
		goto gM
	}
	Gi = m.Env.PyDict_SetItem(m, y, p6, bN)
	a = m.M
	p7 = Gi
gN:
	p8 = 0
	if p8 <= p7 {
		goto gO
	}
	ev = 417
	ew = p8
	ex = T
	ey = y
	ez = H
	eA = bN
	goto u
gM:
	Gj = m.Env.PyObject_SetItem(m, y, p6, bN)
	a = m.M
	p7 = Gj
	goto gN
gO:
	p9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cc:
	qb = 0
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[31])))
	bO = Fn3176(m, Gl)
	a = m.M
	if bO == 0 {
		cs = 418
		ct = qb
		cu = T
		cv = y
		cw = H
		cx = 0
		goto o
	}
	Gm = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[149])))
	Gn = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Gn)+72))
	if qd == 0 {
		goto gP
	}
	Go = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, bO, qc)
	a = m.M
	bP = Go
gQ:
	if bP != 0 {
		goto gR
	}
	ev = 418
	ew = qb
	ex = T
	ey = y
	ez = H
	eA = bO
	goto u
gP:
	Gp = m.Env.PyObject_GetAttr(m, bO, qc)
	a = m.M
	bP = Gp
	goto gQ
gR:
	qe = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qe {
		goto cd
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qf
	if qf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cd:
	Gq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Gr = m.G9
	Gs = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[134])))
	if Gq != Gr {
		goto gS
	}
	Gt = m.Env.PyDict_SetItem(m, y, qg, bP)
	a = m.M
	qh = Gt
gT:
	qi = 0
	if qi <= qh {
		goto gU
	}
	av = bP
	aw = 418
	ax = qi
	ay = T
	az = y
	aA = H
	goto g
gS:
	Gu = m.Env.PyObject_SetItem(m, y, qg, bP)
	a = m.M
	qh = Gu
	goto gT
gU:
	qj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qj {
		goto ce
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qk
	if qk != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ce:
	e9 = 0
	Gv = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[146])))
	co = Fn3182(m, T, Gw, H, y, e9, e9)
	a = m.M
	if co == e9 {
		vd = e8
		ve = e9
		vf = T
		vg = y
		vh = H
		goto aW
	}
	Gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	ql = 0
	qm = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[7])))
	Gz = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[146])))
	GA = m.Env.PyDict_SetItem(m, Gy, Gz, co)
	a = m.M
	if GA < ql {
		av = co
		aw = e8
		ax = ql
		ay = T
		az = y
		aA = H
		goto g
	}
	qn = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < qn {
		goto cf
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = qo
	if qo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cf:
	qp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qp {
		goto cg
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qq
	if qq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cg:
	qr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qr {
		goto ch
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qs
	if qs != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ch:
	qt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < qt {
		goto I
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = qu
	if qu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto I
f6:
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[69])))
	qv = m.Env.PyObject_HasAttrWithError(m, cZ, GE)
	a = m.M
	if qv == -1 {
		cz = 421
		cA = cZ
		cB = 0
		goto s
	}
	qw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qw {
		goto ci
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qx
	if qx != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ci:
	if qv == 0 {
		goto H
	}
	GF = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[31])))
	bQ = Fn3176(m, GG)
	a = m.M
	if bQ == 0 {
		b = 1
		c = 423
		goto a
	}
	GH = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[150])))
	GI = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(GI)+72))
	if qz == 0 {
		goto gV
	}
	GJ = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, bQ, qy)
	a = m.M
	cp = GJ
gW:
	if cp == 0 {
		vc = bQ
		goto aX
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qA {
		goto cj
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qB
	if qB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cj:
	c0 = m.Env.PyNumber_Invert(m, cp)
	a = m.M
	if c0 != 0 {
		goto gX
	}
	u9 = 423
	va = cp
	vb = 0
	goto aY
gV:
	GK = m.Env.PyObject_GetAttr(m, bQ, qy)
	a = m.M
	cp = GK
	goto gW
gX:
	qC = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qC {
		goto ck
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qD
	if qD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ck:
	qE = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[7])))
	GM = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[151])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, c0)
	a = m.M
	if GN < 0 {
		vc = c0
		goto aX
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qF {
		goto cl
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qG
	if qG != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
cl:
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[31])))
	bR = Fn3176(m, GP)
	a = m.M
	if bR == 0 {
		b = 1
		c = 424
		goto a
	}
	GQ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[152])))
	GR = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(GR)+72))
	if qI == 0 {
		goto gY
	}
	GS = m.T0[qI].(func(*base.Module, int32, int32) int32)(m, bR, qH)
	a = m.M
	cq = GS
gZ:
	if cq == 0 {
		u8 = bR
		goto aZ
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qJ {
		goto cm
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qK
	if qK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cm:
	c1 = m.Env.PyNumber_Invert(m, cq)
	a = m.M
	if c1 != 0 {
		goto g0
	}
	u9 = 424
	va = cq
	vb = 0
	goto aY
gY:
	GT = m.Env.PyObject_GetAttr(m, bR, qH)
	a = m.M
	cq = GT
	goto gZ
g0:
	qL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qL {
		goto cn
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qM
	if qM != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cn:
	qN = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[7])))
	GV = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[153])))
	GW = m.Env.PyDict_SetItem(m, GU, GV, c1)
	a = m.M
	if GW < 0 {
		u8 = c1
		goto aZ
	}
	qO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qO {
		goto co
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qP
	if qP != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
co:
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[130])))
	c2 = Fn3176(m, GY)
	a = m.M
	if c2 == 0 {
		b = 1
		c = 426
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c2
	X = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if X == 0 {
		cz = 426
		cA = c2
		cB = 0
		goto s
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qQ {
		goto cp
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qR
	if qR != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
cp:
	qS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qS {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = qS + 1
g1:
	fa = 426
	z = Fn3179(m, X)
	a = m.M
	if z == 0 {
		qT = 0
		vM = fa
		vN = qT
		vO = X
		vP = X
		vQ = qT
		goto ai
	}
	qU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qU {
		goto cq
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qV
	if qV != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cq:
	qW = 0
	D = Fn3180(m, qW, z)
	a = m.M
	if D != 0 {
		goto eK
	}
	qX = fa
	qY = qW
	qZ = X
	q0 = z
	goto eE
eH:
	Hg = m.Env.PyObject_GetAttr(m, bS, q8)
	a = m.M
	bT = Hg
	goto eI
eJ:
	ra = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ra {
		goto cr
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rb
	if rb != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cr:
	Hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Hi = m.G9
	Hj = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[132])))
	if Hh != Hi {
		goto g2
	}
	Hk = m.Env.PyDict_SetItem(m, r, rc, bT)
	a = m.M
	rd = Hk
g3:
	re = 0
	if re <= rd {
		goto g4
	}
	i = r
	j = gM
	k = re
	h = K
	l = z
	n = D
	o = bT
	p = 0
	goto b
g2:
	Hl = m.Env.PyObject_SetItem(m, r, rc, bT)
	a = m.M
	rd = Hl
	goto g3
g4:
	rf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < rf {
		goto cs
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = rg
	if rg != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cs:
	gN = 0
	gO = 429
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[31])))
	bU = Fn3176(m, Hn)
	a = m.M
	if bU == gN {
		av = r
		aw = gO
		ax = gN
		ay = K
		az = z
		aA = D
		goto g
	}
	Ho = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[150])))
	Hp = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(Hp)+72))
	if ri == 0 {
		goto g5
	}
	Hq = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, bU, rh)
	a = m.M
	bV = Hq
g6:
	if bV != 0 {
		goto g7
	}
	i = r
	j = gO
	k = gN
	h = K
	l = z
	n = D
	o = bU
	p = 0
	goto b
g5:
	Hr = m.Env.PyObject_GetAttr(m, bU, rh)
	a = m.M
	bV = Hr
	goto g6
g7:
	rj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rj {
		goto ct
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = rk
	if rk != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	Hs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ht = m.G9
	Hu = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[133])))
	if Hs != Ht {
		goto g8
	}
	Hv = m.Env.PyDict_SetItem(m, r, rl, bV)
	a = m.M
	rm = Hv
g9:
	rn = 0
	if rn <= rm {
		goto ha
	}
	i = r
	j = gO
	k = rn
	h = K
	l = z
	n = D
	o = 0
	p = bV
	goto b
g8:
	Hw = m.Env.PyObject_SetItem(m, r, rl, bV)
	a = m.M
	rm = Hw
	goto g9
ha:
	ro = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ro {
		goto cu
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rp
	if rp != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cu:
	gP = 0
	gQ = 430
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[31])))
	bW = Fn3176(m, Hy)
	a = m.M
	if bW == gP {
		av = r
		aw = gQ
		ax = gP
		ay = K
		az = z
		aA = D
		goto g
	}
	Hz = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[152])))
	HA = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(HA)+72))
	if rr == 0 {
		goto hb
	}
	HB = m.T0[rr].(func(*base.Module, int32, int32) int32)(m, bW, rq)
	a = m.M
	bX = HB
hc:
	if bX != 0 {
		goto hd
	}
	i = r
	j = gQ
	k = gP
	h = K
	l = z
	n = D
	o = 0
	p = bW
	goto b
hb:
	HC = m.Env.PyObject_GetAttr(m, bW, rq)
	a = m.M
	bX = HC
	goto hc
hd:
	rs = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rs {
		goto cv
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rt
	if rt != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cv:
	HD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HE = m.G9
	HF = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[134])))
	if HD != HE {
		goto he
	}
	HG = m.Env.PyDict_SetItem(m, r, ru, bX)
	a = m.M
	rv = HG
hf:
	rw = 0
	if rw <= rv {
		goto hg
	}
	i = r
	j = gQ
	k = rw
	h = K
	l = z
	n = D
	o = bX
	p = 0
	goto b
he:
	HH = m.Env.PyObject_SetItem(m, r, ru, bX)
	a = m.M
	rv = HH
	goto hf
hg:
	rx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rx {
		goto cw
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ry
	if ry != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cw:
	rz = 432
	ed = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[154])))
	HJ = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[36])))
	HK = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[7])))
	HL = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[155])))
	bY = Fn3175(m, ed+641424, HI, HJ, HK, HL)
	a = m.M
	if bY == 0 {
		g7 = rz
		goto S
	}
	HM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	HN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HO = m.G9
	HP = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[156])))
	if HN != HO {
		goto hh
	}
	HQ = m.Env.PyDict_SetItem(m, r, rA, bY)
	a = m.M
	rB = HQ
hi:
	rC = 0
	if rC <= rB {
		goto hj
	}
	i = r
	j = rz
	k = rC
	h = K
	l = z
	n = D
	o = bY
	p = 0
	goto b
hh:
	HR = m.Env.PyObject_SetItem(m, r, rA, bY)
	a = m.M
	rB = HR
	goto hi
hj:
	rD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rD {
		goto cx
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rE
	if rE != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cx:
	rF = 435
	ee = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[157])))
	HT = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[36])))
	HU = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[7])))
	HV = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[158])))
	be = Fn3175(m, ee+641440, HS, HT, HU, HV)
	a = m.M
	if be == 0 {
		g7 = rF
		goto S
	}
	HW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	HX = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = gR
	rG = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < rG {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = rG + 1
hk:
	HY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	HZ = m.G9
	H0 = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[31])))
	if HY != HZ {
		goto hl
	}
	H1 = m.Env.PyDict_SetItem(m, r, rH, be)
	a = m.M
	rI = H1
hm:
	rJ = 0
	if rJ <= rI {
		goto hn
	}
	i = r
	j = rF
	k = rJ
	h = K
	l = z
	n = D
	o = be
	p = 0
	goto b
hl:
	H2 = m.Env.PyObject_SetItem(m, r, rH, be)
	a = m.M
	rI = H2
	goto hm
hn:
	rK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < rK {
		goto cy
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rL
	if rL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cy:
	rM = 465
	ef = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[159])))
	H4 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[36])))
	H5 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[7])))
	H6 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[160])))
	bf = Fn3175(m, ef+641456, H3, H4, H5, H6)
	a = m.M
	if bf == 0 {
		g7 = rM
		goto S
	}
	H7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	H8 = m.Env.PyList_Append(m, K, bf)
	a = m.M
	H9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ia = m.G9
	Ib = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[85])))
	if H9 != Ia {
		goto ho
	}
	Ic = m.Env.PyDict_SetItem(m, r, rN, bf)
	a = m.M
	rO = Ic
hp:
	rP = 0
	if rP <= rO {
		goto hq
	}
	i = r
	j = rM
	k = rP
	h = K
	l = z
	n = D
	o = bf
	p = 0
	goto b
ho:
	Id = m.Env.PyObject_SetItem(m, r, rN, bf)
	a = m.M
	rO = Id
	goto hp
hq:
	rQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rQ {
		goto cz
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = rR
	if rR != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cz:
	gS = 0
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[70])))
	bZ = Fn3182(m, D, If, z, r, gS, gS)
	a = m.M
	if bZ == 0 {
		av = r
		aw = 426
		ax = gS
		ay = K
		az = z
		aA = D
		goto g
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	Fn3184(m, K, bZ)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rS {
		goto cA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rT
	if rT != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cA:
	rU = 0
	rV = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[7])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[70])))
	Ij = m.Env.PyDict_SetItem(m, Ih, Ii, bZ)
	a = m.M
	if !(rU <= Ij) {
		ac = r
		ad = 426
		ae = 0
		af = z
		ag = D
		ah = bZ
		ai = rU
		goto f
	}
	rW = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rW {
		goto cB
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rX
	if rX != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cB:
	rY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < rY {
		goto cC
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = rZ
	if rZ != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cC:
	r0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r0 {
		goto cD
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = r1
	if r1 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cD:
	r2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < r2 {
		goto H
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = r3
	if r3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto H
eF:
	gT = 0
	Im = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[161])))
	r4 = m.Env.PyObject_HasAttrWithError(m, c3, In)
	a = m.M
	if r4 == -1 {
		fb = 470
		fc = gT
		fd = c3
		goto P
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < r5 {
		goto cE
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = r6
	if r6 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
cE:
	if r4 == 0 {
		goto G
	}
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[130])))
	c4 = Fn3176(m, Ip)
	a = m.M
	if c4 == 0 {
		b = 1
		c = 472
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c4
	r7 = 472
	ab = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if ab != 0 {
		goto eA
	}
	fb = r7
	fc = gT
	fd = c4
	goto P
eC:
	sc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sc {
		goto cF
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sd
	if sd != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cF:
	se = 0
	aB = Fn3180(m, se, aj)
	a = m.M
	if aB != 0 {
		goto hr
	}
	sh = 0
	si = se
hs:
	sj = 0
	ac = aj
	ad = 472
	ae = sj
	af = sh
	ag = ab
	ah = sj
	ai = si
	goto f
ht:
	if aj == ab {
		goto hu
	}
	sk = 0
	Is = m.G1
	It = m.Env.PyDict_SetItemString(m, A, Is+71720, ab)
	a = m.M
	if It < sk {
		g5 = ab
		g6 = sk
		goto T
	}
hu:
	sl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < sl {
		goto cG
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = sm
	if sm != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cG:
	gV = 0
	aC = m.Env.PyList_New(m, gV)
	a = m.M
	if aC != 0 {
		goto hv
	}
	sn = 0
	u5 = sn
	u6 = sn
	u7 = gV
	goto a0
hr:
	sf = 0
	gU = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[162])))
	Iq = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[36])))
	Ir = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[163])))
	A = Fn3181(m, aB, aj, sg, sg, sf, Iq, Ir)
	a = m.M
	if A != 0 {
		goto ht
	}
	sh = aB
	si = sf
	goto hs
hv:
	Iu = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[31])))
	b0 = Fn3176(m, Iv)
	a = m.M
	if b0 == 0 {
		df = 474
		dg = gV
		goto q
	}
	Iw = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[161])))
	Ix = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(Ix)+72))
	if sp == 0 {
		goto hw
	}
	Iy = m.T0[sp].(func(*base.Module, int32, int32) int32)(m, b0, so)
	a = m.M
	b1 = Iy
hx:
	if b1 != 0 {
		goto hy
	}
	g2 = 474
	g3 = 0
	g4 = b0
	goto U
hw:
	Iz = m.Env.PyObject_GetAttr(m, b0, so)
	a = m.M
	b1 = Iz
	goto hx
hy:
	sq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sq {
		goto cH
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sr
	if sr != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cH:
	IA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IB = m.G9
	IC = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[132])))
	if IA != IB {
		goto hz
	}
	ID = m.Env.PyDict_SetItem(m, A, ss, b1)
	a = m.M
	st = ID
hA:
	su = 0
	if su <= st {
		goto hB
	}
	ac = aj
	ad = 474
	ae = su
	af = aB
	ag = aC
	ah = A
	ai = b1
	goto f
hz:
	IE = m.Env.PyObject_SetItem(m, A, ss, b1)
	a = m.M
	st = IE
	goto hA
hB:
	sv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sv {
		goto cI
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = sw
	if sw != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cI:
	sx = 475
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[31])))
	b2 = Fn3176(m, IG)
	a = m.M
	if b2 == 0 {
		g1 = sx
		goto V
	}
	IH = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[148])))
	II = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(II)+72))
	if sz == 0 {
		goto hC
	}
	IJ = m.T0[sz].(func(*base.Module, int32, int32) int32)(m, b2, sy)
	a = m.M
	b3 = IJ
hD:
	if b3 == 0 {
		df = sx
		dg = b2
		goto q
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sA {
		goto cJ
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sB
	if sB != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cJ:
	IL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IM = m.G9
	IN = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[133])))
	if IL != IM {
		goto hE
	}
	IO = m.Env.PyDict_SetItem(m, A, sC, b3)
	a = m.M
	sD = IO
hF:
	sE = 0
	if sE <= sD {
		goto hG
	}
	g2 = 475
	g3 = sE
	g4 = b3
	goto U
hC:
	IK = m.Env.PyObject_GetAttr(m, b2, sy)
	a = m.M
	b3 = IK
	goto hD
hE:
	IP = m.Env.PyObject_SetItem(m, A, sC, b3)
	a = m.M
	sD = IP
	goto hF
hG:
	sF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sF {
		goto cK
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = sG
	if sG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cK:
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[31])))
	b4 = Fn3176(m, IR)
	a = m.M
	if b4 == 0 {
		df = 476
		dg = 0
		goto q
	}
	IS = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[149])))
	IT = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	sI = *(*int32)(unsafe.Add(a, uint32(IT)+72))
	if sI == 0 {
		goto hH
	}
	IU = m.T0[sI].(func(*base.Module, int32, int32) int32)(m, b4, sH)
	a = m.M
	b5 = IU
hI:
	if b5 != 0 {
		goto hJ
	}
	g2 = 476
	g3 = 0
	g4 = b4
	goto U
hH:
	IV = m.Env.PyObject_GetAttr(m, b4, sH)
	a = m.M
	b5 = IV
	goto hI
hJ:
	sJ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sJ {
		goto cL
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sK
	if sK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cL:
	IW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	IX = m.G9
	IY = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[134])))
	if IW != IX {
		goto hK
	}
	IZ = m.Env.PyDict_SetItem(m, A, sL, b5)
	a = m.M
	sM = IZ
hL:
	sN = 0
	if sN <= sM {
		goto hM
	}
	ac = aj
	ad = 476
	ae = sN
	af = aB
	ag = aC
	ah = A
	ai = b5
	goto f
hK:
	I0 = m.Env.PyObject_SetItem(m, A, sL, b5)
	a = m.M
	sM = I0
	goto hL
hM:
	sO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sO {
		goto cM
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sP
	if sP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cM:
	sQ = 478
	eg = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[164])))
	I2 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[36])))
	I3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[7])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[165])))
	b6 = Fn3175(m, eg+641472, I1, I2, I3, I4)
	a = m.M
	if b6 == 0 {
		g1 = sQ
		goto V
	}
	I5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	I7 = m.G9
	I8 = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[156])))
	if I6 != I7 {
		goto hN
	}
	I9 = m.Env.PyDict_SetItem(m, A, sR, b6)
	a = m.M
	sS = I9
hO:
	if sS < 0 {
		df = sQ
		dg = b6
		goto q
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sT {
		goto cN
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sU
	if sU != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cN:
	sV = 481
	eh = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[166])))
	Jc = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[36])))
	Jd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[7])))
	Je = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[167])))
	bg = Fn3175(m, eh+641488, Jb, Jc, Jd, Je)
	a = m.M
	if bg == 0 {
		g1 = sV
		goto V
	}
	Jf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Jg = m.Env.PyList_Append(m, aC, bg)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Ji = m.G9
	Jj = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[85])))
	if Jh != Ji {
		goto hP
	}
	Jk = m.Env.PyDict_SetItem(m, A, sW, bg)
	a = m.M
	sX = Jk
hQ:
	if sX < 0 {
		df = sV
		dg = bg
		goto q
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < sY {
		goto cO
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = sZ
	if sZ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cO:
	fe = 0
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[162])))
	b7 = Fn3182(m, aB, Jn, aj, A, fe, fe)
	a = m.M
	if b7 == fe {
		g5 = aC
		g6 = fe
		goto T
	}
	Jo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	Fn3184(m, aC, b7)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < s0 {
		goto cP
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = s1
	if s1 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cP:
	s2 = 0
	s3 = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[7])))
	Jq = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[162])))
	Jr = m.Env.PyDict_SetItem(m, Jp, Jq, b7)
	a = m.M
	if s2 <= Jr {
		goto hR
	}
	g5 = s2
	g6 = b7
	goto T
hN:
	Ja = m.Env.PyObject_SetItem(m, A, sR, b6)
	a = m.M
	sS = Ja
	goto hO
hP:
	Jl = m.Env.PyObject_SetItem(m, A, sW, bg)
	a = m.M
	sX = Jl
	goto hQ
hR:
	s4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < s4 {
		goto cQ
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = s5
	if s5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cQ:
	s6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < s6 {
		goto cR
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = s7
	if s7 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cR:
	s8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < s8 {
		goto cS
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = s9
	if s9 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cS:
	ta = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ta {
		goto G
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = tb
	if tb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto G
ez:
	gW = 0
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[168])))
	tc = m.Env.PyObject_HasAttrWithError(m, c5, Jv)
	a = m.M
	if tc == -1 {
		aD = c5
		aE = 486
		aF = 0
		aG = gW
		goto h
	}
	td = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < td {
		goto cT
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = te
	if te != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
cT:
	if tc == 0 {
		goto J
	}
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[98])))
	c6 = Fn3176(m, Jx)
	a = m.M
	if c6 != 0 {
		goto hS
	}
	b = 1
	c = 488
	goto a
cU:
	ac = aL
	ad = 488
	ae = u1
	af = u2
	ag = u3
	ah = at
	ai = u4
	goto f
K:
	u1 = 0
	u2 = fg
	u3 = fh
	u4 = fi
	goto cU
r:
	ac = aL
	ad = dd
	ae = 0
	af = au
	ag = de
	ah = at
	ai = v
	goto f
w:
	u0 = 0
	ac = aL
	ad = eu
	ae = u0
	af = au
	ag = u0
	ah = at
	ai = v
	goto f
J:
	eo = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[169])))
	KN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[36])))
	KO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[7])))
	KP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[170])))
	cr = Fn3175(m, eo+641600, KM, KN, KO, KP)
	a = m.M
	if cr != 0 {
		goto hT
	}
	b = 1
	c = 568
	goto a
hS:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c6
	tf = 488
	Y = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if Y == 0 {
		aD = c6
		aE = tf
		aF = 0
		aG = gW
		goto h
	}
	tg = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < tg {
		goto cV
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = th
	if th != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cV:
	ti = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ti {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ti + 1
hU:
	at = Fn3179(m, Y)
	a = m.M
	if at == 0 {
		aD = Y
		aE = tf
		aF = Y
		aG = gW
		goto h
	}
	tj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < tj {
		goto cW
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = tk
	if tk != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cW:
	tl = 0
	aL = Fn3180(m, tl, at)
	a = m.M
	if aL == 0 {
		dw = 488
		dx = tl
		dy = Y
		dz = 0
		dA = at
		goto A
	}
	tm = 0
	gX = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[171])))
	Jy = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[36])))
	Jz = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[172])))
	v = Fn3181(m, aL, at, tn, tn, tm, Jy, Jz)
	a = m.M
	if v == 0 {
		fg = Y
		fh = tm
		fi = 0
		goto K
	}
	if at == Y {
		goto hV
	}
	to = 0
	JA = m.G1
	JB = m.Env.PyDict_SetItemString(m, v, JA+71720, Y)
	a = m.M
	if JB < to {
		fg = Y
		fh = to
		fi = v
		goto K
	}
hV:
	tp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < tp {
		goto cX
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = tq
	if tq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cX:
	gY = 0
	au = m.Env.PyList_New(m, gY)
	a = m.M
	if au == 0 {
		fg = 0
		fh = gY
		fi = v
		goto K
	}
	tr = 491
	ei = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[173])))
	JD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[36])))
	JE = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[7])))
	JF = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[174])))
	bh = Fn3175(m, ei+641504, JC, JD, JE, JF)
	a = m.M
	if bh == 0 {
		dd = tr
		de = gY
		goto r
	}
	JG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	JH = m.Env.PyList_Append(m, au, bh)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	JJ = m.G9
	JK = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[53])))
	if JI != JJ {
		goto hW
	}
	JL = m.Env.PyDict_SetItem(m, v, ts, bh)
	a = m.M
	tt = JL
hX:
	if 0 <= tt {
		goto hY
	}
	ac = aL
	ad = tr
	ae = 0
	af = au
	ag = bh
	ah = at
	ai = v
	goto f
hW:
	JM = m.Env.PyObject_SetItem(m, v, ts, bh)
	a = m.M
	tt = JM
	goto hX
hY:
	tu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < tu {
		goto cY
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = tv
	if tv != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cY:
	tw = 496
	ej = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[175])))
	JO = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[36])))
	JP = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[7])))
	JQ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[176])))
	b8 = Fn3175(m, ej+641520, JN, JO, JP, JQ)
	a = m.M
	if b8 == 0 {
		eu = tw
		goto w
	}
	JR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	JS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	JT = m.G9
	JU = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[156])))
	if JS != JT {
		goto hZ
	}
	JV = m.Env.PyDict_SetItem(m, v, tx, b8)
	a = m.M
	ty = JV
h0:
	if ty < 0 {
		dd = tw
		de = b8
		goto r
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tz {
		goto cZ
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tA
	if tA != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cZ:
	tB = 499
	ek = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[177])))
	JY = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[36])))
	JZ = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[7])))
	J0 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[178])))
	aM = Fn3175(m, ek+641536, JX, JY, JZ, J0)
	a = m.M
	if aM == 0 {
		eu = tB
		goto w
	}
	J1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	J2 = m.Env.PyList_Append(m, au, aM)
	a = m.M
	J3 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J3)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = gZ
	tC = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tC {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tC + 1
h1:
	J4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	J5 = m.G9
	J6 = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[74])))
	if J4 != J5 {
		goto h2
	}
	J7 = m.Env.PyDict_SetItem(m, v, tD, aM)
	a = m.M
	tE = J7
h3:
	if tE < 0 {
		dd = tB
		de = aM
		goto r
	}
	tF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < tF {
		goto c0
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = tG
	if tG != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
c0:
	tH = 517
	el = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[179])))
	Ka = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[36])))
	Kb = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[7])))
	Kc = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[180])))
	bi = Fn3175(m, el+641552, J9, Ka, Kb, Kc)
	a = m.M
	if bi == 0 {
		eu = tH
		goto w
	}
	Kd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Ke = m.Env.PyList_Append(m, au, bi)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Kg = m.G9
	Kh = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[77])))
	if Kf != Kg {
		goto h4
	}
	Ki = m.Env.PyDict_SetItem(m, v, tI, bi)
	a = m.M
	tJ = Ki
h5:
	if tJ < 0 {
		dd = tH
		de = bi
		goto r
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tK {
		goto c1
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tL
	if tL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
c1:
	tM = 540
	em = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[181])))
	Kl = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[36])))
	Km = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[7])))
	Kn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[182])))
	bj = Fn3175(m, em+641568, Kk, Kl, Km, Kn)
	a = m.M
	if bj == 0 {
		eu = tM
		goto w
	}
	Ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Kp = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(bj)+64)) = g0
	tN = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < tN {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = tN + 1
h6:
	Kq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Kr = m.G9
	Ks = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[31])))
	if Kq != Kr {
		goto h7
	}
	Kt = m.Env.PyDict_SetItem(m, v, tO, bj)
	a = m.M
	tP = Kt
h8:
	if tP < 0 {
		dd = tM
		de = bj
		goto r
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < tQ {
		goto c2
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = tR
	if tR != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
c2:
	tS = 563
	en = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[183])))
	Kw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[36])))
	Kx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[7])))
	Ky = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[184])))
	bk = Fn3175(m, en+641584, Kv, Kw, Kx, Ky)
	a = m.M
	if bk == 0 {
		eu = tS
		goto w
	}
	Kz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	KA = m.Env.PyList_Append(m, au, bk)
	a = m.M
	KB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	KC = m.G9
	KD = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[85])))
	if KB != KC {
		goto h9
	}
	KE = m.Env.PyDict_SetItem(m, v, tT, bk)
	a = m.M
	tU = KE
ia:
	if tU < 0 {
		dd = tS
		de = bk
		goto r
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < tV {
		goto c3
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = tW
	if tW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
c3:
	ff = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[171])))
	b9 = Fn3182(m, aL, KH, at, v, ff, ff)
	a = m.M
	if b9 == ff {
		fg = au
		fh = ff
		fi = v
		goto K
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	Fn3184(m, au, b9)
	a = m.M
	tX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < tX {
		goto c4
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = tY
	if tY != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c4:
	tZ = 0
	t0 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[7])))
	KK = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[171])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, b9)
	a = m.M
	if tZ <= KL {
		goto ib
	}
	u1 = 0
	u2 = tZ
	u3 = b9
	u4 = v
	goto cU
hZ:
	JW = m.Env.PyObject_SetItem(m, v, tx, b8)
	a = m.M
	ty = JW
	goto h0
h2:
	J8 = m.Env.PyObject_SetItem(m, v, tD, aM)
	a = m.M
	tE = J8
	goto h3
h4:
	Kj = m.Env.PyObject_SetItem(m, v, tI, bi)
	a = m.M
	tJ = Kj
	goto h5
h7:
	Ku = m.Env.PyObject_SetItem(m, v, tO, bj)
	a = m.M
	tP = Ku
	goto h8
h9:
	KF = m.Env.PyObject_SetItem(m, v, tT, bk)
	a = m.M
	tU = KF
	goto ia
ib:
	t1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < t1 {
		goto c5
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = t2
	if t2 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
c5:
	t3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < t3 {
		goto c6
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = t4
	if t4 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c6:
	t5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < t5 {
		goto c7
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = t6
	if t6 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
c7:
	t7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < t7 {
		goto J
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = t8
	if t8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto J
hT:
	KQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	t9 = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[7])))
	KS = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[169])))
	KT = m.Env.PyDict_SetItem(m, KR, KS, cr)
	a = m.M
	if !(0 <= KT) {
		aX = 568
		aY = cr
		goto m
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ua {
		goto c8
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ub
	if ub != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
c8:
	uc = 594
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[169])))
	ep = Fn3176(m, KV)
	a = m.M
	if ep == 0 {
		b = 1
		c = uc
		goto a
	}
	ud = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ud
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = KX
	aN = Fn3178(m, ep, d+52, -2147483647, ud)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ue {
		goto c9
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = uf
	if uf != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
c9:
	if aN == 0 {
		b = 1
		c = uc
		goto a
	}
	KY = m.G11
	if aN == KY {
		goto da
	}
	KZ = m.G12
	if aN == KZ {
		goto da
	}
	K0 = m.G5
	if aN != K0 {
		goto ic
	}
da:
	K1 = m.G11
	uh = base.B2i32(aN == K1)
id:
	ui = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ui {
		goto db
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uj
	if uj != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
db:
	if uh == 0 {
		goto ie
	}
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[171])))
	c7 = Fn3176(m, K3)
	a = m.M
	if c7 != 0 {
		goto ig
	}
	b = 1
	c = 595
	goto a
ic:
	ug = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= ug {
		uh = ug
		goto id
	}
	bl = 594
	bm = aN
	goto n
i:
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		goto j
	}
	uX = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[7])))
	LQ = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[185])))
	LR = m.Env.PyDict_SetItem(m, LP, LQ, dc)
	a = m.M
	if 0 <= LR {
		goto ih
	}
	aX = 1
	aY = dc
	goto m
x:
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	goto i
ie:
	un = 596
	K7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[169])))
	eq = Fn3176(m, K8)
	a = m.M
	if eq != 0 {
		goto ii
	}
	b = 1
	c = un
	goto a
ig:
	uk = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[7])))
	K5 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[186])))
	K6 = m.Env.PyDict_SetItem(m, K4, K5, c7)
	a = m.M
	if !(0 <= K6) {
		aX = 595
		aY = c7
		goto m
	}
	ul = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ul {
		goto i
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = um
	if um == 0 {
		et = c7
		goto x
	}
	goto i
ii:
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uo
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = La
	aO = Fn3178(m, eq, d+52, -2147483647, uo)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < up {
		goto dc
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = uq
	if uq != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dc:
	if aO == 0 {
		b = 1
		c = un
		goto a
	}
	Lb = m.G11
	if aO == Lb {
		goto dd
	}
	Lc = m.G12
	if aO == Lc {
		goto dd
	}
	Ld = m.G5
	if aO != Ld {
		goto ij
	}
dd:
	Le = m.G11
	us = base.B2i32(aO == Le)
ik:
	ut = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ut {
		goto de
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = uu
	if uu != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
de:
	if us == 0 {
		goto il
	}
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[70])))
	c8 = Fn3176(m, Lg)
	a = m.M
	if c8 != 0 {
		goto im
	}
	b = 1
	c = 597
	goto a
ij:
	ur = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if 0 <= ur {
		us = ur
		goto ik
	}
	bl = 596
	bm = aO
	goto n
il:
	uy = 598
	Lk = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[169])))
	er = Fn3176(m, Ll)
	a = m.M
	if er != 0 {
		goto in
	}
	b = 1
	c = uy
	goto a
im:
	uv = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[7])))
	Li = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[186])))
	Lj = m.Env.PyDict_SetItem(m, Lh, Li, c8)
	a = m.M
	if !(0 <= Lj) {
		aX = 597
		aY = c8
		goto m
	}
	uw = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uw {
		goto i
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ux
	if ux == 0 {
		et = c8
		goto x
	}
	goto i
in:
	uz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uz
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Ln
	aP = Fn3178(m, er, d+52, -2147483647, uz)
	a = m.M
	uA = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < uA {
		goto df
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uB
	if uB != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
df:
	if aP == 0 {
		b = 1
		c = uy
		goto a
	}
	Lo = m.G11
	if aP == Lo {
		goto dg
	}
	Lp = m.G12
	if aP == Lp {
		goto dg
	}
	Lq = m.G5
	if aP != Lq {
		goto io
	}
dg:
	Lr = m.G11
	uD = base.B2i32(aP == Lr)
ip:
	uE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < uE {
		goto dh
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = uF
	if uF != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dh:
	if uD == 0 {
		goto iq
	}
	Ls = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[162])))
	c9 = Fn3176(m, Lt)
	a = m.M
	if c9 != 0 {
		goto ir
	}
	b = 1
	c = 599
	goto a
io:
	uC = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if 0 <= uC {
		uD = uC
		goto ip
	}
	bl = 598
	bm = aP
	goto n
iq:
	uJ = 600
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[169])))
	es = Fn3176(m, Ly)
	a = m.M
	if es != 0 {
		goto is
	}
	b = 1
	c = uJ
	goto a
ir:
	uG = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[7])))
	Lv = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[186])))
	Lw = m.Env.PyDict_SetItem(m, Lu, Lv, c9)
	a = m.M
	if !(0 <= Lw) {
		aX = 599
		aY = c9
		goto m
	}
	uH = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uH {
		goto i
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uI
	if uI == 0 {
		et = c9
		goto x
	}
	goto i
is:
	uK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = uK
	Lz = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = LA
	aQ = Fn3178(m, es, d+52, -2147483647, uK)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uL {
		goto di
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uM
	if uM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
di:
	if aQ == 0 {
		b = 1
		c = uJ
		goto a
	}
	LB = m.G11
	if aQ == LB {
		goto dj
	}
	LC = m.G12
	if aQ == LC {
		goto dj
	}
	LD = m.G5
	if aQ != LD {
		goto it
	}
dj:
	LE = m.G11
	uO = base.B2i32(aQ == LE)
iu:
	uP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < uP {
		goto dk
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uQ
	if uQ != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dk:
	if uO == 0 {
		goto iv
	}
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[146])))
	da = Fn3176(m, LG)
	a = m.M
	if da != 0 {
		goto iw
	}
	b = 1
	c = 601
	goto a
it:
	uN = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if 0 <= uN {
		uO = uN
		goto iu
	}
	bl = 600
	bm = aQ
	goto n
iv:
	LK = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[115])))
	db = Fn3176(m, LL)
	a = m.M
	if db != 0 {
		goto ix
	}
	b = 1
	c = 603
	goto a
iw:
	uR = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[7])))
	LI = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[186])))
	LJ = m.Env.PyDict_SetItem(m, LH, LI, da)
	a = m.M
	if !(0 <= LJ) {
		aX = 601
		aY = da
		goto m
	}
	uS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < uS {
		goto i
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = uT
	if uT == 0 {
		et = da
		goto x
	}
	goto i
ix:
	uU = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[7])))
	LN = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[186])))
	LO = m.Env.PyDict_SetItem(m, LM, LN, db)
	a = m.M
	if !(0 <= LO) {
		aX = 603
		aY = db
		goto m
	}
	uV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < uV {
		goto i
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = uW
	if uW != 0 {
		goto i
	}
	et = db
	goto x
ih:
	uY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < uY {
		goto l
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = uZ
	if uZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	goto l
dp:
	LZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if LZ != 0 {
		goto l
	}
	L0 = m.G1
	L3 = m.G3
	L5 = *(*int32)(unsafe.Add(a, uint32(L3)))
	m.Env.PyErr_SetString(m, L5, L0+12085)
	a = m.M
	goto l
dr:
	wf = 0
	goto ds
}
func Fn9832(m *base.Module, l0 int32) int32 {
	a := m.M
	var T4, b, T5, r2, T6, r3, T7, T8, aU, t, ak, r4, T9, Ua, r5, r6 int32
	var r7, r8, r9, kb, ay, Ub, sa, aK, Uc, ni, kc, kd, ke, sb, gZ, kf int32
	var B, sc, kg, aL, dz, h, d, e, f, g, l, n, i, j, k, o int32
	var p, q, r, s, Ud, Ue, sd, Uf, nj, se, nk, sf, sg, nl, nm, sh int32
	var si, Ug, Uh, Ui, an, sj, sk, Uj, sl, Uk, sm, Ul, Um, bX, sn, kh int32
	var Un, Uo, u, so, nn, sp, sq, sr, ss, fQ, Up, st, Uq, su, Ur, Us int32
	var en, dA, sv, sw, Ut, sx, Uu, sy, Uv, Uw, eo, sz, x, sA, sB, sC int32
	var az, sD, sE, Ux, sF, Uy, sG, Uz, UA, v, sH, ki, UB, sI, UC, UD int32
	var ep, sJ, UE, no, UF, g0, sK, sL, UG, UH, UI, UJ, UK, sM, eq, sN int32
	var sO, UL, sP, sQ, sR, sS, UM, np, sT, UN, UO, kj, UP, sU, UQ, sV int32
	var sW, UR, nq, US, g1, sX, sY, UT, UU, UV, UW, UX, sZ, er, s0, s1 int32
	var UY, s2, s3, UZ, nr, s4, U0, U1, kk, U2, s5, U3, s6, U4, U5, U6 int32
	var fR, s7, s8, U7, s9, ta, U8, tb, U9, ns, tc, Va, Vb, kl, Vc, td int32
	var Vd, te, nt, Ve, z, tf, tg, Vf, Vg, th, Vh, ti, Vi, Vj, bY, km int32
	var Vk, Vl, Vm, Vn, tj, tk, tl, tm, tn, Vo, Vp, dB, Vq, to, Vr, Vs int32
	var Vt, Vu, fS, aE, Vv, Vw, nu, nv, tp, tq, tr, ts, g2, tt, nw, tu int32
	var g3, tv, tw, tx, ty, tz, kn, tA, tB, tC, fT, tD, tE, Vx, nx, Vy int32
	var g4, tF, tG, Vz, VA, VB, tH, dC, VC, tI, VD, tJ, VE, VF, aM, g5 int32
	var tK, tL, tM, VG, ny, VH, g6, tN, tO, VI, VJ, VK, tP, bZ, tQ, VL int32
	var nz, VM, g7, tR, tS, VN, VO, VP, tT, cA, tU, VQ, nA, VR, g8, tV int32
	var tW, VS, VT, VU, tX, aO, tY, VV, VW, tZ, nB, VX, t0, t1, VY, VZ int32
	var V0, V1, V2, V3, V4, V5, t2, t3, V6, a5, nC, aP, t4, t5, t6, fU int32
	var aV, g9, a6, V7, V8, nD, nE, t7, t8, t9, ua, fV, ha, ub, uc, ud int32
	var ue, uf, aW, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, nF, V9, uu, Wa, uv, Wb, Wc, b0, uw, ux, Wd, We, nG, ko, uy int32
	var nH, uz, uA, uB, uC, uD, Wf, Wg, dV, Wh, uE, Wi, uF, Wj, Wk, b1 int32
	var uG, uH, Wl, Wm, fW, uI, Wn, Wo, hb, uJ, Wp, Wq, nI, nJ, uK, uL int32
	var uM, uN, nK, uO, uP, hc, uQ, Wr, Ws, es, uR, uS, uT, uU, uV, uW int32
	var nL, Wt, uX, Wu, uY, Wv, Ww, b2, uZ, u0, Wx, Wy, kp, u1, nM, u2 int32
	var u3, u4, u5, u6, Wz, nN, u7, WA, WB, dD, u8, u9, va, aX, vb, WC int32
	var vc, vd, nO, kq, ve, dE, vf, vg, hd, vh, vi, WD, nP, vj, WE, WF int32
	var dF, vk, vl, vm, aY, vn, WG, vo, vp, kr, nQ, vq, dW, vr, vs, he int32
	var vt, vu, vv, hf, ao, ap, al, am, aq, vw, WH, nR, WI, hg, vx, vy int32
	var WJ, WK, WL, vz, dG, WM, vA, WN, vB, WO, WP, aQ, vC, vD, vE, vF int32
	var vG, vH, vI, vJ, nS, vK, vL, vM, WQ, nT, WR, hh, vN, vO, WS, WT int32
	var WU, vP, cB, vQ, WV, nU, WW, hi, vR, vS, WX, WY, WZ, vT, dH, vU int32
	var nV, et, dI, fX, b3, W0, vV, W1, vW, W2, W3, eu, vX, vY, vZ, hj int32
	var W4, W5, nW, nX, v0, v1, v2, v3, fY, hk, v4, v5, W6, v6, aZ, v7 int32
	var v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, W7, wl, W8 int32
	var wm, W9, Xa, b4, wn, wo, Xb, Xc, ks, wp, nY, wq, wr, ws, wt, wu int32
	var Xd, wv, Xe, ww, Xf, Xg, a0, wx, Xh, wy, Xi, wz, Xj, Xk, fZ, Xl int32
	var Xm, kt, wA, wB, wC, wD, wE, wF, wG, wH, Xn, wI, Xo, wJ, Xp, Xq int32
	var aD, Xr, wK, Xs, Xt, Xu, Xv, hl, nZ, wL, wM, Xw, wN, Xx, Xy, Xz int32
	var XA, XB, wO, XC, wP, XD, hm, wQ, wR, XE, wS, ku, wT, wU, XF, wV int32
	var XG, wW, XH, XI, b5, wX, wY, wZ, XJ, XK, kv, w0, n0, w1, w2, w3 int32
	var w4, w5, XL, w6, XM, w7, XN, XO, b6, w8, w9, xa, XP, XQ, kw, xb int32
	var n1, xc, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, dX, xo, xp int32
	var xq, xr, xs, xt, xu, xv, xw, cC, xx, xy, xz, xA, xB, xC, xD, xE int32
	var xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, aN, aF, n2, xR int32
	var xS, xT, xU, aG, xV, xW, xX, xY, xZ, ev, ew, ex, x0, x1, x2, hn int32
	var kx, c, x3, x4, XR, x5, XS, x6, XT, XU, C, ar, x7, x8, n3, a1 int32
	var a2, x9, XV, XW, ya, n4, XX, yb, yc, XY, XZ, X0, X1, X2, X3, X4 int32
	var X5, yd, ye, X6, b7, yf, yg, X7, X8, dY, yh, yi, n5, ky, f0, X9 int32
	var Ya, f1, yj, yk, n6, ey, yl, ym, yn, yo, yp, yq, f2, yr, ys, yt int32
	var a7, yu, D, b8, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, ez, yv, yw, yx, yy, yz, yA, yB, f3, a8, Yb, Yc, dZ int32
	var yC, yD, yE, f4, b9, yF, yG, yH, yI, yJ, yK, yL, yM, yN, yO, yP int32
	var yQ, yR, yS, Yd, Ye, f5, yT, yU, yV, d0, ca, yW, yX, yY, yZ, om int32
	var on, aH, Yf, Yg, Yh, y0, oo, y1, y2, y3, y4, Yi, Yj, Yk, Yl, Ym int32
	var Yn, y5, op, y6, Yo, ho, Yp, kz, oq, y7, d1, y8, at, y9, za, zb int32
	var zc, zd, ze, hp, A, au, zf, zg, Yq, zh, Yr, zi, Ys, Yt, dJ, kA int32
	var zj, Yu, or, Yv, hq, zk, zl, Yw, Yx, Yy, zm, eA, zn, zo, zp, zq int32
	var zr, zs, Yz, zt, YA, zu, YB, YC, d2, os, ot, zv, YD, ou, YE, hr int32
	var zw, zx, YF, YG, YH, zy, eB, zz, zA, zB, zC, zD, zE, YI, zF, YJ int32
	var zG, YK, YL, cD, hs, zH, zI, kB, zJ, YM, YN, zK, zL, YO, zM, YP int32
	var zN, YQ, YR, cE, zO, zP, kC, zQ, YS, YT, zR, zS, YU, ov, zT, YV int32
	var YW, ht, zU, zV, YX, ow, zW, YY, YZ, hu, zX, zY, Y0, zZ, Y1, z0 int32
	var Y2, Y3, eC, z1, z2, z3, Y4, z4, Y5, z5, Y6, Y7, f6, av, z6, z7 int32
	var z8, z9, E, F, Y8, Aa, Y9, Ab, Za, Zb, d3, ox, oy, Ac, Zc, oz int32
	var Zd, hv, Ad, Ae, Ze, Zf, Zg, Af, eD, Ag, Ah, cb, Ai, Aj, Ak, Al int32
	var Zh, kD, Zi, kE, Zj, Zk, cF, oA, Am, An, kF, Ao, Zl, Zm, cc, Zn int32
	var Zo, f7, Ap, Aq, Ar, As, Zp, oB, At, Zq, Zr, hw, Au, Av, Aw, G int32
	var Zs, Ax, Zt, Ay, Zu, Zv, dK, kG, Az, AA, Zw, oC, AB, Zx, Zy, cd int32
	var AC, AD, Zz, AE, ZA, oD, ZB, hx, AF, AG, ZC, ZD, ZE, AH, dL, ZF int32
	var AI, ZG, AJ, ZH, ZI, dM, AK, AL, ZJ, ZK, oE, oF, AM, AN, AO, AP int32
	var hy, f8, AQ, AR, ZL, ZM, d4, AS, AT, AU, AV, f9, AW, AX, AY, ZN int32
	var oG, ZO, hz, AZ, A0, ZP, ZQ, ZR, A1, dN, ZS, A2, ZT, A3, ZU, ZV int32
	var aR, A4, A5, A6, A7, oH, ZW, oI, ZX, A8, A9, ZY, ZZ, eE, Z0, Z1 int32
	var kH, cG, Ba, Bb, Bc, oJ, cH, cI, Z2, oK, Bd, Z3, Z4, Be, Bf, Bg int32
	var ga, d5, cJ, eF, Bh, Bi, Bj, Bk, Z5, Bl, oL, oM, Z6, Z7, Bm, Z8 int32
	var Z9, aaa, aab, Bn, Bo, gb, Bp, Bq, Br, Bs, Bt, hA, Bu, Bv, Bw, Bx int32
	var By, Bz, aac, oN, aad, hB, BA, BB, aae, aaf, aag, BC, hC, BD, BE, y int32
	var H, aah, BF, aai, BG, aaj, aak, d6, oO, BH, aal, oP, aam, hD, BI, BJ int32
	var aan, aao, aap, BK, eG, BL, BM, ce, BN, BO, BP, BQ, BR, BS, aaq, oQ int32
	var aar, hE, BT, BU, aas, aat, aau, BV, cf, BW, BX, cg, BY, aav, BZ, B0 int32
	var oR, kI, B1, cK, B2, B3, hF, B4, B5, aaw, B6, aax, B7, aay, aaz, d7 int32
	var oS, oT, B8, aaA, oU, aaB, hG, B9, Ca, aaC, aaD, aaE, Cb, eH, Cc, Cd int32
	var cL, Ce, Cf, Cg, Ch, Ci, Cj, aaF, oV, aaG, hH, Ck, Cl, aaH, aaI, aaJ int32
	var Cm, ch, Cn, Co, cM, Cp, aaK, Cq, Cr, oW, kJ, Cs, cN, Ct, Cu, hI int32
	var Cv, Cw, aaL, Cx, aaM, Cy, aaN, aaO, d8, oX, oY, Cz, aaP, oZ, aaQ, hJ int32
	var CA, CB, aaR, aaS, aaT, CC, eI, CD, CE, ci, CF, CG, CH, CI, CJ, CK int32
	var aaU, o0, aaV, hK, CL, CM, aaW, aaX, aaY, CN, cj, CO, CP, cO, CQ, aaZ int32
	var CR, CS, o1, kK, CT, cP, CU, CV, hL, CW, CX, o2, w, aa0, CY, aa1 int32
	var CZ, aa2, aa3, cQ, C0, C1, C2, C3, ck, C4, aa4, C5, C6, o3, kL, C7 int32
	var I, C8, C9, hM, Da, Db, aa5, Dc, aa6, Dd, aa7, aa8, cR, aS, De, Df int32
	var Dg, cl, Dh, Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, Ds, Dt, Du int32
	var eJ, Dv, aa9, Dw, Dx, o4, kM, Dy, J, Dz, DA, hN, DB, DC, DD, DE int32
	var aba, abb, aI, DF, DG, kN, a9, DH, abc, abd, DI, DJ, kO, DK, abe, DL int32
	var o5, DM, DN, hO, abf, abg, abh, abi, o6, DO, DP, abj, abk, abl, kP, DQ int32
	var o7, DR, DS, o8, DT, hP, hQ, DU, DV, ba, kQ, bb, DW, DX, abm, o9 int32
	var eK, hR, DY, abn, abo, eL, DZ, D0, D1, D2, D3, aA, aw, D4, D5, D6 int32
	var D7, D8, abp, pa, abq, hS, D9, Ea, abr, abs, abt, Eb, dO, abu, Ec, abv int32
	var Ed, abw, abx, aJ, Ee, d9, Ef, Eg, Eh, aby, pb, abz, hT, Ei, Ej, abA int32
	var abB, abC, Ek, bc, El, abD, pc, abE, hU, Em, En, abF, abG, abH, Eo, cm int32
	var abI, Ep, abJ, Eq, abK, abL, cn, hV, dP, abM, Er, abN, Es, abO, abP, cS int32
	var ea, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, eb, abQ, EC, abR, ED, abS int32
	var abT, dQ, ec, abU, EE, abV, EF, abW, abX, ed, ee, EG, dR, EH, ef, abY int32
	var EI, abZ, EJ, ab0, ab1, eM, EK, eg, EL, EM, gc, ab2, EN, ab3, EO, ab4 int32
	var ab5, eN, dS, ab6, EP, ab7, EQ, ab8, ab9, gd, eh, ER, ES, ET, EU, EV int32
	var EW, EX, EY, EZ, aca, acb, pd, pe, E0, E1, E2, E3, hW, ge, E4, E5 int32
	var acc, acd, eO, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, Ff, Fg, Fh, Fi int32
	var Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, ei, Fw, Fx int32
	var ace, Fy, acf, Fz, acg, ach, co, FA, FB, aci, acj, kR, FC, pf, FD, FE int32
	var FF, FG, FH, ack, FI, acl, FJ, acm, acn, cp, FK, FL, aco, acp, kS, FM int32
	var pg, FN, FO, FP, FQ, FR, acq, FS, acr, FT, acs, act, cq, FU, FV, acu int32
	var acv, kT, FW, ph, FX, FY, FZ, F0, F1, acw, F2, acx, F3, acy, acz, a3 int32
	var F4, acA, F5, acB, F6, acC, acD, gf, aB, acE, acF, kU, F7, F8, F9, Ga int32
	var Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq int32
	var Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF, GG int32
	var GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW int32
	var GX, GY, GZ, G2, G3, G4, G6, G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf int32
	var Hg, Hh, Hi, Hj, Hk, Hl, Hm, Hn, Ho, ej, ek, Hp, Hq, Hr, kV, Hs int32
	var Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, HG, HH, HI int32
	var HJ, HK, HL, HM, HN, pi, HO, HP, HQ, HR, HS, HT, HU, HV, HW, HX int32
	var HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia, Ib, Ic, Id int32
	var Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, cr, el, em, dT, ID, IE, IF int32
	var IG, IH, II, IJ, IK, IL, IM, IN, IO, IP, IQ, IR, IS, IT, IU, IV int32
	var IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5, I6, I7, ax, I8, I9, Ja int32
	var acG, Jb, Jc, acH, acI, acJ, cs, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl int32
	var Jm, Jn, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB int32
	var JC, JD, eP, JE, JF, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ int32
	var JR, JS, JT, JU, JV, JW, JX, JY, JZ, J0, J1, J2, J3, J4, J5, J6 int32
	var J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, Kq, bd, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB int32
	var KC, KD, cT, ct, cu, be, bf, pj, pk, cv, pl, pm, pn, po, pp, pq int32
	var pr, ps, pt, pu, pv, pw, px, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var gs, gt, gu, gv, eQ, as, ib, ic, id, cw, cU, KE, KF, KG, KH, KI int32
	var dU, cx, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP int32
	var pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, eR, KV, KW, KX, aC int32
	var KY, KZ, K0, K1, a4, K2, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc int32
	var Ld, Le, Lf, Lg, Lh, Li, eS, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, gX, bg, p1, p2, bh, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr int32
	var Ls, Lt, Lu, Lv, Lw, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd int32
	var qe, qf, qg, qh, eT, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG, LH int32
	var LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX int32
	var LY, LZ, L0, L3, L7, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, Mk int32
	var Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My, Mz, MA int32
	var MB, cy, MC, MD, ME, MF, cz, kW, kX, kY, bi, ie, ig, bj, MG, MH int32
	var MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, qi, qj, qk, ql int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, eU, MU, MV, MW, MX int32
	var MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd int32
	var Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt int32
	var Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ int32
	var NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ int32
	var N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, eV, Oa, Ob, Oc, Od, Oe int32
	var Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou int32
	var Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK int32
	var OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0 int32
	var O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, kZ, k0 int32
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, eW, Pf int32
	var Pg, Ph, Pi, Pj, gY, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, lf, Pk, Pl, Pm, Pn, Po, Pp, Pq int32
	var Pr, Ps, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC, PD, PE, PF, PG int32
	var PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU, PV, PW int32
	var PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, qx, qy, qz, qA, qB, qC int32
	var qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS int32
	var qT, qU, qV, qW, P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi int32
	var Qj, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, qX, Qy, Qz, QA, QB int32
	var QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR int32
	var QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7 int32
	var Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn int32
	var Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, lI int32
	var RD, RE, RF, RG, RH, RI, RJ, RK, RL, RM, RN, RO, RP, RQ, RR, RS int32
	var RT, RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8 int32
	var R9, Sa, Sb, Sc, Sd, Se, Sf, bk, bl, bm, aT, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, Sg int32
	var Sh, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, Si, Sj, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, lJ, lK, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, Sk, Sl, iU, fg, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int32
	var fh, fi, fj, fk, fl, fm, fn, fo, jm, Sm, Sn, So, Sp, Sq, Sr, Ss int32
	var St, Su, Sv, Sw, Sx, Sy, Sz, SA, SB, SC, SD, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, mL, mM, mN, mO, mP, SE, SF, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ int32
	var m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var ng, nh, SG, SH, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, SI int32
	var SJ, SK, SL, SM, SN, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX, SY int32
	var SZ, S0, S1, S2, S3, S4, S5, S6, S7, S8, S9, Ta, Tb, rC, rD, rE int32
	var rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, Tc int32
	var Td, jP, Te, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, j7, j8, j9, ka, Tf, Tg, Th, Ti, Tj, Tk, Tl, Tm int32
	var Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, TC int32
	var TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS int32
	var TT, TU, TV, TW int32
	var acK, acL, TX, TY, acM, acN, TZ, T1, acO, acP, T2, r1, T3 int64
	var acQ, acR float64
	_, _, _ = abi, abl, acJ
	T4 = m.G0
	b = T4 - 144
	m.G0 = b
	T5 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[187])))
	T6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(T6)+72))
	if r3 == 0 {
		goto eZ
	}
	T7 = m.T0[r3].(func(*base.Module, int32, int32) int32)(m, l0, r2)
	a = m.M
	aU = T7
e0:
	t = 0
	if aU != 0 {
		goto e1
	}
	ak = 0
	K = b
	L = ak
	N = t
	O = 2137
	P = ak
	Q = ak
	R = ak
	S = ak
	T = ak
	U = ak
	V = ak
	W = ak
	X = ak
	Y = ak
	Z = ak
	aa = ak
	ab = ak
	ac = ak
	ad = ak
	ae = ak
	af = ak
	ag = ak
	ah = ak
	ai = ak
	aj = ak
a:
	Tc = m.G1
	Fn9467(m, Tc+54388, O, Tc+2593)
	a = m.M
	Td = K
	jP = L
	Te = N
	jQ = P
	jR = Q
	jS = R
	jT = S
	jU = T
	jV = U
	jW = V
	jX = W
	jY = X
	jZ = Y
	j0 = Z
	j1 = aa
	j2 = ab
	j3 = ac
	j4 = ad
	j5 = ae
	j6 = af
	j7 = ag
	j8 = ah
	j9 = ai
	ka = aj
e2:
	if ka == 0 {
		goto A
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < Tf {
		goto A
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = Tg
	if Tg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
A:
	if j9 == 0 {
		goto B
	}
	Th = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < Th {
		goto B
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = Ti
	if Ti != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
B:
	if j8 == 0 {
		goto C
	}
	Tj = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < Tj {
		goto C
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = Tk
	if Tk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
C:
	if j7 == 0 {
		goto D
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Tl {
		goto D
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Tm
	if Tm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
D:
	if j6 == 0 {
		goto E
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < Tn {
		goto E
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = To
	if To != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
E:
	if j5 == 0 {
		goto F
	}
	Tp = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < Tp {
		goto F
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = Tq
	if Tq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
F:
	if j4 == 0 {
		goto G
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < Tr {
		goto G
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = Ts
	if Ts != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
G:
	if j3 == 0 {
		goto H
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < Tt {
		goto H
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = Tu
	if Tu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
H:
	if j2 == 0 {
		goto I
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < Tv {
		goto I
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = Tw
	if Tw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
I:
	if j1 == 0 {
		goto J
	}
	Tx = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < Tx {
		goto J
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = Ty
	if Ty != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
J:
	if j0 == 0 {
		goto K
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Tz {
		goto K
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = TA
	if TA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
K:
	if jZ == 0 {
		goto L
	}
	TB = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < TB {
		goto L
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = TC
	if TC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
L:
	if jY == 0 {
		goto M
	}
	TD = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < TD {
		goto M
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = TE
	if TE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
M:
	if jX == 0 {
		goto N
	}
	TF = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < TF {
		goto N
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = TG
	if TG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
N:
	if jW == 0 {
		goto O
	}
	TH = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < TH {
		goto O
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = TI
	if TI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
O:
	if jV == 0 {
		goto P
	}
	TJ = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < TJ {
		goto P
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = TK
	if TK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
P:
	if jU == 0 {
		goto Q
	}
	TL = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < TL {
		goto Q
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = TM
	if TM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
Q:
	if jT == 0 {
		goto R
	}
	TN = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < TN {
		goto R
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = TO
	if TO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
R:
	if jS == 0 {
		goto S
	}
	TP = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < TP {
		goto S
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = TQ
	if TQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
S:
	if jR == 0 {
		goto T
	}
	TR = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < TR {
		goto T
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = TS
	if TS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
T:
	if jP == 0 {
		goto U
	}
	TT = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < TT {
		goto U
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = TU
	if TU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
U:
	if jQ == 0 {
		goto V
	}
	TV = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < TV {
		goto V
	}
	TW = TV + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = TW
	if TW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
V:
	m.G0 = Td + 144
	return Te
eZ:
	T8 = m.Env.PyObject_GetAttr(m, l0, r2)
	a = m.M
	aU = T8
	goto e0
e1:
	r4 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	T9 = m.G20
	if r4 == T9 {
		goto e3
	}
	Ua = m.G21
	if r4 != Ua {
		goto e4
	}
e3:
	r5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if r5 <= 1073741823 {
		goto e5
	}
	gZ = 0
	kf = 0
	B = aU
W:
	sc = b + 52
	kg = b + 48 | 4
	aL = 0
	dz = kf
	h = aL
	d = aL
	e = aL
	f = aL
	g = aL
	l = aL
	n = aL
	i = aL
	j = aL
	k = aL
	o = aL
	p = aL
	q = aL
	r = aL
	s = aL
X:
	if gZ != 0 {
		goto e6
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ue = m.G20
	sd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if Ud != Ue {
		goto e7
	}
	if sd <= dz {
		goto r
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(B)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(Uf+dz<<2)))
	se = *(*int32)(unsafe.Add(a, uint32(nj)))
	if se < 1073741824 {
		sg = se
		nl = nj
		goto bh
	}
	nm = nj
bi:
	kx = dz + 1
	c = nm
e8:
	if s == 0 {
		goto Y
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x3 {
		goto Y
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = x4
	if x4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	XR = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[188])))
	XS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(XS)+72))
	if x6 == 0 {
		goto e9
	}
	XT = m.T0[x6].(func(*base.Module, int32, int32) int32)(m, c, x5)
	a = m.M
	C = XT
fa:
	if C != 0 {
		goto fb
	}
	ar = 0
	cV = b
	cW = ar
	cX = ar
	cY = t
	cZ = 2138
	c0 = ar
	c1 = ar
	c2 = ar
	c3 = ar
	c4 = ar
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = c
	dk = B
	dl = ar
	dm = ar
	dn = ar
	do = ar
	dp = ar
	dq = ar
	dr = ar
	ds = ar
	dt = ar
	du = ar
	dv = ar
	dw = ar
	dx = ar
	dy = ar
e:
	Si = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Si {
		ih = cV
		ii = cW
		ij = cX
		ik = cY
		il = cZ
		im = c0
		in = c1
		io = c2
		ip = c3
		iq = c4
		ir = c5
		is = c6
		it = c7
		iu = c8
		iv = c9
		iw = da
		ix = db
		iy = dc
		iz = dd
		iA = de
		iB = df
		iC = dg
		iD = dh
		iE = di
		iF = dj
		iG = dl
		iH = dm
		iI = dn
		iJ = do
		iK = dp
		iL = dq
		iM = dr
		iN = ds
		iO = dt
		iP = du
		iQ = dv
		iR = dw
		iS = dx
		iT = dy
		goto Z
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Sj
	if Sj != 0 {
		ih = cV
		ii = cW
		ij = cX
		ik = cY
		il = cZ
		im = c0
		in = c1
		io = c2
		ip = c3
		iq = c4
		ir = c5
		is = c6
		it = c7
		iu = c8
		iv = c9
		iw = da
		ix = db
		iy = dc
		iz = dd
		iA = de
		iB = df
		iC = dg
		iD = dh
		iE = di
		iF = dj
		iG = dl
		iH = dm
		iI = dn
		iJ = do
		iK = dp
		iL = dq
		iM = dr
		iN = ds
		iO = dt
		iP = du
		iQ = dv
		iR = dw
		iS = dx
		iT = dy
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	ih = cV
	ii = cW
	ij = cX
	ik = cY
	il = cZ
	im = c0
	in = c1
	io = c2
	ip = c3
	iq = c4
	ir = c5
	is = c6
	it = c7
	iu = c8
	iv = c9
	iw = da
	ix = db
	iy = dc
	iz = dd
	iA = de
	iB = df
	iC = dg
	iD = dh
	iE = di
	iF = dj
	iG = dl
	iH = dm
	iI = dn
	iJ = do
	iK = dp
	iL = dq
	iM = dr
	iN = ds
	iO = dt
	iP = du
	iQ = dv
	iR = dw
	iS = dx
	iT = dy
Z:
	if ii == 0 {
		iU = ih
		fg = ij
		iV = ik
		iW = il
		iX = im
		iY = in
		iZ = io
		i0 = ip
		i1 = iq
		i2 = ir
		i3 = is
		i4 = it
		i5 = iu
		i6 = iv
		i7 = iw
		i8 = ix
		i9 = iy
		ja = iz
		jb = iA
		jc = iB
		jd = iC
		je = iD
		jf = iE
		jg = iF
		jh = iG
		ji = iH
		jj = iI
		jk = iJ
		jl = iK
		fh = iL
		fi = iM
		fj = iN
		fk = iO
		fl = iP
		fm = iQ
		fn = iR
		fo = iS
		jm = iT
		goto aa
	}
	lJ = ih
	lK = ii
	lL = ij
	lM = ik
	lN = il
	lO = im
	lP = in
	lQ = io
	lR = ip
	lS = iq
	lT = ir
	lU = is
	lV = it
	lW = iu
	lX = iv
	lY = iw
	lZ = ix
	l1 = iy
	l2 = iz
	l3 = iA
	l4 = iB
	l5 = iC
	l6 = iD
	l7 = iE
	l8 = iF
	l9 = iG
	ma = iH
	mb = iI
	mc = iJ
	md = iK
	me = iL
	mf = iM
	mg = iN
	mh = iO
	mi = iP
	mj = iQ
	mk = iR
	ml = iS
	mm = iT
fc:
	Sk = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Sk {
		iU = lJ
		fg = lL
		iV = lM
		iW = lN
		iX = lO
		iY = lP
		iZ = lQ
		i0 = lR
		i1 = lS
		i2 = lT
		i3 = lU
		i4 = lV
		i5 = lW
		i6 = lX
		i7 = lY
		i8 = lZ
		i9 = l1
		ja = l2
		jb = l3
		jc = l4
		jd = l5
		je = l6
		jf = l7
		jg = l8
		jh = l9
		ji = ma
		jj = mb
		jk = mc
		jl = md
		fh = me
		fi = mf
		fj = mg
		fk = mh
		fl = mi
		fm = mj
		fn = mk
		fo = ml
		jm = mm
		goto aa
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Sl
	if Sl != 0 {
		iU = lJ
		fg = lL
		iV = lM
		iW = lN
		iX = lO
		iY = lP
		iZ = lQ
		i0 = lR
		i1 = lS
		i2 = lT
		i3 = lU
		i4 = lV
		i5 = lW
		i6 = lX
		i7 = lY
		i8 = lZ
		i9 = l1
		ja = l2
		jb = l3
		jc = l4
		jd = l5
		je = l6
		jf = l7
		jg = l8
		jh = l9
		ji = ma
		jj = mb
		jk = mc
		jl = md
		fh = me
		fi = mf
		fj = mg
		fk = mh
		fl = mi
		fm = mj
		fn = mk
		fo = ml
		jm = mm
		goto aa
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
	iU = lJ
	fg = lL
	iV = lM
	iW = lN
	iX = lO
	iY = lP
	iZ = lQ
	i0 = lR
	i1 = lS
	i2 = lT
	i3 = lU
	i4 = lV
	i5 = lW
	i6 = lX
	i7 = lY
	i8 = lZ
	i9 = l1
	ja = l2
	jb = l3
	jc = l4
	jd = l5
	je = l6
	jf = l7
	jg = l8
	jh = l9
	ji = ma
	jj = mb
	jk = mc
	jl = md
	fh = me
	fi = mf
	fj = mg
	fk = mh
	fl = mi
	fm = mj
	fn = mk
	fo = ml
	jm = mm
aa:
	if fg == 0 {
		goto ab
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Sm {
		goto ab
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Sn
	if Sn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
ab:
	if fo == 0 {
		goto ac
	}
	So = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < So {
		goto ac
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Sp
	if Sp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ac:
	if fn == 0 {
		goto ad
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Sq {
		goto ad
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Sr
	if Sr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ad:
	if fm == 0 {
		goto ae
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Ss {
		goto ae
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = St
	if St != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ae:
	if fl == 0 {
		goto af
	}
	Su = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Su {
		goto af
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Sv
	if Sv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
af:
	if fk == 0 {
		goto ag
	}
	Sw = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Sw {
		goto ag
	}
	Sx = Sw + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Sx
	if Sx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ag:
	if fj == 0 {
		goto ah
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Sy {
		goto ah
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Sz
	if Sz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ah:
	if fi == 0 {
		goto ai
	}
	SA = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < SA {
		goto ai
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = SB
	if SB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ai:
	if fh == 0 {
		goto aj
	}
	SC = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < SC {
		goto aj
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = SD
	if SD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
aj:
	if jl == 0 {
		jn = iU
		jo = iV
		jp = iW
		jq = iX
		jr = iY
		js = iZ
		jt = i0
		ju = i1
		jv = i2
		jw = i3
		jx = i4
		jy = i5
		jz = i6
		jA = i7
		jB = i8
		jC = i9
		jD = ja
		jE = jb
		jF = jc
		jG = jd
		jH = je
		jI = jf
		jJ = jg
		jK = jh
		jL = ji
		jM = jj
		jN = jk
		jO = jm
		goto ak
	}
	mn = iU
	mo = iV
	mp = iW
	mq = iX
	mr = iY
	ms = iZ
	mt = i0
	mu = i1
	mv = i2
	mw = i3
	mx = i4
	my = i5
	mz = i6
	mA = i7
	mB = i8
	mC = i9
	mD = ja
	mE = jb
	mF = jc
	mG = jd
	mH = je
	mI = jf
	mJ = jg
	mK = jh
	mL = ji
	mM = jj
	mN = jk
	mO = jl
	mP = jm
fd:
	SE = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < SE {
		jn = mn
		jo = mo
		jp = mp
		jq = mq
		jr = mr
		js = ms
		jt = mt
		ju = mu
		jv = mv
		jw = mw
		jx = mx
		jy = my
		jz = mz
		jA = mA
		jB = mB
		jC = mC
		jD = mD
		jE = mE
		jF = mF
		jG = mG
		jH = mH
		jI = mI
		jJ = mJ
		jK = mK
		jL = mL
		jM = mM
		jN = mN
		jO = mP
		goto ak
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = SF
	if SF != 0 {
		jn = mn
		jo = mo
		jp = mp
		jq = mq
		jr = mr
		js = ms
		jt = mt
		ju = mu
		jv = mv
		jw = mw
		jx = mx
		jy = my
		jz = mz
		jA = mA
		jB = mB
		jC = mC
		jD = mD
		jE = mE
		jF = mF
		jG = mG
		jH = mH
		jI = mI
		jJ = mJ
		jK = mK
		jL = mL
		jM = mM
		jN = mN
		jO = mP
		goto ak
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
	jn = mn
	jo = mo
	jp = mp
	jq = mq
	jr = mr
	js = ms
	jt = mt
	ju = mu
	jv = mv
	jw = mw
	jx = mx
	jy = my
	jz = mz
	jA = mA
	jB = mB
	jC = mC
	jD = mD
	jE = mE
	jF = mF
	jG = mG
	jH = mH
	jI = mI
	jJ = mJ
	jK = mK
	jL = mL
	jM = mM
	jN = mN
	jO = mP
ak:
	if jN == 0 {
		fp = jn
		fq = jo
		fr = jp
		fs = jq
		ft = jr
		fu = js
		fv = jt
		fw = ju
		fx = jv
		fy = jw
		fz = jx
		fA = jy
		fB = jz
		fC = jA
		fD = jB
		fE = jC
		fF = jD
		fG = jE
		fH = jF
		fI = jG
		fJ = jH
		fK = jI
		fL = jJ
		fM = jK
		fN = jL
		fO = jM
		fP = jO
		goto al
	}
	mQ = jn
	mR = jo
	mS = jp
	mT = jq
	mU = jr
	mV = js
	mW = jt
	mX = ju
	mY = jv
	mZ = jw
	m0 = jx
	m1 = jy
	m2 = jz
	m3 = jA
	m4 = jB
	m5 = jC
	m6 = jD
	m7 = jE
	m8 = jF
	m9 = jG
	na = jH
	nb = jI
	nc = jJ
	nd = jK
	ne = jL
	nf = jM
	ng = jN
	nh = jO
fe:
	SG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < SG {
		fp = mQ
		fq = mR
		fr = mS
		fs = mT
		ft = mU
		fu = mV
		fv = mW
		fw = mX
		fx = mY
		fy = mZ
		fz = m0
		fA = m1
		fB = m2
		fC = m3
		fD = m4
		fE = m5
		fF = m6
		fG = m7
		fH = m8
		fI = m9
		fJ = na
		fK = nb
		fL = nc
		fM = nd
		fN = ne
		fO = nf
		fP = nh
		goto al
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = SH
	if SH != 0 {
		fp = mQ
		fq = mR
		fr = mS
		fs = mT
		ft = mU
		fu = mV
		fv = mW
		fw = mX
		fx = mY
		fy = mZ
		fz = m0
		fA = m1
		fB = m2
		fC = m3
		fD = m4
		fE = m5
		fF = m6
		fG = m7
		fH = m8
		fI = m9
		fJ = na
		fK = nb
		fL = nc
		fM = nd
		fN = ne
		fO = nf
		fP = nh
		goto al
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
	fp = mQ
	fq = mR
	fr = mS
	fs = mT
	ft = mU
	fu = mV
	fv = mW
	fw = mX
	fx = mY
	fy = mZ
	fz = m0
	fA = m1
	fB = m2
	fC = m3
	fD = m4
	fE = m5
	fF = m6
	fG = m7
	fH = m8
	fI = m9
	fJ = na
	fK = nb
	fL = nc
	fM = nd
	fN = ne
	fO = nf
	fP = nh
al:
	if fO == 0 {
		goto am
	}
	SI = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < SI {
		goto am
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = SJ
	if SJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
am:
	if fN == 0 {
		rC = fp
		rD = fq
		rE = fr
		rF = fs
		rG = ft
		rH = fu
		rI = fv
		rJ = fw
		rK = fx
		rL = fy
		rM = fz
		rN = fA
		rO = fB
		rP = fC
		rQ = fD
		rR = fE
		rS = fF
		rT = fG
		rU = fH
		rV = fI
		rW = fJ
		rX = fK
		rY = fL
		rZ = fM
		r0 = fP
		goto bj
	}
	SK = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < SK {
		rC = fp
		rD = fq
		rE = fr
		rF = fs
		rG = ft
		rH = fu
		rI = fv
		rJ = fw
		rK = fx
		rL = fy
		rM = fz
		rN = fA
		rO = fB
		rP = fC
		rQ = fD
		rR = fE
		rS = fF
		rT = fG
		rU = fH
		rV = fI
		rW = fJ
		rX = fK
		rY = fL
		rZ = fM
		r0 = fP
		goto bj
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = SL
	if SL != 0 {
		K = fp
		L = fM
		N = fq
		O = fr
		P = fs
		Q = fP
		R = ft
		S = fu
		T = fv
		U = fw
		V = fx
		W = fy
		X = fz
		Y = fA
		Z = fB
		aa = fC
		ab = fD
		ac = fE
		ad = fF
		ae = fG
		af = fH
		ag = fI
		ah = fJ
		ai = fK
		aj = fL
		goto a
	}
	SM = fp
	SN = fq
	SO = fr
	SP = fs
	SQ = ft
	SR = fu
	SS = fv
	ST = fw
	SU = fx
	SV = fy
	SW = fz
	SX = fA
	SY = fB
	SZ = fC
	S0 = fD
	S1 = fE
	S2 = fF
	S3 = fG
	S4 = fH
	S5 = fI
	S6 = fJ
	S7 = fK
	S8 = fL
	S9 = fM
	Ta = fN
	Tb = fP
ff:
	m.Env.X_Py_Dealloc(m, Ta)
	a = m.M
	rC = SM
	rD = SN
	rE = SO
	rF = SP
	rG = SQ
	rH = SR
	rI = SS
	rJ = ST
	rK = SU
	rL = SV
	rM = SW
	rN = SX
	rO = SY
	rP = SZ
	rQ = S0
	rR = S1
	rS = S2
	rT = S3
	rU = S4
	rV = S5
	rW = S6
	rX = S7
	rY = S8
	rZ = S9
	r0 = Tb
bj:
	K = rC
	L = rZ
	N = rD
	O = rE
	P = rF
	Q = r0
	R = rG
	S = rH
	T = rI
	U = rJ
	V = rK
	W = rL
	X = rM
	Y = rN
	Z = rO
	aa = rP
	ab = rQ
	ac = rR
	ad = rS
	ae = rT
	af = rU
	ag = rV
	ah = rW
	ai = rX
	aj = rY
	goto a
bk:
	rB = 0
	if rn == rB {
		ih = qY
		ii = qZ
		ij = q0
		ik = q1
		il = q2
		im = q3
		in = q4
		io = q5
		ip = q6
		iq = q7
		ir = q8
		is = q9
		it = ra
		iu = rb
		iv = rc
		iw = rd
		ix = re
		iy = rf
		iz = rg
		iA = rh
		iB = ri
		iC = rj
		iD = rk
		iE = rl
		iF = rm
		iG = ro
		iH = rB
		iI = rp
		iJ = rq
		iK = rr
		iL = rs
		iM = rt
		iN = ru
		iO = rv
		iP = rw
		iQ = rx
		iR = ry
		iS = rz
		iT = rA
		goto Z
	}
	cV = qY
	cW = qZ
	cX = q0
	cY = q1
	cZ = q2
	c0 = q3
	c1 = q4
	c2 = q5
	c3 = q6
	c4 = q7
	c5 = q8
	c6 = q9
	c7 = ra
	c8 = rb
	c9 = rc
	da = rd
	db = re
	dc = rf
	dd = rg
	de = rh
	df = ri
	dg = rj
	dh = rk
	di = rl
	dj = rm
	dk = rn
	dl = ro
	dm = rB
	dn = rp
	do = rq
	dp = rr
	dq = rs
	dr = rt
	ds = ru
	dt = rv
	du = rw
	dv = rx
	dw = ry
	dx = rz
	dy = rA
	goto e
b:
	Sg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Sg {
		goto bl
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = Sh
	if Sh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bl:
	qY = bk
	qZ = bl
	q0 = bm
	q1 = bn
	q2 = bo
	q3 = bp
	q4 = br
	q5 = bs
	q6 = bt
	q7 = bu
	q8 = bv
	q9 = bw
	ra = bx
	rb = by
	rc = bz
	rd = bA
	re = bB
	rf = bC
	rg = bD
	rh = bE
	ri = bF
	rj = bG
	rk = bH
	rl = bK
	rm = bJ
	rn = bI
	ro = bL
	rp = bM
	rq = bN
	rr = bO
	rs = bP
	rt = bQ
	ru = bR
	rv = bS
	rw = bT
	rx = bU
	ry = bV
	rz = bW
	rA = bq
	goto bk
bm:
	Sf = 0
	bk = RD
	bl = RE
	bm = RF
	aT = RG
	bn = RH
	bo = RI
	bp = RJ
	bq = RK
	br = RL
	bs = RM
	bt = RN
	bu = RO
	bv = RP
	bw = RQ
	bx = RR
	by = RS
	bz = RT
	bA = RU
	bB = RV
	bC = RW
	bD = RX
	bE = RY
	bF = RZ
	bG = R0
	bH = R1
	bI = R2
	bJ = R3
	bK = R4
	bL = R5
	bM = Sf
	bN = Sf
	bO = R6
	bP = R7
	bQ = R8
	bR = R9
	bS = Sa
	bT = Sb
	bU = Sc
	bV = Sd
	bW = Se
	goto b
bn:
	lI = 0
	RD = Q5
	RE = Q6
	RF = Q7
	RG = Q8
	RH = Q9
	RI = Ra
	RJ = Rb
	RK = Rc
	RL = Rd
	RM = Re
	RN = Rf
	RO = Rg
	RP = Rh
	RQ = Ri
	RR = Rj
	RS = Rk
	RT = Rl
	RU = Rm
	RV = Rn
	RW = Ro
	RX = Rp
	RY = Rq
	RZ = Rr
	R0 = Rs
	R1 = Rt
	R2 = Ru
	R3 = Rv
	R4 = Rw
	R5 = Rx
	R6 = lI
	R7 = lI
	R8 = lI
	R9 = lI
	Sa = Ry
	Sb = Rz
	Sc = RA
	Sd = RB
	Se = RC
	goto bm
bo:
	Q5 = Qy
	Q6 = Qz
	Q7 = QA
	Q8 = QB
	Q9 = QC
	Ra = QD
	Rb = QE
	Rc = QF
	Rd = QG
	Re = QH
	Rf = QI
	Rg = QJ
	Rh = QK
	Ri = QL
	Rj = QM
	Rk = QN
	Rl = QO
	Rm = QP
	Rn = QQ
	Ro = QR
	Rp = QS
	Rq = QT
	Rr = QU
	Rs = QV
	Rt = QW
	Ru = QX
	Rv = QY
	Rw = QZ
	Rx = Q0
	Ry = 0
	Rz = Q1
	RA = Q2
	RB = Q3
	RC = Q4
	goto bn
s:
	qX = 0
	Qy = b
	Qz = lg
	QA = lh
	QB = li
	QC = t
	QD = lj
	QE = lk
	QF = ll
	QG = lm
	QH = ln
	QI = lo
	QJ = lp
	QK = lq
	QL = lr
	QM = ls
	QN = lt
	QO = lu
	QP = lv
	QQ = lw
	QR = lx
	QS = ly
	QT = lz
	QU = lA
	QV = lB
	QW = lC
	QX = lD
	QY = lE
	QZ = lF
	Q0 = lG
	Q1 = qX
	Q2 = qX
	Q3 = qX
	Q4 = lH
	goto bo
bp:
	lg = P7
	lh = P8
	li = P9
	lj = Qa
	lk = Qb
	ll = Qc
	lm = Qd
	ln = Qe
	lo = Qf
	lp = Qg
	lq = Qh
	lr = Qi
	ls = Qj
	lt = Qk
	lu = Ql
	lv = Qm
	lw = Qn
	lx = Qo
	ly = Qp
	lz = Qq
	lA = Qr
	lB = Qs
	lC = Qt
	lD = Qu
	lE = Qv
	lF = Qw
	lG = Qx
	lH = 0
	goto s
an:
	P7 = qx
	P8 = 0
	P9 = qy
	Qa = qz
	Qb = qA
	Qc = qB
	Qd = qC
	Qe = qD
	Qf = qE
	Qg = qF
	Qh = qG
	Qi = qH
	Qj = qI
	Qk = qJ
	Ql = qK
	Qm = qL
	Qn = qM
	Qo = qN
	Qp = qO
	Qq = qP
	Qr = qQ
	Qs = qR
	Qt = qS
	Qu = qT
	Qv = qU
	Qw = qV
	Qx = qW
	goto bp
bq:
	qx = 0
	qy = PI
	qz = PJ
	qA = PK
	qB = PL
	qC = PM
	qD = PN
	qE = PO
	qF = PP
	qG = PQ
	qH = PR
	qI = PS
	qJ = PT
	qK = PU
	qL = PV
	qM = PW
	qN = PX
	qO = PY
	qP = PZ
	qQ = P0
	qR = P1
	qS = P2
	qT = P3
	qU = P4
	qV = P5
	qW = P6
	goto an
br:
	PH = 0
	PI = Pk
	PJ = Pl
	PK = PH
	PL = Pm
	PM = Pn
	PN = Po
	PO = Pp
	PP = Pq
	PQ = Pr
	PR = Ps
	PS = Pt
	PT = Pu
	PU = Pv
	PV = Pw
	PW = Px
	PX = Py
	PY = Pz
	PZ = PA
	P0 = PB
	P1 = PC
	P2 = PD
	P3 = PE
	P4 = PF
	P5 = PG
	P6 = PH
	goto bq
f:
	lf = 0
	Pk = eX
	Pl = eY
	Pm = lf
	Pn = lf
	Po = lf
	Pp = lf
	Pq = eZ
	Pr = e0
	Ps = e1
	Pt = e2
	Pu = e3
	Pv = e4
	Pw = e5
	Px = e6
	Py = e7
	Pz = e8
	PA = e9
	PB = fa
	PC = fb
	PD = fc
	PE = fd
	PF = fe
	PG = ff
	goto br
bs:
	gY = 0
	qx = Pf
	qy = Pg
	qz = Ph
	qA = gY
	qB = gY
	qC = gY
	qD = gY
	qE = gY
	qF = Pi
	qG = h
	qH = d
	qI = e
	qJ = f
	qK = g
	qL = l
	qM = n
	qN = i
	qO = j
	qP = k
	qQ = o
	qR = p
	qS = Pj
	qT = B
	qU = c
	qV = C
	qW = gY
	goto an
t:
	eW = 0
	P7 = eW
	P8 = kZ
	P9 = k0
	Qa = k1
	Qb = eW
	Qc = eW
	Qd = eW
	Qe = eW
	Qf = eW
	Qg = k2
	Qh = h
	Qi = k3
	Qj = k4
	Qk = k5
	Ql = k6
	Qm = k7
	Qn = k8
	Qo = k9
	Qp = la
	Qq = lb
	Qr = lc
	Qs = ld
	Qt = le
	Qu = B
	Qv = c
	Qw = C
	Qx = eW
	goto bp
bt:
	cV = b
	cW = OH
	cX = OI
	cY = t
	cZ = OJ
	c0 = OK
	c1 = OL
	c2 = OM
	c3 = ON
	c4 = OO
	c5 = h
	c6 = OP
	c7 = OQ
	c8 = OR
	c9 = OS
	da = OT
	db = OU
	dc = OV
	dd = OW
	de = OX
	df = OY
	dg = OZ
	dh = O0
	di = C
	dj = c
	dk = B
	dl = O1
	dm = O2
	dn = O3
	do = O4
	dp = O5
	dq = O6
	dr = O7
	ds = O8
	dt = O9
	du = Pa
	dv = Pb
	dw = Pc
	dx = Pd
	dy = Pe
	goto e
bu:
	OH = Oa
	OI = Ob
	OJ = Oc
	OK = Od
	OL = Oe
	OM = Of
	ON = Og
	OO = Oh
	OP = Oi
	OQ = Oj
	OR = Ok
	OS = Ol
	OT = Om
	OU = On
	OV = Oo
	OW = Op
	OX = Oq
	OY = Or
	OZ = Os
	O0 = D
	O1 = Ot
	O2 = Ou
	O3 = Ov
	O4 = Ow
	O5 = Ox
	O6 = Oy
	O7 = Oz
	O8 = OA
	O9 = OB
	Pa = OC
	Pb = OD
	Pc = OE
	Pd = OF
	Pe = OG
	goto bt
bv:
	eV = 0
	Oa = NV
	Ob = NW
	Oc = NX
	Od = eV
	Oe = eV
	Of = eV
	Og = eV
	Oh = eV
	Oi = d
	Oj = e
	Ok = f
	Ol = g
	Om = l
	On = n
	Oo = i
	Op = j
	Oq = k
	Or = o
	Os = p
	Ot = eV
	Ou = NY
	Ov = NZ
	Ow = N0
	Ox = N1
	Oy = N2
	Oz = N3
	OA = N4
	OB = N5
	OC = N6
	OD = N7
	OE = N8
	OF = N9
	OG = eV
	goto bu
bw:
	Oa = Np
	Ob = Nq
	Oc = Nr
	Od = Ns
	Oe = Nt
	Of = Nu
	Og = Nv
	Oh = Nw
	Oi = Nx
	Oj = Ny
	Ok = Nz
	Ol = NA
	Om = NB
	On = NC
	Oo = ND
	Op = NE
	Oq = NF
	Or = NG
	Os = at
	Ot = NH
	Ou = NI
	Ov = NJ
	Ow = NK
	Ox = NL
	Oy = NM
	Oz = NN
	OA = NO
	OB = NP
	OC = NQ
	OD = NR
	OE = NS
	OF = NT
	OG = NU
	goto bu
bx:
	Np = MU
	Nq = MV
	Nr = MW
	Ns = MX
	Nt = MY
	Nu = MZ
	Nv = M0
	Nw = M1
	Nx = M2
	Ny = M3
	Nz = M4
	NA = M5
	NB = M6
	NC = M7
	ND = M8
	NE = M9
	NF = Na
	NG = A
	NH = Nb
	NI = Nc
	NJ = Nd
	NK = Ne
	NL = Nf
	NM = Ng
	NN = Nh
	NO = Ni
	NP = Nj
	NQ = Nk
	NR = Nl
	NS = Nm
	NT = Nn
	NU = No
	goto bw
ao:
	eU = 0
	MU = qi
	MV = qj
	MW = qk
	MX = eU
	MY = eU
	MZ = eU
	M0 = eU
	M1 = eU
	M2 = d
	M3 = e
	M4 = f
	M5 = g
	M6 = l
	M7 = n
	M8 = i
	M9 = j
	Na = k
	Nb = eU
	Nc = ql
	Nd = qm
	Ne = qn
	Nf = qo
	Ng = qp
	Nh = qq
	Ni = qr
	Nj = qs
	Nk = qt
	Nl = qu
	Nm = qv
	Nn = qw
	No = eU
	goto bx
by:
	qi = 0
	qj = MG
	qk = MH
	ql = MI
	qm = MJ
	qn = MK
	qo = ML
	qp = MM
	qq = MN
	qr = MO
	qs = MP
	qt = MQ
	qu = MR
	qv = MS
	qw = MT
	goto ao
m:
	bj = 0
	MG = bj
	MH = ie
	MI = ig
	MJ = bj
	MK = bj
	ML = bj
	MM = bj
	MN = bj
	MO = bj
	MP = bj
	MQ = bj
	MR = bj
	MS = bj
	MT = bj
	goto by
u:
	bi = 0
	qi = kW
	qj = bi
	qk = kX
	ql = kY
	qm = bi
	qn = bi
	qo = bi
	qp = bi
	qq = bi
	qr = bi
	qs = bi
	qt = bi
	qu = bi
	qv = bi
	qw = bi
	goto ao
bz:
	cz = 0
	qi = MC
	qj = MD
	qk = ME
	ql = MF
	qm = cz
	qn = cz
	qo = cz
	qp = cz
	qq = cz
	qr = cz
	qs = cz
	qt = cz
	qu = cz
	qv = cz
	qw = cz
	goto ao
bA:
	cy = 0
	MG = d2
	MH = ot
	MI = os
	MJ = cy
	MK = cy
	ML = cy
	MM = cy
	MN = cy
	MO = cy
	MP = cy
	MQ = cy
	MR = cy
	MS = cy
	MT = cy
	goto by
bB:
	MU = L0
	MV = L3
	MW = L7
	MX = Ma
	MY = Mb
	MZ = Mc
	M0 = Md
	M1 = Me
	M2 = Mf
	M3 = Mg
	M4 = Mh
	M5 = Mi
	M6 = Mj
	M7 = Mk
	M8 = Ml
	M9 = Mm
	Na = MB
	Nb = Mn
	Nc = Mo
	Nd = Mp
	Ne = Mq
	Nf = Mr
	Ng = Ms
	Nh = Mt
	Ni = Mu
	Nj = Mv
	Nk = Mw
	Nl = Mx
	Nm = My
	Nn = Mz
	No = MA
	goto bx
bC:
	L0 = Lx
	L3 = Ly
	L7 = Lz
	Ma = LA
	Mb = LB
	Mc = LC
	Md = LD
	Me = LE
	Mf = LF
	Mg = LG
	Mh = LH
	Mi = LI
	Mj = LJ
	Mk = LK
	Ml = LL
	Mm = F
	Mn = LM
	Mo = LN
	Mp = LO
	Mq = LP
	Mr = LQ
	Ms = LR
	Mt = LS
	Mu = LT
	Mv = LU
	Mw = LV
	Mx = LW
	My = LX
	Mz = LY
	MA = LZ
	MB = E
	goto bB
ap:
	eT = 0
	Lx = p3
	Ly = p4
	Lz = p5
	LA = eT
	LB = eT
	LC = eT
	LD = eT
	LE = eT
	LF = d
	LG = e
	LH = f
	LI = g
	LJ = l
	LK = n
	LL = i
	LM = eT
	LN = p6
	LO = p7
	LP = p8
	LQ = p9
	LR = qa
	LS = qb
	LT = qc
	LU = qd
	LV = qe
	LW = qf
	LX = qg
	LY = qh
	LZ = eT
	goto bC
bD:
	p3 = 0
	p4 = Lj
	p5 = Lk
	p6 = Ll
	p7 = Lm
	p8 = Ln
	p9 = Lo
	qa = Lp
	qb = Lq
	qc = Lr
	qd = Ls
	qe = Lt
	qf = Lu
	qg = Lv
	qh = Lw
	goto ap
aq:
	bh = 0
	Lj = bh
	Lk = p1
	Ll = p2
	Lm = bh
	Ln = bh
	Lo = bh
	Lp = bh
	Lq = bh
	Lr = bh
	Ls = bh
	Lt = bh
	Lu = bh
	Lv = bh
	Lw = bh
	goto bD
bE:
	bg = 0
	p3 = d3
	p4 = bg
	p5 = oy
	p6 = ox
	p7 = bg
	p8 = bg
	p9 = bg
	qa = bg
	qb = bg
	qc = bg
	qd = bg
	qe = bg
	qf = bg
	qg = bg
	qh = bg
	goto ap
g:
	Lx = gw
	Ly = gx
	Lz = gy
	LA = gz
	LB = gA
	LC = gB
	LD = gC
	LE = gD
	LF = gE
	LG = gF
	LH = gG
	LI = gH
	LJ = gI
	LK = gJ
	LL = G
	LM = gK
	LN = gL
	LO = gM
	LP = gN
	LQ = gO
	LR = gP
	LS = gQ
	LT = gR
	LU = gS
	LV = gT
	LW = gU
	LX = gV
	LY = gW
	LZ = gX
	goto bC
bF:
	eS = 0
	gw = K2
	gx = K3
	gy = K4
	gz = eS
	gA = eS
	gB = eS
	gC = eS
	gD = eS
	gE = d
	gF = e
	gG = f
	gH = g
	gI = K5
	gJ = K6
	gK = eS
	gL = K7
	gM = K8
	gN = K9
	gO = La
	gP = Lb
	gQ = Lc
	gR = Ld
	gS = Le
	gT = Lf
	gU = Lg
	gV = Lh
	gW = Li
	gX = eS
	goto g
bG:
	a4 = 0
	K2 = a4
	K3 = a4
	K4 = KY
	K5 = KZ
	K6 = K0
	K7 = K1
	K8 = a4
	K9 = a4
	La = a4
	Lb = a4
	Lc = a4
	Ld = a4
	Le = a4
	Lf = a4
	Lg = a4
	Lh = a4
	Li = a4
	goto bF
bH:
	aC = 0
	gw = aC
	gx = aC
	gy = KV
	gz = aC
	gA = aC
	gB = aC
	gC = aC
	gD = aC
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = dK
	gK = aC
	gL = KW
	gM = KX
	gN = aC
	gO = aC
	gP = aC
	gQ = aC
	gR = aC
	gS = aC
	gT = aC
	gU = aC
	gV = aC
	gW = aC
	gX = aC
	goto g
bI:
	KV = 2162
	KW = kG
	KX = 0
	goto bH
ar:
	eR = 0
	gw = pM
	gx = pN
	gy = pO
	gz = eR
	gA = eR
	gB = eR
	gC = eR
	gD = eR
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = d4
	gK = eR
	gL = pP
	gM = pQ
	gN = pR
	gO = pS
	gP = pT
	gQ = pU
	gR = pV
	gS = pW
	gT = pX
	gU = pY
	gV = pZ
	gW = p0
	gX = eR
	goto g
as:
	pM = 0
	pN = py
	pO = pz
	pP = pA
	pQ = pB
	pR = pC
	pS = pD
	pT = pE
	pU = pF
	pV = pG
	pW = pH
	pX = pI
	pY = pJ
	pZ = pK
	p0 = pL
	goto ar
bJ:
	py = 0
	pz = KJ
	pA = KK
	pB = f9
	pC = KL
	pD = KM
	pE = KN
	pF = KO
	pG = KP
	pH = KQ
	pI = KR
	pJ = KS
	pK = KT
	pL = KU
	goto as
bK:
	cx = 0
	KJ = 2163
	KK = cx
	KL = cx
	KM = cx
	KN = cx
	KO = cx
	KP = cx
	KQ = cx
	KR = cx
	KS = cx
	KT = cx
	KU = cx
	goto bJ
bL:
	dU = 0
	py = KE
	pz = KF
	pA = KG
	pB = KH
	pC = KI
	pD = dU
	pE = dU
	pF = dU
	pG = dU
	pH = dU
	pI = dU
	pJ = dU
	pK = dU
	pL = dU
	goto as
bM:
	cU = 0
	KJ = 2164
	KK = cU
	KL = cU
	KM = cU
	KN = cU
	KO = cU
	KP = cU
	KQ = cU
	KR = cU
	KS = cU
	KT = cU
	KU = aR
	goto bJ
n:
	cw = 0
	pM = ib
	pN = cw
	pO = ic
	pP = cw
	pQ = id
	pR = cw
	pS = cw
	pT = cw
	pU = cw
	pV = cw
	pW = cw
	pX = cw
	pY = cw
	pZ = cw
	p0 = aR
	goto ar
bN:
	ib = kH
	ic = 2165
	id = f9
	goto n
bO:
	as = 0
	gw = as
	gx = as
	gy = 2167
	gz = as
	gA = as
	gB = as
	gC = as
	gD = as
	gE = d
	gF = e
	gG = f
	gH = g
	gI = cd
	gJ = hA
	gK = as
	gL = as
	gM = as
	gN = as
	gO = as
	gP = as
	gQ = as
	gR = as
	gS = as
	gT = as
	gU = as
	gV = as
	gW = as
	gX = as
	goto g
h:
	eQ = 0
	gw = gg
	gx = gh
	gy = gi
	gz = eQ
	gA = eQ
	gB = eQ
	gC = eQ
	gD = eQ
	gE = d
	gF = e
	gG = f
	gH = g
	gI = y
	gJ = H
	gK = eQ
	gL = gj
	gM = gk
	gN = gl
	gO = gm
	gP = gn
	gQ = gp
	gR = gq
	gS = gr
	gT = gs
	gU = gt
	gV = gu
	gW = gv
	gX = eQ
	goto g
o:
	gg = 0
	gh = hX
	gi = hY
	gj = hZ
	gk = h0
	gl = h1
	gm = h2
	gn = h3
	gp = h4
	gq = h5
	gr = h6
	gs = h7
	gt = h8
	gu = h9
	gv = ia
	goto h
at:
	hX = 0
	hY = pl
	hZ = pm
	h0 = pn
	h1 = po
	h2 = pp
	h3 = pq
	h4 = pr
	h5 = ps
	h6 = pt
	h7 = pu
	h8 = pv
	h9 = pw
	ia = px
	goto o
au:
	cv = 0
	pl = pj
	pm = pk
	pn = cv
	po = cv
	pp = cv
	pq = cv
	pr = cv
	ps = cv
	pt = cv
	pu = cv
	pv = cv
	pw = cv
	px = cv
	goto at
bP:
	bf = 0
	gg = d6
	gh = bf
	gi = oO
	gj = kG
	gk = bf
	gl = bf
	gm = bf
	gn = bf
	gp = bf
	gq = bf
	gr = bf
	gs = bf
	gt = bf
	gu = bf
	gv = bf
	goto h
bQ:
	be = 0
	hX = y
	hY = 2170
	hZ = be
	h0 = be
	h1 = be
	h2 = be
	h3 = be
	h4 = be
	h5 = be
	h6 = be
	h7 = be
	h8 = be
	h9 = be
	ia = be
	goto o
bR:
	cu = 0
	hX = d7
	hY = oT
	hZ = oS
	h0 = cu
	h1 = cu
	h2 = cu
	h3 = cu
	h4 = cu
	h5 = cu
	h6 = cu
	h7 = cu
	h8 = cu
	h9 = cu
	ia = cu
	goto o
bS:
	ct = 0
	pl = 2172
	pm = ct
	pn = ct
	po = ct
	pp = ct
	pq = ct
	pr = ct
	ps = ct
	pt = ct
	pu = ct
	pv = ct
	pw = ct
	px = y
	goto at
bT:
	cT = 0
	pl = oY
	pm = oX
	pn = cT
	po = cT
	pp = cT
	pq = cT
	pr = cT
	ps = cT
	pt = cT
	pu = cT
	pv = cT
	pw = cT
	px = d8
	goto at
bU:
	gg = y
	gh = 0
	gi = Kr
	gj = Ks
	gk = Kt
	gl = Ku
	gm = Kv
	gn = Kw
	gp = Kx
	gq = Ky
	gr = Kz
	gs = KA
	gt = KB
	gu = KC
	gv = KD
	goto h
bV:
	bd = 0
	Kr = 2174
	Ks = bd
	Kt = bd
	Ku = bd
	Kv = bd
	Kw = bd
	Kx = bd
	Ky = bd
	Kz = bd
	KA = bd
	KB = bd
	KC = bd
	KD = bd
	goto bU
bW:
	gw = J2
	gx = J3
	gy = J4
	gz = J5
	gA = J6
	gB = J7
	gC = J8
	gD = J9
	gE = Ka
	gF = Kb
	gG = Kc
	gH = I
	gI = w
	gJ = H
	gK = Kd
	gL = Ke
	gM = Kf
	gN = Kg
	gO = Kh
	gP = Ki
	gQ = Kj
	gR = Kk
	gS = Kl
	gT = Km
	gU = Kn
	gV = Ko
	gW = Kp
	gX = Kq
	goto g
bX:
	J2 = JE
	J3 = JF
	J4 = JG
	J5 = JH
	J6 = JI
	J7 = JJ
	J8 = JK
	J9 = JL
	Ka = JM
	Kb = JN
	Kc = J
	Kd = JO
	Ke = JP
	Kf = JQ
	Kg = JR
	Kh = JS
	Ki = JT
	Kj = JU
	Kk = JV
	Kl = JW
	Km = JX
	Kn = JY
	Ko = JZ
	Kp = J0
	Kq = J1
	goto bW
bY:
	eP = 0
	JE = Jq
	JF = Jr
	JG = 2178
	JH = eP
	JI = eP
	JJ = eP
	JK = eP
	JL = eP
	JM = d
	JN = e
	JO = eP
	JP = Js
	JQ = Jt
	JR = Ju
	JS = Jv
	JT = Jw
	JU = Jx
	JV = Jy
	JW = Jz
	JX = JA
	JY = JB
	JZ = JC
	J0 = JD
	J1 = eP
	goto bX
bZ:
	Jq = 0
	Jr = Jd
	Js = Je
	Jt = Jf
	Ju = Jg
	Jv = Jh
	Jw = Ji
	Jx = Jj
	Jy = Jk
	Jz = Jl
	JA = Jm
	JB = Jn
	JC = Jo
	JD = Jp
	goto bY
b0:
	I9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < I9 {
		goto b1
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Ja
	if Ja != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
b1:
	acG = Fn9628(m)
	a = m.M
	if acG != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I8
	Jb = m.G1
	if eK != 0 {
		goto fh
	}
	Jc = 18628
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Jb + Jc
	acH = m.G38
	acI = *(*int32)(unsafe.Add(a, uint32(acH)))
	acJ = m.Env.PyErr_Format(m, acI, Jb+37992, b+32)
	a = m.M
fg:
	cs = 0
	Jd = eK
	Je = 0
	Jf = cs
	Jg = cs
	Jh = cs
	Ji = cs
	Jj = cs
	Jk = cs
	Jl = cs
	Jm = cs
	Jn = cs
	Jo = cs
	Jp = cs
	goto bZ
b2:
	ax = 0
	JE = ax
	JF = ax
	JG = 2179
	JH = ax
	JI = ax
	JJ = ax
	JK = ax
	JL = ax
	JM = aA
	JN = aw
	JO = ax
	JP = kN
	JQ = ax
	JR = ax
	JS = ax
	JT = ax
	JU = ax
	JV = ax
	JW = ax
	JX = ax
	JY = ax
	JZ = ax
	J0 = ax
	J1 = ax
	goto bX
b3:
	eX = aJ
	eY = 2179
	eZ = 0
	e0 = h
	e1 = aA
	e2 = aw
	e3 = J
	e4 = I
	e5 = w
	e6 = H
	e7 = G
	e8 = F
	e9 = E
	fa = A
	fb = at
	fc = D
	fd = B
	fe = c
	ff = C
	goto f
b4:
	kZ = bc
	k0 = aJ
	k1 = 2180
	k2 = 0
	k3 = aA
	k4 = aw
	k5 = J
	k6 = I
	k7 = w
	k8 = H
	k9 = G
	la = F
	lb = E
	lc = A
	ld = at
	le = D
	goto t
b5:
	I7 = 0
	bk = b
	bl = IW
	bm = bc
	aT = aJ
	bn = t
	bo = 2184
	bp = IX
	bq = IY
	br = IZ
	bs = I0
	bt = I1
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = I2
	bM = I7
	bN = I7
	bO = I3
	bP = I4
	bQ = I5
	bR = ed
	bS = dQ
	bT = cS
	bU = cn
	bV = cm
	bW = I6
	goto b
b6:
	IW = IM
	IX = IN
	IY = IO
	IZ = IP
	I0 = IQ
	I1 = IR
	I2 = IS
	I3 = 0
	I4 = IT
	I5 = IU
	I6 = IV
	goto b5
b7:
	IM = ID
	IN = IE
	IO = IF
	IP = IG
	IQ = IH
	IR = II
	IS = IJ
	IT = 0
	IU = IK
	IV = IL
	goto b6
b8:
	dT = 0
	ID = dT
	IE = dT
	IF = dT
	IG = dT
	IH = dT
	II = dT
	IJ = dT
	IK = dT
	IL = dT
	goto b7
b9:
	em = 0
	ID = em
	IE = em
	IF = em
	IG = em
	IH = em
	II = em
	IJ = em
	IK = dR
	IL = em
	goto b7
ca:
	el = 0
	IM = el
	IN = el
	IO = el
	IP = el
	IQ = el
	IR = el
	IS = el
	IT = ef
	IU = dR
	IV = el
	goto b6
cb:
	cr = 0
	qY = b
	qZ = Id
	q0 = Ie
	q1 = t
	q2 = If
	q3 = Ig
	q4 = Ih
	q5 = Ii
	q6 = Ij
	q7 = Ik
	q8 = Il
	q9 = Im
	ra = In
	rb = Io
	rc = Ip
	rd = Iq
	re = Ir
	rf = Is
	rg = It
	rh = Iu
	ri = Iv
	rj = Iw
	rk = Ix
	rl = Iy
	rm = Iz
	rn = IA
	ro = IB
	rp = cr
	rq = cr
	rr = cr
	rs = cr
	rt = cr
	ru = cr
	rv = cr
	rw = cr
	rx = cr
	ry = cr
	rz = cr
	rA = IC
	goto bk
cc:
	Id = HO
	Ie = 0
	If = HP
	Ig = HQ
	Ih = HR
	Ii = HS
	Ij = HT
	Ik = HU
	Il = HV
	Im = HW
	In = HX
	Io = HY
	Ip = HZ
	Iq = H0
	Ir = H1
	Is = H2
	It = H3
	Iu = H4
	Iv = H5
	Iw = H6
	Ix = H7
	Iy = H8
	Iz = H9
	IA = Ia
	IB = Ib
	IC = Ic
	goto cb
cd:
	pi = 0
	HO = pi
	HP = Hs
	HQ = pi
	HR = Ht
	HS = Hu
	HT = Hv
	HU = Hw
	HV = Hx
	HW = Hy
	HX = Hz
	HY = HA
	HZ = HB
	H0 = HC
	H1 = HD
	H2 = HE
	H3 = HF
	H4 = HG
	H5 = HH
	H6 = HI
	H7 = HJ
	H8 = HK
	H9 = HL
	Ia = HM
	Ib = pi
	Ic = HN
	goto cc
ce:
	kV = 0
	Hs = Hp
	Ht = kV
	Hu = kV
	Hv = kV
	Hw = Hq
	Hx = Hr
	Hy = aA
	Hz = aw
	HA = J
	HB = I
	HC = w
	HD = H
	HE = G
	HF = F
	HG = E
	HH = A
	HI = at
	HJ = D
	HK = C
	HL = c
	HM = B
	HN = kV
	goto cd
c:
	Hp = ej
	Hq = ek
	Hr = eO
	goto ce
cf:
	PI = GY
	PJ = GZ
	PK = G2
	PL = G3
	PM = G4
	PN = G6
	PO = G7
	PP = G8
	PQ = G9
	PR = Ha
	PS = Hb
	PT = Hc
	PU = Hd
	PV = He
	PW = Hf
	PX = Hg
	PY = Hh
	PZ = Hi
	P0 = Hj
	P1 = Hk
	P2 = Hl
	P3 = 0
	P4 = Hm
	P5 = Hn
	P6 = Ho
	goto bq
cg:
	GY = GB
	GZ = GC
	G2 = 0
	G3 = GD
	G4 = GE
	G6 = GF
	G7 = GG
	G8 = GH
	G9 = GI
	Ha = GJ
	Hb = GK
	Hc = GL
	Hd = GM
	He = GN
	Hf = GO
	Hg = GP
	Hh = GQ
	Hi = GR
	Hj = GS
	Hk = GT
	Hl = GU
	Hm = GV
	Hn = GW
	Ho = GX
	goto cf
ch:
	GB = Gf
	GC = Gg
	GD = Gh
	GE = Gi
	GF = Gj
	GG = Gk
	GH = Gl
	GI = Gm
	GJ = Gn
	GK = Go
	GL = Gp
	GM = Gq
	GN = Gr
	GO = Gs
	GP = Gt
	GQ = Gu
	GR = Gv
	GS = Gw
	GT = Gx
	GU = Gy
	GV = Gz
	GW = GA
	GX = 0
	goto cg
ci:
	if 1073741823 < ni {
		gZ = kc
		kf = kd
		B = ke
		goto W
	}
	sb = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = sb
	if sb != 0 {
		gZ = kc
		kf = kd
		B = ke
		goto W
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	gZ = kc
	kf = kd
	B = ke
	goto W
e4:
	r8 = 2137
	r9 = 0
	kb = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if kb != 0 {
		goto fj
	}
	ay = 0
	Gf = aU
	Gg = r8
	Gh = ay
	Gi = ay
	Gj = ay
	Gk = ay
	Gl = ay
	Gm = ay
	Gn = ay
	Go = ay
	Gp = ay
	Gq = ay
	Gr = ay
	Gs = ay
	Gt = ay
	Gu = ay
	Gv = ay
	Gw = ay
	Gx = ay
	Gy = ay
	Gz = r9
	GA = ay
	goto ch
e5:
	r6 = r5 + 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = r6
	r7 = 0
	ni = r6
	kc = r7
	kd = r7
	ke = aU
	goto ci
fj:
	Ub = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(Ub)+112))
	if sa == 0 {
		aK = 0
		eX = aU
		eY = r8
		eZ = aK
		e0 = aK
		e1 = aK
		e2 = aK
		e3 = aK
		e4 = aK
		e5 = aK
		e6 = aK
		e7 = aK
		e8 = aK
		e9 = aK
		fa = aK
		fb = aK
		fc = aK
		fd = kb
		fe = r9
		ff = aK
		goto f
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(aU)))
	ni = Uc
	kc = sa
	kd = -1
	ke = kb
	goto ci
r:
	sj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < sj {
		goto cj
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = sk
	if sk != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cj:
	Uj = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[189])))
	Uk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(Uk)+72))
	if sm == 0 {
		goto fk
	}
	Ul = m.T0[sm].(func(*base.Module, int32, int32) int32)(m, l0, sl)
	a = m.M
	bX = Ul
fl:
	if bX != 0 {
		goto fm
	}
	ss = 0
fn:
	fQ = 0
	K = b
	L = fQ
	N = t
	O = 2192
	P = ss
	Q = fQ
	R = fQ
	S = fQ
	T = fQ
	U = fQ
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
e6:
	sh = m.T0[gZ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if sh != 0 {
		kx = dz
		c = sh
		goto e8
	}
	si = m.Env.PyErr_Occurred(m)
	a = m.M
	if si == 0 {
		goto r
	}
	Ug = m.G37
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)))
	Ui = Fn9507(m, si, Uh)
	a = m.M
	if Ui != 0 {
		goto fo
	}
	an = 0
	cV = b
	cW = an
	cX = an
	cY = t
	cZ = 2137
	c0 = an
	c1 = an
	c2 = an
	c3 = an
	c4 = an
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = B
	dl = an
	dm = an
	dn = an
	do = an
	dp = an
	dq = an
	dr = an
	ds = an
	dt = an
	du = an
	dv = an
	dw = an
	dx = an
	dy = an
	goto e
bh:
	*(*int32)(unsafe.Add(a, uint32(nl))) = sg + 1
	nm = nl
	goto bi
e7:
	if sd <= dz {
		goto r
	}
	nk = *(*int32)(unsafe.Add(a, uint32(B+16+dz<<2)))
	sf = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < sf {
		nm = nk
		goto bi
	}
	sg = sf
	nl = nk
	goto bh
fo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
fk:
	Um = m.Env.PyObject_GetAttr(m, l0, sl)
	a = m.M
	bX = Um
	goto fl
fp:
	Up = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[187])))
	Uq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	su = *(*int32)(unsafe.Add(a, uint32(Uq)+72))
	if su == 0 {
		goto fq
	}
	Ur = m.T0[su].(func(*base.Module, int32, int32) int32)(m, l0, st)
	a = m.M
	en = Ur
fr:
	if en != 0 {
		goto fs
	}
	x1 = 2194
	x2 = kh
ft:
	hn = 0
	K = b
	L = hn
	N = t
	O = x1
	P = x2
	Q = hn
	R = hn
	S = hn
	T = hn
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fm:
	sn = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sn {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = sn + 1
fu:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	u = m.Env.PyObject_VectorcallMethod(m, Uo, b+48, int32(-2147483647), kh)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < so {
		goto av
	}
	nn = so + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = nn
	if nn != 0 {
		sq = nn
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sp {
		goto av
	}
	sq = sp
fv:
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sr
	if sr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
av:
	if u != 0 {
		goto fp
	}
	ss = kh
	goto fn
fq:
	Us = m.Env.PyObject_GetAttr(m, l0, st)
	a = m.M
	en = Us
	goto fr
fs:
	dA = m.Env.PyObject_Size(m, en)
	a = m.M
	if dA != -1 {
		goto fw
	}
	sA = 2194
	sB = en
	sC = 0
fx:
	az = 0
	cV = b
	cW = az
	cX = az
	cY = t
	cZ = sA
	c0 = az
	c1 = az
	c2 = az
	c3 = az
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = sB
	dl = az
	dm = sC
	dn = az
	do = az
	dp = az
	dq = az
	dr = az
	ds = az
	dt = az
	du = az
	dv = az
	dw = az
	dx = az
	dy = az
	goto e
fy:
	sD = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sD {
		goto ck
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sE
	if sE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
ck:
	Ux = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[191])))
	Uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sG = *(*int32)(unsafe.Add(a, uint32(Uy)+72))
	if sG == 0 {
		goto fz
	}
	Uz = m.T0[sG].(func(*base.Module, int32, int32) int32)(m, l0, sF)
	a = m.M
	v = Uz
fA:
	sH = 0
	if v != 0 {
		goto fB
	}
	ki = 0
	K = b
	L = ki
	N = t
	O = 2196
	P = sH
	Q = ki
	R = ki
	S = ki
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fw:
	sv = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sv {
		goto cl
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sw
	if sw != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cl:
	Ut = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[191])))
	Uu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(Uu)+72))
	if sy == 0 {
		goto fC
	}
	Uv = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, l0, sx)
	a = m.M
	eo = Uv
fD:
	if eo != 0 {
		goto fE
	}
	x1 = 2195
	x2 = 0
	goto ft
fC:
	Uw = m.Env.PyObject_GetAttr(m, l0, sx)
	a = m.M
	eo = Uw
	goto fD
fE:
	sz = 0
	x = Fn9665(m, u, eo, sz)
	a = m.M
	if x != 0 {
		goto fy
	}
	sA = 2195
	sB = eo
	sC = sz
	goto fx
fz:
	UA = m.Env.PyObject_GetAttr(m, l0, sF)
	a = m.M
	v = UA
	goto fA
fB:
	UB = m.G5
	sI = *(*int32)(unsafe.Add(a, uint32(UB)))
	if 1073741823 < sI {
		goto fF
	}
	UC = m.G5
	*(*int32)(unsafe.Add(a, uint32(UC))) = sI + 1
fF:
	UD = m.G5
	ep = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if ep != 0 {
		goto fG
	}
	ev = 2198
	ew = sH
	ex = UD
i:
	x0 = 0
	K = b
	L = x0
	N = t
	O = ev
	P = ew
	Q = x0
	R = ex
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
fG:
	sJ = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[192])))
	no = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[193])))
	UF = *(*int32)(unsafe.Add(a, uint32(no)+12))
	g0 = m.Env.X_PyDict_GetItem_KnownHash(m, UE, no, UF)
	a = m.M
	if g0 == 0 {
		goto fH
	}
	sK = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < sK {
		eq = g0
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = sK + 1
	eq = g0
cm:
	sN = 0
	sO = Fn9693(m, ep, eq)
	a = m.M
	UL = m.G5
	if sN <= sO {
		goto fI
	}
	Pk = ep
	Pl = 2198
	Pm = sN
	Pn = UL
	Po = v
	Pp = x
	Pq = u
	Pr = h
	Ps = d
	Pt = e
	Pu = f
	Pv = g
	Pw = l
	Px = n
	Py = i
	Pz = j
	PA = k
	PB = o
	PC = p
	PD = q
	PE = eq
	PF = s
	PG = r
	goto br
cn:
	Gf = xX
	Gg = xY
	Gh = 0
	Gi = xZ
	Gj = v
	Gk = x
	Gl = u
	Gm = h
	Gn = d
	Go = e
	Gp = f
	Gq = g
	Gr = l
	Gs = n
	Gt = i
	Gu = j
	Gv = k
	Gw = o
	Gx = p
	Gy = q
	Gz = s
	GA = r
	goto ch
co:
	xX = ep
	xY = 2198
	xZ = xW
	goto cn
fH:
	sL = m.Env.PyErr_Occurred(m)
	a = m.M
	if sL == 0 {
		goto fJ
	}
	UG = m.G15
	UH = *(*int32)(unsafe.Add(a, uint32(UG)))
	UI = m.G5
	UJ = m.Env.PyErr_GivenExceptionMatches(m, sL, UH)
	a = m.M
	if UJ == 0 {
		xW = UI
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fJ:
	UK = m.G5
	sM = Fn9486(m, no)
	a = m.M
	if sM == 0 {
		xW = UK
		goto co
	}
	eq = sM
	goto cm
fI:
	sP = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sP {
		goto cp
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sQ
	if sQ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cp:
	sR = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sR {
		goto cq
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sS
	if sS != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cq:
	if sO == 0 {
		goto fK
	}
	UM = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[194])))
	sT = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < sT {
		kj = np
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = sT + 1
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[194])))
	kj = UO
fL:
	UP = m.G5
	sU = *(*int32)(unsafe.Add(a, uint32(UP)))
	if 1073741823 < sU {
		z = kj
		goto j
	}
	UQ = m.G5
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(UQ))) = sV
	if sV == 0 {
		nt = kj
		goto aw
	}
	z = kj
j:
	tf = 0
	tg = m.G5
	if z != tg {
		goto fM
	}
	hf = dA
	ao = 0
	ap = tg
	al = v
	am = x
	aq = tf
ax:
	vw = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[192])))
	nR = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[195])))
	WI = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	hg = m.Env.X_PyDict_GetItem_KnownHash(m, WH, nR, WI)
	a = m.M
	if hg == 0 {
		goto fN
	}
	vx = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < vx {
		dG = hg
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = vx + 1
	dG = hg
cr:
	WM = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[196])))
	WN = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(WN)+72))
	if vB == 0 {
		goto fO
	}
	WO = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, dG, vA)
	a = m.M
	aQ = WO
fP:
	if aQ != 0 {
		goto fQ
	}
	vC = 2223
	vD = 0
	vE = ap
	vF = al
	vG = am
	vH = aq
	vI = dG
	vJ = ao
fR:
	nS = 0
	mn = b
	mo = t
	mp = vC
	mq = vD
	mr = vE
	ms = vF
	mt = vG
	mu = u
	mv = h
	mw = d
	mx = e
	my = f
	mz = g
	mA = l
	mB = n
	mC = i
	mD = j
	mE = k
	mF = o
	mG = p
	mH = q
	mI = r
	mJ = s
	mK = vH
	mL = nS
	mM = nS
	mN = nS
	mO = vI
	mP = vJ
	goto fd
cs:
	ev = 2200
	ew = 0
	ex = xV
	goto i
ct:
	aG = 0
	cV = b
	cW = aG
	cX = aG
	cY = t
	cZ = xR
	c0 = aG
	c1 = xS
	c2 = v
	c3 = x
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = xT
	dl = aG
	dm = xU
	dn = aG
	do = aG
	dp = aG
	dq = aG
	dr = aG
	ds = aG
	dt = aG
	du = aG
	dv = aG
	dw = aG
	dx = aG
	dy = aG
	goto e
ay:
	ev = 2209
	ew = n2
	ex = z
	goto i
cu:
	xX = aM
	xY = 2210
	xZ = z
	goto cn
cv:
	aF = 0
	bk = b
	bl = aF
	bm = aF
	aT = aM
	bn = t
	bo = 2210
	bp = aF
	bq = aF
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aF
	bJ = s
	bK = r
	bL = aF
	bM = aF
	bN = bZ
	bO = aF
	bP = aF
	bQ = aF
	bR = aF
	bS = aF
	bT = aF
	bU = aF
	bV = aF
	bW = aF
	goto b
cw:
	aN = 0
	bk = b
	bl = aN
	bm = aN
	aT = aM
	bn = t
	bo = 2211
	bp = aN
	bq = aN
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aN
	bJ = s
	bK = r
	bL = aN
	bM = cA
	bN = bZ
	bO = aN
	bP = aN
	bQ = aN
	bR = aN
	bS = aN
	bT = aN
	bU = aN
	bV = aN
	bW = aN
	goto b
cx:
	K = b
	L = 0
	N = t
	O = 2215
	P = xQ
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
az:
	K = b
	L = aq
	N = t
	O = 2223
	P = 0
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
cy:
	GY = aQ
	GZ = 2223
	G2 = 0
	G3 = ao
	G4 = ap
	G6 = al
	G7 = am
	G8 = u
	G9 = h
	Ha = d
	Hb = e
	Hc = f
	Hd = g
	He = l
	Hf = n
	Hg = i
	Hh = j
	Hi = k
	Hj = o
	Hk = p
	Hl = q
	Hm = s
	Hn = r
	Ho = aq
	goto cf
cz:
	RD = b
	RE = xx
	RF = xy
	RG = xz
	RH = t
	RI = xA
	RJ = xB
	RK = xC
	RL = xD
	RM = xE
	RN = xF
	RO = u
	RP = h
	RQ = d
	RR = e
	RS = f
	RT = g
	RU = l
	RV = n
	RW = i
	RX = j
	RY = k
	RZ = o
	R0 = p
	R1 = q
	R2 = xG
	R3 = s
	R4 = r
	R5 = xH
	R6 = xI
	R7 = 0
	R8 = xJ
	R9 = xK
	Sa = xL
	Sb = xM
	Sc = xN
	Sd = xO
	Se = xP
	goto bm
cA:
	cC = 0
	xx = cC
	xy = cC
	xz = xo
	xA = xp
	xB = xq
	xC = xr
	xD = xs
	xE = xt
	xF = xu
	xG = cC
	xH = xv
	xI = xw
	xJ = cC
	xK = cC
	xL = cC
	xM = cC
	xN = cC
	xO = cC
	xP = cC
	goto cz
fQ:
	vK = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < vK {
		goto cB
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = vL
	if vL != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cB:
	vM = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[192])))
	nT = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[197])))
	WR = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	hh = m.Env.X_PyDict_GetItem_KnownHash(m, WQ, nT, WR)
	a = m.M
	if hh == 0 {
		goto fS
	}
	vN = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < vN {
		cB = hh
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = vN + 1
	cB = hh
cC:
	vQ = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[192])))
	nU = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[198])))
	WW = *(*int32)(unsafe.Add(a, uint32(nU)+12))
	hi = m.Env.X_PyDict_GetItem_KnownHash(m, WV, nU, WW)
	a = m.M
	if hi == 0 {
		goto fT
	}
	vR = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < vR {
		dH = hi
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = vR + 1
	dH = hi
cD:
	vU = 2224
	nV = 0
	et = m.Env.PyLong_FromSsize_t(m, hf)
	a = m.M
	if et != 0 {
		goto fU
	}
	dI = 0
	xx = dI
	xy = dI
	xz = aQ
	xA = vU
	xB = nV
	xC = ao
	xD = ap
	xE = al
	xF = am
	xG = dI
	xH = aq
	xI = cB
	xJ = dH
	xK = dI
	xL = dI
	xM = dI
	xN = dI
	xO = dI
	xP = dI
	goto cz
aw:
	Ve = m.G5
	m.Env.X_Py_Dealloc(m, Ve)
	a = m.M
	z = nt
	goto j
fK:
	sW = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[192])))
	nq = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[199])))
	US = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	g1 = m.Env.X_PyDict_GetItem_KnownHash(m, UR, nq, US)
	a = m.M
	if g1 == 0 {
		goto fV
	}
	sX = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < sX {
		er = g1
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = sX + 1
	er = g1
cE:
	s0 = 0
	s1 = Fn9677(m, v, er)
	a = m.M
	UY = m.G5
	if s0 <= s1 {
		goto fW
	}
	xR = 2200
	xS = UY
	xT = er
	xU = s0
	goto ct
fV:
	sY = m.Env.PyErr_Occurred(m)
	a = m.M
	if sY == 0 {
		goto fX
	}
	UT = m.G15
	UU = *(*int32)(unsafe.Add(a, uint32(UT)))
	UV = m.G5
	UW = m.Env.PyErr_GivenExceptionMatches(m, sY, UU)
	a = m.M
	if UW == 0 {
		xV = UV
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fX:
	UX = m.G5
	sZ = Fn9486(m, nq)
	a = m.M
	if sZ == 0 {
		xV = UX
		goto cs
	}
	er = sZ
	goto cE
fW:
	s2 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < s2 {
		goto cF
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = s3
	if s3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cF:
	if s1 == 0 {
		goto fY
	}
	UZ = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[200])))
	s4 = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < s4 {
		kk = nr
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(nr))) = s4 + 1
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[200])))
	kk = U1
fZ:
	U2 = m.G5
	s5 = *(*int32)(unsafe.Add(a, uint32(U2)))
	if 1073741823 < s5 {
		z = kk
		goto j
	}
	U3 = m.G5
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(U3))) = s6
	if s6 == 0 {
		nt = kk
		goto aw
	}
	z = kk
	goto j
fY:
	U4 = m.G1
	U5 = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[199])))
	U6 = m.G5
	fR = Fn9465(m, U5)
	a = m.M
	if fR == 0 {
		ev = 2202
		ew = 0
		ex = U6
		goto i
	}
	s7 = 0
	s8 = Fn9677(m, x, fR)
	a = m.M
	U7 = m.G5
	if !(s7 <= s8) {
		xR = 2202
		xS = U7
		xT = fR
		xU = s7
		goto ct
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < s9 {
		goto cG
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = ta
	if ta != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
cG:
	U8 = m.G5
	if s8 == 0 {
		tb = 0
		hf = dA
		ao = tb
		ap = U8
		al = v
		am = x
		aq = tb
		goto ax
	}
	U9 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[201])))
	tc = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < tc {
		kl = ns
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(ns))) = tc + 1
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[201])))
	kl = Vb
f0:
	Vc = m.G5
	td = *(*int32)(unsafe.Add(a, uint32(Vc)))
	if 1073741823 < td {
		z = kl
		goto j
	}
	Vd = m.G5
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(Vd))) = te
	if te != 0 {
		z = kl
		goto j
	}
	nt = kl
	goto aw
fM:
	Vf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Vf == 0 {
		hf = dA
		ao = 0
		ap = z
		al = v
		am = x
		aq = tf
		goto ax
	}
	Vg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[202])))
	Vh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(Vh)+72))
	if ti == 0 {
		goto f1
	}
	Vi = m.T0[ti].(func(*base.Module, int32, int32) int32)(m, l0, th)
	a = m.M
	bY = Vi
f2:
	km = 0
	if bY != 0 {
		goto f3
	}
	ev = 2206
	ew = km
	ex = z
	goto i
f1:
	Vj = m.Env.PyObject_GetAttr(m, l0, th)
	a = m.M
	bY = Vj
	goto f2
f3:
	Vk = m.G11
	if bY == Vk {
		goto cH
	}
	Vl = m.G12
	if bY == Vl {
		goto cH
	}
	Vm = m.G5
	if bY != Vm {
		goto f4
	}
cH:
	Vn = m.G11
	tl = base.B2i32(bY == Vn)
f5:
	tm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tm {
		goto cI
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = tn
	if tn != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cI:
	if tl != 0 {
		goto f6
	}
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[203])))
	dB = Fn9465(m, Vp)
	a = m.M
	if dB != 0 {
		goto f7
	}
	ev = 2207
	ew = km
	ex = z
	goto i
f4:
	tj = 0
	tk = m.Env.PyObject_IsTrue(m, bY)
	a = m.M
	if tj <= tk {
		tl = tk
		goto f5
	}
	Hs = 2206
	Ht = z
	Hu = v
	Hv = x
	Hw = u
	Hx = h
	Hy = d
	Hz = e
	HA = f
	HB = g
	HC = l
	HD = n
	HE = i
	HF = j
	HG = k
	HH = o
	HI = p
	HJ = q
	HK = r
	HL = s
	HM = bY
	HN = tj
	goto cd
f6:
	tE = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[192])))
	nx = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[195])))
	Vy = *(*int32)(unsafe.Add(a, uint32(nx)+12))
	g4 = m.Env.X_PyDict_GetItem_KnownHash(m, Vx, nx, Vy)
	a = m.M
	if g4 == 0 {
		goto f8
	}
	tF = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < tF {
		dC = g4
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = tF + 1
	dC = g4
cJ:
	VC = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[196])))
	VD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	tJ = *(*int32)(unsafe.Add(a, uint32(VD)+72))
	if tJ == 0 {
		goto f9
	}
	VE = m.T0[tJ].(func(*base.Module, int32, int32) int32)(m, dC, tI)
	a = m.M
	aM = VE
ga:
	if aM != 0 {
		goto gb
	}
	g5 = 0
	mQ = b
	mR = t
	mS = 2209
	mT = g5
	mU = z
	mV = v
	mW = x
	mX = u
	mY = h
	mZ = d
	m0 = e
	m1 = f
	m2 = g
	m3 = l
	m4 = n
	m5 = i
	m6 = j
	m7 = k
	m8 = o
	m9 = p
	na = q
	nb = r
	nc = s
	nd = g5
	ne = g5
	nf = g5
	ng = dC
	nh = g5
	goto fe
f7:
	Vq = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[204])))
	Vr = m.G5
	if to != Vr {
		goto gc
	}
	Vs = m.G5
	Vt = m.Env.PyNumber_Add(m, z, Vs)
	a = m.M
	fS = Vt
gd:
	if fS != 0 {
		goto ge
	}
	aE = 0
	lJ = b
	lK = dB
	lL = aE
	lM = t
	lN = 2207
	lO = aE
	lP = z
	lQ = v
	lR = x
	lS = u
	lT = h
	lU = d
	lV = e
	lW = f
	lX = g
	lY = l
	lZ = n
	l1 = i
	l2 = j
	l3 = k
	l4 = o
	l5 = p
	l6 = q
	l7 = r
	l8 = s
	l9 = aE
	ma = aE
	mb = aE
	mc = aE
	md = aE
	me = aE
	mf = aE
	mg = aE
	mh = aE
	mi = aE
	mj = aE
	mk = aE
	ml = aE
	mm = aE
	goto fc
gc:
	Vu = m.Env.PyUnicode_Concat(m, z, to)
	a = m.M
	fS = Vu
	goto gd
ge:
	Vv = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	Vw = m.G28
	if Vv == Vw {
		goto gf
	}
	g2 = dB
	tt = -2147483647
	nw = 0
	tu = sc
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS
	g3 = Fn9476(m, g2, tu, tt)
	a = m.M
	Fn9445(m, nw)
	a = m.M
	tv = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < tv {
		goto cK
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = tw
	if tw != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cK:
	tx = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < tx {
		goto cL
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = ty
	if ty != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
cL:
	tz = 2207
	if g3 != 0 {
		goto gh
	}
	ev = tz
	ew = 0
	ex = z
	goto i
gf:
	nu = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	nv = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	tp = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < tp {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(nv))) = tp + 1
gi:
	tq = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < tq {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(nu))) = tq + 1
gj:
	tr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < tr {
		goto cM
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ts
	if ts != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cM:
	g2 = nu
	tt = 2
	nw = nv
	tu = b + 48
	goto gg
gh:
	kn = 0
	Fn9517(m, g3, kn, kn, kn)
	a = m.M
	tA = *(*int32)(unsafe.Add(a, uint32(g3)))
	if !(tA <= 1073741823) {
		tB = 0
		K = b
		L = kn
		N = t
		O = tz
		P = tB
		Q = tB
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	tC = tA + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = tC
	fT = 0
	tD = 2207
	if tC != 0 {
		K = b
		L = fT
		N = t
		O = tD
		P = fT
		Q = fT
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	SM = b
	SN = t
	SO = tD
	SP = fT
	SQ = z
	SR = v
	SS = x
	ST = u
	SU = h
	SV = d
	SW = e
	SX = f
	SY = g
	SZ = l
	S0 = n
	S1 = i
	S2 = j
	S3 = k
	S4 = o
	S5 = p
	S6 = q
	S7 = r
	S8 = s
	S9 = fT
	Ta = g3
	Tb = fT
	goto ff
f8:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG == 0 {
		goto gk
	}
	Vz = m.G15
	VA = *(*int32)(unsafe.Add(a, uint32(Vz)))
	VB = m.Env.PyErr_GivenExceptionMatches(m, tG, VA)
	a = m.M
	if VB == 0 {
		n2 = km
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	tH = Fn9486(m, nx)
	a = m.M
	if tH == 0 {
		n2 = km
		goto ay
	}
	dC = tH
	goto cJ
f9:
	VF = m.Env.PyObject_GetAttr(m, dC, tI)
	a = m.M
	aM = VF
	goto ga
gb:
	tK = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < tK {
		goto cN
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tL
	if tL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cN:
	tM = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[192])))
	ny = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[205])))
	VH = *(*int32)(unsafe.Add(a, uint32(ny)+12))
	g6 = m.Env.X_PyDict_GetItem_KnownHash(m, VG, ny, VH)
	a = m.M
	if g6 == 0 {
		goto gl
	}
	tN = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < tN {
		bZ = g6
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = tN + 1
	bZ = g6
cO:
	tQ = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[192])))
	nz = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[206])))
	VM = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	g7 = m.Env.X_PyDict_GetItem_KnownHash(m, VL, nz, VM)
	a = m.M
	if g7 == 0 {
		goto gm
	}
	tR = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < tR {
		cA = g7
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = tR + 1
	cA = g7
cP:
	tU = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[192])))
	nA = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[207])))
	VR = *(*int32)(unsafe.Add(a, uint32(nA)+12))
	g8 = m.Env.X_PyDict_GetItem_KnownHash(m, VQ, nA, VR)
	a = m.M
	if g8 == 0 {
		goto gn
	}
	tV = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < tV {
		aO = g8
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = tV + 1
	aO = g8
cQ:
	tY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	VV = m.G26
	VW = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[208])))
	if tY != VV {
		goto gp
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if nB&1 == 0 {
		goto gq
	}
	VX = m.Env.PyLong_FromLong(m, int32(-12))
	a = m.M
	a5 = VX
p:
	nC = 2211
	if a5 != 0 {
		goto gr
	}
	aP = 0
	bk = b
	bl = aP
	bm = aP
	aT = aM
	bn = t
	bo = nC
	bp = aP
	bq = aP
	br = z
	bs = v
	bt = x
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = aP
	bJ = s
	bK = r
	bL = aP
	bM = cA
	bN = bZ
	bO = aO
	bP = aP
	bQ = aP
	bR = aP
	bS = aP
	bT = aP
	bU = aP
	bV = aP
	bW = aP
	goto b
gl:
	tO = m.Env.PyErr_Occurred(m)
	a = m.M
	if tO == 0 {
		goto gs
	}
	VI = m.G15
	VJ = *(*int32)(unsafe.Add(a, uint32(VI)))
	VK = m.Env.PyErr_GivenExceptionMatches(m, tO, VJ)
	a = m.M
	if VK == 0 {
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gs:
	tP = Fn9486(m, ny)
	a = m.M
	if tP == 0 {
		goto cu
	}
	bZ = tP
	goto cO
gm:
	tS = m.Env.PyErr_Occurred(m)
	a = m.M
	if tS == 0 {
		goto gt
	}
	VN = m.G15
	VO = *(*int32)(unsafe.Add(a, uint32(VN)))
	VP = m.Env.PyErr_GivenExceptionMatches(m, tS, VO)
	a = m.M
	if VP == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gt:
	tT = Fn9486(m, nz)
	a = m.M
	if tT == 0 {
		goto cv
	}
	cA = tT
	goto cP
gn:
	tW = m.Env.PyErr_Occurred(m)
	a = m.M
	if tW == 0 {
		goto gu
	}
	VS = m.G15
	VT = *(*int32)(unsafe.Add(a, uint32(VS)))
	VU = m.Env.PyErr_GivenExceptionMatches(m, tW, VT)
	a = m.M
	if VU == 0 {
		goto cw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gu:
	tX = Fn9486(m, nA)
	a = m.M
	if tX == 0 {
		goto cw
	}
	aO = tX
	goto cQ
gv:
	t2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if t0 != 0 {
		goto gw
	}
	t3 = t2
gx:
	V6 = m.Env.PyLong_FromLong(m, t3+-12)
	a = m.M
	a5 = V6
	goto p
gp:
	V3 = m.G27
	if tY != V3 {
		goto gy
	}
	acQ = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	V4 = m.Env.PyFloat_FromDouble(m, base.F64_add(acQ, float64(-12)))
	a = m.M
	a5 = V4
	goto p
gq:
	t0 = nB & 2
	t1 = int32(uint32(nB) >> 3)
	if t1 == 1 {
		goto gv
	}
	if t1 != 2 {
		goto gz
	}
	acK = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+16)))
	acL = int64(*(*uint32)(unsafe.Add(a, uint32(aO)+12)))
	TX = acK<<30 | acL
	if t0 != 0 {
		goto gA
	}
	TY = TX
gB:
	VY = m.Env.PyLong_FromLongLong(m, TY+-12)
	a = m.M
	a5 = VY
	goto p
gz:
	VZ = m.G26
	V0 = *(*int32)(unsafe.Add(a, uint32(VZ)+48))
	V1 = *(*int32)(unsafe.Add(a, uint32(V0)+4))
	V2 = m.T0[V1].(func(*base.Module, int32, int32) int32)(m, aO, tZ)
	a = m.M
	a5 = V2
	goto p
gA:
	TY = 0 - TX
	goto gB
gy:
	V5 = m.Env.PyNumber_Subtract(m, aO, tZ)
	a = m.M
	a5 = V5
	goto p
gw:
	t3 = 0 - t2
	goto gx
gr:
	t4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < t4 {
		goto cR
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = t5
	if t5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cR:
	t6 = 0
	fU = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if fU == 0 {
		aV = 0
		bk = b
		bl = aV
		bm = aV
		aT = aM
		bn = t
		bo = nC
		bp = aV
		bq = t6
		br = z
		bs = v
		bt = x
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = aV
		bJ = s
		bK = r
		bL = aV
		bM = cA
		bN = bZ
		bO = aV
		bP = a5
		bQ = aV
		bR = aV
		bS = aV
		bT = aV
		bU = aV
		bV = aV
		bW = aV
		goto b
	}
	g9 = m.Env.PyLong_FromSsize_t(m, dA)
	a = m.M
	if g9 == 0 {
		a6 = 0
		bk = b
		bl = a6
		bm = a6
		aT = aM
		bn = t
		bo = nC
		bp = a6
		bq = t6
		br = z
		bs = v
		bt = x
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = a6
		bJ = s
		bK = r
		bL = a6
		bM = cA
		bN = bZ
		bO = fU
		bP = a5
		bQ = a6
		bR = a6
		bS = a6
		bT = a6
		bU = a6
		bV = a6
		bW = a6
		goto b
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	V8 = m.G28
	if V7 == V8 {
		goto gC
	}
	fV = 0
	ha = aM
	ub = kg
	uc = -2147483637
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ue
	uf = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = uf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	aW = Fn9476(m, ha, ub, uc)
	a = m.M
	if fV == 0 {
		goto aA
	}
	ug = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < ug {
		goto aA
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = uh
	if uh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
aA:
	ui = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ui {
		goto cS
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = uj
	if uj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cS:
	uk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uk {
		goto cT
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ul
	if ul != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cT:
	um = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < um {
		goto cU
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = un
	if un != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cU:
	uo = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < uo {
		goto cV
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = up
	if up != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cV:
	uq = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < uq {
		goto cW
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = ur
	if ur != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cW:
	us = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < us {
		goto cX
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = ut
	if ut != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
cX:
	nF = 0
	if aW == nF {
		n2 = nF
		goto ay
	}
	V9 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[189])))
	Wa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(Wa)+72))
	if uv == 0 {
		goto gE
	}
	Wb = m.T0[uv].(func(*base.Module, int32, int32) int32)(m, l0, uu)
	a = m.M
	b0 = Wb
gF:
	uw = 2213
	if b0 != 0 {
		goto gG
	}
	K = b
	L = 0
	N = t
	O = uw
	P = nF
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
gC:
	nD = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	t7 = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < t7 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(nE))) = t7 + 1
gH:
	t8 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < t8 {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(nD))) = t8 + 1
gI:
	t9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < t9 {
		goto cY
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ua
	if ua != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cY:
	fV = nE
	ha = nD
	ub = b + 48
	uc = 12
	goto gD
gE:
	Wc = m.Env.PyObject_GetAttr(m, l0, uu)
	a = m.M
	b0 = Wc
	goto gF
gG:
	ux = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ux {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ux + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	Wd = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	nG = 0
	ko = m.Env.PyObject_VectorcallMethod(m, We, b+48, int32(-2147483646), nG)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uy {
		goto aB
	}
	nH = uy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nH
	if nH != 0 {
		uA = nH
		goto gK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	uz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uz {
		goto aB
	}
	uA = uz
gK:
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uB
	if uB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aB:
	if ko == 0 {
		K = b
		L = 0
		N = t
		O = uw
		P = nG
		Q = aW
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < uC {
		goto cZ
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = uD
	if uD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
cZ:
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[195])))
	dV = Fn9465(m, Wg)
	a = m.M
	if dV == 0 {
		xQ = nG
		goto cx
	}
	Wh = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[196])))
	Wi = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	uF = *(*int32)(unsafe.Add(a, uint32(Wi)+72))
	if uF == 0 {
		goto gL
	}
	Wj = m.T0[uF].(func(*base.Module, int32, int32) int32)(m, dV, uE)
	a = m.M
	b1 = Wj
gM:
	if b1 != 0 {
		goto gN
	}
	GB = dV
	GC = 2215
	GD = aW
	GE = z
	GF = v
	GG = x
	GH = u
	GI = h
	GJ = d
	GK = e
	GL = f
	GM = g
	GN = l
	GO = n
	GP = i
	GQ = j
	GR = k
	GS = o
	GT = p
	GU = q
	GV = s
	GW = r
	GX = 0
	goto cg
gL:
	Wk = m.Env.PyObject_GetAttr(m, dV, uE)
	a = m.M
	b1 = Wk
	goto gM
gN:
	uG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < uG {
		goto c0
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = uH
	if uH != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
c0:
	Wl = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(Wl)+uint32(_consts[212])))
	fW = Fn9465(m, Wm)
	a = m.M
	if fW == 0 {
		uI = 0
		vC = 2216
		vD = uI
		vE = z
		vF = v
		vG = x
		vH = uI
		vI = b1
		vJ = aW
		goto fR
	}
	Wn = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[213])))
	hb = Fn9465(m, Wo)
	a = m.M
	if hb == 0 {
		uJ = 0
		xo = fW
		xp = 2217
		xq = uJ
		xr = aW
		xs = z
		xt = v
		xu = x
		xv = uJ
		xw = b1
		goto cA
	}
	Wp = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	Wq = m.G28
	if Wp == Wq {
		goto gO
	}
	nK = 0
	uO = kg
	uP = -2147483643
	hc = b1
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	uQ = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Wr
	Ws = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ws
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	es = Fn9476(m, hc, uO, uP)
	a = m.M
	Fn9445(m, nK)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < uR {
		goto c1
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = uS
	if uS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
c1:
	uT = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < uT {
		goto c2
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = uU
	if uU != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
c2:
	uV = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < uV {
		goto c3
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = uW
	if uW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
c3:
	nL = 0
	if es == nL {
		xQ = nL
		goto cx
	}
	Wt = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[189])))
	Wu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(Wu)+72))
	if uY == 0 {
		goto gQ
	}
	Wv = m.T0[uY].(func(*base.Module, int32, int32) int32)(m, l0, uX)
	a = m.M
	b2 = Wv
gR:
	uZ = 2218
	if b2 != 0 {
		goto gS
	}
	K = b
	L = es
	N = t
	O = uZ
	P = nL
	Q = aW
	R = z
	S = v
	T = x
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
gO:
	nI = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < uK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(nJ))) = uK + 1
gT:
	uL = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < uL {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(nI))) = uL + 1
gU:
	uM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < uM {
		goto c4
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uN
	if uN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
c4:
	nK = nJ
	uO = b + 48
	uP = 6
	hc = nI
	goto gP
gQ:
	Ww = m.Env.PyObject_GetAttr(m, l0, uX)
	a = m.M
	b2 = Ww
	goto gR
gS:
	u0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u0 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = u0 + 1
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	kp = m.Env.PyObject_VectorcallMethod(m, Wy, b+48, int32(-2147483646), int32(0))
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u1 {
		goto aC
	}
	nM = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nM
	if nM != 0 {
		u3 = nM
		goto gW
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < u2 {
		goto aC
	}
	u3 = u2
gW:
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = u4
	if u4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aC:
	if kp == 0 {
		K = b
		L = es
		N = t
		O = uZ
		P = 0
		Q = aW
		R = z
		S = v
		T = x
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < u5 {
		goto c5
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = u6
	if u6 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
c5:
	Wz = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[215])))
	u7 = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < u7 {
		dD = nN
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(nN))) = u7 + 1
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[215])))
	dD = WB
gX:
	u8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < u8 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = u8 + 1
gY:
	u9 = 0
	va = Fn9833(m, dD, x)
	a = m.M
	if !(u9 <= va) {
		aX = 0
		cV = b
		cW = aX
		cX = aX
		cY = t
		cZ = 2220
		c0 = aX
		c1 = z
		c2 = v
		c3 = x
		c4 = u
		c5 = h
		c6 = d
		c7 = e
		c8 = f
		c9 = g
		da = l
		db = n
		dc = i
		dd = j
		de = k
		df = o
		dg = p
		dh = q
		di = r
		dj = s
		dk = x
		dl = es
		dm = dD
		dn = u9
		do = aX
		dp = aX
		dq = aX
		dr = aX
		ds = aX
		dt = aX
		du = aX
		dv = aX
		dw = aX
		dx = aX
		dy = aW
		goto e
	}
	if va == 0 {
		goto gZ
	}
	vb = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vb {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = vb + 1
g0:
	WC = *(*int32)(unsafe.Add(a, uint32(x)))
	nO = WC
	kq = dD
g1:
	if 1073741823 < nO {
		dE = kq
		goto aD
	}
	ve = nO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ve
	if ve != 0 {
		dE = kq
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	dE = kq
aD:
	vf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vf {
		goto c6
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vg
	if vg != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c6:
	hd = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hd {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = hd + 1
	if hd == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = hd
	if hd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aE:
	vh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < vh {
		goto c7
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = vi
	if vi != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c7:
	WD = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[215])))
	vj = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < vj {
		dF = nP
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = vj + 1
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[215])))
	dF = WF
g2:
	vk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vk {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = vk + 1
g3:
	vl = 0
	vm = Fn9833(m, dF, v)
	a = m.M
	if vl <= vm {
		goto g4
	}
	aY = 0
	cV = b
	cW = aY
	cX = aY
	cY = t
	cZ = 2221
	c0 = aY
	c1 = z
	c2 = v
	c3 = dE
	c4 = u
	c5 = h
	c6 = d
	c7 = e
	c8 = f
	c9 = g
	da = l
	db = n
	dc = i
	dd = j
	de = k
	df = o
	dg = p
	dh = q
	di = r
	dj = s
	dk = v
	dl = es
	dm = dF
	dn = vl
	do = aY
	dp = aY
	dq = aY
	dr = aY
	ds = aY
	dt = aY
	du = aY
	dv = aY
	dw = aY
	dx = aY
	dy = aW
	goto e
gZ:
	vc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < vc {
		dE = x
		goto aD
	}
	vd = vc + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = vd
	nO = vd
	kq = x
	goto g1
g4:
	if vm == 0 {
		goto g5
	}
	vn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < vn {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = vn + 1
g6:
	WG = *(*int32)(unsafe.Add(a, uint32(v)))
	kr = dF
	nQ = WG
g7:
	if 1073741823 < nQ {
		dW = kr
		goto aF
	}
	vq = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vq
	if vq != 0 {
		dW = kr
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	dW = kr
aF:
	vr = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < vr {
		goto c8
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = vs
	if vs != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
c8:
	he = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < he {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = he + 1
	if he == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = he
	if he != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aG:
	if dA < 65535 {
		goto g8
	}
	vt = 65535
g9:
	vu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vu {
		goto c9
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = vv
	if vv != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c9:
	hf = vt
	ao = aW
	ap = z
	al = dW
	am = dE
	aq = es
	goto ax
g5:
	vo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < vo {
		dW = v
		goto aF
	}
	vp = vo + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = vp
	kr = v
	nQ = vp
	goto g7
g8:
	vt = dA
	goto g9
fN:
	vy = m.Env.PyErr_Occurred(m)
	a = m.M
	if vy == 0 {
		goto ha
	}
	WJ = m.G15
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)))
	WL = m.Env.PyErr_GivenExceptionMatches(m, vy, WK)
	a = m.M
	if WL == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ha:
	vz = Fn9486(m, nR)
	a = m.M
	if vz == 0 {
		goto az
	}
	dG = vz
	goto cr
fO:
	WP = m.Env.PyObject_GetAttr(m, dG, vA)
	a = m.M
	aQ = WP
	goto fP
fS:
	vO = m.Env.PyErr_Occurred(m)
	a = m.M
	if vO == 0 {
		goto hb
	}
	WS = m.G15
	WT = *(*int32)(unsafe.Add(a, uint32(WS)))
	WU = m.Env.PyErr_GivenExceptionMatches(m, vO, WT)
	a = m.M
	if WU == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	vP = Fn9486(m, nT)
	a = m.M
	if vP == 0 {
		goto cy
	}
	cB = vP
	goto cC
da:
	xo = aQ
	xp = 2223
	xq = 0
	xr = ao
	xs = ap
	xt = al
	xu = am
	xv = aq
	xw = cB
	goto cA
fT:
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS == 0 {
		goto hc
	}
	WX = m.G15
	WY = *(*int32)(unsafe.Add(a, uint32(WX)))
	WZ = m.Env.PyErr_GivenExceptionMatches(m, vS, WY)
	a = m.M
	if WZ == 0 {
		goto da
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hc:
	vT = Fn9486(m, nU)
	a = m.M
	if vT == 0 {
		goto da
	}
	dH = vT
	goto cD
fU:
	fX = m.Env.PyLong_FromSsize_t(m, hf)
	a = m.M
	if fX == 0 {
		b3 = 0
		bk = b
		bl = b3
		bm = b3
		aT = aQ
		bn = t
		bo = vU
		bp = nV
		bq = ao
		br = ap
		bs = al
		bt = am
		bu = u
		bv = h
		bw = d
		bx = e
		by = f
		bz = g
		bA = l
		bB = n
		bC = i
		bD = j
		bE = k
		bF = o
		bG = p
		bH = q
		bI = b3
		bJ = s
		bK = r
		bL = aq
		bM = et
		bN = b3
		bO = cB
		bP = b3
		bQ = dH
		bR = b3
		bS = b3
		bT = b3
		bU = b3
		bV = b3
		bW = b3
		goto b
	}
	W0 = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[216])))
	W1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(W1)+72))
	if vW == 0 {
		goto hd
	}
	W2 = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, l0, vV)
	a = m.M
	eu = W2
he:
	if eu == 0 {
		goto db
	}
	vX = m.Env.PyObject_Size(m, eu)
	a = m.M
	if vX != -1 {
		goto hf
	}
	xm = eu
	xn = 0
hg:
	dX = 0
	bk = b
	bl = xm
	bm = dX
	aT = aQ
	bn = t
	bo = 2225
	bp = nV
	bq = ao
	br = ap
	bs = al
	bt = am
	bu = u
	bv = h
	bw = d
	bx = e
	by = f
	bz = g
	bA = l
	bB = n
	bC = i
	bD = j
	bE = k
	bF = o
	bG = p
	bH = q
	bI = xn
	bJ = s
	bK = r
	bL = aq
	bM = et
	bN = fX
	bO = cB
	bP = dX
	bQ = dH
	bR = dX
	bS = dX
	bT = dX
	bU = dX
	bV = dX
	bW = dX
	goto b
hd:
	W3 = m.Env.PyObject_GetAttr(m, l0, vV)
	a = m.M
	eu = W3
	goto he
db:
	xl = 0
	xm = xl
	xn = xl
	goto hg
hf:
	vY = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < vY {
		goto dc
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = vZ
	if vZ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dc:
	hj = m.Env.PyLong_FromSsize_t(m, vX)
	a = m.M
	if hj == 0 {
		goto db
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	W5 = m.G28
	if W4 == W5 {
		goto hh
	}
	fY = 0
	hk = aQ
	v4 = -2147483639
	v5 = kg
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	W6 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v6
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v6
	aZ = Fn9476(m, hk, v5, v4)
	a = m.M
	if fY == 0 {
		goto aH
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < v7 {
		goto aH
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = v8
	if v8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
aH:
	v9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < v9 {
		goto dd
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wa
	if wa != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dd:
	wb = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < wb {
		goto de
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = wc
	if wc != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
de:
	wd = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wd {
		goto df
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = we
	if we != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
df:
	wf = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < wf {
		goto dg
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = wg
	if wg != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dg:
	wh = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < wh {
		goto dh
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = wi
	if wi != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
dh:
	wj = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < wj {
		goto di
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = wk
	if wk != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
di:
	if aZ == 0 {
		goto az
	}
	W7 = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[189])))
	W8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wm = *(*int32)(unsafe.Add(a, uint32(W8)+72))
	if wm == 0 {
		goto hj
	}
	W9 = m.T0[wm].(func(*base.Module, int32, int32) int32)(m, l0, wl)
	a = m.M
	b4 = W9
hk:
	wn = 2226
	if b4 != 0 {
		goto hl
	}
	K = b
	L = aq
	N = t
	O = wn
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hh:
	nW = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	v0 = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < v0 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(nX))) = v0 + 1
hm:
	v1 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < v1 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(nW))) = v1 + 1
hn:
	v2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < v2 {
		goto dj
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = v3
	if v3 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dj:
	fY = nX
	hk = nW
	v4 = 10
	v5 = b + 48
	goto hi
hj:
	Xa = m.Env.PyObject_GetAttr(m, l0, wl)
	a = m.M
	b4 = Xa
	goto hk
hl:
	wo = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wo {
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = wo + 1
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	ks = m.Env.PyObject_VectorcallMethod(m, Xc, b+48, int32(-2147483646), int32(0))
	a = m.M
	wp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wp {
		goto aI
	}
	nY = wp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nY
	if nY != 0 {
		wr = nY
		goto hp
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	wq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < wq {
		goto aI
	}
	wr = wq
hp:
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ws
	if ws != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aI:
	if ks == 0 {
		K = b
		L = aq
		N = t
		O = wn
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	wt = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < wt {
		goto dk
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = wu
	if wu != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dk:
	Xd = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[189])))
	Xe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ww = *(*int32)(unsafe.Add(a, uint32(Xe)+72))
	if ww == 0 {
		goto hq
	}
	Xf = m.T0[ww].(func(*base.Module, int32, int32) int32)(m, l0, wv)
	a = m.M
	a0 = Xf
hr:
	if a0 == 0 {
		goto dl
	}
	wx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wx {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = wx + 1
hs:
	Xh = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[216])))
	Xi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wz = *(*int32)(unsafe.Add(a, uint32(Xi)+72))
	if wz == 0 {
		goto ht
	}
	Xj = m.T0[wz].(func(*base.Module, int32, int32) int32)(m, l0, wy)
	a = m.M
	fZ = Xj
hu:
	if fZ != 0 {
		goto hv
	}
	qx = a0
	qy = a0
	qz = 2227
	qA = aZ
	qB = ao
	qC = ap
	qD = al
	qE = am
	qF = u
	qG = h
	qH = d
	qI = e
	qJ = f
	qK = g
	qL = l
	qM = n
	qN = i
	qO = j
	qP = k
	qQ = o
	qR = p
	qS = q
	qT = 0
	qU = s
	qV = r
	qW = aq
	goto an
hq:
	Xg = m.Env.PyObject_GetAttr(m, l0, wv)
	a = m.M
	a0 = Xg
	goto hr
dl:
	K = b
	L = aq
	N = t
	O = 2227
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
ht:
	Xk = m.Env.PyObject_GetAttr(m, l0, wy)
	a = m.M
	fZ = Xk
	goto hu
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fZ
	Xl = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	kt = m.Env.PyObject_VectorcallMethod(m, Xm, b+48, int32(-2147483646), int32(0))
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wA {
		goto dm
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wB
	if wB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dm:
	wC = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < wC {
		goto dn
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = wD
	if wD != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
dn:
	wE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < wE {
		goto do
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = wF
	if wF != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
do:
	if kt == 0 {
		goto dl
	}
	wG = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < wG {
		goto dp
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = wH
	if wH != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
dp:
	Xn = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[217])))
	Xo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(Xo)+72))
	if wJ == 0 {
		goto hw
	}
	Xp = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, l0, wI)
	a = m.M
	aD = Xp
hx:
	if aD != 0 {
		goto hy
	}
	K = b
	L = aq
	N = t
	O = 2228
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hw:
	Xq = m.Env.PyObject_GetAttr(m, l0, wI)
	a = m.M
	aD = Xq
	goto hx
hy:
	Xr = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[218])))
	if aD != wK {
		goto hz
	}
	ku = 1
aJ:
	wT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < wT {
		goto dq
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = wU
	if wU != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dq:
	if ku == 0 {
		goto v
	}
	XF = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[189])))
	XG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wW = *(*int32)(unsafe.Add(a, uint32(XG)+72))
	if wW == 0 {
		goto hA
	}
	XH = m.T0[wW].(func(*base.Module, int32, int32) int32)(m, l0, wV)
	a = m.M
	b5 = XH
hB:
	wX = 2229
	if b5 != 0 {
		goto hC
	}
	K = b
	L = aq
	N = t
	O = wX
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hz:
	Xs = m.G5
	if aD == Xs {
		ku = 0
		goto aJ
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Xu = m.G10
	if Xt != Xu {
		goto hD
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if Xv != 1 {
		goto hE
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	nZ = hl & 32
	wL = int32(uint32(hl)>>2) & 7
	if wL == 1 {
		goto hF
	}
	if wL != 2 {
		goto hG
	}
	if nZ == 0 {
		goto hH
	}
	if hl&64 != 0 {
		goto hI
	}
	wM = 28
hJ:
	Xw = int32(*(*uint16)(unsafe.Add(a, uint32(aD+wM))))
	hm = Xw
w:
	if hm == 97 {
		wQ = 2
		goto hK
	}
hE:
	wQ = 3
hK:
	ku = base.B2i32(2 == wQ)
	goto aJ
hD:
	wR = 0
	XE = m.Env.PyObject_RichCompare(m, aD, wK, int32(2))
	a = m.M
	wS = Fn9640(m, XE)
	a = m.M
	if wR <= wS {
		ku = wS
		goto aJ
	}
	HO = wR
	HP = 2228
	HQ = aZ
	HR = ap
	HS = al
	HT = am
	HU = u
	HV = h
	HW = d
	HX = e
	HY = f
	HZ = g
	H0 = l
	H1 = n
	H2 = i
	H3 = j
	H4 = k
	H5 = o
	H6 = p
	H7 = q
	H8 = r
	H9 = s
	Ia = aD
	Ib = aq
	Ic = ao
	goto cc
hG:
	if nZ == 0 {
		goto hL
	}
	if hl&64 != 0 {
		goto hM
	}
	wO = 28
hN:
	wP = aD + wO
hO:
	XD = *(*int32)(unsafe.Add(a, uint32(wP)))
	hm = XD
	goto w
hH:
	XA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	XB = int32(*(*uint16)(unsafe.Add(a, uint32(XA))))
	hm = XB
	goto w
hF:
	if nZ == 0 {
		goto hP
	}
	if hl&64 != 0 {
		goto hQ
	}
	wN = 28
hR:
	Xx = int32(*(*uint8)(unsafe.Add(a, uint32(aD+wN))))
	hm = Xx
	goto w
hI:
	wM = 20
	goto hJ
hP:
	Xy = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	Xz = int32(*(*uint8)(unsafe.Add(a, uint32(Xy))))
	hm = Xz
	goto w
hQ:
	wN = 20
	goto hR
hL:
	XC = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	wP = XC
	goto hO
hM:
	wO = 20
	goto hN
v:
	XL = m.G1
	w6 = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[189])))
	XM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(XM)+72))
	if w7 == 0 {
		goto hS
	}
	XN = m.T0[w7].(func(*base.Module, int32, int32) int32)(m, l0, w6)
	a = m.M
	b6 = XN
hT:
	w8 = 2230
	if b6 != 0 {
		goto hU
	}
	K = b
	L = aq
	N = t
	O = w8
	P = aZ
	Q = ao
	R = ap
	S = al
	T = am
	U = u
	V = h
	W = d
	X = e
	Y = f
	Z = g
	aa = l
	ab = n
	ac = i
	ad = j
	ae = k
	af = o
	ag = p
	ah = q
	ai = r
	aj = s
	goto a
hA:
	XI = m.Env.PyObject_GetAttr(m, l0, wV)
	a = m.M
	b5 = XI
	goto hB
hC:
	wY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < wY {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = wY + 1
hV:
	wZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = wZ
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	kv = m.Env.PyObject_VectorcallMethod(m, XK, b+48, int32(-2147483647), wZ)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < w0 {
		goto aK
	}
	n0 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = n0
	if n0 != 0 {
		w2 = n0
		goto hW
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	w1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < w1 {
		goto aK
	}
	w2 = w1
hW:
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = w3
	if w3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aK:
	if kv == 0 {
		K = b
		L = aq
		N = t
		O = wX
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < w4 {
		goto v
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = w5
	if w5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
	goto v
hS:
	XO = m.Env.PyObject_GetAttr(m, l0, w6)
	a = m.M
	b6 = XO
	goto hT
hU:
	w9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < w9 {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = w9 + 1
hX:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xa
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	kw = m.Env.PyObject_VectorcallMethod(m, XQ, b+48, int32(-2147483647), xa)
	a = m.M
	xb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < xb {
		goto aL
	}
	n1 = xb + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = n1
	if n1 != 0 {
		xd = n1
		goto hY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < xc {
		goto aL
	}
	xd = xc
hY:
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = xe
	if xe != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aL:
	if kw == 0 {
		K = b
		L = aq
		N = t
		O = w8
		P = aZ
		Q = ao
		R = ap
		S = al
		T = am
		U = u
		V = h
		W = d
		X = e
		Y = f
		Z = g
		aa = l
		ab = n
		ac = i
		ad = j
		ae = k
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		goto a
	}
	xf = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xf {
		goto dr
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = xg
	if xg != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
dr:
	xh = m.G5
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	if 1073741823 < xi {
		xk = xh
		goto hZ
	}
	xj = m.G5
	*(*int32)(unsafe.Add(a, uint32(xj))) = xi + 1
	xk = xj
hZ:
	Td = b
	jP = aq
	Te = xk
	jQ = aZ
	jR = ao
	jS = ap
	jT = al
	jU = am
	jV = u
	jW = h
	jX = d
	jY = e
	jZ = f
	j0 = g
	j1 = l
	j2 = n
	j3 = i
	j4 = j
	j5 = k
	j6 = o
	j7 = p
	j8 = q
	j9 = r
	ka = s
	goto e2
e9:
	XU = m.Env.PyObject_GetAttr(m, c, x5)
	a = m.M
	C = XU
	goto fa
fb:
	if r == 0 {
		goto aM
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x7 {
		goto aM
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = x8
	if x8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	n3 = 0
	a1 = Fn9657(m, C, n3, n3)
	a = m.M
	if a1 != 0 {
		goto h0
	}
	a2 = 0
	n7 = a2
	n8 = a2
	n9 = 2139
	oa = n3
	ob = a2
	oc = a2
	od = a2
	oe = a2
	of = a2
	og = a2
	oh = a2
	oi = a2
	oj = a2
	ok = a2
	ol = a2
ds:
	ez = 0
	OH = n7
	OI = n8
	OJ = n9
	OK = ez
	OL = ez
	OM = ez
	ON = ez
	OO = ez
	OP = d
	OQ = e
	OR = f
	OS = g
	OT = l
	OU = n
	OV = i
	OW = j
	OX = k
	OY = o
	OZ = p
	O0 = q
	O1 = ez
	O2 = oa
	O3 = ob
	O4 = oc
	O5 = od
	O6 = oe
	O7 = of
	O8 = og
	O9 = oh
	Pa = oi
	Pb = oj
	Pc = ok
	Pd = ol
	Pe = ez
	goto bt
h1:
	yv = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < yv {
		goto dt
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = yw
	if yw != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dt:
	yx = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < yx {
		goto du
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = yy
	if yy != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
du:
	if q == 0 {
		goto aN
	}
	yz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < yz {
		goto aN
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = yA
	if yA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	yB = 0
	f3 = Fn9657(m, C, 3, yB)
	a = m.M
	if f3 != 0 {
		goto h2
	}
	a8 = 0
	yF = a8
	yG = 2140
	yH = yB
	yI = a8
	yJ = a8
	yK = a8
	yL = a8
	yM = a8
	yN = a8
	yO = a8
	yP = a8
	yQ = a8
	yR = a8
	yS = a8
h3:
	NV = 0
	NW = yF
	NX = yG
	NY = yH
	NZ = yI
	N0 = yJ
	N1 = yK
	N2 = yL
	N3 = yM
	N4 = yN
	N5 = yO
	N6 = yP
	N7 = yQ
	N8 = yR
	N9 = yS
	goto bv
h0:
	x9 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	XV = m.G26
	XW = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[221])))
	if x9 != XV {
		goto h4
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if n4&1 == 0 {
		goto h5
	}
	XX = m.Env.PyLong_FromLong(m, int32(-1980))
	a = m.M
	b7 = XX
q:
	if b7 != 0 {
		goto h6
	}
	eX = a1
	eY = 2139
	eZ = 0
	e0 = h
	e1 = d
	e2 = e
	e3 = f
	e4 = g
	e5 = l
	e6 = n
	e7 = i
	e8 = j
	e9 = k
	fa = o
	fb = p
	fc = q
	fd = B
	fe = c
	ff = C
	goto f
h7:
	yd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if yb != 0 {
		goto h8
	}
	ye = yd
h9:
	X6 = m.Env.PyLong_FromLong(m, ye+-1980)
	a = m.M
	b7 = X6
	goto q
h4:
	X3 = m.G27
	if x9 != X3 {
		goto ia
	}
	acR = *(*float64)(unsafe.Add(a, uint32(a1)+8))
	X4 = m.Env.PyFloat_FromDouble(m, base.F64_add(acR, float64(-1980)))
	a = m.M
	b7 = X4
	goto q
h5:
	yb = n4 & 2
	yc = int32(uint32(n4) >> 3)
	if yc == 1 {
		goto h7
	}
	if yc != 2 {
		goto ib
	}
	acM = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+16)))
	acN = int64(*(*uint32)(unsafe.Add(a, uint32(a1)+12)))
	TZ = acM<<30 | acN
	if yb != 0 {
		goto ic
	}
	T1 = TZ
id:
	XY = m.Env.PyLong_FromLongLong(m, T1+-1980)
	a = m.M
	b7 = XY
	goto q
ib:
	XZ = m.G26
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+48))
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+4))
	X2 = m.T0[X1].(func(*base.Module, int32, int32) int32)(m, a1, ya)
	a = m.M
	b7 = X2
	goto q
ic:
	T1 = 0 - TZ
	goto id
ia:
	X5 = m.Env.PyNumber_Subtract(m, a1, ya)
	a = m.M
	b7 = X5
	goto q
h8:
	ye = 0 - yd
	goto h9
h6:
	yf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < yf {
		goto dv
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = yg
	if yg != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dv:
	X7 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[222])))
	dY = Fn9708(m, b7, X8, 9)
	a = m.M
	if dY != 0 {
		goto ie
	}
	yr = b7
	ys = 2139
	yt = 0
ig:
	a7 = 0
	n7 = yr
	n8 = a7
	n9 = ys
	oa = yt
	ob = a7
	oc = a7
	od = a7
	oe = a7
	of = a7
	og = a7
	oh = a7
	oi = a7
	oj = a7
	ok = a7
	ol = a7
	goto ds
ih:
	yu = 0
	D = Fn9709(m, ey, f2, yu)
	a = m.M
	if D != 0 {
		goto h1
	}
	b8 = 0
	n7 = ey
	n8 = f2
	n9 = yq
	oa = yu
	ob = b8
	oc = b8
	od = b8
	oe = b8
	of = b8
	og = b8
	oh = b8
	oi = b8
	oj = b8
	ok = b8
	ol = b8
	goto ds
ie:
	yh = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < yh {
		goto dw
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = yi
	if yi != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dw:
	n5 = 2139
	ky = 0
	f0 = Fn9657(m, C, 1, ky)
	a = m.M
	if f0 == ky {
		eX = dY
		eY = n5
		eZ = ky
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = q
		fd = B
		fe = c
		ff = C
		goto f
	}
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[223])))
	f1 = Fn9708(m, f0, Ya, 5)
	a = m.M
	if f1 == 0 {
		Pf = f0
		Pg = dY
		Ph = n5
		Pi = ky
		Pj = q
		goto bs
	}
	yj = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < yj {
		goto dx
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = yk
	if yk != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
dx:
	n6 = 0
	ey = Fn9709(m, dY, f1, n6)
	a = m.M
	if ey == n6 {
		kZ = f1
		k0 = dY
		k1 = n5
		k2 = n6
		k3 = d
		k4 = e
		k5 = f
		k6 = g
		k7 = l
		k8 = n
		k9 = i
		la = j
		lb = k
		lc = o
		ld = p
		le = q
		goto t
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < yl {
		goto dy
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ym
	if ym != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dy:
	yn = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < yn {
		goto dz
	}
	yo = yn + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = yo
	if yo != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dz:
	yp = 0
	yq = 2139
	f2 = Fn9657(m, C, 2, yp)
	a = m.M
	if f2 != 0 {
		goto ih
	}
	yr = ey
	ys = yq
	yt = yp
	goto ig
ii:
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[223])))
	f5 = Fn9708(m, f4, Ye, 5)
	a = m.M
	if f5 != 0 {
		goto ij
	}
	kZ = dZ
	k0 = f4
	k1 = 2140
	k2 = 0
	k3 = d
	k4 = e
	k5 = f
	k6 = g
	k7 = l
	k8 = n
	k9 = i
	la = j
	lb = k
	lc = o
	ld = p
	le = D
	goto t
h2:
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[224])))
	dZ = Fn9708(m, f3, Yc, 11)
	a = m.M
	if dZ == 0 {
		eX = f3
		eY = 2140
		eZ = 0
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = D
		fd = B
		fe = c
		ff = C
		goto f
	}
	yC = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < yC {
		goto dA
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = yD
	if yD != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
dA:
	yE = 0
	f4 = Fn9657(m, C, 4, yE)
	a = m.M
	if f4 != 0 {
		goto ii
	}
	b9 = 0
	yF = dZ
	yG = 2140
	yH = yE
	yI = b9
	yJ = b9
	yK = b9
	yL = b9
	yM = b9
	yN = b9
	yO = b9
	yP = b9
	yQ = b9
	yR = b9
	yS = b9
	goto h3
ij:
	yT = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < yT {
		goto dB
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = yU
	if yU != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
dB:
	yV = 0
	d0 = Fn9709(m, dZ, f5, yV)
	a = m.M
	if d0 == 0 {
		ca = 0
		NV = f5
		NW = dZ
		NX = 2140
		NY = yV
		NZ = ca
		N0 = ca
		N1 = ca
		N2 = ca
		N3 = ca
		N4 = ca
		N5 = ca
		N6 = ca
		N7 = ca
		N8 = ca
		N9 = ca
		goto bv
	}
	yW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < yW {
		goto dC
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = yX
	if yX != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dC:
	yY = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < yY {
		goto dD
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = yZ
	if yZ != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
dD:
	om = 2140
	on = 0
	aH = Fn9657(m, C, 5, on)
	a = m.M
	if aH == 0 {
		eX = d0
		eY = om
		eZ = on
		e0 = h
		e1 = d
		e2 = e
		e3 = f
		e4 = g
		e5 = l
		e6 = n
		e7 = i
		e8 = j
		e9 = k
		fa = o
		fb = p
		fc = D
		fd = B
		fe = c
		ff = C
		goto f
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Yg = m.G26
	Yh = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[225])))
	if Yf != Yg {
		goto ik
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if oo&1 == 0 {
		goto il
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if y1 <= 1073741823 {
		goto im
	}
	d1 = aH
aO:
	y8 = 0
	at = Fn9709(m, d0, d1, y8)
	a = m.M
	if at != 0 {
		goto in
	}
	kZ = d1
	k0 = d0
	k1 = om
	k2 = y8
	k3 = d
	k4 = e
	k5 = f
	k6 = g
	k7 = l
	k8 = n
	k9 = i
	la = j
	lb = k
	lc = o
	ld = p
	le = D
	goto t
dE:
	if 1073741823 < oq {
		d1 = kz
		goto aO
	}
	y7 = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = y7
	if y7 != 0 {
		d1 = kz
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d1 = kz
	goto aO
x:
	if ho != 0 {
		goto io
	}
	Pf = aH
	Pg = d0
	Ph = om
	Pi = on
	Pj = D
	goto bs
ip:
	y5 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if y3 != 0 {
		goto iq
	}
	op = y5
ir:
	y6 = base.I32_div_s(op, int32(2))
	Yo = m.Env.PyLong_FromLong(m, y6-base.B2i32(op < y6<<1))
	a = m.M
	ho = Yo
	goto x
ik:
	Yn = m.Env.PyNumber_FloorDivide(m, aH, y0)
	a = m.M
	ho = Yn
	goto x
il:
	y3 = oo & 2
	y4 = int32(uint32(oo) >> 3)
	if y4 == 1 {
		goto ip
	}
	if y4 != 2 {
		goto is
	}
	acO = int64(*(*uint32)(unsafe.Add(a, uint32(aH)+16)))
	acP = int64(*(*uint32)(unsafe.Add(a, uint32(aH)+12)))
	T2 = acO<<30 | acP
	if y3 != 0 {
		goto it
	}
	r1 = T2
iu:
	T3 = base.I64_div_s(r1, int64(2))
	Yi = m.Env.PyLong_FromLongLong(m, T3-base.I64_extend_i32_u(base.B2i32(r1 < T3<<1)))
	a = m.M
	ho = Yi
	goto x
im:
	y2 = y1 + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = y2
	kz = aH
	oq = y2
	goto dE
is:
	Yj = m.G26
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+48))
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+116))
	Ym = m.T0[Yl].(func(*base.Module, int32, int32) int32)(m, aH, y0)
	a = m.M
	ho = Ym
	goto x
it:
	r1 = 0 - T2
	goto iu
iq:
	op = 0 - y5
	goto ir
io:
	Yp = *(*int32)(unsafe.Add(a, uint32(aH)))
	kz = ho
	oq = Yp
	goto dE
in:
	y9 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < y9 {
		goto dF
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = za
	if za != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dF:
	zb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < zb {
		goto dG
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = zc
	if zc != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dG:
	if p == 0 {
		goto aP
	}
	zd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < zd {
		goto aP
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ze
	if ze != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aP:
	hp = 0
	A = m.Env.PyList_New(m, hp)
	a = m.M
	if A == 0 {
		au = 0
		Np = au
		Nq = au
		Nr = 2141
		Ns = au
		Nt = au
		Nu = au
		Nv = au
		Nw = au
		Nx = d
		Ny = e
		Nz = f
		NA = g
		NB = l
		NC = n
		ND = i
		NE = j
		NF = k
		NG = o
		NH = au
		NI = hp
		NJ = au
		NK = au
		NL = au
		NM = au
		NN = au
		NO = au
		NP = au
		NQ = au
		NR = au
		NS = au
		NT = au
		NU = au
		goto bw
	}
	if o == 0 {
		goto aQ
	}
	zf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < zf {
		goto aQ
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = zg
	if zg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	Yq = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[226])))
	Yr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(Yr)+72))
	if zi == 0 {
		goto iv
	}
	Ys = m.T0[zi].(func(*base.Module, int32, int32) int32)(m, c, zh)
	a = m.M
	dJ = Ys
iw:
	kA = 2142
	if dJ == 0 {
		ie = kA
		ig = hp
		goto m
	}
	zj = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[192])))
	or = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[199])))
	Yv = *(*int32)(unsafe.Add(a, uint32(or)+12))
	hq = m.Env.X_PyDict_GetItem_KnownHash(m, Yu, or, Yv)
	a = m.M
	if hq == 0 {
		goto ix
	}
	zk = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < zk {
		eA = hq
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = zk + 1
	eA = hq
dH:
	zn = 0
	zo = Fn9677(m, dJ, eA)
	a = m.M
	if zo < zn {
		MC = dJ
		MD = eA
		ME = kA
		MF = zn
		goto bz
	}
	zp = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < zp {
		goto dI
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = zq
	if zq != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
dI:
	zr = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < zr {
		goto dJ
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = zs
	if zs != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dJ:
	if zo != 0 {
		goto iy
	}
	Yz = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[227])))
	YA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zu = *(*int32)(unsafe.Add(a, uint32(YA)+72))
	if zu == 0 {
		goto iz
	}
	YB = m.T0[zu].(func(*base.Module, int32, int32) int32)(m, c, zt)
	a = m.M
	d2 = YB
iA:
	os = 0
	ot = 2143
	if d2 == os {
		ie = ot
		ig = os
		goto m
	}
	zv = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[192])))
	ou = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[199])))
	YE = *(*int32)(unsafe.Add(a, uint32(ou)+12))
	hr = m.Env.X_PyDict_GetItem_KnownHash(m, YD, ou, YE)
	a = m.M
	if hr == 0 {
		goto iB
	}
	zw = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < zw {
		eB = hr
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = zw + 1
	eB = hr
dK:
	zz = 0
	zA = Fn9677(m, d2, eB)
	a = m.M
	if zA < zz {
		MC = eB
		MD = d2
		ME = ot
		MF = zz
		goto bz
	}
	zB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < zB {
		goto dL
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = zC
	if zC != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dL:
	zD = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < zD {
		goto dM
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = zE
	if zE != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dM:
	if zA == 0 {
		goto iC
	}
iy:
	YI = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[226])))
	YJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(YJ)+72))
	if zG == 0 {
		goto iD
	}
	YK = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, c, zF)
	a = m.M
	cD = YK
iE:
	hs = 0
	zH = 2144
	if cD == hs {
		ie = zH
		ig = hs
		goto m
	}
	zI = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if zI <= kB {
		goto dN
	}
	if kB <= zI>>1 {
		goto dN
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < zJ {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = zJ + 1
iF:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kB + 1
	YM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(YM+kB<<2))) = cD
iG:
	zK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < zK {
		goto dO
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = zL
	if zL != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dO:
	YO = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[227])))
	YP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zN = *(*int32)(unsafe.Add(a, uint32(YP)+72))
	if zN == 0 {
		goto iH
	}
	YQ = m.T0[zN].(func(*base.Module, int32, int32) int32)(m, c, zM)
	a = m.M
	cE = YQ
iI:
	zO = 2145
	if cE == 0 {
		ie = zO
		ig = hs
		goto m
	}
	zP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if zP <= kC {
		goto dP
	}
	if kC <= zP>>1 {
		goto dP
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zQ {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = zQ + 1
iJ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kC + 1
	YS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(YS+kC<<2))) = cE
iK:
	zR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < zR {
		goto dQ
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = zS
	if zS != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dQ:
	YU = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[215])))
	zT = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < zT {
		ht = ov
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = zT + 1
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[215])))
	ht = YW
iL:
	if k == 0 {
		goto aR
	}
	zU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < zU {
		goto aR
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = zV
	if zV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	YX = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[215])))
	zW = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < zW {
		hu = ow
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ow))) = zW + 1
	YY = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(YY)+uint32(_consts[215])))
	hu = YZ
iM:
	if j == 0 {
		E = ht
		F = hu
		goto k
	}
	zX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < zX {
		E = ht
		F = hu
		goto k
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = zY
	if zY == 0 {
		z8 = ht
		z9 = hu
		goto dR
	}
	E = ht
	F = hu
k:
	Y8 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[228])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ab = *(*int32)(unsafe.Add(a, uint32(Y9)+72))
	if Ab == 0 {
		goto iN
	}
	Za = m.T0[Ab].(func(*base.Module, int32, int32) int32)(m, c, Aa)
	a = m.M
	d3 = Za
iO:
	ox = 0
	oy = 2152
	if d3 == ox {
		p1 = oy
		p2 = ox
		goto aq
	}
	Ac = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[192])))
	oz = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[199])))
	Zd = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	hv = m.Env.X_PyDict_GetItem_KnownHash(m, Zc, oz, Zd)
	a = m.M
	if hv == 0 {
		goto iP
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Ad {
		eD = hv
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = Ad + 1
	eD = hv
dS:
	Ag = 0
	Ah = Fn9677(m, d3, eD)
	a = m.M
	if Ag <= Ah {
		goto iQ
	}
	cb = 0
	p3 = d3
	p4 = eD
	p5 = oy
	p6 = Ag
	p7 = cb
	p8 = cb
	p9 = cb
	qa = cb
	qb = cb
	qc = cb
	qd = cb
	qe = cb
	qf = cb
	qg = cb
	qh = cb
	goto ap
iv:
	Yt = m.Env.PyObject_GetAttr(m, c, zh)
	a = m.M
	dJ = Yt
	goto iw
ix:
	zl = m.Env.PyErr_Occurred(m)
	a = m.M
	if zl == 0 {
		goto iR
	}
	Yw = m.G15
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)))
	Yy = m.Env.PyErr_GivenExceptionMatches(m, zl, Yx)
	a = m.M
	if Yy == 0 {
		kW = dJ
		kX = kA
		kY = hp
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iR:
	zm = Fn9486(m, or)
	a = m.M
	if zm == 0 {
		kW = dJ
		kX = kA
		kY = hp
		goto u
	}
	eA = zm
	goto dH
dR:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	E = z8
	F = z9
	goto k
iC:
	Y0 = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[226])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(Y1)+72))
	if z0 == 0 {
		goto iS
	}
	Y2 = m.T0[z0].(func(*base.Module, int32, int32) int32)(m, c, zZ)
	a = m.M
	eC = Y2
iT:
	z1 = 0
	if eC != 0 {
		goto iU
	}
	ie = 2149
	ig = z1
	goto m
iz:
	YC = m.Env.PyObject_GetAttr(m, c, zt)
	a = m.M
	d2 = YC
	goto iA
iB:
	zx = m.Env.PyErr_Occurred(m)
	a = m.M
	if zx == 0 {
		goto iV
	}
	YF = m.G15
	YG = *(*int32)(unsafe.Add(a, uint32(YF)))
	YH = m.Env.PyErr_GivenExceptionMatches(m, zx, YG)
	a = m.M
	if YH == 0 {
		goto bA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iV:
	zy = Fn9486(m, ou)
	a = m.M
	if zy == 0 {
		goto bA
	}
	eB = zy
	goto dK
iD:
	YL = m.Env.PyObject_GetAttr(m, c, zF)
	a = m.M
	cD = YL
	goto iE
dN:
	YN = m.Env.PyList_Append(m, A, cD)
	a = m.M
	if YN == -1 {
		kW = cD
		kX = zH
		kY = hs
		goto u
	}
	goto iG
iH:
	YR = m.Env.PyObject_GetAttr(m, c, zM)
	a = m.M
	cE = YR
	goto iI
dP:
	YT = m.Env.PyList_Append(m, A, cE)
	a = m.M
	if YT == -1 {
		kW = cE
		kX = zO
		kY = hs
		goto u
	}
	goto iK
iS:
	Y3 = m.Env.PyObject_GetAttr(m, c, zZ)
	a = m.M
	eC = Y3
	goto iT
iU:
	if k == 0 {
		goto aS
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z2 {
		goto aS
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z3
	if z3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aS:
	Y4 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[227])))
	Y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(Y5)+72))
	if z5 == 0 {
		goto iW
	}
	Y6 = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, c, z4)
	a = m.M
	f6 = Y6
iX:
	if f6 != 0 {
		goto iY
	}
	av = 0
	L0 = av
	L3 = av
	L7 = 2150
	Ma = av
	Mb = av
	Mc = av
	Md = av
	Me = av
	Mf = d
	Mg = e
	Mh = f
	Mi = g
	Mj = l
	Mk = n
	Ml = i
	Mm = j
	Mn = av
	Mo = z1
	Mp = av
	Mq = av
	Mr = av
	Ms = av
	Mt = av
	Mu = av
	Mv = av
	Mw = av
	Mx = av
	My = av
	Mz = av
	MA = av
	MB = eC
	goto bB
iW:
	Y7 = m.Env.PyObject_GetAttr(m, c, z4)
	a = m.M
	f6 = Y7
	goto iX
iY:
	if j == 0 {
		E = eC
		F = f6
		goto k
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z6 {
		E = eC
		F = f6
		goto k
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z7
	if z7 != 0 {
		E = eC
		F = f6
		goto k
	}
	z8 = eC
	z9 = f6
	goto dR
iN:
	Zb = m.Env.PyObject_GetAttr(m, c, Aa)
	a = m.M
	d3 = Zb
	goto iO
iP:
	Ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ae == 0 {
		goto iZ
	}
	Ze = m.G15
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)))
	Zg = m.Env.PyErr_GivenExceptionMatches(m, Ae, Zf)
	a = m.M
	if Zg == 0 {
		goto bE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
iZ:
	Af = Fn9486(m, oz)
	a = m.M
	if Af == 0 {
		goto bE
	}
	eD = Af
	goto dS
iQ:
	Ai = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Ai {
		goto dT
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Aj
	if Aj != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dT:
	Ak = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < Ak {
		goto dU
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = Al
	if Al != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dU:
	Zh = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[228])))
	Zi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(Zi)+72))
	if Ah == 0 {
		goto i0
	}
	if kE == 0 {
		goto i1
	}
	Zj = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	cF = Zj
i2:
	oA = 0
	Am = 2153
	if cF == oA {
		p1 = Am
		p2 = oA
		goto aq
	}
	An = *(*int32)(unsafe.Add(a, uint32(A)+16))
	kF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if An <= kF {
		goto dV
	}
	if kF <= An>>1 {
		goto dV
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ao {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = Ao + 1
i3:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kF + 1
	Zl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(Zl+kF<<2))) = cF
i4:
	Ar = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ar {
		goto dW
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = As
	if As != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dW:
	Zp = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[215])))
	At = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < At {
		hw = oB
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = At + 1
	Zq = m.G1
	Zr = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[215])))
	hw = Zr
i5:
	if i == 0 {
		G = hw
		goto l
	}
	Au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Au {
		G = hw
		goto l
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Av
	if Av != 0 {
		G = hw
		goto l
	}
	Aw = hw
i6:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = Aw
l:
	Zs = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[229])))
	Zt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(Zt)+72))
	if Ay == 0 {
		goto i7
	}
	Zu = m.T0[Ay].(func(*base.Module, int32, int32) int32)(m, c, Ax)
	a = m.M
	dK = Zu
i8:
	kG = 0
	if dK != 0 {
		goto i9
	}
	KY = 2158
	KZ = l
	K0 = n
	K1 = kG
	goto bG
i0:
	if kE == 0 {
		goto ja
	}
	Zn = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	f7 = Zn
jb:
	if f7 != 0 {
		goto jc
	}
	p1 = 2156
	p2 = 0
	goto aq
i1:
	Zk = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	cF = Zk
	goto i2
dV:
	Zm = m.Env.PyList_Append(m, A, cF)
	a = m.M
	if Zm != -1 {
		goto i4
	}
	cc = 0
	Lj = cF
	Lk = Am
	Ll = oA
	Lm = cc
	Ln = cc
	Lo = cc
	Lp = cc
	Lq = cc
	Lr = cc
	Ls = cc
	Lt = cc
	Lu = cc
	Lv = cc
	Lw = cc
	goto bD
ja:
	Zo = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	f7 = Zo
	goto jb
jc:
	if i == 0 {
		G = f7
		goto l
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Ap {
		G = f7
		goto l
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Aq
	if Aq != 0 {
		G = f7
		goto l
	}
	Aw = f7
	goto i6
i7:
	Zv = m.Env.PyObject_GetAttr(m, c, Ax)
	a = m.M
	dK = Zv
	goto i8
i9:
	if n == 0 {
		goto aT
	}
	Az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Az {
		goto aT
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = AA
	if AA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aT:
	Zw = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[210])))
	AB = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < AB {
		cd = oC
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = AB + 1
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[210])))
	cd = Zy
jd:
	if l == 0 {
		goto aU
	}
	AC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < AC {
		goto aU
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = AD
	if AD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	Zz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Zz != 0 {
		goto je
	}
	y = cd
	H = dK
aV:
	aah = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[230])))
	aai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(aai)+72))
	if BG == 0 {
		goto jf
	}
	aaj = m.T0[BG].(func(*base.Module, int32, int32) int32)(m, c, BF)
	a = m.M
	d6 = aaj
jg:
	oO = 2169
	if d6 == 0 {
		pj = oO
		pk = kG
		goto au
	}
	BH = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[192])))
	oP = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[231])))
	aam = *(*int32)(unsafe.Add(a, uint32(oP)+12))
	hD = m.Env.X_PyDict_GetItem_KnownHash(m, aal, oP, aam)
	a = m.M
	if hD == 0 {
		goto jh
	}
	BI = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < BI {
		eG = hD
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = BI + 1
	eG = hD
dX:
	BL = 0
	BM = Fn9641(m, d6, eG)
	a = m.M
	if BL <= BM {
		goto ji
	}
	ce = 0
	gg = d6
	gh = eG
	gi = oO
	gj = BL
	gk = ce
	gl = ce
	gm = ce
	gn = ce
	gp = ce
	gq = ce
	gr = ce
	gs = ce
	gt = ce
	gu = ce
	gv = ce
	goto h
je:
	AE = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[192])))
	oD = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[232])))
	ZB = *(*int32)(unsafe.Add(a, uint32(oD)+12))
	hx = m.Env.X_PyDict_GetItem_KnownHash(m, ZA, oD, ZB)
	a = m.M
	if hx == 0 {
		goto jj
	}
	AF = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < AF {
		dL = hx
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = AF + 1
	dL = hx
dY:
	ZF = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[233])))
	ZG = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	AJ = *(*int32)(unsafe.Add(a, uint32(ZG)+72))
	if AJ == 0 {
		goto jk
	}
	ZH = m.T0[AJ].(func(*base.Module, int32, int32) int32)(m, dL, AI)
	a = m.M
	dM = ZH
jl:
	if dM != 0 {
		goto jm
	}
	eX = dL
	eY = 2162
	eZ = 0
	e0 = h
	e1 = d
	e2 = e
	e3 = f
	e4 = g
	e5 = cd
	e6 = dK
	e7 = G
	e8 = F
	e9 = E
	fa = A
	fb = at
	fc = D
	fd = B
	fe = c
	ff = C
	goto f
jj:
	AG = m.Env.PyErr_Occurred(m)
	a = m.M
	if AG == 0 {
		goto jn
	}
	ZC = m.G15
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)))
	ZE = m.Env.PyErr_GivenExceptionMatches(m, AG, ZD)
	a = m.M
	if ZE == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jn:
	AH = Fn9486(m, oD)
	a = m.M
	if AH == 0 {
		goto bI
	}
	dL = AH
	goto dY
jk:
	ZI = m.Env.PyObject_GetAttr(m, dL, AI)
	a = m.M
	dM = ZI
	goto jl
jm:
	AK = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < AK {
		goto dZ
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = AL
	if AL != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dZ:
	ZJ = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	ZK = m.G28
	if ZJ == ZK {
		goto jo
	}
	hy = dM
	f8 = 0
	AQ = -2147483646
	AR = sc
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f8
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZM
	d4 = Fn9476(m, hy, AR, AQ)
	a = m.M
	if f8 == 0 {
		goto aW
	}
	AS = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < AS {
		goto aW
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = AT
	if AT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aW:
	AU = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < AU {
		goto d0
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = AV
	if AV != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
d0:
	f9 = 0
	if d4 != 0 {
		goto jq
	}
	KV = 2162
	KW = 0
	KX = f9
	goto bH
jo:
	oE = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	oF = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	AM = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < AM {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = AM + 1
jr:
	AN = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < AN {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(oE))) = AN + 1
js:
	AO = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < AO {
		goto d1
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = AP
	if AP != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
d1:
	hy = oE
	f8 = oF
	AQ = 3
	AR = b + 48
	goto jp
jq:
	AW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < AW {
		goto d2
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = AX
	if AX != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
d2:
	AY = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[192])))
	oG = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[195])))
	ZO = *(*int32)(unsafe.Add(a, uint32(oG)+12))
	hz = m.Env.X_PyDict_GetItem_KnownHash(m, ZN, oG, ZO)
	a = m.M
	if hz == 0 {
		goto jt
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < AZ {
		dN = hz
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = AZ + 1
	dN = hz
d3:
	ZS = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[196])))
	ZT = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	A3 = *(*int32)(unsafe.Add(a, uint32(ZT)+72))
	if A3 == 0 {
		goto ju
	}
	ZU = m.T0[A3].(func(*base.Module, int32, int32) int32)(m, dN, A2)
	a = m.M
	aR = ZU
jv:
	A4 = 2163
	if aR != 0 {
		goto jw
	}
	A5 = 0
	KE = dN
	KF = A4
	KG = A5
	KH = f9
	KI = A5
	goto bL
jt:
	A0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if A0 == 0 {
		goto jx
	}
	ZP = m.G15
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)))
	ZR = m.Env.PyErr_GivenExceptionMatches(m, A0, ZQ)
	a = m.M
	if ZR == 0 {
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jx:
	A1 = Fn9486(m, oG)
	a = m.M
	if A1 == 0 {
		goto bK
	}
	dN = A1
	goto d3
ju:
	ZV = m.Env.PyObject_GetAttr(m, dN, A2)
	a = m.M
	aR = ZV
	goto jv
jw:
	A6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < A6 {
		goto d4
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = A7
	if A7 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
d4:
	oH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if oH == -1 {
		goto bM
	}
	ZW = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[235])))
	ZX = *(*int32)(unsafe.Add(a, uint32(oI)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(ZX)+52))
	if A8 == 0 {
		goto d5
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+8))
	if A9 == 0 {
		goto d5
	}
	ZY = m.T0[A9].(func(*base.Module, int32, int32) int32)(m, oI, oH)
	a = m.M
	eE = ZY
jy:
	if eE == 0 {
		goto bM
	}
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[236])))
	kH = m.Env.PyUnicode_Concat(m, Z1, eE)
	a = m.M
	if kH != 0 {
		goto jz
	}
	cG = 0
	py = eE
	pz = 2164
	pA = cG
	pB = f9
	pC = cG
	pD = cG
	pE = cG
	pF = cG
	pG = cG
	pH = cG
	pI = cG
	pJ = cG
	pK = cG
	pL = aR
	goto as
d5:
	ZZ = Fn9818(m, oI, oH)
	a = m.M
	eE = ZZ
	goto jy
jz:
	Ba = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < Ba {
		goto d6
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Bb
	if Bb != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
d6:
	Bc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Bc == -1 {
		goto bN
	}
	oJ = m.Env.PyLong_FromSsize_t(m, Bc<<3)
	a = m.M
	if oJ == 0 {
		goto bN
	}
	cH = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if cH == 0 {
		cI = 0
		pM = kH
		pN = oJ
		pO = A4
		pP = cI
		pQ = f9
		pR = cI
		pS = cI
		pT = cI
		pU = cI
		pV = cI
		pW = cI
		pX = cI
		pY = cI
		pZ = cI
		p0 = aR
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(cH)+16)) = kH
	Z2 = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[214])))
	Bd = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < Bd {
		Be = oK
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(oK))) = Bd + 1
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[214])))
	Be = Z4
jA:
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = oJ
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = Be
	Bf = 2163
	Bg = 0
	ga = m.Env.PySequence_Tuple(m, A)
	a = m.M
	if ga == 0 {
		d5 = 0
		lg = d5
		lh = d5
		li = cH
		lj = Bf
		lk = d5
		ll = d5
		lm = d5
		ln = d5
		lo = d5
		lp = Bg
		lq = h
		lr = d
		ls = e
		lt = f
		lu = g
		lv = cd
		lw = d4
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = d5
		lH = aR
		goto s
	}
	cJ = m.Env.PyNumber_Add(m, cH, ga)
	a = m.M
	if cJ == 0 {
		eF = 0
		lg = eF
		lh = ga
		li = cH
		lj = Bf
		lk = eF
		ll = eF
		lm = eF
		ln = eF
		lo = eF
		lp = Bg
		lq = h
		lr = d
		ls = e
		lt = f
		lu = g
		lv = cd
		lw = d4
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = eF
		lH = aR
		goto s
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Bh {
		goto d7
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Bi
	if Bi != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
d7:
	Bj = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Bj {
		goto d8
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Bk
	if Bk != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
d8:
	Z5 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(Z5)+64))
	if Bl == 0 {
		goto jB
	}
	oL = 0
	oM = 2163
	Z6 = m.G1
	Z7 = m.Env.Py_EnterRecursiveCall(m, Z6+9520)
	a = m.M
	if Z7 != 0 {
		ib = cJ
		ic = oM
		id = oL
		goto n
	}
	Bm = m.T0[Bl].(func(*base.Module, int32, int32, int32) int32)(m, aR, cJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Bm != 0 {
		gb = Bm
		goto d9
	}
	Z8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z8 != 0 {
		ib = cJ
		ic = oM
		id = oL
		goto n
	}
	Z9 = m.G1
	aaa = m.G16
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)))
	m.Env.PyErr_SetString(m, aab, Z9+36487)
	a = m.M
	ib = cJ
	ic = oM
	id = oL
	goto n
d9:
	Bp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Bp {
		goto ea
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Bq
	if Bq != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ea:
	Br = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Br {
		goto eb
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Bs
	if Bs != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
eb:
	Bt = 0
	hA = Fn9667(m, gb, d4, Bt)
	a = m.M
	if hA != 0 {
		goto jC
	}
	Bu = 0
	KE = gb
	KF = 2165
	KG = Bu
	KH = Bu
	KI = Bt
	goto bL
jB:
	Bn = 0
	Bo = m.Env.PyObject_Call(m, aR, cJ, Bn)
	a = m.M
	if Bo != 0 {
		gb = Bo
		goto d9
	}
	ib = cJ
	ic = 2163
	id = Bn
	goto n
jC:
	Bv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Bv {
		goto ec
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = Bw
	if Bw != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
ec:
	Bx = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Bx {
		goto ed
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = By
	if By != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ed:
	Bz = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[192])))
	oN = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[237])))
	aad = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	hB = m.Env.X_PyDict_GetItem_KnownHash(m, aac, oN, aad)
	a = m.M
	if hB == 0 {
		goto jD
	}
	BA = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < BA {
		hC = hB
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = BA + 1
	hC = hB
ee:
	BD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < BD {
		y = hC
		H = hA
		goto aV
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = BE
	if BE != 0 {
		y = hC
		H = hA
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	y = hC
	H = hA
	goto aV
jD:
	BB = m.Env.PyErr_Occurred(m)
	a = m.M
	if BB == 0 {
		goto jE
	}
	aae = m.G15
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)))
	aag = m.Env.PyErr_GivenExceptionMatches(m, BB, aaf)
	a = m.M
	if aag == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jE:
	BC = Fn9486(m, oN)
	a = m.M
	if BC == 0 {
		goto bO
	}
	hC = BC
	goto ee
jf:
	aak = m.Env.PyObject_GetAttr(m, c, BF)
	a = m.M
	d6 = aak
	goto jg
jh:
	BJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if BJ == 0 {
		goto jF
	}
	aan = m.G15
	aao = *(*int32)(unsafe.Add(a, uint32(aan)))
	aap = m.Env.PyErr_GivenExceptionMatches(m, BJ, aao)
	a = m.M
	if aap == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jF:
	BK = Fn9486(m, oP)
	a = m.M
	if BK == 0 {
		goto bP
	}
	eG = BK
	goto dX
ji:
	BN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < BN {
		goto ef
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = BO
	if BO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ef:
	BP = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < BP {
		goto eg
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = BQ
	if BQ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
eg:
	if BM == 0 {
		goto jG
	}
	BR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < BR {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = BR + 1
jH:
	BS = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[192])))
	oQ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[238])))
	aar = *(*int32)(unsafe.Add(a, uint32(oQ)+12))
	hE = m.Env.X_PyDict_GetItem_KnownHash(m, aaq, oQ, aar)
	a = m.M
	if hE == 0 {
		goto jI
	}
	BT = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < BT {
		cf = hE
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = BT + 1
	cf = hE
eh:
	BW = 0
	BX = Fn9677(m, y, cf)
	a = m.M
	if BW <= BX {
		goto jJ
	}
	cg = 0
	gg = cf
	gh = y
	gi = 2170
	gj = BW
	gk = cg
	gl = cg
	gm = cg
	gn = cg
	gp = cg
	gq = cg
	gr = cg
	gs = cg
	gt = cg
	gu = cg
	gv = cg
	goto h
d:
	aa0 = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[239])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CZ = *(*int32)(unsafe.Add(a, uint32(aa1)+72))
	if CZ == 0 {
		goto jK
	}
	aa2 = m.T0[CZ].(func(*base.Module, int32, int32) int32)(m, c, CY)
	a = m.M
	cQ = aa2
jL:
	C0 = 2176
	if cQ != 0 {
		goto jM
	}
	KY = C0
	KZ = w
	K0 = H
	K1 = 0
	goto bG
aX:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = o2
	goto d
jG:
	aaw = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[230])))
	aax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B7 = *(*int32)(unsafe.Add(a, uint32(aax)+72))
	if B7 == 0 {
		goto jN
	}
	aay = m.T0[B7].(func(*base.Module, int32, int32) int32)(m, c, B6)
	a = m.M
	d7 = aay
jO:
	oS = 0
	oT = 2171
	if d7 == oS {
		pj = oT
		pk = oS
		goto au
	}
	B8 = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[192])))
	oU = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[240])))
	aaB = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	hG = m.Env.X_PyDict_GetItem_KnownHash(m, aaA, oU, aaB)
	a = m.M
	if hG == 0 {
		goto jP
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < B9 {
		eH = hG
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = B9 + 1
	eH = hG
ei:
	Cc = 0
	Cd = Fn9641(m, d7, eH)
	a = m.M
	if Cc <= Cd {
		goto jQ
	}
	cL = 0
	hX = d7
	hY = oT
	hZ = Cc
	h0 = cL
	h1 = cL
	h2 = cL
	h3 = cL
	h4 = cL
	h5 = cL
	h6 = cL
	h7 = cL
	h8 = cL
	h9 = cL
	ia = eH
	goto o
jI:
	BU = m.Env.PyErr_Occurred(m)
	a = m.M
	if BU == 0 {
		goto jR
	}
	aas = m.G15
	aat = *(*int32)(unsafe.Add(a, uint32(aas)))
	aau = m.Env.PyErr_GivenExceptionMatches(m, BU, aat)
	a = m.M
	if aau == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jR:
	BV = Fn9486(m, oQ)
	a = m.M
	if BV == 0 {
		goto bQ
	}
	cf = BV
	goto eh
jJ:
	if BX == 0 {
		goto jS
	}
	BY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < BY {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = BY + 1
jT:
	aav = *(*int32)(unsafe.Add(a, uint32(cf)))
	oR = aav
	kI = y
jU:
	if 1073741823 < oR {
		cK = kI
		goto aY
	}
	B1 = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = B1
	if B1 != 0 {
		cK = kI
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	cK = kI
aY:
	B2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B2 {
		goto ej
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = B3
	if B3 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ej:
	hF = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < hF {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hF + 1
	if hF == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = hF
	if hF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aZ:
	B4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B4 {
		w = cK
		goto d
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = B5
	if B5 == 0 {
		o2 = cK
		goto aX
	}
	w = cK
	goto d
jS:
	BZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if !(BZ <= 1073741823) {
		cK = cf
		goto aY
	}
	B0 = BZ + 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = B0
	oR = B0
	kI = cf
	goto jU
jN:
	aaz = m.Env.PyObject_GetAttr(m, c, B6)
	a = m.M
	d7 = aaz
	goto jO
jP:
	Ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ca == 0 {
		goto jV
	}
	aaC = m.G15
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)))
	aaE = m.Env.PyErr_GivenExceptionMatches(m, Ca, aaD)
	a = m.M
	if aaE == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jV:
	Cb = Fn9486(m, oU)
	a = m.M
	if Cb == 0 {
		goto bR
	}
	eH = Cb
	goto ei
jQ:
	Ce = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < Ce {
		goto ek
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = Cf
	if Cf != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ek:
	Cg = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Cg {
		goto el
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = Ch
	if Ch != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
el:
	if Cd == 0 {
		goto jW
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Ci {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Ci + 1
jX:
	Cj = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[192])))
	oV = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[241])))
	aaG = *(*int32)(unsafe.Add(a, uint32(oV)+12))
	hH = m.Env.X_PyDict_GetItem_KnownHash(m, aaF, oV, aaG)
	a = m.M
	if hH == 0 {
		goto jY
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Ck {
		ch = hH
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = Ck + 1
	ch = hH
em:
	Cn = 0
	Co = Fn9677(m, y, ch)
	a = m.M
	if Cn <= Co {
		goto jZ
	}
	cM = 0
	hX = ch
	hY = 2172
	hZ = Cn
	h0 = cM
	h1 = cM
	h2 = cM
	h3 = cM
	h4 = cM
	h5 = cM
	h6 = cM
	h7 = cM
	h8 = cM
	h9 = cM
	ia = y
	goto o
jW:
	aaL = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[230])))
	aaM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cy = *(*int32)(unsafe.Add(a, uint32(aaM)+72))
	if Cy == 0 {
		goto j0
	}
	aaN = m.T0[Cy].(func(*base.Module, int32, int32) int32)(m, c, Cx)
	a = m.M
	d8 = aaN
j1:
	oX = 0
	oY = 2173
	if d8 == oX {
		pj = oY
		pk = oX
		goto au
	}
	Cz = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[192])))
	oZ = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[242])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(oZ)+12))
	hJ = m.Env.X_PyDict_GetItem_KnownHash(m, aaP, oZ, aaQ)
	a = m.M
	if hJ == 0 {
		goto j2
	}
	CA = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < CA {
		eI = hJ
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = CA + 1
	eI = hJ
en:
	CD = 0
	CE = Fn9641(m, d8, eI)
	a = m.M
	if CD <= CE {
		goto j3
	}
	ci = 0
	gg = eI
	gh = ci
	gi = oY
	gj = CD
	gk = ci
	gl = ci
	gm = ci
	gn = ci
	gp = ci
	gq = ci
	gr = ci
	gs = ci
	gt = ci
	gu = ci
	gv = d8
	goto h
jY:
	Cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Cl == 0 {
		goto j4
	}
	aaH = m.G15
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)))
	aaJ = m.Env.PyErr_GivenExceptionMatches(m, Cl, aaI)
	a = m.M
	if aaJ == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j4:
	Cm = Fn9486(m, oV)
	a = m.M
	if Cm == 0 {
		goto bS
	}
	ch = Cm
	goto em
jZ:
	if Co == 0 {
		goto j5
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Cp {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Cp + 1
j6:
	aaK = *(*int32)(unsafe.Add(a, uint32(ch)))
	oW = aaK
	kJ = y
j7:
	if 1073741823 < oW {
		cN = kJ
		goto a0
	}
	Cs = oW + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Cs
	if Cs != 0 {
		cN = kJ
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	cN = kJ
a0:
	Ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Ct {
		goto eo
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Cu
	if Cu != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
eo:
	hI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hI + 1
	if hI == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hI
	if hI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a1:
	Cv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Cv {
		w = cN
		goto d
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Cw
	if Cw == 0 {
		o2 = cN
		goto aX
	}
	w = cN
	goto d
j5:
	Cq = *(*int32)(unsafe.Add(a, uint32(ch)))
	if !(Cq <= 1073741823) {
		cN = ch
		goto a0
	}
	Cr = Cq + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Cr
	oW = Cr
	kJ = ch
	goto j7
j0:
	aaO = m.Env.PyObject_GetAttr(m, c, Cx)
	a = m.M
	d8 = aaO
	goto j1
j2:
	CB = m.Env.PyErr_Occurred(m)
	a = m.M
	if CB == 0 {
		goto j8
	}
	aaR = m.G15
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)))
	aaT = m.Env.PyErr_GivenExceptionMatches(m, CB, aaS)
	a = m.M
	if aaT == 0 {
		goto bT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j8:
	CC = Fn9486(m, oZ)
	a = m.M
	if CC == 0 {
		goto bT
	}
	eI = CC
	goto en
j3:
	CF = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < CF {
		goto ep
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = CG
	if CG != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ep:
	CH = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < CH {
		goto eq
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = CI
	if CI != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
eq:
	if CE == 0 {
		w = y
		goto d
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CJ {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = CJ + 1
j9:
	CK = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[192])))
	o0 = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[243])))
	aaV = *(*int32)(unsafe.Add(a, uint32(o0)+12))
	hK = m.Env.X_PyDict_GetItem_KnownHash(m, aaU, o0, aaV)
	a = m.M
	if hK == 0 {
		goto ka
	}
	CL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < CL {
		cj = hK
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = CL + 1
	cj = hK
er:
	CO = 0
	CP = Fn9677(m, y, cj)
	a = m.M
	if CO <= CP {
		goto kb
	}
	cO = 0
	Kr = 2174
	Ks = CO
	Kt = cO
	Ku = cO
	Kv = cO
	Kw = cO
	Kx = cO
	Ky = cO
	Kz = cO
	KA = cO
	KB = cO
	KC = cO
	KD = cj
	goto bU
ka:
	CM = m.Env.PyErr_Occurred(m)
	a = m.M
	if CM == 0 {
		goto kc
	}
	aaW = m.G15
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)))
	aaY = m.Env.PyErr_GivenExceptionMatches(m, CM, aaX)
	a = m.M
	if aaY == 0 {
		goto bV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kc:
	CN = Fn9486(m, o0)
	a = m.M
	if CN == 0 {
		goto bV
	}
	cj = CN
	goto er
kb:
	if CP == 0 {
		goto kd
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CQ {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = CQ + 1
ke:
	aaZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	o1 = aaZ
	kK = y
kf:
	if 1073741823 < o1 {
		cP = kK
		goto a2
	}
	CT = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = CT
	if CT != 0 {
		cP = kK
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	cP = kK
a2:
	CU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CU {
		goto es
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = CV
	if CV != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
es:
	hL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL + 1
	if hL == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hL
	if hL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a3:
	CW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < CW {
		w = cP
		goto d
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = CX
	if CX != 0 {
		w = cP
		goto d
	}
	o2 = cP
	goto aX
kd:
	CR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if !(CR <= 1073741823) {
		cP = cj
		goto a2
	}
	CS = CR + 1
	*(*int32)(unsafe.Add(a, uint32(cj))) = CS
	o1 = CS
	kK = cj
	goto kf
jK:
	aa3 = m.Env.PyObject_GetAttr(m, c, CY)
	a = m.M
	cQ = aa3
	goto jL
jM:
	C1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C1 {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C1 + 1
kg:
	C2 = 0
	C3 = Fn9677(m, cQ, w)
	a = m.M
	if !(C2 <= C3) {
		ck = 0
		K2 = cQ
		K3 = w
		K4 = C0
		K5 = w
		K6 = H
		K7 = C2
		K8 = ck
		K9 = ck
		La = ck
		Lb = ck
		Lc = ck
		Ld = ck
		Le = ck
		Lf = ck
		Lg = ck
		Lh = ck
		Li = ck
		goto bF
	}
	if C3 == 0 {
		goto kh
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < C4 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = C4 + 1
ki:
	aa4 = *(*int32)(unsafe.Add(a, uint32(w)))
	o3 = aa4
	kL = cQ
kj:
	if 1073741823 < o3 {
		I = kL
		goto a4
	}
	C7 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = C7
	if C7 != 0 {
		I = kL
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = kL
a4:
	C8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < C8 {
		goto et
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = C9
	if C9 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
et:
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hM + 1
	if hM == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hM
	if hM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	if g == 0 {
		goto a6
	}
	Da = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Da {
		goto a6
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Db
	if Db != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a6:
	aa5 = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[244])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dd = *(*int32)(unsafe.Add(a, uint32(aa6)+72))
	if Dd == 0 {
		goto kk
	}
	aa7 = m.T0[Dd].(func(*base.Module, int32, int32) int32)(m, c, Dc)
	a = m.M
	cR = aa7
kl:
	if cR != 0 {
		goto km
	}
	aS = 0
	Dh = aS
	Di = aS
	Dj = aS
	Dk = aS
	Dl = aS
	Dm = aS
	Dn = aS
	Do = aS
	Dp = aS
	Dq = aS
	Dr = aS
	Ds = aS
	Dt = aS
	Du = aS
kn:
	eJ = 0
	J2 = Dh
	J3 = Di
	J4 = 2177
	J5 = eJ
	J6 = eJ
	J7 = eJ
	J8 = eJ
	J9 = eJ
	Ka = d
	Kb = e
	Kc = f
	Kd = eJ
	Ke = Dj
	Kf = Dk
	Kg = Dl
	Kh = Dm
	Ki = Dn
	Kj = Do
	Kk = Dp
	Kl = Dq
	Km = Dr
	Kn = Ds
	Ko = Dt
	Kp = Du
	Kq = eJ
	goto bW
kh:
	C5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C5 {
		I = w
		goto a4
	}
	C6 = C5 + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = C6
	o3 = C6
	kL = w
	goto kj
kk:
	aa8 = m.Env.PyObject_GetAttr(m, c, Dc)
	a = m.M
	cR = aa8
	goto kl
ko:
	if Dg == 0 {
		goto kp
	}
	Dv = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Dv {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = Dv + 1
kq:
	aa9 = *(*int32)(unsafe.Add(a, uint32(w)))
	o4 = aa9
	kM = cR
kr:
	if 1073741823 < o4 {
		J = kM
		goto a7
	}
	Dy = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Dy
	if Dy != 0 {
		J = kM
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	J = kM
a7:
	Dz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Dz {
		goto eu
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = DA
	if DA != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
eu:
	hN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hN + 1
	if hN == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hN
	if hN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	if f == 0 {
		goto a9
	}
	DB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < DB {
		goto a9
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = DC
	if DC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a9:
	DD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < DD {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = DD + 1
ks:
	DE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DE
	aba = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, abb, b+48, int32(-2147483647), DE)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < DF {
		goto ev
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = DG
	if DG != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ev:
	kN = 0
	if aI != 0 {
		goto kt
	}
	a9 = 0
	Jd = a9
	Je = kN
	Jf = a9
	Jg = a9
	Jh = a9
	Ji = a9
	Jj = a9
	Jk = a9
	Jl = a9
	Jm = a9
	Jn = a9
	Jo = a9
	Jp = a9
	goto bZ
km:
	De = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < De {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = De + 1
ku:
	Df = 0
	Dg = Fn9677(m, cR, w)
	a = m.M
	if Df <= Dg {
		goto ko
	}
	cl = 0
	Dh = cR
	Di = cl
	Dj = Df
	Dk = cl
	Dl = cl
	Dm = cl
	Dn = cl
	Do = cl
	Dp = cl
	Dq = cl
	Dr = cl
	Ds = cl
	Dt = cl
	Du = w
	goto kn
kp:
	Dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Dw {
		J = w
		goto a7
	}
	Dx = Dw + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Dx
	o4 = Dx
	kM = w
	goto kr
kt:
	DH = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	abc = m.G21
	if DH == abc {
		goto kv
	}
	abd = m.G20
	if DH != abd {
		goto kw
	}
	DI = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if DI != 2 {
		hO = DI
		goto ew
	}
	DJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(DJ)))
	DK = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < DK {
		DL = DJ
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(kO))) = DK + 1
	abe = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	DL = abe
kx:
	o5 = *(*int32)(unsafe.Add(a, uint32(DL)+4))
	DM = *(*int32)(unsafe.Add(a, uint32(o5)))
	if DM <= 1073741823 {
		DS = DM
		o8 = o5
		DT = kO
		goto ex
	}
	hP = o5
	hQ = kO
ey:
	DU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < DU {
		aA = hP
		aw = hQ
		goto y
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = DV
	if DV == 0 {
		D1 = aI
		D2 = hP
		D3 = hQ
		goto ez
	}
	aA = hP
	aw = hQ
y:
	if e == 0 {
		goto ba
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D4 {
		goto ba
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D5
	if D5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	if d == 0 {
		goto bb
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D6 {
		goto bb
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D7
	if D7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	D8 = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[192])))
	pa = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[195])))
	abq = *(*int32)(unsafe.Add(a, uint32(pa)+12))
	hS = m.Env.X_PyDict_GetItem_KnownHash(m, abp, pa, abq)
	a = m.M
	if hS == 0 {
		goto ky
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < D9 {
		dO = hS
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = D9 + 1
	dO = hS
eA:
	abu = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[196])))
	abv = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	Ed = *(*int32)(unsafe.Add(a, uint32(abv)+72))
	if Ed == 0 {
		goto kz
	}
	abw = m.T0[Ed].(func(*base.Module, int32, int32) int32)(m, dO, Ec)
	a = m.M
	aJ = abw
kA:
	Ee = 2179
	if aJ != 0 {
		goto kB
	}
	d9 = 0
	Id = d9
	Ie = dO
	If = Ee
	Ig = d9
	Ih = d9
	Ii = d9
	Ij = d9
	Ik = d9
	Il = h
	Im = aA
	In = aw
	Io = J
	Ip = I
	Iq = w
	Ir = H
	Is = G
	It = F
	Iu = E
	Iv = A
	Iw = at
	Ix = D
	Iy = C
	Iz = c
	IA = B
	IB = d9
	IC = d9
	goto cb
ez:
	m.Env.X_Py_Dealloc(m, D1)
	a = m.M
	aA = D2
	aw = D3
	goto y
kC:
	DW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < DW {
		goto eB
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = DX
	if DX != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
eB:
	abm = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(abm)+112))
	eK = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	if eK != 0 {
		goto kD
	}
	I8 = 0
	goto b0
z:
	bb = 0
	Jq = aI
	Jr = bb
	Js = kQ
	Jt = bb
	Ju = bb
	Jv = bb
	Jw = bb
	Jx = bb
	Jy = bb
	Jz = bb
	JA = bb
	JB = bb
	JC = bb
	JD = bb
	goto bY
kw:
	ba = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	if ba != 0 {
		goto kC
	}
	kQ = kN
	goto z
ex:
	*(*int32)(unsafe.Add(a, uint32(o8))) = DS + 1
	hP = o8
	hQ = DT
	goto ey
kE:
	kP = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	DQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < DQ {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = DQ + 1
kF:
	o7 = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	DR = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741824 <= DR {
		hP = o7
		hQ = kP
		goto ey
	}
	DS = DR
	o8 = o7
	DT = kP
	goto ex
ew:
	if hO < 3 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	abf = m.G1
	abg = m.G38
	abh = *(*int32)(unsafe.Add(a, uint32(abg)))
	abi = m.Env.PyErr_Format(m, abh, abf+88972, b)
	a = m.M
	kQ = kN
	goto z
kv:
	DN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if DN == 2 {
		goto kE
	}
	hO = DN
	goto ew
kG:
	o6 = 0
	if hO < o6 {
		kQ = o6
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hO
	DO = m.G1
	if hO == 1 {
		goto kH
	}
	DP = 18628
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = DO + DP
	abj = m.G38
	abk = *(*int32)(unsafe.Add(a, uint32(abj)))
	abl = m.Env.PyErr_Format(m, abk, DO+37992, b+16)
	a = m.M
	kQ = o6
	goto z
kH:
	DP = 89434
	goto kI
kD:
	hR = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	if hR == 0 {
		I8 = 1
		goto b0
	}
	DY = 0
	abn = m.T0[o9].(func(*base.Module, int32) int32)(m, ba)
	a = m.M
	abo = Fn9627(m, abn, 2)
	a = m.M
	if !(DY <= abo) {
		eL = 0
		lg = eL
		lh = eK
		li = ba
		lj = 2178
		lk = eL
		ll = eL
		lm = eL
		ln = eL
		lo = eL
		lp = DY
		lq = h
		lr = d
		ls = e
		lt = J
		lu = I
		lv = w
		lw = H
		lx = G
		ly = F
		lz = E
		lA = A
		lB = at
		lC = D
		lD = B
		lE = c
		lF = C
		lG = eL
		lH = hR
		goto s
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < DZ {
		aA = hR
		aw = eK
		goto y
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = D0
	if D0 != 0 {
		aA = hR
		aw = eK
		goto y
	}
	D1 = ba
	D2 = hR
	D3 = eK
	goto ez
ky:
	Ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ea == 0 {
		goto kJ
	}
	abr = m.G15
	abs = *(*int32)(unsafe.Add(a, uint32(abr)))
	abt = m.Env.PyErr_GivenExceptionMatches(m, Ea, abs)
	a = m.M
	if abt == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kJ:
	Eb = Fn9486(m, pa)
	a = m.M
	if Eb == 0 {
		goto b2
	}
	dO = Eb
	goto eA
kz:
	abx = m.Env.PyObject_GetAttr(m, dO, Ec)
	a = m.M
	aJ = abx
	goto kA
kB:
	Ef = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Ef {
		goto eC
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Eg
	if Eg != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
eC:
	Eh = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[192])))
	pb = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[246])))
	abz = *(*int32)(unsafe.Add(a, uint32(pb)+12))
	hT = m.Env.X_PyDict_GetItem_KnownHash(m, aby, pb, abz)
	a = m.M
	if hT == 0 {
		goto kK
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Ei {
		bc = hT
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = Ei + 1
	bc = hT
eD:
	El = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[192])))
	pc = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[247])))
	abE = *(*int32)(unsafe.Add(a, uint32(pc)+12))
	hU = m.Env.X_PyDict_GetItem_KnownHash(m, abD, pc, abE)
	a = m.M
	if hU == 0 {
		goto kL
	}
	Em = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Em {
		cm = hU
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = Em + 1
	cm = hU
eE:
	abI = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[248])))
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Eq = *(*int32)(unsafe.Add(a, uint32(abJ)+72))
	if Eq == 0 {
		goto kM
	}
	abK = m.T0[Eq].(func(*base.Module, int32, int32) int32)(m, c, Ep)
	a = m.M
	cn = abK
kN:
	hV = 0
	if cn != 0 {
		goto kO
	}
	dP = 0
	Et = dP
	Eu = dP
	Ev = dP
	Ew = dP
	Ex = dP
	Ey = dP
	Ez = dP
	EA = dP
	EB = dP
kP:
	eb = 0
	bk = b
	bl = Et
	bm = bc
	aT = aJ
	bn = t
	bo = 2181
	bp = Eu
	bq = Ev
	br = Ew
	bs = Ex
	bt = Ey
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = Ez
	bM = eb
	bN = eb
	bO = eb
	bP = eb
	bQ = eb
	bR = eb
	bS = eb
	bT = eb
	bU = EA
	bV = cm
	bW = EB
	goto b
kK:
	Ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ej == 0 {
		goto kQ
	}
	abA = m.G15
	abB = *(*int32)(unsafe.Add(a, uint32(abA)))
	abC = m.Env.PyErr_GivenExceptionMatches(m, Ej, abB)
	a = m.M
	if abC == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kQ:
	Ek = Fn9486(m, pb)
	a = m.M
	if Ek == 0 {
		goto b3
	}
	bc = Ek
	goto eD
kL:
	En = m.Env.PyErr_Occurred(m)
	a = m.M
	if En == 0 {
		goto kR
	}
	abF = m.G15
	abG = *(*int32)(unsafe.Add(a, uint32(abF)))
	abH = m.Env.PyErr_GivenExceptionMatches(m, En, abG)
	a = m.M
	if abH == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kR:
	Eo = Fn9486(m, pc)
	a = m.M
	if Eo == 0 {
		goto b4
	}
	cm = Eo
	goto eE
kM:
	abL = m.Env.PyObject_GetAttr(m, c, Ep)
	a = m.M
	cn = abL
	goto kN
kS:
	abQ = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[230])))
	abR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(abR)+72))
	if ED == 0 {
		goto kT
	}
	abS = m.T0[ED].(func(*base.Module, int32, int32) int32)(m, c, EC)
	a = m.M
	dQ = abS
kU:
	if dQ != 0 {
		goto kV
	}
	ec = 0
	Qy = b
	Qz = ec
	QA = bc
	QB = aJ
	QC = t
	QD = 2182
	QE = ec
	QF = ec
	QG = ec
	QH = ec
	QI = ec
	QJ = hV
	QK = h
	QL = aA
	QM = aw
	QN = J
	QO = I
	QP = w
	QQ = H
	QR = G
	QS = F
	QT = E
	QU = A
	QV = at
	QW = D
	QX = B
	QY = c
	QZ = C
	Q0 = ec
	Q1 = cS
	Q2 = cn
	Q3 = cm
	Q4 = ec
	goto bo
kO:
	abM = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[249])))
	abN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Es = *(*int32)(unsafe.Add(a, uint32(abN)+72))
	if Es == 0 {
		goto kW
	}
	abO = m.T0[Es].(func(*base.Module, int32, int32) int32)(m, c, Er)
	a = m.M
	cS = abO
kX:
	if cS != 0 {
		goto kS
	}
	ea = 0
	Et = ea
	Eu = ea
	Ev = ea
	Ew = ea
	Ex = ea
	Ey = ea
	Ez = ea
	EA = cn
	EB = ea
	goto kP
kW:
	abP = m.Env.PyObject_GetAttr(m, c, Er)
	a = m.M
	cS = abP
	goto kX
kT:
	abT = m.Env.PyObject_GetAttr(m, c, EC)
	a = m.M
	dQ = abT
	goto kU
kV:
	abU = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[250])))
	abV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EF = *(*int32)(unsafe.Add(a, uint32(abV)+72))
	if EF == 0 {
		goto kY
	}
	abW = m.T0[EF].(func(*base.Module, int32, int32) int32)(m, c, EE)
	a = m.M
	ed = abW
kZ:
	if ed != 0 {
		goto k0
	}
	ee = 0
	Q5 = b
	Q6 = ee
	Q7 = bc
	Q8 = aJ
	Q9 = t
	Ra = 2183
	Rb = ee
	Rc = ee
	Rd = ee
	Re = ee
	Rf = ee
	Rg = hV
	Rh = h
	Ri = aA
	Rj = aw
	Rk = J
	Rl = I
	Rm = w
	Rn = H
	Ro = G
	Rp = F
	Rq = E
	Rr = A
	Rs = at
	Rt = D
	Ru = B
	Rv = c
	Rw = C
	Rx = ee
	Ry = dQ
	Rz = cS
	RA = cn
	RB = cm
	RC = ee
	goto bn
kY:
	abX = m.Env.PyObject_GetAttr(m, c, EE)
	a = m.M
	ed = abX
	goto kZ
k0:
	EG = m.Env.PyObject_Size(m, aw)
	a = m.M
	if EG == -1 {
		goto b8
	}
	dR = m.Env.PyLong_FromSsize_t(m, EG)
	a = m.M
	if dR == 0 {
		goto b8
	}
	EH = m.Env.PyObject_Size(m, H)
	a = m.M
	if EH == -1 {
		goto b9
	}
	ef = m.Env.PyLong_FromSsize_t(m, EH)
	a = m.M
	if ef == 0 {
		goto b9
	}
	abY = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[251])))
	abZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(abZ)+72))
	if EJ == 0 {
		goto k1
	}
	ab0 = m.T0[EJ].(func(*base.Module, int32, int32) int32)(m, c, EI)
	a = m.M
	eM = ab0
k2:
	if eM == 0 {
		goto ca
	}
	EK = m.Env.PyObject_Size(m, eM)
	a = m.M
	if EK != -1 {
		goto k3
	}
	eg = 0
	IW = eg
	IX = eg
	IY = eg
	IZ = eg
	I0 = eg
	I1 = eg
	I2 = eg
	I3 = eM
	I4 = ef
	I5 = dR
	I6 = eg
	goto b5
k1:
	ab1 = m.Env.PyObject_GetAttr(m, c, EI)
	a = m.M
	eM = ab1
	goto k2
k3:
	EL = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < EL {
		goto eF
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = EM
	if EM != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
eF:
	gc = m.Env.PyLong_FromSsize_t(m, EK)
	a = m.M
	if gc == 0 {
		goto ca
	}
	ab2 = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(ab2)+uint32(_consts[252])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EO = *(*int32)(unsafe.Add(a, uint32(ab3)+72))
	if EO == 0 {
		goto k4
	}
	ab4 = m.T0[EO].(func(*base.Module, int32, int32) int32)(m, c, EN)
	a = m.M
	eN = ab4
k5:
	if eN != 0 {
		goto k6
	}
	dS = 0
	ER = dS
	ES = dS
	ET = dS
	EU = dS
	EV = dS
	EW = dS
	EX = dS
	EY = dS
	EZ = dS
k7:
	bk = b
	bl = ER
	bm = bc
	aT = aJ
	bn = t
	bo = 2185
	bp = ES
	bq = ET
	br = EU
	bs = EV
	bt = EW
	bu = hV
	bv = h
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = EX
	bM = 0
	bN = EY
	bO = gc
	bP = ef
	bQ = dR
	bR = ed
	bS = dQ
	bT = cS
	bU = cn
	bV = cm
	bW = EZ
	goto b
k4:
	ab5 = m.Env.PyObject_GetAttr(m, c, EN)
	a = m.M
	eN = ab5
	goto k5
k8:
	aca = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	acb = m.G28
	if aca == acb {
		goto k9
	}
	hW = aJ
	ge = 0
	E4 = -2147483628
	E5 = kg
la:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eN
	acc = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = acd
	eO = Fn9476(m, hW, E5, E4)
	a = m.M
	if ge == 0 {
		goto bc
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < E6 {
		goto bc
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = E7
	if E7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bc:
	E8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < E8 {
		goto eG
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = E9
	if E9 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eG:
	Fa = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Fa {
		goto eH
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Fb
	if Fb != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
eH:
	Fc = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Fc {
		goto eI
	}
	Fd = Fc + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Fd
	if Fd != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
eI:
	Fe = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Fe {
		goto eJ
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Ff
	if Ff != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
eJ:
	Fg = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < Fg {
		goto eK
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = Fh
	if Fh != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
eK:
	Fi = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Fi {
		goto eL
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Fj
	if Fj != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
eL:
	Fk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Fk {
		goto eM
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Fl
	if Fl != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
eM:
	Fm = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < Fm {
		goto eN
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = Fn
	if Fn != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
eN:
	Fo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Fo {
		goto eO
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = Fp
	if Fp != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
eO:
	Fq = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Fq {
		goto eP
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Fr
	if Fr != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
eP:
	Fs = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Fs {
		goto eQ
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Ft
	if Ft != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eQ:
	Fu = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Fu {
		goto eR
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Fv
	if Fv != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
eR:
	ei = 0
	if eO != 0 {
		goto lb
	}
	Hp = Ee
	Hq = ei
	Hr = h
	goto ce
k6:
	ab6 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[253])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	EQ = *(*int32)(unsafe.Add(a, uint32(ab7)+72))
	if EQ == 0 {
		goto lc
	}
	ab8 = m.T0[EQ].(func(*base.Module, int32, int32) int32)(m, c, EP)
	a = m.M
	gd = ab8
ld:
	if gd != 0 {
		goto k8
	}
	eh = 0
	ER = eh
	ES = eh
	ET = eh
	EU = eh
	EV = eh
	EW = eh
	EX = eh
	EY = eN
	EZ = eh
	goto k7
lc:
	ab9 = m.Env.PyObject_GetAttr(m, c, EP)
	a = m.M
	gd = ab9
	goto ld
k9:
	pd = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	pe = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	E0 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < E0 {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(pe))) = E0 + 1
le:
	E1 = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < E1 {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(pd))) = E1 + 1
lf:
	E2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < E2 {
		goto eS
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = E3
	if E3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eS:
	hW = pd
	ge = pe
	E4 = 21
	E5 = b + 48
	goto la
lb:
	if h == 0 {
		goto bd
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Fw {
		goto bd
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Fx
	if Fx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bd:
	ace = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[189])))
	acf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(acf)+72))
	if Fz == 0 {
		goto lg
	}
	acg = m.T0[Fz].(func(*base.Module, int32, int32) int32)(m, l0, Fy)
	a = m.M
	co = acg
lh:
	FA = 2187
	if co == 0 {
		ej = FA
		ek = ei
		goto c
	}
	FB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FB {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = FB + 1
li:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	aci = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	kR = m.Env.PyObject_VectorcallMethod(m, acj, b+48, int32(-2147483646), int32(0))
	a = m.M
	FC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FC {
		goto be
	}
	pf = FC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pf
	if pf != 0 {
		FE = pf
		goto lj
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < FD {
		goto be
	}
	FE = FD
lj:
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = FF
	if FF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
be:
	if kR == 0 {
		ej = FA
		ek = ei
		goto c
	}
	FG = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < FG {
		goto eT
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = FH
	if FH != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
eT:
	ack = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[189])))
	acl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(acl)+72))
	if FJ == 0 {
		goto lk
	}
	acm = m.T0[FJ].(func(*base.Module, int32, int32) int32)(m, l0, FI)
	a = m.M
	cp = acm
ll:
	FK = 2188
	if cp == 0 {
		ej = FK
		ek = ei
		goto c
	}
	FL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FL {
		goto lm
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = FL + 1
lm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	aco = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(aco)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	kS = m.Env.PyObject_VectorcallMethod(m, acp, b+48, int32(-2147483646), int32(0))
	a = m.M
	FM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FM {
		goto bf
	}
	pg = FM + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pg
	if pg != 0 {
		FO = pg
		goto ln
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	FN = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < FN {
		goto bf
	}
	FO = FN
ln:
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = FP
	if FP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bf:
	if kS == 0 {
		ej = FK
		ek = ei
		goto c
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < FQ {
		goto eU
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = FR
	if FR != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
eU:
	acq = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[189])))
	acr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	FT = *(*int32)(unsafe.Add(a, uint32(acr)+72))
	if FT == 0 {
		goto lo
	}
	acs = m.T0[FT].(func(*base.Module, int32, int32) int32)(m, l0, FS)
	a = m.M
	cq = acs
lp:
	FU = 2189
	if cq == 0 {
		ej = FU
		ek = ei
		goto c
	}
	FV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FV {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = FV + 1
lq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	acu = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	kT = m.Env.PyObject_VectorcallMethod(m, acv, b+48, int32(-2147483646), int32(0))
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FW {
		goto bg
	}
	ph = FW + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ph
	if ph != 0 {
		FY = ph
		goto lr
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	FX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FX {
		goto bg
	}
	FY = FX
lr:
	FZ = FY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = FZ
	if FZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bg:
	if kT == 0 {
		ej = FU
		ek = ei
		goto c
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < F0 {
		goto eV
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = F1
	if F1 != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
eV:
	acw = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[189])))
	acx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F3 = *(*int32)(unsafe.Add(a, uint32(acx)+72))
	if F3 == 0 {
		goto ls
	}
	acy = m.T0[F3].(func(*base.Module, int32, int32) int32)(m, l0, F2)
	a = m.M
	a3 = acy
lt:
	if a3 != 0 {
		goto lu
	}
	ej = 2190
	ek = ei
	goto c
lg:
	ach = m.Env.PyObject_GetAttr(m, l0, Fy)
	a = m.M
	co = ach
	goto lh
lk:
	acn = m.Env.PyObject_GetAttr(m, l0, FI)
	a = m.M
	cp = acn
	goto ll
lo:
	act = m.Env.PyObject_GetAttr(m, l0, FS)
	a = m.M
	cq = act
	goto lp
ls:
	acz = m.Env.PyObject_GetAttr(m, l0, F2)
	a = m.M
	a3 = acz
	goto lt
lu:
	F4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < F4 {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = F4 + 1
lv:
	acA = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[251])))
	acB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F6 = *(*int32)(unsafe.Add(a, uint32(acB)+72))
	if F6 == 0 {
		goto lw
	}
	acC = m.T0[F6].(func(*base.Module, int32, int32) int32)(m, c, F5)
	a = m.M
	gf = acC
lx:
	if gf != 0 {
		goto ly
	}
	aB = 0
	bk = b
	bl = aB
	bm = aB
	aT = a3
	bn = t
	bo = 2190
	bp = aB
	bq = aB
	br = aB
	bs = aB
	bt = aB
	bu = aB
	bv = eO
	bw = aA
	bx = aw
	by = J
	bz = I
	bA = w
	bB = H
	bC = G
	bD = F
	bE = E
	bF = A
	bG = at
	bH = D
	bI = B
	bJ = c
	bK = C
	bL = aB
	bM = a3
	bN = aB
	bO = aB
	bP = aB
	bQ = aB
	bR = aB
	bS = aB
	bT = aB
	bU = aB
	bV = aB
	bW = aB
	goto b
lw:
	acD = m.Env.PyObject_GetAttr(m, c, F5)
	a = m.M
	gf = acD
	goto lx
ly:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gf
	acE = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	kU = m.Env.PyObject_VectorcallMethod(m, acF, b+48, int32(-2147483646), int32(0))
	a = m.M
	F7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < F7 {
		goto eW
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = F8
	if F8 != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
eW:
	F9 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < F9 {
		goto eX
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Ga
	if Ga != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eX:
	Gb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Gb {
		goto eY
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Gc
	if Gc != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
eY:
	if kU == 0 {
		ej = 2190
		ek = 0
		goto c
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < Gd {
		dz = kx
		h = eO
		d = aA
		e = aw
		f = J
		g = I
		l = w
		n = H
		i = G
		j = F
		k = E
		o = A
		p = at
		q = D
		r = C
		s = c
		goto X
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = Ge
	if Ge != 0 {
		dz = kx
		h = eO
		d = aA
		e = aw
		f = J
		g = I
		l = w
		n = H
		i = G
		j = F
		k = E
		o = A
		p = at
		q = D
		r = C
		s = c
		goto X
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
	dz = kx
	h = eO
	d = aA
	e = aw
	f = J
	g = I
	l = w
	n = H
	i = G
	j = F
	k = E
	o = A
	p = at
	q = D
	r = C
	s = c
	goto X
fh:
	Jc = 89434
	goto fi
}
