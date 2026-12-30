//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p38"
	"unsafe"
)

func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aG, b, Q, aH, aI, aJ, R, B, C, X, aK, j, D, aL, aM, aN int32
	var aO, aP, E, Y, aQ, Z, c, aR, F, aS, x, aa, aT, aU, aV, aW int32
	var ab, aX, y, ac, aY, ad, ae, af, ag, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, ah, bb, ai, G, bc, bd, aj, ak, be, bf, S int32
	var al, g, bg, bh, H, bi, bj, bk, bl, bm, I, am, bn, an, d, bo int32
	var r, s, t, u, v, ao, ap, bp, z, T, aq, bq, br, bs, ar, as int32
	var bt, A, U, at, bu, bv, bw, au, av, h, bx, J, by, bz, bA, bB int32
	var bC, K, aw, bD, ax, e, bE, V, L, W, bF, i, ay, bG, az, aA int32
	var bH, bI, N, bJ, bK, bL, bM, bN, O, aB, bO, aC, f, bP, P, aD int32
	var bQ, k, l, n, o, p, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, w, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, aE, ch, ci, cj, ck, cl, cm, cn, co int64
	var aF, q int64
	aG = m.G0
	b = aG - 160
	m.G0 = b
	Q = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bV
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 159
	if aH != 2 {
		goto i
	}
	R = Q + 526440
j:
	B = b + 149
	C = b + 121
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	j = m.Env.PyObject_GetAttr(m, X, aK)
	a = m.M
	if j != 0 {
		goto k
	}
	D = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if D == 0 {
		goto l
	}
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	if aN == 2 {
		goto m
	}
	Fn187(m, b+159)
	a = m.M
m:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	if aM == aP {
		goto n
	}
	E = b + 80
	Y = 0
	aQ = m.G0
	Z = 48
	c = aQ - Z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Y)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aR)
	Fn3039(m, c+36, c+47)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = bZ
	m.G0 = c + Z
o:
	F = b + 80
	b0 = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b3
	aS = m.G4
	x = *(*int32)(unsafe.Add(a, uint32(aS)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
p:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if aT == 3 {
		goto q
	}
	aU = Fn615(m, b+40)
	a = m.M
	ab = aU
r:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	y = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
s:
	aY = m.Env.PyErr_GivenExceptionMatches(m, y, x)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
c:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	if aY != 0 {
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+41))
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+3)) = a0
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+69)))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	k = a5
	l = a3
	n = a4
	o = a6
	p = a7
	q = b4
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bU)
u:
	m.G0 = b + 160
	return
i:
	aI = m.G1
	aJ = Fn3026(m, aI+526436, b+72)
	a = m.M
	R = aJ
	goto j
v:
	Fn193(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn193(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bQ = m.G1
	Fn167(m, bQ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G1
	Fn217(m, aD+211340, 81, aD+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bx = m.Env.PyList_Append(m, h, l2)
	a = m.M
	if -1 < bx {
		goto A
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto B
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	if bA == 2 {
		goto C
	}
	Fn187(m, b+159)
	a = m.M
C:
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[3])))
	if bz == bC {
		goto w
	}
	K = b + 8
	aw = 0
	bD = m.G0
	ax = 48
	e = bD - ax
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aw)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bE)
	Fn3039(m, e+36, e+47)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = cc
	m.G0 = e + ax
D:
	V = 8
	L = b + V
	cd = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	W = m.G1
	bF = m.G0
	i = bF - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 206281
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = W + 525636
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 72
	ay = m.G2
	aE = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ay+28)<<(uint(aE)%64) | base.I64_extend_i32_u(i+V)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ay+V)<<(uint(aE)%64) | base.I64_extend_i32_u(i)
	bG = m.G1
	Fn217(m, bG+3518, i+16, W+526484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	al = 0
	g = m.Env.PyList_New(m, al)
	a = m.M
	if g == al {
		goto y
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = m.Env.PyObject_SetAttr(m, X, bg, g)
	a = m.M
	if -1 < bh {
		goto E
	}
	H = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if H == 0 {
		goto F
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	if bk == 2 {
		goto G
	}
	Fn187(m, b+159)
	a = m.M
G:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[3])))
	if bj == bm {
		goto x
	}
	I = b + 120
	am = 0
	bn = m.G0
	an = 48
	d = bn - an
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(am)
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bo)
	Fn3039(m, d+36, d+47)
	a = m.M
	b5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(I))) = b8
	m.G0 = d + an
H:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bp == 0 {
		k = t
		l = v
		n = u
		o = s
		p = r
		q = w
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		goto J
	}
	m.T0[aq].(func(*base.Module, int32))(m, T)
	a = m.M
J:
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bq == 0 {
		k = t
		l = v
		n = u
		o = s
		p = r
		q = w
		goto a
	}
	m.Env.Free(m, T)
	a = m.M
	k = t
	l = v
	n = u
	o = s
	p = r
	q = w
	goto a
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&2 != 0 {
		h = j
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto K
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
L:
	G = m.Env.Malloc(m, int32(8))
	a = m.M
	if G == 0 {
		goto z
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(G))) = j
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj <= 1073741823 {
		goto M
	}
	S = bd + 526564
g:
	k = G
	l = 0
	n = 1
	o = S
	p = 0
	q = 0
	goto a
l:
	Fn189(m, b+80)
	a = m.M
	goto o
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aV != 1 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW != 0 {
		goto e
	}
	ab = b + 64
	goto r
M:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	be = m.G1
	if ak != 0 {
		S = be + 526564
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bf = m.G1
	S = bf + 526564
	goto g
E:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bt == 0 {
		h = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if at == 0 {
		goto O
	}
	m.T0[at].(func(*base.Module, int32))(m, U)
	a = m.M
O:
	bu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bu == 0 {
		h = g
		goto b
	}
	m.Env.Free(m, U)
	a = m.M
	h = g
	goto b
F:
	Fn189(m, b+120)
	a = m.M
	goto H
I:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	if !(0 < bs) {
		Fn224(m, z)
		a = m.M
		k = t
		l = v
		n = u
		o = s
		p = r
		q = w
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		k = t
		l = v
		n = u
		o = s
		p = r
		q = w
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		k = t
		l = v
		n = u
		o = s
		p = r
		q = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = t
	l = v
	n = u
	o = s
	p = r
	q = w
	goto a
N:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if !(0 < bw) {
		Fn224(m, A)
		a = m.M
		h = g
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		h = g
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	if av != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	h = g
	goto b
A:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = m.Env.PyObject_SetAttr(m, bH, l2, l3)
	a = m.M
	if -1 < bI {
		aF = 0
		goto P
	}
	N = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if N == 0 {
		goto Q
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[2])))
	if bL == 2 {
		goto R
	}
	Fn187(m, b+159)
	a = m.M
R:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[3])))
	if bK == bN {
		goto v
	}
	O = b + 80
	aB = 0
	bO = m.G0
	aC = 48
	f = bO - aC
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aB)
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bP)
	Fn3039(m, f+36, f+47)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = ck
	m.G0 = f + aC
S:
	P = b + 80
	cl = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	aF = 1
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto u
B:
	Fn189(m, b+8)
	a = m.M
	goto D
Q:
	Fn189(m, b+80)
	a = m.M
	goto S
}
func Fn249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bf, b, g, i, ar, as, y, at, f, au, T, av, h, U, V, aw int32
	var ax, bg, bh, ay, z, A, o, W, B, az, r, p, C, X, aA, bi int32
	var bj, bk, aB, D, s, aC, bl, bm, bn, aD, Y, aE, bo, aF, bp, bq int32
	var br, aG, j, bs, bt, bu, t, Z, aH, bv, bw, bx, aI, aJ, by, E int32
	var bz, q, aa, aK, bA, aL, ab, bB, bC, bD, bE, bF, ac, aM, aN, ad int32
	var F, aO, G, bG, H, bH, c, bI, bJ, bK, bL, bM, bN, bO, I, ae int32
	var af, bP, ag, aP, ah, J, v, aQ, bQ, bR, bS, aR, aS, bT, aT, aU int32
	var ai, bU, aV, aW, bV, bW, aX, k, bX, bY, aj, bZ, u, ak, aY, b0 int32
	var b1, b2, aZ, a0, al, b3, b4, b5, b6, b7, l, a1, b8, K, b9, d int32
	var ca, cb, cc, cd, ce, cf, cg, am, ch, a2, a3, an, w, ao, a4, L int32
	var N, a5, ci, cj, ck, cl, ap, aq, cm, cn, a6, n, co, O, cp, e int32
	var cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, a7, P, a8, a9, cB, cC, cD, cE, ba, cF, cG, cH int64
	var cI, Q, bb, bc, R, cJ, cK, cL, cM, x, S, bd, be int64
	bf = m.G0
	b = bf - 304
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l2 == 0 {
		goto i
	}
	if uint32(g) < uint32(l3) {
		goto q
	}
	i = l3
r:
	if uint32(l6) < uint32(i) {
		goto s
	}
	ar = i << 2
	if ar == 0 {
		goto t
	}
	base.MemoryCopy(m, l5, l2, ar)
t:
	if uint32(l3) <= uint32(g) {
		goto i
	}
	as = b + 16
	Fn235(m, as, l1, l3)
	a = m.M
	n = as
c:
	cJ = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	x = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 304
	return
u:
	co = m.G1
	O = co + 495876
	cp = m.G0
	e = cp - 32
	m.G0 = e
	if uint32(l6) < uint32(g) {
		goto v
	}
	if uint32(l6) < uint32(l6) {
		goto w
	}
	cq = m.G2
	S = base.I64_extend_i32_u(cq+32) << 32
	if uint32(g) <= uint32(l6) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S | base.I64_extend_i32_u(e+8)
	cr = m.G1
	Fn217(m, cr+1206, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(l) <= uint32(l3) {
		goto j
	}
	if uint32(l6) < uint32(l) {
		goto y
	}
	a1 = 2
	am = l3 << (uint(a1) % 32)
z:
	ch = *(*int32)(unsafe.Add(a, uint32(l5+am)))
	if ch == 0 {
		goto A
	}
	a2 = am + 4
	if l<<(uint(a1)%32) == a2 {
		goto j
	}
	am = a2
	goto z
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b6 == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.Env.Free(m, b7)
	a = m.M
	goto e
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 == 0 {
		n = f
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m.Env.Free(m, b5)
	a = m.M
	n = f
	goto c
k:
	if al == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn237(m, b+56, l1, b3, al)
	a = m.M
	goto a
g:
	Fn236(m, b+272, l1, aj)
	a = m.M
	cF = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cI
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if bZ == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ak == 0 {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if aY == 0 {
		goto C
	}
	m.T0[aY].(func(*base.Module, int32))(m, ak)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if b0 == 0 {
		goto a
	}
	m.Env.Free(m, ak)
	a = m.M
	goto a
l:
	bV = m.G1
	bW = m.G0
	aX = 32
	k = bW - aX
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aW
	bX = m.G2
	ba = base.I64_extend_i32_u(bX+aX) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ba | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ba | base.I64_extend_i32_u(k+12)
	bY = m.G1
	Fn217(m, bY+1375, k+16, bV+493472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn236(m, b+272, l1, aV)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cE
	goto a
D:
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn251(m, b+184, ai)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bU != 0 {
		aj = ai
		goto g
	}
	aV = ai
	goto m
n:
	Fn238(m, b+56, l1, aU, aT)
	a = m.M
	goto a
E:
	if V == 0 {
		goto D
	}
	I = T
	ae = 0
F:
	if I == av {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(U+ae<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	ag = m.Env.PyUnicode_AsUTF8AndSize(m, af, b+224)
	a = m.M
	if ag != 0 {
		goto G
	}
	Fn239(m, b+192)
	a = m.M
	aj = af
	goto g
s:
	G = 0
	bG = m.G1
	H = bG + 493504
	bH = m.G0
	c = bH - 32
	m.G0 = c
	if uint32(l6) < uint32(G) {
		goto H
	}
	if uint32(l6) < uint32(i) {
		goto I
	}
	bI = m.G2
	P = base.I64_extend_i32_u(bI+32) << 32
	if uint32(G) <= uint32(i) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	bJ = m.G1
	Fn217(m, bJ+1206, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if l4 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 17179869184
	if y == at {
		goto e
	}
	f = b + 56
	au = 2
	T = l2 + l3<<(uint(au)%32)
	av = T + y<<(uint(au)%32)
	h = b + 272
	U = l4 + 16
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aw = V * 12
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = 0
	z = T
	A = 4
	o = ay
	W = ay
K:
	if z == av {
		al = o
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+W<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	r = m.Env.PyUnicode_AsUTF8AndSize(m, B, b+224)
	a = m.M
	if r != 0 {
		goto L
	}
	Fn239(m, b+192)
	a = m.M
	aj = B
	goto g
q:
	i = g
	goto r
L:
	p = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if V == 0 {
		goto M
	}
	C = ax
	X = 0
	aA = aw
N:
	bi = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if bi != p {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	bk = m.Env.Memcmp(m, bj, r, p)
	a = m.M
	if bk == 0 {
		goto P
	}
O:
	aB = aA + -12
	if aB != 0 {
		C = C + 12
		X = X + 1
		aA = aB
		goto N
	}
M:
	D = bh
	s = 0
	aC = g << 3
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if bl != p {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	bn = m.Env.Memcmp(m, bm, r, p)
	a = m.M
	if bn == 0 {
		goto S
	}
R:
	aD = aC + -8
	if aD != 0 {
		D = D + 8
		s = s + 1
		aC = aD
		goto Q
	}
	Fn236(m, b+272, l1, B)
	a = m.M
	cx = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cA
	goto a
h:
	aO = W + 1
	if aO != y {
		z = z + 4
		A = ad
		o = F
		W = aO
		goto K
	}
	al = F
	goto k
S:
	if uint32(s) < uint32(bg) {
		goto T
	}
	if uint32(l6) <= uint32(s) {
		goto U
	}
	aF = l5 + s<<2
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = az
	if bp != 0 {
		goto V
	}
	ad = A
	F = o
	goto h
P:
	Y = X + g
	if uint32(l6) <= uint32(Y) {
		aW = Y
		goto l
	}
	aE = l5 + Y<<2
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = az
	if bo == 0 {
		ad = A
		F = o
		goto h
	}
	aT = p
	aU = r
	goto n
T:
	Fn236(m, b+232, l1, B)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bu == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Z == 0 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if aH == 0 {
		goto X
	}
	m.T0[aH].(func(*base.Module, int32))(m, Z)
	a = m.M
X:
	bv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bv == 0 {
		goto b
	}
	m.Env.Free(m, Z)
	a = m.M
b:
	by = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o != by {
		ac = A
		goto o
	}
	E = b + 172
	bz = m.G0
	q = bz - 16
	m.G0 = q
	aa = 4
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aL = aK << 1
	if uint32(aa) < uint32(aL) {
		goto Y
	}
	ab = aa
Z:
	Fn2967(m, q+aa, aK, bA, ab, 4, 8)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bB != 1 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn238(m, b+56, l1, r, p)
	a = m.M
	goto a
U:
	bq = m.G1
	br = m.G0
	aG = 32
	j = br - aG
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = s
	bs = m.G2
	a7 = base.I64_extend_i32_u(bs+aG) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a7 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a7 | base.I64_extend_i32_u(j+12)
	bt = m.G1
	Fn217(m, bt+1375, j+16, bq+493488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[4])))
	if !(0 < bx) {
		Fn224(m, t)
		a = m.M
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	aM = ac + o<<3
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(aM))) = r
	aN = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aN
	ad = ac
	F = aN
	goto h
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ac = bF
	goto o
Y:
	ab = aL
	goto Z
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bE
	m.G0 = q + 16
	goto ab
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P | base.I64_extend_i32_u(c+8)
	bO = m.G1
	Fn217(m, bO+1881, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	bM = m.G2
	a9 = base.I64_extend_i32_u(bM+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a9 | base.I64_extend_i32_u(c+8)
	bN = m.G1
	Fn217(m, bN+1881, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	bK = m.G2
	a8 = base.I64_extend_i32_u(bK+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8 | base.I64_extend_i32_u(c+8)
	bL = m.G1
	Fn217(m, bL+1824, c+16, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aP = ae + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+224))
	J = ax
	v = 0
	aQ = aw
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if bQ != ah {
		goto ad
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)))
	bS = m.Env.Memcmp(m, bR, ag, ah)
	a = m.M
	if bS == 0 {
		goto ae
	}
ad:
	aR = aQ + -12
	if aR != 0 {
		J = J + 12
		v = v + 1
		aQ = aR
		goto ac
	}
	aV = af
	goto m
ae:
	if uint32(l6) <= uint32(v) {
		aW = v
		goto l
	}
	aS = l5 + v<<2
	bT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP
	if bT != 0 {
		aT = ah
		aU = ag
		goto n
	}
	if aP != y {
		I = I + 4
		ae = aP
		goto F
	}
	goto f
B:
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	if !(0 < b2) {
		Fn224(m, u)
		a = m.M
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
j:
	if uint32(l6) < uint32(g) {
		goto u
	}
	R = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	an = l6 - g
	if uint32(a3) < uint32(an) {
		goto af
	}
	w = an
ag:
	if w == 0 {
		x = R
		goto d
	}
	ao = l5 + g<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w == 1 {
		aq = 0
		goto ah
	}
	L = ao
	N = a4 + 20
	a5 = 0
ai:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(N+-12))))
	if ci == 0 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if cj == 0 {
		goto p
	}
aj:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ck != 1 {
		goto ak
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if cl == 0 {
		goto p
	}
ak:
	ap = a5 + 2
	if w&30 != ap {
		L = L + 8
		N = N + 24
		a5 = ap
		goto ai
	}
	if w&1 == 0 {
		x = R
		goto d
	}
	aq = ap
ah:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a4+aq*12)+8)))
	if cm != 1 {
		x = R
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ao+aq<<2)))
	if cn != 0 {
		x = R
		goto d
	}
p:
	a6 = b + 136
	Fn243(m, a6, l1, ao, an)
	a = m.M
	n = a6
	goto c
y:
	b8 = m.G1
	K = b8 + 495892
	b9 = m.G0
	d = b9 - 32
	m.G0 = d
	if uint32(l6) < uint32(l3) {
		goto al
	}
	if uint32(l6) < uint32(l) {
		goto am
	}
	ca = m.G2
	Q = base.I64_extend_i32_u(ca+32) << 32
	if uint32(l3) <= uint32(l) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q | base.I64_extend_i32_u(d+8)
	cb = m.G1
	Fn217(m, cb+1206, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q | base.I64_extend_i32_u(d+8)
	cg = m.G1
	Fn217(m, cg+1881, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	ce = m.G2
	bc = base.I64_extend_i32_u(ce+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bc | base.I64_extend_i32_u(d+8)
	cf = m.G1
	Fn217(m, cf+1881, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	cc = m.G2
	bb = base.I64_extend_i32_u(cc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bb | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bb | base.I64_extend_i32_u(d+8)
	cd = m.G1
	Fn217(m, cd+1824, d+16, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn242(m, b+96, l1, l5, l6)
	a = m.M
	n = b + 96
	goto c
af:
	w = a3
	goto ag
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = S | base.I64_extend_i32_u(e+8)
	cw = m.G1
	Fn217(m, cw+1881, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	cu = m.G2
	be = base.I64_extend_i32_u(cu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = be | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = be | base.I64_extend_i32_u(e+8)
	cv = m.G1
	Fn217(m, cv+1881, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	cs = m.G2
	bd = base.I64_extend_i32_u(cs+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bd | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bd | base.I64_extend_i32_u(e+8)
	ct = m.G1
	Fn217(m, ct+1824, e+16, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn518(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, bx, b, by, aw, aL, bz, ax, aM, aN, bA, bB, Z, bC, bD, aO int32
	var bE, H, aa, ab, I, aP, ac, ad, ay, bF, az, bG, aQ, aA, aR, aB int32
	var bH, c, aS, aT, bI, aC, ae, aD, aU, aV, aW, aE, aX, bJ, k, J int32
	var l, n, d, aY, bK, bL, bM, aZ, a0, o, bN, bO, bP, bQ, bR, K int32
	var L, N, bS, bT, u, O, P, Q, aF, af, ag, aG, ah, v, w, x int32
	var y, z, a1, ai, a2, R, bU, bV, aH, aj, S, T, a3, A, bW, bX int32
	var a4, a5, bY, U, V, W, bZ, a6, b0, b1, b2, b3, b4, b5, b6, aI int32
	var ak, e, b7, al, am, an, b8, aJ, a7, a8, f, g, h, i, j, ao int32
	var ap, a9, ba, bb, bc, bd, X, p, q, r, s, t, be, bf, B, C int32
	var D, E, F, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, aq int32
	var ar, as, at, au, aK, av, bs, b9, G, ca, bt, cb, cc, cd, bu, bv int32
	var ce int32
	var cf, cg, bw, ch int64
	Y = 0
	bx = m.G0
	b = bx - 352
	m.G0 = b
	by = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[4])))
	if aw <= -1 {
		goto s
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4]))) = aw + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[5]))))
	if bz == 0 {
		goto t
	}
	Fn186(m)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if ax != 0 {
		goto u
	}
	aM = -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = aM
	if ax == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4294967296
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 304
	bA = Fn439(m, b, aN+206542, 16)
	a = m.M
	if bA != 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bB
	cf = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cf
	Z = m.Env.Malloc(m, int32(12))
	a = m.M
	if Z == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bC
	cg = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(Z))) = cg
	bD = m.G1
	aK = Z
	av = bD + 526220
z:
	if aK != 0 {
		goto A
	}
	m.Env.PyErr_SetRaisedException(m, av)
	a = m.M
B:
	bu = 0
C:
	bv = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4]))) = ce + -1
	m.G0 = b + 352
	return bu
A:
	cc = *(*int32)(unsafe.Add(a, uint32(av+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(av+12)))
	Fn190(m, aK, cc, cd)
	a = m.M
	goto B
D:
	bs = m.G1
	b9 = m.G0
	G = b9 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(G))) = bs + 205295
	ca = m.G2
	bt = 8
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(ca+bt)<<32 | base.I64_extend_i32_u(G)
	cb = m.G1
	Fn217(m, cb+3861, G+bt, bs+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= aX {
		k = aE
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aX + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	k = bJ
E:
	J = aV
	l = aW
	n = Y
	d = Y
f:
	Fn297(m, b+256, k)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aY == 2 {
		goto F
	}
	if aY&1 == 0 {
		goto G
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	B = J
	C = bL
	D = bK
	E = 1
	F = bM
g:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		bn = B
		bo = C
		bp = D
		bq = E
		br = F
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		aq = E
		ar = B
		as = C
		at = D
		au = F
		goto h
	}
	bi = B
	bj = C
	bk = D
	bl = E
	bm = F
I:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bn = bi
	bo = bj
	bp = bk
	bq = bl
	br = bm
H:
	aq = bq
	ar = bn
	as = bo
	at = bp
	au = br
h:
	Fn411(m, b+224)
	a = m.M
	Fn322(m, b)
	a = m.M
	if aq != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	bu = ar
	goto C
i:
	if H == 0 {
		aD = aC
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		aD = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
	aD = ae
m:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aO
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aU
	aV = H
	aW = aD
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	aC = ab
	goto i
y:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aB = m.G1
	bH = m.G0
	c = bH - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 351
	aS = m.G2
	bw = 32
	aT = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(aS+28)<<(uint(bw)%64) | base.I64_extend_i32_u(c+aT)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(aS+aT)<<(uint(bw)%64) | base.I64_extend_i32_u(c)
	bI = m.G1
	Fn217(m, bI+3518, c+16, aB+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bF = m.G0
	az = bF - 16
	m.G0 = az
	if aw != -1 {
		goto L
	}
	bG = m.G2
	aQ = 8
	aA = m.G1
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(bG+aQ)<<32 | base.I64_extend_i32_u(aA+525876)
	Fn217(m, aA+3861, az+aQ, aA+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aM = ax
	goto v
w:
	Fn519(m, b, l0+8)
	a = m.M
	aO = l0 + 224
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+252)))
	if bE != 0 {
		goto M
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aa == 0 {
		aC = Y
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab < 1073741824 {
		goto K
	}
	aC = ab
	goto i
M:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if I == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if ac == 0 {
		ay = Y
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		ay = ad
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	ay = ad
o:
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	aV = I
	aW = ay
	goto l
L:
	aR = m.G1
	Fn217(m, aR+205496, 125, aR+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		B = p
		C = q
		D = r
		E = s
		F = t
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		B = p
		C = q
		D = r
		E = s
		F = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	B = p
	C = q
	D = r
	E = s
	F = t
	goto g
N:
	bd = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	X = 0
	if bd == X {
		bi = X
		bj = l
		bk = n
		bl = X
		bm = d
		goto I
	}
	aq = X
	ar = X
	as = l
	at = n
	au = d
	goto h
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	if ap == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	if ao == 0 {
		p = f
		q = g
		r = h
		s = i
		t = j
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bb {
		p = f
		q = g
		r = h
		s = i
		t = j
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	if bc != 0 {
		p = f
		q = g
		r = h
		s = i
		t = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	p = f
	q = g
	r = h
	s = i
	t = j
	goto b
O:
	e = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn321(m, b+304, b+144)
	a = m.M
	ch = *(*int64)(unsafe.Add(a, uint32(b)+304))
	if ch != 1 {
		goto P
	}
	b7 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)+336))
	am = *(*int32)(unsafe.Add(a, uint32(b)+332))
	an = *(*int32)(unsafe.Add(a, uint32(b)+328))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	if 0 < b8 {
		goto Q
	}
	Fn224(m, e)
	a = m.M
	f = e
	g = am
	h = al
	i = 1
	j = an
	goto a
G:
	o = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = o
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	Fn520(m, b+304, b+224, bN)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bO != 1 {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+328))
	v = J
	w = bQ
	x = bP
	y = 1
	z = bR
c:
	p = v
	q = w
	r = x
	s = y
	t = z
	goto b
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ <= 1073741823 {
		goto N
	}
	a0 = 0
	aq = a0
	ar = a0
	as = l
	at = n
	au = d
	goto h
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = bZ + a6
	if N&a6 == 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	Fn522(m, b+304, b2+8, b+300, b)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if b3 == 0 {
		goto O
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	f = N
	g = b5
	h = b4
	i = 1
	j = b6
	goto a
T:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ai = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ai == 0 {
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
q:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if R == 0 {
		S = d
		goto d
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[4])))
	if 0 < bV {
		goto U
	}
	Fn224(m, R)
	a = m.M
	S = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = ai
	T = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if T == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a3 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a3 + 1
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if A == 0 {
		goto e
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4])))
	if 0 < bX {
		goto V
	}
	Fn224(m, A)
	a = m.M
e:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+252)) = uint8(bY)
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = T
	U = T
	V = A
	W = S
	goto p
R:
	K = *(*int32)(unsafe.Add(a, uint32(b)+316))
	L = *(*int32)(unsafe.Add(a, uint32(b)+312))
	N = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+252)))
	if bS != 0 {
		U = l
		V = n
		W = d
		goto p
	}
	Fn521(m, b+304, b+224)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bT == 0 {
		goto T
	}
	u = 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+336))
	P = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if N&u == 0 {
		v = N
		w = P
		x = O
		y = u
		z = Q
		goto c
	}
	if L == 0 {
		ag = N
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		ag = aF
		goto k
	}
	af = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	if af != 0 {
		ag = af
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ag = af
k:
	if K == 0 {
		v = ag
		w = P
		x = O
		y = u
		z = Q
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aG {
		v = aG
		w = P
		x = O
		y = u
		z = Q
		goto c
	}
	ah = aG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	if ah != 0 {
		v = ah
		w = P
		x = O
		y = u
		z = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	v = ah
	w = P
	x = O
	y = u
	z = Q
	goto c
U:
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aH {
		S = aH
		goto d
	}
	aj = aH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aj
	if aj != 0 {
		S = aj
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = aj
	goto d
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
S:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		J = aI
		l = U
		n = V
		d = W
		goto f
	}
	ak = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		J = ak
		l = U
		n = V
		d = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = ak
	l = U
	n = V
	d = W
	goto f
P:
	f = e
	g = U
	h = V
	i = 0
	j = W
	goto a
Q:
	aJ = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(a7 <= 1073741823) {
		f = e
		g = am
		h = al
		i = aJ
		j = an
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		f = e
		g = am
		h = al
		i = aJ
		j = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	g = am
	h = al
	i = aJ
	j = an
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	if au != 1 {
		goto D
	}
	aK = as
	av = at
	goto z
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, C, g, ac, ad, ae, af, ag, ah, D, n, ai, aj, ak, al int32
	var am, o, E, an, F, c, ao, p, ap, aq, G, ar, as, at, H, h int32
	var q, au, av, aw, I, ax, ay, az, e, x, i, aA, y, aB, z, aC int32
	var J, aD, r, K, L, N, aE, O, P, s, aF, aG, aH, aI, aJ, t int32
	var Q, aK, R, d, aL, u, aM, S, aN, aO, aP, T, j, v, aQ, aR int32
	var aS, U, aT, aU, aV, f, A, k, aW, B, aX, aY, aZ, V, W, X int32
	var Y, w, a0, Z, aa, l int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int64
	var b3, b4, b5, b6 int64
	ab = m.G0
	b = ab - 336
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+38)))
	switch ac {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if af != 0 {
		goto o
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if ag != 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = m.Env.PyObject_CallOneArg(m, ah, g)
	a = m.M
	if D != 0 {
		w = D
		goto a
	}
	n = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if n == 0 {
		goto q
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	if ak == 2 {
		goto r
	}
	Fn187(m, b+335)
	a = m.M
r:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[3])))
	if aj == am {
		goto s
	}
	o = b + 168
	E = 0
	an = m.G0
	F = 48
	c = an - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ao)
	Fn3039(m, c+36, c+47)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a4
	m.G0 = c + F
t:
	p = b + 168
	a5 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
b:
	l = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 336
	return
d:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aa)
	l = aa
	goto c
m:
	if C != -2147483647 {
		goto d
	}
	goto e
l:
	ae = m.G15
	if g != ae {
		goto e
	}
	goto d
n:
	if C != -2147483647 {
		goto d
	}
	ad = m.G15
	if g == ad {
		goto d
	}
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a0)
	l = 0
	goto c
h:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	goto b
f:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if y != 0 {
		w = y
		goto a
	}
	goto h
j:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	goto b
g:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if B != 0 {
		w = B
		goto a
	}
	goto j
v:
	Fn189(m, b+256)
	a = m.M
	goto g
w:
	aZ = m.G1
	Fn225(m, b+296, aZ+42033, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn189(m, b+256)
	a = m.M
	goto f
A:
	aY = m.G1
	Fn225(m, b+296, aY+42033, 17)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn193(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+208))
	if z == 0 {
		goto C
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if aC == 0 {
		goto D
	}
	J = 1
	Fn748(m, b+64, l3, J)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aD == 0 {
		goto E
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	l = J
	goto c
p:
	Fn748(m, b+112, l3, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ap != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	G = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))))
	if as != 3 {
		goto F
	}
	I = G + 514700
G:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = m.G8
	Fn222(m, b+288, ay, ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if az != 1 {
		goto H
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	Fn750(m, b+16)
	a = m.M
	goto h
q:
	Fn189(m, b+168)
	a = m.M
	goto t
F:
	at = m.G0
	H = 16
	h = at - H
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 510260
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q + 514644
	au = m.G2
	Fn196(m, b+288, q+514660, au+65, q+42033, 17, h+4)
	a = m.M
	m.G0 = h + H
	av = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if av != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	I = aw
	goto G
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+292))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = x
	i = b + 112 | 4
	aA = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aA
	bi = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = x
	y = m.Env.PyObject_Vectorcall(m, ar, b+244, int32(-2147483646), x)
	a = m.M
	if y != 0 {
		goto f
	}
	Fn286(m, b+288)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aB == 0 {
		goto z
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	goto f
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	bD = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3 + 208
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[6]))))
	if aO != 3 {
		goto I
	}
	U = S + 514700
J:
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	aU = m.G8
	Fn222(m, b+288, aU, aT)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aV != 1 {
		goto K
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	Fn750(m, b+20)
	a = m.M
	goto j
D:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	P = m.Env.PyObject_Vectorcall(m, aE, b+16, int32(-2147483646), O)
	a = m.M
	if P != 0 {
		w = P
		goto a
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto L
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	if aH == 2 {
		goto M
	}
	Fn187(m, b+335)
	a = m.M
M:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	if aG == aJ {
		goto x
	}
	t = b + 208
	Q = 0
	aK = m.G0
	R = 48
	d = aK - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Q)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aL)
	Fn3039(m, d+36, d+47)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = by
	m.G0 = d + R
N:
	u = b + 208
	bz = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
	goto b
C:
	r = m.Env.Malloc(m, int32(8))
	a = m.M
	if r == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 103
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(K)
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 51234
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N + 495716
	l = L
	goto c
L:
	Fn189(m, b+208)
	a = m.M
	goto N
I:
	aP = m.G0
	T = 16
	j = aP - T
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v + 510260
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = v + 514644
	aQ = m.G2
	Fn196(m, b+288, v+514660, aQ+65, v+42033, 17, j+4)
	a = m.M
	m.G0 = j + T
	aR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aR != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	U = aS
	goto J
K:
	f = *(*int32)(unsafe.Add(a, uint32(b)+292))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = A
	k = b + 64 | 4
	aW = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aW
	bM = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = A
	B = m.Env.PyObject_Vectorcall(m, aN, b+244, int32(-2147483645), A)
	a = m.M
	if B != 0 {
		goto g
	}
	Fn286(m, b+288)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if aX == 0 {
		goto v
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bU
	goto g
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, i, Z, aa, ab, o, ac, ad, d, ae, af, ag, ah, ai, h int32
	var aj, ak, j, al, am, an, p, ao, ap, q, aq, ar, as, c, at, r int32
	var s, au, av, e, k, aw, ax, ay, t, az, aA, f, aB, u, v, aC int32
	var aD, aE, w, x, aF, aG, l, y, z, g, n, A, aH, B, C, aI int32
	var D, E, aJ, F, aK, G, H, I, J, K, aL, aM, aN, L, N, O int32
	var P, Q, R, S, aO, aP, T, U, V, W int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int64
	var bm, bn, bo, bp, X, bq, br, bs, bt int64
	Y = m.G0
	b = Y - 256
	m.G0 = b
	i = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = aQ
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if Z != 2 {
		goto k
	}
	o = i + 509520
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1049(m, b+48, ac, o)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ad != 1 {
		goto m
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 256
	return
k:
	aa = m.G1
	ab = Fn272(m, aa+509516, b+240)
	a = m.M
	o = ab
	goto l
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1050(m, b+48, b+8)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae != 1 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aX
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
a:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn1051(m, b+160, b+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aj != 1 {
		goto o
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	j = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = a3
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if al != 2 {
		goto p
	}
	p = j + 509552
q:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn962(m, b+48, d, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap != 1 {
		goto r
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, av)
	a = m.M
	goto c
p:
	am = m.G1
	an = Fn272(m, am+509548, b+240)
	a = m.M
	p = an
	goto q
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	k = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bg
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 255
	if aw != 2 {
		goto t
	}
	t = k + 509536
u:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn962(m, b+48, d, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aA != 1 {
		goto v
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + -1
	if Q != 1 {
		goto w
	}
	Fn489(m, b+32)
	a = m.M
w:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aO == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aP)
	a = m.M
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q != 0 {
		c = q
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1053(m, b+48, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ar == 0 {
		goto x
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	Fn850(m, b+48, b+28, l2, l3)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if at == 0 {
		goto s
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = as
	goto i
t:
	ax = m.G1
	ay = Fn272(m, ax+509532, b+240)
	a = m.M
	t = ay
	goto u
v:
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	Fn850(m, b+48, b+240, l2, l3)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aB == 0 {
		goto z
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
e:
	n = 8
	Fn1055(m, b, e+n)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bp
	A = m.G2
	X = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(A+n)<<(uint(X)%64) | base.I64_extend_i32_u(b+240)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(A+33)<<(uint(X)%64) | base.I64_extend_i32_u(b+16)
	aH = m.G1
	Fn837(m, b+36, aH+30876, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	F = 0
	Fn1052(m, b+200, b+n, F)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if aK == F {
		goto A
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H + -1
	if H != G {
		goto B
	}
	Fn489(m, b+240)
	a = m.M
B:
	if D == 0 {
		goto C
	}
	m.Env.Free(m, E)
	a = m.M
C:
	if B == 0 {
		goto D
	}
	m.Env.Free(m, C)
	a = m.M
D:
	Fn402(m, b+156)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + -1
	if I != 1 {
		goto E
	}
	Fn489(m, b+152)
	a = m.M
E:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
F:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = l
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		g = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = l
	goto e
y:
	aC = m.G1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[13]))))
	if aD == 3 {
		goto G
	}
	Fn406(m)
	a = m.M
G:
	aE = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto F
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	g = aG
	goto e
A:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+201)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(aM)
	aN = Fn1054(m, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var du, b, bd, bs, d, P, b9, ca, bP, cb, cc, S, i, dv, dw, be int32
	var cd, bQ, bR, ce, cf, cg, ch, bS, bT, ci, cj, ck, e, z, cl, cm int32
	var bt, cn, co, cp, cq, bU, cr, bV, bW, cs, ct, dx, bu, cu, bX, cv int32
	var cw, cx, cy, cz, bY, cA, c, cB, bZ, b0, cC, b1, cD, cE, cF, cG int32
	var cH, j, b2, dy, cI, cJ, T, f, A, cK, cL, bv, cM, cN, cO, b3 int32
	var bf, cP, b4, b5, cQ, cR, dz, bg, cS, dA, cT, U, cU, cV, cW, cX int32
	var bh, cY, dB, B, dC int32
	var dD, dE, dF, dG, cZ, b6, dH, c0, c1, bw, b7, c2, c3, dI, dJ, dK int64
	var dL, bx, by, bi, bj, V, W, X, Y, Z, aa, ab, bk, bl, C, dM int64
	var dN, dO, k, ac, ad, ae, af, ag, ah, ai, dP, dQ, l, D, dR, c4 int64
	var dS, n, aj, ak, al, am, an, ao, ap, c5, dT, o, E, c6, c7, dU int64
	var p, aq, ar, as, at, au, av, aw, dV, q, F, c8, Q, bm, bz, bA int64
	var bB, bC, bD, bE, bF, G, r, ax, ay, az, aA, aB, aC, aD, g, H int64
	var dW, c9, dX, da, db, dY, dZ, d0, dc, dd, de, df, dg, dh, di, d1 int64
	var d2, d3, d4, dj, b8, dk, dl, d5, d6, d7, d8, bG, bH, bn, bo, aE int64
	var aF, aG, aH, aI, aJ, aK, bp, bq, I, d9, ea, eb, s, aL, aM, aN int64
	var aO, aP, aQ, aR, ec, ed, t, J, ee, dm, ef, u, aS, aT, aU, aV int64
	var aW, aX, aY, dn, eg, v, K, do, dp, eh, w, aZ, a0, a1, a2, a3 int64
	var a4, a5, ei, x, L, dq, R, br, bI, bJ, bK, bL, bM, bN, bO, N int64
	var y, a6, a7, a8, a9, ba, bb, bc, h, O, ej, dr, ek, ds, dt, el int64
	var em, en, eo, ep, eq, er int64
	du = m.G0
	b = du - 32
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = bd + 1
	if bs == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	b9 = int32(uint32(P) >> 3)
	ca = b9 * 7
	if uint32(d) < 8 {
		goto i
	}
	bP = ca
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cb = bP + 1
	if uint32(cb) < uint32(bs) {
		goto l
	}
	cc = cb
m:
	Fn293(m, b, 16, cc)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bh = S
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = dw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv - bd
	bY = -1
	if d == 0 {
		bh = bY
		goto a
	}
	cA = (d<<4 + 23) & -16
	if d+cA == -9 {
		bh = bY
		goto a
	}
	m.Env.Free(m, cz-cA)
	a = m.M
	bh = bY
a:
	m.G0 = b + 32
	return bh
h:
	cY = m.G1
	dB = m.G0
	B = dB - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cY + 86859
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cY + 523016
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2772(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if P != 0 {
		goto p
	}
	cX = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - bd
	bh = -1
	goto a
i:
	bP = d
	goto j
l:
	cc = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int64)(unsafe.Add(a, uint32(be)))
	dE = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cd = bd
	bQ = 0
	bR = be
	b6 = (dD ^ -1) & -9187201950435737472
r:
	if b6 != 0 {
		bT = bQ
		ci = bR
		bw = b6
		goto s
	}
	ce = bQ
	cf = bR
t:
	cg = 8
	ch = ce + cg
	bS = cf + cg
	dH = *(*int64)(unsafe.Add(a, uint32(bS)))
	c0 = -9187201950435737472
	c1 = dH & c0
	if c1 == c0 {
		ce = ch
		cf = bS
		goto t
	}
	bT = ch
	ci = bS
	bw = c1 ^ -9187201950435737472
s:
	cj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	ck = be - cj<<4
	e = *(*int32)(unsafe.Add(a, uint32(ck+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(ck+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	b7 = (cZ + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto u
	}
	if 1 < uint32(e) {
		goto v
	}
	c2 = 0
	if e != 1 {
		bx = c2
		by = c2
		goto b
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bx = c3
	by = c3
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = bi ^ bx
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = bk ^ by
	C = (bj<<(uint(V)%64) | bj&W<<(uint(X)%64) | (bj&Y<<(uint(Z)%64) | bj&aa<<(uint(ab)%64)) | (int64(uint64(bi)>>(uint(ab)%64))&aa | int64(uint64(bi)>>(uint(Z)%64))&Y | (int64(uint64(bi)>>(uint(X)%64))&W | int64(uint64(bi)>>(uint(V)%64))))) * (bl ^ -1)
	dM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(C<<(uint(V)%64)|C&W<<(uint(X)%64)|(C&Y<<(uint(Z)%64)|C&aa<<(uint(ab)%64))|(int64(uint64(C)>>(uint(ab)%64))&aa|int64(uint64(C)>>(uint(Z)%64))&Y|(int64(uint64(C)>>(uint(X)%64))&W|int64(uint64(C)>>(uint(V)%64))))^(dM+b7)^(bl<<(uint(V)%64)|bl&W<<(uint(X)%64)|(bl&Y<<(uint(Z)%64)|bl&aa<<(uint(ab)%64))|(int64(uint64(bk)>>(uint(ab)%64))&aa|int64(uint64(bk)>>(uint(Z)%64))&Y|(int64(uint64(bk)>>(uint(X)%64))&W|int64(uint64(bk)>>(uint(V)%64)))))*bj, int64(23))
d:
	bm = Q ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	G = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(Q)>>(uint(bF)%64))&bE | int64(uint64(Q)>>(uint(bD)%64))&bC | (int64(uint64(Q)>>(uint(bB)%64))&bA | int64(uint64(Q)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bz)%64) | G&bA<<(uint(bB)%64) | (G&bC<<(uint(bD)%64) | G&bE<<(uint(bF)%64)) | (int64(uint64(G)>>(uint(bF)%64))&bE | int64(uint64(G)>>(uint(bD)%64))&bC | (int64(uint64(G)>>(uint(bB)%64))&bA | int64(uint64(G)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(ax)%64) | g&ay<<(uint(az)%64) | (g&aA<<(uint(aB)%64) | g&aC<<(uint(aD)%64)) | (int64(uint64(g)>>(uint(aD)%64))&aC | int64(uint64(g)>>(uint(aB)%64))&aA | (int64(uint64(g)>>(uint(az)%64))&ay | int64(uint64(g)>>(uint(ax)%64))))) * (r ^ -1)
	cq = base.I32_wrap_i64(base.I64_rotl((r<<(uint(ax)%64)|r&ay<<(uint(az)%64)|(r&aA<<(uint(aB)%64)|r&aC<<(uint(aD)%64))|(int64(uint64(r)>>(uint(aD)%64))&aC|int64(uint64(r)>>(uint(aB)%64))&aA|(int64(uint64(r)>>(uint(az)%64))&ay|int64(uint64(r)>>(uint(ax)%64)))))*g^(H<<(uint(ax)%64)|H&ay<<(uint(az)%64)|(H&aA<<(uint(aB)%64)|H&aC<<(uint(aD)%64))|(int64(uint64(H)>>(uint(aD)%64))&aC|int64(uint64(H)>>(uint(aB)%64))&aA|(int64(uint64(H)>>(uint(az)%64))&ay|int64(uint64(H)>>(uint(ax)%64))))), g))
	bU = S & cq
	dW = *(*int64)(unsafe.Add(a, uint32(i+bU)))
	c9 = dW & -9187201950435737472
	if c9 != 0 {
		db = c9
		cs = bU
		goto w
	}
	cr = bU
	bV = 8
x:
	bW = (cr + bV) & S
	dX = *(*int64)(unsafe.Add(a, uint32(i+bW)))
	da = dX & -9187201950435737472
	if da == 0 {
		cr = bW
		bV = bV + 8
		goto x
	}
	db = da
	cs = bW
w:
	ct = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(db)))>>3) + cs) & S
	dx = int32(*(*int8)(unsafe.Add(a, uint32(i+ct))))
	if dx < 0 {
		bu = ct
		goto y
	}
	dY = *(*int64)(unsafe.Add(a, uint32(i)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dY&-9187201950435737472))) >> 3)
y:
	cu = int32(uint32(cq) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bu))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(i+(bu+-8)&S+8))) = uint8(cu)
	bX = -1
	cv = 4
	cw = i + (bu^bX)<<(uint(cv)%32)
	cx = be + (cj^bX)<<(uint(cv)%32)
	dZ = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = d0
	cy = cd + bX
	if cy != 0 {
		cd = cy
		bQ = bT
		bR = ci
		b6 = (bw + -1) & bw
		goto r
	}
	cz = be
	goto o
u:
	if 16 < uint32(e) {
		goto z
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)))
	dO = *(*int64)(unsafe.Add(a, uint32(z)))
	k = dN ^ dO
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	dP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = dP ^ dQ
	D = (k<<(uint(ac)%64) | k&ad<<(uint(ae)%64) | (k&af<<(uint(ag)%64) | k&ah<<(uint(ai)%64)) | (int64(uint64(k)>>(uint(ai)%64))&ah | int64(uint64(k)>>(uint(ag)%64))&af | (int64(uint64(k)>>(uint(ae)%64))&ad | int64(uint64(k)>>(uint(ac)%64))))) * (l ^ -1)
	dR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(D<<(uint(ac)%64)|D&ad<<(uint(ae)%64)|(D&af<<(uint(ag)%64)|D&ah<<(uint(ai)%64))|(int64(uint64(D)>>(uint(ai)%64))&ah|int64(uint64(D)>>(uint(ag)%64))&af|(int64(uint64(D)>>(uint(ae)%64))&ad|int64(uint64(D)>>(uint(ac)%64))))^(dR+b7)^(l<<(uint(ac)%64)|l&ad<<(uint(ae)%64)|(l&af<<(uint(ag)%64)|l&ah<<(uint(ai)%64))|(int64(uint64(l)>>(uint(ai)%64))&ah|int64(uint64(l)>>(uint(ag)%64))&af|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64)))))*k, int64(23))
	goto d
v:
	cl = z + e
	if !(3 < uint32(e)) {
		dI = int64(*(*uint8)(unsafe.Add(a, uint32(cl+-1))))
		dJ = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bx = dJ
		by = dI
		goto b
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(cl+-4))))
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bx = dL
	by = dK
	goto b
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	cm = z + e + -16
	dS = *(*int64)(unsafe.Add(a, uint32(cm)))
	n = c4 ^ dS
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dT = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	o = c5 ^ dT
	E = (n<<(uint(aj)%64) | n&ak<<(uint(al)%64) | (n&am<<(uint(an)%64) | n&ao<<(uint(ap)%64)) | (int64(uint64(n)>>(uint(ap)%64))&ao | int64(uint64(n)>>(uint(an)%64))&am | (int64(uint64(n)>>(uint(al)%64))&ak | int64(uint64(n)>>(uint(aj)%64))))) * (o ^ -1)
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = z
	cn = e
	c7 = base.I64_rotl(E<<(uint(aj)%64)|E&ak<<(uint(al)%64)|(E&am<<(uint(an)%64)|E&ao<<(uint(ap)%64))|(int64(uint64(E)>>(uint(ap)%64))&ao|int64(uint64(E)>>(uint(an)%64))&am|(int64(uint64(E)>>(uint(al)%64))&ak|int64(uint64(E)>>(uint(aj)%64))))^(c6+b7)^(o<<(uint(aj)%64)|o&ak<<(uint(al)%64)|(o&am<<(uint(an)%64)|o&ao<<(uint(ap)%64))|(int64(uint64(o)>>(uint(ap)%64))&ao|int64(uint64(o)>>(uint(an)%64))&am|(int64(uint64(o)>>(uint(al)%64))&ak|int64(uint64(o)>>(uint(aj)%64)))))*n, int64(23))
A:
	dU = *(*int64)(unsafe.Add(a, uint32(bt)))
	p = c4 ^ dU
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	dV = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	q = c5 ^ dV
	F = (p<<(uint(aq)%64) | p&ar<<(uint(as)%64) | (p&at<<(uint(au)%64) | p&av<<(uint(aw)%64)) | (int64(uint64(p)>>(uint(aw)%64))&av | int64(uint64(p)>>(uint(au)%64))&at | (int64(uint64(p)>>(uint(as)%64))&ar | int64(uint64(p)>>(uint(aq)%64))))) * (q ^ -1)
	c8 = base.I64_rotl(F<<(uint(aq)%64)|F&ar<<(uint(as)%64)|(F&at<<(uint(au)%64)|F&av<<(uint(aw)%64))|(int64(uint64(F)>>(uint(aw)%64))&av|int64(uint64(F)>>(uint(au)%64))&at|(int64(uint64(F)>>(uint(as)%64))&ar|int64(uint64(F)>>(uint(aq)%64))))^(c7+c6)^(q<<(uint(aq)%64)|q&ar<<(uint(as)%64)|(q&at<<(uint(au)%64)|q&av<<(uint(aw)%64))|(int64(uint64(q)>>(uint(aw)%64))&av|int64(uint64(q)>>(uint(au)%64))&at|(int64(uint64(q)>>(uint(as)%64))&ar|int64(uint64(q)>>(uint(aq)%64)))))*p, int64(23))
	co = 16
	cp = cn + -16
	if uint32(co) < uint32(cp) {
		bt = bt + co
		cn = cp
		c7 = c8
		goto A
	}
	Q = c8
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = 0
	bZ = b9 + base.B2i32(P&7 != cB)
	if bZ == 1 {
		cG = cB
		goto B
	}
	b0 = 0
	cC = bZ & 1073741822
C:
	b1 = c + b0
	dc = *(*int64)(unsafe.Add(a, uint32(b1)))
	dd = -1
	de = 7
	df = 72340172838076673
	dg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b1))) = int64(uint64(dc^dd)>>(uint(de)%64))&df + (dc | dg)
	cD = b1 + 8
	dh = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = int64(uint64(dh^dd)>>(uint(de)%64))&df + (dh | dg)
	cE = b0 + 16
	cF = cC + -2
	if cF != 0 {
		b0 = cE
		cC = cF
		goto C
	}
	if bZ&1 == 0 {
		goto D
	}
	cG = cE
B:
	cH = c + cG
	di = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(di^-1)>>7)&72340172838076673 + (di | 9187201950435737471)
D:
	if uint32(P) < 8 {
		goto E
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = d1
e:
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
F:
	b2 = c + j
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dy != 128 {
		goto f
	}
	cI = 4
	cJ = c - j<<(uint(cI)%32)
	T = c + (j^-1)<<(uint(cI)%32)
G:
	f = *(*int32)(unsafe.Add(a, uint32(cJ+-8)))
	A = *(*int32)(unsafe.Add(a, uint32(cJ+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	b8 = (dj + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto H
	}
	if 1 < uint32(f) {
		goto I
	}
	dk = 0
	if f != 1 {
		bG = dk
		bH = dk
		goto c
	}
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bG = dl
	bH = dl
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = bn ^ bG
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = bp ^ bH
	I = (bo<<(uint(aE)%64) | bo&aF<<(uint(aG)%64) | (bo&aH<<(uint(aI)%64) | bo&aJ<<(uint(aK)%64)) | (int64(uint64(bn)>>(uint(aK)%64))&aJ | int64(uint64(bn)>>(uint(aI)%64))&aH | (int64(uint64(bn)>>(uint(aG)%64))&aF | int64(uint64(bn)>>(uint(aE)%64))))) * (bq ^ -1)
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(I<<(uint(aE)%64)|I&aF<<(uint(aG)%64)|(I&aH<<(uint(aI)%64)|I&aJ<<(uint(aK)%64))|(int64(uint64(I)>>(uint(aK)%64))&aJ|int64(uint64(I)>>(uint(aI)%64))&aH|(int64(uint64(I)>>(uint(aG)%64))&aF|int64(uint64(I)>>(uint(aE)%64))))^(d9+b8)^(bq<<(uint(aE)%64)|bq&aF<<(uint(aG)%64)|(bq&aH<<(uint(aI)%64)|bq&aJ<<(uint(aK)%64))|(int64(uint64(bp)>>(uint(aK)%64))&aJ|int64(uint64(bp)>>(uint(aI)%64))&aH|(int64(uint64(bp)>>(uint(aG)%64))&aF|int64(uint64(bp)>>(uint(aE)%64)))))*bo, int64(23))
g:
	br = R ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	N = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(R)>>(uint(bO)%64))&bN | int64(uint64(R)>>(uint(bM)%64))&bL | (int64(uint64(R)>>(uint(bK)%64))&bJ | int64(uint64(R)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bI)%64) | N&bJ<<(uint(bK)%64) | (N&bL<<(uint(bM)%64) | N&bN<<(uint(bO)%64)) | (int64(uint64(N)>>(uint(bO)%64))&bN | int64(uint64(N)>>(uint(bM)%64))&bL | (int64(uint64(N)>>(uint(bK)%64))&bJ | int64(uint64(N)>>(uint(bI)%64)))) ^ br*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(a6)%64) | h&a7<<(uint(a8)%64) | (h&a9<<(uint(ba)%64) | h&bb<<(uint(bc)%64)) | (int64(uint64(h)>>(uint(bc)%64))&bb | int64(uint64(h)>>(uint(ba)%64))&a9 | (int64(uint64(h)>>(uint(a8)%64))&a7 | int64(uint64(h)>>(uint(a6)%64))))) * (y ^ -1)
	b3 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a6)%64)|y&a7<<(uint(a8)%64)|(y&a9<<(uint(ba)%64)|y&bb<<(uint(bc)%64))|(int64(uint64(y)>>(uint(bc)%64))&bb|int64(uint64(y)>>(uint(ba)%64))&a9|(int64(uint64(y)>>(uint(a8)%64))&a7|int64(uint64(y)>>(uint(a6)%64)))))*h^(O<<(uint(a6)%64)|O&a7<<(uint(a8)%64)|(O&a9<<(uint(ba)%64)|O&bb<<(uint(bc)%64))|(int64(uint64(O)>>(uint(bc)%64))&bb|int64(uint64(O)>>(uint(ba)%64))&a9|(int64(uint64(O)>>(uint(a8)%64))&a7|int64(uint64(O)>>(uint(a6)%64))))), h))
	bf = d & b3
	ej = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	dr = ej & -9187201950435737472
	if dr != 0 {
		cQ = bf
		dt = dr
		goto J
	}
	cP = bf
	b4 = 8
K:
	b5 = (cP + b4) & d
	ek = *(*int64)(unsafe.Add(a, uint32(c+b5)))
	ds = ek & -9187201950435737472
	if ds == 0 {
		cP = b5
		b4 = b4 + 8
		goto K
	}
	cQ = b5
	dt = ds
J:
	cR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3) + cQ) & d
	dz = int32(*(*int8)(unsafe.Add(a, uint32(c+cR))))
	if dz < 0 {
		bg = cR
		goto L
	}
	el = *(*int64)(unsafe.Add(a, uint32(c)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(el&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(j-bf))&d) < 8 {
		goto M
	}
	cS = c + bg
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c+(bg+-8)&d+8))) = uint8(cT)
	U = c + (bg^-1)<<4
	if dA != 255 {
		goto N
	}
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cU)
	em = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(U))) = en
f:
	if j != d {
		j = j + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cW = ca
P:
	cX = cW
	goto q
E:
	if P == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, P)
	goto e
M:
	cV = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cV)
	goto f
H:
	if 16 < uint32(f) {
		goto Q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	eb = *(*int64)(unsafe.Add(a, uint32(A)))
	s = ea ^ eb
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ec ^ ed
	J = (s<<(uint(aL)%64) | s&aM<<(uint(aN)%64) | (s&aO<<(uint(aP)%64) | s&aQ<<(uint(aR)%64)) | (int64(uint64(s)>>(uint(aR)%64))&aQ | int64(uint64(s)>>(uint(aP)%64))&aO | (int64(uint64(s)>>(uint(aN)%64))&aM | int64(uint64(s)>>(uint(aL)%64))))) * (t ^ -1)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(J<<(uint(aL)%64)|J&aM<<(uint(aN)%64)|(J&aO<<(uint(aP)%64)|J&aQ<<(uint(aR)%64))|(int64(uint64(J)>>(uint(aR)%64))&aQ|int64(uint64(J)>>(uint(aP)%64))&aO|(int64(uint64(J)>>(uint(aN)%64))&aM|int64(uint64(J)>>(uint(aL)%64))))^(ee+b8)^(t<<(uint(aL)%64)|t&aM<<(uint(aN)%64)|(t&aO<<(uint(aP)%64)|t&aQ<<(uint(aR)%64))|(int64(uint64(t)>>(uint(aR)%64))&aQ|int64(uint64(t)>>(uint(aP)%64))&aO|(int64(uint64(t)>>(uint(aN)%64))&aM|int64(uint64(t)>>(uint(aL)%64)))))*s, int64(23))
	goto g
I:
	cK = A + f
	if !(3 < uint32(f)) {
		d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cK+-1))))
		d6 = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bG = d6
		bH = d5
		goto c
	}
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(cK+-4))))
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bG = d8
	bH = d7
	goto c
Q:
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = A + f + -16
	ef = *(*int64)(unsafe.Add(a, uint32(cL)))
	u = dm ^ ef
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	v = dn ^ eg
	K = (u<<(uint(aS)%64) | u&aT<<(uint(aU)%64) | (u&aV<<(uint(aW)%64) | u&aX<<(uint(aY)%64)) | (int64(uint64(u)>>(uint(aY)%64))&aX | int64(uint64(u)>>(uint(aW)%64))&aV | (int64(uint64(u)>>(uint(aU)%64))&aT | int64(uint64(u)>>(uint(aS)%64))))) * (v ^ -1)
	do = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = A
	cM = f
	dp = base.I64_rotl(K<<(uint(aS)%64)|K&aT<<(uint(aU)%64)|(K&aV<<(uint(aW)%64)|K&aX<<(uint(aY)%64))|(int64(uint64(K)>>(uint(aY)%64))&aX|int64(uint64(K)>>(uint(aW)%64))&aV|(int64(uint64(K)>>(uint(aU)%64))&aT|int64(uint64(K)>>(uint(aS)%64))))^(do+b8)^(v<<(uint(aS)%64)|v&aT<<(uint(aU)%64)|(v&aV<<(uint(aW)%64)|v&aX<<(uint(aY)%64))|(int64(uint64(v)>>(uint(aY)%64))&aX|int64(uint64(v)>>(uint(aW)%64))&aV|(int64(uint64(v)>>(uint(aU)%64))&aT|int64(uint64(v)>>(uint(aS)%64)))))*u, int64(23))
R:
	eh = *(*int64)(unsafe.Add(a, uint32(bv)))
	w = dm ^ eh
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	ei = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	x = dn ^ ei
	L = (w<<(uint(aZ)%64) | w&a0<<(uint(a1)%64) | (w&a2<<(uint(a3)%64) | w&a4<<(uint(a5)%64)) | (int64(uint64(w)>>(uint(a5)%64))&a4 | int64(uint64(w)>>(uint(a3)%64))&a2 | (int64(uint64(w)>>(uint(a1)%64))&a0 | int64(uint64(w)>>(uint(aZ)%64))))) * (x ^ -1)
	dq = base.I64_rotl(L<<(uint(aZ)%64)|L&a0<<(uint(a1)%64)|(L&a2<<(uint(a3)%64)|L&a4<<(uint(a5)%64))|(int64(uint64(L)>>(uint(a5)%64))&a4|int64(uint64(L)>>(uint(a3)%64))&a2|(int64(uint64(L)>>(uint(a1)%64))&a0|int64(uint64(L)>>(uint(aZ)%64))))^(dp+do)^(x<<(uint(aZ)%64)|x&a0<<(uint(a1)%64)|(x&a2<<(uint(a3)%64)|x&a4<<(uint(a5)%64))|(int64(uint64(x)>>(uint(a5)%64))&a4|int64(uint64(x)>>(uint(a3)%64))&a2|(int64(uint64(x)>>(uint(a1)%64))&a0|int64(uint64(x)>>(uint(aZ)%64)))))*w, int64(23))
	cN = 16
	cO = cM + -16
	if uint32(cN) < uint32(cO) {
		bv = bv + cN
		cM = cO
		dp = dq
		goto R
	}
	R = dq
	goto g
N:
	eo = *(*int64)(unsafe.Add(a, uint32(T)))
	ep = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(T))) = ep
	*(*int64)(unsafe.Add(a, uint32(U))) = eo
	eq = *(*int64)(unsafe.Add(a, uint32(T)+8))
	er = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = er
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = eq
	goto G
O:
	cW = d
	goto P
}
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, c, aP, w, P, aQ, x, y, i, Q, R, S, l, z, A, b int32
	var aR, g, aS, aT, aU, aV, aW, aX, T, U, aY, B, V, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, d, e, cL, W, C int32
	var X, cM, cN, cO, cP, Y, D, cQ, q, cR, Z, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, j, k, aa, ab, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var ac, r, ad, ae, af, o, E, c9, u, da, db, dc, dd, de, ag, df int32
	var ah, f, dg, ai, aj, ak, al, dh, v, di, n, F, am, dj, an, G int32
	var ao, dk, dl, dm, dn, do, H, ap, dp, I, dq, h, aq, ar, dr, ds int32
	var s, t, as, at, au, J, av, K, aw, ax, ay, dt, az, aA, aB, du int32
	var dv, dw, dx, L, aC, aD, dy, p, dz, aE, dA, dB, dC, aF, aG, dD int32
	var dE, N, dF, aH, O, aI int32
	var aJ, aK, aL, dG, dH, dI, dJ, aM, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, aN, eg, eh, ei, ej, ek, el, em int64
	var en int64
	_ = c9
	aO = m.G0
	c = aO - 384
	m.G0 = c
	aP = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if w <= -1 {
		goto r
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4]))) = w + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[5]))))
	if aQ == 0 {
		goto s
	}
	Fn186(m)
	a = m.M
s:
	x = m.Env.Malloc(m, int32(400))
	a = m.M
	if x == 0 {
		goto t
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 100
	i = c + 344
	Q = 4
	R = c + 248 | Q
	S = c + 208 | Q
	l = y
	z = x
	A = y
u:
	b = c + 64
	switch A {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8:
		goto D
	case 9:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	case 14:
		goto J
	case 15:
		goto K
	case 16:
		goto L
	case 17:
		goto M
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 21:
		goto Q
	case 22:
		goto R
	case 23:
		goto S
	case 24:
		goto T
	case 25:
		goto U
	case 26:
		goto V
	case 27:
		goto W
	case 28:
		goto X
	case 29:
		goto Y
	case 30:
		goto Z
	case 31:
		goto aa
	case 32:
		goto ab
	case 33:
		goto ac
	case 34:
		goto ad
	case 35:
		goto ae
	case 36:
		goto af
	case 37:
		goto ag
	case 38:
		goto ah
	case 39:
		goto ai
	case 40:
		goto aj
	case 41:
		goto ak
	case 42:
		goto al
	case 43:
		goto am
	case 44:
		goto an
	case 45:
		goto ao
	case 46:
		goto ap
	case 47:
		goto aq
	case 48:
		goto ar
	case 49:
		goto as
	case 50:
		goto at
	case 51:
		goto au
	case 52:
		goto av
	case 53:
		goto aw
	case 54:
		goto ax
	case 55:
		goto ay
	case 56:
		goto az
	case 57:
		goto aA
	case 58:
		goto aB
	case 59:
		goto aC
	case 60:
		goto aD
	case 61:
		goto aE
	case 62:
		goto aF
	case 63:
		goto aG
	case 64:
		goto aH
	case 65:
		goto aI
	case 66:
		goto aJ
	case 67:
		goto aK
	case 68:
		goto aL
	case 69:
		goto aM
	case 70:
		goto aN
	case 71:
		goto aO
	case 72:
		goto aP
	case 73:
		goto aQ
	case 74:
		goto aR
	case 75:
		goto aS
	case 76:
		goto aT
	case 77:
		goto aU
	case 78:
		goto aV
	case 79:
		goto aW
	case 80:
		goto aX
	case 81:
		goto aY
	case 82:
		goto aZ
	case 83:
		goto a0
	case 84:
		goto a1
	case 85:
		goto a2
	case 86:
		goto a3
	case 87:
		goto a4
	case 88:
		goto a5
	case 89:
		goto a6
	case 90:
		goto a7
	case 91:
		goto a8
	case 92:
		goto a9
	case 93:
		goto ba
	case 94:
		goto bb
	case 95:
		goto bc
	case 96:
		goto bd
	case 97:
		goto be
	case 98:
		goto bf
	case 99:
		goto bg
	case 100:
		goto bh
	case 101:
		goto bi
	case 102:
		goto bj
	case 103:
		goto bk
	case 104:
		goto bl
	case 105:
		goto bm
	case 106:
		goto bn
	case 107:
		goto bo
	case 108:
		goto bp
	case 109:
		goto bq
	case 110:
		goto br
	case 111:
		goto bs
	case 112:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
a:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if aR == -1 {
		goto e
	}
	dG = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dJ
	aM = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = aM
	if base.I32_wrap_i64(aM) == -2147483588 {
		az = l
		aA = z
		goto f
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = 4294967296
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aS + 518148
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 292
	aT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aU = Fn1001(m, aT, c+160)
	a = m.M
	if aU != 0 {
		goto bv
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = aV
	dK = *(*int64)(unsafe.Add(a, uint32(c)+292))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dK
	aW = m.G1
	Fn1031(m, c+336, g, aW+204889, 4, c+144)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if aX == 0 {
		goto bw
	}
	dL = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dO
d:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	Fn981(m, c+104)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if l == 0 {
		goto bx
	}
	J = au
	av = l
by:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	ay = av + -1
	if ay != 0 {
		J = J + 4
		av = ay
		goto by
	}
bx:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if dt == 0 {
		goto i
	}
	m.Env.Free(m, au)
	a = m.M
i:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dx != 1 {
		goto bz
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aC != 0 {
		goto bA
	}
	m.Env.PyErr_SetRaisedException(m, L)
	a = m.M
bB:
	aF = 0
bC:
	aG = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4]))) = dD + -1
	m.G0 = c + 384
	return aF
r:
	dE = m.G0
	N = dE - 16
	m.G0 = N
	if w != -1 {
		goto bD
	}
	dF = m.G2
	aH = 8
	O = m.G1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(dF+aH)<<32 | base.I64_extend_i32_u(O+525876)
	Fn217(m, O+3861, N+aH, O+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn194(m, 4, 400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	du = m.G1
	Fn1256(m, c+24, c+196, du+500760)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dv != 0 {
		goto i
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = dw
	goto bC
bt:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483760
	goto a
bs:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483759
	goto a
br:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483758
	goto a
bq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483757
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483540
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483541
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483542
	goto a
bm:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483753
	goto a
bl:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483752
	goto a
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483751
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483750
	goto a
bi:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483749
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483748
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483747
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483746
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483745
	goto a
bd:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483744
	goto a
bc:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483743
	goto a
bb:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483742
	goto a
ba:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483741
	goto a
a9:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483740
	goto a
a8:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483739
	goto a
a7:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483738
	goto a
a6:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483737
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483736
	goto a
a4:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	goto a
a3:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483734
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483733
	goto a
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483732
	goto a
a0:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483731
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483730
	goto a
aY:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483729
	goto a
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483728
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483727
	goto a
aV:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483726
	goto a
aU:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483725
	goto a
aT:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483724
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483723
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483722
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483721
	goto a
aP:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483720
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483719
	goto a
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483718
	goto a
aM:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483717
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483716
	goto a
aK:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483715
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483714
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483713
	goto a
aH:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483712
	goto a
aG:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483711
	goto a
aF:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483710
	goto a
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483709
	goto a
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483708
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483707
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483706
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483705
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483704
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483703
	goto a
ax:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483702
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483701
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483700
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483699
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483698
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483697
	goto a
ar:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483696
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483695
	goto a
ap:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483694
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483693
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483692
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483691
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483690
	goto a
ak:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483689
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483688
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483687
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483686
	goto a
ag:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483685
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483684
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483683
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483682
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483681
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483680
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483679
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483678
	goto a
Y:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483677
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483676
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483675
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483674
	goto a
U:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483673
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aJ
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483672
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483625
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483626
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483627
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483628
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483629
	goto a
N:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483666
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483665
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483664
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483663
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483662
	goto a
I:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483661
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483660
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483659
	goto a
F:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483658
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483657
	goto a
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483656
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483655
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483654
	goto a
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483653
	goto a
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483652
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483651
	goto a
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483650
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483649
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2147483648
	goto a
f:
	Fn981(m, c+104)
	a = m.M
	aB = A + 1
	if aB != 113 {
		l = az
		z = aA
		A = aB
		goto u
	}
	goto e
j:
	ek = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = el
	em = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = em
	en = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = en
	goto d
k:
	eg = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ej
	goto d
bE:
	Fn193(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	ds = m.G1
	Fn167(m, ds+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	I = m.G1
	dq = m.G0
	h = dq - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 461977
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I + 495508
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c + 383
	aq = m.G2
	aN = 32
	ar = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(aq+28)<<(uint(aN)%64) | base.I64_extend_i32_u(h+ar)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(aq+ar)<<(uint(aN)%64) | base.I64_extend_i32_u(h)
	dr = m.G1
	Fn217(m, dr+3518, h+16, I+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	dp = m.G1
	Fn167(m, dp+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	T = c + 16
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aY = m.G1
	B = 37
	if U < 0 {
		goto bG
	}
	V = 87
bH:
	switch V {
	default:
		d = aY + 44770
		e = B
	case 1:
		goto bI
	case 2:
		goto bJ
	case 3:
		goto bK
	case 4:
		goto bL
	case 5:
		goto bM
	case 6:
		goto bN
	case 7:
		goto bO
	case 8:
		goto bP
	case 9:
		goto bQ
	case 10:
		goto bR
	case 11:
		goto bS
	case 12:
		goto bT
	case 13:
		goto bU
	case 14:
		goto bV
	case 15:
		goto bW
	case 16:
		goto bX
	case 17:
		goto bY
	case 18:
		goto bZ
	case 19:
		goto b0
	case 20:
		goto b1
	case 21:
		goto b2
	case 22:
		goto b3
	case 23:
		goto b4
	case 24:
		goto b5
	case 25:
		goto b6
	case 26:
		goto b7
	case 27:
		goto b8
	case 28:
		goto b9
	case 29:
		goto ca
	case 30:
		goto cb
	case 31:
		goto cc
	case 32:
		goto cd
	case 33:
		goto ce
	case 34:
		goto cf
	case 35, 61:
		goto cg
	case 36:
		goto ch
	case 37:
		goto ci
	case 38:
		goto cj
	case 39:
		goto ck
	case 40:
		goto cl
	case 41:
		goto cm
	case 42:
		goto cn
	case 43:
		goto co
	case 44:
		goto cp
	case 45:
		goto cq
	case 46:
		goto cr
	case 47:
		goto cs
	case 48:
		goto ct
	case 49:
		goto cu
	case 50:
		goto cv
	case 51:
		goto cw
	case 52:
		goto cx
	case 53:
		goto cy
	case 54:
		goto cz
	case 55:
		goto cA
	case 56:
		goto cB
	case 57:
		goto cC
	case 58:
		goto cD
	case 59:
		goto cE
	case 60:
		goto cF
	case 62:
		goto cG
	case 63:
		goto cH
	case 64:
		goto cI
	case 65:
		goto cJ
	case 66:
		goto cK
	case 67:
		goto cL
	case 68:
		goto cM
	case 69:
		goto cN
	case 70:
		goto cO
	case 71:
		goto cP
	case 72:
		goto cQ
	case 73:
		goto cR
	case 74:
		goto cS
	case 75:
		goto cT
	case 76:
		goto cU
	case 77:
		goto cV
	case 78:
		goto cW
	case 79:
		goto cX
	case 80:
		goto cY
	case 81:
		goto cZ
	case 82:
		goto c0
	case 83:
		goto c1
	case 84:
		goto c2
	case 85:
		goto c3
	case 86:
		goto c4
	case 87:
		goto c5
	case 88:
		goto c6
	case 89:
		goto c7
	case 90:
		goto c8
	case 91:
		goto c9
	case 92:
		goto da
	case 93:
		goto db
	case 94:
		goto dc
	case 95:
		goto dd
	case 96:
		goto de
	case 97:
		goto df
	case 98:
		goto dg
	case 99:
		goto dh
	case 100:
		goto di
	case 101:
		goto dj
	case 102:
		goto dk
	case 103:
		goto dl
	case 104:
		goto dm
	case 105:
		goto dn
	case 106:
		goto do
	case 107:
		goto dp
	case 108:
		goto dq
	case 109:
		goto dr
	case 110:
		goto ds
	case 111:
		goto dt
	case 112:
		goto du
	}
b:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(T))) = d
	cL = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn1255(m, c+336, g, cL+55276, 23, W, C)
	a = m.M
	dP = *(*int64)(unsafe.Add(a, uint32(c)+336))
	if dP != 1 {
		goto dv
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dT
	goto d
du:
	cK = m.G1
	d = cK + 49767
	e = 118
	goto b
dt:
	cJ = m.G1
	d = cJ + 49605
	e = 162
	goto b
ds:
	cI = m.G1
	d = cI + 49576
	e = 29
	goto b
dr:
	cH = m.G1
	d = cH + 49507
	e = 69
	goto b
dq:
	cG = m.G1
	d = cG + 49406
	e = 101
	goto b
dp:
	cF = m.G1
	d = cF + 49320
	e = 86
	goto b
do:
	cE = m.G1
	d = cE + 49237
	e = 83
	goto b
dn:
	cD = m.G1
	d = cD + 49206
	e = 31
	goto b
dm:
	cC = m.G1
	d = cC + 49139
	e = 67
	goto b
dl:
	cB = m.G1
	d = cB + 49099
	e = 40
	goto b
dk:
	cA = m.G1
	d = cA + 49062
	e = B
	goto b
dj:
	cz = m.G1
	d = cz + 49011
	e = 51
	goto b
di:
	cy = m.G1
	d = cy + 48972
	e = 39
	goto b
dh:
	cx = m.G1
	d = cx + 48909
	e = 63
	goto b
dg:
	cw = m.G1
	d = cw + 48862
	e = 47
	goto b
df:
	cv = m.G1
	d = cv + 48826
	e = 36
	goto b
de:
	cu = m.G1
	d = cu + 48791
	e = 35
	goto b
dd:
	ct = m.G1
	d = ct + 48759
	e = 32
	goto b
dc:
	cs = m.G1
	d = cs + 48718
	e = 41
	goto b
db:
	cr = m.G1
	d = cr + 48688
	e = 30
	goto b
da:
	cq = m.G1
	d = cq + 48650
	e = 38
	goto b
c9:
	cp = m.G1
	d = cp + 48623
	e = 27
	goto b
c8:
	co = m.G1
	d = co + 48598
	e = 25
	goto b
c7:
	cn = m.G1
	d = cn + 48551
	e = 47
	goto b
c6:
	cm = m.G1
	d = cm + 48494
	e = 57
	goto b
c5:
	cl = m.G1
	d = cl + 48392
	e = 102
	goto b
c4:
	ck = m.G1
	d = ck + 48368
	e = 24
	goto b
c3:
	cj = m.G1
	d = cj + 48331
	e = B
	goto b
c2:
	ci = m.G1
	d = ci + 48293
	e = 38
	goto b
c1:
	ch = m.G1
	d = ch + 48260
	e = 33
	goto b
c0:
	cg = m.G1
	d = cg + 48218
	e = 42
	goto b
cZ:
	cf = m.G1
	d = cf + 48185
	e = 33
	goto b
cY:
	ce = m.G1
	d = ce + 48127
	e = 58
	goto b
cX:
	cd = m.G1
	d = cd + 48096
	e = 31
	goto b
cW:
	cc = m.G1
	d = cc + 48061
	e = 35
	goto b
cV:
	cb = m.G1
	d = cb + 48032
	e = 29
	goto b
cU:
	ca = m.G1
	d = ca + 48005
	e = 27
	goto b
cT:
	b9 = m.G1
	d = b9 + 47956
	e = 49
	goto b
cS:
	b8 = m.G1
	d = b8 + 47920
	e = 36
	goto b
cR:
	b7 = m.G1
	d = b7 + 47879
	e = 41
	goto b
cQ:
	b6 = m.G1
	d = b6 + 47847
	e = 32
	goto b
cP:
	b5 = m.G1
	d = b5 + 47800
	e = 47
	goto b
cO:
	b4 = m.G1
	d = b4 + 47772
	e = 28
	goto b
cN:
	b3 = m.G1
	d = b3 + 47744
	e = 28
	goto b
cM:
	b2 = m.G1
	d = b2 + 47718
	e = 26
	goto b
cL:
	b1 = m.G1
	d = b1 + 47647
	e = 71
	goto b
cK:
	b0 = m.G1
	d = b0 + 47598
	e = 49
	goto b
cJ:
	bZ = m.G1
	d = bZ + 47536
	e = 62
	goto b
cI:
	bY = m.G1
	d = bY + 47508
	e = 28
	goto b
cH:
	bX = m.G1
	d = bX + 47470
	e = 38
	goto b
cG:
	bW = m.G1
	d = bW + 47432
	e = 38
	goto b
cF:
	d = 1
	e = 0
	goto b
cE:
	bV = m.G1
	d = bV + 47407
	e = 25
	goto b
cD:
	bU = m.G1
	d = bU + 47387
	e = 20
	goto b
cC:
	bT = m.G1
	d = bT + 47338
	e = 49
	goto b
cB:
	bS = m.G1
	d = bS + 47279
	e = 59
	goto b
cA:
	bR = m.G1
	d = bR + 47219
	e = 60
	goto b
cz:
	bQ = m.G1
	d = bQ + 47190
	e = 29
	goto b
cy:
	bP = m.G1
	d = bP + 47124
	e = 66
	goto b
cx:
	bO = m.G1
	d = bO + 47094
	e = 30
	goto b
cw:
	bN = m.G1
	d = bN + 47026
	e = 68
	goto b
cv:
	bM = m.G1
	d = bM + 46961
	e = 65
	goto b
cu:
	bL = m.G1
	d = bL + 46892
	e = 69
	goto b
ct:
	bK = m.G1
	d = bK + 46861
	e = 31
	goto b
cs:
	bJ = m.G1
	d = bJ + 46803
	e = 58
	goto b
cr:
	bI = m.G1
	d = bI + 46772
	e = 31
	goto b
cq:
	bH = m.G1
	d = bH + 46744
	e = 28
	goto b
cp:
	bG = m.G1
	d = bG + 46717
	e = 27
	goto b
co:
	bF = m.G1
	d = bF + 46688
	e = 29
	goto b
cn:
	bE = m.G1
	d = bE + 46659
	e = 29
	goto b
cm:
	bD = m.G1
	d = bD + 46631
	e = 28
	goto b
cl:
	bC = m.G1
	d = bC + 46584
	e = 47
	goto b
ck:
	bB = m.G1
	d = bB + 46553
	e = 31
	goto b
cj:
	bA = m.G1
	d = bA + 46518
	e = 35
	goto b
ci:
	bz = m.G1
	d = bz + 46484
	e = 34
	goto b
ch:
	by = m.G1
	d = by + 46450
	e = 34
	goto b
cg:
	bx = m.G1
	d = bx + 46424
	e = 26
	goto b
cf:
	bw = m.G1
	d = bw + 46381
	e = 43
	goto b
ce:
	bv = m.G1
	d = bv + 46342
	e = 39
	goto b
cd:
	bu = m.G1
	d = bu + 46276
	e = 66
	goto b
cc:
	bt = m.G1
	d = bt + 46209
	e = 67
	goto b
cb:
	bs = m.G1
	d = bs + 46133
	e = 76
	goto b
ca:
	br = m.G1
	d = br + 46103
	e = 30
	goto b
b9:
	bq = m.G1
	d = bq + 46060
	e = 43
	goto b
b8:
	bp = m.G1
	d = bp + 46036
	e = 24
	goto b
b7:
	bo = m.G1
	d = bo + 45931
	e = 105
	goto b
b6:
	bn = m.G1
	d = bn + 45825
	e = 106
	goto b
b5:
	bm = m.G1
	d = bm + 45794
	e = 31
	goto b
b4:
	bl = m.G1
	d = bl + 45751
	e = 43
	goto b
b3:
	bk = m.G1
	d = bk + 45709
	e = 42
	goto b
b2:
	bj = m.G1
	d = bj + 45679
	e = 30
	goto b
b1:
	bi = m.G1
	d = bi + 45634
	e = 45
	goto b
b0:
	bh = m.G1
	d = bh + 45601
	e = 33
	goto b
bZ:
	bg = m.G1
	d = bg + 45581
	e = 20
	goto b
bY:
	bf = m.G1
	d = bf + 45498
	e = 83
	goto b
bX:
	be = m.G1
	d = be + 45426
	e = 72
	goto b
bW:
	bd = m.G1
	d = bd + 45383
	e = 43
	goto b
bV:
	bc = m.G1
	d = bc + 45324
	e = 59
	goto b
bU:
	bb = m.G1
	d = bb + 45257
	e = 67
	goto b
bT:
	ba = m.G1
	d = ba + 45195
	e = 62
	goto b
bS:
	a9 = m.G1
	d = a9 + 45160
	e = 35
	goto b
bR:
	a8 = m.G1
	d = a8 + 45138
	e = 22
	goto b
bQ:
	a7 = m.G1
	d = a7 + 45108
	e = 30
	goto b
bP:
	a6 = m.G1
	d = a6 + 45090
	e = 18
	goto b
bO:
	a5 = m.G1
	d = a5 + 45075
	e = 15
	goto b
bN:
	a4 = m.G1
	d = a4 + 45061
	e = 14
	goto b
bM:
	a3 = m.G1
	d = a3 + 45010
	e = 51
	goto b
bL:
	a2 = m.G1
	d = a2 + 44967
	e = 43
	goto b
bK:
	a1 = m.G1
	d = a1 + 44875
	e = 92
	goto b
bJ:
	a0 = m.G1
	d = a0 + 44828
	e = 47
	goto b
bI:
	aZ = m.G1
	d = aZ + 44807
	e = 21
	goto b
bG:
	V = U ^ -2147483648
	goto bH
dv:
	X = 0
	Fn1000(m, c+208, c+104, X)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if cM != X {
		t = c + 208
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cN
	dU = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dU
	cO = m.G1
	Fn1031(m, c+336, g, cO+55299, 22, c+160)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if cP != 0 {
		t = c + 336
		goto j
	}
	Y = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cQ = m.G0
	q = cQ - 16
	m.G0 = q
	cR = m.G1
	if D < 0 {
		goto dw
	}
	Z = 87
dx:
	switch Z + -12 {
	case 0, 1, 2, 24, 25, 26, 27:
		j = cR + 44604
		k = 25
		goto c
	default:
	case 4:
		goto dy
	case 6:
		goto dz
	case 15, 29, 30, 31, 32, 71:
		goto dA
	case 69:
		goto dB
	case 70:
		goto dC
	case 77:
		goto dD
	}
	Fn1004(m, q+8, D)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	j = cT
	k = cS
c:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(Y))) = j
	m.G0 = q + 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != ab {
		goto dE
	}
	c0 = m.Env.Memcmp(m, W, aa, C)
	a = m.M
	if c0 == 0 {
		goto l
	}
dE:
	c1 = m.G1
	Fn1255(m, c+336, g, c1+55321, 21, aa, ab)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if c2 == 0 {
		goto dF
	}
	dV = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dY
	goto d
dD:
	cZ = m.G1
	j = cZ + 44731
	k = 39
	goto c
dC:
	cY = m.G1
	j = cY + 44661
	k = 41
	goto c
dB:
	cX = m.G1
	j = cX + 44629
	k = 32
	goto c
dA:
	cW = m.G1
	j = cW + 44702
	k = 29
	goto c
dz:
	cV = m.G1
	j = cV + 44584
	k = 20
	goto c
dy:
	cU = m.G1
	j = cU + 44547
	k = 37
	goto c
dw:
	Z = D ^ -2147483648
	goto dx
l:
	Fn1033(m, c+336, c+104)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if c7 == 0 {
		goto dG
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(c)+360))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d3
	goto d
dF:
	Fn1000(m, c+248, c+104, 1)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if c3 != 0 {
		s = c + 248
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = c4
	dZ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dZ
	c5 = m.G1
	Fn1031(m, c+336, g, c5+55342, 20, c+160)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if c6 == 0 {
		goto l
	}
	s = c + 336
	goto k
dG:
	c8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+340))
	r = m.Env.PyUnicode_FromStringAndSize(m, c8+55362, int32(15))
	a = m.M
	if r == 0 {
		goto bF
	}
	if ac != 0 {
		o = ac
		goto m
	}
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		o = ad
		goto m
	}
	af = m.G15
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	o = af
m:
	E = m.Env.PyDict_SetItem(m, g, r, o)
	a = m.M
	c9 = base.B2i32(-1 < E)
	if -1 < E {
		goto n
	}
	u = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if u == 0 {
		goto dH
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[2])))
	if dc == 2 {
		goto dI
	}
	Fn187(m, c+383)
	a = m.M
dI:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	if db == de {
		goto bE
	}
	ag = 0
	df = m.G0
	ah = 48
	f = df - ah
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ag)
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dg)
	Fn3039(m, f+36, f+47)
	a = m.M
	d4 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = d7
	m.G0 = f + ah
	d8 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = eb
n:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if -1 < E {
		goto dJ
	}
	ec = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ef
	goto d
dH:
	Fn189(m, c+304)
	a = m.M
	goto n
dJ:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if l != dh {
		H = z
		goto q
	}
	v = c + 196
	di = m.G0
	n = di - 16
	m.G0 = n
	F = 4
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	an = am << 1
	if uint32(F) < uint32(an) {
		goto dK
	}
	G = F
dL:
	ao = 4
	Fn259(m, n+F, am, dj, G, ao, ao)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dk != 1 {
		goto dM
	}
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, dl, dm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(H+l<<2))) = g
	ap = l + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ap
	az = ap
	aA = H
	goto f
dN:
	do = *(*int32)(unsafe.Add(a, uint32(c)+200))
	H = do
	goto q
dK:
	G = an
	goto dL
dM:
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = dn
	m.G0 = n + 16
	goto dN
bA:
	dB = *(*int32)(unsafe.Add(a, uint32(L+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(L+12)))
	Fn190(m, aC, dB, dC)
	a = m.M
	goto bB
bz:
	aD = m.G1
	dy = m.G0
	p = dy - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(p))) = aD + 205295
	dz = m.G2
	aE = 8
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(dz+aE)<<32 | base.I64_extend_i32_u(p)
	dA = m.G1
	Fn217(m, dA+3861, p+aE, aD+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	aI = m.G1
	Fn217(m, aI+205496, 125, aI+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, q, ac, ad, ae, v, af, g, w, x, f, ag, y, z, i int32
	var ah, ai, aj, ak, al, j, A, am, B, c, an, k, ao, ap, C, aq int32
	var D, E, ar, F, l, G, H, e, r, as, at, au, I, av, aw, ax int32
	var ay, az, aA, aB, h, n, o, aC, aD, aE, aF, J, K, aG, s, aH int32
	var aI, aJ, p, t, aK, aL, aM, L, aN, aO, aP, aQ, N, O, u, aR int32
	var aS, aT, aU, aV, P, aW, aX, Q, R, d, S, T, U, V int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, X, Y, Z, aa int64
	ab = m.G0
	b = ab - 272
	m.G0 = b
	q = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = aY
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if ac != 2 {
		goto f
	}
	v = q + 505452
g:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	x = m.Env.PyDict_GetItemRef(m, g, af, b+224)
	a = m.M
	if x < w {
		goto h
	}
	if x == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	Fn1428(m, b+224, b+184, l2, l3)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ag == 0 {
		goto j
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 272
	return
f:
	ad = m.G1
	ae = Fn272(m, ad+505448, b+224)
	a = m.M
	v = ae
	goto g
b:
	Fn1429(m, b, e+8)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	r = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bc
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if as != 2 {
		goto k
	}
	I = r + 505500
l:
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn1125(m, b+224, g, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aw == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bf
	ax = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
c:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + -1
	if V != 1 {
		goto a
	}
	Fn1374(m, b+12)
	a = m.M
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, i)
	a = m.M
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		e = l
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = l
	goto b
i:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))))
	if ap == 3 {
		goto o
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C + 500064
	Fn1058(m, C+500068, b+224)
	a = m.M
o:
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E <= -1 {
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	e = F
	goto b
h:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto p
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if aj == 2 {
		goto q
	}
	Fn187(m, b+271)
	a = m.M
q:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	if ai == al {
		goto n
	}
	j = b + 152
	A = 0
	am = m.G0
	B = 48
	c = am - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(an)
	Fn3039(m, c+36, c+47)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = a6
	m.G0 = c + B
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = b + 152
	a7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	goto a
p:
	Fn189(m, b+152)
	a = m.M
	goto r
k:
	at = m.G1
	au = Fn272(m, at+505496, b+184)
	a = m.M
	I = au
	goto l
m:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	W = base.I64_extend_i32_u(az+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W | base.I64_extend_i32_u(b+16)
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W | base.I64_extend_i32_u(h+515092)
	Fn214(m, b+184, h+30594, b+224)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bg
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if aD != 2 {
		goto s
	}
	J = h + 502540
t:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn973(m, b+224, g, K)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if aG != 1 {
		goto u
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
v:
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if n == 0 {
		goto c
	}
	m.Env.Free(m, o)
	a = m.M
	goto c
s:
	aE = m.G1
	aF = Fn272(m, aE+502536, b+224)
	a = m.M
	J = aF
	goto t
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if l2 == 0 {
		p = s
		goto e
	}
	if s&255 != 2 {
		p = s
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+184, aH, K)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if aI != 0 {
		goto v
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	p = aJ
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	t = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bl
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if aK != 2 {
		goto w
	}
	L = t + 505468
x:
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn1125(m, b+224, g, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aO != 1 {
		goto y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + -1
	if O != N {
		goto z
	}
	Fn1374(m, b+64)
	a = m.M
z:
	if n == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
w:
	aL = m.G1
	aM = Fn272(m, aL+505464, b+184)
	a = m.M
	L = aM
	goto x
y:
	u = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bp
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if aT != 2 {
		goto A
	}
	P = u + 505484
B:
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn973(m, b+104, g, aW)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if aX != 1 {
		goto C
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if n == 0 {
		goto D
	}
	m.Env.Free(m, o)
	a = m.M
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + -1
	if Q != 1 {
		goto a
	}
	Fn1374(m, b+64)
	a = m.M
	goto a
A:
	aU = m.G1
	aV = Fn272(m, aU+505480, b+224)
	a = m.M
	P = aV
	goto B
C:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto E
	}
	if p&255 == 2 {
		goto F
	}
	S = p
G:
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	if R&255 == 2 {
		goto H
	}
	U = R
I:
	*(*uint8)(unsafe.Add(a, uint32(d)+45)) = uint8(U)
	goto a
E:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	S = 0
	goto G
H:
	U = T
	goto I
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ab, b, q, ac, ad, ae, v, af, g, w, x, f, ag, y, z, i int32
	var ah, ai, aj, ak, al, j, A, am, B, c, an, k, ao, ap, C, aq int32
	var D, E, ar, F, l, G, H, e, r, as, at, au, I, av, aw, ax int32
	var ay, az, aA, aB, h, n, o, aC, aD, aE, aF, J, K, aG, s, aH int32
	var aI, aJ, p, t, aK, aL, aM, L, aN, aO, aP, aQ, N, O, u, aR int32
	var aS, aT, aU, aV, P, aW, aX, Q, R, d, S, T, U, V int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, W, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, X, Y, Z, aa int64
	ab = m.G0
	b = ab - 272
	m.G0 = b
	q = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = aY
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if ac != 2 {
		goto f
	}
	v = q + 506748
g:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = w
	x = m.Env.PyDict_GetItemRef(m, g, af, b+224)
	a = m.M
	if x < w {
		goto h
	}
	if x == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	Fn1428(m, b+224, b+184, l2, l3)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ag == 0 {
		goto j
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = b + 272
	return
f:
	ad = m.G1
	ae = Fn272(m, ad+506744, b+224)
	a = m.M
	v = ae
	goto g
b:
	Fn1429(m, b, e+8)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb
	r = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bc
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if as != 2 {
		goto k
	}
	I = r + 506796
l:
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn1125(m, b+224, g, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aw == 0 {
		goto m
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bf
	ax = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
c:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + -1
	if V != 1 {
		goto a
	}
	Fn1374(m, b+12)
	a = m.M
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, i)
	a = m.M
	goto d
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		e = l
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		e = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = l
	goto b
i:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[19]))))
	if ap == 3 {
		goto o
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = C + 500064
	Fn1058(m, C+500068, b+224)
	a = m.M
o:
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[20])))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E <= -1 {
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	e = F
	goto b
h:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto p
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if aj == 2 {
		goto q
	}
	Fn187(m, b+271)
	a = m.M
q:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	if ai == al {
		goto n
	}
	j = b + 152
	A = 0
	am = m.G0
	B = 48
	c = am - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(an)
	Fn3039(m, c+36, c+47)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = a6
	m.G0 = c + B
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	k = b + 152
	a7 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	goto a
p:
	Fn189(m, b+152)
	a = m.M
	goto r
k:
	at = m.G1
	au = Fn272(m, at+506792, b+184)
	a = m.M
	I = au
	goto l
m:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	W = base.I64_extend_i32_u(az+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W | base.I64_extend_i32_u(b+16)
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W | base.I64_extend_i32_u(h+515164)
	Fn214(m, b+184, h+30594, b+224)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bg
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if aD != 2 {
		goto s
	}
	J = h + 502540
t:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn973(m, b+224, g, K)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if aG != 1 {
		goto u
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bk
v:
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if n == 0 {
		goto c
	}
	m.Env.Free(m, o)
	a = m.M
	goto c
s:
	aE = m.G1
	aF = Fn272(m, aE+502536, b+224)
	a = m.M
	J = aF
	goto t
u:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if l2 == 0 {
		p = s
		goto e
	}
	if s&255 != 2 {
		p = s
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+184, aH, K)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if aI != 0 {
		goto v
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	p = aJ
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	t = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bl
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 271
	if aK != 2 {
		goto w
	}
	L = t + 506764
x:
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn1125(m, b+224, g, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if aO != 1 {
		goto y
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + -1
	if O != N {
		goto z
	}
	Fn1374(m, b+64)
	a = m.M
z:
	if n == 0 {
		goto a
	}
	m.Env.Free(m, o)
	a = m.M
	goto a
w:
	aL = m.G1
	aM = Fn272(m, aL+506760, b+184)
	a = m.M
	L = aM
	goto x
y:
	u = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bp = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bp
	aT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = b + 271
	if aT != 2 {
		goto A
	}
	P = u + 506780
B:
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn973(m, b+104, g, aW)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if aX != 1 {
		goto C
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if n == 0 {
		goto D
	}
	m.Env.Free(m, o)
	a = m.M
D:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + -1
	if Q != 1 {
		goto a
	}
	Fn1374(m, b+64)
	a = m.M
	goto a
A:
	aU = m.G1
	aV = Fn272(m, aU+506776, b+224)
	a = m.M
	P = aV
	goto B
C:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	d = m.Env.Malloc(m, int32(112))
	a = m.M
	if d == 0 {
		goto E
	}
	if p&255 == 2 {
		goto F
	}
	S = p
G:
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 48
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	if R&255 == 2 {
		goto H
	}
	U = R
I:
	*(*uint8)(unsafe.Add(a, uint32(d)+45)) = uint8(U)
	goto a
E:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	S = 0
	goto G
H:
	U = T
	goto I
}
func Fn1693(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, b, aF, bv, bw, bx, aQ, ao, by, bz, x, c, f, aG, bA, bB int32
	var bC, aR, bD, bE, bF, d, bG, bH, bI, ap, y, g, aS, aT, aq, aU int32
	var aV, aW, aH, aX, ar, aY, aZ, bJ, bK, bL, a0, aI, bM, bN, bO, a1 int32
	var bP, a2, a3, aJ, bQ, bR, bS, a4, bT, bU, as, bV, bW, bX, bY, bZ int32
	var at, a5, b0, a6, e, b1, b2, a7, a8, au, aK, a9, ba, bb, bc, aL int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aM int64
	var bd, be, ci, cj, ck, cl, av, aw, aj, ak, z, A, B, C, D, E int64
	var F, al, am, q, cm, cn, co, i, G, H, I, J, K, L, N, cp int64
	var cq, j, r, cr, bf, cs, k, O, P, Q, R, S, T, U, bg, ct int64
	var l, s, bh, bi, cu, n, V, W, X, Y, Z, aa, ab, cv, o, t int64
	var bj, w, an, ax, ay, az, aA, aB, aC, aD, u, p, ac, ad, ae, af int64
	var ag, ah, ai, h, v, bk, aN, bl, bm, aE, bn, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aO, bo, bp, bq, aP, br int64
	var bs, bt int64
	bu = m.G0
	b = bu - 208
	m.G0 = b
	aF = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b3
	bv = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bv != 2 {
		goto i
	}
	aQ = aF + 501052
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn1091(m, b+160, ao, by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bz != 1 {
		goto k
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
a:
	m.G0 = b + 208
	return
i:
	bw = m.G1
	bx = Fn272(m, bw+501048, b+40)
	a = m.M
	aQ = bx
	goto j
l:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn193(m, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if x == -1 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -2
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aG = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = b8
	bA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 207
	if bA != 2 {
		goto n
	}
	aR = aG + 501100
o:
	bD = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn962(m, b+160, ao, bD)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE == 0 {
		goto p
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
b:
	if x == 0 {
		goto a
	}
e:
	m.Env.Free(m, f)
	a = m.M
	goto a
n:
	bB = m.G1
	bC = Fn272(m, bB+501096, b+40)
	a = m.M
	aR = bC
	goto o
p:
	bF = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	if bG == 2 {
		goto q
	}
	Fn1315(m)
	a = m.M
q:
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[40])))
	if bI == 0 {
		goto f
	}
	ap = b + 128
	y = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cg
	g = b + 160
	ch = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aM = (ch + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto r
	}
	if 1 < uint32(c) {
		goto s
	}
	bd = 0
	if c != 1 {
		av = bd
		aw = bd
		goto d
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	av = be
	aw = be
d:
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	ak = aj ^ av
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	al = *(*int64)(unsafe.Add(a, uint32(g)+8))
	am = al ^ aw
	q = (ak<<(uint(z)%64) | ak&A<<(uint(B)%64) | (ak&C<<(uint(D)%64) | ak&E<<(uint(F)%64)) | (int64(uint64(aj)>>(uint(F)%64))&E | int64(uint64(aj)>>(uint(D)%64))&C | (int64(uint64(aj)>>(uint(B)%64))&A | int64(uint64(aj)>>(uint(z)%64))))) * (am ^ -1)
	cm = *(*int64)(unsafe.Add(a, uint32(g)+24))
	w = base.I64_rotl(q<<(uint(z)%64)|q&A<<(uint(B)%64)|(q&C<<(uint(D)%64)|q&E<<(uint(F)%64))|(int64(uint64(q)>>(uint(F)%64))&E|int64(uint64(q)>>(uint(D)%64))&C|(int64(uint64(q)>>(uint(B)%64))&A|int64(uint64(q)>>(uint(z)%64))))^(cm+aM)^(am<<(uint(z)%64)|am&A<<(uint(B)%64)|(am&C<<(uint(D)%64)|am&E<<(uint(F)%64))|(int64(uint64(al)>>(uint(F)%64))&E|int64(uint64(al)>>(uint(D)%64))&C|(int64(uint64(al)>>(uint(B)%64))&A|int64(uint64(al)>>(uint(z)%64)))))*ak, int64(23))
g:
	an = w ^ 255
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	u = (an<<(uint(ax)%64) | an&ay<<(uint(az)%64) | (an&aA<<(uint(aB)%64) | an&aC<<(uint(aD)%64)) | (int64(uint64(w)>>(uint(aD)%64))&aC | int64(uint64(w)>>(uint(aB)%64))&aA | (int64(uint64(w)>>(uint(az)%64))&ay | int64(uint64(w)>>(uint(ax)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = u<<(uint(ax)%64) | u&ay<<(uint(az)%64) | (u&aA<<(uint(aB)%64) | u&aC<<(uint(aD)%64)) | (int64(uint64(u)>>(uint(aD)%64))&aC | int64(uint64(u)>>(uint(aB)%64))&aA | (int64(uint64(u)>>(uint(az)%64))&ay | int64(uint64(u)>>(uint(ax)%64)))) ^ an*3278503208170049880
	aH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+176))
	v = (h<<(uint(ac)%64) | h&ad<<(uint(ae)%64) | (h&af<<(uint(ag)%64) | h&ah<<(uint(ai)%64)) | (int64(uint64(h)>>(uint(ai)%64))&ah | int64(uint64(h)>>(uint(ag)%64))&af | (int64(uint64(h)>>(uint(ae)%64))&ad | int64(uint64(h)>>(uint(ac)%64))))) * (p ^ -1)
	bk = base.I64_rotl((p<<(uint(ac)%64)|p&ad<<(uint(ae)%64)|(p&af<<(uint(ag)%64)|p&ah<<(uint(ai)%64))|(int64(uint64(p)>>(uint(ai)%64))&ah|int64(uint64(p)>>(uint(ag)%64))&af|(int64(uint64(p)>>(uint(ae)%64))&ad|int64(uint64(p)>>(uint(ac)%64)))))*h^(v<<(uint(ac)%64)|v&ad<<(uint(ae)%64)|(v&af<<(uint(ag)%64)|v&ah<<(uint(ai)%64))|(int64(uint64(v)>>(uint(ai)%64))&ah|int64(uint64(v)>>(uint(ag)%64))&af|(int64(uint64(v)>>(uint(ae)%64))&ad|int64(uint64(v)>>(uint(ac)%64))))), h)
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46])))
	ar = aH & base.I32_wrap_i64(bk)
	aY = 0
t:
	aN = *(*int64)(unsafe.Add(a, uint32(aX+ar)))
	bl = aN ^ int64(uint64(bk)>>25)&127*72340172838076673
	bm = (bl ^ -1) & (bl + -72340172838076673) & -9187201950435737472
	if bm == 0 {
		goto u
	}
	aE = bm
v:
	aZ = aX + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aE)))>>3)+ar)&aH)*56
	bJ = *(*int32)(unsafe.Add(a, uint32(aZ+-48)))
	if c != bJ {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aZ+-52)))
	bL = m.Env.Memcmp(m, f, bK, c)
	a = m.M
	if bL == 0 {
		goto x
	}
w:
	bn = (aE + -1) & aE
	if bn != 0 {
		aE = bn
		goto v
	}
u:
	if aN&(aN<<1)&-9187201950435737472 != 0 {
		goto f
	}
	a0 = aY + 8
	ar = (ar + a0) & aH
	aY = a0
	goto t
y:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aP
	br = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bs
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto b
c:
	if x != 0 {
		goto e
	}
	goto a
z:
	Fn1313(m, b+160, f, c, d)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bc == -1 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	aO = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	bo = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bq
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	goto c
A:
	au = m.Env.Malloc(m, int32(8))
	a = m.M
	if au == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 88
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(au))) = a9 + 43642
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a9 + 493600
	if d == aK {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	if x != 0 {
		goto e
	}
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	cH = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	if d == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
B:
	Fn189(m, b+128)
	a = m.M
	goto h
C:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b2
	cG = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
x:
	aJ = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cB
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if bQ != 2 {
		goto D
	}
	a4 = aJ + 501068
E:
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	bU = m.Env.PyDict_Contains(m, ao, bT)
	a = m.M
	switch bU {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	as = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if as == 0 {
		goto B
	}
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[2])))
	if bX == 2 {
		goto F
	}
	Fn187(m, b+207)
	a = m.M
F:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[3])))
	if bW == bZ {
		goto m
	}
	at = b + 128
	a5 = 0
	b0 = m.G0
	a6 = 48
	e = b0 - a6
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a5)
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(b1)
	Fn3039(m, e+36, e+47)
	a = m.M
	cC = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(at))) = cF
	m.G0 = e + a6
	goto h
f:
	aI = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cw
	bM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if bM != 2 {
		goto G
	}
	a1 = aI + 501084
H:
	Fn1093(m, b+80, ao, a1)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		goto C
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	if x == 0 {
		goto I
	}
	m.Env.Free(m, f)
	a = m.M
I:
	if d == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
r:
	if 16 < uint32(c) {
		goto J
	}
	cn = *(*int64)(unsafe.Add(a, uint32(g)))
	co = *(*int64)(unsafe.Add(a, uint32(f)))
	i = cn ^ co
	G = 56
	H = 65280
	I = 40
	J = 16711680
	K = 24
	L = 4278190080
	N = 8
	cp = *(*int64)(unsafe.Add(a, uint32(g)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(f+c+-8)))
	j = cp ^ cq
	r = (i<<(uint(G)%64) | i&H<<(uint(I)%64) | (i&J<<(uint(K)%64) | i&L<<(uint(N)%64)) | (int64(uint64(i)>>(uint(N)%64))&L | int64(uint64(i)>>(uint(K)%64))&J | (int64(uint64(i)>>(uint(I)%64))&H | int64(uint64(i)>>(uint(G)%64))))) * (j ^ -1)
	cr = *(*int64)(unsafe.Add(a, uint32(g)+24))
	w = base.I64_rotl(r<<(uint(G)%64)|r&H<<(uint(I)%64)|(r&J<<(uint(K)%64)|r&L<<(uint(N)%64))|(int64(uint64(r)>>(uint(N)%64))&L|int64(uint64(r)>>(uint(K)%64))&J|(int64(uint64(r)>>(uint(I)%64))&H|int64(uint64(r)>>(uint(G)%64))))^(cr+aM)^(j<<(uint(G)%64)|j&H<<(uint(I)%64)|(j&J<<(uint(K)%64)|j&L<<(uint(N)%64))|(int64(uint64(j)>>(uint(N)%64))&L|int64(uint64(j)>>(uint(K)%64))&J|(int64(uint64(j)>>(uint(I)%64))&H|int64(uint64(j)>>(uint(G)%64)))))*i, int64(23))
	goto g
s:
	aS = f + c
	if !(3 < uint32(c)) {
		ci = int64(*(*uint8)(unsafe.Add(a, uint32(aS+-1))))
		cj = int64(*(*uint16)(unsafe.Add(a, uint32(f))))
		av = cj
		aw = ci
		goto d
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(aS+-4))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	av = cl
	aw = ck
	goto d
J:
	bf = *(*int64)(unsafe.Add(a, uint32(g)))
	aT = f + c + -16
	cs = *(*int64)(unsafe.Add(a, uint32(aT)))
	k = bf ^ cs
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	bg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	l = bg ^ ct
	s = (k<<(uint(O)%64) | k&P<<(uint(Q)%64) | (k&R<<(uint(S)%64) | k&T<<(uint(U)%64)) | (int64(uint64(k)>>(uint(U)%64))&T | int64(uint64(k)>>(uint(S)%64))&R | (int64(uint64(k)>>(uint(Q)%64))&P | int64(uint64(k)>>(uint(O)%64))))) * (l ^ -1)
	bh = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aq = f
	aU = c
	bi = base.I64_rotl(s<<(uint(O)%64)|s&P<<(uint(Q)%64)|(s&R<<(uint(S)%64)|s&T<<(uint(U)%64))|(int64(uint64(s)>>(uint(U)%64))&T|int64(uint64(s)>>(uint(S)%64))&R|(int64(uint64(s)>>(uint(Q)%64))&P|int64(uint64(s)>>(uint(O)%64))))^(bh+aM)^(l<<(uint(O)%64)|l&P<<(uint(Q)%64)|(l&R<<(uint(S)%64)|l&T<<(uint(U)%64))|(int64(uint64(l)>>(uint(U)%64))&T|int64(uint64(l)>>(uint(S)%64))&R|(int64(uint64(l)>>(uint(Q)%64))&P|int64(uint64(l)>>(uint(O)%64)))))*k, int64(23))
K:
	cu = *(*int64)(unsafe.Add(a, uint32(aq)))
	n = bf ^ cu
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	cv = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	o = bg ^ cv
	t = (n<<(uint(V)%64) | n&W<<(uint(X)%64) | (n&Y<<(uint(Z)%64) | n&aa<<(uint(ab)%64)) | (int64(uint64(n)>>(uint(ab)%64))&aa | int64(uint64(n)>>(uint(Z)%64))&Y | (int64(uint64(n)>>(uint(X)%64))&W | int64(uint64(n)>>(uint(V)%64))))) * (o ^ -1)
	bj = base.I64_rotl(t<<(uint(V)%64)|t&W<<(uint(X)%64)|(t&Y<<(uint(Z)%64)|t&aa<<(uint(ab)%64))|(int64(uint64(t)>>(uint(ab)%64))&aa|int64(uint64(t)>>(uint(Z)%64))&Y|(int64(uint64(t)>>(uint(X)%64))&W|int64(uint64(t)>>(uint(V)%64))))^(bi+bh)^(o<<(uint(V)%64)|o&W<<(uint(X)%64)|(o&Y<<(uint(Z)%64)|o&aa<<(uint(ab)%64))|(int64(uint64(o)>>(uint(ab)%64))&aa|int64(uint64(o)>>(uint(Z)%64))&Y|(int64(uint64(o)>>(uint(X)%64))&W|int64(uint64(o)>>(uint(V)%64)))))*n, int64(23))
	aV = 16
	aW = aU + -16
	if uint32(aV) < uint32(aW) {
		aq = aq + aV
		aU = aW
		bi = bj
		goto K
	}
	w = bj
	goto g
G:
	bN = m.G1
	bO = Fn272(m, bN+501080, b+160)
	a = m.M
	a1 = bO
	goto H
D:
	bR = m.G1
	bS = Fn272(m, bR+501064, b+160)
	a = m.M
	a4 = bS
	goto E
}
func Fn1750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var du, b, bd, bs, d, R, b9, ca, bP, cb, cc, U, i, dv, dw, be int32
	var cd, bQ, bR, ce, cf, cg, ch, bS, bT, ci, cj, ck, e, z, cl, cm int32
	var bt, cn, co, cp, cq, bU, cr, bV, bW, cs, ct, dx, bu, cu, bX, cv int32
	var cw, cx, dy, cy, cz, bY, cA, c, cB, bZ, b0, cC, b1, cD, cE, cF int32
	var cG, cH, j, b2, dz, cI, A, cJ, f, B, cK, cL, bv, cM, cN, cO int32
	var b3, bf, cP, b4, b5, cQ, cR, dA, bg, cS, dB, cT, C, cU, dC, dD int32
	var dE, dF, dG, dH, dI, cV, cW, cX, bh, cY, dJ, D, dK int32
	var dL, dM, dN, dO, cZ, b6, dP, c0, c1, bw, b7, c2, c3, dQ, dR, dS int64
	var dT, bx, by, bi, bj, V, W, X, Y, Z, aa, ab, bk, bl, E, dU int64
	var dV, dW, k, ac, ad, ae, af, ag, ah, ai, dX, dY, l, F, dZ, c4 int64
	var d0, n, aj, ak, al, am, an, ao, ap, c5, d1, o, G, c6, c7, d2 int64
	var p, aq, ar, as, at, au, av, aw, d3, q, H, c8, S, bm, bz, bA int64
	var bB, bC, bD, bE, bF, I, r, ax, ay, az, aA, aB, aC, aD, g, J int64
	var d4, c9, d5, da, db, d6, d7, dc, dd, de, df, dg, dh, di, d8, d9 int64
	var ea, eb, dj, b8, dk, dl, ec, ed, ee, ef, bG, bH, bn, bo, aE, aF int64
	var aG, aH, aI, aJ, aK, bp, bq, K, eg, eh, ei, s, aL, aM, aN, aO int64
	var aP, aQ, aR, ej, ek, t, L, el, dm, em, u, aS, aT, aU, aV, aW int64
	var aX, aY, dn, en, v, N, do, dp, eo, w, aZ, a0, a1, a2, a3, a4 int64
	var a5, ep, x, O, dq, T, br, bI, bJ, bK, bL, bM, bN, bO, P, y int64
	var a6, a7, a8, a9, ba, bb, bc, h, Q, eq, dr, er, ds, dt, es, et int64
	du = m.G0
	b = du - 32
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = bd + 1
	if bs == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	b9 = int32(uint32(R) >> 3)
	ca = b9 * 7
	if uint32(d) < 8 {
		goto i
	}
	bP = ca
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cb = bP + 1
	if uint32(cb) < uint32(bs) {
		goto l
	}
	cc = cb
m:
	Fn293(m, b, 12, cc)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bh = U
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = dw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv - bd
	bY = -1
	if d == 0 {
		bh = bY
		goto a
	}
	cA = (d*12 + 19) & -8
	if d+cA == -9 {
		bh = bY
		goto a
	}
	m.Env.Free(m, cz-cA)
	a = m.M
	bh = bY
a:
	m.G0 = b + 32
	return bh
h:
	cY = m.G1
	dJ = m.G0
	D = dJ - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cY + 86859
	dK = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(dK)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cY + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cX = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - bd
	bh = -1
	goto a
i:
	bP = d
	goto j
l:
	cc = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	dL = *(*int64)(unsafe.Add(a, uint32(be)))
	dM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dO = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cd = bd
	bQ = 0
	bR = be
	b6 = (dL ^ -1) & -9187201950435737472
r:
	if b6 != 0 {
		bT = bQ
		ci = bR
		bw = b6
		goto s
	}
	ce = bQ
	cf = bR
t:
	cg = 8
	ch = ce + cg
	bS = cf + cg
	dP = *(*int64)(unsafe.Add(a, uint32(bS)))
	c0 = -9187201950435737472
	c1 = dP & c0
	if c1 == c0 {
		ce = ch
		cf = bS
		goto t
	}
	bT = ch
	ci = bS
	bw = c1 ^ -9187201950435737472
s:
	cj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	ck = be + (0-cj)*12
	e = *(*int32)(unsafe.Add(a, uint32(ck+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(ck+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	b7 = (cZ + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto u
	}
	if 1 < uint32(e) {
		goto v
	}
	c2 = 0
	if e != 1 {
		bx = c2
		by = c2
		goto b
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bx = c3
	by = c3
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = bi ^ bx
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = bk ^ by
	E = (bj<<(uint(V)%64) | bj&W<<(uint(X)%64) | (bj&Y<<(uint(Z)%64) | bj&aa<<(uint(ab)%64)) | (int64(uint64(bi)>>(uint(ab)%64))&aa | int64(uint64(bi)>>(uint(Z)%64))&Y | (int64(uint64(bi)>>(uint(X)%64))&W | int64(uint64(bi)>>(uint(V)%64))))) * (bl ^ -1)
	dU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(E<<(uint(V)%64)|E&W<<(uint(X)%64)|(E&Y<<(uint(Z)%64)|E&aa<<(uint(ab)%64))|(int64(uint64(E)>>(uint(ab)%64))&aa|int64(uint64(E)>>(uint(Z)%64))&Y|(int64(uint64(E)>>(uint(X)%64))&W|int64(uint64(E)>>(uint(V)%64))))^(dU+b7)^(bl<<(uint(V)%64)|bl&W<<(uint(X)%64)|(bl&Y<<(uint(Z)%64)|bl&aa<<(uint(ab)%64))|(int64(uint64(bk)>>(uint(ab)%64))&aa|int64(uint64(bk)>>(uint(Z)%64))&Y|(int64(uint64(bk)>>(uint(X)%64))&W|int64(uint64(bk)>>(uint(V)%64)))))*bj, int64(23))
d:
	bm = S ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	I = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(S)>>(uint(bF)%64))&bE | int64(uint64(S)>>(uint(bD)%64))&bC | (int64(uint64(S)>>(uint(bB)%64))&bA | int64(uint64(S)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bz)%64) | I&bA<<(uint(bB)%64) | (I&bC<<(uint(bD)%64) | I&bE<<(uint(bF)%64)) | (int64(uint64(I)>>(uint(bF)%64))&bE | int64(uint64(I)>>(uint(bD)%64))&bC | (int64(uint64(I)>>(uint(bB)%64))&bA | int64(uint64(I)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (g<<(uint(ax)%64) | g&ay<<(uint(az)%64) | (g&aA<<(uint(aB)%64) | g&aC<<(uint(aD)%64)) | (int64(uint64(g)>>(uint(aD)%64))&aC | int64(uint64(g)>>(uint(aB)%64))&aA | (int64(uint64(g)>>(uint(az)%64))&ay | int64(uint64(g)>>(uint(ax)%64))))) * (r ^ -1)
	cq = base.I32_wrap_i64(base.I64_rotl((r<<(uint(ax)%64)|r&ay<<(uint(az)%64)|(r&aA<<(uint(aB)%64)|r&aC<<(uint(aD)%64))|(int64(uint64(r)>>(uint(aD)%64))&aC|int64(uint64(r)>>(uint(aB)%64))&aA|(int64(uint64(r)>>(uint(az)%64))&ay|int64(uint64(r)>>(uint(ax)%64)))))*g^(J<<(uint(ax)%64)|J&ay<<(uint(az)%64)|(J&aA<<(uint(aB)%64)|J&aC<<(uint(aD)%64))|(int64(uint64(J)>>(uint(aD)%64))&aC|int64(uint64(J)>>(uint(aB)%64))&aA|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))))), g))
	bU = U & cq
	d4 = *(*int64)(unsafe.Add(a, uint32(i+bU)))
	c9 = d4 & -9187201950435737472
	if c9 != 0 {
		db = c9
		cs = bU
		goto w
	}
	cr = bU
	bV = 8
x:
	bW = (cr + bV) & U
	d5 = *(*int64)(unsafe.Add(a, uint32(i+bW)))
	da = d5 & -9187201950435737472
	if da == 0 {
		cr = bW
		bV = bV + 8
		goto x
	}
	db = da
	cs = bW
w:
	ct = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(db)))>>3) + cs) & U
	dx = int32(*(*int8)(unsafe.Add(a, uint32(i+ct))))
	if dx < 0 {
		bu = ct
		goto y
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(i)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(d6&-9187201950435737472))) >> 3)
y:
	cu = int32(uint32(cq) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bu))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(i+(bu+-8)&U+8))) = uint8(cu)
	bX = -1
	cv = 12
	cw = i + (bu^bX)*cv
	cx = be + (cj^bX)*cv
	dy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = dy
	d7 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = d7
	cy = cd + bX
	if cy != 0 {
		cd = cy
		bQ = bT
		bR = ci
		b6 = (bw + -1) & bw
		goto r
	}
	cz = be
	goto o
u:
	if 16 < uint32(e) {
		goto z
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)))
	dW = *(*int64)(unsafe.Add(a, uint32(z)))
	k = dV ^ dW
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	dX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dY = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = dX ^ dY
	F = (k<<(uint(ac)%64) | k&ad<<(uint(ae)%64) | (k&af<<(uint(ag)%64) | k&ah<<(uint(ai)%64)) | (int64(uint64(k)>>(uint(ai)%64))&ah | int64(uint64(k)>>(uint(ag)%64))&af | (int64(uint64(k)>>(uint(ae)%64))&ad | int64(uint64(k)>>(uint(ac)%64))))) * (l ^ -1)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(F<<(uint(ac)%64)|F&ad<<(uint(ae)%64)|(F&af<<(uint(ag)%64)|F&ah<<(uint(ai)%64))|(int64(uint64(F)>>(uint(ai)%64))&ah|int64(uint64(F)>>(uint(ag)%64))&af|(int64(uint64(F)>>(uint(ae)%64))&ad|int64(uint64(F)>>(uint(ac)%64))))^(dZ+b7)^(l<<(uint(ac)%64)|l&ad<<(uint(ae)%64)|(l&af<<(uint(ag)%64)|l&ah<<(uint(ai)%64))|(int64(uint64(l)>>(uint(ai)%64))&ah|int64(uint64(l)>>(uint(ag)%64))&af|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64)))))*k, int64(23))
	goto d
v:
	cl = z + e
	if !(3 < uint32(e)) {
		dQ = int64(*(*uint8)(unsafe.Add(a, uint32(cl+-1))))
		dR = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bx = dR
		by = dQ
		goto b
	}
	dS = int64(*(*uint32)(unsafe.Add(a, uint32(cl+-4))))
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bx = dT
	by = dS
	goto b
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	cm = z + e + -16
	d0 = *(*int64)(unsafe.Add(a, uint32(cm)))
	n = c4 ^ d0
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d1 = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	o = c5 ^ d1
	G = (n<<(uint(aj)%64) | n&ak<<(uint(al)%64) | (n&am<<(uint(an)%64) | n&ao<<(uint(ap)%64)) | (int64(uint64(n)>>(uint(ap)%64))&ao | int64(uint64(n)>>(uint(an)%64))&am | (int64(uint64(n)>>(uint(al)%64))&ak | int64(uint64(n)>>(uint(aj)%64))))) * (o ^ -1)
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = z
	cn = e
	c7 = base.I64_rotl(G<<(uint(aj)%64)|G&ak<<(uint(al)%64)|(G&am<<(uint(an)%64)|G&ao<<(uint(ap)%64))|(int64(uint64(G)>>(uint(ap)%64))&ao|int64(uint64(G)>>(uint(an)%64))&am|(int64(uint64(G)>>(uint(al)%64))&ak|int64(uint64(G)>>(uint(aj)%64))))^(c6+b7)^(o<<(uint(aj)%64)|o&ak<<(uint(al)%64)|(o&am<<(uint(an)%64)|o&ao<<(uint(ap)%64))|(int64(uint64(o)>>(uint(ap)%64))&ao|int64(uint64(o)>>(uint(an)%64))&am|(int64(uint64(o)>>(uint(al)%64))&ak|int64(uint64(o)>>(uint(aj)%64)))))*n, int64(23))
A:
	d2 = *(*int64)(unsafe.Add(a, uint32(bt)))
	p = c4 ^ d2
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	d3 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	q = c5 ^ d3
	H = (p<<(uint(aq)%64) | p&ar<<(uint(as)%64) | (p&at<<(uint(au)%64) | p&av<<(uint(aw)%64)) | (int64(uint64(p)>>(uint(aw)%64))&av | int64(uint64(p)>>(uint(au)%64))&at | (int64(uint64(p)>>(uint(as)%64))&ar | int64(uint64(p)>>(uint(aq)%64))))) * (q ^ -1)
	c8 = base.I64_rotl(H<<(uint(aq)%64)|H&ar<<(uint(as)%64)|(H&at<<(uint(au)%64)|H&av<<(uint(aw)%64))|(int64(uint64(H)>>(uint(aw)%64))&av|int64(uint64(H)>>(uint(au)%64))&at|(int64(uint64(H)>>(uint(as)%64))&ar|int64(uint64(H)>>(uint(aq)%64))))^(c7+c6)^(q<<(uint(aq)%64)|q&ar<<(uint(as)%64)|(q&at<<(uint(au)%64)|q&av<<(uint(aw)%64))|(int64(uint64(q)>>(uint(aw)%64))&av|int64(uint64(q)>>(uint(au)%64))&at|(int64(uint64(q)>>(uint(as)%64))&ar|int64(uint64(q)>>(uint(aq)%64)))))*p, int64(23))
	co = 16
	cp = cn + -16
	if uint32(co) < uint32(cp) {
		bt = bt + co
		cn = cp
		c7 = c8
		goto A
	}
	S = c8
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = 0
	bZ = b9 + base.B2i32(R&7 != cB)
	if bZ == 1 {
		cG = cB
		goto B
	}
	b0 = 0
	cC = bZ & 1073741822
C:
	b1 = c + b0
	dc = *(*int64)(unsafe.Add(a, uint32(b1)))
	dd = -1
	de = 7
	df = 72340172838076673
	dg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b1))) = int64(uint64(dc^dd)>>(uint(de)%64))&df + (dc | dg)
	cD = b1 + 8
	dh = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = int64(uint64(dh^dd)>>(uint(de)%64))&df + (dh | dg)
	cE = b0 + 16
	cF = cC + -2
	if cF != 0 {
		b0 = cE
		cC = cF
		goto C
	}
	if bZ&1 == 0 {
		goto D
	}
	cG = cE
B:
	cH = c + cG
	di = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(di^-1)>>7)&72340172838076673 + (di | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = d8
e:
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)))
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
F:
	b2 = c + j
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dz != 128 {
		goto f
	}
	cI = 12
	A = c + (j^-1)*cI
	cJ = c + (0-j)*cI
G:
	f = *(*int32)(unsafe.Add(a, uint32(cJ+-4)))
	B = *(*int32)(unsafe.Add(a, uint32(cJ+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	b8 = (dj + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto H
	}
	if 1 < uint32(f) {
		goto I
	}
	dk = 0
	if f != 1 {
		bG = dk
		bH = dk
		goto c
	}
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bG = dl
	bH = dl
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = bn ^ bG
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = bp ^ bH
	K = (bo<<(uint(aE)%64) | bo&aF<<(uint(aG)%64) | (bo&aH<<(uint(aI)%64) | bo&aJ<<(uint(aK)%64)) | (int64(uint64(bn)>>(uint(aK)%64))&aJ | int64(uint64(bn)>>(uint(aI)%64))&aH | (int64(uint64(bn)>>(uint(aG)%64))&aF | int64(uint64(bn)>>(uint(aE)%64))))) * (bq ^ -1)
	eg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(K<<(uint(aE)%64)|K&aF<<(uint(aG)%64)|(K&aH<<(uint(aI)%64)|K&aJ<<(uint(aK)%64))|(int64(uint64(K)>>(uint(aK)%64))&aJ|int64(uint64(K)>>(uint(aI)%64))&aH|(int64(uint64(K)>>(uint(aG)%64))&aF|int64(uint64(K)>>(uint(aE)%64))))^(eg+b8)^(bq<<(uint(aE)%64)|bq&aF<<(uint(aG)%64)|(bq&aH<<(uint(aI)%64)|bq&aJ<<(uint(aK)%64))|(int64(uint64(bp)>>(uint(aK)%64))&aJ|int64(uint64(bp)>>(uint(aI)%64))&aH|(int64(uint64(bp)>>(uint(aG)%64))&aF|int64(uint64(bp)>>(uint(aE)%64)))))*bo, int64(23))
g:
	br = T ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	P = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(T)>>(uint(bO)%64))&bN | int64(uint64(T)>>(uint(bM)%64))&bL | (int64(uint64(T)>>(uint(bK)%64))&bJ | int64(uint64(T)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bI)%64) | P&bJ<<(uint(bK)%64) | (P&bL<<(uint(bM)%64) | P&bN<<(uint(bO)%64)) | (int64(uint64(P)>>(uint(bO)%64))&bN | int64(uint64(P)>>(uint(bM)%64))&bL | (int64(uint64(P)>>(uint(bK)%64))&bJ | int64(uint64(P)>>(uint(bI)%64)))) ^ br*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (h<<(uint(a6)%64) | h&a7<<(uint(a8)%64) | (h&a9<<(uint(ba)%64) | h&bb<<(uint(bc)%64)) | (int64(uint64(h)>>(uint(bc)%64))&bb | int64(uint64(h)>>(uint(ba)%64))&a9 | (int64(uint64(h)>>(uint(a8)%64))&a7 | int64(uint64(h)>>(uint(a6)%64))))) * (y ^ -1)
	b3 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a6)%64)|y&a7<<(uint(a8)%64)|(y&a9<<(uint(ba)%64)|y&bb<<(uint(bc)%64))|(int64(uint64(y)>>(uint(bc)%64))&bb|int64(uint64(y)>>(uint(ba)%64))&a9|(int64(uint64(y)>>(uint(a8)%64))&a7|int64(uint64(y)>>(uint(a6)%64)))))*h^(Q<<(uint(a6)%64)|Q&a7<<(uint(a8)%64)|(Q&a9<<(uint(ba)%64)|Q&bb<<(uint(bc)%64))|(int64(uint64(Q)>>(uint(bc)%64))&bb|int64(uint64(Q)>>(uint(ba)%64))&a9|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))))), h))
	bf = d & b3
	eq = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	dr = eq & -9187201950435737472
	if dr != 0 {
		cQ = bf
		dt = dr
		goto J
	}
	cP = bf
	b4 = 8
K:
	b5 = (cP + b4) & d
	er = *(*int64)(unsafe.Add(a, uint32(c+b5)))
	ds = er & -9187201950435737472
	if ds == 0 {
		cP = b5
		b4 = b4 + 8
		goto K
	}
	cQ = b5
	dt = ds
J:
	cR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3) + cQ) & d
	dA = int32(*(*int8)(unsafe.Add(a, uint32(c+cR))))
	if dA < 0 {
		bg = cR
		goto L
	}
	es = *(*int64)(unsafe.Add(a, uint32(c)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(es&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(j-bf))&d) < 8 {
		goto M
	}
	cS = c + bg
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c+(bg+-8)&d+8))) = uint8(cT)
	C = c + (bg^-1)*12
	if dB != 255 {
		goto N
	}
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cU)
	dC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dC
	et = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(C))) = et
f:
	if j != d {
		j = j + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cW = ca
P:
	cX = cW
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, R)
	goto e
M:
	cV = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cV)
	goto f
H:
	if 16 < uint32(f) {
		goto Q
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)))
	ei = *(*int64)(unsafe.Add(a, uint32(B)))
	s = eh ^ ei
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	ej = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ek = *(*int64)(unsafe.Add(a, uint32(B+f+-8)))
	t = ej ^ ek
	L = (s<<(uint(aL)%64) | s&aM<<(uint(aN)%64) | (s&aO<<(uint(aP)%64) | s&aQ<<(uint(aR)%64)) | (int64(uint64(s)>>(uint(aR)%64))&aQ | int64(uint64(s)>>(uint(aP)%64))&aO | (int64(uint64(s)>>(uint(aN)%64))&aM | int64(uint64(s)>>(uint(aL)%64))))) * (t ^ -1)
	el = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(L<<(uint(aL)%64)|L&aM<<(uint(aN)%64)|(L&aO<<(uint(aP)%64)|L&aQ<<(uint(aR)%64))|(int64(uint64(L)>>(uint(aR)%64))&aQ|int64(uint64(L)>>(uint(aP)%64))&aO|(int64(uint64(L)>>(uint(aN)%64))&aM|int64(uint64(L)>>(uint(aL)%64))))^(el+b8)^(t<<(uint(aL)%64)|t&aM<<(uint(aN)%64)|(t&aO<<(uint(aP)%64)|t&aQ<<(uint(aR)%64))|(int64(uint64(t)>>(uint(aR)%64))&aQ|int64(uint64(t)>>(uint(aP)%64))&aO|(int64(uint64(t)>>(uint(aN)%64))&aM|int64(uint64(t)>>(uint(aL)%64)))))*s, int64(23))
	goto g
I:
	cK = B + f
	if !(3 < uint32(f)) {
		ec = int64(*(*uint8)(unsafe.Add(a, uint32(cK+-1))))
		ed = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bG = ed
		bH = ec
		goto c
	}
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(cK+-4))))
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bG = ef
	bH = ee
	goto c
Q:
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = B + f + -16
	em = *(*int64)(unsafe.Add(a, uint32(cL)))
	u = dm ^ em
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	en = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	v = dn ^ en
	N = (u<<(uint(aS)%64) | u&aT<<(uint(aU)%64) | (u&aV<<(uint(aW)%64) | u&aX<<(uint(aY)%64)) | (int64(uint64(u)>>(uint(aY)%64))&aX | int64(uint64(u)>>(uint(aW)%64))&aV | (int64(uint64(u)>>(uint(aU)%64))&aT | int64(uint64(u)>>(uint(aS)%64))))) * (v ^ -1)
	do = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = B
	cM = f
	dp = base.I64_rotl(N<<(uint(aS)%64)|N&aT<<(uint(aU)%64)|(N&aV<<(uint(aW)%64)|N&aX<<(uint(aY)%64))|(int64(uint64(N)>>(uint(aY)%64))&aX|int64(uint64(N)>>(uint(aW)%64))&aV|(int64(uint64(N)>>(uint(aU)%64))&aT|int64(uint64(N)>>(uint(aS)%64))))^(do+b8)^(v<<(uint(aS)%64)|v&aT<<(uint(aU)%64)|(v&aV<<(uint(aW)%64)|v&aX<<(uint(aY)%64))|(int64(uint64(v)>>(uint(aY)%64))&aX|int64(uint64(v)>>(uint(aW)%64))&aV|(int64(uint64(v)>>(uint(aU)%64))&aT|int64(uint64(v)>>(uint(aS)%64)))))*u, int64(23))
R:
	eo = *(*int64)(unsafe.Add(a, uint32(bv)))
	w = dm ^ eo
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	ep = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	x = dn ^ ep
	O = (w<<(uint(aZ)%64) | w&a0<<(uint(a1)%64) | (w&a2<<(uint(a3)%64) | w&a4<<(uint(a5)%64)) | (int64(uint64(w)>>(uint(a5)%64))&a4 | int64(uint64(w)>>(uint(a3)%64))&a2 | (int64(uint64(w)>>(uint(a1)%64))&a0 | int64(uint64(w)>>(uint(aZ)%64))))) * (x ^ -1)
	dq = base.I64_rotl(O<<(uint(aZ)%64)|O&a0<<(uint(a1)%64)|(O&a2<<(uint(a3)%64)|O&a4<<(uint(a5)%64))|(int64(uint64(O)>>(uint(a5)%64))&a4|int64(uint64(O)>>(uint(a3)%64))&a2|(int64(uint64(O)>>(uint(a1)%64))&a0|int64(uint64(O)>>(uint(aZ)%64))))^(dp+do)^(x<<(uint(aZ)%64)|x&a0<<(uint(a1)%64)|(x&a2<<(uint(a3)%64)|x&a4<<(uint(a5)%64))|(int64(uint64(x)>>(uint(a5)%64))&a4|int64(uint64(x)>>(uint(a3)%64))&a2|(int64(uint64(x)>>(uint(a1)%64))&a0|int64(uint64(x)>>(uint(aZ)%64)))))*w, int64(23))
	cN = 16
	cO = cM + -16
	if uint32(cN) < uint32(cO) {
		bv = bv + cN
		cM = cO
		dp = dq
		goto R
	}
	T = dq
	goto g
N:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	dE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	*(*int32)(unsafe.Add(a, uint32(C))) = dD
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dF
	dH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dH
	goto G
O:
	cW = d
	goto P
}
func Fn1762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dv, b, bd, bs, d, R, b9, ca, bP, cb, cc, U, i, dw, dx, be int32
	var cd, bQ, bR, ce, cf, cg, ch, bS, bT, ci, cj, ck, cl, z, e, cm int32
	var cn, bt, co, cp, cq, cr, bU, cs, bV, bW, ct, cu, dy, bu, cv, bX int32
	var cw, cx, cy, dz, cz, cA, bY, cB, c, cC, bZ, b0, cD, b1, cE, cF int32
	var cG, cH, cI, j, b2, dA, cJ, A, cK, B, f, cL, cM, bv, cN, cO int32
	var cP, b3, bf, cQ, b4, b5, cR, cS, dB, bg, cT, dC, cU, C, cV, dD int32
	var dE, dF, dG, dH, dI, dJ, cW, cX, cY, bh, cZ, dK, D, dL int32
	var dM, dN, dO, dP, c0, b6, dQ, c1, c2, bw, b7, c3, c4, dR, dS, dT int64
	var dU, bx, by, bi, bj, V, W, X, Y, Z, aa, ab, bk, bl, E, dV int64
	var dW, dX, k, ac, ad, ae, af, ag, ah, ai, dY, dZ, l, F, d0, c5 int64
	var d1, n, aj, ak, al, am, an, ao, ap, c6, d2, o, G, c7, c8, d3 int64
	var p, aq, ar, as, at, au, av, aw, d4, q, H, c9, S, bm, bz, bA int64
	var bB, bC, bD, bE, bF, I, r, ax, ay, az, aA, aB, aC, aD, g, J int64
	var d5, da, d6, db, dc, d7, d8, dd, de, df, dg, dh, di, dj, d9, ea int64
	var eb, ec, dk, b8, dl, dm, ed, ee, ef, eg, bG, bH, bn, bo, aE, aF int64
	var aG, aH, aI, aJ, aK, bp, bq, K, eh, ei, ej, s, aL, aM, aN, aO int64
	var aP, aQ, aR, ek, el, t, L, em, dn, en, u, aS, aT, aU, aV, aW int64
	var aX, aY, do, eo, v, N, dp, dq, ep, w, aZ, a0, a1, a2, a3, a4 int64
	var a5, eq, x, O, dr, T, br, bI, bJ, bK, bL, bM, bN, bO, P, y int64
	var a6, a7, a8, a9, ba, bb, bc, h, Q, er, ds, es, dt, du, et, eu int64
	dv = m.G0
	b = dv - 32
	m.G0 = b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = bd + 1
	if bs == 0 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = d + 1
	b9 = int32(uint32(R) >> 3)
	ca = b9 * 7
	if uint32(d) < 8 {
		goto i
	}
	bP = ca
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cb = bP + 1
	if uint32(cb) < uint32(bs) {
		goto l
	}
	cc = cb
m:
	Fn293(m, b, 12, cc)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bh = U
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = dx
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dw - bd
	bY = -1
	if d == 0 {
		bh = bY
		goto a
	}
	cB = (d*12 + 19) & -8
	if d+cB == -9 {
		bh = bY
		goto a
	}
	m.Env.Free(m, cA-cB)
	a = m.M
	bh = bY
a:
	m.G0 = b + 32
	return bh
h:
	cZ = m.G1
	dK = m.G0
	D = dK - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cZ + 86859
	dL = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(dL)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cZ + 523016
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2772(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if R != 0 {
		goto p
	}
	cY = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY - bd
	bh = -1
	goto a
i:
	bP = d
	goto j
l:
	cc = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int64)(unsafe.Add(a, uint32(be)))
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	dO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	dP = *(*int64)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cd = bd
	bQ = 0
	bR = be
	b6 = (dM ^ -1) & -9187201950435737472
r:
	if b6 != 0 {
		bT = bQ
		ci = bR
		bw = b6
		goto s
	}
	ce = bQ
	cf = bR
t:
	cg = 8
	ch = ce + cg
	bS = cf + cg
	dQ = *(*int64)(unsafe.Add(a, uint32(bS)))
	c1 = -9187201950435737472
	c2 = dQ & c1
	if c2 == c1 {
		ce = ch
		cf = bS
		goto t
	}
	bT = ch
	ci = bS
	bw = c2 ^ -9187201950435737472
s:
	cj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	ck = 12
	cl = *(*int32)(unsafe.Add(a, uint32(be+(0-cj)*ck+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dN
	*(*int64)(unsafe.Add(a, uint32(b))) = dO
	z = *(*int32)(unsafe.Add(a, uint32(cl+ck)))
	e = *(*int32)(unsafe.Add(a, uint32(cl+16)))
	b7 = (c0 + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto u
	}
	if 1 < uint32(e) {
		goto v
	}
	c3 = 0
	if e != 1 {
		bx = c3
		by = c3
		goto b
	}
	c4 = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bx = c4
	by = c4
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = bi ^ bx
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = bk ^ by
	E = (bj<<(uint(V)%64) | bj&W<<(uint(X)%64) | (bj&Y<<(uint(Z)%64) | bj&aa<<(uint(ab)%64)) | (int64(uint64(bi)>>(uint(ab)%64))&aa | int64(uint64(bi)>>(uint(Z)%64))&Y | (int64(uint64(bi)>>(uint(X)%64))&W | int64(uint64(bi)>>(uint(V)%64))))) * (bl ^ -1)
	dV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(E<<(uint(V)%64)|E&W<<(uint(X)%64)|(E&Y<<(uint(Z)%64)|E&aa<<(uint(ab)%64))|(int64(uint64(E)>>(uint(ab)%64))&aa|int64(uint64(E)>>(uint(Z)%64))&Y|(int64(uint64(E)>>(uint(X)%64))&W|int64(uint64(E)>>(uint(V)%64))))^(dV+b7)^(bl<<(uint(V)%64)|bl&W<<(uint(X)%64)|(bl&Y<<(uint(Z)%64)|bl&aa<<(uint(ab)%64))|(int64(uint64(bk)>>(uint(ab)%64))&aa|int64(uint64(bk)>>(uint(Z)%64))&Y|(int64(uint64(bk)>>(uint(X)%64))&W|int64(uint64(bk)>>(uint(V)%64)))))*bj, int64(23))
d:
	bm = S ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	I = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(S)>>(uint(bF)%64))&bE | int64(uint64(S)>>(uint(bD)%64))&bC | (int64(uint64(S)>>(uint(bB)%64))&bA | int64(uint64(S)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bz)%64) | I&bA<<(uint(bB)%64) | (I&bC<<(uint(bD)%64) | I&bE<<(uint(bF)%64)) | (int64(uint64(I)>>(uint(bF)%64))&bE | int64(uint64(I)>>(uint(bD)%64))&bC | (int64(uint64(I)>>(uint(bB)%64))&bA | int64(uint64(I)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (g<<(uint(ax)%64) | g&ay<<(uint(az)%64) | (g&aA<<(uint(aB)%64) | g&aC<<(uint(aD)%64)) | (int64(uint64(g)>>(uint(aD)%64))&aC | int64(uint64(g)>>(uint(aB)%64))&aA | (int64(uint64(g)>>(uint(az)%64))&ay | int64(uint64(g)>>(uint(ax)%64))))) * (r ^ -1)
	cr = base.I32_wrap_i64(base.I64_rotl((r<<(uint(ax)%64)|r&ay<<(uint(az)%64)|(r&aA<<(uint(aB)%64)|r&aC<<(uint(aD)%64))|(int64(uint64(r)>>(uint(aD)%64))&aC|int64(uint64(r)>>(uint(aB)%64))&aA|(int64(uint64(r)>>(uint(az)%64))&ay|int64(uint64(r)>>(uint(ax)%64)))))*g^(J<<(uint(ax)%64)|J&ay<<(uint(az)%64)|(J&aA<<(uint(aB)%64)|J&aC<<(uint(aD)%64))|(int64(uint64(J)>>(uint(aD)%64))&aC|int64(uint64(J)>>(uint(aB)%64))&aA|(int64(uint64(J)>>(uint(az)%64))&ay|int64(uint64(J)>>(uint(ax)%64))))), g))
	bU = U & cr
	d5 = *(*int64)(unsafe.Add(a, uint32(i+bU)))
	da = d5 & -9187201950435737472
	if da != 0 {
		dc = da
		ct = bU
		goto w
	}
	cs = bU
	bV = 8
x:
	bW = (cs + bV) & U
	d6 = *(*int64)(unsafe.Add(a, uint32(i+bW)))
	db = d6 & -9187201950435737472
	if db == 0 {
		cs = bW
		bV = bV + 8
		goto x
	}
	dc = db
	ct = bW
w:
	cu = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dc)))>>3) + ct) & U
	dy = int32(*(*int8)(unsafe.Add(a, uint32(i+cu))))
	if dy < 0 {
		bu = cu
		goto y
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(i)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(d7&-9187201950435737472))) >> 3)
y:
	cv = int32(uint32(cr) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bu))) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(i+(bu+-8)&U+8))) = uint8(cv)
	bX = -1
	cw = 12
	cx = i + (bu^bX)*cw
	cy = be + (cj^bX)*cw
	dz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = dz
	d8 = *(*int64)(unsafe.Add(a, uint32(cy)))
	*(*int64)(unsafe.Add(a, uint32(cx))) = d8
	cz = cd + bX
	if cz != 0 {
		cd = cz
		bQ = bT
		bR = ci
		b6 = (bw + -1) & bw
		goto r
	}
	cA = be
	goto o
u:
	if 16 < uint32(e) {
		goto z
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)))
	dX = *(*int64)(unsafe.Add(a, uint32(z)))
	k = dW ^ dX
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	dY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = dY ^ dZ
	F = (k<<(uint(ac)%64) | k&ad<<(uint(ae)%64) | (k&af<<(uint(ag)%64) | k&ah<<(uint(ai)%64)) | (int64(uint64(k)>>(uint(ai)%64))&ah | int64(uint64(k)>>(uint(ag)%64))&af | (int64(uint64(k)>>(uint(ae)%64))&ad | int64(uint64(k)>>(uint(ac)%64))))) * (l ^ -1)
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = base.I64_rotl(F<<(uint(ac)%64)|F&ad<<(uint(ae)%64)|(F&af<<(uint(ag)%64)|F&ah<<(uint(ai)%64))|(int64(uint64(F)>>(uint(ai)%64))&ah|int64(uint64(F)>>(uint(ag)%64))&af|(int64(uint64(F)>>(uint(ae)%64))&ad|int64(uint64(F)>>(uint(ac)%64))))^(d0+b7)^(l<<(uint(ac)%64)|l&ad<<(uint(ae)%64)|(l&af<<(uint(ag)%64)|l&ah<<(uint(ai)%64))|(int64(uint64(l)>>(uint(ai)%64))&ah|int64(uint64(l)>>(uint(ag)%64))&af|(int64(uint64(l)>>(uint(ae)%64))&ad|int64(uint64(l)>>(uint(ac)%64)))))*k, int64(23))
	goto d
v:
	cm = z + e
	if !(3 < uint32(e)) {
		dR = int64(*(*uint8)(unsafe.Add(a, uint32(cm+-1))))
		dS = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bx = dS
		by = dR
		goto b
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(cm+-4))))
	dU = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bx = dU
	by = dT
	goto b
z:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)))
	cn = z + e + -16
	d1 = *(*int64)(unsafe.Add(a, uint32(cn)))
	n = c5 ^ d1
	aj = 56
	ak = 65280
	al = 40
	am = 16711680
	an = 24
	ao = 4278190080
	ap = 8
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	o = c6 ^ d2
	G = (n<<(uint(aj)%64) | n&ak<<(uint(al)%64) | (n&am<<(uint(an)%64) | n&ao<<(uint(ap)%64)) | (int64(uint64(n)>>(uint(ap)%64))&ao | int64(uint64(n)>>(uint(an)%64))&am | (int64(uint64(n)>>(uint(al)%64))&ak | int64(uint64(n)>>(uint(aj)%64))))) * (o ^ -1)
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = z
	co = e
	c8 = base.I64_rotl(G<<(uint(aj)%64)|G&ak<<(uint(al)%64)|(G&am<<(uint(an)%64)|G&ao<<(uint(ap)%64))|(int64(uint64(G)>>(uint(ap)%64))&ao|int64(uint64(G)>>(uint(an)%64))&am|(int64(uint64(G)>>(uint(al)%64))&ak|int64(uint64(G)>>(uint(aj)%64))))^(c7+b7)^(o<<(uint(aj)%64)|o&ak<<(uint(al)%64)|(o&am<<(uint(an)%64)|o&ao<<(uint(ap)%64))|(int64(uint64(o)>>(uint(ap)%64))&ao|int64(uint64(o)>>(uint(an)%64))&am|(int64(uint64(o)>>(uint(al)%64))&ak|int64(uint64(o)>>(uint(aj)%64)))))*n, int64(23))
A:
	d3 = *(*int64)(unsafe.Add(a, uint32(bt)))
	p = c5 ^ d3
	aq = 56
	ar = 65280
	as = 40
	at = 16711680
	au = 24
	av = 4278190080
	aw = 8
	d4 = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	q = c6 ^ d4
	H = (p<<(uint(aq)%64) | p&ar<<(uint(as)%64) | (p&at<<(uint(au)%64) | p&av<<(uint(aw)%64)) | (int64(uint64(p)>>(uint(aw)%64))&av | int64(uint64(p)>>(uint(au)%64))&at | (int64(uint64(p)>>(uint(as)%64))&ar | int64(uint64(p)>>(uint(aq)%64))))) * (q ^ -1)
	c9 = base.I64_rotl(H<<(uint(aq)%64)|H&ar<<(uint(as)%64)|(H&at<<(uint(au)%64)|H&av<<(uint(aw)%64))|(int64(uint64(H)>>(uint(aw)%64))&av|int64(uint64(H)>>(uint(au)%64))&at|(int64(uint64(H)>>(uint(as)%64))&ar|int64(uint64(H)>>(uint(aq)%64))))^(c8+c7)^(q<<(uint(aq)%64)|q&ar<<(uint(as)%64)|(q&at<<(uint(au)%64)|q&av<<(uint(aw)%64))|(int64(uint64(q)>>(uint(aw)%64))&av|int64(uint64(q)>>(uint(au)%64))&at|(int64(uint64(q)>>(uint(as)%64))&ar|int64(uint64(q)>>(uint(aq)%64)))))*p, int64(23))
	cp = 16
	cq = co + -16
	if uint32(cp) < uint32(cq) {
		bt = bt + cp
		co = cq
		c8 = c9
		goto A
	}
	S = c9
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = 0
	bZ = b9 + base.B2i32(R&7 != cC)
	if bZ == 1 {
		cH = cC
		goto B
	}
	b0 = 0
	cD = bZ & 1073741822
C:
	b1 = c + b0
	dd = *(*int64)(unsafe.Add(a, uint32(b1)))
	de = -1
	df = 7
	dg = 72340172838076673
	dh = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b1))) = int64(uint64(dd^de)>>(uint(df)%64))&dg + (dd | dh)
	cE = b1 + 8
	di = *(*int64)(unsafe.Add(a, uint32(cE)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = int64(uint64(di^de)>>(uint(df)%64))&dg + (di | dh)
	cF = b0 + 16
	cG = cD + -2
	if cG != 0 {
		b0 = cF
		cD = cG
		goto C
	}
	if bZ&1 == 0 {
		goto D
	}
	cH = cF
B:
	cI = c + cH
	dj = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(cI))) = int64(uint64(dj^-1)>>7)&72340172838076673 + (dj | 9187201950435737471)
D:
	if uint32(R) < 8 {
		goto E
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = d9
e:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = 0
F:
	b2 = c + j
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dA != 128 {
		goto f
	}
	cJ = 12
	A = c + (j^-1)*cJ
G:
	cK = *(*int32)(unsafe.Add(a, uint32(c+(0-j)*cJ+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(b))) = eb
	B = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	f = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	b8 = (dk + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto H
	}
	if 1 < uint32(f) {
		goto I
	}
	dl = 0
	if f != 1 {
		bG = dl
		bH = dl
		goto c
	}
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bG = dm
	bH = dm
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = bn ^ bG
	aE = 56
	aF = 65280
	aG = 40
	aH = 16711680
	aI = 24
	aJ = 4278190080
	aK = 8
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = bp ^ bH
	K = (bo<<(uint(aE)%64) | bo&aF<<(uint(aG)%64) | (bo&aH<<(uint(aI)%64) | bo&aJ<<(uint(aK)%64)) | (int64(uint64(bn)>>(uint(aK)%64))&aJ | int64(uint64(bn)>>(uint(aI)%64))&aH | (int64(uint64(bn)>>(uint(aG)%64))&aF | int64(uint64(bn)>>(uint(aE)%64))))) * (bq ^ -1)
	eh = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(K<<(uint(aE)%64)|K&aF<<(uint(aG)%64)|(K&aH<<(uint(aI)%64)|K&aJ<<(uint(aK)%64))|(int64(uint64(K)>>(uint(aK)%64))&aJ|int64(uint64(K)>>(uint(aI)%64))&aH|(int64(uint64(K)>>(uint(aG)%64))&aF|int64(uint64(K)>>(uint(aE)%64))))^(eh+b8)^(bq<<(uint(aE)%64)|bq&aF<<(uint(aG)%64)|(bq&aH<<(uint(aI)%64)|bq&aJ<<(uint(aK)%64))|(int64(uint64(bp)>>(uint(aK)%64))&aJ|int64(uint64(bp)>>(uint(aI)%64))&aH|(int64(uint64(bp)>>(uint(aG)%64))&aF|int64(uint64(bp)>>(uint(aE)%64)))))*bo, int64(23))
g:
	br = T ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	P = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(T)>>(uint(bO)%64))&bN | int64(uint64(T)>>(uint(bM)%64))&bL | (int64(uint64(T)>>(uint(bK)%64))&bJ | int64(uint64(T)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bI)%64) | P&bJ<<(uint(bK)%64) | (P&bL<<(uint(bM)%64) | P&bN<<(uint(bO)%64)) | (int64(uint64(P)>>(uint(bO)%64))&bN | int64(uint64(P)>>(uint(bM)%64))&bL | (int64(uint64(P)>>(uint(bK)%64))&bJ | int64(uint64(P)>>(uint(bI)%64)))) ^ br*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a6 = 56
	a7 = 65280
	a8 = 40
	a9 = 16711680
	ba = 24
	bb = 4278190080
	bc = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (h<<(uint(a6)%64) | h&a7<<(uint(a8)%64) | (h&a9<<(uint(ba)%64) | h&bb<<(uint(bc)%64)) | (int64(uint64(h)>>(uint(bc)%64))&bb | int64(uint64(h)>>(uint(ba)%64))&a9 | (int64(uint64(h)>>(uint(a8)%64))&a7 | int64(uint64(h)>>(uint(a6)%64))))) * (y ^ -1)
	b3 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a6)%64)|y&a7<<(uint(a8)%64)|(y&a9<<(uint(ba)%64)|y&bb<<(uint(bc)%64))|(int64(uint64(y)>>(uint(bc)%64))&bb|int64(uint64(y)>>(uint(ba)%64))&a9|(int64(uint64(y)>>(uint(a8)%64))&a7|int64(uint64(y)>>(uint(a6)%64)))))*h^(Q<<(uint(a6)%64)|Q&a7<<(uint(a8)%64)|(Q&a9<<(uint(ba)%64)|Q&bb<<(uint(bc)%64))|(int64(uint64(Q)>>(uint(bc)%64))&bb|int64(uint64(Q)>>(uint(ba)%64))&a9|(int64(uint64(Q)>>(uint(a8)%64))&a7|int64(uint64(Q)>>(uint(a6)%64))))), h))
	bf = d & b3
	er = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	ds = er & -9187201950435737472
	if ds != 0 {
		cR = bf
		du = ds
		goto J
	}
	cQ = bf
	b4 = 8
K:
	b5 = (cQ + b4) & d
	es = *(*int64)(unsafe.Add(a, uint32(c+b5)))
	dt = es & -9187201950435737472
	if dt == 0 {
		cQ = b5
		b4 = b4 + 8
		goto K
	}
	cR = b5
	du = dt
J:
	cS = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(du)))>>3) + cR) & d
	dB = int32(*(*int8)(unsafe.Add(a, uint32(c+cS))))
	if dB < 0 {
		bg = cS
		goto L
	}
	et = *(*int64)(unsafe.Add(a, uint32(c)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(et&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(j-bf))&d) < 8 {
		goto M
	}
	cT = c + bg
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	cU = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+(bg+-8)&d+8))) = uint8(cU)
	C = c + (bg^-1)*12
	if dC != 255 {
		goto N
	}
	cV = 255
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cV)
	dD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dD
	eu = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(C))) = eu
f:
	if j != d {
		j = j + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cX = ca
P:
	cY = cX
	goto q
E:
	if R == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, R)
	goto e
M:
	cW = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cW)
	goto f
H:
	if 16 < uint32(f) {
		goto Q
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)))
	ej = *(*int64)(unsafe.Add(a, uint32(B)))
	s = ei ^ ej
	aL = 56
	aM = 65280
	aN = 40
	aO = 16711680
	aP = 24
	aQ = 4278190080
	aR = 8
	ek = *(*int64)(unsafe.Add(a, uint32(b)+8))
	el = *(*int64)(unsafe.Add(a, uint32(B+f+-8)))
	t = ek ^ el
	L = (s<<(uint(aL)%64) | s&aM<<(uint(aN)%64) | (s&aO<<(uint(aP)%64) | s&aQ<<(uint(aR)%64)) | (int64(uint64(s)>>(uint(aR)%64))&aQ | int64(uint64(s)>>(uint(aP)%64))&aO | (int64(uint64(s)>>(uint(aN)%64))&aM | int64(uint64(s)>>(uint(aL)%64))))) * (t ^ -1)
	em = *(*int64)(unsafe.Add(a, uint32(b)+24))
	T = base.I64_rotl(L<<(uint(aL)%64)|L&aM<<(uint(aN)%64)|(L&aO<<(uint(aP)%64)|L&aQ<<(uint(aR)%64))|(int64(uint64(L)>>(uint(aR)%64))&aQ|int64(uint64(L)>>(uint(aP)%64))&aO|(int64(uint64(L)>>(uint(aN)%64))&aM|int64(uint64(L)>>(uint(aL)%64))))^(em+b8)^(t<<(uint(aL)%64)|t&aM<<(uint(aN)%64)|(t&aO<<(uint(aP)%64)|t&aQ<<(uint(aR)%64))|(int64(uint64(t)>>(uint(aR)%64))&aQ|int64(uint64(t)>>(uint(aP)%64))&aO|(int64(uint64(t)>>(uint(aN)%64))&aM|int64(uint64(t)>>(uint(aL)%64)))))*s, int64(23))
	goto g
I:
	cL = B + f
	if !(3 < uint32(f)) {
		ed = int64(*(*uint8)(unsafe.Add(a, uint32(cL+-1))))
		ee = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bG = ee
		bH = ed
		goto c
	}
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(cL+-4))))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bG = eg
	bH = ef
	goto c
Q:
	dn = *(*int64)(unsafe.Add(a, uint32(b)))
	cM = B + f + -16
	en = *(*int64)(unsafe.Add(a, uint32(cM)))
	u = dn ^ en
	aS = 56
	aT = 65280
	aU = 40
	aV = 16711680
	aW = 24
	aX = 4278190080
	aY = 8
	do = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eo = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	v = do ^ eo
	N = (u<<(uint(aS)%64) | u&aT<<(uint(aU)%64) | (u&aV<<(uint(aW)%64) | u&aX<<(uint(aY)%64)) | (int64(uint64(u)>>(uint(aY)%64))&aX | int64(uint64(u)>>(uint(aW)%64))&aV | (int64(uint64(u)>>(uint(aU)%64))&aT | int64(uint64(u)>>(uint(aS)%64))))) * (v ^ -1)
	dp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = B
	cN = f
	dq = base.I64_rotl(N<<(uint(aS)%64)|N&aT<<(uint(aU)%64)|(N&aV<<(uint(aW)%64)|N&aX<<(uint(aY)%64))|(int64(uint64(N)>>(uint(aY)%64))&aX|int64(uint64(N)>>(uint(aW)%64))&aV|(int64(uint64(N)>>(uint(aU)%64))&aT|int64(uint64(N)>>(uint(aS)%64))))^(dp+b8)^(v<<(uint(aS)%64)|v&aT<<(uint(aU)%64)|(v&aV<<(uint(aW)%64)|v&aX<<(uint(aY)%64))|(int64(uint64(v)>>(uint(aY)%64))&aX|int64(uint64(v)>>(uint(aW)%64))&aV|(int64(uint64(v)>>(uint(aU)%64))&aT|int64(uint64(v)>>(uint(aS)%64)))))*u, int64(23))
R:
	ep = *(*int64)(unsafe.Add(a, uint32(bv)))
	w = dn ^ ep
	aZ = 56
	a0 = 65280
	a1 = 40
	a2 = 16711680
	a3 = 24
	a4 = 4278190080
	a5 = 8
	eq = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	x = do ^ eq
	O = (w<<(uint(aZ)%64) | w&a0<<(uint(a1)%64) | (w&a2<<(uint(a3)%64) | w&a4<<(uint(a5)%64)) | (int64(uint64(w)>>(uint(a5)%64))&a4 | int64(uint64(w)>>(uint(a3)%64))&a2 | (int64(uint64(w)>>(uint(a1)%64))&a0 | int64(uint64(w)>>(uint(aZ)%64))))) * (x ^ -1)
	dr = base.I64_rotl(O<<(uint(aZ)%64)|O&a0<<(uint(a1)%64)|(O&a2<<(uint(a3)%64)|O&a4<<(uint(a5)%64))|(int64(uint64(O)>>(uint(a5)%64))&a4|int64(uint64(O)>>(uint(a3)%64))&a2|(int64(uint64(O)>>(uint(a1)%64))&a0|int64(uint64(O)>>(uint(aZ)%64))))^(dq+dp)^(x<<(uint(aZ)%64)|x&a0<<(uint(a1)%64)|(x&a2<<(uint(a3)%64)|x&a4<<(uint(a5)%64))|(int64(uint64(x)>>(uint(a5)%64))&a4|int64(uint64(x)>>(uint(a3)%64))&a2|(int64(uint64(x)>>(uint(a1)%64))&a0|int64(uint64(x)>>(uint(aZ)%64)))))*w, int64(23))
	cO = 16
	cP = cN + -16
	if uint32(cO) < uint32(cP) {
		bv = bv + cO
		cN = cP
		dq = dr
		goto R
	}
	T = dr
	goto g
N:
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	dF = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	dG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dG
	dI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = dI
	goto G
O:
	cX = d
	goto P
}
func Fn1810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ax, b, F, z, ay, az, aA, aB, aC, G, aD, aE, H, w, aF, aG int32
	var aH, aI, aJ, x, I, aK, J, f, aL, A, aM, aN, aO, aP, aQ, K int32
	var aR, aS, aT, j, k, l, aU, o, B, L, aV, aW, aX, N, O, aY int32
	var aZ, P, a0, p, Q, a1, R, S, a2, q, T, a3, a4, C, g, U int32
	var V, t, a5, a6, W, a7, r, X, a8, Y, Z, aa, ab, a9, ba, D int32
	var h, ac, ad, u, i, n, y, bb, s, E, ae, bc, v, bd, be, af int32
	var ag, c, d, e, bf, ah, ai int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var aj, ak, al, am, an, bw, bx, by, bz, ao, ap, aq, ar, as, bA, bB int64
	var bC, at, au, av, aw, bD, bE, bF, bG int64
	ax = m.G0
	b = ax - 144
	m.G0 = b
	F = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z + 203044
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z + 203051
	ay = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	if ay != 2 {
		goto i
	}
	az = m.G1
	G = az + 604412
j:
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = m.Env.PyObject_CallOneArg(m, aD, aE)
	a = m.M
	if H != 0 {
		goto k
	}
	w = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if w == 0 {
		goto l
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	if aH == 2 {
		goto m
	}
	Fn187(m, b+143)
	a = m.M
m:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	if aG == aJ {
		goto n
	}
	x = b + 96
	I = 0
	aK = m.G0
	J = 48
	f = aK - J
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(I)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(aL)
	Fn3039(m, f+36, f+47)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bj
	m.G0 = f + J
	bk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
o:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 16
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A + 54672
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A + 203044
	aM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 143
	if aM != 2 {
		goto p
	}
	aN = m.G1
	K = aN + 604420
q:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if aS == 3 {
		goto r
	}
	aT = Fn615(m, b+8)
	a = m.M
	P = aT
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	p = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
t:
	a1 = m.Env.PyErr_GivenExceptionMatches(m, p, aR)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b:
	if a1 != 0 {
		goto u
	}
	a2 = m.G7
	q = *(*int32)(unsafe.Add(a, uint32(a2)))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= T {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = T + 1
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if a3 == 3 {
		goto w
	}
	a4 = Fn615(m, b+8)
	a = m.M
	W = a4
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	r = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
y:
	a8 = m.Env.PyErr_GivenExceptionMatches(m, r, q)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
c:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	if a8 != 0 {
		goto z
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 1
	d = a9
	e = ba
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	bA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
e:
	m.G0 = b + 144
	return
A:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = m.G1
	Fn217(m, ai+211340, 81, ai+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G1
	Fn217(m, ah+211340, 81, ah+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn193(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	at = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aw
	bD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = av
	bE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = au
	bF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = at
	bG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bG
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf
	goto e
i:
	aA = m.G1
	Fn449(m, b+88, aA+604408, b+40)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	G = aC
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	goto e
l:
	Fn189(m, b+40)
	a = m.M
	goto o
r:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aY != 1 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aZ != 0 {
		goto g
	}
	P = b + 32
	goto s
D:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aU == 0 {
		c = l
		d = j
		e = k
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		goto E
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == 0 {
		goto F
	}
	m.T0[L].(func(*base.Module, int32))(m, B)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aV == 0 {
		c = l
		d = j
		e = k
		goto a
	}
	m.Env.Free(m, B)
	a = m.M
	c = l
	d = j
	e = k
	goto a
p:
	aO = m.G1
	Fn449(m, b+88, aO+604416, b+40)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	K = aQ
	goto q
E:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	if !(0 < aX) {
		Fn224(m, o)
		a = m.M
		c = l
		d = j
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		c = l
		d = j
		e = k
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		c = l
		d = j
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = l
	d = j
	e = k
	goto a
h:
	n = 1
	y = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bb == y {
		c = y
		d = n
		e = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == 0 {
		goto H
	}
	m.T0[ae].(func(*base.Module, int32))(m, E)
	a = m.M
H:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bc == 0 {
		c = y
		d = n
		e = i
		goto a
	}
	m.Env.Free(m, E)
	a = m.M
	c = y
	d = n
	e = i
	goto a
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 != 1 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a6 != 0 {
		goto f
	}
	W = b + 32
	goto x
u:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	V = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	bv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bv
	t = m.G1
	aj = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = V
	i = g
	goto h
z:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	ad = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	bz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bz
	u = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ad
	i = h
	goto h
G:
	v = 0
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if !(v < be) {
		Fn224(m, s)
		a = m.M
		c = v
		d = n
		e = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		c = v
		d = n
		e = i
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		c = v
		d = n
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = v
	d = n
	e = i
	goto a
}
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var du, b, S, bs, d, P, b9, ca, bP, cb, cc, T, i, dv, dw, be int32
	var bQ, cd, bR, ce, cf, cg, ch, bS, bT, ci, cj, ck, e, z, cl, cm int32
	var bt, cn, co, cp, cq, bU, cr, bV, bW, cs, ct, dx, bu, cu, bX, cv int32
	var cw, cx, cy, cz, bY, cA, c, cB, bZ, b0, cC, b1, cD, cE, cF, cG int32
	var cH, j, b2, dy, cI, cJ, U, f, A, cK, cL, bv, cM, cN, cO, b3 int32
	var bf, cP, b4, b5, cQ, cR, dz, bg, cS, dA, cT, V, cU, cV, cW, cX int32
	var bh, cY, dB, B, dC int32
	var dD, dE, dF, dG, cZ, b6, dH, c0, c1, bw, b7, c2, c3, dI, dJ, dK int64
	var dL, bx, by, bi, bj, W, X, Y, Z, aa, ab, ac, bk, bl, C, dM int64
	var dN, dO, k, ad, ae, af, ag, ah, ai, aj, dP, dQ, l, D, dR, c4 int64
	var dS, n, ak, al, am, an, ao, ap, aq, c5, dT, o, E, c6, c7, dU int64
	var p, ar, as, at, au, av, aw, ax, dV, q, F, c8, Q, bm, bz, bA int64
	var bB, bC, bD, bE, bF, G, r, ay, az, aA, aB, aC, aD, aE, g, H int64
	var dW, c9, dX, da, db, dY, dZ, d0, dc, dd, de, df, dg, dh, di, d1 int64
	var d2, d3, d4, dj, b8, dk, dl, d5, d6, d7, d8, bG, bH, bn, bo, aF int64
	var aG, aH, aI, aJ, aK, aL, bp, bq, I, d9, ea, eb, s, aM, aN, aO int64
	var aP, aQ, aR, aS, ec, ed, t, J, ee, dm, ef, u, aT, aU, aV, aW int64
	var aX, aY, aZ, dn, eg, v, K, do, dp, eh, w, a0, a1, a2, a3, a4 int64
	var a5, a6, ei, x, L, dq, R, br, bI, bJ, bK, bL, bM, bN, bO, N int64
	var y, a7, a8, a9, ba, bb, bc, bd, h, O, ej, dr, ek, ds, dt, el int64
	var em, en, eo, ep, eq, er int64
	du = m.G0
	b = du - 32
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = S + l1
	if uint32(bs) < uint32(S) {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	b9 = int32(uint32(P) >> 3)
	ca = b9 * 7
	if uint32(d) < 8 {
		goto i
	}
	bP = ca
j:
	if uint32(bs) <= uint32(int32(uint32(bP)>>1)) {
		goto k
	}
	cb = bP + 1
	if uint32(cb) < uint32(bs) {
		goto l
	}
	cc = cb
m:
	Fn293(m, b, 16, cc)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bh = T
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cz = dw
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dv - S
	bY = -1
	if d == 0 {
		bh = bY
		goto a
	}
	cA = (d<<4 + 23) & -16
	if d+cA == -9 {
		bh = bY
		goto a
	}
	m.Env.Free(m, cz-cA)
	a = m.M
	bh = bY
a:
	m.G0 = b + 32
	return bh
h:
	cY = m.G1
	dB = m.G0
	B = dB - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cY + 86859
	dC = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dC)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cY + 523016
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2772(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if P != 0 {
		goto p
	}
	cX = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - S
	bh = -1
	goto a
i:
	bP = d
	goto j
l:
	cc = bs
	goto m
n:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	dD = *(*int64)(unsafe.Add(a, uint32(be)))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bQ = 0
	cd = S
	bR = be
	b6 = (dD ^ -1) & -9187201950435737472
r:
	if b6 != 0 {
		bT = bQ
		ci = bR
		bw = b6
		goto s
	}
	ce = bQ
	cf = bR
t:
	cg = 8
	ch = ce + cg
	bS = cf + cg
	dH = *(*int64)(unsafe.Add(a, uint32(bS)))
	c0 = -9187201950435737472
	c1 = dH & c0
	if c1 == c0 {
		ce = ch
		cf = bS
		goto t
	}
	bT = ch
	ci = bS
	bw = c1 ^ -9187201950435737472
s:
	cj = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bw)))>>3) + bT
	ck = be - cj<<4
	e = *(*int32)(unsafe.Add(a, uint32(ck+-8)))
	z = *(*int32)(unsafe.Add(a, uint32(ck+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int64)(unsafe.Add(a, uint32(b))) = dF
	b7 = (cZ + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto u
	}
	if 1 < uint32(e) {
		goto v
	}
	c2 = 0
	if e != 1 {
		bx = c2
		by = c2
		goto b
	}
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bx = c3
	by = c3
b:
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	bj = bi ^ bx
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bl = bk ^ by
	C = (bj<<(uint(W)%64) | bj&X<<(uint(Y)%64) | (bj&Z<<(uint(aa)%64) | bj&ab<<(uint(ac)%64)) | (int64(uint64(bi)>>(uint(ac)%64))&ab | int64(uint64(bi)>>(uint(aa)%64))&Z | (int64(uint64(bi)>>(uint(Y)%64))&X | int64(uint64(bi)>>(uint(W)%64))))) * (bl ^ -1)
	dM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(C<<(uint(W)%64)|C&X<<(uint(Y)%64)|(C&Z<<(uint(aa)%64)|C&ab<<(uint(ac)%64))|(int64(uint64(C)>>(uint(ac)%64))&ab|int64(uint64(C)>>(uint(aa)%64))&Z|(int64(uint64(C)>>(uint(Y)%64))&X|int64(uint64(C)>>(uint(W)%64))))^(dM+b7)^(bl<<(uint(W)%64)|bl&X<<(uint(Y)%64)|(bl&Z<<(uint(aa)%64)|bl&ab<<(uint(ac)%64))|(int64(uint64(bk)>>(uint(ac)%64))&ab|int64(uint64(bk)>>(uint(aa)%64))&Z|(int64(uint64(bk)>>(uint(Y)%64))&X|int64(uint64(bk)>>(uint(W)%64)))))*bj, int64(23))
d:
	bm = Q ^ 255
	bz = 56
	bA = 65280
	bB = 40
	bC = 16711680
	bD = 24
	bE = 4278190080
	bF = 8
	G = (bm<<(uint(bz)%64) | bm&bA<<(uint(bB)%64) | (bm&bC<<(uint(bD)%64) | bm&bE<<(uint(bF)%64)) | (int64(uint64(Q)>>(uint(bF)%64))&bE | int64(uint64(Q)>>(uint(bD)%64))&bC | (int64(uint64(Q)>>(uint(bB)%64))&bA | int64(uint64(Q)>>(uint(bz)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bz)%64) | G&bA<<(uint(bB)%64) | (G&bC<<(uint(bD)%64) | G&bE<<(uint(bF)%64)) | (int64(uint64(G)>>(uint(bF)%64))&bE | int64(uint64(G)>>(uint(bD)%64))&bC | (int64(uint64(G)>>(uint(bB)%64))&bA | int64(uint64(G)>>(uint(bz)%64)))) ^ bm*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ay = 56
	az = 65280
	aA = 40
	aB = 16711680
	aC = 24
	aD = 4278190080
	aE = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(ay)%64) | g&az<<(uint(aA)%64) | (g&aB<<(uint(aC)%64) | g&aD<<(uint(aE)%64)) | (int64(uint64(g)>>(uint(aE)%64))&aD | int64(uint64(g)>>(uint(aC)%64))&aB | (int64(uint64(g)>>(uint(aA)%64))&az | int64(uint64(g)>>(uint(ay)%64))))) * (r ^ -1)
	cq = base.I32_wrap_i64(base.I64_rotl((r<<(uint(ay)%64)|r&az<<(uint(aA)%64)|(r&aB<<(uint(aC)%64)|r&aD<<(uint(aE)%64))|(int64(uint64(r)>>(uint(aE)%64))&aD|int64(uint64(r)>>(uint(aC)%64))&aB|(int64(uint64(r)>>(uint(aA)%64))&az|int64(uint64(r)>>(uint(ay)%64)))))*g^(H<<(uint(ay)%64)|H&az<<(uint(aA)%64)|(H&aB<<(uint(aC)%64)|H&aD<<(uint(aE)%64))|(int64(uint64(H)>>(uint(aE)%64))&aD|int64(uint64(H)>>(uint(aC)%64))&aB|(int64(uint64(H)>>(uint(aA)%64))&az|int64(uint64(H)>>(uint(ay)%64))))), g))
	bU = T & cq
	dW = *(*int64)(unsafe.Add(a, uint32(i+bU)))
	c9 = dW & -9187201950435737472
	if c9 != 0 {
		db = c9
		cs = bU
		goto w
	}
	cr = bU
	bV = 8
x:
	bW = (cr + bV) & T
	dX = *(*int64)(unsafe.Add(a, uint32(i+bW)))
	da = dX & -9187201950435737472
	if da == 0 {
		cr = bW
		bV = bV + 8
		goto x
	}
	db = da
	cs = bW
w:
	ct = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(db)))>>3) + cs) & T
	dx = int32(*(*int8)(unsafe.Add(a, uint32(i+ct))))
	if dx < 0 {
		bu = ct
		goto y
	}
	dY = *(*int64)(unsafe.Add(a, uint32(i)))
	bu = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dY&-9187201950435737472))) >> 3)
y:
	cu = int32(uint32(cq) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bu))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(i+(bu+-8)&T+8))) = uint8(cu)
	bX = -1
	cv = 4
	cw = i + (bu^bX)<<(uint(cv)%32)
	cx = be + (cj^bX)<<(uint(cv)%32)
	dZ = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = d0
	cy = cd + bX
	if cy != 0 {
		bQ = bT
		cd = cy
		bR = ci
		b6 = (bw + -1) & bw
		goto r
	}
	cz = be
	goto o
u:
	if 16 < uint32(e) {
		goto z
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)))
	dO = *(*int64)(unsafe.Add(a, uint32(z)))
	k = dN ^ dO
	ad = 56
	ae = 65280
	af = 40
	ag = 16711680
	ah = 24
	ai = 4278190080
	aj = 8
	dP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dQ = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = dP ^ dQ
	D = (k<<(uint(ad)%64) | k&ae<<(uint(af)%64) | (k&ag<<(uint(ah)%64) | k&ai<<(uint(aj)%64)) | (int64(uint64(k)>>(uint(aj)%64))&ai | int64(uint64(k)>>(uint(ah)%64))&ag | (int64(uint64(k)>>(uint(af)%64))&ae | int64(uint64(k)>>(uint(ad)%64))))) * (l ^ -1)
	dR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(D<<(uint(ad)%64)|D&ae<<(uint(af)%64)|(D&ag<<(uint(ah)%64)|D&ai<<(uint(aj)%64))|(int64(uint64(D)>>(uint(aj)%64))&ai|int64(uint64(D)>>(uint(ah)%64))&ag|(int64(uint64(D)>>(uint(af)%64))&ae|int64(uint64(D)>>(uint(ad)%64))))^(dR+b7)^(l<<(uint(ad)%64)|l&ae<<(uint(af)%64)|(l&ag<<(uint(ah)%64)|l&ai<<(uint(aj)%64))|(int64(uint64(l)>>(uint(aj)%64))&ai|int64(uint64(l)>>(uint(ah)%64))&ag|(int64(uint64(l)>>(uint(af)%64))&ae|int64(uint64(l)>>(uint(ad)%64)))))*k, int64(23))
	goto d
v:
	cl = z + e
	if !(3 < uint32(e)) {
		dI = int64(*(*uint8)(unsafe.Add(a, uint32(cl+-1))))
		dJ = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bx = dJ
		by = dI
		goto b
	}
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(cl+-4))))
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bx = dL
	by = dK
	goto b
z:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)))
	cm = z + e + -16
	dS = *(*int64)(unsafe.Add(a, uint32(cm)))
	n = c4 ^ dS
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dT = *(*int64)(unsafe.Add(a, uint32(cm)+8))
	o = c5 ^ dT
	E = (n<<(uint(ak)%64) | n&al<<(uint(am)%64) | (n&an<<(uint(ao)%64) | n&ap<<(uint(aq)%64)) | (int64(uint64(n)>>(uint(aq)%64))&ap | int64(uint64(n)>>(uint(ao)%64))&an | (int64(uint64(n)>>(uint(am)%64))&al | int64(uint64(n)>>(uint(ak)%64))))) * (o ^ -1)
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = z
	cn = e
	c7 = base.I64_rotl(E<<(uint(ak)%64)|E&al<<(uint(am)%64)|(E&an<<(uint(ao)%64)|E&ap<<(uint(aq)%64))|(int64(uint64(E)>>(uint(aq)%64))&ap|int64(uint64(E)>>(uint(ao)%64))&an|(int64(uint64(E)>>(uint(am)%64))&al|int64(uint64(E)>>(uint(ak)%64))))^(c6+b7)^(o<<(uint(ak)%64)|o&al<<(uint(am)%64)|(o&an<<(uint(ao)%64)|o&ap<<(uint(aq)%64))|(int64(uint64(o)>>(uint(aq)%64))&ap|int64(uint64(o)>>(uint(ao)%64))&an|(int64(uint64(o)>>(uint(am)%64))&al|int64(uint64(o)>>(uint(ak)%64)))))*n, int64(23))
A:
	dU = *(*int64)(unsafe.Add(a, uint32(bt)))
	p = c4 ^ dU
	ar = 56
	as = 65280
	at = 40
	au = 16711680
	av = 24
	aw = 4278190080
	ax = 8
	dV = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	q = c5 ^ dV
	F = (p<<(uint(ar)%64) | p&as<<(uint(at)%64) | (p&au<<(uint(av)%64) | p&aw<<(uint(ax)%64)) | (int64(uint64(p)>>(uint(ax)%64))&aw | int64(uint64(p)>>(uint(av)%64))&au | (int64(uint64(p)>>(uint(at)%64))&as | int64(uint64(p)>>(uint(ar)%64))))) * (q ^ -1)
	c8 = base.I64_rotl(F<<(uint(ar)%64)|F&as<<(uint(at)%64)|(F&au<<(uint(av)%64)|F&aw<<(uint(ax)%64))|(int64(uint64(F)>>(uint(ax)%64))&aw|int64(uint64(F)>>(uint(av)%64))&au|(int64(uint64(F)>>(uint(at)%64))&as|int64(uint64(F)>>(uint(ar)%64))))^(c7+c6)^(q<<(uint(ar)%64)|q&as<<(uint(at)%64)|(q&au<<(uint(av)%64)|q&aw<<(uint(ax)%64))|(int64(uint64(q)>>(uint(ax)%64))&aw|int64(uint64(q)>>(uint(av)%64))&au|(int64(uint64(q)>>(uint(at)%64))&as|int64(uint64(q)>>(uint(ar)%64)))))*p, int64(23))
	co = 16
	cp = cn + -16
	if uint32(co) < uint32(cp) {
		bt = bt + co
		cn = cp
		c7 = c8
		goto A
	}
	Q = c8
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = 0
	bZ = b9 + base.B2i32(P&7 != cB)
	if bZ == 1 {
		cG = cB
		goto B
	}
	b0 = 0
	cC = bZ & 1073741822
C:
	b1 = c + b0
	dc = *(*int64)(unsafe.Add(a, uint32(b1)))
	dd = -1
	de = 7
	df = 72340172838076673
	dg = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b1))) = int64(uint64(dc^dd)>>(uint(de)%64))&df + (dc | dg)
	cD = b1 + 8
	dh = *(*int64)(unsafe.Add(a, uint32(cD)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = int64(uint64(dh^dd)>>(uint(de)%64))&df + (dh | dg)
	cE = b0 + 16
	cF = cC + -2
	if cF != 0 {
		b0 = cE
		cC = cF
		goto C
	}
	if bZ&1 == 0 {
		goto D
	}
	cG = cE
B:
	cH = c + cG
	di = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = int64(uint64(di^-1)>>7)&72340172838076673 + (di | 9187201950435737471)
D:
	if uint32(P) < 8 {
		goto E
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = d1
e:
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = 0
F:
	b2 = c + j
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if dy != 128 {
		goto f
	}
	cI = 4
	cJ = c - j<<(uint(cI)%32)
	U = c + (j^-1)<<(uint(cI)%32)
G:
	f = *(*int32)(unsafe.Add(a, uint32(cJ+-8)))
	A = *(*int32)(unsafe.Add(a, uint32(cJ+-12)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d2
	*(*int64)(unsafe.Add(a, uint32(b))) = d3
	b8 = (dj + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto H
	}
	if 1 < uint32(f) {
		goto I
	}
	dk = 0
	if f != 1 {
		bG = dk
		bH = dk
		goto c
	}
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bG = dl
	bH = dl
c:
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	bo = bn ^ bG
	aF = 56
	aG = 65280
	aH = 40
	aI = 16711680
	aJ = 24
	aK = 4278190080
	aL = 8
	bp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = bp ^ bH
	I = (bo<<(uint(aF)%64) | bo&aG<<(uint(aH)%64) | (bo&aI<<(uint(aJ)%64) | bo&aK<<(uint(aL)%64)) | (int64(uint64(bn)>>(uint(aL)%64))&aK | int64(uint64(bn)>>(uint(aJ)%64))&aI | (int64(uint64(bn)>>(uint(aH)%64))&aG | int64(uint64(bn)>>(uint(aF)%64))))) * (bq ^ -1)
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(I<<(uint(aF)%64)|I&aG<<(uint(aH)%64)|(I&aI<<(uint(aJ)%64)|I&aK<<(uint(aL)%64))|(int64(uint64(I)>>(uint(aL)%64))&aK|int64(uint64(I)>>(uint(aJ)%64))&aI|(int64(uint64(I)>>(uint(aH)%64))&aG|int64(uint64(I)>>(uint(aF)%64))))^(d9+b8)^(bq<<(uint(aF)%64)|bq&aG<<(uint(aH)%64)|(bq&aI<<(uint(aJ)%64)|bq&aK<<(uint(aL)%64))|(int64(uint64(bp)>>(uint(aL)%64))&aK|int64(uint64(bp)>>(uint(aJ)%64))&aI|(int64(uint64(bp)>>(uint(aH)%64))&aG|int64(uint64(bp)>>(uint(aF)%64)))))*bo, int64(23))
g:
	br = R ^ 255
	bI = 56
	bJ = 65280
	bK = 40
	bL = 16711680
	bM = 24
	bN = 4278190080
	bO = 8
	N = (br<<(uint(bI)%64) | br&bJ<<(uint(bK)%64) | (br&bL<<(uint(bM)%64) | br&bN<<(uint(bO)%64)) | (int64(uint64(R)>>(uint(bO)%64))&bN | int64(uint64(R)>>(uint(bM)%64))&bL | (int64(uint64(R)>>(uint(bK)%64))&bJ | int64(uint64(R)>>(uint(bI)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bI)%64) | N&bJ<<(uint(bK)%64) | (N&bL<<(uint(bM)%64) | N&bN<<(uint(bO)%64)) | (int64(uint64(N)>>(uint(bO)%64))&bN | int64(uint64(N)>>(uint(bM)%64))&bL | (int64(uint64(N)>>(uint(bK)%64))&bJ | int64(uint64(N)>>(uint(bI)%64)))) ^ br*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a7 = 56
	a8 = 65280
	a9 = 40
	ba = 16711680
	bb = 24
	bc = 4278190080
	bd = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(a7)%64) | h&a8<<(uint(a9)%64) | (h&ba<<(uint(bb)%64) | h&bc<<(uint(bd)%64)) | (int64(uint64(h)>>(uint(bd)%64))&bc | int64(uint64(h)>>(uint(bb)%64))&ba | (int64(uint64(h)>>(uint(a9)%64))&a8 | int64(uint64(h)>>(uint(a7)%64))))) * (y ^ -1)
	b3 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a7)%64)|y&a8<<(uint(a9)%64)|(y&ba<<(uint(bb)%64)|y&bc<<(uint(bd)%64))|(int64(uint64(y)>>(uint(bd)%64))&bc|int64(uint64(y)>>(uint(bb)%64))&ba|(int64(uint64(y)>>(uint(a9)%64))&a8|int64(uint64(y)>>(uint(a7)%64)))))*h^(O<<(uint(a7)%64)|O&a8<<(uint(a9)%64)|(O&ba<<(uint(bb)%64)|O&bc<<(uint(bd)%64))|(int64(uint64(O)>>(uint(bd)%64))&bc|int64(uint64(O)>>(uint(bb)%64))&ba|(int64(uint64(O)>>(uint(a9)%64))&a8|int64(uint64(O)>>(uint(a7)%64))))), h))
	bf = d & b3
	ej = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	dr = ej & -9187201950435737472
	if dr != 0 {
		cQ = bf
		dt = dr
		goto J
	}
	cP = bf
	b4 = 8
K:
	b5 = (cP + b4) & d
	ek = *(*int64)(unsafe.Add(a, uint32(c+b5)))
	ds = ek & -9187201950435737472
	if ds == 0 {
		cP = b5
		b4 = b4 + 8
		goto K
	}
	cQ = b5
	dt = ds
J:
	cR = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt)))>>3) + cQ) & d
	dz = int32(*(*int8)(unsafe.Add(a, uint32(c+cR))))
	if dz < 0 {
		bg = cR
		goto L
	}
	el = *(*int64)(unsafe.Add(a, uint32(c)))
	bg = int32(uint32(base.I32_wrap_i64(base.I64_ctz(el&-9187201950435737472))) >> 3)
L:
	if uint32((bg-bf^(j-bf))&d) < 8 {
		goto M
	}
	cS = c + bg
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c+(bg+-8)&d+8))) = uint8(cT)
	V = c + (bg^-1)<<4
	if dA != 255 {
		goto N
	}
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cU)
	em = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(V))) = en
f:
	if j != d {
		j = j + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cW = ca
P:
	cX = cW
	goto q
E:
	if P == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, P)
	goto e
M:
	cV = int32(uint32(b3) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cV)
	goto f
H:
	if 16 < uint32(f) {
		goto Q
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	eb = *(*int64)(unsafe.Add(a, uint32(A)))
	s = ea ^ eb
	aM = 56
	aN = 65280
	aO = 40
	aP = 16711680
	aQ = 24
	aR = 4278190080
	aS = 8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ec ^ ed
	J = (s<<(uint(aM)%64) | s&aN<<(uint(aO)%64) | (s&aP<<(uint(aQ)%64) | s&aR<<(uint(aS)%64)) | (int64(uint64(s)>>(uint(aS)%64))&aR | int64(uint64(s)>>(uint(aQ)%64))&aP | (int64(uint64(s)>>(uint(aO)%64))&aN | int64(uint64(s)>>(uint(aM)%64))))) * (t ^ -1)
	ee = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(J<<(uint(aM)%64)|J&aN<<(uint(aO)%64)|(J&aP<<(uint(aQ)%64)|J&aR<<(uint(aS)%64))|(int64(uint64(J)>>(uint(aS)%64))&aR|int64(uint64(J)>>(uint(aQ)%64))&aP|(int64(uint64(J)>>(uint(aO)%64))&aN|int64(uint64(J)>>(uint(aM)%64))))^(ee+b8)^(t<<(uint(aM)%64)|t&aN<<(uint(aO)%64)|(t&aP<<(uint(aQ)%64)|t&aR<<(uint(aS)%64))|(int64(uint64(t)>>(uint(aS)%64))&aR|int64(uint64(t)>>(uint(aQ)%64))&aP|(int64(uint64(t)>>(uint(aO)%64))&aN|int64(uint64(t)>>(uint(aM)%64)))))*s, int64(23))
	goto g
I:
	cK = A + f
	if !(3 < uint32(f)) {
		d5 = int64(*(*uint8)(unsafe.Add(a, uint32(cK+-1))))
		d6 = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bG = d6
		bH = d5
		goto c
	}
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(cK+-4))))
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bG = d8
	bH = d7
	goto c
Q:
	dm = *(*int64)(unsafe.Add(a, uint32(b)))
	cL = A + f + -16
	ef = *(*int64)(unsafe.Add(a, uint32(cL)))
	u = dm ^ ef
	aT = 56
	aU = 65280
	aV = 40
	aW = 16711680
	aX = 24
	aY = 4278190080
	aZ = 8
	dn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eg = *(*int64)(unsafe.Add(a, uint32(cL)+8))
	v = dn ^ eg
	K = (u<<(uint(aT)%64) | u&aU<<(uint(aV)%64) | (u&aW<<(uint(aX)%64) | u&aY<<(uint(aZ)%64)) | (int64(uint64(u)>>(uint(aZ)%64))&aY | int64(uint64(u)>>(uint(aX)%64))&aW | (int64(uint64(u)>>(uint(aV)%64))&aU | int64(uint64(u)>>(uint(aT)%64))))) * (v ^ -1)
	do = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = A
	cM = f
	dp = base.I64_rotl(K<<(uint(aT)%64)|K&aU<<(uint(aV)%64)|(K&aW<<(uint(aX)%64)|K&aY<<(uint(aZ)%64))|(int64(uint64(K)>>(uint(aZ)%64))&aY|int64(uint64(K)>>(uint(aX)%64))&aW|(int64(uint64(K)>>(uint(aV)%64))&aU|int64(uint64(K)>>(uint(aT)%64))))^(do+b8)^(v<<(uint(aT)%64)|v&aU<<(uint(aV)%64)|(v&aW<<(uint(aX)%64)|v&aY<<(uint(aZ)%64))|(int64(uint64(v)>>(uint(aZ)%64))&aY|int64(uint64(v)>>(uint(aX)%64))&aW|(int64(uint64(v)>>(uint(aV)%64))&aU|int64(uint64(v)>>(uint(aT)%64)))))*u, int64(23))
R:
	eh = *(*int64)(unsafe.Add(a, uint32(bv)))
	w = dm ^ eh
	a0 = 56
	a1 = 65280
	a2 = 40
	a3 = 16711680
	a4 = 24
	a5 = 4278190080
	a6 = 8
	ei = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	x = dn ^ ei
	L = (w<<(uint(a0)%64) | w&a1<<(uint(a2)%64) | (w&a3<<(uint(a4)%64) | w&a5<<(uint(a6)%64)) | (int64(uint64(w)>>(uint(a6)%64))&a5 | int64(uint64(w)>>(uint(a4)%64))&a3 | (int64(uint64(w)>>(uint(a2)%64))&a1 | int64(uint64(w)>>(uint(a0)%64))))) * (x ^ -1)
	dq = base.I64_rotl(L<<(uint(a0)%64)|L&a1<<(uint(a2)%64)|(L&a3<<(uint(a4)%64)|L&a5<<(uint(a6)%64))|(int64(uint64(L)>>(uint(a6)%64))&a5|int64(uint64(L)>>(uint(a4)%64))&a3|(int64(uint64(L)>>(uint(a2)%64))&a1|int64(uint64(L)>>(uint(a0)%64))))^(dp+do)^(x<<(uint(a0)%64)|x&a1<<(uint(a2)%64)|(x&a3<<(uint(a4)%64)|x&a5<<(uint(a6)%64))|(int64(uint64(x)>>(uint(a6)%64))&a5|int64(uint64(x)>>(uint(a4)%64))&a3|(int64(uint64(x)>>(uint(a2)%64))&a1|int64(uint64(x)>>(uint(a0)%64)))))*w, int64(23))
	cN = 16
	cO = cM + -16
	if uint32(cN) < uint32(cO) {
		bv = bv + cN
		cM = cO
		dp = dq
		goto R
	}
	R = dq
	goto g
N:
	eo = *(*int64)(unsafe.Add(a, uint32(U)))
	ep = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(U))) = ep
	*(*int64)(unsafe.Add(a, uint32(V))) = eo
	eq = *(*int64)(unsafe.Add(a, uint32(U)+8))
	er = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = er
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = eq
	goto G
O:
	cW = d
	goto P
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, a1, b, a2, a3, ai, aj, ak, al, am, J, s, l, an, a4, a5 int32
	var a6, K, ao, L, ap, aq, ar, as, N, at, a7, a8, a9, O, B, ba int32
	var bb, au, C, P, av, bc, Q, bd, t, be, bf, bg, aw, ax, R, u int32
	var bh, bi, ay, bj, bk, az, aA, S, T, U, aB, aC, bl, V, o, n int32
	var aD, v, d, D, e, f, c, bm, bn, bo, W, p, X, Y, w, bp int32
	var bq, aE, aF, br, bs, bt, Z, q, bu, bv, aG, E, aa, aH, bw, ab int32
	var bx, x, by, bz, bA, aI, ac, aJ, y, bB, bC, bD, bE, aK, aL, bF int32
	var bG, ad, F, g, h, i, j, k, bH, aM, aN, aO, aP, aQ, aR, G int32
	var z, ae, H, A, I, aS, aT, aU, bI, bJ, af, aV, ag, aW, aX, aY int32
	var aZ, ah, a0 int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	r = 0
	a1 = m.G0
	b = a1 - 288
	m.G0 = b
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if a2 != 1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 == -2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	aj = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	am = 4
	J = b + 44
	s = b | am
	l = al
	an = r
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1891(m, b, a4+8, l2, l3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == 0 {
		goto s
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(K) {
		goto t
	}
	if K == 0 {
		goto a
	}
	ao = K
	L = J
u:
	Fn1268(m, L)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		L = L + 24
		goto u
	}
a:
	m.G0 = b + 288
	return
o:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk == -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	aA = 2
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aB == 0 {
		goto g
	}
	aC = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = b + 188
	o = b + 144 | aC
	n = bl
	aD = aB << (uint(aC) % 32)
	v = 0
	d = 2
	D = r
	e = r
	f = r
	c = r
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn1891(m, b+144, bn+8, l2, l3)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch bo + 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		goto A
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
B:
	if d == 2 {
		goto c
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	if 0 < bE {
		goto C
	}
	Fn224(m, c)
	a = m.M
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bJ == 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(af) {
		goto D
	}
	if af == 0 {
		goto a
	}
	aV = af
	ag = V
E:
	Fn1268(m, ag)
	a = m.M
	aW = aV + -1
	if aW != 0 {
		aV = aW
		ag = ag + 24
		goto E
	}
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	aj = ai
	goto q
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1977(m, l0, b+40, bj)
	a = m.M
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != -1 {
		goto F
	}
	O = 0
	B = an
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ba == 2 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bb + 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(C) < 5 {
		goto I
	}
	P = b + 44
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != C {
		Q = av
		goto J
	}
	Fn1976(m, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bc
J:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = bd + Q*24
	bP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bP
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
h:
	ay = l + 16
	if ay != al+ak<<(uint(am)%32) {
		l = ay
		an = B
		goto r
	}
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if ar == 0 {
		goto K
	}
	as = ar
	N = aq
L:
	Fn1268(m, N)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		N = N + 24
		goto L
	}
K:
	m.Env.Free(m, aq)
	a = m.M
	goto a
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	O = a9
	B = a8
	goto G
H:
	Fn1268(m, s)
	a = m.M
	goto h
I:
	if C != 4 {
		aw = C
		ax = J
		R = b + 140
		goto M
	}
	Fn1976(m, b+40)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = bf
	ax = bg
	R = J
M:
	u = ax + aw*24
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	bQ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bQ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	goto h
v:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	aA = az
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
g:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1977(m, l0, b+184, bI)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	if z == 2 {
		goto P
	}
	switch S {
	default:
	case 1:
		goto Q
	case 2:
		aT = A
		goto i
	}
j:
	if z&1 == 0 {
		goto R
	}
	if U != 0 {
		aU = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aU = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aU + H
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto c
e:
	aS = aD + -16
	if aS != 0 {
		n = n + 16
		aD = aS
		v = G
		d = z
		D = ae
		e = H
		f = A
		c = I
		goto x
	}
	goto O
k:
	Fn1261(m, b+144)
	a = m.M
	G = aM
	z = aN
	ae = aO
	H = aP
	A = aQ
	I = aR
	goto e
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bH < 1 {
		G = v
		z = g
		ae = h
		H = i
		A = j
		I = k
		goto e
	}
	aM = v
	aN = g
	aO = h
	aP = i
	aQ = j
	aR = k
	goto k
d:
	g = W
	h = w
	i = w
	j = Y
	k = p
	goto b
l:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	if 0 < bG {
		goto T
	}
	Fn224(m, p)
	a = m.M
	g = d
	h = w
	i = e
	j = f
	k = c
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto B
A:
	aM = base.B2i32(d == 2) | v
	aN = d
	aO = D
	aP = e
	aQ = f
	aR = c
	goto k
z:
	if d == 2 {
		goto V
	}
	Fn1268(m, o)
	a = m.M
	G = v
	z = d
	ae = D
	H = e
	A = f
	I = c
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if X != 2 {
		goto W
	}
	if W == 0 {
		goto U
	}
W:
	if X == 255 {
		goto X
	}
	Y = X
Y:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if W&d == 0 {
		goto m
	}
	if e == w {
		goto m
	}
	if uint32(e) < uint32(w) {
		goto n
	}
	goto l
X:
	Y = 0
	goto Y
n:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	if 0 < bq {
		goto Z
	}
	Fn224(m, c)
	a = m.M
	goto d
m:
	if uint32(Y) <= uint32(f&255) {
		goto l
	}
	goto n
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
V:
	br = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if br != -1 {
		goto aa
	}
	Z = 0
	q = D
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bu == 2 {
		goto ac
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bv + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(E) < 5 {
		goto ad
	}
	aa = b + 188
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH != E {
		ab = aH
		goto ae
	}
	Fn1976(m, b+184)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bw
ae:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	x = bx + ab*24
	bW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bW
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(n+8)))
	Z = bt
	q = bs
	goto ab
ac:
	Fn1268(m, o)
	a = m.M
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
ad:
	if E != 4 {
		aI = E
		ac = b + 284
		aJ = V
		goto af
	}
	Fn1976(m, b+184)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aI = bz
	ac = V
	aJ = bA
af:
	y = aJ + aI*24
	bB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bB
	bX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC + 1
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		g = d
		h = ad
		i = e
		j = f
		k = c
		goto b
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		g = d
		h = F
		i = e
		j = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = d
	h = F
	i = e
	j = f
	k = c
	goto b
P:
	if G&1 != 0 {
		goto N
	}
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aT)
	goto j
Q:
	if A&255 != 0 {
		goto j
	}
	aT = 0
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aY = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	ah = aX
ah:
	Fn1268(m, ah)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		ah = ah + 24
		goto ah
	}
ag:
	m.Env.Free(m, aX)
	a = m.M
	goto a
}
func Fn1904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, b, al, u, v, l, w, am, an, x, f, g, y, ao, z, A int32
	var ap, B, C, aq, n, ar, o, as, D, at, E, au, F, av, h, aw int32
	var i, j, p, G, H, q, c, I, J, ax, ay, az, aA, K, L, r int32
	var d, N, O, aB, aC, aD, aE, P, Q, s, e, R, S, aF, aG, aH int32
	var aI, T, U, aJ, aK, aL, aM, aN, aO, aP, aQ, V, W, aR, X, aS int32
	var aT, aU, aV, k, aW, aX, aY, aZ, Y, Z, aa int32
	var a0, a1, a2, a3, t, a4, a5, a6, a7, a8, a9, ba, bb, ab, bc, bd int64
	var be, ac, bf, bg, bh, ad, bi, bj, bk, ae, bl, bm, bn, af, ag, ah int64
	var ai, aj, bo, bp, bq, br int64
	ak = m.G0
	b = ak - 176
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if u == 2 {
		goto i
	}
	v = u
j:
	Fn1814(m, b+96, l2, v&3)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == -1 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
a:
	m.G0 = b + 176
	return
i:
	v = al
	goto j
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch an {
	default:
	case 1:
		goto l
	case 2:
		x = l
		goto d
	}
e:
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1815(m, b+24, b+104)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == -1 {
		goto m
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a7
	ao = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
f:
	if g < 0 {
		goto n
	}
	Y = 2
o:
	switch Y {
	case 0, 1:
		goto a
	case 2:
		goto p
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(x)
	goto e
l:
	if l&255 != 0 {
		goto e
	}
	x = 0
	goto d
m:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == -2 {
		goto g
	}
	A = b + 136
	Fn2006(m, A, b+8, l1)
	a = m.M
	ap = m.G1
	B = Fn1722(m, A, ap+206424)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if B&255 != 0 {
		goto q
	}
	if C < 1 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, aq)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == -2 {
		goto r
	}
	ar = Fn1722(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(ar) {
		goto s
	}
r:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o == -2 {
		goto t
	}
	as = Fn1722(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(as) {
		goto u
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if D == -2 {
		goto v
	}
	at = Fn1722(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(at) < 0 {
		goto w
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if E == -2 {
		goto x
	}
	au = Fn1722(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(au) < 1 {
		goto y
	}
x:
	if g < 0 {
		goto z
	}
	F = 2
A:
	switch F {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		k = f
		goto c
	}
	aV = Fn536(m, t)
	a = m.M
	k = aV
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aW < 1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aX)
	a = m.M
	goto a
b:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY < 1 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aZ)
	a = m.M
	goto f
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = aj
	bo = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ai
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ah
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ag
	br = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = br
	aS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT < X {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aU)
	a = m.M
	goto a
y:
	if E == -1 {
		goto I
	}
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn2007(m, b+136, aN, aO)
	a = m.M
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = aP
	W = aQ
	af = bl<<32 | bm
J:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, b+136, aR)
	a = m.M
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn459(m, b+136, b+64)
	a = m.M
	if g == 0 {
		goto K
	}
	m.Env.Free(m, f)
	a = m.M
K:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aL != 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	k = aM
	goto c
B:
	aK = Fn2008(m, t)
	a = m.M
	k = aK
	goto c
w:
	if D == -1 {
		goto L
	}
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn2007(m, b+136, aF, aG)
	a = m.M
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	T = aH
	U = aI
	ae = bi<<32 | bj
M:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1267(m, l0, b+136, aJ)
	a = m.M
	goto b
u:
	if o == -1 {
		goto N
	}
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2007(m, b+136, aB, aC)
	a = m.M
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = aD
	Q = aE
	ad = bf<<32 | bg
O:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
P:
	S = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
s:
	if n == -1 {
		goto Q
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2007(m, b+136, ax, ay)
	a = m.M
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	K = az
	L = aA
	ac = bc<<32 | bd
R:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
S:
	O = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if C < 1 {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, av)
	a = m.M
T:
	if z == -1 {
		goto U
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto V
	}
	p = 4
h:
	G = h
	H = p
	ab = ba<<32 | base.I64_extend_i32_u(h)
W:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
X:
	J = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	F = g ^ -2147483648
	goto A
U:
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	G = -2147483648
	H = B
	ab = bb
	goto W
V:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = Fn252(m, i, 4)
	a = m.M
	if j == 0 {
		goto G
	}
	if i == 0 {
		p = j
		goto h
	}
	base.MemoryCopy(m, j, aw, i)
	p = j
	goto h
Q:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	K = n
	L = -2147483648
	ac = be
	goto R
N:
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	P = o
	Q = -2147483648
	ad = bh
	goto O
L:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	T = l1
	U = -2147483648
	ae = bk
	goto M
I:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	V = l1
	W = -2147483648
	af = bn
	goto J
p:
	if g == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
	goto a
n:
	Y = g ^ -2147483648
	goto o
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dt, b, S, bq, d, P, b9, ca, bN, cb, cc, T, i, du, dv, bc int32
	var bO, cd, bP, ce, cf, cg, ch, bQ, bR, ci, cj, ck, cl, e, z, cm int32
	var cn, br, co, cp, cq, cr, bS, cs, bT, bU, ct, cu, dw, bs, cv, bV int32
	var cw, cx, cy, bW, cz, c, cA, bX, bY, cB, bZ, cC, cD, cE, cF, cG int32
	var j, b0, dx, cH, cI, b1, f, A, cJ, cK, bt, cL, cM, cN, b2, bd int32
	var cO, b3, b4, cP, cQ, dy, be, cR, dz, cS, b5, cT, cU, cV, cW, bf int32
	var cX, dA, B, dB int32
	var dC, dD, dE, dF, cY, b6, dG, cZ, c0, bu, b7, c1, c2, dH, dI, dJ int64
	var dK, bv, bw, bg, bh, U, V, W, X, Y, Z, aa, bi, bj, C, dL int64
	var dM, dN, k, ab, ac, ad, ae, af, ag, ah, dO, dP, l, D, dQ, c3 int64
	var dR, n, ai, aj, ak, al, am, an, ao, c4, dS, o, E, c5, c6, dT int64
	var p, ap, aq, ar, as, at, au, av, dU, q, F, c7, Q, bk, bx, by int64
	var bz, bA, bB, bC, bD, G, r, aw, ax, ay, az, aA, aB, aC, g, H int64
	var dV, c8, dW, c9, da, dX, dY, db, dc, dd, de, df, dg, dh, dZ, d0 int64
	var d1, d2, di, b8, dj, dk, d3, d4, d5, d6, bE, bF, bl, bm, aD, aE int64
	var aF, aG, aH, aI, aJ, bn, bo, I, d7, d8, d9, s, aK, aL, aM, aN int64
	var aO, aP, aQ, ea, eb, t, J, ec, dl, ed, u, aR, aS, aT, aU, aV int64
	var aW, aX, dm, ee, v, K, dn, do, ef, w, aY, aZ, a0, a1, a2, a3 int64
	var a4, eg, x, L, dp, R, bp, bG, bH, bI, bJ, bK, bL, bM, N, y int64
	var a5, a6, a7, a8, a9, ba, bb, h, O, eh, dq, ei, dr, ds, ej, ek int64
	var el, em int64
	dt = m.G0
	b = dt - 32
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bq = S + l1
	if uint32(bq) < uint32(S) {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = d + 1
	b9 = int32(uint32(P) >> 3)
	ca = b9 * 7
	if uint32(d) < 8 {
		goto i
	}
	bN = ca
j:
	if uint32(bq) <= uint32(int32(uint32(bN)>>1)) {
		goto k
	}
	cb = bN + 1
	if uint32(cb) < uint32(bq) {
		goto l
	}
	cc = cb
m:
	Fn293(m, b, 8, cc)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		bf = T
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != 0 {
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = dv
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = du - S
	bW = -1
	if d == 0 {
		bf = bW
		goto a
	}
	cz = (d<<3 + 15) & -8
	if d+cz == -9 {
		bf = bW
		goto a
	}
	m.Env.Free(m, cy-cz)
	a = m.M
	bf = bW
a:
	m.G0 = b + 32
	return bf
h:
	cX = m.G1
	dA = m.G0
	B = dA - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cX + 86859
	dB = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cX + 523016
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2772(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if P != 0 {
		goto p
	}
	cW = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cW - S
	bf = -1
	goto a
i:
	bN = d
	goto j
l:
	cc = bq
	goto m
n:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = *(*int64)(unsafe.Add(a, uint32(bc)))
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = 0
	cd = S
	bP = bc
	b6 = (dC ^ -1) & -9187201950435737472
r:
	if b6 != 0 {
		bR = bO
		ci = bP
		bu = b6
		goto s
	}
	ce = bO
	cf = bP
t:
	cg = 8
	ch = ce + cg
	bQ = cf + cg
	dG = *(*int64)(unsafe.Add(a, uint32(bQ)))
	cZ = -9187201950435737472
	c0 = dG & cZ
	if c0 == cZ {
		ce = ch
		cf = bQ
		goto t
	}
	bR = ch
	ci = bQ
	bu = c0 ^ -9187201950435737472
s:
	cj = 3
	ck = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bu)))>>(uint(cj)%32)) + bR
	cl = bc - ck<<(uint(cj)%32)
	e = *(*int32)(unsafe.Add(a, uint32(cl+-4)))
	z = *(*int32)(unsafe.Add(a, uint32(cl+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dD
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	b7 = (cY + base.I64_extend_i32_u(e)) * 6364136223846793005
	if 8 < uint32(e) {
		goto u
	}
	if 1 < uint32(e) {
		goto v
	}
	c1 = 0
	if e != 1 {
		bv = c1
		bw = c1
		goto b
	}
	c2 = int64(*(*uint8)(unsafe.Add(a, uint32(z))))
	bv = c2
	bw = c2
b:
	bg = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = bg ^ bv
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bj = bi ^ bw
	C = (bh<<(uint(U)%64) | bh&V<<(uint(W)%64) | (bh&X<<(uint(Y)%64) | bh&Z<<(uint(aa)%64)) | (int64(uint64(bg)>>(uint(aa)%64))&Z | int64(uint64(bg)>>(uint(Y)%64))&X | (int64(uint64(bg)>>(uint(W)%64))&V | int64(uint64(bg)>>(uint(U)%64))))) * (bj ^ -1)
	dL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(C<<(uint(U)%64)|C&V<<(uint(W)%64)|(C&X<<(uint(Y)%64)|C&Z<<(uint(aa)%64))|(int64(uint64(C)>>(uint(aa)%64))&Z|int64(uint64(C)>>(uint(Y)%64))&X|(int64(uint64(C)>>(uint(W)%64))&V|int64(uint64(C)>>(uint(U)%64))))^(dL+b7)^(bj<<(uint(U)%64)|bj&V<<(uint(W)%64)|(bj&X<<(uint(Y)%64)|bj&Z<<(uint(aa)%64))|(int64(uint64(bi)>>(uint(aa)%64))&Z|int64(uint64(bi)>>(uint(Y)%64))&X|(int64(uint64(bi)>>(uint(W)%64))&V|int64(uint64(bi)>>(uint(U)%64)))))*bh, int64(23))
d:
	bk = Q ^ 255
	bx = 56
	by = 65280
	bz = 40
	bA = 16711680
	bB = 24
	bC = 4278190080
	bD = 8
	G = (bk<<(uint(bx)%64) | bk&by<<(uint(bz)%64) | (bk&bA<<(uint(bB)%64) | bk&bC<<(uint(bD)%64)) | (int64(uint64(Q)>>(uint(bD)%64))&bC | int64(uint64(Q)>>(uint(bB)%64))&bA | (int64(uint64(Q)>>(uint(bz)%64))&by | int64(uint64(Q)>>(uint(bx)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G<<(uint(bx)%64) | G&by<<(uint(bz)%64) | (G&bA<<(uint(bB)%64) | G&bC<<(uint(bD)%64)) | (int64(uint64(G)>>(uint(bD)%64))&bC | int64(uint64(G)>>(uint(bB)%64))&bA | (int64(uint64(G)>>(uint(bz)%64))&by | int64(uint64(G)>>(uint(bx)%64)))) ^ bk*3278503208170049880
	r = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = (g<<(uint(aw)%64) | g&ax<<(uint(ay)%64) | (g&az<<(uint(aA)%64) | g&aB<<(uint(aC)%64)) | (int64(uint64(g)>>(uint(aC)%64))&aB | int64(uint64(g)>>(uint(aA)%64))&az | (int64(uint64(g)>>(uint(ay)%64))&ax | int64(uint64(g)>>(uint(aw)%64))))) * (r ^ -1)
	cr = base.I32_wrap_i64(base.I64_rotl((r<<(uint(aw)%64)|r&ax<<(uint(ay)%64)|(r&az<<(uint(aA)%64)|r&aB<<(uint(aC)%64))|(int64(uint64(r)>>(uint(aC)%64))&aB|int64(uint64(r)>>(uint(aA)%64))&az|(int64(uint64(r)>>(uint(ay)%64))&ax|int64(uint64(r)>>(uint(aw)%64)))))*g^(H<<(uint(aw)%64)|H&ax<<(uint(ay)%64)|(H&az<<(uint(aA)%64)|H&aB<<(uint(aC)%64))|(int64(uint64(H)>>(uint(aC)%64))&aB|int64(uint64(H)>>(uint(aA)%64))&az|(int64(uint64(H)>>(uint(ay)%64))&ax|int64(uint64(H)>>(uint(aw)%64))))), g))
	bS = T & cr
	dV = *(*int64)(unsafe.Add(a, uint32(i+bS)))
	c8 = dV & -9187201950435737472
	if c8 != 0 {
		da = c8
		ct = bS
		goto w
	}
	cs = bS
	bT = 8
x:
	bU = (cs + bT) & T
	dW = *(*int64)(unsafe.Add(a, uint32(i+bU)))
	c9 = dW & -9187201950435737472
	if c9 == 0 {
		cs = bU
		bT = bT + 8
		goto x
	}
	da = c9
	ct = bU
w:
	cu = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(da)))>>3) + ct) & T
	dw = int32(*(*int8)(unsafe.Add(a, uint32(i+cu))))
	if dw < 0 {
		bs = cu
		goto y
	}
	dX = *(*int64)(unsafe.Add(a, uint32(i)))
	bs = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dX&-9187201950435737472))) >> 3)
y:
	cv = int32(uint32(cr) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(i+bs))) = uint8(cv)
	*(*uint8)(unsafe.Add(a, uint32(i+(bs+-8)&T+8))) = uint8(cv)
	bV = -1
	cw = 3
	dY = *(*int64)(unsafe.Add(a, uint32(bc+(ck^bV)<<(uint(cw)%32))))
	*(*int64)(unsafe.Add(a, uint32(i+(bs^bV)<<(uint(cw)%32)))) = dY
	cx = cd + bV
	if cx != 0 {
		bO = bR
		cd = cx
		bP = ci
		b6 = (bu + -1) & bu
		goto r
	}
	cy = bc
	goto o
u:
	if 16 < uint32(e) {
		goto z
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)))
	dN = *(*int64)(unsafe.Add(a, uint32(z)))
	k = dM ^ dN
	ab = 56
	ac = 65280
	ad = 40
	ae = 16711680
	af = 24
	ag = 4278190080
	ah = 8
	dO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dP = *(*int64)(unsafe.Add(a, uint32(z+e+-8)))
	l = dO ^ dP
	D = (k<<(uint(ab)%64) | k&ac<<(uint(ad)%64) | (k&ae<<(uint(af)%64) | k&ag<<(uint(ah)%64)) | (int64(uint64(k)>>(uint(ah)%64))&ag | int64(uint64(k)>>(uint(af)%64))&ae | (int64(uint64(k)>>(uint(ad)%64))&ac | int64(uint64(k)>>(uint(ab)%64))))) * (l ^ -1)
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = base.I64_rotl(D<<(uint(ab)%64)|D&ac<<(uint(ad)%64)|(D&ae<<(uint(af)%64)|D&ag<<(uint(ah)%64))|(int64(uint64(D)>>(uint(ah)%64))&ag|int64(uint64(D)>>(uint(af)%64))&ae|(int64(uint64(D)>>(uint(ad)%64))&ac|int64(uint64(D)>>(uint(ab)%64))))^(dQ+b7)^(l<<(uint(ab)%64)|l&ac<<(uint(ad)%64)|(l&ae<<(uint(af)%64)|l&ag<<(uint(ah)%64))|(int64(uint64(l)>>(uint(ah)%64))&ag|int64(uint64(l)>>(uint(af)%64))&ae|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64)))))*k, int64(23))
	goto d
v:
	cm = z + e
	if !(3 < uint32(e)) {
		dH = int64(*(*uint8)(unsafe.Add(a, uint32(cm+-1))))
		dI = int64(*(*uint16)(unsafe.Add(a, uint32(z))))
		bv = dI
		bw = dH
		goto b
	}
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(cm+-4))))
	dK = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	bv = dK
	bw = dJ
	goto b
z:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)))
	cn = z + e + -16
	dR = *(*int64)(unsafe.Add(a, uint32(cn)))
	n = c3 ^ dR
	ai = 56
	aj = 65280
	ak = 40
	al = 16711680
	am = 24
	an = 4278190080
	ao = 8
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dS = *(*int64)(unsafe.Add(a, uint32(cn)+8))
	o = c4 ^ dS
	E = (n<<(uint(ai)%64) | n&aj<<(uint(ak)%64) | (n&al<<(uint(am)%64) | n&an<<(uint(ao)%64)) | (int64(uint64(n)>>(uint(ao)%64))&an | int64(uint64(n)>>(uint(am)%64))&al | (int64(uint64(n)>>(uint(ak)%64))&aj | int64(uint64(n)>>(uint(ai)%64))))) * (o ^ -1)
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	br = z
	co = e
	c6 = base.I64_rotl(E<<(uint(ai)%64)|E&aj<<(uint(ak)%64)|(E&al<<(uint(am)%64)|E&an<<(uint(ao)%64))|(int64(uint64(E)>>(uint(ao)%64))&an|int64(uint64(E)>>(uint(am)%64))&al|(int64(uint64(E)>>(uint(ak)%64))&aj|int64(uint64(E)>>(uint(ai)%64))))^(c5+b7)^(o<<(uint(ai)%64)|o&aj<<(uint(ak)%64)|(o&al<<(uint(am)%64)|o&an<<(uint(ao)%64))|(int64(uint64(o)>>(uint(ao)%64))&an|int64(uint64(o)>>(uint(am)%64))&al|(int64(uint64(o)>>(uint(ak)%64))&aj|int64(uint64(o)>>(uint(ai)%64)))))*n, int64(23))
A:
	dT = *(*int64)(unsafe.Add(a, uint32(br)))
	p = c3 ^ dT
	ap = 56
	aq = 65280
	ar = 40
	as = 16711680
	at = 24
	au = 4278190080
	av = 8
	dU = *(*int64)(unsafe.Add(a, uint32(br)+8))
	q = c4 ^ dU
	F = (p<<(uint(ap)%64) | p&aq<<(uint(ar)%64) | (p&as<<(uint(at)%64) | p&au<<(uint(av)%64)) | (int64(uint64(p)>>(uint(av)%64))&au | int64(uint64(p)>>(uint(at)%64))&as | (int64(uint64(p)>>(uint(ar)%64))&aq | int64(uint64(p)>>(uint(ap)%64))))) * (q ^ -1)
	c7 = base.I64_rotl(F<<(uint(ap)%64)|F&aq<<(uint(ar)%64)|(F&as<<(uint(at)%64)|F&au<<(uint(av)%64))|(int64(uint64(F)>>(uint(av)%64))&au|int64(uint64(F)>>(uint(at)%64))&as|(int64(uint64(F)>>(uint(ar)%64))&aq|int64(uint64(F)>>(uint(ap)%64))))^(c6+c5)^(q<<(uint(ap)%64)|q&aq<<(uint(ar)%64)|(q&as<<(uint(at)%64)|q&au<<(uint(av)%64))|(int64(uint64(q)>>(uint(av)%64))&au|int64(uint64(q)>>(uint(at)%64))&as|(int64(uint64(q)>>(uint(ar)%64))&aq|int64(uint64(q)>>(uint(ap)%64)))))*p, int64(23))
	cp = 16
	cq = co + -16
	if uint32(cp) < uint32(cq) {
		br = br + cp
		co = cq
		c6 = c7
		goto A
	}
	Q = c7
	goto d
p:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = 0
	bX = b9 + base.B2i32(P&7 != cA)
	if bX == 1 {
		cF = cA
		goto B
	}
	bY = 0
	cB = bX & 1073741822
C:
	bZ = c + bY
	db = *(*int64)(unsafe.Add(a, uint32(bZ)))
	dc = -1
	dd = 7
	de = 72340172838076673
	df = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(bZ))) = int64(uint64(db^dc)>>(uint(dd)%64))&de + (db | df)
	cC = bZ + 8
	dg = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = int64(uint64(dg^dc)>>(uint(dd)%64))&de + (dg | df)
	cD = bY + 16
	cE = cB + -2
	if cE != 0 {
		bY = cD
		cB = cE
		goto C
	}
	if bX&1 == 0 {
		goto D
	}
	cF = cD
B:
	cG = c + cF
	dh = *(*int64)(unsafe.Add(a, uint32(cG)))
	*(*int64)(unsafe.Add(a, uint32(cG))) = int64(uint64(dh^-1)>>7)&72340172838076673 + (dh | 9187201950435737471)
D:
	if uint32(P) < 8 {
		goto E
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = dZ
e:
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = 0
F:
	b0 = c + j
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if dx != 128 {
		goto f
	}
	cH = 3
	cI = c - j<<(uint(cH)%32)
	b1 = c + (j^-1)<<(uint(cH)%32)
G:
	f = *(*int32)(unsafe.Add(a, uint32(cI+-4)))
	A = *(*int32)(unsafe.Add(a, uint32(cI+-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	b8 = (di + base.I64_extend_i32_u(f)) * 6364136223846793005
	if 8 < uint32(f) {
		goto H
	}
	if 1 < uint32(f) {
		goto I
	}
	dj = 0
	if f != 1 {
		bE = dj
		bF = dj
		goto c
	}
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(A))))
	bE = dk
	bF = dk
c:
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	bm = bl ^ bE
	aD = 56
	aE = 65280
	aF = 40
	aG = 16711680
	aH = 24
	aI = 4278190080
	aJ = 8
	bn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bo = bn ^ bF
	I = (bm<<(uint(aD)%64) | bm&aE<<(uint(aF)%64) | (bm&aG<<(uint(aH)%64) | bm&aI<<(uint(aJ)%64)) | (int64(uint64(bl)>>(uint(aJ)%64))&aI | int64(uint64(bl)>>(uint(aH)%64))&aG | (int64(uint64(bl)>>(uint(aF)%64))&aE | int64(uint64(bl)>>(uint(aD)%64))))) * (bo ^ -1)
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(I<<(uint(aD)%64)|I&aE<<(uint(aF)%64)|(I&aG<<(uint(aH)%64)|I&aI<<(uint(aJ)%64))|(int64(uint64(I)>>(uint(aJ)%64))&aI|int64(uint64(I)>>(uint(aH)%64))&aG|(int64(uint64(I)>>(uint(aF)%64))&aE|int64(uint64(I)>>(uint(aD)%64))))^(d7+b8)^(bo<<(uint(aD)%64)|bo&aE<<(uint(aF)%64)|(bo&aG<<(uint(aH)%64)|bo&aI<<(uint(aJ)%64))|(int64(uint64(bn)>>(uint(aJ)%64))&aI|int64(uint64(bn)>>(uint(aH)%64))&aG|(int64(uint64(bn)>>(uint(aF)%64))&aE|int64(uint64(bn)>>(uint(aD)%64)))))*bm, int64(23))
g:
	bp = R ^ 255
	bG = 56
	bH = 65280
	bI = 40
	bJ = 16711680
	bK = 24
	bL = 4278190080
	bM = 8
	N = (bp<<(uint(bG)%64) | bp&bH<<(uint(bI)%64) | (bp&bJ<<(uint(bK)%64) | bp&bL<<(uint(bM)%64)) | (int64(uint64(R)>>(uint(bM)%64))&bL | int64(uint64(R)>>(uint(bK)%64))&bJ | (int64(uint64(R)>>(uint(bI)%64))&bH | int64(uint64(R)>>(uint(bG)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N<<(uint(bG)%64) | N&bH<<(uint(bI)%64) | (N&bJ<<(uint(bK)%64) | N&bL<<(uint(bM)%64)) | (int64(uint64(N)>>(uint(bM)%64))&bL | int64(uint64(N)>>(uint(bK)%64))&bJ | (int64(uint64(N)>>(uint(bI)%64))&bH | int64(uint64(N)>>(uint(bG)%64)))) ^ bp*3278503208170049880
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a5 = 56
	a6 = 65280
	a7 = 40
	a8 = 16711680
	a9 = 24
	ba = 4278190080
	bb = 8
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	O = (h<<(uint(a5)%64) | h&a6<<(uint(a7)%64) | (h&a8<<(uint(a9)%64) | h&ba<<(uint(bb)%64)) | (int64(uint64(h)>>(uint(bb)%64))&ba | int64(uint64(h)>>(uint(a9)%64))&a8 | (int64(uint64(h)>>(uint(a7)%64))&a6 | int64(uint64(h)>>(uint(a5)%64))))) * (y ^ -1)
	b2 = base.I32_wrap_i64(base.I64_rotl((y<<(uint(a5)%64)|y&a6<<(uint(a7)%64)|(y&a8<<(uint(a9)%64)|y&ba<<(uint(bb)%64))|(int64(uint64(y)>>(uint(bb)%64))&ba|int64(uint64(y)>>(uint(a9)%64))&a8|(int64(uint64(y)>>(uint(a7)%64))&a6|int64(uint64(y)>>(uint(a5)%64)))))*h^(O<<(uint(a5)%64)|O&a6<<(uint(a7)%64)|(O&a8<<(uint(a9)%64)|O&ba<<(uint(bb)%64))|(int64(uint64(O)>>(uint(bb)%64))&ba|int64(uint64(O)>>(uint(a9)%64))&a8|(int64(uint64(O)>>(uint(a7)%64))&a6|int64(uint64(O)>>(uint(a5)%64))))), h))
	bd = d & b2
	eh = *(*int64)(unsafe.Add(a, uint32(c+bd)))
	dq = eh & -9187201950435737472
	if dq != 0 {
		cP = bd
		ds = dq
		goto J
	}
	cO = bd
	b3 = 8
K:
	b4 = (cO + b3) & d
	ei = *(*int64)(unsafe.Add(a, uint32(c+b4)))
	dr = ei & -9187201950435737472
	if dr == 0 {
		cO = b4
		b3 = b3 + 8
		goto K
	}
	cP = b4
	ds = dr
J:
	cQ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ds)))>>3) + cP) & d
	dy = int32(*(*int8)(unsafe.Add(a, uint32(c+cQ))))
	if dy < 0 {
		be = cQ
		goto L
	}
	ej = *(*int64)(unsafe.Add(a, uint32(c)))
	be = int32(uint32(base.I32_wrap_i64(base.I64_ctz(ej&-9187201950435737472))) >> 3)
L:
	if uint32((be-bd^(j-bd))&d) < 8 {
		goto M
	}
	cR = c + be
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = int32(uint32(b2) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(c+(be+-8)&d+8))) = uint8(cS)
	b5 = c + (be^-1)<<3
	if dz != 255 {
		goto N
	}
	cT = 255
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cT)
	ek = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = ek
f:
	if j != d {
		j = j + 1
		goto F
	}
	if uint32(d) < 8 {
		goto O
	}
	cV = ca
P:
	cW = cV
	goto q
E:
	if P == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, c, P)
	goto e
M:
	cU = int32(uint32(b2) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(c+d&(j+-8)+8))) = uint8(cU)
	goto f
H:
	if 16 < uint32(f) {
		goto Q
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	d9 = *(*int64)(unsafe.Add(a, uint32(A)))
	s = d8 ^ d9
	aK = 56
	aL = 65280
	aM = 40
	aN = 16711680
	aO = 24
	aP = 4278190080
	aQ = 8
	ea = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(A+f+-8)))
	t = ea ^ eb
	J = (s<<(uint(aK)%64) | s&aL<<(uint(aM)%64) | (s&aN<<(uint(aO)%64) | s&aP<<(uint(aQ)%64)) | (int64(uint64(s)>>(uint(aQ)%64))&aP | int64(uint64(s)>>(uint(aO)%64))&aN | (int64(uint64(s)>>(uint(aM)%64))&aL | int64(uint64(s)>>(uint(aK)%64))))) * (t ^ -1)
	ec = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = base.I64_rotl(J<<(uint(aK)%64)|J&aL<<(uint(aM)%64)|(J&aN<<(uint(aO)%64)|J&aP<<(uint(aQ)%64))|(int64(uint64(J)>>(uint(aQ)%64))&aP|int64(uint64(J)>>(uint(aO)%64))&aN|(int64(uint64(J)>>(uint(aM)%64))&aL|int64(uint64(J)>>(uint(aK)%64))))^(ec+b8)^(t<<(uint(aK)%64)|t&aL<<(uint(aM)%64)|(t&aN<<(uint(aO)%64)|t&aP<<(uint(aQ)%64))|(int64(uint64(t)>>(uint(aQ)%64))&aP|int64(uint64(t)>>(uint(aO)%64))&aN|(int64(uint64(t)>>(uint(aM)%64))&aL|int64(uint64(t)>>(uint(aK)%64)))))*s, int64(23))
	goto g
I:
	cJ = A + f
	if !(3 < uint32(f)) {
		d3 = int64(*(*uint8)(unsafe.Add(a, uint32(cJ+-1))))
		d4 = int64(*(*uint16)(unsafe.Add(a, uint32(A))))
		bE = d4
		bF = d3
		goto c
	}
	d5 = int64(*(*uint32)(unsafe.Add(a, uint32(cJ+-4))))
	d6 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bE = d6
	bF = d5
	goto c
Q:
	dl = *(*int64)(unsafe.Add(a, uint32(b)))
	cK = A + f + -16
	ed = *(*int64)(unsafe.Add(a, uint32(cK)))
	u = dl ^ ed
	aR = 56
	aS = 65280
	aT = 40
	aU = 16711680
	aV = 24
	aW = 4278190080
	aX = 8
	dm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ee = *(*int64)(unsafe.Add(a, uint32(cK)+8))
	v = dm ^ ee
	K = (u<<(uint(aR)%64) | u&aS<<(uint(aT)%64) | (u&aU<<(uint(aV)%64) | u&aW<<(uint(aX)%64)) | (int64(uint64(u)>>(uint(aX)%64))&aW | int64(uint64(u)>>(uint(aV)%64))&aU | (int64(uint64(u)>>(uint(aT)%64))&aS | int64(uint64(u)>>(uint(aR)%64))))) * (v ^ -1)
	dn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bt = A
	cL = f
	do = base.I64_rotl(K<<(uint(aR)%64)|K&aS<<(uint(aT)%64)|(K&aU<<(uint(aV)%64)|K&aW<<(uint(aX)%64))|(int64(uint64(K)>>(uint(aX)%64))&aW|int64(uint64(K)>>(uint(aV)%64))&aU|(int64(uint64(K)>>(uint(aT)%64))&aS|int64(uint64(K)>>(uint(aR)%64))))^(dn+b8)^(v<<(uint(aR)%64)|v&aS<<(uint(aT)%64)|(v&aU<<(uint(aV)%64)|v&aW<<(uint(aX)%64))|(int64(uint64(v)>>(uint(aX)%64))&aW|int64(uint64(v)>>(uint(aV)%64))&aU|(int64(uint64(v)>>(uint(aT)%64))&aS|int64(uint64(v)>>(uint(aR)%64)))))*u, int64(23))
R:
	ef = *(*int64)(unsafe.Add(a, uint32(bt)))
	w = dl ^ ef
	aY = 56
	aZ = 65280
	a0 = 40
	a1 = 16711680
	a2 = 24
	a3 = 4278190080
	a4 = 8
	eg = *(*int64)(unsafe.Add(a, uint32(bt)+8))
	x = dm ^ eg
	L = (w<<(uint(aY)%64) | w&aZ<<(uint(a0)%64) | (w&a1<<(uint(a2)%64) | w&a3<<(uint(a4)%64)) | (int64(uint64(w)>>(uint(a4)%64))&a3 | int64(uint64(w)>>(uint(a2)%64))&a1 | (int64(uint64(w)>>(uint(a0)%64))&aZ | int64(uint64(w)>>(uint(aY)%64))))) * (x ^ -1)
	dp = base.I64_rotl(L<<(uint(aY)%64)|L&aZ<<(uint(a0)%64)|(L&a1<<(uint(a2)%64)|L&a3<<(uint(a4)%64))|(int64(uint64(L)>>(uint(a4)%64))&a3|int64(uint64(L)>>(uint(a2)%64))&a1|(int64(uint64(L)>>(uint(a0)%64))&aZ|int64(uint64(L)>>(uint(aY)%64))))^(do+dn)^(x<<(uint(aY)%64)|x&aZ<<(uint(a0)%64)|(x&a1<<(uint(a2)%64)|x&a3<<(uint(a4)%64))|(int64(uint64(x)>>(uint(a4)%64))&a3|int64(uint64(x)>>(uint(a2)%64))&a1|(int64(uint64(x)>>(uint(a0)%64))&aZ|int64(uint64(x)>>(uint(aY)%64)))))*w, int64(23))
	cM = 16
	cN = cL + -16
	if uint32(cM) < uint32(cN) {
		bt = bt + cM
		cL = cN
		do = dp
		goto R
	}
	R = dp
	goto g
N:
	el = *(*int64)(unsafe.Add(a, uint32(b1)))
	em = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = em
	*(*int64)(unsafe.Add(a, uint32(b5))) = el
	goto G
O:
	cV = d
	goto P
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, b, ai, r, s, i, t, aj, ak, u, c, d, v, al, w, x int32
	var am, y, z, an, j, ao, k, ap, A, aq, B, ar, C, as, e, at int32
	var f, g, l, D, E, n, F, G, au, av, aw, ax, H, I, o, J int32
	var K, ay, az, aA, aB, L, N, p, O, P, aC, aD, aE, aF, Q, R int32
	var aG, aH, aI, aJ, aK, aL, aM, S, T, U, aN, aO, aP, aQ, h, aR int32
	var aS, aT, aU, V, W, X int32
	var aV, aW, aX, aY, q, aZ, a0, a1, a2, a3, a4, a5, a6, Y, a7, a8 int64
	var a9, Z, ba, bb, bc, aa, bd, be, bf, ab, bg, bh, bi, ac, ad, ae int64
	var af, ag, bj, bk, bl, bm int64
	ah = m.G0
	b = ah - 208
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if r == 2 {
		goto i
	}
	s = r
j:
	Fn2205(m, b+96, l2, s&3)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == -1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj
	aV = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = b + 208
	return
i:
	s = ai
	goto j
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch ak {
	default:
	case 1:
		goto l
	case 2:
		u = i
		goto d
	}
e:
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1815(m, b+24, b+104)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v == -1 {
		goto m
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a2
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
f:
	if d < 0 {
		goto n
	}
	V = 2
o:
	switch V {
	case 0, 1:
		goto a
	case 2:
		goto p
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(u)
	goto e
l:
	if i&255 != 0 {
		goto e
	}
	u = 0
	goto d
m:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == -2 {
		goto g
	}
	x = b + 136
	Fn2006(m, x, b+8, l1)
	a = m.M
	am = m.G1
	y = Fn1722(m, x, am+206424)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y&255 != 0 {
		goto q
	}
	if z < 1 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, an)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j == -2 {
		goto r
	}
	ao = Fn1722(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(ao) {
		goto s
	}
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k == -2 {
		goto t
	}
	ap = Fn1722(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(ap) {
		goto u
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if A == -2 {
		goto v
	}
	aq = Fn1722(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(aq) < 0 {
		goto w
	}
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if B == -2 {
		goto x
	}
	ar = Fn1722(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(ar) < 1 {
		goto y
	}
x:
	if d < 0 {
		goto z
	}
	C = 2
A:
	switch C {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		h = c
		goto c
	}
	aQ = Fn536(m, q)
	a = m.M
	h = aQ
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aR < 1 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aS)
	a = m.M
	goto a
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT < 1 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aU)
	a = m.M
	goto f
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn194(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ag
	bj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = af
	bk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ae
	bl = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ad
	bm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bm
	aN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO < U {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aP)
	a = m.M
	goto a
y:
	if B == -1 {
		goto I
	}
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn2007(m, b+136, aJ, aK)
	a = m.M
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	S = aL
	T = aM
	ac = bg<<32 | bh
J:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	Fn2204(m, l0, b+136, l2)
	a = m.M
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn459(m, b+136, b+64)
	a = m.M
	if d == 0 {
		goto K
	}
	m.Env.Free(m, c)
	a = m.M
K:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aH != 0 {
		goto H
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h = aI
	goto c
B:
	aG = Fn2008(m, q)
	a = m.M
	h = aG
	goto c
w:
	if A == -1 {
		goto L
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn2007(m, b+136, aC, aD)
	a = m.M
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = aE
	R = aF
	ab = bd<<32 | be
M:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	Fn2204(m, l0, b+136, l2)
	a = m.M
	goto b
u:
	if k == -1 {
		goto N
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2007(m, b+136, ay, az)
	a = m.M
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	L = aA
	N = aB
	aa = ba<<32 | bb
O:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto D
	}
	O = b + 64
	Fn2183(m, O, l2)
	a = m.M
	P = b + 136
	Fn2184(m, P, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483627
	base.MemoryCopy(m, p, P, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
s:
	if j == -1 {
		goto P
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2007(m, b+136, au, av)
	a = m.M
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+136))
	H = aw
	I = ax
	Z = a7<<32 | a8
Q:
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto E
	}
	J = b + 64
	Fn2183(m, J, l2)
	a = m.M
	K = b + 136
	Fn2184(m, K, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483626
	base.MemoryCopy(m, o, K, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if z < 1 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, as)
	a = m.M
R:
	if w == -1 {
		goto S
	}
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto T
	}
	l = 4
h:
	D = e
	E = l
	Y = a5<<32 | base.I64_extend_i32_u(e)
U:
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto F
	}
	F = b + 64
	Fn2183(m, F, l2)
	a = m.M
	G = b + 136
	Fn2184(m, G, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483625
	base.MemoryCopy(m, n, G, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	C = d ^ -2147483648
	goto A
S:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	D = -2147483648
	E = y
	Y = a6
	goto U
T:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn252(m, f, 4)
	a = m.M
	if g == 0 {
		goto G
	}
	if f == 0 {
		l = g
		goto h
	}
	base.MemoryCopy(m, g, at, f)
	l = g
	goto h
P:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	H = j
	I = -2147483648
	Z = a9
	goto Q
N:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	L = k
	N = -2147483648
	aa = bc
	goto O
L:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	Q = l1
	R = -2147483648
	ab = bf
	goto M
I:
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	S = l1
	T = -2147483648
	ac = bi
	goto J
p:
	if d == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
n:
	V = d ^ -2147483648
	goto o
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aW, b, C, D, f, E, F, G, p, H, I, g, J, aX, q, k int32
	var r, aY, K, aZ, a0, a1, a2, a3, a4, a5, s, L, t, N, u, O int32
	var P, Q, R, S, h, c, a6, T, l, v, U, V, W, X, Y, Z int32
	var aa, ab, ac, w, ad, ae, af, ag, ah, ai, aj, ak, al, am, x, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, y, aH, aI, z, aJ, aK, i, a7, e, d, a8, a9, ba int32
	var n, aL, A, aM, aN, j, o, aO, aP, aQ, aR, aS, aT, aU, B int32
	var aV, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx int64
	var by float64
	aW = m.G0
	b = aW - 176
	m.G0 = b
	C = 2
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if D == C {
		goto h
	}
	f = D
i:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E < 0 {
		goto j
	}
	F = 3
k:
	switch F + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	case 4:
		goto o
	}
d:
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto p
	}
	aM = b + 8
	Fn2183(m, aM, l2)
	a = m.M
	aN = b + 88
	Fn2184(m, aN, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	j = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bu
	base.MemoryCopy(m, A, aN, int32(72))
	o = A
e:
	aO = 0
	aP = 1
	aQ = aP
	aR = aP
	aS = aO
	aT = o
	aU = aO
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU
	B = b + 64
	bv = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aS<<8 | aQ&255
r:
	m.G0 = b + 176
	return
h:
	f = l1
	goto i
p:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch a8 {
	default:
	case 1:
		goto u
	case 2:
		goto f
	}
g:
	a9 = m.G31
	ba = m.G19
	if e&1 != 0 {
		goto v
	}
	n = a9
w:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	goto r
l:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	e = a7
	d = C
	goto b
o:
	if f&1 != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch a6 + -1 {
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
	default:
	}
a:
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto s
	}
	aJ = b + 8
	Fn2183(m, aJ, l2)
	a = m.M
	aK = b + 88
	Fn2184(m, aK, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	i = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	base.MemoryCopy(m, z, aK, int32(72))
	o = z
	goto e
n:
	if f&1 != 0 {
		goto d
	}
	by = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	Fn2206(m, b+8, l2, by)
	a = m.M
	J = -1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aX == J {
		goto D
	}
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q != 0 {
		goto E
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if f&1 != 0 {
		goto d
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(aV) {
		goto F
	}
	G = 0
	switch base.I32_wrap_i64(aV) {
	default:
		e = G
		d = G
		goto b
	case 1:
		goto G
	}
j:
	F = E ^ -2147483648
	goto k
F:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto t
	}
	H = b + 8
	Fn2183(m, H, l2)
	a = m.M
	I = b + 88
	Fn2184(m, I, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	g = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	base.MemoryCopy(m, p, I, int32(72))
	o = p
	goto e
G:
	e = 1
	d = 0
	goto b
E:
	R = b + 160
	Fn2183(m, R, l2)
	a = m.M
	S = b + 88
	Fn2184(m, S, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -1
	h = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	base.MemoryCopy(m, q, S, int32(72))
	Fn1261(m, b+8)
	a = m.M
	o = q
	goto e
D:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aY = Fn1800(m, b+16)
	a = m.M
	K = aY & 255
	if K == 2 {
		goto H
	}
	s = K
	L = l2
	t = 0
	N = f
	u = J
I:
	if r < 0 {
		goto J
	}
	O = 2
K:
	switch O {
	case 0, 1:
		goto c
	case 2:
		goto L
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	if u != -1 {
		aQ = s
		aR = L
		aS = t
		aT = N
		aU = u
		goto q
	}
	e = s
	d = t
	goto b
H:
	aZ = m.G1
	Fn2204(m, b+48, aZ+41168, l2)
	a = m.M
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+53)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = a4
	L = a2
	t = a0 | a1<<16
	N = a3
	u = a5
	goto I
L:
	if r == 0 {
		goto c
	}
	m.Env.Free(m, k)
	a = m.M
	goto c
J:
	O = r ^ -2147483648
	goto K
M:
	y = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aH+-65)&255) < 26 {
		goto N
	}
	aI = y
O:
	if (aI|aH)&255 == 111 {
		e = y
		d = y
		goto b
	}
	goto a
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((ay+-65)&255) < 26 {
		goto P
	}
	az = 0
Q:
	if (az|ay)&255 != 116 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((aA+-65)&255) < 26 {
		goto R
	}
	aB = 0
S:
	if (aB|aA)&255 != 114 {
		goto a
	}
	aC = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aD+-65)&255) < 26 {
		goto T
	}
	aE = aC
U:
	if (aE|aD)&255 != 117 {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((aF+-65)&255) < 26 {
		goto V
	}
	aG = 0
W:
	if (aG|aF)&255 != 101 {
		goto a
	}
	e = 1
	d = aC
	goto b
X:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((at+-65)&255) < 26 {
		goto Y
	}
	au = 0
Z:
	if (au|at)&255 != 101 {
		goto a
	}
	av = 0
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aw+-65)&255) < 26 {
		goto aa
	}
	ax = av
ab:
	if (ax|aw)&255 != 115 {
		goto a
	}
	e = 1
	d = av
	goto b
ac:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ar+-65)&255) < 26 {
		goto ad
	}
	as = 0
ae:
	if (as|ar)&255 != 110 {
		goto a
	}
	e = 1
	d = W
	goto b
af:
	ap = 1
	aq = 0
	if l == 49 {
		e = ap
		d = aq
		goto b
	}
	switch V + -116 {
	case 0, 5:
		e = ap
		d = aq
		goto b
	default:
		goto a
	}
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((af+-65)&255) < 26 {
		goto ag
	}
	ag = 0
ah:
	if (ag|af)&255 != 102 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ah+-65)&255) < 26 {
		goto ai
	}
	ai = 0
aj:
	if (ai|ah)&255 != 97 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aj+-65)&255) < 26 {
		goto ak
	}
	ak = 0
al:
	if (ak|aj)&255 != 108 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((al+-65)&255) < 26 {
		goto am
	}
	am = 0
an:
	if (am|al)&255 != 115 {
		goto a
	}
	x = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32((an+-65)&255) < 26 {
		goto ao
	}
	ao = x
ap:
	if (ao|an)&255 != 101 {
		goto a
	}
	e = x
	d = x
	goto b
A:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((Z+-65)&255) < 26 {
		goto aq
	}
	aa = 0
ar:
	switch (aa|Z)&255 + -111 {
	case 0:
		goto as
	default:
		goto a
	case 10:
		goto X
	}
z:
	W = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((X+-65)&255) < 26 {
		goto at
	}
	Y = W
au:
	switch (Y|X)&255 + -110 {
	case 0:
		goto M
	case 1:
		goto ac
	default:
		goto a
	}
y:
	T = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l == 48 {
		e = T
		d = T
		goto b
	}
	v = 0
	if uint32((l+-65)&255) < 26 {
		goto av
	}
	U = v
aw:
	V = U | l
	switch V + -102 {
	case 0, 8:
		e = v
		d = v
		goto b
	default:
		goto af
	}
av:
	U = 32
	goto aw
at:
	Y = 32
	goto au
as:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ab+-65)&255) < 26 {
		goto ax
	}
	ac = 0
ay:
	if (ac|ab)&255 != 102 {
		goto a
	}
	w = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((ad+-65)&255) < 26 {
		goto az
	}
	ae = w
aA:
	if (ae|ad)&255 != 102 {
		goto a
	}
	e = w
	d = w
	goto b
aq:
	aa = 32
	goto ar
ax:
	ac = 32
	goto ay
az:
	ae = 32
	goto aA
ag:
	ag = 32
	goto ah
ai:
	ai = 32
	goto aj
ak:
	ak = 32
	goto al
am:
	am = 32
	goto an
ao:
	ao = 32
	goto ap
ad:
	as = 32
	goto ae
Y:
	au = 32
	goto Z
aa:
	ax = 32
	goto ab
P:
	az = 32
	goto Q
R:
	aB = 32
	goto S
T:
	aE = 32
	goto U
V:
	aG = 32
	goto W
N:
	aI = 32
	goto O
f:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(d)
	goto g
u:
	if d&255 != 0 {
		goto g
	}
	goto f
v:
	n = ba
	goto w
}
func Fn2177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, ap, j, v, aq, w, k, ar, x, y, l, as, at, au, av int32
	var n, z, A, B, f, C, o, p, D, g, E, F, G, H, I, J int32
	var K, L, aw, N, ax, ay, az, aA, h, e, q, aB, aC, aD, aE, aF int32
	var O, aG, aH, aI, P, aJ, aK, aL, aM, d, aN, i, r, s, Q, R int32
	var S, t, T, U, aO, u, V, W, aP, aQ, X, Y, aR, c, aS, aT int32
	var aU, aV, Z, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, aa, ab, ac int64
	var ad, ae, af, ag, bb, bc, bd, be, bf, bg, bh, ah, ai, aj, bi, bj int64
	var bk, bl, bm, ak, al, am, an, bn, bo, bp, bq int64
	ao = m.G0
	b = ao - 352
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == -2147483643 {
		goto i
	}
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j != 0 {
		goto j
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 352
	return
k:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = an
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = am
	bo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = al
	bp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ak
	bq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bq
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aX
	goto a
l:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	goto a
o:
	Fn2090(m, b+264, b+96)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if aV == 1 {
		goto k
	}
	Z = b + 264 | 4
	goto c
p:
	t = m.Env.Malloc(m, int32(72))
	a = m.M
	if t == 0 {
		goto l
	}
	T = b + 264
	Fn2183(m, T, l2)
	a = m.M
	U = b + 96
	Fn2184(m, U, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	bi = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	base.MemoryCopy(m, t, U, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
r:
	d = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	if d != 0 {
		goto s
	}
	r = 1
d:
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto m
	}
	Q = b + 264
	Fn2183(m, Q, l2)
	a = m.M
	R = b + 96
	Fn2184(m, R, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483548
	base.MemoryCopy(m, s, R, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if N == S {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
	goto a
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+113)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aF == -1 {
		goto t
	}
	O = l1 + 84
u:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+108)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+110)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if aI == -1 {
		goto v
	}
	P = l1 + 96
w:
	Fn2089(m, b+192, b, aE, O, aG, aH, P)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aJ != -1 {
		goto p
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((aK+-1)&255) {
		goto x
	}
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aL)
x:
	base.MemoryCopy(m, b+96, b, int32(92))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aM != 2 {
		goto o
	}
	Z = b + 100
	goto c
b:
	aD = Fn609(m, l1+8, h, e)
	a = m.M
	if aD == 0 {
		goto r
	}
	goto e
y:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	ag = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ag
	bb = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = af
	L = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = L
	aw = *(*int32)(unsafe.Add(a, uint32(b)+276))
	N = *(*int32)(unsafe.Add(a, uint32(b)+280))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = be
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+114)))
	ay = Fn2088(m, b+96, w, k, ax)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bh
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(ay)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aA == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if e == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(e) < uint32(q) {
		goto B
	}
	if e != q {
		goto f
	}
	goto b
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	goto a
h:
	H = E
	I = 1
	J = F
	K = G
	goto g
j:
	A = b + 336
	Fn2183(m, A, l2)
	a = m.M
	B = b + 96
	Fn2184(m, B, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	f = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	C = 72
	base.MemoryCopy(m, j, B, C)
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn1261(m, b)
	a = m.M
	p = m.Env.Malloc(m, C)
	a = m.M
	if p == 0 {
		goto y
	}
	Fn2183(m, b, l2)
	a = m.M
	D = b + 96
	Fn2184(m, D, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	g = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	base.MemoryCopy(m, p, D, int32(72))
	E = p
	F = o
	G = 0
	goto h
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(x) < uint32(k) {
		goto D
	}
C:
	if v == 2 {
		goto E
	}
	y = v
F:
	Fn2233(m, b+264, w, k, l2, y&1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if l != 2 {
		goto A
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a0
	as = *(*int32)(unsafe.Add(a, uint32(b)+284))
	at = *(*int32)(unsafe.Add(a, uint32(b)+280))
	au = *(*int32)(unsafe.Add(a, uint32(b)+276))
	av = *(*int32)(unsafe.Add(a, uint32(b)+272))
	H = at
	I = au
	J = as
	K = av
	goto g
D:
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto z
	}
	Fn2183(m, b, l2)
	a = m.M
	z = b + 96
	Fn2184(m, z, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 2147483747
	base.MemoryCopy(m, n, z, int32(72))
	E = n
	F = 1
	G = 0
	goto h
E:
	y = aq
	goto F
f:
	aC = m.G1
	Fn2785(m, h, q, 0, e, aC+596024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(h+e))))
	if -65 < aB {
		goto b
	}
	goto f
t:
	O = 0
	goto u
v:
	P = 0
	goto w
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+60)))
	i = m.Env.Malloc(m, d)
	a = m.M
	if i == 0 {
		goto n
	}
	if d == 0 {
		r = i
		goto d
	}
	base.MemoryCopy(m, i, aN, d)
	r = i
	goto d
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aP == 0 {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, aQ)
	a = m.M
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if uint32(X) < 2 {
		goto a
	}
	switch X + -2 {
	default:
	case 1:
		goto H
	}
	Y = m.G1
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y + 474617
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y + 595524
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.Env.Free(m, aU)
	a = m.M
	goto a
}
func Fn2187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, j, k, f, l, n, o, z, p, A, B, C, D int32
	var E, d, q, F, G, H, I, r, J, s, t, K, L, N, e, O int32
	var u, g, P, c, v, w, Q, R, S, T, U int32
	var V, W, X, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai float64
	y = m.G0
	b = y - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h < 0 {
		goto c
	}
	i = 3
d:
	switch i {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	}
	z = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= p {
		goto l
	}
	A = m.G15
	*(*int32)(unsafe.Add(a, uint32(A))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
a:
	m.G0 = b + 80
	return
m:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
o:
	U = m.G1
	Fn167(m, U+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	T = m.G1
	Fn167(m, T+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	S = m.G1
	Fn167(m, S+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	R = m.G1
	Fn167(m, R+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	e = o
t:
	Fn2987(m, b+8, b+4, e, e+16)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto u
	}
	u = e + 32
	if u == o+n<<5 {
		goto b
	}
	e = u
	goto t
j:
	J = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Fn2986(m, b+8, t, t+K<<4, J+524516)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = m.Env.PyUnicode_FromStringAndSize(m, H, I)
	a = m.M
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto a
g:
	Fn459(m, b+8, l1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	goto a
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	D = m.G31
	E = m.G19
	if C != 0 {
		goto v
	}
	d = D
w:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
k:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	goto s
h:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	k = m.Env.PyFloat_FromDouble(m, ai)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto a
f:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j = m.Env.PyLong_FromLongLong(m, V)
	a = m.M
	if j == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto a
c:
	i = h ^ -2147483648
	goto d
v:
	d = E
	goto w
u:
	W = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	g = m.G1
	P = m.G0
	c = P - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 523844
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3518, c+16, g+524532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var an, b, ao, ap, aq, n, ar, as, at, au, v, E, F, o, G, w int32
	var av, aw, ax, ay, az, H, aA, I, s, aB, aC, aD, aE, aF, t, J int32
	var aG, K, c, aH, aI, aJ, L, i, N, aK, aL, aM, aN, O, aO, j int32
	var P, aP, Q, R, S, T, aQ, x, U, aR, y, V, aS, z, W, aT int32
	var aU, aV, A, X, Y, p, aW, B, Z, aa, q, d, h, u, aX, k int32
	var C, ab, aY, r, aZ, a0, ac, ad, a1, l, D, ae, a2, a3, a4, af int32
	var ag, ah, a5, a6, e, f, g, ai, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aj, ak, al int64
	var am, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	an = m.G0
	b = an - 160
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if ap&16 != 0 {
		goto i
	}
	aq = m.G6
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < n {
		goto c
	}
	ar = m.G6
	*(*int32)(unsafe.Add(a, uint32(ar))) = n + 1
	if n == 1073741823 {
		goto c
	}
	as = m.G6
	*(*int32)(unsafe.Add(a, uint32(as))) = n
	if n != 0 {
		goto c
	}
	at = m.G6
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
c:
	G = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 43824
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w + 43833
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 159
	if av != 2 {
		goto j
	}
	aw = m.G1
	H = aw + 604436
k:
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	I = m.Env.PyObject_CallOneArg(m, aA, l1)
	a = m.M
	if I != 0 {
		goto l
	}
	s = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if s == 0 {
		goto m
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	if aD == 2 {
		goto n
	}
	Fn187(m, b+159)
	a = m.M
n:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[3])))
	if aC == aF {
		goto o
	}
	t = b + 88
	J = 0
	aG = m.G0
	K = 48
	c = aG - K
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(J)
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aH)
	Fn3039(m, c+36, c+47)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bg
	m.G0 = c + K
	bh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
p:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	aJ = m.G7
	L = Fn442(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if aK == 3 {
		goto r
	}
	aL = Fn615(m, b+40)
	a = m.M
	O = aL
s:
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	j = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
t:
	aP = m.Env.PyErr_GivenExceptionMatches(m, j, i)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if aP != 0 {
		goto u
	}
	aQ = m.G9
	x = *(*int32)(unsafe.Add(a, uint32(aQ)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
v:
	aR = m.G39
	y = *(*int32)(unsafe.Add(a, uint32(aR)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
w:
	aS = m.G40
	z = *(*int32)(unsafe.Add(a, uint32(aS)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1808(m, b+80, b+40, b+8)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aT != 0 {
		goto y
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if aU != 0 {
		goto z
	}
a:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = 1
	f = a6
	g = a5
b:
	if L == 2 {
		goto A
	}
	m.Env.PyGILState_Release(m, L)
	a = m.M
A:
	ai = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4]))) = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	bG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
d:
	m.G0 = b + 160
	return
i:
	au = Fn1807(m, l1)
	a = m.M
	if au == 0 {
		goto c
	}
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v != 0 {
		E = b + 40
		Fn2183(m, E, l2)
		a = m.M
		F = b + 80
		Fn2184(m, F, E)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
		o = m.G1
		a8 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
		a9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
		base.MemoryCopy(m, v, F, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		goto d
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G1
	Fn217(m, ah+211340, 81, ah+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn193(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto d
m:
	Fn189(m, b+8)
	a = m.M
	goto p
D:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = am
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = al
	bm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ak
	bn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aj
	bo = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	goto d
j:
	ax = m.G1
	Fn449(m, b+80, ax+604432, b+40)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay != 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = az
	goto k
r:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM != 1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN != 0 {
		goto g
	}
	O = b + 64
	goto s
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if ae == 0 {
		goto F
	}
	m.T0[ae].(func(*base.Module, int32))(m, D)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a2 == 0 {
		goto a
	}
	m.Env.Free(m, D)
	a = m.M
	goto a
h:
	h = 1
	u = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aX == u {
		e = u
		f = d
		g = h
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab == 0 {
		goto H
	}
	m.T0[ab].(func(*base.Module, int32))(m, C)
	a = m.M
H:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aY == 0 {
		e = u
		f = d
		g = h
		goto b
	}
	m.Env.Free(m, C)
	a = m.M
	e = u
	f = d
	g = h
	goto b
z:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	B = m.Env.Malloc(m, int32(72))
	a = m.M
	if B == 0 {
		goto B
	}
	Z = b + 8
	Fn2183(m, Z, aW)
	a = m.M
	aa = b + 80
	Fn2184(m, aa, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	q = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bC
	base.MemoryCopy(m, B, aa, int32(72))
	d = B
	goto h
u:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto C
	}
	X = b + 8
	Fn2183(m, X, aV)
	a = m.M
	Y = b + 80
	Fn2184(m, Y, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	p = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bx
	base.MemoryCopy(m, A, Y, int32(72))
	d = A
	goto h
G:
	r = 0
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[4])))
	if !(r < a0) {
		Fn224(m, k)
		a = m.M
		e = r
		f = d
		g = h
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		e = r
		f = d
		g = h
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		e = r
		f = d
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = r
	f = d
	g = h
	goto b
E:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	if !(0 < a4) {
		Fn224(m, l)
		a = m.M
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, a1, b, a2, a3, ai, aj, ak, al, am, J, s, l, an, a4, a5 int32
	var a6, K, ao, L, ap, aq, ar, as, N, at, a7, a8, a9, O, B, ba int32
	var bb, au, C, P, av, bc, Q, bd, t, be, bf, bg, aw, ax, R, u int32
	var bh, bi, ay, bj, az, aA, S, T, U, aB, aC, bk, V, o, n, aD int32
	var v, d, D, e, f, c, bl, bm, bn, W, p, X, Y, w, bo, bp int32
	var aE, aF, bq, br, bs, Z, q, bt, bu, aG, E, aa, aH, bv, ab, bw int32
	var x, bx, by, bz, aI, ac, aJ, y, bA, bB, bC, bD, aK, aL, bE, bF int32
	var ad, F, g, h, i, j, k, bG, aM, aN, aO, aP, aQ, aR, G, z int32
	var ae, H, A, I, aS, aT, aU, bH, af, aV, ag, aW, aX, aY, aZ, ah int32
	var a0 int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int64
	r = 0
	a1 = m.G0
	b = a1 - 288
	m.G0 = b
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if a2 != 1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 == -2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	aj = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	am = 4
	J = b + 44
	s = b | am
	l = al
	an = r
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn2216(m, b, a4+8, l2, l3, l4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == 0 {
		goto s
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(K) {
		goto t
	}
	if K == 0 {
		goto a
	}
	ao = K
	L = J
u:
	Fn1268(m, L)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		L = L + 24
		goto u
	}
a:
	m.G0 = b + 288
	return
o:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bj == -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	aA = 2
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aB == 0 {
		goto g
	}
	aC = 4
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = b + 188
	o = b + 144 | aC
	n = bk
	aD = aB << (uint(aC) % 32)
	v = 0
	d = 2
	D = r
	e = r
	f = r
	c = r
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	bl = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn2216(m, b+144, bm+8, l2, l3, l4)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch bn + 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		goto A
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bT
B:
	if d == 2 {
		goto c
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	if 0 < bD {
		goto C
	}
	Fn224(m, c)
	a = m.M
c:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bH == 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(af) {
		goto D
	}
	if af == 0 {
		goto a
	}
	aV = af
	ag = V
E:
	Fn1268(m, ag)
	a = m.M
	aW = aV + -1
	if aW != 0 {
		aV = aW
		ag = ag + 24
		goto E
	}
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	aj = ai
	goto q
f:
	Fn2340(m, l0, b+40, l2, l3)
	a = m.M
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != -1 {
		goto F
	}
	O = 0
	B = an
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ba == 2 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bb + 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(C) < 5 {
		goto I
	}
	P = b + 44
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != C {
		Q = av
		goto J
	}
	Fn1976(m, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bc
J:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = bd + Q*24
	bN = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bN
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
h:
	ay = l + 16
	if ay != al+ak<<(uint(am)%32) {
		l = ay
		an = B
		goto r
	}
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if ar == 0 {
		goto K
	}
	as = ar
	N = aq
L:
	Fn1268(m, N)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		N = N + 24
		goto L
	}
K:
	m.Env.Free(m, aq)
	a = m.M
	goto a
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	O = a9
	B = a8
	goto G
H:
	Fn1268(m, s)
	a = m.M
	goto h
I:
	if C != 4 {
		aw = C
		ax = J
		R = b + 140
		goto M
	}
	Fn1976(m, b+40)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = bf
	ax = bg
	R = J
M:
	u = ax + aw*24
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	bO = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bO
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	goto h
v:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	aA = az
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
g:
	Fn2340(m, l0, b+184, l2, l3)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l4))) = U
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(S)
	if z == 2 {
		goto P
	}
	switch S {
	default:
	case 1:
		goto Q
	case 2:
		aT = A
		goto i
	}
j:
	if z&1 == 0 {
		goto R
	}
	if U != 0 {
		aU = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aU = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aU + H
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto c
e:
	aS = aD + -16
	if aS != 0 {
		n = n + 16
		aD = aS
		v = G
		d = z
		D = ae
		e = H
		f = A
		c = I
		goto x
	}
	goto O
k:
	Fn1261(m, b+144)
	a = m.M
	G = aM
	z = aN
	ae = aO
	H = aP
	A = aQ
	I = aR
	goto e
b:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG < 1 {
		G = v
		z = g
		ae = h
		H = i
		A = j
		I = k
		goto e
	}
	aM = v
	aN = g
	aO = h
	aP = i
	aQ = j
	aR = k
	goto k
d:
	g = W
	h = w
	i = w
	j = Y
	k = p
	goto b
l:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[4])))
	if 0 < bF {
		goto T
	}
	Fn224(m, p)
	a = m.M
	g = d
	h = w
	i = e
	j = f
	k = c
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l4))) = U
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto B
A:
	aM = base.B2i32(d == 2) | v
	aN = d
	aO = D
	aP = e
	aQ = f
	aR = c
	goto k
z:
	if d == 2 {
		goto V
	}
	Fn1268(m, o)
	a = m.M
	G = v
	z = d
	ae = D
	H = e
	A = f
	I = c
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if X != 2 {
		goto W
	}
	if W == 0 {
		goto U
	}
W:
	if X == 255 {
		goto X
	}
	Y = X
Y:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if d == 2 {
		goto d
	}
	if W&d == 0 {
		goto m
	}
	if e == w {
		goto m
	}
	if uint32(e) < uint32(w) {
		goto n
	}
	goto l
X:
	Y = 0
	goto Y
n:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	if 0 < bp {
		goto Z
	}
	Fn224(m, c)
	a = m.M
	goto d
m:
	if uint32(Y) <= uint32(f&255) {
		goto l
	}
	goto n
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
V:
	bq = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bq != -1 {
		goto aa
	}
	Z = 0
	q = D
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bt == 2 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bu + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(E) < 5 {
		goto ad
	}
	aa = b + 188
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH != E {
		ab = aH
		goto ae
	}
	Fn1976(m, b+184)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bv
ae:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	x = bw + ab*24
	bU = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bU
	bx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
aa:
	br = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(n+8)))
	Z = bs
	q = br
	goto ab
ac:
	Fn1268(m, o)
	a = m.M
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
ad:
	if E != 4 {
		aI = E
		ac = b + 284
		aJ = V
		goto af
	}
	Fn1976(m, b+184)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aI = by
	ac = V
	aJ = bz
af:
	y = aJ + aI*24
	bA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bA
	bV = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bV
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB + 1
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		g = d
		h = ad
		i = e
		j = f
		k = c
		goto b
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		g = d
		h = F
		i = e
		j = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = d
	h = F
	i = e
	j = f
	k = c
	goto b
P:
	if G&1 != 0 {
		goto N
	}
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aT)
	goto j
Q:
	if A&255 != 0 {
		goto j
	}
	aT = 0
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aY = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	ah = aX
ah:
	Fn1268(m, ah)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		ah = ah + 24
		goto ah
	}
ag:
	m.Env.Free(m, aX)
	a = m.M
	goto a
}
func Fn2291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, n, v, ae, af, w, e, f, x, ag, y, z, ah, o, p int32
	var ai, q, A, aj, B, ak, C, al, D, am, E, an, g, ao, h, i int32
	var r, F, G, c, j, s, ap, aq, ar, as, H, I, d, k, t, at int32
	var au, av, aw, J, K, ax, ay, az, aA, L, N, aB, aC, aD, aE, aF int32
	var aG, aH, O, P, Q, aI, aJ, aK, aL, l, aM, aN, aO, aP, R, S int32
	var T int32
	var aQ, aR, aS, aT, u, aU, aV, aW, aX, aY, aZ, a0, a1, U, a2, a3 int64
	var a4, V, a5, a6, a7, W, a8, a9, ba, X, bb, bc, bd, Y, Z, aa int64
	var ab, ac, be, bf, bg, bh int64
	ad = m.G0
	b = ad - 176
	m.G0 = b
	Fn2348(m, b+96, l2, l3)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == -1 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
a:
	m.G0 = b + 176
	return
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch af {
	default:
	case 1:
		goto l
	case 2:
		w = n
		goto d
	}
e:
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	e = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1815(m, b+24, b+104)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == -1 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aX
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
f:
	if f < 0 {
		goto n
	}
	R = 2
o:
	switch R {
	case 0, 1:
		goto a
	case 2:
		goto p
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(w)
	goto e
l:
	if n&255 != 0 {
		goto e
	}
	w = 0
	goto d
m:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == -2 {
		q = 0
		goto g
	}
	z = b + 136
	Fn2006(m, z, b+8, l1)
	a = m.M
	ah = m.G1
	o = Fn1722(m, z, ah+206424)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o&255 != 0 {
		goto q
	}
	if p < 1 {
		q = o
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, ai)
	a = m.M
	q = o
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == -2 {
		goto r
	}
	aj = Fn1722(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(aj) {
		goto s
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B == -2 {
		goto t
	}
	ak = Fn1722(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(ak) {
		goto u
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if C == -2 {
		goto v
	}
	al = Fn1722(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(al) < 0 {
		goto w
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if D == -2 {
		goto x
	}
	am = Fn1722(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(am) < 1 {
		goto y
	}
x:
	if f < 0 {
		goto z
	}
	E = 2
A:
	switch E {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		l = e
		goto c
	}
	aL = Fn536(m, u)
	a = m.M
	l = aL
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM < 1 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aN)
	a = m.M
	goto a
b:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO < 1 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aP)
	a = m.M
	goto f
D:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn194(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ac
	be = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = aa
	bg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = Z
	bh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bh
	aI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ < Q {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aK)
	a = m.M
	goto a
y:
	if D == -1 {
		goto J
	}
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn2007(m, b+136, aE, aF)
	a = m.M
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = aG
	P = aH
	Y = bb<<32 | bc
K:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	Fn2347(m, l0, b+136, l2, l3)
	a = m.M
	goto b
C:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn459(m, b+136, b+64)
	a = m.M
	if f == 0 {
		goto L
	}
	m.Env.Free(m, e)
	a = m.M
L:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aC != 0 {
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = aD
	goto c
B:
	aB = Fn2008(m, u)
	a = m.M
	l = aB
	goto c
w:
	if C == -1 {
		goto M
	}
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn2007(m, b+136, ax, ay)
	a = m.M
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	L = az
	N = aA
	X = a8<<32 | a9
N:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	Fn2347(m, l0, b+136, l2, l3)
	a = m.M
	goto b
u:
	if B == -1 {
		goto O
	}
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2007(m, b+136, at, au)
	a = m.M
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	J = av
	K = aw
	W = a5<<32 | a6
P:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483627
	Fn2347(m, l0, b+136, l2, l3)
	a = m.M
	goto b
s:
	if A == -1 {
		goto Q
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2007(m, b+136, ap, aq)
	a = m.M
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+140))
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = a2<<32 | a3
	H = ar
	I = as
R:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto E
	}
	if l3 == 0 {
		t = 1
		goto h
	}
	k = Fn252(m, l3, 1)
	a = m.M
	if k == 0 {
		goto D
	}
	if l3 == 0 {
		t = k
		goto h
	}
	base.MemoryCopy(m, k, l2, l3)
	t = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if p < 1 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, an)
	a = m.M
S:
	if y == -1 {
		goto T
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto U
	}
	r = 4
i:
	F = g
	U = a0<<32 | base.I64_extend_i32_u(g)
	G = r
V:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto G
	}
	if l3 == 0 {
		s = 1
		goto j
	}
	j = m.Env.Malloc(m, l3)
	a = m.M
	if j == 0 {
		goto F
	}
	if l3 == 0 {
		s = j
		goto j
	}
	base.MemoryCopy(m, j, l2, l3)
	s = j
j:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	E = f ^ -2147483648
	goto A
T:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = -2147483648
	U = a1
	G = p
	goto V
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = g << 2
	i = Fn252(m, h, 4)
	a = m.M
	if i == 0 {
		goto H
	}
	if h == 0 {
		r = i
		goto i
	}
	base.MemoryCopy(m, i, ao, h)
	r = i
	goto i
Q:
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	V = a4
	H = q
	I = -2147483648
	goto R
O:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	J = l1
	K = -2147483648
	W = a7
	goto P
M:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	L = l1
	N = -2147483648
	X = ba
	goto N
J:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	O = l1
	P = -2147483648
	Y = bd
	goto K
p:
	if f == 0 {
		goto a
	}
	m.Env.Free(m, e)
	a = m.M
	goto a
n:
	R = f ^ -2147483648
	goto o
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, a1, b, a2, a3, ai, aj, ak, al, am, J, s, l, an, a4, a5 int32
	var a6, K, ao, L, ap, aq, ar, as, N, at, a7, a8, a9, O, B, ba int32
	var bb, au, C, P, av, bc, Q, bd, t, be, bf, bg, aw, ax, R, u int32
	var bh, bi, ay, bj, bk, az, aA, S, T, U, aB, aC, bl, V, o, n int32
	var aD, v, d, D, e, f, c, bm, bn, bo, W, p, X, Y, w, bp int32
	var bq, aE, aF, br, bs, bt, Z, q, bu, bv, aG, E, aa, aH, bw, ab int32
	var bx, x, by, bz, bA, aI, ac, aJ, y, bB, bC, bD, bE, aK, aL, bF int32
	var bG, ad, F, g, h, i, j, k, bH, aM, aN, aO, aP, aQ, aR, G int32
	var z, ae, H, A, I, aS, aT, aU, bI, bJ, af, aV, ag, aW, aX, aY int32
	var aZ, ah, a0 int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	r = 0
	a1 = m.G0
	b = a1 - 288
	m.G0 = b
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if a2 != 1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a3 == -2 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	aj = 2
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ak == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	am = 4
	J = b + 44
	s = b | am
	l = al
	an = r
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn1876(m, b, a4+8, l2, l3)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5 == 0 {
		goto s
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bO
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 4 < uint32(K) {
		goto t
	}
	if K == 0 {
		goto a
	}
	ao = K
	L = J
u:
	Fn1268(m, L)
	a = m.M
	ap = ao + -1
	if ap != 0 {
		ao = ap
		L = L + 24
		goto u
	}
a:
	m.G0 = b + 288
	return
o:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bk == -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	aA = 2
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aB == 0 {
		goto g
	}
	aC = 4
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	V = b + 188
	o = b + 144 | aC
	n = bl
	aD = aB << (uint(aC) % 32)
	v = 0
	d = 2
	D = r
	e = r
	f = r
	c = r
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	bm = 2
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn1876(m, b+144, bn+8, l2, l3)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch bo + 1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	case 3:
		goto A
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
B:
	if d == 2 {
		goto c
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	if 0 < bE {
		goto C
	}
	Fn224(m, c)
	a = m.M
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bJ == 2 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if 4 < uint32(af) {
		goto D
	}
	if af == 0 {
		goto a
	}
	aV = af
	ag = V
E:
	Fn1268(m, ag)
	a = m.M
	aW = aV + -1
	if aW != 0 {
		aV = aW
		ag = ag + 24
		goto E
	}
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	aj = ai
	goto q
f:
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1977(m, l0, b+40, bj)
	a = m.M
	goto a
s:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a7 != -1 {
		goto F
	}
	O = 0
	B = an
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ba == 2 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	au = bb + 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(C) < 5 {
		goto I
	}
	P = b + 44
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != C {
		Q = av
		goto J
	}
	Fn1976(m, b+40)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = bc
J:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = bd + Q*24
	bP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(t))) = bP
	be = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = au
h:
	ay = l + 16
	if ay != al+ak<<(uint(am)%32) {
		l = ay
		an = B
		goto r
	}
	goto f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if ar == 0 {
		goto K
	}
	as = ar
	N = aq
L:
	Fn1268(m, N)
	a = m.M
	at = as + -1
	if at != 0 {
		as = at
		N = N + 24
		goto L
	}
K:
	m.Env.Free(m, aq)
	a = m.M
	goto a
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	O = a9
	B = a8
	goto G
H:
	Fn1268(m, s)
	a = m.M
	goto h
I:
	if C != 4 {
		aw = C
		ax = J
		R = b + 140
		goto M
	}
	Fn1976(m, b+40)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aw = bf
	ax = bg
	R = J
M:
	u = ax + aw*24
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bh
	bQ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bQ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = au
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	goto h
v:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	aA = az
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto c
g:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1977(m, l0, b+184, bI)
	a = m.M
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	if z == 2 {
		goto P
	}
	switch S {
	default:
	case 1:
		goto Q
	case 2:
		aT = A
		goto i
	}
j:
	if z&1 == 0 {
		goto R
	}
	if U != 0 {
		aU = T
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	aU = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aU + H
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	goto c
e:
	aS = aD + -16
	if aS != 0 {
		n = n + 16
		aD = aS
		v = G
		d = z
		D = ae
		e = H
		f = A
		c = I
		goto x
	}
	goto O
k:
	Fn1261(m, b+144)
	a = m.M
	G = aM
	z = aN
	ae = aO
	H = aP
	A = aQ
	I = aR
	goto e
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bH < 1 {
		G = v
		z = g
		ae = h
		H = i
		A = j
		I = k
		goto e
	}
	aM = v
	aN = g
	aO = h
	aP = i
	aQ = j
	aR = k
	goto k
d:
	g = W
	h = w
	i = w
	j = Y
	k = p
	goto b
l:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	if 0 < bG {
		goto T
	}
	Fn224(m, p)
	a = m.M
	g = d
	h = w
	i = e
	j = f
	k = c
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto B
A:
	aM = base.B2i32(d == 2) | v
	aN = d
	aO = D
	aP = e
	aQ = f
	aR = c
	goto k
z:
	if d == 2 {
		goto V
	}
	Fn1268(m, o)
	a = m.M
	G = v
	z = d
	ae = D
	H = e
	A = f
	I = c
	goto e
y:
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if X != 2 {
		goto W
	}
	if W == 0 {
		goto U
	}
W:
	if X == 255 {
		goto X
	}
	Y = X
Y:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d == 2 {
		goto d
	}
	if W&d == 0 {
		goto m
	}
	if e == w {
		goto m
	}
	if uint32(e) < uint32(w) {
		goto n
	}
	goto l
X:
	Y = 0
	goto Y
n:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	if 0 < bq {
		goto Z
	}
	Fn224(m, c)
	a = m.M
	goto d
m:
	if uint32(Y) <= uint32(f&255) {
		goto l
	}
	goto n
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
V:
	br = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if br != -1 {
		goto aa
	}
	Z = 0
	q = D
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bu == 2 {
		goto ac
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	aG = bv + 8
	E = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(E) < 5 {
		goto ad
	}
	aa = b + 188
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH != E {
		ab = aH
		goto ae
	}
	Fn1976(m, b+184)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bw
ae:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b)+192))
	x = bx + ab*24
	bW = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bW
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(n+8)))
	Z = bt
	q = bs
	goto ab
ac:
	Fn1268(m, o)
	a = m.M
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
ad:
	if E != 4 {
		aI = E
		ac = b + 284
		aJ = V
		goto af
	}
	Fn1976(m, b+184)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aI = bz
	ac = V
	aJ = bA
af:
	y = aJ + aI*24
	bB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bB
	bX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(y))) = bX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	bC = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC + 1
	g = 2
	h = q
	i = e
	j = f
	k = c
	goto b
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		g = d
		h = ad
		i = e
		j = f
		k = c
		goto b
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F != 0 {
		g = d
		h = F
		i = e
		j = f
		k = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = d
	h = F
	i = e
	j = f
	k = c
	goto b
P:
	if G&1 != 0 {
		goto N
	}
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aT)
	goto j
Q:
	if A&255 != 0 {
		goto j
	}
	aT = 0
	goto i
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aY = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	ah = aX
ah:
	Fn1268(m, ah)
	a = m.M
	a0 = aZ + -1
	if a0 != 0 {
		aZ = a0
		ah = ah + 24
		goto ah
	}
ag:
	m.Env.Free(m, aX)
	a = m.M
	goto a
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, b, l, r, ag, ah, s, f, g, t, ai, u, v, aj, w, x int32
	var ak, n, al, o, am, y, an, z, ao, A, ap, h, aq, i, j, p int32
	var B, C, c, D, E, ar, as, at, au, F, G, d, H, I, av, aw int32
	var ax, ay, J, K, e, L, N, az, aA, aB, aC, O, P, aD, aE, aF int32
	var aG, aH, aI, aJ, Q, R, S, aK, aL, aM, aN, k, aO, aP, aQ, aR int32
	var T, U, V int32
	var aS, aT, aU, aV, q, aW, aX, aY, aZ, a0, a1, a2, a3, W, a4, a5 int64
	var a6, X, a7, a8, a9, Y, ba, bb, bc, Z, bd, be, bf, aa, ab, ac int64
	var ad, ae, bg, bh, bi, bj int64
	af = m.G0
	b = af - 176
	m.G0 = b
	Fn2528(m, b+96, l2, l3)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == -1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag
	aS = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+121))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
a:
	m.G0 = b + 176
	return
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch ah {
	default:
	case 1:
		goto j
	case 2:
		s = l
		goto d
	}
e:
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1815(m, b+24, b+104)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == -1 {
		goto k
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aZ
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
f:
	if g < 0 {
		goto l
	}
	T = 2
m:
	switch T {
	case 0, 1:
		goto a
	case 2:
		goto n
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(s)
	goto e
j:
	if l&255 != 0 {
		goto e
	}
	s = 0
	goto d
k:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == -2 {
		goto g
	}
	v = b + 136
	Fn2006(m, v, b+8, l1)
	a = m.M
	aj = m.G1
	w = Fn1722(m, v, aj+206424)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w&255 != 0 {
		goto o
	}
	if x < 1 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, ak)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == -2 {
		goto p
	}
	al = Fn1722(m, b+8, l1+16)
	a = m.M
	if 0 < base.I32_extend8_s(al) {
		goto q
	}
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o == -2 {
		goto r
	}
	am = Fn1722(m, b+8, l1+32)
	a = m.M
	if -1 < base.I32_extend8_s(am) {
		goto s
	}
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if y == -2 {
		goto t
	}
	an = Fn1722(m, b+8, l1+48)
	a = m.M
	if base.I32_extend8_s(an) < 0 {
		goto u
	}
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if z == -2 {
		goto v
	}
	ao = Fn1722(m, b+8, l1+64)
	a = m.M
	if base.I32_extend8_s(ao) < 1 {
		goto w
	}
v:
	if g < 0 {
		goto x
	}
	A = 2
y:
	switch A {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		k = f
		goto c
	}
	aN = Fn536(m, q)
	a = m.M
	k = aN
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO < 1 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aP)
	a = m.M
	goto a
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ < 1 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aR)
	a = m.M
	goto f
B:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 4, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ae
	bg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ad
	bh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = ac
	bi = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = ab
	bj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bj
	aK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL < S {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.Env.Free(m, aM)
	a = m.M
	goto a
w:
	if z == -1 {
		goto G
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	Fn2007(m, b+136, aG, aH)
	a = m.M
	be = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Q = aI
	R = aJ
	aa = bd<<32 | be
H:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483629
	Fn1267(m, l0, b+136, l3)
	a = m.M
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn459(m, b+136, b+64)
	a = m.M
	if g == 0 {
		goto I
	}
	m.Env.Free(m, f)
	a = m.M
I:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aE != 0 {
		goto F
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	k = aF
	goto c
z:
	aD = Fn2008(m, q)
	a = m.M
	k = aD
	goto c
u:
	if y == -1 {
		goto J
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	Fn2007(m, b+136, az, aA)
	a = m.M
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	O = aB
	P = aC
	Z = ba<<32 | bb
K:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -2147483628
	Fn1267(m, l0, b+136, l3)
	a = m.M
	goto b
s:
	if o == -1 {
		goto L
	}
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn2007(m, b+136, av, aw)
	a = m.M
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	J = ax
	Y = a7<<32 | a8
	K = ay
M:
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L + 1
N:
	N = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
q:
	if n == -1 {
		goto O
	}
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2007(m, b+136, ar, as)
	a = m.M
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	au = *(*int32)(unsafe.Add(a, uint32(b)+136))
	F = at
	X = a4<<32 | a5
	G = au
P:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < H {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + 1
Q:
	I = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
o:
	if x < 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m.Env.Free(m, ap)
	a = m.M
R:
	if u == -1 {
		goto S
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto T
	}
	p = 4
h:
	B = h
	W = a2<<32 | base.I64_extend_i32_u(h)
	C = p
U:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < D {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = D + 1
V:
	E = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
x:
	A = g ^ -2147483648
	goto y
S:
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	B = -2147483648
	W = a3
	C = w
	goto U
T:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = h << 2
	j = Fn252(m, i, 4)
	a = m.M
	if j == 0 {
		goto E
	}
	if i == 0 {
		p = j
		goto h
	}
	base.MemoryCopy(m, j, aq, i)
	p = j
	goto h
O:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	F = n
	X = a6
	G = -2147483648
	goto P
L:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	J = o
	Y = a9
	K = -2147483648
	goto M
J:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	O = l1
	P = -2147483648
	Z = bc
	goto K
G:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	Q = l1
	R = -2147483648
	aa = bf
	goto H
n:
	if g == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
	goto a
l:
	T = g ^ -2147483648
	goto m
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, b, aA, t, D, aB, aC, aD, aE, aF, E, F, aG, G, H, aH int32
	var I, J, aI, aJ, aK, aL, aM, u, aN, K, v, L, N, aO, d, aP int32
	var aQ, O, aR, P, Q, i, aS, R, w, aT, aU, S, aV, aW, aX, T int32
	var x, U, c, aY, aZ, V, e, k, a0, a1, a2, W, X, Y, a3, Z int32
	var a4, a5, aa, f, l, a6, a7, a8, ab, y, ac, ad, n, z, ae, a9 int32
	var af, ag, ba, bb, ah, ai, o, p, aj, ak, al, am, bc, A, an, bd int32
	var ao, be, bf, bg, ap, bh, bi, bj, bk, bl, bm, q, r, aq, ar, as int32
	var at, bn, B, au, bo, bp, bq, br, s, j, g, av, bs, h, bt, aw int32
	var bu, bv, bw, ax, ay, bx int32
	var by, bz, bA, bB, bC, C, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO int64
	az = m.G0
	b = az - 544
	m.G0 = b
	aA = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	if t <= -1 {
		goto m
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = t + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[5]))))
	if aB == 0 {
		goto n
	}
	Fn186(m)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	aC = m.G1
	Fn232(m, b+320, aC+499004, l1, l2, b+24, 2)
	a = m.M
	by = *(*int64)(unsafe.Add(a, uint32(b)+320))
	if by != 1 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+352))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+348))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+344))
	s = aF
	j = aE
	g = aD
d:
	if s != 1 {
		goto p
	}
	if j != 0 {
		goto q
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
r:
	ax = 0
s:
	ay = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[4]))) = bx + -1
	m.G0 = b + 544
	return ax
a:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	R = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(R)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+310)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+294)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(R)
	aT = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 320
	Fn1891(m, b+464, aS+8, b+20, b+280)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if aU == -1 {
		goto t
	}
	S = 8
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn1429(m, b+S, aV+S)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = m.Env.PyUnicode_FromStringAndSize(m, aW, aX)
	a = m.M
	if T == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = -1
	x = 0
	Fn1867(m, b+80, T, x, b+464, b+504, x, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+308))
	r = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if r == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	if q == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bn == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if B == 0 {
		goto c
	}
	au = B << 3
	if au+B == -17 {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+328))
	m.Env.Free(m, bo-au+-8)
	a = m.M
c:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	br = *(*int32)(unsafe.Add(a, uint32(b)+96))
	s = br
	j = bq
	g = bp
	goto d
k:
	O = m.G1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[94]))))
	if aR == 3 {
		i = O + 500120
		goto a
	}
	P = m.G1
	Q = P + 500120
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn1058(m, P+500124, b+320)
	a = m.M
	i = Q
	goto a
v:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aQ)
	goto k
w:
	N = m.G1
	aO = m.G0
	d = aO - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N + 202413
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = N + 523828
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aM = m.G0
	u = aM - 16
	m.G0 = u
	if t != -1 {
		goto x
	}
	aN = m.G2
	K = 8
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(aN+K)<<32 | base.I64_extend_i32_u(v+525876)
	Fn217(m, v+3861, u+K, v+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto v
	}
	Fn314(m, b+320, F)
	a = m.M
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if aG != 0 {
		goto y
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(G)
	if G == 0 {
		goto k
	}
	H = m.G1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[96]))))
	if aH == 3 {
		i = H + 500152
		goto a
	}
	I = m.G1
	J = I + 500152
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = J
	Fn1058(m, I+500156, b+320)
	a = m.M
	i = J
	goto a
y:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bC
	aI = m.G1
	Fn265(m, b+40, aI+53389, 19, b+176)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = aL
	j = aK
	g = aJ
	goto d
x:
	L = m.G1
	Fn217(m, L+205496, 125, L+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bm = m.G1
	Fn225(m, b+512, bm+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bl = m.G1
	Fn225(m, b+512, bl+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bk = m.G1
	Fn167(m, bk+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	U = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+468))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[95]))))
	if aY != 3 {
		goto C
	}
	W = U + 513256
D:
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == Y {
		goto l
	}
	a3 = m.Env.PyType_IsSubtype(m, X, Y)
	a = m.M
	if a3 != 0 {
		goto l
	}
	Z = m.G1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[95]))))
	if a4 != 3 {
		goto E
	}
	ab = Z + 513256
F:
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
G:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
H:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae + 526564
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if z < a9 {
		goto I
	}
	Fn224(m, c)
	a = m.M
	goto b
C:
	aZ = m.G0
	V = 16
	e = aZ - V
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k + 514228
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k + 68004
	a0 = m.G2
	Fn196(m, b+504, k+513216, a0+2, k+41782, 12, e+4)
	a = m.M
	m.G0 = e + V
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a1 != 0 {
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	W = a2
	goto D
l:
	Fn2115(m, b+176, c+8)
	a = m.M
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	if 0 < bb {
		goto J
	}
	Fn224(m, c)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if p == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if o == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bc == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if A == 0 {
		goto j
	}
	an = A << 3
	if an+A == -17 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	m.Env.Free(m, bd-an+-8)
	a = m.M
j:
	base.MemoryCopy(m, b+72, b+176, int32(104))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 2 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = be
	bD = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ao
	bH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bO
	bf = m.G8
	Fn222(m, b+176, bf, l0)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bg != 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+180))
	base.MemoryCopy(m, ap+8, b+320, int32(104))
	ax = ap
	goto s
E:
	a5 = m.G0
	aa = 16
	f = a5 - aa
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l + 514228
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l + 68004
	a6 = m.G2
	Fn196(m, b+504, l+513216, a6+2, l+41782, 12, f+4)
	a = m.M
	m.G0 = f + aa
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if a7 != 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ab = a8
	goto F
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
J:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2097(m, b+320)
	a = m.M
	s = bj
	j = bi
	g = bh
	goto d
q:
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, j, bv, bw)
	a = m.M
	goto r
p:
	av = m.G1
	bs = m.G0
	h = bs - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 205295
	bt = m.G2
	aw = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(bt+aw)<<32 | base.I64_extend_i32_u(h)
	bu = m.G1
	Fn217(m, bu+3861, h+aw, av+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bq, dh, b, Y, br, bs, di, bt, bu, Z, c, bv, bw, aa, ab, ac int32
	var ad, ae, I, J, af, bx, by, dj, aD, K, bz, f, bA, bB, dk, dl int32
	var bC, aE, aF, ag, bD, bE, bF, bG, bH, bI, e, aG, bJ, ah, ai, L int32
	var C, aj, ak, bK, bL, dm, bM, D, E, aH, bN, d, N, dn, bO, do int32
	var aI, al, aJ, aK, bP, aL, bQ, bR, bS, aM, dp, dq, dr, bT, j, ds int32
	var dt, k, am, aN, bU, bV, an, aO, bW, bX, bY, bZ, b0, b1, du, dv int32
	var dw, dx, ao, ap, O, aP, b2, b3, aQ, g, dy, b4, dz, dA, dB, b5 int32
	var l, dC, dD, aR, aq, b6, dE, b7, ar, P, b8, b9, as, aS, aT, aU int32
	var aV, aW, h, aX, Q, aY, ca, dF, dG, dH, R, cb, cc, aZ, cd, dI int32
	var dJ, dK, dL, ce, dM, dN, dO, dP, dQ, dR, cf, n, dS, dT, dU, cg int32
	var ch, ci, F, cj, ck, a0, at, a1, cl, cm, dV, au, a2, cn, co, dW int32
	var a3, cp, dX, dY, cq, o, dZ, d0, d1, d2, d3, cr, p, d4, d5, d6 int32
	var d7, cs, q, d8, d9, ea, eb, ct, r, ec, ed, ee, ef, cu, s, eg int32
	var eh, G, av, cv, ei, cw, aw, S, cx, cy, ax, a4, a5, a6, a7, a8 int32
	var i, a9, T, ba, cz, ej, ek, el, U, cA, cB, bb, cC, em, en, eo int32
	var ep, cD, eq, er, es, et, eu, ev, bc, bd, be, bf, V, cE, ew, ex int32
	var cF, t, ey, ez, eA, eB, cG, u, eC, eD, eE, eF, cH, v, eG, eH int32
	var eI, eJ, cI, w, eK, eL, eM, cJ, bg, eN, bh, x, ay, bi, bj, bk int32
	var bl, cK, cL, cM, cN, bm, eO, y, az, bn, cO, cP, aA, bo, cQ, cR int32
	var cS, cT, cU, cV, eP, eQ, eR, eS, W, X, H, bp, cW, cX, aB, aC int32
	var cY, eT, eU, eV, cZ, z, eW, eX, eY, eZ, c0, A, e0, e1, e2, e3 int32
	var c1, B, e4, e5 int32
	var c2, c3, e6, e7, e8, c4, c5, c6, c7, c8, c9, e9, fa, fb, da, db int64
	var dc, dd, de, df, dg int64
	bq = 0
	dh = m.G0
	b = dh - 64
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(br)+6)))
	if di != 1 {
		bu = bq
		goto t
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	bu = 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(Z) <= uint32(Y) {
		goto u
	}
	c = l1 + 436
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	ab = 0
	ac = ab
	ad = 4
	ae = ab
	I = ab
	J = ab
	af = bq
b:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = ac
	K = af
j:
	if aD&1 == 0 {
		bz = bv + Y*20
		goto v
	}
	if uint32(aa) <= uint32(K) {
		goto w
	}
	bz = bw + K*9 + 5
v:
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	if f != 0 {
		goto x
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bB == 0 {
		cJ = bA
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = bs & 255
	aE = dk
	aF = dl
	ag = bA
	bD = bB
	bE = bx
y:
	bF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	bG = aF + 1
	if uint32(bG) < uint32(ag) {
		goto z
	}
	bH = ag
A:
	bI = bG - bH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
	e = *(*int32)(unsafe.Add(a, uint32(aE+aF<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if uint32(aG) <= uint32(e) {
		cE = aG
		goto l
	}
	bJ = 0
	ah = aE
	ai = bI
	L = ag
	C = bF
	aj = bE
	ak = aG
B:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if bJ&1 != 0 {
		goto C
	}
	bM = bK + e*20
D:
	D = *(*int32)(unsafe.Add(a, uint32(bM)))
	if D == 0 {
		goto E
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(E) <= uint32(D) {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	bN = aH + D*9
	d = *(*int32)(unsafe.Add(a, uint32(bN)+1))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dn != 1 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = do
	al = bO
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(al)+50)))
	if aJ != 0 {
		goto H
	}
	aM = 0
m:
	if aI == 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al+aM<<2)+52))
	aI = aI + -1
	al = dp
	goto G
u:
	e2 = m.G1
	e3 = m.G0
	c1 = 32
	B = e3 - c1
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	e4 = m.G2
	dg = base.I64_extend_i32_u(e4+c1) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = dg | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = dg | base.I64_extend_i32_u(B+12)
	e5 = m.G1
	Fn217(m, e5+1375, B+16, e2+520968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eY = m.G1
	eZ = m.G0
	c0 = 32
	A = eZ - c0
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	e0 = m.G2
	df = base.I64_extend_i32_u(e0+c0) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = df | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = df | base.I64_extend_i32_u(A+12)
	e1 = m.G1
	Fn217(m, e1+1375, A+16, eY+520184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eU = m.G1
	eV = m.G0
	cZ = 32
	z = eV - cZ
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	eW = m.G2
	de = base.I64_extend_i32_u(eW+cZ) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = de | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = de | base.I64_extend_i32_u(z+12)
	eX = m.G1
	Fn217(m, eX+1375, z+16, eU+520168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto J
L:
	if J != I {
		W = ad
		X = ae
		H = I
		bp = J
		goto M
	}
	y = b + 8
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn2653(m, y)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(bn) <= uint32(az-cO) {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = az - bn
	bo = cO - aA
	if uint32(aA) <= uint32(bo) {
		goto N
	}
	if uint32(bo) <= uint32(cP-az) {
		goto O
	}
N:
	cQ = cP - aA
	cR = aA << 2
	if cR == 0 {
		goto P
	}
	cS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cT = 2
	base.MemoryCopy(m, cS+cQ<<(uint(cT)%32), cS+bn<<(uint(cT)%32), cR)
P:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cQ
Q:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = eP
	X = eQ
	H = eR
	bp = eS
M:
	cW = X + bp
	if uint32(cW) < uint32(H) {
		goto R
	}
	cX = H
S:
	*(*int32)(unsafe.Add(a, uint32(W+(cW-cX)<<2))) = x
	aB = 1
	aC = bp + aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	Fn2732(m, b+24, x)
	a = m.M
	if bs&255 == 0 {
		ac = aB
		ad = W
		ae = X
		I = H
		J = aC
		af = f
		goto b
	}
	if uint32(Z) <= uint32(x) {
		goto I
	}
	cY = bv + x*20
	eT = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if eT == 0 {
		ac = aB
		ad = W
		ae = X
		I = H
		J = aC
		af = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = 0
	ac = aB
	ad = W
	ae = X
	I = H
	J = aC
	af = f
	goto b
x:
	if uint32(aa) <= uint32(f) {
		goto K
	}
	x = *(*int32)(unsafe.Add(a, uint32(bw+f*9)+1))
	if Y == x {
		aD = 1
		K = f
		goto j
	}
	if dj == 0 {
		goto e
	}
	if by == 0 {
		goto e
	}
	ay = by
	bi = bx
T:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+50)))
	if bj != 0 {
		goto U
	}
	bm = 0
n:
	if bi == 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ay+bm<<2)+52))
	ay = eO
	bi = bi + -1
	goto T
f:
	m.G0 = bh + 64
	return
o:
	eN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	m.Env.Free(m, eN)
	a = m.M
	bh = bg
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn2734(m, b+24)
	a = m.M
	if cJ == 0 {
		bh = b
		goto f
	}
	bg = b
	goto o
V:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cJ = eM
	goto k
W:
	eI = m.G1
	eJ = m.G0
	cI = 32
	w = eJ - cI
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	eK = m.G2
	dd = base.I64_extend_i32_u(eK+cI) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dd | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dd | base.I64_extend_i32_u(w+12)
	eL = m.G1
	Fn217(m, eL+1375, w+16, eI+520232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	eE = m.G1
	eF = m.G0
	cH = 32
	v = eF - cH
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	eG = m.G2
	dc = base.I64_extend_i32_u(eG+cH) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = dc | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = dc | base.I64_extend_i32_u(v+12)
	eH = m.G1
	Fn217(m, eH+1375, v+16, eE+520984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eA = m.G1
	eB = m.G0
	cG = 32
	u = eB - cG
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	eC = m.G2
	db = base.I64_extend_i32_u(eC+cG) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = db | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = db | base.I64_extend_i32_u(u+12)
	eD = m.G1
	Fn217(m, eD+1375, u+16, eA+520248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ew = m.G1
	ex = m.G0
	cF = 32
	t = ex - cF
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = e
	ey = m.G2
	da = base.I64_extend_i32_u(ey+cF) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = da | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = da | base.I64_extend_i32_u(t+12)
	ez = m.G1
	Fn217(m, ez+1375, t+16, ew+520968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cE = V
	goto l
z:
	bH = 0
	goto A
g:
	if uint32(e) < uint32(V) {
		bJ = 1
		ah = bc
		ai = bd
		L = be
		C = bf
		aj = D
		ak = V
		goto B
	}
	goto Y
Z:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	bc = ao
	bd = ap
	be = O
	bf = aQ
	V = ev
	goto g
p:
	Fn2734(m, b+24)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if eu == 0 {
		bh = b
		goto f
	}
	bg = b
	goto o
q:
	if uint32(g) <= uint32(e) {
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+464))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+468))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	ci = e
aa:
	F = *(*int32)(unsafe.Add(a, uint32(ch+ci*20)+12))
	if uint32(ak) <= uint32(F) {
		goto ab
	}
	cj = bK + F*20
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck != 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if a0 == 0 {
		goto a
	}
	at = a0
ad:
	if uint32(E) <= uint32(at) {
		goto ae
	}
	a1 = aH + at*9
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32(N) <= uint32(cl) {
		goto af
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a1)+5))
	if cm != 0 {
		at = cm
		goto ad
	}
a:
	if uint32(F) < uint32(g) {
		ci = F
		goto aa
	}
	dX = m.G1
	dY = m.G0
	cq = 32
	o = dY - cq
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	dZ = m.G2
	c5 = base.I64_extend_i32_u(dZ+cq) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = c5 | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = c5 | base.I64_extend_i32_u(o+12)
	d0 = m.G1
	Fn217(m, d0+1375, o+16, dX+520264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if C == 0 {
		goto V
	}
	aE = ah
	aF = ai
	ag = L
	bD = C
	bE = D
	goto y
ag:
	dQ = m.G1
	dR = m.G0
	cf = 32
	n = dR - cf
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	dS = m.G2
	c4 = base.I64_extend_i32_u(dS+cf) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = c4 | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c4 | base.I64_extend_i32_u(n+12)
	dT = m.G1
	Fn217(m, dT+1375, n+16, dQ+520984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+456))
	if uint32(bL) <= uint32(aj) {
		goto ag
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+452))
	bM = dm + aj*9 + 5
	goto D
E:
	if bC != 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(aq) <= uint32(e) {
		goto ah
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(b6+e*20)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = dE
ai:
	if uint32(ar) <= uint32(P) {
		goto aj
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+P<<3)+4))
	if b8 != 0 {
		P = b8
		goto ai
	}
	if uint32(aq) <= uint32(aR) {
		goto ak
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b6+aR*20)+8))
	if b9 == 0 {
		goto al
	}
	aS = b9
	aU = ar << 3
	aW = b7
	aX = ar
	aY = P
	as = aS
	aT = aU
	aV = aW
	h = aX
	Q = aY
am:
	if uint32(h) <= uint32(as) {
		goto an
	}
	ca = as << 3
	dF = *(*int32)(unsafe.Add(a, uint32(aV+ca)))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h != dG {
		R = aV
		goto ao
	}
	Fn2669(m, l1+472)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = dH
ao:
	cb = R + aT
	*(*int32)(unsafe.Add(a, uint32(cb))) = dF
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(cb+4))) = cc
	aZ = h + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aZ
	if Q == cc {
		goto ap
	}
	if uint32(h) < uint32(Q) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(R+Q<<3)+4)) = h
ar:
	ce = *(*int32)(unsafe.Add(a, uint32(R+ca)+4))
	if ce != 0 {
		aS = ce
		aU = aT + 8
		aW = R
		aX = aZ
		aY = h
		as = aS
		aT = aU
		aV = aW
		h = aX
		Q = aY
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dP == -1 {
		goto r
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e8
	goto p
c:
	if C != L {
		ao = ah
		ap = ai
		O = L
		aP = C
		goto as
	}
	k = b + 8
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2653(m, k)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aN) <= uint32(am-bU) {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	an = am - aN
	aO = bU - an
	if uint32(an) <= uint32(aO) {
		goto at
	}
	if uint32(aO) <= uint32(bV-am) {
		goto au
	}
at:
	bW = bV - an
	bX = an << 2
	if bX == 0 {
		goto av
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = 2
	base.MemoryCopy(m, bY+bW<<(uint(bZ)%32), bY+aN<<(uint(bZ)%32), bX)
av:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bW
aw:
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = du
	ap = dv
	O = dw
	aP = dx
as:
	b2 = ap + aP
	if uint32(b2) < uint32(O) {
		goto ax
	}
	b3 = O
ay:
	*(*int32)(unsafe.Add(a, uint32(ao+(b2-b3)<<2))) = d
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	Fn2732(m, b+24, d)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l1)+444))
	if bC == 0 {
		goto q
	}
	if uint32(g) <= uint32(d) {
		goto az
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	b4 = dy + d*20
	dz = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if dz == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = 0
	bc = ao
	bd = ap
	be = O
	bf = aQ
	V = g
	goto g
F:
	dq = m.G1
	dr = m.G0
	bT = 32
	j = dr - bT
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	ds = m.G2
	c2 = base.I64_extend_i32_u(ds+bT) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c2 | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c2 | base.I64_extend_i32_u(j+12)
	dt = m.G1
	Fn217(m, dt+1375, j+16, dq+520200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aK = al + 4
	bP = aJ << 2
	aL = 0
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	bR = (base.B2i32(uint32(bQ) < uint32(d)) - base.B2i32(uint32(d) < uint32(bQ))) & 255
	if bR == 1 {
		goto aB
	}
	if bR != 0 {
		aM = aL
		goto m
	}
	bc = ah
	bd = ai
	be = L
	bf = C
	V = ak
	goto g
aC:
	aM = aJ
	goto m
aB:
	bS = bP + -4
	if bS != 0 {
		aK = aK + 4
		bP = bS
		aL = aL + 1
		goto aA
	}
	goto aC
h:
	goto aw
au:
	b0 = aO << 2
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, b1+am<<2, b1, b0)
	goto h
ax:
	b3 = 0
	goto ay
az:
	dA = m.G1
	dB = m.G0
	b5 = 32
	l = dB - b5
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	dC = m.G2
	c3 = base.I64_extend_i32_u(dC+b5) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = c3 | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c3 | base.I64_extend_i32_u(l+12)
	dD = m.G1
	Fn217(m, dD+1375, l+16, dA+520216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dO = m.G1
	Fn234(m, e, aq, dO+520648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dN = m.G1
	Fn234(m, P, ar, dN+520664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dM = m.G1
	Fn234(m, aR, aq, dM+520680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dL+e*20)+8)) = h
	goto ar
aq:
	dK = m.G1
	Fn234(m, Q, aZ, dK+520712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dJ = m.G1
	Fn234(m, as, h, dJ+520696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(e) < uint32(cd) {
		goto aD
	}
	dI = m.G1
	Fn234(m, e, cd, dI+520728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(g) <= uint32(d) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ch+d*20)+12)) = G
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(av) <= uint32(d) {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cv+d*20)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	S = ei
aF:
	if uint32(aw) <= uint32(S) {
		goto aG
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw+S<<3)+4))
	if cx != 0 {
		S = cx
		goto aF
	}
	if uint32(av) <= uint32(G) {
		goto aH
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cv+G*20)+8))
	if cy == 0 {
		goto aI
	}
	a4 = cy
	a6 = aw << 3
	a8 = cw
	a9 = aw
	ba = S
	ax = a4
	a5 = a6
	a7 = a8
	i = a9
	T = ba
aJ:
	if uint32(i) <= uint32(ax) {
		goto aK
	}
	cz = ax << 3
	ej = *(*int32)(unsafe.Add(a, uint32(a7+cz)))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i != ek {
		U = a7
		goto aL
	}
	Fn2669(m, l1+472)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)+40))
	U = el
aL:
	cA = U + a5
	*(*int32)(unsafe.Add(a, uint32(cA))) = ej
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(cA+4))) = cB
	bb = i + 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bb
	if T == cB {
		goto aM
	}
	if uint32(i) < uint32(T) {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(U+T<<3)+4)) = i
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(U+cz)+4))
	if cD != 0 {
		a4 = cD
		a6 = a5 + 8
		a8 = U
		a9 = bb
		ba = i
		ax = a4
		a5 = a6
		a7 = a8
		i = a9
		T = ba
		goto aJ
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1
	et = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if et == -1 {
		goto Z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto p
s:
	G = 1
	goto i
aP:
	ee = m.G1
	ef = m.G0
	cu = 32
	s = ef - cu
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = au
	eg = m.G2
	c9 = base.I64_extend_i32_u(eg+cu) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = c9 | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = c9 | base.I64_extend_i32_u(s+12)
	eh = m.G1
	Fn217(m, eh+1375, s+16, ee+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ea = m.G1
	eb = m.G0
	ct = 32
	r = eb - ct
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a3
	ec = m.G2
	c8 = base.I64_extend_i32_u(ec+ct) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = c8 | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = c8 | base.I64_extend_i32_u(r+12)
	ed = m.G1
	Fn217(m, ed+1375, r+16, ea+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	d6 = m.G1
	d7 = m.G0
	cs = 32
	q = d7 - cs
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = at
	d8 = m.G2
	c7 = base.I64_extend_i32_u(d8+cs) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c7 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c7 | base.I64_extend_i32_u(q+12)
	d9 = m.G1
	Fn217(m, d9+1375, q+16, d6+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	d2 = m.G1
	d3 = m.G0
	cr = 32
	p = d3 - cr
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	d4 = m.G2
	c6 = base.I64_extend_i32_u(d4+cr) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = c6 | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = c6 | base.I64_extend_i32_u(p+12)
	d5 = m.G1
	Fn217(m, d5+1375, p+16, d2+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if N != cn {
		goto s
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)+1))
	G = d1
	goto i
ac:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+508+N))))
	a3 = ck + dW
	if uint32(cg) <= uint32(a3) {
		goto aQ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(dU+a3<<2)))
	if cp != 1 {
		G = cp
		goto i
	}
	goto a
af:
	if N != cl {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(a1)+1))
	if dV == 1 {
		goto a
	}
	au = a0
aS:
	if uint32(E) <= uint32(au) {
		goto aP
	}
	a2 = aH + au*9
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32(N) <= uint32(cn) {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(a2)+5))
	if co != 0 {
		au = co
		goto aS
	}
	goto s
aE:
	es = m.G1
	Fn234(m, d, av, es+520648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	er = m.G1
	Fn234(m, S, aw, er+520664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	eq = m.G1
	Fn234(m, G, av, eq+520680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ep+d*20)+8)) = i
	goto aO
aN:
	eo = m.G1
	Fn234(m, T, bb, eo+520712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	en = m.G1
	Fn234(m, ax, i, en+520696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(cC) {
		goto aT
	}
	em = m.G1
	Fn234(m, d, cC, em+520728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto L
U:
	bk = 0
	bl = ay + 4
	cK = bj << 2
aU:
	cL = *(*int32)(unsafe.Add(a, uint32(bl)))
	cM = (base.B2i32(uint32(cL) < uint32(x)) - base.B2i32(uint32(x) < uint32(cL))) & 255
	if cM == 1 {
		goto aV
	}
	if cM != 0 {
		bm = bk
		goto n
	}
	aD = 1
	K = f
	goto j
aW:
	bm = bj
	goto n
aV:
	cN = cK + -4
	if cN != 0 {
		bk = bk + 1
		bl = bl + 4
		cK = cN
		goto aU
	}
	goto aW
d:
	goto Q
O:
	cU = bo << 2
	if cU == 0 {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	base.MemoryCopy(m, cV+az<<2, cV, cU)
	goto d
R:
	cX = 0
	goto S
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, h, e, i, t, l, n, o, K, p, L, N, q, r, d int32
	var s, O, j, u, k, P, Q, R, S, T, v, U, w, c, V, x int32
	var y, z, W, A, B, X, Y, g, Z, C, f, D, E int32
	var F, G, H, I, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap int64
	J = m.G0
	b = J - 160
	m.G0 = b
	h = int32(uint32(l2-l1) >> 4)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = m.Env.PyList_New(m, h)
	a = m.M
	if e == 0 {
		goto g
	}
	if l2 == l1 {
		r = l1
		goto c
	}
	i = b + 120
	t = 0
	l = l1
	n = t
	o = t
h:
	Fn2187(m, b+112, l)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K != 1 {
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	f = b + 48
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	am = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 160
	return
j:
	Fn193(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	A = 8
	B = 12
	X = m.G1
	Y = m.G0
	g = Y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + B
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + A
	Z = m.G1
	C = Z + 595240
	Fn784(m, 0, g+A, C, g+B, C, X+202171, 205, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = m.G1
	Fn167(m, W+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if r == l2 {
		goto b
	}
	d = b + 120
	s = r
l:
	Fn2187(m, b+112, s)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if O != 1 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	f = b + 16
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if h != q {
		goto k
	}
	r = p
	goto c
i:
	p = l + 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(L+o))) = N
	q = n + 1
	if h+-1 == n {
		goto o
	}
	if p != l2 {
		l = p
		n = q
		o = o + 4
		goto h
	}
o:
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = m.Env.PyList_Append(m, e, j)
	a = m.M
	if -1 < u {
		goto e
	}
	k = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if k == 0 {
		goto p
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	if R == 2 {
		goto q
	}
	Fn187(m, b+159)
	a = m.M
q:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	if Q == T {
		goto j
	}
	v = 0
	U = m.G0
	w = 48
	c = U - w
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(v)
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(V)
	Fn3039(m, c+36, c+47)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ah
	m.G0 = c + w
	ai = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
e:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if 0 <= u {
		goto r
	}
	f = b + 16
	goto d
p:
	Fn189(m, b+16)
	a = m.M
	goto e
r:
	z = s + 16
	if z != l2 {
		s = z
		goto l
	}
	goto b
	goto b
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, u, d, v, i, j, w, e, x, f, y, z, A, B int32
	var C, g, k, D, l, b, E, h, n, o, p, q, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, r int64
	s = m.G0
	c = s - 96
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = m.Env.PyUnicode_FromStringAndSize(m, t, u)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn2187(m, c+8, l3)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 1 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto b
	}
a:
	m.G0 = c + 96
	return
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G1
	Fn167(m, F+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = m.Env.PyDict_SetItem(m, w, d, e)
	a = m.M
	if -1 < x {
		r = 0
		goto g
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto h
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	if A == 2 {
		goto i
	}
	Fn187(m, c+95)
	a = m.M
i:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	if z == C {
		goto f
	}
	g = c + 56
	k = 0
	D = m.G0
	l = 48
	b = D - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(E)
	Fn3039(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	m.G0 = b + l
j:
	h = c + 56
	P = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	r = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	goto b
h:
	Fn189(m, c+56)
	a = m.M
	goto j
}
func Fn3126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, dU, b, dV, aB, dW, bS, g, E, dX, bT, w, F, aC, bU, dY int32
	var dZ, bV, bW, G, bX, bY, aD, d, H, B, d0, aE, I, bZ, b0, d1 int32
	var h, aF, b1, b2, d2, b3, b4, aG, aH, d3, d4, d5, d6, d7, aI, b5 int32
	var aJ, J, b6, b7, d8, b8, b9, aK, ca, cb, cc, cd, ce, d9, ea, cf int32
	var aL, C, cg, eb, ch, ci, cj, ec, x, aM, ck, cl, ed, ee, cm, cn int32
	var co, i, cp, aN, ef, cq, eg, eh, c, aO, cr, aP, K, cs, ct, ei int32
	var j, aQ, cu, cv, ej, cw, cx, aR, aS, ek, el, em, en, eo, ep, L int32
	var N, cy, O, P, eq, k, aT, cz, cA, er, cB, cC, aU, aV, es, et int32
	var eu, ev, ew, aW, cD, ex, cE, aX, cF, D, Q, aY, R, cG, ey, l int32
	var aZ, cH, cI, ez, cJ, cK, a0, a1, eA, eB, eC, eD, eE, eF, eG, a2 int32
	var cL, a3, e, cM, a4, eH, S, T, cN, eI, n, a5, cO, cP, eJ, cQ int32
	var cR, a6, a7, eK, eL, eM, eN, eO, U, eP, a8, V, eQ, W, cS, cT int32
	var eR, o, a9, cU, cV, eS, cW, cX, ba, bb, eT, eU, eV, eW, eX, bc int32
	var cY, eY, y, bd, be, X, cZ, eZ, p, bf, c0, c1, e0, c2, c3, bg int32
	var bh, e1, e2, e3, e4, e5, e6, e7, Y, bi, Z, bj, aa, bk, ab, ac int32
	var ad, e8, q, bl, c4, c5, e9, c6, c7, bm, bn, fa, fb, fc, fd, fe int32
	var c8, ff, bo, c9, ae, da, af, ag, db, ah, ai, fg, r, bp, dc, dd int32
	var fh, de, df, bq, br, fi, fj, fk, fl, fm, fn, dg, bs, fo, bt, dh int32
	var di, dj, dk, dl, bu, bv, aj, ak, bw, dm, al, am, dn, an, ao, fp int32
	var s, bx, do, dp, fq, dq, dr, by, bz, fr, fs, ft, fu, fv, bA, fw int32
	var fx, bB, ds, dt, du, dv, dw, dx, dy, bC, dz, bD, ap, aq, dA, ar int32
	var as, fy, t, bE, dB, dC, fz, dD, dE, bF, bG, fA, fB, fC, fD, fE int32
	var at, fF, fG, bH, dF, bI, dG, z, bJ, au, av, dH, fH, u, bK, dI int32
	var dJ, fI, dK, dL, bL, bM, fJ, fK, fL, fM, fN, fO, aw, bN, fP, bO int32
	var ax, ay, az, aA, fQ, v, bP, dM, dN, fR, dO, dP, bQ, bR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, dQ, f, f0, f1 int32
	var f2, dR, dS, dT int64
	A = 0
	dU = m.G0
	b = dU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(dW)
	bS = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g != 0 {
		goto y
	}
	E = 4
z:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
a:
	Fn3816(m, b, b+24)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		goto B
	}
	aD = w
	d = 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if g != 0 {
		goto C
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 3 < uint32(d0-aE) {
		aI = aE
		goto f
	}
	I = b + 12
	bZ = 4
	b0 = 1
	d1 = m.G0
	h = d1 - 16
	m.G0 = h
	aF = bZ + aE
	if uint32(bZ) <= uint32(aF) {
		goto D
	}
	b1 = 0
	Fn257(m, b1, b1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	E = g + 2
	goto z
E:
	fY = m.G1
	fZ = m.G0
	dQ = 32
	f = fZ - dQ
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	f0 = m.G2
	dT = base.I64_extend_i32_u(f0+dQ) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dT | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dT | base.I64_extend_i32_u(f+12)
	f1 = m.G1
	Fn217(m, f1+1375, f+16, fY+571764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) <= uint32(be-y) {
		goto F
	}
	X = b + 12
	cZ = 1
	eZ = m.G0
	p = eZ - 16
	m.G0 = p
	bf = d + y
	if uint32(d) <= uint32(bf) {
		goto G
	}
	c0 = 0
	Fn257(m, c0, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	if g == c {
		D = aP
		Q = aP
		aY = 1
		goto i
	}
	K = b + 68
	cs = g - c
	ct = 1
	ei = m.G0
	j = ei - 16
	m.G0 = j
	aQ = cs + 0
	if uint32(cs) <= uint32(aQ) {
		goto H
	}
	cu = 0
	Fn257(m, cu, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eg = m.G1
	eh = m.G1
	Fn296(m, eh+76355, 43, eg+571780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cq = 1
	c = cn
	aO = cq
	cr = cq
	goto h
A:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ef
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f2
	m.G0 = b + 80
	return
B:
	aC = F + -1
	bU = aC + w
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if dY != 10 {
		aD = w
		d = F
		goto e
	}
	if aC != 0 {
		goto L
	}
	bW = -1
	G = 0
M:
	if G != 0 {
		goto N
	}
	bX = aC
O:
	if G != 0 {
		goto P
	}
	bY = w
Q:
	aD = bY
	d = bX
	goto e
L:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+-1))))
	if dZ == 13 {
		goto R
	}
	bV = 0
S:
	bW = F + -2
	G = bV
	goto M
R:
	bV = w
	goto S
N:
	bX = bW
	goto O
P:
	bY = G
	goto Q
C:
	if uint32(B) < 1000 {
		aL = 10
		C = B
		goto T
	}
	aJ = 10
	J = B
U:
	b6 = b + 68 + aJ
	b7 = -4
	d8 = m.G1
	b8 = d8 + 489912
	b9 = 10000
	aK = base.I32_div_u_s(J, b9)
	ca = J - aK*b9
	cb = 65535
	cc = 100
	cd = base.I32_div_u_s(ca&cb, cc)
	ce = 1
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+cd<<(uint(ce)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b6+b7))) = uint16(d9)
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(b8+(ca-cd*cc)&cb<<(uint(ce)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(b6+-2))) = uint16(ea)
	cf = aJ + b7
	if 9999999 < uint32(J) {
		aJ = cf
		J = aK
		goto U
	}
	aL = cf
	C = aK
T:
	if 9 < uint32(C) {
		goto V
	}
	x = aL
	aM = C
W:
	if B == 0 {
		goto X
	}
	if aM == 0 {
		goto Y
	}
X:
	ck = x + -1
	cl = b + 68 + ck
	ed = m.G1
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+489912+aM<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(ee)
	co = cl
	i = 11 - x
	cp = base.B2i32(ck == 10)
Z:
	aN = m.Env.Malloc(m, i)
	a = m.M
	if aN == 0 {
		goto J
	}
	if i == 0 {
		goto aa
	}
	base.MemoryCopy(m, aN, co, i)
aa:
	if uint32(g) < uint32(i) {
		goto I
	}
	c = i
	aO = aN
	cr = cp
	goto h
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b5+aI))) = 538976288
	y = aI + 4
	bd = b5
	goto g
ab:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = d7
	goto f
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b3 = 8
	b4 = b2 << 1
	if uint32(aF) < uint32(b4) {
		goto ac
	}
	aG = aF
ad:
	if uint32(aG) < uint32(b3) {
		goto ae
	}
	aH = aG
af:
	Fn3691(m, h+4, b2, d2, aH, b0, b0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d3 != 1 {
		goto ag
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn257(m, d4, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aG = b4
	goto ad
ae:
	aH = b3
	goto af
ag:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d6
	m.G0 = h + 16
	goto ab
V:
	cg = aL + -2
	eb = m.G1
	ch = 65535
	ci = 100
	cj = base.I32_div_u_s(C&ch, ci)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(eb+489912+(C-cj*ci)&ch<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+68+cg))) = uint16(ec)
	x = cg
	aM = cj
	goto W
Y:
	cm = 10
	cn = cm - x
	if x == cm {
		goto K
	}
	co = b + 68 + x
	i = cn
	cp = 0
	goto Z
i:
	if uint32(c) <= uint32(Q-D) {
		goto ah
	}
	R = b + 68
	cG = 1
	ey = m.G0
	l = ey - 16
	m.G0 = l
	aZ = c + D
	if uint32(c) <= uint32(aZ) {
		goto ai
	}
	cH = 0
	Fn257(m, cH, cH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = ep
	N = eo
	cy = 0 - g + c
ak:
	if L != N {
		aW = N
		goto j
	}
	O = b + 68
	P = 1
	eq = m.G0
	k = eq - 16
	m.G0 = k
	aT = P + N
	if uint32(P) <= uint32(aT) {
		goto al
	}
	cz = 0
	Fn257(m, cz, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	ej = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cw = 8
	cx = cv << 1
	if uint32(aQ) < uint32(cx) {
		goto am
	}
	aR = aQ
an:
	if uint32(aR) < uint32(cw) {
		goto ao
	}
	aS = aR
ap:
	Fn3691(m, j+4, cv, ej, aS, ct, ct)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ek != 1 {
		goto aq
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)+8))
	em = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, el, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aR = cx
	goto an
ao:
	aS = cw
	goto ap
aq:
	en = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = aS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = en
	m.G0 = j + 16
	goto aj
ar:
	D = aX
	Q = aW
	aY = cD
	goto i
j:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ex = 32
	*(*uint8)(unsafe.Add(a, uint32(cD+L))) = uint8(ex)
	cE = 1
	aX = L + cE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	cF = cy + cE
	if cF != 0 {
		L = aX
		N = aW
		cy = cF
		goto ak
	}
	goto ar
as:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aW = ew
	goto j
al:
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	er = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cB = 8
	cC = cA << 1
	if uint32(aT) < uint32(cC) {
		goto at
	}
	aU = aT
au:
	if uint32(aU) < uint32(cB) {
		goto av
	}
	aV = aU
aw:
	Fn3691(m, k+4, cA, er, aV, P, P)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if es != 1 {
		goto ax
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, et, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aU = cC
	goto au
av:
	aV = cB
	goto aw
ax:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ev
	m.G0 = k + 16
	goto as
k:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(e) <= uint32(eH-S) {
		goto ay
	}
	T = b + 12
	cN = 1
	eI = m.G0
	n = eI - 16
	m.G0 = n
	a5 = e + S
	if uint32(e) <= uint32(a5) {
		goto az
	}
	cO = 0
	Fn257(m, cO, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if c == 0 {
		goto aA
	}
	base.MemoryCopy(m, a3+a2, aO, c)
aA:
	m.Env.Free(m, aO)
	a = m.M
	e = a2 + c
	cM = cL
	a4 = a3
	goto k
ah:
	if cr != 0 {
		e = D
		cM = Q
		a4 = aY
		goto k
	}
	a2 = D
	cL = Q
	a3 = aY
	goto l
aB:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = eG
	cL = eE
	a3 = eF
	goto l
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	ez = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cJ = 8
	cK = cI << 1
	if uint32(aZ) < uint32(cK) {
		goto aC
	}
	a0 = aZ
aD:
	if uint32(a0) < uint32(cJ) {
		goto aE
	}
	a1 = a0
aF:
	Fn3691(m, l+4, cI, ez, a1, cG, cG)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if eA != 1 {
		goto aG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, eB, eC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	a0 = cK
	goto aD
aE:
	a1 = cJ
	goto aF
aG:
	eD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = a1
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = eD
	m.G0 = l + 16
	goto aB
b:
	V = a8 + e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	if cM == 0 {
		goto aH
	}
	m.Env.Free(m, a4)
	a = m.M
aH:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1 < uint32(eQ-V) {
		bc = V
		goto m
	}
	W = b + 12
	cS = 2
	cT = 1
	eR = m.G0
	o = eR - 16
	m.G0 = o
	a9 = cS + V
	if uint32(cS) <= uint32(a9) {
		goto aI
	}
	cU = 0
	Fn257(m, cU, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if e == 0 {
		a8 = U
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, eP+U, a4, e)
	a8 = U
	goto b
ay:
	if e == 0 {
		a8 = S
		goto b
	}
	U = S
	goto n
aJ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = eO
	goto n
az:
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	eJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cQ = 8
	cR = cP << 1
	if uint32(a5) < uint32(cR) {
		goto aK
	}
	a6 = a5
aL:
	if uint32(a6) < uint32(cQ) {
		goto aM
	}
	a7 = a6
aN:
	Fn3691(m, n+4, cP, eJ, a7, cN, cN)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eK != 1 {
		goto aO
	}
	eL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a6 = cR
	goto aL
aM:
	a7 = cQ
	goto aN
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = a7
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eN
	m.G0 = n + 16
	goto aJ
m:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eY = 8250
	*(*uint16)(unsafe.Add(a, uint32(cY+bc))) = uint16(eY)
	y = bc + 2
	bd = cY
	goto g
aP:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = eX
	goto m
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(W)))
	eS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cW = 8
	cX = cV << 1
	if uint32(a9) < uint32(cX) {
		goto aQ
	}
	ba = a9
aR:
	if uint32(ba) < uint32(cW) {
		goto aS
	}
	bb = ba
aT:
	Fn3691(m, o+4, cV, eS, bb, cT, cT)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if eT != 1 {
		goto aU
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, eU, eV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ba = cX
	goto aR
aS:
	bb = cW
	goto aT
aU:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = eW
	m.G0 = o + 16
	goto aP
c:
	ab = bj + d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	if aa != ab {
		c8 = bk
		goto o
	}
	ac = b + 12
	ad = 1
	e8 = m.G0
	q = e8 - 16
	m.G0 = q
	bl = ad + aa
	if uint32(ad) <= uint32(bl) {
		goto aV
	}
	c4 = 0
	Fn257(m, c4, c4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if d == 0 {
		bj = Y
		aa = bi
		bk = Z
		goto c
	}
	base.MemoryCopy(m, Z+Y, aD, d)
	bj = Y
	aa = bi
	bk = Z
	goto c
F:
	if d == 0 {
		bj = y
		aa = be
		bk = bd
		goto c
	}
	Y = y
	bi = be
	Z = bd
	goto p
aW:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = e7
	bi = e5
	Z = e6
	goto p
G:
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	e0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c2 = 8
	c3 = c1 << 1
	if uint32(bf) < uint32(c3) {
		goto aX
	}
	bg = bf
aY:
	if uint32(bg) < uint32(c2) {
		goto aZ
	}
	bh = bg
a0:
	Fn3691(m, p+4, c1, e0, bh, cZ, cZ)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if e1 != 1 {
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, e2, e3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bg = c3
	goto aY
aZ:
	bh = c2
	goto a0
a1:
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = bh
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = e4
	m.G0 = p + 16
	goto aW
o:
	ff = 10
	*(*uint8)(unsafe.Add(a, uint32(c8+ab))) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab + 1
	if uint32(bT) <= uint32(H) {
		goto E
	}
	bo = dX + H*12
	c9 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if c9 == 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967296
	if E == ae {
		dj = c9
		dk = ae
		goto q
	}
	da = 0
	af = da
	ag = da
	db = 1
a2:
	if af != ag {
		dg = ag
		bs = db
		goto r
	}
	ah = b + 68
	ai = 1
	fg = m.G0
	r = fg - 16
	m.G0 = r
	bp = ai + ag
	if uint32(ai) <= uint32(bp) {
		goto a3
	}
	dc = 0
	Fn257(m, dc, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c8 = fe
	goto o
aV:
	c5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	e9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c6 = 8
	c7 = c5 << 1
	if uint32(bl) < uint32(c7) {
		goto a5
	}
	bm = bl
a6:
	if uint32(bm) < uint32(c6) {
		goto a7
	}
	bn = bm
a8:
	Fn3691(m, q+4, c5, e9, bn, ad, ad)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if fa != 1 {
		goto a9
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, fb, fc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bm = c7
	goto a6
a7:
	bn = c6
	goto a8
a9:
	fd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = fd
	m.G0 = q + 16
	goto a4
s:
	if bI == -1 {
		goto a
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	dG = base.I32_wrap_i64(dR)
	dS = int64(uint64(dR) >> 32)
	z = base.I32_wrap_i64(dS)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(z) <= uint32(bJ-au) {
		goto ba
	}
	av = b + 12
	dH = 1
	fH = m.G0
	u = fH - 16
	m.G0 = u
	bK = z + au
	if uint32(z) <= uint32(bK) {
		goto bb
	}
	dI = 0
	Fn257(m, dI, dI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dl = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bu = E
	bv = dk
	aj = ae
	ak = dl
bc:
	bw = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dm = bw + -1
	if uint32(dm) <= uint32(aj) {
		dt = bu
		du = bv
		dv = aj
		goto t
	}
	al = bu
	am = bv
	dn = aj ^ -1 + bw
bd:
	if al != am {
		bA = am
		goto u
	}
	an = b + 68
	ao = 1
	fp = m.G0
	s = fp - 16
	m.G0 = s
	bx = ao + am
	if uint32(ao) <= uint32(bx) {
		goto be
	}
	do = 0
	Fn257(m, do, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	di = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if di == 0 {
		bI = dh
		goto s
	}
	dj = di
	dk = dh
	goto q
r:
	fo = 32
	*(*uint8)(unsafe.Add(a, uint32(bs+af))) = uint8(fo)
	bt = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != bt {
		af = bt
		ag = dg
		db = bs
		goto a2
	}
	goto bf
bg:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dg = fn
	bs = fm
	goto r
a3:
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	fh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	de = 8
	df = dd << 1
	if uint32(bp) < uint32(df) {
		goto bh
	}
	bq = bp
bi:
	if uint32(bq) < uint32(de) {
		goto bj
	}
	br = bq
bk:
	Fn3691(m, r+4, dd, fh, br, ai, ai)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if fi != 1 {
		goto bl
	}
	fj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, fj, fk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bq = df
	goto bi
bj:
	br = de
	goto bk
bl:
	fl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(ah))) = br
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = fl
	m.G0 = r + 16
	goto bg
bm:
	bI = at
	goto s
t:
	dw = ak + 24
	dx = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	dy = dx - bw
	if uint32(dx) < uint32(dy) {
		goto bn
	}
	bC = dy
bo:
	dz = 1
	if uint32(dz) < uint32(bC) {
		goto bp
	}
	bD = dz
bq:
	ap = dt
	aq = du
	dA = bD
br:
	if ap != aq {
		at = aq
		goto v
	}
	ar = b + 68
	as = 1
	fy = m.G0
	t = fy - 16
	m.G0 = t
	bE = as + aq
	if uint32(as) <= uint32(bE) {
		goto bs
	}
	dB = 0
	Fn257(m, dB, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	dt = bB
	du = bA
	dv = dm
	goto t
u:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fx = 32
	*(*uint8)(unsafe.Add(a, uint32(fw+al))) = uint8(fx)
	bB = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	ds = dn + -1
	if ds != 0 {
		al = bB
		am = bA
		dn = ds
		goto bd
	}
	goto bt
bu:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bA = fv
	goto u
be:
	dp = *(*int32)(unsafe.Add(a, uint32(an)))
	fq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dq = 8
	dr = dp << 1
	if uint32(bx) < uint32(dr) {
		goto bv
	}
	by = bx
bw:
	if uint32(by) < uint32(dq) {
		goto bx
	}
	bz = by
by:
	Fn3691(m, s+4, dp, fq, bz, ao, ao)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if fr != 1 {
		goto bz
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, fs, ft)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	by = dr
	goto bw
bx:
	bz = dq
	goto by
bz:
	fu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fu
	m.G0 = s + 16
	goto bu
bn:
	bC = 0
	goto bo
bp:
	bD = bC
	goto bq
bA:
	if dw != dl+dj*24 {
		bu = bH
		bv = at
		aj = bD + dv
		ak = dw
		goto bc
	}
	goto bm
v:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fG = 94
	*(*uint8)(unsafe.Add(a, uint32(fF+ap))) = uint8(fG)
	bH = ap + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	dF = dA + -1
	if dF != 0 {
		ap = bH
		aq = at
		dA = dF
		goto br
	}
	goto bA
bB:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = fE
	goto v
bs:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	fz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dD = 8
	dE = dC << 1
	if uint32(bE) < uint32(dE) {
		goto bC
	}
	bF = bE
bD:
	if uint32(bF) < uint32(dD) {
		goto bE
	}
	bG = bF
bF:
	Fn3691(m, t+4, dC, fz, bG, as, as)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fA != 1 {
		goto bG
	}
	fB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, fB, fC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	bF = dE
	goto bD
bE:
	bG = dD
	goto bF
bG:
	fD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bG
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fD
	m.G0 = t + 16
	goto bB
d:
	ay = bO + z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ax != ay {
		goto w
	}
	az = b + 12
	aA = 1
	fQ = m.G0
	v = fQ - 16
	m.G0 = v
	bP = aA + ax
	if uint32(aA) <= uint32(bP) {
		goto bH
	}
	dM = 0
	Fn257(m, dM, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if z == 0 {
		bO = aw
		ax = bN
		goto d
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, fP+aw, dG, z)
	bO = aw
	ax = bN
	goto d
ba:
	if dS == 0 {
		bO = au
		ax = bJ
		goto d
	}
	aw = au
	bN = bJ
	goto x
bI:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = fO
	bN = fN
	goto x
bb:
	dJ = *(*int32)(unsafe.Add(a, uint32(av)))
	fI = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dK = 8
	dL = dJ << 1
	if uint32(bK) < uint32(dL) {
		goto bJ
	}
	bL = bK
bK:
	if uint32(bL) < uint32(dK) {
		goto bL
	}
	bM = bL
bM:
	Fn3691(m, u+4, dJ, fI, bM, dH, dH)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if fJ != 1 {
		goto bN
	}
	fK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, fK, fL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	bL = dL
	goto bK
bL:
	bM = dK
	goto bM
bN:
	fM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = bM
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = fM
	m.G0 = u + 16
	goto bI
w:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fX = 10
	*(*uint8)(unsafe.Add(a, uint32(fW+ay))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay + 1
	if bI == 0 {
		goto a
	}
	m.Env.Free(m, dG)
	a = m.M
	goto a
bH:
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	fR = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dO = 8
	dP = dN << 1
	if uint32(bP) < uint32(dP) {
		goto bO
	}
	bQ = bP
bP:
	if uint32(bQ) < uint32(dO) {
		goto bQ
	}
	bR = bQ
bR:
	Fn3691(m, v+4, dN, fR, bR, aA, aA)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if fS != 1 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, fT, fU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	bQ = dP
	goto bP
bQ:
	bR = dO
	goto bR
bS:
	fV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = bR
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fV
	m.G0 = v + 16
	goto w
}
func Fn3214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, v, w, x, P, y, e, z, i, Q, R, j, S, T, U int32
	var V, W, k, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var A, f, B, l, ak, C, al, n, am, an, ao, ap, aq, o, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, D, g, E, p, aE int32
	var F, aF, q, aG, aH, aI, aJ, aK, r, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, G, h, H, s, aY, I, aZ, t, a0, a1 int32
	var a2, a3, a4, u, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, J, bm, bn, bo, bp, bq, br, bs, K, L, N int32
	var d, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, c int32
	var bT, bU, bV, bW int64
	O = m.G0
	b = O - 32
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = v + -7
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	switch x {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	}
	P = m.G1
	y = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Q = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, P+462085, 4)
	a = m.M
	if Q != 0 {
		c = y
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if R&128 != 0 {
		goto p
	}
	j = 1
	S = m.G1
	T = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, S+75301, j)
	a = m.M
	if T != 0 {
		c = j
		goto a
	}
	U = Fn3294(m, l0, l1)
	a = m.M
	if U == 0 {
		goto b
	}
	c = j
a:
	m.G0 = b + 32
	return c & 1
o:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, bP, bO+462103, 17)
	a = m.M
	c = bS
	goto a
n:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, bK, bJ+462059, 11)
	a = m.M
	c = bN
	goto a
m:
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, bF, bE+462053, 6)
	a = m.M
	c = bI
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 4
	J = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bp = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, bm, J+462089, 5)
	a = m.M
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	br = m.G2
	bs = Fn302(m, b+16, J+462094, 9, b, br+361)
	a = m.M
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	N = K | L
	if K != 1 {
		c = N
		goto a
	}
	if L&1 != 0 {
		c = N
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bt&128 != 0 {
		goto q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, bv, bu+75474, 2)
	a = m.M
	c = by
	goto a
k:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, bi, bh+459996, 10)
	a = m.M
	c = bl
	goto a
j:
	aX = m.G1
	G = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aY = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, aX+459983, 10)
	a = m.M
	if aY != 0 {
		c = G
		goto a
	}
	I = l0 + 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aZ&128 != 0 {
		goto r
	}
	t = 1
	a0 = m.G1
	a1 = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, a0+75301, t)
	a = m.M
	if a1 != 0 {
		c = t
		goto a
	}
	a2 = Fn3718(m, I, l1)
	a = m.M
	if a2 == 0 {
		goto c
	}
	c = t
	goto a
i:
	aD = m.G1
	D = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aE = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, aD+462070, 12)
	a = m.M
	if aE != 0 {
		c = D
		goto a
	}
	F = l0 + 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aF&128 != 0 {
		goto s
	}
	q = 1
	aG = m.G1
	aH = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, aG+75301, q)
	a = m.M
	if aH != 0 {
		c = q
		goto a
	}
	aI = Fn3717(m, F, l1)
	a = m.M
	if aI == 0 {
		goto d
	}
	c = q
	goto a
h:
	aj = m.G1
	A = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ak = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, aj+462037, 7)
	a = m.M
	if ak != 0 {
		c = A
		goto a
	}
	C = l0 + 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if al&128 != 0 {
		goto t
	}
	n = 1
	am = m.G1
	an = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, am+75301, n)
	a = m.M
	if an != 0 {
		c = n
		goto a
	}
	ao = Fn3716(m, C, l1)
	a = m.M
	if ao == 0 {
		goto e
	}
	c = n
	goto a
f:
	x = 0
	goto g
b:
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, ae+209296, 1)
	a = m.M
	c = ai
	goto a
p:
	V = m.G1
	W = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, e, V+75302, 2)
	a = m.M
	if W != 0 {
		c = y
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X + 521948
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Y = Fn3294(m, l0, b+16)
	a = m.M
	if Y != 0 {
		c = k
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aa, Z+75299, 2)
	a = m.M
	if ad != 0 {
		c = k
		goto a
	}
	goto b
e:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, az, ay+209296, 1)
	a = m.M
	c = aC
	goto a
t:
	ap = m.G1
	aq = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, ap+75302, 2)
	a = m.M
	if aq != 0 {
		c = A
		goto a
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 521948
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	as = Fn3716(m, C, b+16)
	a = m.M
	if as != 0 {
		c = o
		goto a
	}
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, at+75299, 2)
	a = m.M
	if ax != 0 {
		c = o
		goto a
	}
	goto e
d:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aW = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS+209296, 1)
	a = m.M
	c = aW
	goto a
s:
	aJ = m.G1
	aK = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, g, aJ+75302, 2)
	a = m.M
	if aK != 0 {
		c = D
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 521948
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aM = Fn3717(m, F, b+16)
	a = m.M
	if aM != 0 {
		c = r
		goto a
	}
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, aN+75299, 2)
	a = m.M
	if aR != 0 {
		c = r
		goto a
	}
	goto d
c:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, bd, bc+209296, 1)
	a = m.M
	c = bg
	goto a
r:
	a3 = m.G1
	a4 = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, a3+75302, 2)
	a = m.M
	if a4 != 0 {
		c = G
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + 521948
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	a6 = Fn3718(m, I, b+16)
	a = m.M
	if a6 != 0 {
		c = u
		goto a
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, a7+75299, 2)
	a = m.M
	if bb != 0 {
		c = u
		goto a
	}
	goto c
q:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, bA, bz+208778, 1)
	a = m.M
	c = bD
	goto a
}
func Fn3448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, aA, aB, aC, E, F, aD, aE, G, q, r, s, H, aF, n int32
	var aG, aH, I, J, aI, e, aJ, aK, aL, aM, aN, K, L, N, aO, O int32
	var aP, P, o, c, d, k, Q, aQ, aR, t, R, S, T, U, V, l int32
	var aS, W, X, Y, aT, aU, aV, u, Z, aW, aa, ab, aX, aY, ac, v int32
	var ad, w, x, aZ, p, a0, a1, a2, a3, ae, af, ag, ah, a4, f, a5 int32
	var a6, ai, aj, a7, a8, ak, y, z, A, al, a9, am, ba, bb, bc, an int32
	var ao, ap, aq, bd, be, bf, bg, ar, B, as, bh, g, bi, bj, bk, bl int32
	var at, bm, h, bn, bo, bp, bq, C, au, br, i, bs, av, D, aw, bt int32
	var j, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, ax, bD, ay int64
	az = m.G0
	b = az - 64
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aA == 0 {
		goto i
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aB == 1 {
		goto j
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bv^2|bw == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aC == 2 {
		goto l
	}
	E = l2 + 216
	F = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F)+354)))
	if aD != 1 {
		G = 0
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+355)))
	G = aE
m:
	Fn3162(m, b, l1, E, l3)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == 2 {
		n = q
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r&G&1 == 0 {
		K = q
		L = r
		N = s
		goto d
	}
	Fn3161(m, b+48, l3, q, s, s, l1, E)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if H != 2 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = aF
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(aG) < 2 {
		goto p
	}
	aH = m.G2
	I = 32
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(aH+369)<<32 | base.I64_extend_i32_u(b+I)
	J = m.G1
	aI = m.G0
	e = aI - I
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J + 3000
	aJ = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J + 534108
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	av = m.G2
	D = 32
	ay = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(av+D)<<(uint(ay)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(av+358)<<(uint(ay)%64) | base.I64_extend_i32_u(b+D)
	aw = m.G1
	bt = m.G0
	j = bt - D
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aw + 1606
	bu = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aw + 526796
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn2772(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(C) {
		goto b
	}
	if uint32(C+1) < uint32(d) {
		goto b
	}
	au = m.G1
	br = m.G0
	i = br - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au + 208036
	bs = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = au + 530824
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2772(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
r:
	Fn3334(m, b, l1, l2, l3)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if bq != 1 {
		goto s
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bD, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
t:
	bo = m.G1
	bp = m.G1
	Fn296(m, bp+76355, 43, bo+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
v:
	bl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(bl+369)<<32 | base.I64_extend_i32_u(b+44)
	at = m.G1
	bm = m.G0
	h = bm - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at + 3000
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = at + 534108
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bj = m.G1
	bk = m.G1
	Fn296(m, bk+76355, 43, bj+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	ar = m.G2
	B = 32
	ax = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(ar+B)<<(uint(ax)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(ar+358)<<(uint(ax)%64) | base.I64_extend_i32_u(b+B)
	as = m.G1
	bh = m.G0
	g = bh - B
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = as + 1606
	bi = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = as + 526796
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bf = m.G1
	bg = m.G1
	Fn296(m, bg+76355, 43, bf+530840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bd = m.G1
	be = m.G1
	Fn296(m, be+76355, 43, bd+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aq = m.G1
	Fn217(m, aq+211340, 81, aq+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if W&1 != 0 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if a6 == 2 {
		goto t
	}
	ai = l2 + 216
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+354)))
	if a7 != 1 {
		ak = 0
		goto z
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+355)))
	ak = a8
z:
	Fn3162(m, b, l1, ai, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 2 {
		am = y
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z&ak&1 == 0 {
		an = y
		ao = z
		ap = A
		goto f
	}
	Fn3161(m, b+48, l3, y, A, A, l1, ai)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al != 2 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am = a9
A:
	Fn3336(m, am)
	a = m.M
	Fn3334(m, b, l1, l2, l3)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba != 1 {
		goto C
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bC, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if uint32(c) < uint32(k) {
		goto e
	}
	if uint32(k+1) < uint32(u) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	Z = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aW == Z {
		goto w
	}
	aa = l2 + 216
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+354)))
	if aX != 1 {
		ac = 0
		goto E
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+355)))
	ac = aY
E:
	Fn3162(m, b+48, l1, aa, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ad == 2 {
		p = v
		goto g
	}
	if ad != 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac&1 != 0 {
		goto F
	}
	ae = 1
	af = w
	ag = v
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = aO + (aP+-1)&-8 + 8
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+20))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, P, o, c, d, k)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ != 1 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if aR&1 == 0 {
		goto I
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	R = m.G1
	Fn217(m, R+211340, 81, R+530856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	goto a
o:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	K = aN
	L = H
	N = aM
	goto d
p:
	m.Env.Free(m, n)
	a = m.M
	Fn3334(m, b, l1, l2, l3)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if aL != 1 {
		goto J
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(by, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	Fn3334(m, b, l1, l2, l3)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK != 1 {
		goto H
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bx, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
K:
	aU = m.G1
	aV = m.G1
	Fn296(m, aV+76355, 43, aU+530808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
I:
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz^2|bA == 0 {
		goto q
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	T = 0
	U = d
L:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if uint32(c) < uint32(l) {
		goto b
	}
	if uint32(l+1) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aS == 2 {
		goto x
	}
	Fn3330(m, b+48, l1+656, l2+408, b, T)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	X = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if X == 2 {
		goto y
	}
	if X&1 != 0 {
		goto D
	}
	if uint32(k) <= uint32(U) {
		goto c
	}
	if V == -1 {
		goto K
	}
	Y = V + 1
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, P, o, c, Y, k)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != 0 {
		T = l
		U = Y
		goto L
	}
	goto c
h:
	ah = m.G1
	a4 = m.G0
	f = a4 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah + 209530
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ah + 533612
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if x == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = x
	af = a2
	ag = a3
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 2 <= uint32(a0) {
		goto v
	}
	m.Env.Free(m, p)
	a = m.M
	Fn3334(m, b+48, l1, l2, l3)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a1 == 0 {
		goto u
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(bB, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	Fn3161(m, b+32, b, v, w, w, l1, aa)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x != 2 {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = aZ
	goto g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto a
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	an = bc
	ao = al
	ap = bb
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
