//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p88"
	"unsafe"
)

func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cs, b, h, z, U, az, V, aA, ct, cu, W, aB, X, Y, Z int32
	var aC, aD, aa, ab, aE, cv, aF, aG, cw, cx, ac, aH, ad, aI, cy, aJ int32
	var cz, cA, aK, cB, aL, cC, aM, A, aN, cD, aO, cE, aP, B, aQ, cF int32
	var aR, cG, aS, C, aT, cH, aU, cI, aV, D, aW, cJ, aX, cK, aY, E int32
	var aZ, cL, a0, cM, a1, F, a2, cN, a3, cO, a4, G, a5, cP, a6, cQ int32
	var a7, H, a8, cR, a9, cS, ba, I, bb, cT, bc, cU, bd, J, be, bf int32
	var ae, af, cV, bg, bh, ag, i, j, cW, cX, cY, cZ, bi, K, bj, bk int32
	var ah, bl, c0, ai, c1, bm, c2, bn, aj, bo, c3, bp, c4, bq, ak, br int32
	var c5, bs, c6, bt, al, bu, c7, bv, c8, bw, am, bx, c9, by, da, bz int32
	var an, bA, db, bB, dc, bC, ao, bD, dd, bE, de, bF, ap, bG, df, bH int32
	var dg, bI, aq, bJ, dh, bK, di, bL, ar, bM, dj, bN, dk, bO, e, n int32
	var o, p, q, r, s, t, u, v, dl, w, dm, dn, do, k, dp, bP int32
	var bQ, bR, dq, dr, ds, bS, bT, dt, L, du, N, dv, dw, d, bU, bV int32
	var dx, dy, O, bW, as, bX, bY, bZ, b0, b1, dz, dA, c, l, at, b2 int32
	var au, dB, g, b3, dC, dD, P, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, av, cg, ch, ci, f, cj, aw, ax, Q, ck, cl, cm, x int32
	var R, dE, dF, dG, ay, S, cn, co, cp, cq, cr int32
	var y, dH, dI, dJ, dK, dL, dM int64
	_, _, _ = dp, ds, dG
	T = 0
	cs = m.G0
	b = cs - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	h = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	if l3 == T {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10321
	dp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	bP = k + 6388
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	if l2 < 1 {
		goto y
	}
	bQ = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	if l2 < 1 {
		goto A
	}
	bR = k + 27185
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, k+122245, b)
	a = m.M
d:
	ay = 0
C:
	S = *(*int32)(unsafe.Add(a, uint32(b+112+ay)))
	if S == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto f
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
f:
	cp = ay + 4
	if cp != 44 {
		ay = cp
		goto C
	}
	cq = m.G1
	Fn646(m, cq+10194, 329, cq+3939)
	a = m.M
	cr = 0
D:
	m.G0 = b + 160
	return cr
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 122704
	dE = m.G10
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, R+122245, b+32)
	a = m.M
	goto d
E:
	x = i + 2
	goto b
F:
	x = i + 3
	goto b
g:
	ax = 0
G:
	Q = *(*int32)(unsafe.Add(a, uint32(b+112+ax)))
	if Q == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto h
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	cm = ax + 4
	if cm != 44 {
		ax = cm
		goto G
	}
	cr = aw
	goto D
a:
	cj = m.G1
	Fn646(m, cj+10194, f, cj+3939)
	a = m.M
	aw = 0
	goto g
m:
	dt = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[6])))
	du = *(*int32)(unsafe.Add(a, uint32(w)+4))
	N = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bT == 0 {
		goto H
	}
	if N == 0 {
		goto I
	}
	dv = m.T0[N].(func(*base.Module, int32, int32) int32)(m, w, L)
	a = m.M
	d = dv
J:
	bU = 345
	if d == 0 {
		f = bU
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bV + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	O = m.Env.PyObject_VectorcallMethod(m, dy, b+64, int32(-2147483646), int32(0))
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto i
	}
	as = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		bY = as
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto i
	}
	bY = bX
L:
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if O == 0 {
		f = bU
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b0 {
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	if b1 == 0 {
		cc = O
		goto n
	}
e:
	cd = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
		aw = cd
		goto g
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce + 1
	aw = cf
	goto g
M:
	bS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bS {
		bT = bS
		goto m
	}
	f = 344
	goto a
c:
	dl = m.G22
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e == dl {
		goto o
	}
	dm = m.G21
	if e == dm {
		goto o
	}
	dn = m.G5
	if e != dn {
		goto M
	}
o:
	do = m.G22
	bT = base.B2i32(e == do)
	goto m
j:
	switch l2 + -1 {
	case 0:
		bk = T
		goto p
	case 1:
		goto N
	default:
		goto v
	}
k:
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if cu&4 == 0 {
		goto O
	}
	W = l2 << 2
	aB = l1 + W
	X = b + 64 + W
	Y = 0
P:
	Z = Y << 2
	aC = *(*int32)(unsafe.Add(a, uint32(l3+16+Z)))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if aD == 0 {
		goto Q
	}
	aa = X + 4
	ab = b + 112 + W
	aE = aD
R:
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cv == aC {
		goto S
	}
	aF = 4
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aG != 0 {
		aa = aa + aF
		ab = ab + aF
		aE = aG
		goto R
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cw = m.G1
	cx = Fn693(m, aC, b+64, X, b+156, cw+10321)
	a = m.M
	switch cx + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto T
	}
q:
	aJ = Y + 1
	if aJ != z {
		Y = aJ
		goto P
	}
U:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK != 0 {
		A = aK
		goto V
	}
	cB = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < aL {
		goto W
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = aL + 1
W:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	A = aM
V:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN != 0 {
		B = aN
		goto X
	}
	cD = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aO {
		goto Y
	}
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(cE))) = aO + 1
Y:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	B = aP
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aQ != 0 {
		C = aQ
		goto Z
	}
	cF = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < aR {
		goto aa
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = aR + 1
aa:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	C = aS
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aT != 0 {
		D = aT
		goto ab
	}
	cH = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < aU {
		goto ac
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = aU + 1
ac:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	D = aV
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aW != 0 {
		E = aW
		goto ad
	}
	cJ = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aX {
		goto ae
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aX + 1
ae:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	E = aY
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aZ != 0 {
		F = aZ
		goto af
	}
	cL = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a0 {
		goto ag
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a0 + 1
ag:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	F = a1
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a2 != 0 {
		G = a2
		goto ah
	}
	cN = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < a3 {
		goto ai
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = a3 + 1
ai:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	G = a4
ah:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 != 0 {
		H = a5
		goto aj
	}
	cP = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < a6 {
		goto ak
	}
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a6 + 1
ak:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	H = a7
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a8 != 0 {
		I = a8
		goto al
	}
	cR = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a9 {
		goto am
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a9 + 1
am:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	I = ba
al:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bb != 0 {
		J = bb
		goto an
	}
	cT = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < bc {
		goto ao
	}
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(cU))) = bc + 1
ao:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	J = bd
an:
	if 0 < l2 {
		e = A
		n = D
		o = F
		p = E
		q = C
		r = G
		s = H
		t = B
		u = I
		v = J
		goto c
	}
	be = (1 - l2) & 3
	if be == 0 {
		ag = l2
		goto ap
	}
	bf = be
	ae = l2
	af = b + 112 + l2<<2
aq:
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if cV == 0 {
		x = ae
		goto b
	}
	bg = ae + 1
	bh = bf + -1
	if bh != 0 {
		bf = bh
		ae = bg
		af = af + 4
		goto aq
	}
	ag = bg
ap:
	if uint32(l2+2) < 3 {
		e = A
		n = D
		o = F
		p = E
		q = C
		r = G
		s = H
		t = B
		u = I
		v = J
		goto c
	}
	i = ag
	j = b + 112 + ag<<2
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	if cW == 0 {
		x = i
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cX != 0 {
		goto as
	}
	x = i + 1
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	goto k
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	goto l
O:
	cz = m.G1
	cA = Fn694(m, l3, b+64, b+112, l2, z, cz+10321, 1)
	a = m.M
	if cA < 0 {
		goto d
	}
	goto U
T:
	ad = *(*int32)(unsafe.Add(a, uint32(aB+Z)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
av:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cy<<2))) = ad
	goto q
S:
	ac = *(*int32)(unsafe.Add(a, uint32(aB+Z)))
	aH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto q
as:
	cY = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if cY == 0 {
		goto E
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if cZ == 0 {
		goto F
	}
	bi = i + 4
	if bi != 1 {
		i = bi
		j = j + 16
		goto ar
	}
	e = A
	n = D
	o = F
	p = E
	q = C
	r = G
	s = H
	t = B
	u = I
	v = J
	goto c
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bl {
		ai = bk
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ai = c0
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	if ai != 0 {
		aj = ai
		goto ay
	}
	c1 = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bm {
		goto az
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bm + 1
az:
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	aj = bn
ay:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		ak = bo
		goto aA
	}
	c3 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bp {
		goto aB
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bp + 1
aB:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	ak = bq
aA:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br != 0 {
		al = br
		goto aC
	}
	c5 = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bs {
		goto aD
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bs + 1
aD:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	al = bt
aC:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bu != 0 {
		am = bu
		goto aE
	}
	c7 = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bv {
		goto aF
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = bv + 1
aF:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	am = bw
aE:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bx != 0 {
		an = bx
		goto aG
	}
	c9 = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < by {
		goto aH
	}
	da = m.G5
	*(*int32)(unsafe.Add(a, uint32(da))) = by + 1
aH:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	an = bz
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bA != 0 {
		ao = bA
		goto aI
	}
	db = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bB {
		goto aJ
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bB + 1
aJ:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	ao = bC
aI:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bD != 0 {
		ap = bD
		goto aK
	}
	dd = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < bE {
		goto aL
	}
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(de))) = bE + 1
aL:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	ap = bF
aK:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bG != 0 {
		aq = bG
		goto aM
	}
	df = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < bH {
		goto aN
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = bH + 1
aN:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	aq = bI
aM:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ != 0 {
		ar = bJ
		goto aO
	}
	dh = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < bK {
		goto aP
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = bK + 1
aP:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	ar = bL
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bM != 0 {
		e = aj
		n = am
		o = ao
		p = an
		q = al
		r = ap
		s = aq
		t = ak
		u = ar
		v = bM
		goto c
	}
	dj = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bN {
		goto aQ
	}
	dk = m.G5
	*(*int32)(unsafe.Add(a, uint32(dk))) = bN + 1
aQ:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	e = aj
	n = am
	o = ao
	p = an
	q = al
	r = ap
	s = aq
	t = ak
	u = ar
	v = bO
	goto c
N:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bj + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	bk = K
	goto p
w:
	bP = k + 6849
	goto x
y:
	bQ = 1
	goto z
A:
	bR = k + 122704
	goto B
aS:
	if 1073741823 < au {
		f = l
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		ch = av
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		f = l
		goto a
	}
	ch = cg
aT:
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	goto a
n:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto e
H:
	if N == 0 {
		goto aU
	}
	dz = m.T0[N].(func(*base.Module, int32, int32) int32)(m, w, L)
	a = m.M
	c = dz
aV:
	l = 347
	if c == 0 {
		f = l
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		au = at
		goto aW
	}
	b2 = at + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	au = b2
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	dB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[8])))
	if g == 0 {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b3 + 1
aX:
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[7])))
	P = m.Env.PyObject_VectorcallMethod(m, dD, b+64, int32(-2147483647), g)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto r
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto t
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if P == 0 {
		f = l
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto e
	}
	cc = P
	goto n
I:
	dw = m.Env.PyObject_GetAttr(m, w, L)
	a = m.M
	d = dw
	goto J
aU:
	dA = m.Env.PyObject_GetAttr(m, w, L)
	a = m.M
	c = dA
	goto aV
}
func Fn2943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, db, b, dc, aj, ak, aQ, al, dd, de, t, S, df, dg, dh, T int32
	var aR, d, di, aS, dj, aT, dk, U, dl, dm, dn, aU, aV, do, k, dp int32
	var dq, dr, ds, aW, aX, aY, aZ, a0, q, dt, am, u, du, a1, an, a2 int32
	var ao, a3, dv, V, f, g, dw, a4, dx, a5, dy, dz, l, a6, a7, dA int32
	var dB, G, a8, ap, a9, ba, bb, bc, W, bd, be, bf, bg, bh, bi, H int32
	var dC, v, r, dD, bj, dE, dF, dG, dH, dI, aq, bk, bl, ar, dJ, bm int32
	var as, bn, dK, dL, at, dM, X, bo, Y, bp, bq, dN, br, dO, bs, Z int32
	var bt, bu, bv, bw, dP, bx, dQ, by, dR, bz, aa, bA, bB, bC, bD, bE int32
	var bF, bG, bH, dS, bI, dT, bJ, dU, dV, w, bK, dW, au, dX, I, bL int32
	var bM, dY, dZ, d0, bN, D, bO, bP, bQ, bR, bS, bT, bU, E, d1, av int32
	var x, d2, bV, aw, bW, ax, bX, d3, y, h, i, ay, bY, az, d4, d5 int32
	var z, bZ, d6, d7, A, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var d8, aA, d9, J, cb, cc, cd, ea, e, eb, B, ec, n, ed, ee, ef int32
	var K, aB, aC, ce, cf, aD, aE, cg, aF, eg, aG, ch, eh, ci, aH, cj int32
	var aI, aJ, ck, cl, aK, cm, ei, j, ab, ej, ek, cn, ac, co, cp, cq int32
	var el, cr, em, cs, ad, ct, cu, cv, cw, en, cx, eo, cy, ep, cz, ae int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, eq, er, es, cJ, o, et, cK int32
	var eu, cL, ev, ew, F, ex, ey, L, N, cM, cN, aL, aM, cO, cP, af int32
	var s, C, ag, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, p, c1 int32
	var c2, ez, aN, O, ah, c3, c4, c5, aO, P, Q, c6, c7, c, ai, c8 int32
	var c9, da, R int32
	var eA int64
	_, _ = dh, dn
	aP = 0
	db = m.G0
	b = db - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	dc = m.G1
	eA = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	if l3 == aP {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 122704
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, U+122245, b)
	a = m.M
d:
	da = m.G1
	Fn2709(m, da+52133, 710, da+4148)
	a = m.M
	R = 0
e:
	m.G0 = b + 64
	return R
I:
	if k != 0 {
		goto ad
	}
	p = 712
c:
	c1 = m.G1
	Fn2709(m, c1+52133, p, c1+4148)
	a = m.M
	c = 0
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai == 0 {
		R = c
		goto e
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		R = c
		goto e
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		R = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	R = c
	goto e
ae:
	do = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	k = do
	goto I
af:
	if t == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
i:
	di = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[10])))
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aT == 0 {
		goto ae
	}
	dk = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	k = dk
	goto I
G:
	if l2 != 1 {
		goto ac
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	d = T
	goto i
H:
	al = 0
	dd = m.G1
	de = Fn2835(m, l3, l1+l2<<2, b+56, al, b+52, l2, aj, dd+52171, al)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if de < al {
		goto af
	}
	if l2 != 0 {
		d = t
		goto i
	}
	if t != 0 {
		d = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 52171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 122704
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, S+122245, b+32)
	a = m.M
	goto d
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aQ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	goto H
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		c = P
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		c = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = P
	goto a
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	c5 = m.G1
	Fn2709(m, c5+52133, aN, c5+4148)
	a = m.M
	aO = 0
	if ah == aO {
		c = aO
		goto a
	}
	P = aO
	Q = ah
	goto j
K:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	ez = m.G21
	c = ez
	goto a
ad:
	dp = m.G22
	if k == dp {
		goto L
	}
	dq = m.G21
	if k == dq {
		goto L
	}
	dr = m.G5
	if k != dr {
		goto ai
	}
L:
	ds = m.G22
	aY = base.B2i32(k == ds)
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto M
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	if aY == 0 {
		goto ak
	}
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(q)+92))
	am = dt
al:
	u = *(*int32)(unsafe.Add(a, uint32(am)))
	if u == 0 {
		goto am
	}
	du = m.G5
	if u != du {
		goto an
	}
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a1 != 0 {
		am = a1
		goto al
	}
	an = 0
	V = an
	f = an
	g = an
ao:
	dw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[10])))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dx)+72))
	if a5 == 0 {
		goto ap
	}
	dy = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, d, a4)
	a = m.M
	l = dy
aq:
	if l == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a6 + 1
ar:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	G = m.Env.PyObject_VectorcallMethod(m, dB, b+56, int32(-2147483647), a7)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto l
	}
	ap = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		ba = ap
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9
as:
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if G == 0 {
		goto N
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = V
	if W == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if f == 0 {
		c = G
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		c = G
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		c = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = G
	goto a
ai:
	aW = 0
	aX = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if aW <= aX {
		aY = aX
		goto aj
	}
	aN = 712
	O = k
	ah = aW
	goto k
O:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	p = cZ
	goto c
ak:
	dS = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[12])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bJ == 0 {
		goto at
	}
	dU = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, d, bI)
	a = m.M
	w = dU
au:
	if w != 0 {
		goto av
	}
	p = 717
	goto c
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a2 + 1
aw:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
ax:
	dv = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	f = dv
	g = ao
	goto ao
ap:
	dz = m.Env.PyObject_GetAttr(m, d, a4)
	a = m.M
	l = dz
	goto aq
N:
	H = *(*int32)(unsafe.Add(a, uint32(q)+88))
	dC = m.G51
	if H == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dC)))
	if v != r {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = 0
	Y = H
az:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto o
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bq
	if bq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	dN = m.G21
	br = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < br {
		goto aA
	}
	dO = m.G21
	*(*int32)(unsafe.Add(a, uint32(dO))) = br + 1
aA:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = V
	if Z == 0 {
		goto p
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto q
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	dP = m.G21
	if f == 0 {
		c = dP
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	dQ = m.G21
	if 1073741823 < bx {
		c = dQ
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	dR = m.G21
	if by != 0 {
		c = dR
		goto a
	}
	c2 = f
	goto K
f:
	bz = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = V
	if aa == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto r
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bB
	if bB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
r:
	if g == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bE = 714
	if f == 0 {
		p = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bF {
		p = bE
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	bH = 714
	if bG != 0 {
		p = bH
		goto c
	}
	cZ = bH
	c0 = f
	goto O
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	if bj&67108864 == 0 {
		goto aB
	}
	dE = Fn2726(m, v, r)
	a = m.M
	at = dE
P:
	if at == 0 {
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)+88))
	X = dM
Q:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bo
	if X == bo {
		goto o
	}
	Y = X
	goto az
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+84))
	if -1 < dG {
		goto g
	}
	if -1 < bj {
		goto g
	}
	dH = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if dH&1073741824 == 0 {
		goto g
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if dI&64 == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if aq == 0 {
		goto aC
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bk < 1 {
		goto f
	}
	bl = bk
	ar = aq + 16
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dJ == r {
		X = H
		goto Q
	}
	bm = bl + -1
	if bm == 0 {
		goto f
	}
	bl = bm
	ar = ar + 4
	goto aD
g:
	dL = m.Env.PyErr_GivenExceptionMatches(m, v, r)
	a = m.M
	at = dL
	goto P
aC:
	as = v
aE:
	if as == 0 {
		goto aF
	}
	bn = *(*int32)(unsafe.Add(a, uint32(as)+128))
	if bn != r {
		as = bn
		goto aE
	}
	X = H
	goto Q
aF:
	dK = m.G15
	at = base.B2i32(r == dK)
	goto P
at:
	dV = m.Env.PyObject_GetAttr(m, d, bI)
	a = m.M
	w = dV
	goto au
av:
	bK = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[13])))
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[14])))
	dX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dW, au, dX)
	a = m.M
	if I == 0 {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		D = I
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bL + 1
	D = I
R:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto T
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	if w != D {
		goto aH
	}
	bS = m.G21
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		c = bS
		goto a
	}
	bU = m.G21
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT + 1
	c = bU
	goto a
U:
	aN = 717
	O = w
	ah = 0
	goto k
aG:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aI
	}
	dY = m.G13
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bM, dZ)
	a = m.M
	if d0 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bN = Fn2728(m, au)
	a = m.M
	if bN == 0 {
		goto U
	}
	D = bN
	goto R
aH:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	av = d1
aJ:
	x = *(*int32)(unsafe.Add(a, uint32(av)))
	if x == 0 {
		goto aK
	}
	d2 = m.G5
	if x != d2 {
		goto aL
	}
aK:
	bV = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bV != 0 {
		av = bV
		goto aJ
	}
	aw = 0
	y = aw
	h = aw
	i = aw
aM:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		az = ay
		goto aN
	}
	bY = ay + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	az = bY
aN:
	d4 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	d5 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[15])))
	if z == 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ + 1
aP:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[16])))
	A = m.Env.PyObject_VectorcallMethod(m, d7, b+56, int32(-2147483647), z)
	a = m.M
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
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		goto W
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	if b3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	if A == 0 {
		goto h
	}
	if i == 0 {
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto t
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto v
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	ca = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[13])))
	aA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[17])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, d8, aA, d9)
	a = m.M
	if J == 0 {
		goto aQ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cb {
		o = J
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cb + 1
	o = J
X:
	et = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[18])))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cL == 0 {
		goto aR
	}
	ev = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, A, cK)
	a = m.M
	F = ev
aS:
	if F != 0 {
		goto aT
	}
	aN = 723
	O = o
	ah = A
	goto k
aL:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
aU:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bX + 1
aV:
	d3 = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	h = d3
	i = ax
	goto aM
w:
	cY = m.G1
	Fn2709(m, cY+52133, 723, cY+4148)
	a = m.M
	P = 0
	Q = A
	goto j
aQ:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto aW
	}
	eq = m.G13
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, cI, er)
	a = m.M
	if es == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cJ = Fn2728(m, aA)
	a = m.M
	if cJ == 0 {
		goto w
	}
	o = cJ
	goto X
h:
	cd = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if cd != 0 {
		goto aX
	}
	e = 0
aY:
	eb = m.G51
	B = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = m.G17
	if e == B {
		goto x
	}
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	if e == n {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+84))
	if -1 < ee {
		goto Y
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ef&64 == 0 {
		goto Y
	}
	if B == 0 {
		goto aZ
	}
	K = 1
	if e == B {
		j = K
		goto b
	}
	if e == n {
		j = K
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aB != 0 {
		goto a0
	}
	aC = e
a1:
	if aC == 0 {
		goto a2
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+128))
	if ce != B {
		aC = ce
		goto a1
	}
	j = K
b:
	ab = j
y:
	cn = ab
a3:
	if cn == 0 {
		goto a4
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(E)+88))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = co
	if ac == co {
		goto z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	el = m.G21
	cr = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cr {
		goto a5
	}
	em = m.G21
	*(*int32)(unsafe.Add(a, uint32(em))) = cr + 1
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = y
	if ad == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if i == 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	en = m.G21
	if h == 0 {
		c = en
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	eo = m.G21
	if 1073741823 < cx {
		c = eo
		goto a
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	ep = m.G21
	if cy == 0 {
		c2 = h
		goto K
	}
	c = ep
	goto a
aO:
	if 1073741823 < az {
		goto h
	}
	cc = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
aX:
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	e = ea
	goto aY
a4:
	cz = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = y
	if ae == 0 {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cC {
		goto D
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cD
	if cD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	cE = 720
	if h == 0 {
		p = cE
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		p = cE
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	cH = 720
	if cG == 0 {
		cZ = cH
		c0 = h
		goto O
	}
	p = cH
	goto c
Y:
	ej = m.Env.PyErr_GivenExceptionMatches(m, e, B)
	a = m.M
	if ej != 0 {
		goto x
	}
	ek = m.Env.PyErr_GivenExceptionMatches(m, e, n)
	a = m.M
	cn = ek
	goto a3
aZ:
	ci = 1
	if e == n {
		j = ci
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if aH == 0 {
		goto a6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if 1 <= cj {
		goto a7
	}
	ab = 0
	goto y
a2:
	eg = m.G15
	if B == eg {
		j = K
		goto b
	}
	aG = e
a8:
	if aG == 0 {
		goto a9
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)+128))
	if ch != n {
		aG = ch
		goto a8
	}
	j = K
	goto b
a0:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if !(1 <= cf) {
		ab = 0
		goto y
	}
	aD = aB + 16
	aE = cf + -1
ba:
	cg = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = base.B2i32(cg == B) | base.B2i32(cg == n)
	if aF != 0 {
		j = aF
		goto b
	}
	if aE != 0 {
		aD = aD + 4
		aE = aE + -1
		goto ba
	}
	j = aF
	goto b
a9:
	eh = m.G15
	ab = base.B2i32(n == eh)
	goto y
a6:
	aK = e
bb:
	if aK == 0 {
		goto bc
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if cm != n {
		aK = cm
		goto bb
	}
	j = ci
	goto b
a7:
	aI = aH + 16
	aJ = cj + -1
bd:
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	cl = base.B2i32(ck == n)
	if ck == n {
		j = cl
		goto b
	}
	if aJ != 0 {
		aI = aI + 4
		aJ = aJ + -1
		goto bd
	}
	j = cl
	goto b
bc:
	ei = m.G15
	j = base.B2i32(n == ei)
	goto b
aR:
	ew = m.Env.PyObject_GetAttr(m, A, cK)
	a = m.M
	F = ew
	goto aS
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ey = m.G27
	if ex == ey {
		goto be
	}
	af = -2147483647
	s = 0
	C = o
	ag = b + 60
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cQ = 0
	cR = Fn2720(m, C, ag, af, cQ)
	a = m.M
	if s == cQ {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cR != 0 {
		P = cR
		Q = A
		goto j
	}
	goto w
be:
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cM + 1
bf:
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cN + 1
bg:
	aL = 2
	aM = b + 56
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		af = aL
		s = N
		C = L
		ag = aM
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		af = aL
		s = N
		C = L
		ag = aM
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	af = aL
	s = N
	C = L
	ag = aM
	goto E
}
func Fn3330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, a2, dc, ak, a3, aE, a4, aF, a5, aG, dd, de, aH, a6, aI int32
	var a7, al, df, dg, dh, aJ, di, dj, a8, aK, aL, a9, dk, ba, bb, aM int32
	var J, K, dl, dm, dn, do, bc, dp, bd, dq, i, dr, be, ds, dt, f int32
	var bf, bg, du, dv, g, bh, aN, bi, bj, bk, dw, R, dx, dy, dz, aO int32
	var dA, dB, dC, dD, dE, dF, dG, dH, bl, bm, bn, aP, c, bo, bp, bq int32
	var dI, aQ, dJ, S, br, bs, dK, dL, dM, bt, h, dN, bu, dO, bv, dP int32
	var dQ, j, bw, bx, by, dR, bz, dS, bA, dT, dU, s, bB, bC, dV, dW int32
	var aR, aS, bD, bE, bF, bG, t, bH, x, bI, dX, dY, y, bJ, d, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, aT, bT, dZ, bU, d0, bV, d1, d2 int32
	var k, bW, bX, d3, bY, d4, bZ, d5, d6, z, b0, b1, d7, A, b2, d8 int32
	var d9, e, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ea, aU, eb int32
	var T, ce, cf, ec, ed, ee, cg, l, ef, eg, aV, aW, ch, ci, cj, ck int32
	var U, L, cl, cm, cn, V, co, cp, cq, cr, eh, ei, W, X, cs, ct int32
	var aX, aY, cu, cv, u, B, am, an, cw, Y, cx, cy, cz, cA, cB, cC int32
	var cD, cE, ej, ek, el, Z, cF, cG, cH, cI, cJ, cK, cL, cM, ao, ap int32
	var aq, ar, as, aZ, cN, cO, aa, ab, ac, ad, ae, n, o, p, v, q int32
	var r, cP, cQ, cR, cS, N, O, P, Q, a0, at, au, av, aw, ax, cT int32
	var cU, af, ag, ay, ah, cV, a1, C, D, E, F, cW, cX, G, H, I int32
	var cY, cZ, c0, c1, w, az, c2, c3, aA, c4, c5, ai, aB, em, en, eo int32
	var aC, c6, c7, aD, c8, c9, da, aj int32
	var ep int64
	_, _ = dh, eo
	db = m.G0
	b = db - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	if l3 == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto c
	}
	if ak == 0 {
		goto x
	}
	a3 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto y
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 53850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27185
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, al+122245, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c8 {
		goto m
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c9
	if c9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	da = m.G1
	Fn3186(m, da+53822, 264, da+2222)
	a = m.M
	aj = 0
e:
	m.G0 = b + 80
	return aj
c:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 53850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 27185
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, aB+122245, b+32)
	a = m.M
	goto c
Z:
	ai = J + 2
	goto a
aa:
	ai = J + 3
	goto a
f:
	dp = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[21])))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	be = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if be == 0 {
		goto ab
	}
	ds = m.T0[be].(func(*base.Module, int32, int32) int32)(m, i, bd)
	a = m.M
	f = ds
ac:
	if f == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
ad:
	bg = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, dv, b+64, int32(-2147483646), int32(0))
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto n
	}
	aN = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		bj = aN
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi
ae:
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if g == 0 {
		goto z
	}
	dw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[22])))
	dx = m.G5
	if R != dx {
		goto af
	}
	dy = m.G5
	dz = m.G22
	if g != dy {
		goto g
	}
	c = dz
h:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	bq = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[25])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aQ, dJ)
	a = m.M
	if S == 0 {
		goto ag
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		h = S
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
	h = S
B:
	dN = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[21])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bv == 0 {
		goto ah
	}
	dP = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	j = dP
ai:
	bw = 270
	bx = 0
	if j != 0 {
		goto aj
	}
	by = 0
	n = by
	o = by
	p = bx
	v = h
	q = bw
	r = c
b:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto C
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if n == 0 {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cR {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cS
	if cS != 0 {
		N = o
		O = p
		P = q
		Q = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	N = o
	O = p
	P = q
	Q = r
i:
	a0 = 0
	if N == a0 {
		af = a0
		ag = O
		ay = P
		ah = Q
		goto o
	}
	at = a0
	au = N
	av = O
	aw = P
	ax = Q
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cT {
		af = at
		ag = av
		ay = aw
		ah = ax
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cU
	if cU != 0 {
		af = at
		ag = av
		ay = aw
		ah = ax
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	af = at
	ag = av
	ay = aw
	ah = ax
o:
	cV = m.G1
	Fn3186(m, cV+53822, ay, cV+2222)
	a = m.M
	a1 = 0
	if ah == a1 {
		G = a1
		H = af
		I = ag
		goto p
	}
	C = a1
	D = af
	E = ag
	F = ah
j:
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		G = C
		H = D
		I = E
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		G = C
		H = D
		I = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	G = C
	H = D
	I = E
p:
	if I == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if H == 0 {
		w = G
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		w = G
		goto k
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		w = G
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	w = G
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto r
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		goto r
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c3
	if c3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		aj = w
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c4 {
		aj = w
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c5
	if c5 != 0 {
		aj = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aj = w
	goto e
D:
	a8 = (2 - l2) & 3
	if a8 == 0 {
		aM = l2
		goto al
	}
	aK = l2
	aL = b + 56 + l2<<2
	a9 = a8
am:
	dk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dk == 0 {
		ai = aK
		goto a
	}
	ba = aK + 1
	bb = a9 + -1
	if bb != 0 {
		aK = ba
		aL = aL + 4
		a9 = bb
		goto am
	}
	aM = ba
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	J = aM
	K = b + 56 + aM<<2
an:
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if dl == 0 {
		ai = J
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dm != 0 {
		goto ao
	}
	ai = J + 1
	goto a
W:
	aJ = 0
	di = m.G1
	dj = Fn3269(m, l3, a3, b+64, aJ, b+56, l2, ak, di+53850, aJ)
	a = m.M
	if dj < aJ {
		goto c
	}
	goto D
x:
	if l2 != 2 {
		goto Y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a7 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a7 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto f
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a5 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = 0
	dd = m.G1
	de = Fn3269(m, l3, a3, b+64, aG, b+56, l2, ak, dd+53850, aG)
	a = m.M
	if de < aG {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
X:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a4 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a4 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto y
ao:
	dn = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if dn == 0 {
		goto Z
	}
	do = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if do == 0 {
		goto aa
	}
	bc = J + 4
	if bc != 2 {
		J = bc
		K = K + 16
		goto an
	}
	goto f
ab:
	dt = m.Env.PyObject_GetAttr(m, i, bd)
	a = m.M
	f = dt
	goto ac
l:
	if ac == 0 {
		N = aa
		O = ab
		P = ad
		Q = ae
		goto i
	}
	n = 0
	o = aa
	p = ab
	v = ac
	q = ad
	r = ae
	goto b
E:
	aZ = 0
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		aa = ap
		ab = aZ
		ac = aq
		ad = ar
		ae = as
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		aa = ap
		ab = aZ
		ac = aq
		ad = ar
		ae = as
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aa = ap
	ab = aZ
	ac = aq
	ad = ar
	ae = as
	goto l
g:
	bn = m.Env.PyObject_RichCompare(m, g, R, int32(2))
	a = m.M
	if bn != 0 {
		c = bn
		goto h
	}
	aP = 0
	ao = g
	ap = aP
	aq = aP
	ar = 269
	as = aP
	goto E
z:
	bm = m.G1
	Fn3186(m, bm+53822, 269, bm+2222)
	a = m.M
	w = 0
	goto k
af:
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = m.G25
	if aO == dA {
		goto g
	}
	dB = m.G24
	if aO != dB {
		goto at
	}
	dC = m.G22
	if g == R {
		c = dC
		goto h
	}
	goto g
at:
	dD = m.G26
	if aO != dD {
		goto g
	}
	dE = m.G22
	if g == R {
		c = dE
		goto h
	}
	dF = m.G21
	dG = m.G22
	dH = m.Env.PyUnicode_Equal(m, g, R)
	a = m.M
	if dH != 0 {
		goto au
	}
	bl = dF
av:
	c = bl
	goto h
au:
	bl = dG
	goto av
F:
	cM = m.G1
	Fn3186(m, cM+53822, cJ, cM+2222)
	a = m.M
	C = 0
	D = cK
	E = cL
	F = c
	goto j
G:
	cI = 0
	cJ = 270
	cK = cI
	cL = cI
	goto F
ag:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aw
	}
	dK = m.G13
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bs, dL)
	a = m.M
	if dM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bt = Fn3193(m, aQ)
	a = m.M
	if bt == 0 {
		goto G
	}
	h = bt
	goto B
ah:
	dQ = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	j = dQ
	goto ai
aj:
	dR = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[26])))
	dS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bA == 0 {
		goto ax
	}
	dT = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, j, bz)
	a = m.M
	s = dT
ay:
	if s != 0 {
		goto az
	}
	n = j
	o = 0
	p = bx
	v = h
	q = bw
	r = c
	goto b
ax:
	dU = m.Env.PyObject_GetAttr(m, j, bz)
	a = m.M
	s = dU
	goto ay
az:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	dV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = m.G27
	if dV == dW {
		goto aA
	}
	t = 0
	bH = b + 64 | 4
	x = h
	bI = -2147483646
aB:
	dX = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dY = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[27])))
	if y == 0 {
		goto aC
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ + 1
aD:
	d = m.Env.PyObject_Vectorcall(m, x, bH, bI, y)
	a = m.M
	if t == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto J
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	if d != 0 {
		goto aE
	}
	bS = m.G1
	Fn3186(m, bS+53822, 270, bS+2222)
	a = m.M
	aT = 0
	C = aT
	D = aT
	E = aT
	F = c
	goto j
aA:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bD {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bD + 1
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
aG:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	t = aS
	bH = b + 64
	x = aR
	bI = 3
	goto aB
t:
	at = e
	au = e
	av = d
	aw = 272
	ax = c
	goto ak
aC:
	cG = 270
	if t != 0 {
		ao = t
		ap = s
		aq = x
		ar = cG
		as = c
		goto E
	}
	cH = 0
	n = cH
	o = s
	p = cH
	v = x
	q = cG
	r = c
	goto b
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + 1
aH:
	dZ = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[21])))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bV == 0 {
		goto aI
	}
	d1 = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, i, bU)
	a = m.M
	k = d1
aJ:
	bW = 271
	bX = 0
	if k != 0 {
		goto aK
	}
	n = 0
	o = bX
	p = d
	v = d
	q = bW
	r = c
	goto b
aI:
	d2 = m.Env.PyObject_GetAttr(m, i, bU)
	a = m.M
	k = d2
	goto aJ
aK:
	d3 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[28])))
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bZ == 0 {
		goto aL
	}
	d5 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, k, bY)
	a = m.M
	z = d5
aM:
	if z != 0 {
		goto aN
	}
	n = k
	o = bX
	p = d
	v = d
	q = bW
	r = c
	goto b
aL:
	d6 = m.Env.PyObject_GetAttr(m, k, bY)
	a = m.M
	z = d6
	goto aM
aN:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	d7 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[29])))
	if A != 0 {
		goto aO
	}
	ca = z
	cb = d
aP:
	aa = ca
	ab = d
	ac = cb
	ad = 271
	ae = c
	goto l
aQ:
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cc + 1
aR:
	cd = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24])))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
	eb = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aU, eb)
	a = m.M
	if T == 0 {
		goto aS
	}
	ce = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ce {
		l = T
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ce + 1
	l = T
N:
	ef = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eg = m.G27
	if ef == eg {
		goto aT
	}
	U = l
	L = 0
	cl = b + 68
	cm = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cn = 0
	V = Fn3185(m, U, cl, cm, cn)
	a = m.M
	if L == cn {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cr
	if cr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	if V == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = m.G27
	if eh == ei {
		goto aV
	}
	u = 0
	B = e
	am = b + 68
	an = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cw = 0
	Y = Fn3185(m, B, am, an, cw)
	a = m.M
	if u == cw {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cz {
		goto P
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cA
	if cA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if Y != 0 {
		goto aW
	}
	cJ = 272
	cK = e
	cL = d
	goto F
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b2 + 1
aX:
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[31])))
	e = m.Env.PyObject_VectorcallMethod(m, d9, b+64, int32(-2147483646), A)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	b5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	if e != 0 {
		goto aQ
	}
	b9 = 0
	ca = b9
	cb = b9
	goto aP
aS:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aY
	}
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, cf, ed)
	a = m.M
	if ee == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cg = Fn3193(m, aU)
	a = m.M
	if cg == 0 {
		goto t
	}
	l = cg
	goto N
aT:
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ch {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ch + 1
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ci {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ci + 1
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	U = aV
	L = aW
	cl = b + 64
	cm = 2
	goto aU
aV:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cs + 1
a1:
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 1
a2:
	aX = 2
	aY = b + 64
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		u = X
		B = W
		am = aY
		an = aX
		goto v
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		u = X
		B = W
		am = aY
		an = aX
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = X
	B = W
	am = aY
	an = aX
	goto v
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cD {
		goto V
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cE
	if cE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	ej = m.G5
	ek = m.G22
	el = m.G21
	if Y == ej {
		goto a3
	}
	Z = ek
a4:
	cF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if !(cF <= 1073741823) {
		C = Z
		D = e
		E = d
		F = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cF + 1
	C = Z
	D = e
	E = d
	F = c
	goto j
a3:
	Z = el
	goto a4
}
func Fn4249(m *base.Module) int32 {
	a := m.M
	var aI, b, Q, c, h, aJ, aK, aL, R, aM, aN, aO, aP, aQ, aR, S int32
	var T, L, aS, aT, aU, aV, U, V, N, aW, aX, aY, aZ, W, G, a0 int32
	var a1, a2, a3, a4, X, t, a5, a6, a7, a8, a9, ba, bb, Y, k, bc int32
	var bd, be, bf, bg, bh, bi, bj, Z, A, bk, bl, bm, bn, bo, aa, u int32
	var bp, bq, br, bs, bt, bu, bv, ab, B, bw, bx, by, bz, bA, bB, ac int32
	var f, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, ad, v, bN, bO int32
	var bP, bQ, bR, bS, bT, ae, H, bU, bV, bW, bX, bY, af, C, bZ, b0 int32
	var b1, b2, b3, b4, ag, l, b5, ah, b6, b7, b8, b9, ca, cb, ai, n int32
	var cc, cd, ce, cf, cg, ch, ci, aj, w, cj, ck, cl, cm, cn, co, cp int32
	var ak, d, cq, cr, cs, al, ct, cu, cv, cw, cx, cy, cz, D, E, cA int32
	var cB, cC, cD, am, o, cE, cF, cG, cH, cI, cJ, cK, cL, an, p, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, ao, e, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, ap, i, c5, c6, c7, c8, c9, da, db, dc, dd, aq int32
	var g, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, ar, q, dp, dq int32
	var dr, ds, dt, du, dv, dw, as, r, dx, dy, dz, dA, dB, dC, dD, dE int32
	var at, F, dF, dG, dH, dI, dJ, dK, au, x, dL, dM, dN, dO, dP, dQ int32
	var dR, av, I, dS, dT, dU, dV, dW, aw, y, dX, dY, dZ, d0, d1, d2 int32
	var d3, ax, s, d4, d5, d6, d7, d8, d9, ea, eb, ay, j, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, az, z, el, em, aA, en, eo, ep, eq, aB int32
	var J, er, es, et, eu, ev, aC, aD, aE, O, aF, P, aG, aH, K int32
	var ew, ex, ey, ez int64
	aI = m.G0
	b = aI - 240
	m.G0 = b
	Q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		K = Q
		goto b
	}
	h = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	S = Fn4267(m, b+124, b+128, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42]))) = S
	if S == 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	aU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	U = Fn4267(m, b+120, b+128, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[46]))) = U
	if U == T {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[48])))
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	W = Fn4267(m, b+116, b+128, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50]))) = W
	if W == V {
		goto a
	}
	G = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	X = Fn4267(m, b+112, b+128, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	Y = Fn4267(m, b+108, b+128, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	Z = Fn4267(m, b+104, b+128, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))) = Z
	if Z == 0 {
		goto a
	}
	A = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bk
	ew = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ew
	bl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	aa = Fn4267(m, b+100, b+128, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74]))) = aa
	if aa == 0 {
		goto a
	}
	u = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39])))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[78])))
	ab = Fn4267(m, b+96, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = ab
	if ab == 0 {
		goto a
	}
	B = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	ac = Fn4267(m, b+92, b+128, bz, bA, bB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83]))) = ac
	if ac == 0 {
		goto a
	}
	f = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	ad = Fn4267(m, b+88, b+128, bJ, bK, bL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = ad
	if ad == 0 {
		goto a
	}
	v = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95])))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	ae = Fn4267(m, b+84, b+128, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97]))) = ae
	if ae == 0 {
		goto a
	}
	H = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	bX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[100])))
	bY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[101])))
	af = Fn4267(m, b+80, b+128, bW, bX, bY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102]))) = af
	if af == 0 {
		goto a
	}
	C = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105])))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[106])))
	ag = Fn4267(m, b+76, b+128, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))) = ag
	if ag == 0 {
		goto a
	}
	l = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b5
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	ca = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	ai = Fn4267(m, b+72, b+128, b9, ca, cb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112]))) = ai
	if ai == 0 {
		goto a
	}
	n = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	ex = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = ex
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	aj = Fn4267(m, b+68, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))) = aj
	if aj == 0 {
		goto a
	}
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	co = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[118])))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	ak = Fn4267(m, b+64, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120]))) = ak
	if ak == 0 {
		goto a
	}
	d = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	ey = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ey
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cs
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	ct = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
	cA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	am = Fn4267(m, b+60, b+128, cC, cB, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = am
	if am == 0 {
		goto a
	}
	o = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	an = Fn4267(m, b+56, b+128, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	ao = Fn4267(m, b+52, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146]))) = ao
	if ao == 0 {
		goto a
	}
	e = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
	ez = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = ez
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	ap = Fn4267(m, b+48, b+128, c3, c2, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = ap
	if ap == 0 {
		goto a
	}
	i = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	aq = Fn4267(m, b+44, b+128, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = do
	ar = Fn4267(m, b+40, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170]))) = ar
	if ar == 0 {
		goto a
	}
	q = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[39])))
	dv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[172])))
	dw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	as = Fn4267(m, b+36, b+128, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174]))) = as
	if as == 0 {
		goto a
	}
	r = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	at = Fn4267(m, b+32, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178]))) = at
	if at == 0 {
		goto a
	}
	F = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	au = Fn4267(m, b+28, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[182]))) = au
	if au == 0 {
		goto a
	}
	x = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	dR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	av = Fn4267(m, b+24, b+128, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187]))) = av
	if av == 0 {
		goto a
	}
	I = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	dV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[189])))
	dW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[190])))
	aw = Fn4267(m, b+20, b+128, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[191]))) = aw
	if aw == 0 {
		goto a
	}
	y = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	ax = Fn4267(m, b+16, b+128, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195]))) = ax
	if ax == 0 {
		goto a
	}
	s = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[39])))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	ay = Fn4267(m, b+12, b+128, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202]))) = ay
	if ay == 0 {
		goto a
	}
	j = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	ek = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	az = Fn4267(m, b+8, b+128, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211]))) = az
	if az == 0 {
		goto a
	}
	z = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = el
	em = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = em
	aA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	en = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	ep = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	aB = Fn4267(m, b+4, b+128, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216]))) = aB
	if aB == 0 {
		goto a
	}
	J = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = er
	es = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	et = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[39])))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[218])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[219])))
	aC = Fn4267(m, b, b+128, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[220]))) = aC
	if aC == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		K = 0
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	O = 0
	if aE == O {
		aH = O
		goto c
	}
	K = O
b:
	m.G0 = b + 240
	return K
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = aH
	goto b
a:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		K = Q
		goto b
	}
	P = -1
	aG = aF + P
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		K = P
		goto b
	}
	aH = P
	goto c
}
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cV, b, am, an, cW, cX, cY, aN, cZ, aO, c0, aP, w, ao, aQ int32
	var ap, aR, O, aS, c1, c2, c3, c4, c5, z, aT, aU, aq, c6, c7, c8 int32
	var c9, ar, aV, da, as, db, A, aW, aX, dc, dd, de, aY, f, df, dg int32
	var P, at, aZ, a0, a1, a2, B, a3, a4, a5, c, Q, a6, a7, R, a8 int32
	var a9, dh, di, dj, dk, ba, S, dl, dm, dn, bb, bc, x, bd, do, be int32
	var dp, dq, dr, bf, ds, dt, bg, du, bh, bi, bj, bk, o, bl, bm, dv int32
	var dw, au, av, bn, bo, dx, T, U, C, aw, ax, g, bp, bq, ay, p int32
	var q, dy, az, br, bs, aA, bt, bu, aB, bv, dz, aC, dA, D, bw, bx int32
	var dB, dC, dD, by, h, dE, dF, V, aD, bz, bA, bB, bC, E, bD, bE int32
	var bF, dG, W, bG, bH, bI, bJ, F, dH, bK, bL, bM, bN, bO, bP, d int32
	var bQ, dI, aE, dJ, G, bR, bS, dK, dL, dM, bT, aF, n, bU, aG, dN int32
	var dO, e, bV, bW, bX, bY, dP, dQ, dR, aH, bZ, b0, aI, dS, aJ, H int32
	var b1, dT, dU, X, aK, b2, b3, b4, b5, I, r, b6, b7, dV, dW, s int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, Y, J, K, cj, ck int32
	var cl, cm, t, cn, co, cp, i, j, k, Z, cq, cr, L, cs, ct, u int32
	var l, y, aa, cu, cv, cw, cx, cy, aL, ab, ac, cz, cA, v, ad, cB int32
	var cC, ae, cD, cE, af, cF, cG, ag, cH, cI, ah, cJ, cK, ai, cL, cM int32
	var aj, cN, cO, ak, cP, cQ, al, cR, cS, cT, N int32
	var cU, dX, dY, dZ int64
	_, _, _, _ = c5, c9, dn, dr
	aM = 0
	cV = m.G0
	b = cV - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cU
	am = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == aM {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	cW = m.G1
	cX = Fn6460(m, l3, l1+l2<<2, b+80, b+112, 0, an, cW+60457)
	a = m.M
	if -1 < cX {
		goto ae
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = cY
af:
	if z == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cL {
		goto i
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cM
	if cM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al == 0 {
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cS
	if cS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cT = m.G1
	Fn6420(m, cT+60427, 168, cT+3261)
	a = m.M
	N = 0
e:
	m.G0 = b + 144
	return N
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto m
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ae == 0 {
		goto n
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af == 0 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		goto o
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cH {
		goto p
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cI
	if cI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah == 0 {
		N = v
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cJ {
		N = v
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cK
	if cK != 0 {
		N = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	N = v
	goto e
D:
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cz {
		v = ac
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cA
	if cA != 0 {
		v = ac
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	v = ac
	goto f
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aa == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	if l == 0 {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	cy = m.G1
	Fn6420(m, cy+60427, y, cy+3261)
	a = m.M
	aL = 0
	if u == aL {
		v = aL
		goto f
	}
	ab = u
	ac = aL
	goto D
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	L = 0
	if i == L {
		u = j
		l = L
		y = k
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		u = j
		l = L
		y = k
		goto b
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		u = j
		l = L
		y = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = j
	l = L
	y = k
	goto b
E:
	cp = 0
	i = cp
	j = cp
	k = 188
	goto c
F:
	if bb == 0 {
		d = c
		goto G
	}
	bc = 191
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		i = R
		j = c
		k = bc
		goto c
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	do = m.G5
	if c != do {
		goto ag
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = be + 19817
	dp = m.G4
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, be+122409, b+64)
	a = m.M
	t = bd
d:
	cn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cn {
		goto H
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = co
	if co != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	i = t
	j = c
	k = bc
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 60457
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S + 27185
	dl = m.G10
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, S+122245, b+16)
	a = m.M
	goto a
ah:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	aV = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[224])))
	as = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[225])))
	db = *(*int32)(unsafe.Add(a, uint32(as)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, da, as, db)
	a = m.M
	if A == ar {
		goto ai
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		f = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	f = A
I:
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dg = m.G27
	if df == dg {
		goto aj
	}
	B = f
	a3 = 0
	a4 = b + 80 | 4
	a5 = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	c = Fn6419(m, B, a4, a5)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q == 0 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a7
	if a7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	if c != 0 {
		goto al
	}
	i = R
	j = 0
	k = 188
	goto c
B:
	if l2 != 0 {
		goto C
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 60457
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c6
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, aq+107563, b)
	a = m.M
	goto a
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN != 0 {
		w = aN
		goto am
	}
	cZ = m.G21
	aO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aO {
		goto an
	}
	c0 = m.G21
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO + 1
an:
	aP = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aP
	w = aP
am:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		goto ao
	}
	O = b + 80
u:
	aS = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 60457
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = m.G10
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, aS+107563, b+48)
	a = m.M
	z = ao
	goto af
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		O = b + 80 | 4
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ap == 0 {
		O = b + 80 | 8
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aR != 0 {
		goto ah
	}
	O = b + 80 | 12
	goto u
ai:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto ap
	}
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, aX, dd)
	a = m.M
	if de == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aY = Fn6422(m, as)
	a = m.M
	if aY == 0 {
		goto E
	}
	f = aY
	goto I
aj:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aZ + 1
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a0 + 1
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto K
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	B = at
	a3 = P
	a4 = b + 80
	a5 = 5
	goto ak
al:
	dh = m.G22
	if w == dh {
		goto L
	}
	di = m.G21
	if w == di {
		goto L
	}
	dj = m.G5
	if w != dj {
		goto as
	}
L:
	dk = m.G22
	bb = base.B2i32(w == dk)
	goto F
as:
	ba = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= ba {
		bb = ba
		goto F
	}
	i = 0
	j = c
	k = 190
	goto c
M:
	if K == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto v
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	if J == 0 {
		t = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		t = g
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = g
	goto d
g:
	J = aA
	K = az
	goto M
G:
	bQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[224])))
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[227])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if G == 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	n = G
av:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bU + 1
aw:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dO, b+80, int32(-2147483647), aG)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto N
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	bY = 193
	if e == bX {
		u = d
		l = aG
		y = bY
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dQ = m.G28
	if dP != dQ {
		goto O
	}
	dR = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, e)
	a = m.M
	if dR == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		b0 = aH
		goto ax
	}
	bZ = aH + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	b0 = bZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e
	aJ = b0
	H = e
ay:
	if 1073741823 < aJ {
		goto P
	}
	b1 = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dU = m.G27
	if dT == dU {
		goto az
	}
	I = n
	r = 0
	b6 = b + 84
	b7 = -2147483648
aA:
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[229])))
	if s == 0 {
		Y = r
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b8 + 1
aB:
	b9 = m.Env.PyObject_Vectorcall(m, I, b6, b7, s)
	a = m.M
	if r == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
S:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if b9 != 0 {
		ab = d
		ac = b9
		goto D
	}
	Y = ci
w:
	i = Y
	j = d
	k = 193
	goto c
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G9
	dt = m.G1
	if bf == ds {
		goto aC
	}
	bg = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[230])))
	du = m.G33
	if bf != du {
		goto aD
	}
aC:
	bh = m.Env.PyDict_Size(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi <= 1073741823 {
		goto aE
	}
	C = c
	aw = 1
	ax = bh
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	if C != 0 {
		g = C
		bp = aw
		bq = ax
		goto U
	}
	t = 0
	goto d
U:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ay
	p = ay
	q = ay
aF:
	dy = Fn6473(m, g, bq, b+136, b+140, b+132, bp)
	a = m.M
	switch dy + 1 {
	case 0:
		J = p
		K = q
		goto M
	case 1:
		goto aG
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q == 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		goto y
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if p == 0 {
		goto z
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto z
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	bv = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[224])))
	aC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[231])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aC, dA)
	a = m.M
	if D == aB {
		goto aH
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		h = D
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	h = D
V:
	dE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dF = m.G27
	if dE == dF {
		goto aI
	}
	E = h
	bD = 0
	bE = -2147483646
	bF = b + 84
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bD
	dG = Fn6419(m, E, bF, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if W == 0 {
		goto A
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto W
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bJ
	if bJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if F == 0 {
		goto g
	}
	dH = m.Env.PyDict_SetItem(m, x, az, F)
	a = m.M
	if dH != 0 {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	p = aA
	q = az
	goto aF
Y:
	g = o
	bp = bk
	bq = 0
	goto U
aD:
	if bg == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bk = 0
	o = m.Env.PyObject_VectorcallMethod(m, bg, b+80, int32(-2147483647), bk)
	a = m.M
	if o != 0 {
		goto aL
	}
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	t = bl
	goto d
aE:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi + bj
	C = c
	aw = bj
	ax = bh
	goto T
h:
	C = T
	aw = 0
	ax = U
	goto T
aK:
	dx = m.Env.PyObject_GetIter(m, c)
	a = m.M
	T = dx
	U = 0
	goto h
aL:
	bm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dv = m.G29
	if bm == dv {
		goto Y
	}
	dw = m.G28
	if bm == dw {
		goto Y
	}
	au = m.Env.PyObject_GetIter(m, o)
	a = m.M
	av = 0
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		T = au
		U = av
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		T = au
		U = av
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	T = au
	U = av
	goto h
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto Z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	Fn6407(m, q)
	a = m.M
	Fn6407(m, p)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aa
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	d = x
	goto G
aH:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto aM
	}
	dB = m.G13
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bx, dC)
	a = m.M
	if dD == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	by = Fn6422(m, aC)
	a = m.M
	if by == 0 {
		goto g
	}
	h = by
	goto V
aI:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bz + 1
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bA + 1
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto ab
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	E = aD
	bD = V
	bE = 3
	bF = b + 80
	goto aJ
at:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto ac
	}
	dK = m.G13
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bS, dL)
	a = m.M
	if dM != 0 {
		goto aP
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	Y = bT
	goto w
ac:
	aF = Fn6422(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	if aF == 0 {
		Y = R
		goto w
	}
	n = aF
	goto av
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
O:
	aI = m.Env.PySequence_List(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	if aI == 0 {
		u = d
		l = e
		y = bY
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = dS
	H = aI
	goto ay
az:
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aQ:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b3 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	b4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b4 {
		goto ad
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b5
	if b5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	I = X
	r = aK
	b6 = b + 80
	b7 = 1
	goto aA
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cA, b, aD, cB, af, ag, aE, cC, cD, aF, cE, aG, cF, aH, ah, cG int32
	var P, cH, cI, cJ, Q, aI, aJ, ai, aK, cK, aL, cL, aM, s, c, j int32
	var cM, aN, cN, aO, cO, R, cP, cQ, cR, S, aP, aQ, aR, cS, k, aS int32
	var aT, cT, aU, cU, aV, cV, cW, t, T, aW, aX, aY, cX, aZ, cY, aj int32
	var cZ, H, a0, a1, c0, c1, c2, ak, al, a2, a3, am, c3, c4, an, a4 int32
	var a5, a6, ao, a7, o, h, a8, ap, c5, z, c6, a9, c7, ba, c8, c9 int32
	var da, bb, bc, bd, be, db, dc, dd, de, df, dg, dh, p, bf, bg, bh int32
	var aq, di, dj, A, bi, bj, dk, dl, U, ar, bk, bl, bm, bn, I, B int32
	var bo, bp, d, bq, br, bs, bt, bu, bv, bw, bx, dm, C, dn, as, u int32
	var do, by, at, bz, au, bA, dp, V, v, w, bB, dq, av, dr, J, bC int32
	var bD, ds, dt, du, bE, aw, bF, l, bG, bH, bI, bJ, dv, dw, dx, dy int32
	var q, bK, bL, bM, W, ax, bN, bO, bP, bQ, bR, bS, ay, X, dz, dA int32
	var dB, dC, bT, i, bU, dD, dE, dF, dG, bV, bW, bX, bY, dH, dI, bZ int32
	var b0, b1, b2, b3, az, b4, b5, aA, b6, b7, b8, b9, ca, dJ, dK, Y int32
	var dL, dM, K, cb, cc, cd, D, Z, ce, cf, dN, dO, dP, dQ, dR, dS int32
	var E, cg, ch, L, N, aa, ci, cj, ck, cl, cm, e, f, g, ab, cn int32
	var co, n, F, G, ac, cp, cq, cr, cs, ct, aB, aC, x, y, cu, cv int32
	var r, ad, cw, cx, ae, cy, cz, O int32
	var dT int64
	_, _ = cJ, cR
	cA = m.G0
	b = cA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aD = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dT = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dT
	if l3 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto h
	}
	if af == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 70269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 122704
	cP = m.G10
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, R+122245, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	aR = m.G1
	Fn7159(m, aR+70215, 113, aR+2508)
	a = m.M
	O = 0
e:
	m.G0 = b + 112
	return O
s:
	aS = 0
	aT = 127
	if k != 0 {
		goto V
	}
	e = aS
	f = 0
	g = aT
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		n = e
		F = f
		G = g
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		n = e
		F = f
		G = g
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		n = e
		F = f
		G = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	n = e
	F = f
	G = g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ac == 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ct = m.G1
	Fn7159(m, ct+70215, G, ct+2508)
	a = m.M
	aB = 0
	aC = F
W:
	if aC == 0 {
		r = aB
		goto f
	}
	x = aB
	y = aC
g:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		r = x
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		r = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = x
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ad == 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		goto l
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae == 0 {
		O = r
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cy {
		O = r
		goto e
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cz
	if cz != 0 {
		O = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	O = r
	goto e
X:
	cS = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cS
	goto s
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[234])))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aO == j {
		goto X
	}
	cO = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cO
	goto s
q:
	if l2 != 1 {
		goto U
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cK = m.G21
	aL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < aL {
		goto Z
	}
	cL = m.G21
	*(*int32)(unsafe.Add(a, uint32(cL))) = aL + 1
Z:
	aM = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	s = aM
	goto m
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
r:
	cC = m.G1
	cD = Fn7287(m, l3, l1+l2<<2, b+64, b+56, l2, af, cC+70269)
	a = m.M
	if cD < 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF != 0 {
		ah = aF
		goto aa
	}
	cE = m.G21
	aG = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aG {
		goto ab
	}
	cF = m.G21
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG + 1
ab:
	aH = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	ah = aH
aa:
	if l2 != 0 {
		s = ah
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cG != 0 {
		s = ah
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 70269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 122704
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, P+122245, b+32)
	a = m.M
	goto h
T:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto r
V:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[235])))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ad
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, k, aU)
	a = m.M
	t = cV
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if t == 0 {
		goto af
	}
	if 1073741823 < T {
		goto t
	}
	aW = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cX = m.G5
	if t != cX {
		goto ag
	}
	aZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[236])))
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[237])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aj, cZ)
	a = m.M
	if H == 0 {
		goto ah
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	o = H
aj:
	h = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	a8 = 0
	ap = 128
	if h != 0 {
		goto ak
	}
	e = a8
	f = 0
	g = ap
	goto a
ad:
	cW = m.Env.PyObject_GetAttr(m, k, aU)
	a = m.M
	t = cW
	goto ae
v:
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	e = 0
	f = cl
	g = cm
	goto a
af:
	if T <= 1073741823 {
		goto al
	}
	e = aS
	f = 0
	g = aT
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
am:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	an = m.Env.PyObject_VectorcallMethod(m, c4, b+64, int32(-2147483647), am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if an != 0 {
		r = an
		goto f
	}
	e = am
	f = 0
	g = 137
	goto a
ah:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto x
	}
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, a1, c1)
	a = m.M
	if c2 != 0 {
		goto an
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	n = ak
	F = ak
	G = 128
	goto b
x:
	al = Fn7164(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if al != 0 {
		o = al
		goto aj
	}
	a2 = 0
	n = a2
	F = a2
	G = 128
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	a6 = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	ao = 0
	a7 = 127
	if a6 != 0 {
		e = ao
		f = ao
		g = a7
		goto a
	}
	ck = k
	cl = ao
	cm = a7
	goto v
ak:
	c5 = m.G24
	z = *(*int32)(unsafe.Add(a, uint32(c5)))
	if z < 1073741824 {
		goto ao
	}
	c6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c6
ap:
	c7 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c7
y:
	c9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = c9
	da = m.G29
	bb = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto z
	}
	db = m.G29
	dc = m.T0[be].(func(*base.Module, int32, int32) int32)(m, db, h)
	a = m.M
	p = dc
A:
	if p != 0 {
		goto aq
	}
	e = a8
	f = 0
	g = ap
	goto a
ar:
	ba = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(ba))) = z + 2
	if 1073741821 < z {
		goto y
	}
	c8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(c8))) = z + 3
	goto y
ao:
	a9 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = z + 1
	if z != 1073741823 {
		goto ar
	}
	goto ap
z:
	if bc == 0 {
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if dd != 0 {
		de = m.G29
		df = Fn7162(m, de, h)
		a = m.M
		p = df
		goto A
	}
as:
	dg = m.G29
	dh = Fn7163(m, dg, h)
	a = m.M
	p = dh
	goto A
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto B
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
at:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto C
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		e = p
		f = aq
		g = ap
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dl = m.G27
	if dk == dl {
		goto au
	}
	I = o
	B = 0
	bo = b + 68
	bp = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	d = Fn7152(m, I, bo, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if B == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if d != 0 {
		goto aw
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = dm
	N = 128
ax:
	aa = 0
	if L == aa {
		e = aa
		f = d
		g = N
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		e = aa
		f = d
		g = N
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		e = aa
		f = d
		g = N
		goto a
	}
	ck = L
	cl = d
	cm = N
	goto v
au:
	U = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bk {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bk + 1
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	I = U
	B = ar
	bo = b + 64
	bp = 3
	goto av
aw:
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(C)+92))
	as = dn
aA:
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	if u == 0 {
		goto aB
	}
	do = m.G5
	if u != do {
		goto aC
	}
aB:
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if by != 0 {
		as = by
		goto aA
	}
	at = 0
	V = at
	v = at
	w = at
aD:
	bB = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[236])))
	av = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[240])))
	dr = *(*int32)(unsafe.Add(a, uint32(av)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dq, av, dr)
	a = m.M
	if J == 0 {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bC {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bC + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	l = J
aG:
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+52))
	bI = *(*int32)(unsafe.Add(a, uint32(bG)+56))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto H
	}
	dv = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, d)
	a = m.M
	q = dv
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if q != 0 {
		goto aH
	}
	ay = l
J:
	Fn7125(m, ay)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	dz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7125(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	dA = m.G39
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = Fn7297(m, C, dB)
	a = m.M
	if dC != 0 {
		goto aI
	}
	cg = X
	ch = 130
aJ:
	Fn7299(m, C, v, V, w)
	a = m.M
	L = cg
	N = ch
	goto ax
aC:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bz + 1
aK:
	au = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bA + 1
aL:
	dp = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	V = u
	v = au
	w = dp
	goto aD
aE:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto K
	}
	ds = m.G13
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bD, dt)
	a = m.M
	if du != 0 {
		goto aM
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	ay = bE
	goto J
K:
	aw = Fn7164(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	bF = 0
	if aw == bF {
		ay = bF
		goto J
	}
	l = aw
	goto aG
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
H:
	if bH == 0 {
		goto aN
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if dw != 0 {
		dx = Fn7162(m, l, d)
		a = m.M
		q = dx
		goto I
	}
aN:
	dy = Fn7163(m, l, d)
	a = m.M
	q = dy
	goto I
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto L
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+92))
	W = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if W == ax {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	if v == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	if w == 0 {
		x = q
		y = d
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		x = q
		y = d
		goto g
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		x = q
		y = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = q
	y = d
	goto g
aI:
	bT = m.G1
	Fn7159(m, bT+70215, 130, bT+2508)
	a = m.M
	Fn7298(m, C, b+104, b+108, b+100)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
aO:
	dD = m.G22
	if s == dD {
		goto M
	}
	dE = m.G21
	if s == dE {
		goto M
	}
	dF = m.G5
	if s != dF {
		goto aP
	}
M:
	dG = m.G22
	bW = base.B2i32(s == dG)
aQ:
	if bW == 0 {
		goto aR
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aS:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bZ = m.Env.PyObject_VectorcallMethod(m, dI, b+64, int32(-2147483647), bY)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if bZ != 0 {
		goto aT
	}
	D = 133
c:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn7300(m, Z, b+84, b+80, b+76)
	a = m.M
	Fn7298(m, Z, b+96, b+92, b+88)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto O
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn7299(m, Z, dN, dO, dP)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7187(m, Z, dQ, dR, dS)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	cg = i
	ch = D
	goto aJ
aP:
	bV = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aQ
	}
	D = 132
	goto c
aR:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ca
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	Y = 135
	dL = m.G17
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	K = Fn7152(m, dM, b+68, -2147483647)
	a = m.M
	if K == ca {
		D = Y
		goto c
	}
	cb = 0
	Fn7197(m, K, cb, cb, i)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cc {
		D = Y
		goto c
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cd
	if cd != 0 {
		D = Y
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = Y
	goto c
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto S
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Fn7299(m, C, v, V, w)
	a = m.M
	aB = bZ
	aC = d
	goto W
}
func Fn7749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, ca, b, cb, c, d, cc, cd, aI, i, j, aJ, aK, k, l, aL int32
	var ce, aM, aN, aO, cf, cg, n, aP, o, aQ, ch, aR, aS, ci, cj, ck int32
	var p, aT, cl, q, aU, cm, r, aV, cn, s, aW, co, t, aX, cp, u int32
	var aY, cq, v, aZ, cr, w, a0, cs, x, a1, ct, y, a2, cu, z, a3 int32
	var cv, A, a4, cw, B, a5, cx, C, a6, cy, D, a7, cz, E, a8, cA int32
	var F, a9, cB, G, ba, cC, H, bb, cD, I, bc, cE, J, bd, cF, K int32
	var be, cG, L, bf, cH, N, bg, cI, O, bh, cJ, P, bi, cK, Q, bj int32
	var cL, R, bk, cM, S, bl, cN, T, bm, cO, U, bn, cP, V, bo, cQ int32
	var W, bp, cR, X, bq, e, br, cS, Y, bs, cT, Z, bt, cU, aa, bu int32
	var cV, ab, bv, cW, ac, bw, cX, ad, bx, cY, ae, by, cZ, af, bz, c0 int32
	var ag, bA, c1, ah, bB, c2, ai, bC, c3, aj, bD, c4, ak, bE, c5, al int32
	var bF, c6, am, bG, c7, an, bH, c8, ao, bI, c9, ap, bJ, da, aq, bK int32
	var db, ar, bL, dc, as, bM, dd, at, bN, de, au, bO, df, av, bP, dg int32
	var aw, bQ, dh, ax, bR, di, ay, bS, dj, az, bT, dk, aA, bU, dl, aB int32
	var bV, dm, aC, bW, dn, aD, bX, do, aE, bY, bZ, f, dp, dq, dr, b0 int32
	var aF, g, b1, b2, b3, b4, ds, b5, dt, aG, h, b6, b7, du, b8, b9 int32
	_ = dr
	aH = 0
	ca = m.G0
	b = ca - 320
	m.G0 = b
	base.MemoryFill(m, b+176, aH, int32(136))
	cb = m.G1
	base.MemoryCopy(m, b+32, cb+844000, int32(140))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aH {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 == 0 {
		goto j
	}
	aI = l1 + l2<<2
	i = 0
k:
	j = i << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(l3+16+j)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aK == 0 {
		goto l
	}
	k = b + 176
	l = b + 32 | 4
	aL = aK
m:
	ce = *(*int32)(unsafe.Add(a, uint32(aL)))
	if ce == aJ {
		goto n
	}
	aM = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		k = k + aM
		l = l + aM
		aL = aN
		goto m
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	aO = b + 32
	cf = m.G1
	cg = Fn7689(m, aJ, aO, aO, b+316, cf+69320)
	a = m.M
	switch cg + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto o
	}
g:
	aR = i + 1
	if aR != d {
		i = aR
		goto k
	}
p:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ck != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = p
q:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cl != 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = q
s:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cm != 0 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r
u:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
w:
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if co != 0 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aX + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t
y:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cp != 0 {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aY + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
A:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cq != 0 {
		goto C
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v
C:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cr != 0 {
		goto E
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
E:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cs != 0 {
		goto G
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ct != 0 {
		goto I
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a2 + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
I:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cu != 0 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a3 + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
K:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cv != 0 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a4 + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
M:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cw != 0 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a5 + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
O:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cx != 0 {
		goto Q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = C
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cy != 0 {
		goto S
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = D
S:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cz != 0 {
		goto U
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = E
U:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cA != 0 {
		goto W
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = F
W:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cB != 0 {
		goto Y
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = G
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cC != 0 {
		goto aa
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = H
aa:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if cD != 0 {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = I
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cE != 0 {
		goto ae
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bd + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = J
ae:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cF != 0 {
		goto ag
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = K
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cG != 0 {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bf + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = L
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cH != 0 {
		goto ak
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bg {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bg + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = N
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cI != 0 {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bh + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cJ != 0 {
		goto ao
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bi + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = P
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cK != 0 {
		goto aq
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = Q
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cL != 0 {
		goto as
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = R
as:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cM != 0 {
		goto au
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bl + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = S
au:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cN != 0 {
		goto aw
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bm {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bm + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = T
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cO != 0 {
		goto ay
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = U
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cP != 0 {
		goto aA
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bo + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = V
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cQ != 0 {
		goto aC
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bp {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bp + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = W
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cR != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = X
b:
	ds = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < b5 {
		goto aF
	}
	dt = m.G5
	*(*int32)(unsafe.Add(a, uint32(dt))) = b5 + 1
aF:
	aG = 0
aG:
	h = *(*int32)(unsafe.Add(a, uint32(b+176+aG)))
	if h == 0 {
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	du = m.G5
	b8 = aG + 4
	if b8 != 136 {
		aG = b8
		goto aG
	}
	b9 = du
aH:
	m.G0 = b + 320
	return b9
h:
	aF = b0
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b+176+aF)))
	if g == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	b3 = aF + 4
	if b3 != 136 {
		aF = b3
		goto aI
	}
	b4 = m.G1
	Fn7562(m, b4+69279, 1288, b4+2283)
	a = m.M
	b9 = 0
	goto aH
a:
	b0 = 0
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 69320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27185
	dp = m.G10
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, f+122245, b)
	a = m.M
	b0 = bZ
	goto h
e:
	if l2 != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bs {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bs + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
aL:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cT != 0 {
		goto aM
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cU != 0 {
		goto aO
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aa
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cV != 0 {
		goto aQ
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ab
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cW != 0 {
		goto aS
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
aS:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cX != 0 {
		goto aU
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
aU:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cY != 0 {
		goto aW
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+36))
	by = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cZ != 0 {
		goto aY
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bz + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c0 != 0 {
		goto a0
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ag
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c1 != 0 {
		goto a2
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bB {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bB + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ah
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c2 != 0 {
		goto a4
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bC {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ai
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c3 != 0 {
		goto a6
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
a6:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c4 != 0 {
		goto a8
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ak
a8:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 != 0 {
		goto ba
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bF + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = al
ba:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c6 != 0 {
		goto bc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bG + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
bc:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c7 != 0 {
		goto be
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bH {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bH + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = an
be:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c8 != 0 {
		goto bg
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
bg:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c9 != 0 {
		goto bi
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
bi:
	da = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if da != 0 {
		goto bk
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bK + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aq
bk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if db != 0 {
		goto bm
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bL {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bL + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
bm:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dc != 0 {
		goto bo
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = as
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dd != 0 {
		goto bq
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bN + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = at
bq:
	de = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if de != 0 {
		goto bs
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bO + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
bs:
	df = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if df != 0 {
		goto bu
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = av
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dg != 0 {
		goto bw
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bQ + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aw
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dh != 0 {
		goto by
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bR {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bR + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ax
by:
	di = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if di != 0 {
		goto bA
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ay
bA:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dj != 0 {
		goto bC
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
bC:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dk != 0 {
		goto bE
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bU {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bU + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aA
bE:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dl != 0 {
		goto bG
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aB
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dm != 0 {
		goto bI
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aC
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dn != 0 {
		goto bK
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
bK:
	do = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if do != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aE
	goto b
j:
	aS = 0
	ci = m.G1
	cj = Fn7691(m, l3, b+32, b+176, aS, d, ci+69320, 1)
	a = m.M
	if cj < aS {
		goto a
	}
	goto p
o:
	o = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ + 1
bN:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b+176+ch<<2))) = o
	goto g
n:
	n = *(*int32)(unsafe.Add(a, uint32(aI+j)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cS != 0 {
		goto aL
	}
	goto i
	goto i
}
func Fn7769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cr, c, cs, ag, ah, at, ai, ct, cu, J, X, cv, cw, cx, Y int32
	var au, b, aj, av, cy, d, cz, aw, ax, cA, Z, cB, cC, cD, ay, az int32
	var cE, E, A, cF, aA, cG, aB, cH, cI, e, cJ, aC, cK, aD, cL, cM int32
	var f, H, cN, aE, cO, aF, cP, cQ, g, I, cR, aG, cS, aH, cT, cU int32
	var u, K, cV, aI, cW, aJ, cX, cY, w, P, cZ, aK, c0, aL, c1, c2 int32
	var x, T, c3, aM, c4, aN, c5, c6, y, aa, c7, aO, c8, aP, c9, da int32
	var z, ak, db, aQ, dc, aR, dd, de, Q, aS, df, dg, aT, aU, dh, ab int32
	var di, ac, dj, dk, B, aV, al, dl, dm, aW, aX, am, aY, aZ, a0, a1 int32
	var dn, do, an, C, dp, a2, dq, a3, dr, ds, R, dt, du, a4, a5, dv int32
	var ad, dw, ae, dx, dy, D, a6, a7, a8, dz, dA, a9, ba, ao, bb, bc int32
	var bd, be, dB, dC, ap, L, dD, bf, dE, bg, dF, dG, N, dH, dI, aq int32
	var ar, bh, bi, bj, bk, S, F, bl, bm, dJ, O, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, G int32
	var h, v, i, j, k, l, n, o, p, q, r, s, t, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, U, cn, V, af, co, cp, cq, W int32
	var dK int64
	_, _ = cx, cD
	as = 0
	cr = m.G0
	c = cr - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = as
	cs = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dK
	if l3 == as {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 85191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 122704
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, Z+122245, c)
	a = m.M
b:
	cq = m.G1
	Fn7562(m, cq+85115, 1760, cq+2283)
	a = m.M
	W = 0
c:
	m.G0 = c + 128
	return W
x:
	A = 0
	if E != 0 {
		goto U
	}
	bW = 1762
V:
	G = 0
	h = G
	v = d
	i = G
	j = G
	k = A
	l = bW
	n = G
	o = G
	p = G
	q = G
	r = G
	s = G
	t = G
a:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto y
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if E == 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bZ {
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b0
	if b0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b1 {
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	if b2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto g
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if t == 0 {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		goto h
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if s == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto i
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto j
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto k
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto l
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ch {
		goto n
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	if ci != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if h == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if k == 0 {
		U = l
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cl {
		U = l
		goto d
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cm
	if cm != 0 {
		U = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	U = l
d:
	cn = m.G1
	Fn7562(m, cn+85115, U, cn+2283)
	a = m.M
	V = 0
W:
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if af == 0 {
		W = V
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		W = V
		goto c
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		W = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	W = V
	goto c
X:
	cE = m.Env.PyObject_GetAttr(m, b, aw)
	a = m.M
	E = cE
	goto x
Y:
	if J == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < av {
		d = aj
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = av + 1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = cy
Z:
	cz = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[243])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if ax == 0 {
		goto X
	}
	cA = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, b, aw)
	a = m.M
	E = cA
	goto x
v:
	if l2 != 1 {
		goto T
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Y
	b = Y
	goto p
w:
	ai = 0
	ct = m.G1
	cu = Fn7687(m, l3, l1+l2<<2, c+64, ai, c+60, l2, ag, ct+85191, ai)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cu < ai {
		goto Y
	}
	if l2 != 0 {
		b = J
		goto p
	}
	if J != 0 {
		b = J
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = X + 85191
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X + 122704
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, X+122245, c+32)
	a = m.M
	goto b
S:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ah
	goto w
U:
	cF = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[244])))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aB == 0 {
		goto ac
	}
	cH = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, b, aA)
	a = m.M
	e = cH
ad:
	if e != 0 {
		goto ae
	}
	bW = 1763
	goto V
ac:
	cI = m.Env.PyObject_GetAttr(m, b, aA)
	a = m.M
	e = cI
	goto ad
ae:
	cJ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[245])))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aD == 0 {
		goto af
	}
	cL = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	f = cL
ag:
	if f != 0 {
		goto ah
	}
	H = 0
	h = H
	v = d
	i = H
	j = e
	k = A
	l = 1764
	n = H
	o = H
	p = H
	q = H
	r = H
	s = H
	t = H
	goto a
af:
	cM = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	f = cM
	goto ag
ah:
	cN = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[246])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aF == 0 {
		goto ai
	}
	cP = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, b, aE)
	a = m.M
	g = cP
aj:
	if g != 0 {
		goto ak
	}
	I = 0
	h = I
	v = d
	i = I
	j = e
	k = A
	l = 1765
	n = f
	o = I
	p = I
	q = I
	r = I
	s = I
	t = I
	goto a
ai:
	cQ = m.Env.PyObject_GetAttr(m, b, aE)
	a = m.M
	g = cQ
	goto aj
ak:
	cR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[247])))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aH == 0 {
		goto al
	}
	cT = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	u = cT
am:
	if u != 0 {
		goto an
	}
	K = 0
	h = K
	v = d
	i = K
	j = e
	k = A
	l = 1766
	n = f
	o = K
	p = K
	q = K
	r = K
	s = K
	t = g
	goto a
al:
	cU = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	u = cU
	goto am
an:
	cV = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[248])))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aJ == 0 {
		goto ao
	}
	cX = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, b, aI)
	a = m.M
	w = cX
ap:
	if w != 0 {
		goto aq
	}
	P = 0
	h = P
	v = d
	i = P
	j = e
	k = A
	l = 1767
	n = f
	o = P
	p = P
	q = P
	r = P
	s = u
	t = g
	goto a
ao:
	cY = m.Env.PyObject_GetAttr(m, b, aI)
	a = m.M
	w = cY
	goto ap
aq:
	cZ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[249])))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aL == 0 {
		goto ar
	}
	c1 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	x = c1
as:
	if x != 0 {
		goto at
	}
	T = 0
	h = T
	v = d
	i = T
	j = e
	k = A
	l = 1768
	n = f
	o = T
	p = T
	q = T
	r = w
	s = u
	t = g
	goto a
ar:
	c2 = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	x = c2
	goto as
at:
	c3 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[250])))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if aN == 0 {
		goto au
	}
	c5 = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, b, aM)
	a = m.M
	y = c5
av:
	if y != 0 {
		goto aw
	}
	aa = 0
	h = aa
	v = d
	i = aa
	j = e
	k = A
	l = 1769
	n = f
	o = aa
	p = aa
	q = x
	r = w
	s = u
	t = g
	goto a
au:
	c6 = m.Env.PyObject_GetAttr(m, b, aM)
	a = m.M
	y = c6
	goto av
aw:
	c7 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[251])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aP == 0 {
		goto ax
	}
	c9 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	z = c9
ay:
	if z != 0 {
		goto az
	}
	ak = 0
	h = ak
	v = d
	i = ak
	j = e
	k = A
	l = 1770
	n = f
	o = ak
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
ax:
	da = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	z = da
	goto ay
az:
	db = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[252])))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if aR == 0 {
		goto aA
	}
	dd = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, b, aQ)
	a = m.M
	Q = dd
aB:
	aS = 1771
	if Q == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dh = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[252])))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if dg&33554432 == 0 {
		goto aC
	}
	if ac == 0 {
		goto aD
	}
	dj = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	B = dj
aE:
	if B == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
aF:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = al
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	aW = m.Env.PyObject_VectorcallMethod(m, dm, c+64, int32(-2147483647), al)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto r
	}
	am = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	if am != 0 {
		aZ = am
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY
aG:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if aW != 0 {
		C = aW
		goto A
	}
	a1 = 0
	h = al
	v = d
	i = a1
	j = e
	k = a1
	l = aS
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aA:
	de = m.Env.PyObject_GetAttr(m, b, aQ)
	a = m.M
	Q = de
	goto aB
q:
	bV = 0
	h = bV
	v = d
	i = bV
	j = e
	k = A
	l = aS
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
A:
	dp = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[254])))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a3 == 0 {
		goto aH
	}
	dr = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, b, a2)
	a = m.M
	R = dr
aI:
	if R != 0 {
		goto aJ
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = 1773
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aC:
	if ac == 0 {
		goto aK
	}
	dn = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, b, ab)
	a = m.M
	an = dn
aL:
	if an == 0 {
		goto q
	}
	C = an
	goto A
aD:
	dk = m.Env.PyObject_GetAttr(m, b, ab)
	a = m.M
	B = dk
	goto aE
aK:
	do = m.Env.PyObject_GetAttr(m, b, ab)
	a = m.M
	an = do
	goto aL
aH:
	ds = m.Env.PyObject_GetAttr(m, b, a2)
	a = m.M
	R = ds
	goto aI
aJ:
	dt = *(*int32)(unsafe.Add(a, uint32(R)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	dv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[254])))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if du&536870912 == 0 {
		goto aM
	}
	if ae == 0 {
		goto aN
	}
	dx = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	D = dx
aO:
	a6 = 1772
	if D != 0 {
		goto aP
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = a6
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
C:
	dD = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[255])))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bg == 0 {
		goto aQ
	}
	dF = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, b, bf)
	a = m.M
	N = dF
aR:
	if N != 0 {
		goto aS
	}
	h = L
	v = d
	i = C
	j = e
	k = A
	l = 1775
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aM:
	if ae == 0 {
		goto aT
	}
	dB = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, b, ad)
	a = m.M
	ap = dB
aU:
	if ap != 0 {
		L = ap
		goto C
	}
	h = 0
	v = d
	i = C
	j = e
	k = A
	l = 1774
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aN:
	dy = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	D = dy
	goto aO
aP:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
aV:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a8
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = D
	a9 = m.Env.PyObject_VectorcallMethod(m, dA, c+64, int32(-2147483647), a8)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto s
	}
	ao = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		bc = ao
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto s
	}
	bc = bb
aW:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if a9 != 0 {
		L = a9
		goto C
	}
	be = 0
	h = be
	v = d
	i = C
	j = e
	k = be
	l = a6
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
aT:
	dC = m.Env.PyObject_GetAttr(m, b, ad)
	a = m.M
	ap = dC
	goto aU
aQ:
	dG = m.Env.PyObject_GetAttr(m, b, bf)
	a = m.M
	N = dG
	goto aR
aS:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dI = m.G27
	if dH == dI {
		goto aX
	}
	S = d
	F = 0
	bl = -2147483648
	bm = c + 64 | 4
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = F
	dJ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[256])))
	if O == 0 {
		goto aZ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bn + 1
a0:
	bo = m.Env.PyObject_Vectorcall(m, S, bm, bl, O)
	a = m.M
	if F == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto D
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto E
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	if bo != 0 {
		V = bo
		goto W
	}
	U = 1761
	goto d
aX:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bh {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bh + 1
a1:
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bj {
		goto R
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	S = aq
	F = ar
	bl = 1
	bm = c + 64
	goto aY
aZ:
	if F == 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	h = L
	v = S
	i = C
	j = e
	k = N
	l = 1761
	n = f
	o = z
	p = y
	q = x
	r = w
	s = u
	t = g
	goto a
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, cS, b, cT, ak, al, aE, cU, cV, t, ad, cW, cX, cY, ae, aF int32
	var c, n, aG, aH, cZ, am, c0, F, aI, af, c1, c2, c3, aJ, aK, aL int32
	var c4, c5, c6, aM, f, c7, aN, c8, aO, c9, da, g, aP, aQ, db, dc int32
	var an, ao, aR, aS, aT, aU, aV, G, y, aW, d, aX, aY, aZ, a0, a1 int32
	var dd, de, df, dg, a2, a3, a4, a5, ap, dh, di, o, dj, dk, aq, ar int32
	var a6, a7, a8, a9, ba, z, bb, ag, as, dl, dm, u, bc, H, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, dn, at, do, I, bm, bn, dp, dq, dr int32
	var bo, h, ds, bp, dt, bq, du, dv, i, br, bs, dw, dx, au, av, bt int32
	var bu, bv, bw, J, bx, A, by, p, bz, bA, bB, bC, bD, bE, bF, dy int32
	var aw, dz, K, bG, bH, dA, dB, dC, bI, j, dD, bJ, dE, bK, dF, dG int32
	var e, bL, bM, bN, dH, bO, dI, dJ, dK, dL, bP, dM, dN, dO, dP, bQ int32
	var dQ, dR, dS, dT, bR, dU, dV, dW, dX, dY, ax, ay, bS, bT, bU, bV int32
	var bW, B, bX, v, dZ, d0, d1, d2, d3, w, bY, L, bZ, b0, b1, b2 int32
	var b3, b4, b5, d4, az, d5, N, b6, b7, d6, d7, d8, b8, k, d9, b9 int32
	var ea, ca, eb, ec, l, cb, cc, ed, ee, aA, aB, cd, ce, cf, cg, C int32
	var O, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, q, P int32
	var Q, R, S, T, cu, cv, cw, cx, cy, U, V, W, X, cz, cA, cB int32
	var cC, cD, cE, cF, cG, Y, D, E, r, cH, cI, cJ, aC, Z, aa, ab int32
	var cK, cL, ah, ai, cM, x, s, cN, cO, aj, cP, cQ, cR, ac int32
	var ef int64
	_, _, _, _, _, _ = cY, c3, dK, dO, dS, dW
	aD = 0
	cS = m.G0
	b = cS - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	cT = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(cT)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	if l3 == aD {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af + 72664
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af + 122704
	c1 = m.G10
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, af+122245, b+64)
	a = m.M
b:
	cR = m.G1
	Fn7809(m, cR+72539, 503, cR+1441)
	a = m.M
	ac = 0
d:
	m.G0 = b + 160
	return ac
c:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aj == 0 {
		ac = s
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		ac = s
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cQ
	if cQ != 0 {
		ac = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	ac = s
	goto d
e:
	cM = m.G1
	Fn7809(m, cM+72539, ai, cM+1441)
	a = m.M
	x = ah
	s = 0
	goto c
v:
	ah = c
	ai = 506
	goto e
h:
	c7 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[260])))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if aO == 0 {
		goto Y
	}
	c9 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	g = c9
Z:
	if g != 0 {
		goto aa
	}
	U = 506
	V = c
	W = f
	X = 0
w:
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		Y = U
		D = V
		E = 0
		r = X
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	cB = 0
	if cA != 0 {
		Y = U
		D = V
		E = cB
		r = X
		goto f
	}
	cC = U
	cD = V
	cE = W
	cF = cB
	cG = X
ab:
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	Y = cC
	D = cD
	E = cF
	r = cG
f:
	if r == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	cJ = m.G1
	Fn7809(m, cJ+72539, Y, cJ+1441)
	a = m.M
	aC = 0
	if E == aC {
		x = D
		s = aC
		goto c
	}
	Z = D
	aa = aC
	ab = E
x:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		x = Z
		s = aa
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		x = Z
		s = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	x = Z
	s = aa
	goto c
ac:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ad
	}
	c4 = m.G13
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, aL, c5)
	a = m.M
	if c6 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aM = Fn7812(m, am)
	a = m.M
	if aM == 0 {
		goto v
	}
	f = aM
	goto h
ae:
	if t == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
af:
	aH = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[258])))
	am = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[259])))
	c0 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, am, c0)
	a = m.M
	if F == 0 {
		goto ac
	}
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aI {
		f = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	f = F
	goto h
s:
	if l2 != 1 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	c = ae
	goto j
t:
	cU = m.G1
	cV = Fn7913(m, l3, l1+l2<<2, b+128, b+124, l2, ak, cU+72664)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cV < 0 {
		goto ae
	}
	if l2 != 0 {
		c = t
		goto j
	}
	if t != 0 {
		c = t
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad + 72664
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad + 122704
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, ad+122245, b+96)
	a = m.M
	goto b
W:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	goto t
Y:
	da = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	g = da
	goto Z
k:
	ah = c
	ai = 513
	goto e
l:
	ah = p
	ai = 515
	goto e
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dc = m.G27
	if db == dc {
		goto ai
	}
	aV = b + 132
	G = g
	y = 0
	aW = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	d = Fn7802(m, G, aV, aW)
	a = m.M
	if y == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	a1 = 506
	if d == 0 {
		q = a1
		goto a
	}
	dd = m.G22
	if d == dd {
		goto A
	}
	de = m.G21
	if d == de {
		goto A
	}
	df = m.G5
	if d != df {
		goto ak
	}
A:
	dg = m.G22
	a3 = base.B2i32(d == dg)
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if a3 == 0 {
		goto am
	}
	ap = 507
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[261])))
	o = Fn7796(m, di)
	a = m.M
	if o == 0 {
		q = ap
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dk = m.G27
	if dj == dk {
		goto an
	}
	ba = b + 132
	z = o
	bb = -2147483647
	ag = 0
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	as = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dm
	u = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[264])))
	if u == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 1
aq:
	H = m.Env.PyObject_Vectorcall(m, z, ba, bb, u)
	a = m.M
	Fn7782(m, ag)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto D
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if H == 0 {
		q = ap
		goto a
	}
	bh = 0
	Fn7844(m, H, bh, bh)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		q = ap
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	bk = 507
	if bj == 0 {
		cs = H
		ct = bk
		goto E
	}
	q = bk
a:
	ah = c
	ai = q
	goto e
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ar:
	aS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aS + 1
as:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aV = b + 128
	G = an
	y = ao
	aW = 2
	goto aj
G:
	U = cw
	V = p
	W = cx
	X = cy
	goto w
g:
	cw = 516
	cx = e
	cy = 0
	goto G
at:
	cw = 515
	cx = B
	cy = v
	goto G
n:
	cu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cu {
		Y = P
		D = Q
		E = S
		r = T
		goto f
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv == 0 {
		cC = P
		cD = Q
		cE = R
		cF = S
		cG = T
		goto ab
	}
	Y = P
	D = Q
	E = S
	r = T
	goto f
ap:
	P = 507
	Q = c
	R = z
	S = 0
	T = ag
	goto n
E:
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	q = ct
	goto a
au:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		q = a1
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	cr = 506
	if cq != 0 {
		q = cr
		goto a
	}
	cs = d
	ct = cr
	goto E
ak:
	a2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a2 < 0 {
		goto au
	}
	a3 = a2
	goto al
am:
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[258])))
	at = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[259])))
	do = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dn, at, do)
	a = m.M
	if I == 0 {
		goto av
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		h = I
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bm + 1
	h = I
H:
	ds = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[265])))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bq == 0 {
		goto aw
	}
	du = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	i = du
ax:
	if i != 0 {
		goto ay
	}
	U = 513
	V = c
	W = h
	X = 0
	goto w
an:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a7 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7 + 1
aA:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto I
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	ba = b + 128
	z = aq
	bb = 2
	ag = ar
	goto ao
av:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto aB
	}
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bn, dq)
	a = m.M
	if dr == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bo = Fn7812(m, at)
	a = m.M
	if bo == 0 {
		goto k
	}
	h = bo
	goto H
aw:
	dv = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	i = dv
	goto ax
ay:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dx = m.G27
	if dw == dx {
		goto aC
	}
	J = i
	bx = b + 132
	A = 0
	by = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	p = Fn7802(m, J, bx, by)
	a = m.M
	if A == 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if p == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bF = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[258])))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[259])))
	dz = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dy, aw, dz)
	a = m.M
	if K == 0 {
		goto aE
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		j = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bG + 1
	j = K
M:
	dD = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[266])))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if bK == 0 {
		goto aF
	}
	dF = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, j, bJ)
	a = m.M
	e = dF
aG:
	if e != 0 {
		goto aH
	}
	bL = 0
	P = 515
	Q = p
	R = j
	S = bL
	T = bL
	goto n
aC:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bt {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
aI:
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bu + 1
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto N
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	J = au
	bx = b + 128
	A = av
	by = 2
	goto aD
aE:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aK
	}
	dA = m.G13
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = m.Env.PyErr_GivenExceptionMatches(m, bH, dB)
	a = m.M
	if dC == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aK:
	bI = Fn7812(m, aw)
	a = m.M
	if bI == 0 {
		goto l
	}
	j = bI
	goto M
aF:
	dG = m.Env.PyObject_GetAttr(m, j, bJ)
	a = m.M
	e = dG
	goto aG
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if dH == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bO + 26556
		dI = m.G11
		dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
		dK = m.Env.PyErr_Format(m, dJ, bO+61685, b)
		a = m.M
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if dL == 0 {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP + 65697
		dM = m.G11
		dN = *(*int32)(unsafe.Add(a, uint32(dM)))
		dO = m.Env.PyErr_Format(m, dN, bP+61685, b+16)
		a = m.M
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dP == 0 {
		bQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 25947
		dQ = m.G11
		dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
		dS = m.Env.PyErr_Format(m, dR, bQ+61685, b+32)
		a = m.M
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dT == 0 {
		bR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR + 60666
		dU = m.G11
		dV = *(*int32)(unsafe.Add(a, uint32(dU)))
		dW = m.Env.PyErr_Format(m, dV, bR+61685, b+48)
		a = m.M
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dY = m.G27
	if dX == dY {
		goto aL
	}
	bW = b + 128 | 4
	B = e
	bX = -2147483648
	v = 0
aM:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2
	d3 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[267])))
	if w == 0 {
		goto at
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bY + 1
aN:
	L = m.Env.PyObject_Vectorcall(m, B, bW, bX, w)
	a = m.M
	if v == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	if L == 0 {
		goto l
	}
	b5 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[258])))
	az = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[259])))
	d5 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d4, az, d5)
	a = m.M
	if N == 0 {
		goto aO
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		k = N
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b6 + 1
	k = N
R:
	d9 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[268])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if ca == 0 {
		goto aP
	}
	eb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, k, b9)
	a = m.M
	l = eb
aQ:
	if l != 0 {
		goto aR
	}
	P = 518
	Q = p
	R = k
	S = L
	T = 0
	goto n
aL:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bS + 1
aS:
	bT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bT + 1
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bW = b + 128
	B = ax
	bX = 1
	v = ay
	goto aM
q:
	co = m.G1
	Fn7809(m, co+72539, 518, co+1441)
	a = m.M
	Z = p
	aa = 0
	ab = L
	goto x
aO:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, b7, d7)
	a = m.M
	if d8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn7812(m, az)
	a = m.M
	if b8 == 0 {
		goto q
	}
	k = b8
	goto R
aP:
	ec = m.Env.PyObject_GetAttr(m, k, b9)
	a = m.M
	l = ec
	goto aQ
aR:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	ed = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ee = m.G27
	if ed == ee {
		goto aV
	}
	C = 0
	O = l
	ch = b + 132
	ci = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	cj = Fn7802(m, O, ch, ci)
	a = m.M
	if C == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	cm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cn
	if cn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if cj != 0 {
		Z = p
		aa = cj
		ab = L
		goto x
	}
	goto q
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cd + 1
aX:
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ce {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
aY:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	C = aB
	O = aA
	ch = b + 128
	ci = 3
	goto aW
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c4, b, f, c5, aI, aJ, a6, c6, c7, z, ak, c8, c9, da, al int32
	var a7, n, O, db, dc, dd, de, a8, df, dg, am, dh, di, dj, a9, ba int32
	var k, bb, bc, aK, dk, dl, bd, be, bf, bg, bh, P, e, A, bi, l int32
	var dm, bj, dn, bk, do, dp, g, Q, bl, dq, dr, bm, bn, an, ds, bo int32
	var G, aL, bp, bq, h, dt, du, br, H, dv, aM, bs, aN, bt, aO, bu int32
	var dw, aP, aQ, bv, bw, bx, dx, dy, dz, aR, by, bz, bA, bB, bC, R int32
	var I, bD, bE, bF, dA, aS, dB, S, bG, bH, dC, dD, dE, bI, B, dF int32
	var bJ, bK, bL, J, K, aT, c, d, bM, dG, bN, dH, dI, dJ, bO, dK int32
	var dL, bP, dM, bQ, bR, bS, bT, C, bU, bV, dN, dO, aU, aV, bW, bX int32
	var dP, ao, ap, T, aW, aX, o, bY, bZ, b0, i, j, dQ, U, b1, b2 int32
	var b3, D, b4, b5, b6, dR, aq, dS, V, b7, b8, dT, dU, dV, dW, dX int32
	var dY, b9, dZ, d0, d1, d2, d3, ca, cb, cc, cd, ce, cf, cg, d4, aY int32
	var d5, W, ch, ci, d6, d7, d8, cj, aZ, p, d9, ck, ea, cl, eb, ec int32
	var q, r, a0, ed, ee, ef, eg, eh, ei, cm, cn, co, ej, ek, L, X int32
	var cp, cq, a1, a2, cr, cs, s, E, ar, as, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, at, t, cD, el, cE, cF, Y, Z, cG, cH, cI, cJ int32
	var F, cK, cL, a3, a4, a5, au, av, aw, cM, cN, ax, ay, u, v, w int32
	var x, cO, az, aA, aB, aC, aD, cP, cQ, aa, N, ab, ac, y, ad, aE int32
	var cR, cS, cT, cU, cV, ae, af, aF, aG, ag, cW, cX, cY, cZ, aH, c0 int32
	var c1, c2, c3, ah, ai int32
	var em int64
	_, _, _, _, _ = da, dj, dJ, dY, d3
	aj = 0
	c4 = m.G0
	b = c4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == aj {
		ah = b
		ai = aj
		goto h
	}
	c5 = m.G1
	em = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = em
	if l3 == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 63820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 122704
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, am+122245, b+32)
	a = m.M
c:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bh = m.G1
	Fn9173(m, bh+63792, 58, bh+2124)
	a = m.M
	ah = b
	ai = aj
h:
	m.G0 = ah + 112
	return ai
G:
	if ag == 0 {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cW {
		goto k
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX
	if cX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	if ae == 0 {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto l
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if aH == 0 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c0 {
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c1
	if c1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c2 {
		ah = af
		ai = aF
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c3
	if c3 != 0 {
		ah = af
		ai = aF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ah = af
	ai = aF
	goto h
e:
	aE = *(*int32)(unsafe.Add(a, uint32(N)+104))
	if aE == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto n
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cS
	if cS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	cV = m.G1
	Fn9173(m, cV+63792, ad, cV+2124)
	a = m.M
	ae = aa
	af = N
	aF = 0
	aG = ab
	ag = ac
	goto G
H:
	cP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cP {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cQ
	if cQ != 0 {
		aa = aA
		N = b
		ab = f
		ac = aB
		y = aC
		ad = aD
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = aA
	N = b
	ab = f
	ac = aB
	y = aC
	ad = aD
	goto e
a:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cO == 0 {
		aa = u
		N = b
		ab = f
		ac = v
		y = w
		ad = x
		goto e
	}
	az = cO
	aA = u
	aB = v
	aC = w
	aD = x
	goto H
i:
	u = 0
	v = ay
	w = O
	x = ax
	goto a
I:
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cM {
		ax = av
		ay = aw
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cN
	if cN != 0 {
		ax = av
		ay = aw
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ax = av
	ay = aw
	goto i
f:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if P != 0 {
		goto ah
	}
	if 1073741823 < A {
		goto J
	}
	bi = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto ai
	}
	J = 0
	K = 66
g:
	Fn9161(m, J)
	a = m.M
	a3 = l
	a4 = K
	a5 = 0
aj:
	if a3 == 0 {
		ax = a4
		ay = a5
		goto i
	}
	au = a3
	av = a4
	aw = a5
	goto I
ak:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k != 0 {
		goto al
	}
	bb = 0
	u = bb
	v = bb
	w = O
	x = 66
	goto a
am:
	if z == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
p:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[270])))
	dd = m.Env.PyObject_GetOptionalAttr(m, n, dc, b+88)
	a = m.M
	if dd != 0 {
		goto ak
	}
	de = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < a8 {
		goto an
	}
	df = m.G5
	*(*int32)(unsafe.Add(a, uint32(df))) = a8 + 1
an:
	dg = m.G5
	P = 0
	e = dg
	goto f
D:
	if l2 != 1 {
		goto ag
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a7 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	n = al
	goto p
E:
	c6 = m.G1
	c7 = Fn9249(m, l3, l1+l2<<2, b+88, f, b+84, l2, aI, c6+63820, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c7 < 0 {
		goto am
	}
	if l2 != 0 {
		n = z
		goto p
	}
	if z != 0 {
		n = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 63820
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 122704
	c8 = m.G10
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, ak+122245, b+64)
	a = m.M
	goto c
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto E
al:
	bc = m.G22
	aK = base.B2i32(k == bc)
	if k == bc {
		P = aK
		e = k
		goto f
	}
	dk = m.G21
	if k == dk {
		P = aK
		e = k
		goto f
	}
	dl = m.G5
	if k == dl {
		P = aK
		e = k
		goto f
	}
	bd = 0
	be = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bd <= be {
		P = be
		e = k
		goto f
	}
	au = k
	av = 66
	aw = bd
	goto I
b:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto aq
	}
	u = 0
	v = c
	w = O
	x = 69
	goto a
K:
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	c = aT
	goto b
ai:
	dm = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[271])))
	dn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if bk == 0 {
		goto ar
	}
	do = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, n, bj)
	a = m.M
	g = do
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	Q = 67
	if g != 0 {
		goto at
	}
	J = 0
	K = Q
	goto g
ah:
	if 1073741823 < A {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A == 0 {
		aT = e
		goto K
	}
	c = e
	goto b
ar:
	dp = m.Env.PyObject_GetAttr(m, n, bj)
	a = m.M
	g = dp
	goto as
at:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dq = m.G28
	if bl == dq {
		goto au
	}
	dr = m.G29
	if bl != dr {
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aw:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	G = g
	aL = bn
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto L
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	if bq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	h = 0
q:
	if aL != 0 {
		goto ay
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)+4))
	du = m.G28
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dt != du {
		goto az
	}
	if br <= H {
		goto M
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(dv+H<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bs < 1073741824 {
		aO = aM
		bu = bs
		goto N
	}
	aP = aM
	aQ = H
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 1
	I = aP
aA:
	if h == 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[272])))
	aS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[273])))
	dB = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dA, aS, dB)
	a = m.M
	if S == 0 {
		goto aB
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		B = S
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bG + 1
	B = S
P:
	dF = m.Env.PyDict_SetItem(m, l, I, B)
	a = m.M
	if dF != 0 {
		bL = B
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		h = I
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		h = I
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = I
	goto q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = -1
	an = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	if an == 0 {
		J = 0
		K = Q
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+112))
	if bo != 0 {
		G = an
		aL = bo
		goto ax
	}
	J = 0
	K = Q
	goto g
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	J = I
	K = Q
	goto g
s:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	by = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if h == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	if R == 1073741823 {
		c = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		c = l
		goto b
	}
	aT = l
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto s
ay:
	bv = m.T0[aL].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	if bv != 0 {
		I = bv
		goto aA
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == bw {
		goto s
	}
	dx = m.G18
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = Fn9194(m, bx, dy)
	a = m.M
	if dz != 0 {
		goto aD
	}
	J = h
	K = Q
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aP = aO
	aQ = dw
	goto O
az:
	if br <= H {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G+16+H<<2)))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		aP = aN
		aQ = H
		goto O
	}
	aO = aN
	bu = bt
	goto N
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
Q:
	goto aC
aB:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aE
	}
	dC = m.G13
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, bH, dD)
	a = m.M
	if dE == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	bI = Fn9175(m, aS)
	a = m.M
	if bI != 0 {
		B = bI
		goto P
	}
aF:
	bL = 0
	goto Q
aq:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bM
	dG = m.G5
	if c != dG {
		goto aG
	}
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bN + 19817
	dH = m.G4
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, bN+122409, b)
	a = m.M
	F = bM
d:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	a3 = F
	a4 = 70
	a5 = c
	goto aj
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = m.G9
	dL = m.G1
	if bO == dK {
		goto aH
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[274])))
	dM = m.G33
	if bO != dM {
		goto aI
	}
aH:
	bQ = m.Env.PyDict_Size(m, c)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR <= 1073741823 {
		goto aJ
	}
	T = c
	aW = 1
	aX = bQ
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if T != 0 {
		o = T
		bY = aW
		bZ = aX
		goto U
	}
	F = 0
	goto d
U:
	b0 = 0
	i = b0
	j = b0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dQ = Fn9258(m, o, bZ, b+100, b+104, b+108, bY)
	a = m.M
	switch dQ + 1 {
	case 0:
		Y = i
		Z = j
		goto V
	case 1:
		goto aK
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == b3 {
		goto w
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto w
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	b6 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[272])))
	aq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[275])))
	dS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aq, dS)
	a = m.M
	if V == 0 {
		goto aL
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		at = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	at = V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cD + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	el = m.Env.PyDict_SetItem(m, d, U, t)
	a = m.M
	if el != 0 {
		goto x
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		i = U
		j = D
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		i = U
		j = D
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = U
	j = D
	goto u
X:
	o = C
	bY = bT
	bZ = 0
	goto U
aI:
	if bP == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bT = 0
	C = m.Env.PyObject_VectorcallMethod(m, bP, b+88, int32(-2147483647), bT)
	a = m.M
	if C != 0 {
		goto aO
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bU
	F = bU
	goto d
aJ:
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + bS
	T = c
	aW = bS
	aX = bQ
	goto T
j:
	T = ao
	aW = 0
	aX = ap
	goto T
aN:
	dP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ao = dP
	ap = 0
	goto j
aO:
	bV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dN = m.G29
	if bV == dN {
		goto X
	}
	dO = m.G28
	if bV == dO {
		goto X
	}
	aU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	aV = 0
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		ao = aU
		ap = aV
		goto j
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		ao = aU
		ap = aV
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ao = aU
	ap = aV
	goto j
V:
	if Y == 0 {
		goto y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	if Z == 0 {
		F = o
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cI {
		F = o
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cJ
	if cJ != 0 {
		F = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = o
	goto d
x:
	Y = U
	Z = D
	goto V
aK:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto Y
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	if i == 0 {
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto z
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto A
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cg = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[272])))
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[276])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aY, d5)
	a = m.M
	if W == 0 {
		goto aP
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ch + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	p = W
aR:
	d9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[277])))
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if cl == 0 {
		goto aS
	}
	eb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, n, ck)
	a = m.M
	q = eb
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	if q != 0 {
		goto aU
	}
	aa = d
	N = b
	ab = f
	ac = c
	y = 0
	ad = 72
	goto e
aL:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aV
	}
	dT = m.G13
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, b8, dU)
	a = m.M
	if dV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[278])))
	dY = m.Env.PyObject_GetOptionalAttr(m, dX, aq, b+88)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b9 != 0 {
		at = b9
		goto W
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	d0 = m.G1
	d1 = m.G11
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, d0+70190, b+16)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto x
aP:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto aa
	}
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, ci, d7)
	a = m.M
	if d8 != 0 {
		goto aW
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	u = d
	v = c
	w = cj
	x = 72
	goto a
aa:
	aZ = Fn9175(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		p = aZ
		goto aR
	}
	u = d
	v = c
	w = 0
	x = 72
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aS:
	ec = m.Env.PyObject_GetAttr(m, n, ck)
	a = m.M
	q = ec
	goto aT
aU:
	r = m.Env.PyDict_Copy(m, f)
	a = m.M
	if r == 0 {
		az = q
		aA = d
		aB = c
		aC = 0
		aD = 72
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	ee = m.G33
	if a0 == ee {
		goto ab
	}
	if ed&536870912 != 0 {
		goto ab
	}
	ef = m.G33
	eg = m.Env.PyType_IsSubtype(m, a0, ef)
	a = m.M
	if eg == 0 {
		goto aX
	}
ab:
	eh = Fn9259(m, r, d)
	a = m.M
	cm = eh
aY:
	cn = 0
	co = 72
	if cm < cn {
		u = d
		v = c
		w = r
		x = co
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G27
	if ej == ek {
		goto aZ
	}
	s = cn
	E = p
	ar = -2147483647
	as = b + 92
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	ct = m.Env.PyObject_VectorcallDict(m, E, as, ar, r)
	a = m.M
	if s == 0 {
		goto C
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto C
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cC
	if ct != 0 {
		ae = d
		af = b
		aF = ct
		aG = f
		ag = c
		goto G
	}
	u = d
	v = c
	w = cC
	x = co
	goto a
aX:
	ei = Fn9260(m, r, d)
	a = m.M
	cm = ei
	goto aY
aZ:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cp {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cp + 1
a0:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cq + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	a1 = 2
	a2 = b + 88
	cr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cr {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cs
	if cs != 0 {
		s = X
		E = L
		ar = a1
		as = a2
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = X
	E = L
	ar = a1
	as = a2
	goto B
}
func Fn9442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, dj, b, dk, aQ, aR, bh, dl, dm, H, ai, dn, do, dp, aj, bi int32
	var k, aS, h, ak, dq, dr, ds, bj, bk, bl, dt, bm, du, dv, dw, bn int32
	var dx, dy, bo, dz, bp, bq, br, bs, I, bt, bu, dA, dB, aT, aU, bv int32
	var bw, dC, al, am, R, aV, aW, q, bx, by, J, f, bz, d, e, bA int32
	var bB, r, s, o, t, dD, aX, bC, bD, bE, an, bF, bG, bH, dE, aY int32
	var dF, S, bI, bJ, dG, dH, dI, bK, aZ, bL, bM, bN, bO, T, dJ, dK int32
	var bP, dL, bQ, a0, c, bR, bS, bT, bU, bV, dM, dN, dO, dP, bW, bX int32
	var bY, dQ, dR, bZ, b0, ao, b1, dS, b2, a1, b3, b4, U, dT, dU, dV int32
	var dW, a2, b5, b6, b7, dX, dY, dZ, V, b8, a3, b9, ap, i, d0, a4 int32
	var P, ca, d1, d2, cb, cc, g, cd, ce, cf, l, cg, ch, ci, d3, d4 int32
	var cj, ck, cl, aq, cm, d5, cn, a5, a6, ar, K, p, L, d6, d7, co int32
	var d8, a7, cp, a8, cq, a9, cr, as, ba, cs, d9, ea, eb, ct, cu, n int32
	var cv, cw, cx, cy, cz, ec, ed, ee, W, ef, eg, cA, cB, eh, ei, j int32
	var bb, ej, ek, cC, at, cD, el, em, en, eo, cE, au, cF, cG, cH, cI int32
	var N, cJ, cK, ep, eq, cL, cM, cN, er, X, Y, Z, aa, cO, cP, cQ int32
	var cR, es, cS, cT, et, eu, ev, bc, bd, be, u, v, w, x, y, z int32
	var av, aw, ax, ay, az, aA, aB, aC, cU, cV, cW, aD, aE, Q, ab, ac int32
	var ad, ae, aF, af, ag, O, aG, cX, cY, aH, cZ, c0, c1, c2, c3, ew int32
	var aI, aJ, aK, bf, aL, aM, aN, aO, c4, A, B, C, D, E, F, G int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aP, dh, di, ah int32
	var ex int64
	_, _, _, _, _, _ = dp, ds, dw, dW, dZ, ev
	bg = 0
	dj = m.G0
	b = dj - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
	dk = m.G1
	ex = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ex
	if l3 == bg {
		goto G
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto b
	}
	if aQ == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak + 17240
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak + 122704
	dq = m.G10
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ak+122245, b+80)
	a = m.M
b:
	cW = m.G1
	Fn9291(m, cW+17211, 195, cW+1402)
	a = m.M
	ah = 0
g:
	m.G0 = b + 160
	return ah
c:
	if B == 0 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c7 {
		goto p
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c8
	if c8 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	if E == 0 {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto q
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	if F == 0 {
		goto r
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto r
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto s
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto t
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == 0 {
		ah = C
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dh {
		ah = C
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = di
	if di != 0 {
		ah = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	ah = C
	goto g
I:
	if 1073741823 < bf {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	c4 = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c4
	if c4 != 0 {
		A = aI
		B = aJ
		C = aK
		D = aL
		E = aM
		F = aN
		G = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aI
	B = aJ
	C = aK
	D = aL
	E = aM
	F = aN
	G = aO
	goto c
h:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG == 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cX {
		goto u
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cY
	if cY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aH == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	c3 = m.G1
	Fn9291(m, c3+17211, aF, c3+1402)
	a = m.M
	if h != 0 {
		goto ab
	}
	A = ab
	B = ac
	C = 0
	D = ad
	E = ae
	F = af
	G = ag
	goto c
i:
	Q = 0
	ab = Q
	ac = aD
	ad = Q
	ae = Q
	aF = aE
	af = Q
	ag = Q
	O = Q
	goto h
ac:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	dt = m.G5
	if k != dt {
		goto ad
	}
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 19817
	du = m.G4
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, bm+122409, b)
	a = m.M
	aD = bl
	aE = 197
	goto i
ae:
	if H == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto b
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ac
	}
	aD = aS
	aE = 196
	goto i
G:
	if l2 != 1 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bi + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aj
	k = aj
	goto x
H:
	dl = m.G1
	dm = Fn9411(m, l3, l1+l2<<2, b+152, b+136, l2, aQ, dl+17240)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dm < 0 {
		goto ae
	}
	if l2 != 0 {
		k = H
		goto x
	}
	if H != 0 {
		k = H
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + 17240
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai + 122704
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, ai+122245, b+112)
	a = m.M
	goto b
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bh {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bh + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	goto H
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dx = m.G9
	dy = m.G1
	if bn == dx {
		goto ah
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[280])))
	dz = m.G33
	if bn != dz {
		goto ai
	}
ah:
	bp = m.Env.PyDict_Size(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		R = k
		aV = bp
		aW = 1
		goto J
	}
	br = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + br
	R = k
	aV = bp
	aW = br
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	if R != 0 {
		q = R
		bx = aV
		by = aW
		goto K
	}
	aD = 0
	aE = 197
	goto i
K:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	f = J
	bz = J
	d = J
	e = J
	bA = J
	bB = J
aj:
	r = bB
	s = bA
	o = bz
ak:
	t = 0
	dD = Fn9443(m, q, bx, b+148, b+144, b+140, by)
	a = m.M
	switch dD + 1 {
	case 0:
		av = f
		aw = r
		ax = s
		ay = o
		az = 197
		aA = e
		aB = d
		aC = t
		goto al
	case 1:
		goto am
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if r == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	an = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if s == bE {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto z
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	bH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[281])))
	aY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[282])))
	dF = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aY, dF)
	a = m.M
	if S == 0 {
		goto an
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	T = S
ap:
	dJ = m.Env.PyObject_GetOptionalAttr(m, an, T, b+152)
	a = m.M
	if dJ != 0 {
		goto aq
	}
	dK = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < bP {
		goto ar
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = bP + 1
ar:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bQ
	c = bQ
as:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto L
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
L:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	if o == bT {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	dM = m.G22
	if c == dM {
		goto M
	}
	dN = m.G21
	if c == dN {
		goto M
	}
	dO = m.G5
	if c != dO {
		goto at
	}
M:
	dP = m.G22
	bX = base.B2i32(c == dP)
au:
	if bX == 0 {
		r = aX
		s = an
		o = c
		goto ak
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = m.G29
	if bY == dQ {
		goto av
	}
	dR = m.G28
	if bY != dR {
		goto aw
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ != 2 {
		U = bZ
		goto N
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b1 {
		b2 = b0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = dS
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	a1 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b3 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b3 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	g = ao
d:
	if e == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == cf {
		goto C
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d3 = m.G28
	if ci == d3 {
		goto az
	}
	d4 = m.G29
	if ci != d4 {
		goto aA
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		a5 = g
		a6 = cj
		ar = cj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ck + 1
	cl = 0
	a5 = g
	a6 = cl
	ar = cl
O:
	K = f
	p = a5
	L = a6
aB:
	if ar != 0 {
		goto aC
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d7 = m.G28
	co = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if d6 != d7 {
		goto aD
	}
	if co <= L {
		goto j
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(d8+L<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cp < 1073741824 {
		a9 = a7
		cr = cp
		goto P
	}
	as = a7
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	n = as
	cv = L + 1
aE:
	if K == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = m.Env.PyDict_Contains(m, h, n)
	a = m.M
	if cy <= cz {
		goto aF
	}
	Y = n
	Z = 202
	aa = 0
k:
	u = Y
	v = c
	w = Z
	x = g
	y = l
	z = aa
a:
	av = u
	aw = aX
	ax = an
	ay = v
	az = w
	aA = x
	aB = y
	aC = z
al:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		ab = av
		ac = aw
		ad = ax
		ae = ay
		aF = az
		af = aA
		ag = aB
		O = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ab = av
	ac = aw
	ad = ax
	ae = ay
	aF = az
	af = aA
	ag = aB
	O = aC
	goto h
R:
	q = I
	bx = 0
	by = bs
	goto K
ai:
	if bo == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bs = 0
	I = m.Env.PyObject_VectorcallMethod(m, bo, b+152, int32(-2147483647), bs)
	a = m.M
	if I != 0 {
		goto aH
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bt
	aD = bt
	aE = 197
	goto i
l:
	R = al
	aV = am
	aW = 0
	goto J
aG:
	dC = m.Env.PyObject_GetIter(m, k)
	a = m.M
	al = dC
	am = 0
	goto l
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dA = m.G29
	if bu == dA {
		goto R
	}
	dB = m.G28
	if bu == dB {
		goto R
	}
	aT = m.Env.PyObject_GetIter(m, I)
	a = m.M
	aU = 0
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		al = aT
		am = aU
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		al = aT
		am = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	al = aT
	am = aU
	goto l
E:
	u = f
	v = o
	w = 198
	x = e
	y = d
	z = be
	goto a
F:
	u = f
	v = c
	w = bc
	x = e
	y = d
	z = bd
	goto a
S:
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
	cR = 0
	es = Fn9445(m)
	a = m.M
	if es != 0 {
		bc = ap
		bd = cR
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cO
	cS = m.G1
	if P != 0 {
		goto aI
	}
	cT = 27185
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS + cT
	et = m.G17
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, cS+52540, b+64)
	a = m.M
	u = f
	v = c
	w = ap
	x = e
	y = d
	z = cR
	goto a
aK:
	Y = n
	Z = X
	aa = 0
	goto k
am:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		goto U
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bM
	if bM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bN <= 1073741823 {
		goto aL
	}
	A = f
	B = r
	C = h
	D = s
	E = o
	F = e
	G = d
	goto c
an:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto V
	}
	dG = m.G13
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, bJ, dH)
	a = m.M
	if dI != 0 {
		goto aM
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	be = bK
	goto E
V:
	aZ = Fn9294(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aZ
	if aZ != 0 {
		T = aZ
		goto ap
	}
	be = t
	goto E
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aL:
	bO = bN + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	aI = f
	aJ = r
	aK = h
	bf = bO
	aL = s
	aM = o
	aN = e
	aO = d
	goto I
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	if a0 == 0 {
		be = t
		goto E
	}
	c = a0
	goto as
at:
	bW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bW {
		bX = bW
		goto au
	}
	u = f
	v = c
	w = 199
	x = e
	y = d
	z = 0
	goto a
aw:
	ap = 200
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i == 0 {
		bc = ap
		bd = t
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(d0)+112))
	P = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	if P != 0 {
		goto aN
	}
	cO = 0
	goto S
aO:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
aP:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a3
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b9 {
		g = V
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b9 + 1
	g = V
	goto d
N:
	if U < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dT = m.G1
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, dT+122329, b+32)
	a = m.M
	u = f
	v = c
	w = 200
	x = e
	y = d
	z = t
	goto a
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b4 == 2 {
		goto aO
	}
	U = b4
	goto N
aQ:
	a2 = 0
	b5 = 200
	if U < a2 {
		bc = b5
		bd = a2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	b6 = m.G1
	if U == 1 {
		goto aR
	}
	b7 = 27185
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6 + b7
	dX = m.G17
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, b6+52540, b+48)
	a = m.M
	u = f
	v = c
	w = b5
	x = e
	y = d
	z = a2
	goto a
aR:
	b7 = 122704
	goto aS
aN:
	ca = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ca
	if ca == 0 {
		cO = 1
		goto S
	}
	d1 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	d2 = Fn9444(m, d1)
	a = m.M
	if !(0 <= d2) {
		u = f
		v = c
		w = ap
		x = e
		y = d
		z = i
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		g = P
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		g = P
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = P
	goto d
aA:
	aq = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	cm = 201
	if aq == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(d5)+112))
	if cn == 0 {
		Y = f
		Z = cm
		aa = t
		goto k
	}
	a5 = aq
	a6 = -1
	ar = cn
	goto O
j:
	ct = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ct {
		goto W
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cu
	if cu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	f = K
	bz = c
	d = l
	e = g
	bA = an
	bB = aX
	goto aj
aC:
	ba = m.T0[ar].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ba
	if ba != 0 {
		n = ba
		cv = L
		goto aE
	}
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto j
	}
	d9 = m.G18
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn9315(m, cs, ea)
	a = m.M
	if eb != 0 {
		goto aT
	}
	Y = K
	Z = 201
	aa = t
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cr + 1
	as = a9
	goto Q
aD:
	if co <= L {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(p+L<<2+16)))
	cq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cq {
		as = a8
		goto Q
	}
	a9 = a8
	cr = cq
	goto P
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aF:
	if cz != 1 {
		goto aU
	}
	ec = m.Env.PyDict_GetItemRef(m, h, n, b+152)
	a = m.M
	if ec != 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+87)))
	if ee&4 == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	W = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	if W == 0 {
		goto e
	}
	ef = m.G39
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetObject(m, eg, W)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	bb = 203
	if j == 0 {
		X = bb
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ek = m.G28
	if ej != ek {
		goto aW
	}
	cC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cC <= at {
		goto X
	}
	if at <= cC>>1 {
		goto X
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cD + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = at + 1
	el = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(el+at<<2))) = l
m:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI == 0 {
		cN = j
		goto Y
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K = n
	p = er
	L = cv
	goto aB
f:
	goto aK
Y:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto n
aU:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	cJ = 205
	if N == 0 {
		X = cJ
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cK + 1
aY:
	ep = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.Env.PyDict_SetItem(m, h, n, N)
	a = m.M
	if eq < 0 {
		X = cJ
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto n
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto n
	}
	cN = N
	goto Y
aV:
	eh = m.G39
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	m.Env.PyErr_SetObject(m, ei, n)
	a = m.M
	goto e
aW:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	cE = 0
	au = m.Env.PyObject_VectorcallMethod(m, eo, b+152, int32(-2147483646), cE)
	a = m.M
	if au == cE {
		X = bb
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cF {
		goto m
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cG
	if cG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto m
X:
	em = m.Env.PyList_Append(m, j, l)
	a = m.M
	if 0 <= em {
		goto m
	}
	X = bb
	goto f
aI:
	cT = 122704
	goto aJ
ab:
	ew = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = ab
	aJ = ac
	aK = 0
	bf = ew
	aL = ad
	aM = ae
	aN = af
	aO = ag
	goto I
}
func Fn9806(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, k, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var P, q, aQ, aR, aS, aT, aU, aV, aW, Q, p, aX, aY, aZ, J, K int32
	var a0, a1, a2, a3, R, r, a4, a5, a6, a7, a8, a9, ba, S, n, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, T, E, bl, bm, bn, bo, bp int32
	var U, v, bq, br, bs, bt, bu, bv, V, s, bw, bx, by, bz, bA, bB int32
	var bC, W, F, bD, bE, bF, bG, bH, X, w, bI, bJ, bK, bL, bM, bN int32
	var Y, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var Z, e, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, aa, h, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var ab, g, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var ac, d, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, ad, cU int32
	var cV, cW, cX, ae, x, cY, cZ, c0, c1, c2, c3, af, t, c4, c5, c6 int32
	var c7, c8, c9, da, ag, y, db, dc, dd, de, df, dg, ah, u, dh, di int32
	var dj, dk, dl, dm, dn, ai, z, do, dp, dq, dr, ds, dt, aj, G, du int32
	var dv, dw, dx, dy, ak, A, dz, dA, dB, dC, dD, dE, al, i, dF, dG int32
	var dH, dI, dJ, am, dK, an, ao, dL, dM, dN, dO, ap, B, dP, dQ, dR int32
	var dS, dT, dU, aq, j, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, ar int32
	var C, d5, d6, d7, d8, d9, ea, as, D, eb, ec, ed, ee, ef, eg, at int32
	var l, eh, ei, ej, ek, el, au, av, em, en, eo, ep, aw, o, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, ax, H, eA, eB, eC, eD, eE, ay int32
	var az, aA, L, aB, N, aC, aD, I int32
	var eF, eG int64
	aE = m.G0
	b = aE - 192
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		I = O
		goto b
	}
	k = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[292])))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	P = Fn9831(m, b+124, b+128, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295]))) = P
	if P == 0 {
		goto a
	}
	q = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[299])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[300])))
	Q = Fn9831(m, b+120, b+128, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[301]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	J = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[291])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308])))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	R = Fn9831(m, b+116, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310]))) = R
	if R == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[291])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[312])))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[313])))
	S = Fn9831(m, b+112, b+128, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[314]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[319])))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[320])))
	T = Fn9831(m, b+108, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[321]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[291])))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[323])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[324])))
	U = Fn9831(m, b+104, b+128, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[325]))) = U
	if U == 0 {
		goto a
	}
	v = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[291])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[328])))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329])))
	V = Fn9831(m, b+100, b+128, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[330]))) = V
	if V == 0 {
		goto a
	}
	s = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[291])))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[332])))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333])))
	W = Fn9831(m, b+96, b+128, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[334]))) = W
	if W == 0 {
		goto a
	}
	F = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[291])))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[336])))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[337])))
	X = Fn9831(m, b+92, b+128, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[338]))) = X
	if X == 0 {
		goto a
	}
	w = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[341])))
	Y = Fn9831(m, b+88, b+128, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[342]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[354])))
	Z = Fn9831(m, b+84, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	aa = Fn9831(m, b+80, b+128, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359]))) = aa
	if aa == 0 {
		goto a
	}
	h = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	ab = Fn9831(m, b+76, b+128, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362]))) = ab
	if ab == 0 {
		goto a
	}
	g = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[291])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[364])))
	ac = Fn9831(m, b+72, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[365]))) = ac
	if ac == 0 {
		goto a
	}
	d = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ad
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368])))
	ae = Fn9831(m, b+68, b+128, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[369]))) = ae
	if ae == 0 {
		goto a
	}
	x = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[332])))
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[371])))
	af = Fn9831(m, b+64, b+128, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[372]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[291])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[374])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[375])))
	ag = Fn9831(m, b+60, b+128, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[376]))) = ag
	if ag == 0 {
		goto a
	}
	y = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[291])))
	df = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	dg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	ah = Fn9831(m, b+56, b+128, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381]))) = ah
	if ah == 0 {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[385])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[386])))
	ai = Fn9831(m, b+52, b+128, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[387]))) = ai
	if ai == 0 {
		goto a
	}
	z = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[291])))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[390])))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[391])))
	aj = Fn9831(m, b+48, b+128, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[392]))) = aj
	if aj == 0 {
		goto a
	}
	G = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[291])))
	dx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[394])))
	dy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[395])))
	ak = Fn9831(m, b+44, b+128, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[396]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[291])))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[399])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[400])))
	al = Fn9831(m, b+40, b+128, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[401]))) = al
	if al == 0 {
		goto a
	}
	i = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	dL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[404])))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[405])))
	ap = Fn9831(m, b+36, b+128, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[406]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[291])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[408])))
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[409])))
	aq = Fn9831(m, b+32, b+128, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[410]))) = aq
	if aq == 0 {
		goto a
	}
	j = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	eF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[411])))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = eF
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0
	eG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = base.I64_rotl(eG, int64(32))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[416])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[417])))
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d4
	ar = Fn9831(m, b+28, b+128, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[419]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[291])))
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[422])))
	ea = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[423])))
	as = Fn9831(m, b+24, b+128, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[424]))) = as
	if as == 0 {
		goto a
	}
	D = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[291])))
	ef = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[422])))
	eg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[426])))
	at = Fn9831(m, b+20, b+128, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[427]))) = at
	if at == 0 {
		goto a
	}
	l = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291])))
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[432])))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[433])))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	aw = Fn9831(m, b+16, b+128, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[435]))) = aw
	if aw == 0 {
		goto a
	}
	o = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	es = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = es
	et = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	ey = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[439])))
	ez = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[440])))
	ax = Fn9831(m, b+12, b+128, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[441]))) = ax
	if ax == 0 {
		goto a
	}
	H = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[291])))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[443])))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[444])))
	ay = Fn9831(m, b+8, b+128, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[445]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		I = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	I = L
b:
	m.G0 = b + 192
	return I
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	I = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		I = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		I = N
		goto b
	}
	aD = N
	goto c
}
func Fn10422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, av, cC, N, aw, X, ax, Y, ay, Z, cD, cE, aa, az, ab int32
	var aA, O, cF, cG, cH, ac, cI, cJ, aB, ad, ae, aC, cK, aD, aE, af int32
	var s, t, cL, cM, cN, cO, aF, aG, c, cP, ag, cQ, A, aH, aI, cR int32
	var cS, cT, aJ, f, cU, aK, cV, aL, cW, cX, h, aM, cY, ah, cZ, B int32
	var aN, aO, c0, c1, c2, aP, u, c3, c4, ai, aj, aQ, aR, aS, aT, C int32
	var aU, v, aV, i, aW, aX, aY, aZ, a0, a1, a2, a3, c5, c6, c7, c8 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c9, ak, be, da, db, bf int32
	var bg, dc, dd, j, bh, bi, de, df, dg, dh, bj, bk, bl, bm, di, bn int32
	var dj, al, dk, D, bo, bp, dl, dm, dn, bq, e, br, do, am, dp, E int32
	var bs, bt, dq, dr, ds, bu, k, dt, bv, du, bw, dv, dw, w, dx, dy int32
	var an, ao, bx, by, bz, bA, x, F, bB, bC, G, bD, bE, bF, bG, bH int32
	var bI, dz, dA, ap, aq, bJ, bK, bL, bM, y, bN, bO, H, l, bP, bQ int32
	var bR, bS, bT, bU, ar, dB, dC, dD, dE, bV, bW, bX, bY, dF, bZ, dG int32
	var b0, dH, dI, g, dJ, dK, dL, dM, b1, b2, b3, b4, dN, b5, dO, b6 int32
	var dP, dQ, r, b7, z, b8, b9, n, ca, cb, dR, dS, dT, dU, cc, cd int32
	var ce, cf, dV, dW, as, cg, dX, dY, P, I, Q, ch, ci, cj, ck, cl int32
	var cm, J, cn, R, dZ, co, d0, d1, o, p, cp, cq, at, au, d, cr int32
	var q, S, cs, ct, T, cu, cv, K, U, d2, d3, d4, V, cw, cx, W int32
	var cy, cz, cA, L int32
	var d5 int64
	_, _ = cH, d4
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	av = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	d5 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[447])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto e
	}
	if N == 0 {
		goto q
	}
	aw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto r
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 5161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 27185
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, O+122245, b)
	a = m.M
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto j
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	cA = m.G1
	Fn10279(m, cA+5118, 231, cA+1946)
	a = m.M
	L = 0
g:
	m.G0 = b + 80
	return L
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cx
	if cx != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 5161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27185
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, U+122245, b+32)
	a = m.M
	goto e
af:
	K = s + 2
	goto c
ag:
	K = s + 3
	goto c
h:
	aG = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[448])))
	ag = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[449])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ag, cQ)
	a = m.M
	if A == 0 {
		goto ah
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		f = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	f = A
s:
	cU = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[450])))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if aL == 0 {
		goto ai
	}
	cW = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	h = cW
aj:
	if h == 0 {
		goto k
	}
	aM = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[448])))
	ah = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[451])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cY, ah, cZ)
	a = m.M
	if B == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		u = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	u = B
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G27
	if c3 == c4 {
		goto al
	}
	C = f
	aU = b + 68
	v = 0
	aV = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	i = Fn10267(m, C, aU, aV)
	a = m.M
	if v == 0 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aX
	if aX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if i != 0 {
		goto an
	}
	d = 235
a:
	cr = m.G1
	Fn10279(m, cr+5118, d, cr+1946)
	a = m.M
	q = 0
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto m
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		L = q
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cu {
		L = q
		goto g
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cv
	if cv != 0 {
		L = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	L = q
	goto g
x:
	aB = (2 - l2) & 3
	if aB == 0 {
		af = l2
		goto ao
	}
	ad = l2
	ae = b + 56 + l2<<2
	aC = aB
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cK == 0 {
		K = ad
		goto c
	}
	aD = ad + 1
	aE = aC + -1
	if aE != 0 {
		ad = aD
		ae = ae + 4
		aC = aE
		goto ap
	}
	af = aD
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	s = af
	t = b + 56 + af<<2
aq:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if cL == 0 {
		K = s
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cM != 0 {
		goto ar
	}
	K = s + 1
	goto c
ac:
	ac = 0
	cI = m.G1
	cJ = Fn10384(m, l3, aw, b+64, ac, b+56, l2, N, cI+5161, ac)
	a = m.M
	if cJ < ac {
		goto e
	}
	goto x
q:
	if l2 != 2 {
		goto ae
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto h
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = 0
	cD = m.G1
	cE = Fn10384(m, l3, aw, b+64, Z, b+56, l2, N, cD+5161, Z)
	a = m.M
	if cE < Z {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ad:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto r
ar:
	cN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cN == 0 {
		goto af
	}
	cO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cO == 0 {
		goto ag
	}
	aF = s + 4
	if aF != 2 {
		s = aF
		t = t + 16
		goto aq
	}
	goto h
ah:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cR = m.G13
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aI, cS)
	a = m.M
	if cT != 0 {
		goto aw
	}
	d = 235
	goto a
y:
	aJ = Fn10282(m, ag)
	a = m.M
	if aJ != 0 {
		f = aJ
		goto s
	}
	d = 235
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	cX = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	h = cX
	goto aj
n:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	d = at
	goto a
b:
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		d = o
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		d = o
		goto a
	}
	at = o
	au = p
	goto n
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bb == 0 {
		goto ax
	}
	c9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[452])))
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < be {
		q = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = be + 1
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[452])))
	q = db
	goto d
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	a7 = 235
	if h == 0 {
		d = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		d = a7
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	ba = 235
	if a9 != 0 {
		d = ba
		goto a
	}
	at = ba
	au = h
	goto n
ak:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ay
	}
	c0 = m.G13
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, aO, c1)
	a = m.M
	if c2 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aP = Fn10282(m, ah)
	a = m.M
	if aP == 0 {
		goto k
	}
	u = aP
	goto t
al:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aQ + 1
az:
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	C = ai
	aU = b + 64
	v = aj
	aV = 3
	goto am
an:
	c5 = m.G22
	if i == c5 {
		goto D
	}
	c6 = m.G21
	if i == c6 {
		goto D
	}
	c7 = m.G5
	if i != c7 {
		goto aB
	}
D:
	c8 = m.G22
	bb = base.B2i32(i == c8)
	goto z
aB:
	a4 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= a4 {
		bb = a4
		goto z
	}
	o = 235
	p = i
	goto b
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dd, b+64, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if j == 0 {
		d = 238
		goto a
	}
	de = m.G22
	if j == de {
		goto F
	}
	df = m.G21
	if j == df {
		goto F
	}
	dg = m.G5
	if j != dg {
		goto aD
	}
F:
	dh = m.G22
	bk = base.B2i32(j == dh)
aE:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	di = m.G21
	if bk != 0 {
		J = di
		goto H
	}
	bn = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[448])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[454])))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, al, dk)
	a = m.M
	if D == 0 {
		goto aF
	}
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		e = D
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bo + 1
	e = D
I:
	br = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[448])))
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[455])))
	dp = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, do, am, dp)
	a = m.M
	if E == 0 {
		goto aG
	}
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		k = E
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
	k = E
J:
	dt = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[456])))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bw == 0 {
		goto aH
	}
	dv = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	w = dv
aI:
	if w == 0 {
		I = k
		Q = e
		goto K
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dy = m.G27
	if dx == dy {
		goto aJ
	}
	x = 0
	F = k
	bB = b + 68
	bC = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	G = Fn10267(m, F, bB, bC)
	a = m.M
	if x == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	if G == 0 {
		P = e
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dA = m.G27
	if dz == dA {
		goto aL
	}
	y = 0
	bN = -2147483647
	bO = b + 68
	H = e
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	l = Fn10267(m, H, bO, bN)
	a = m.M
	if y == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto O
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	ar = 240
	if l == 0 {
		d = ar
		goto a
	}
	dB = m.G22
	if l == dB {
		goto P
	}
	dC = m.G21
	if l == dC {
		goto P
	}
	dD = m.G5
	if l != dD {
		goto aN
	}
P:
	dE = m.G22
	bW = base.B2i32(l == dE)
aO:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if bW == 0 {
		goto R
	}
	dF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[457])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if b0 == 0 {
		goto aP
	}
	dH = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	g = dH
aQ:
	if g == 0 {
		d = ar
		goto a
	}
	dJ = m.G22
	if g == dJ {
		goto S
	}
	dK = m.G21
	if g == dK {
		goto S
	}
	dL = m.G5
	if g != dL {
		goto aR
	}
S:
	dM = m.G22
	b2 = base.B2i32(g == dM)
aS:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	if b2 == 0 {
		goto R
	}
	dN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[457])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if b6 == 0 {
		goto aT
	}
	dP = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, c, b5)
	a = m.M
	r = dP
aU:
	if r == 0 {
		d = ar
		goto a
	}
	b7 = 240
	z = Fn10423(m, r)
	a = m.M
	if z == 0 {
		o = b7
		p = r
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	n = Fn10424(m, z)
	a = m.M
	if n == 0 {
		P = z
		goto i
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
	dR = m.G22
	if n == dR {
		goto W
	}
	dS = m.G21
	if n == dS {
		goto W
	}
	dT = m.G5
	if n != dT {
		goto aV
	}
W:
	dU = m.G22
	cd = base.B2i32(n == dU)
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	dV = m.G22
	if cd != 0 {
		J = dV
		goto H
	}
R:
	dW = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[452])))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		q = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[452])))
	q = dY
	goto d
aD:
	bj = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= bj {
		bk = bj
		goto aE
	}
	o = 238
	p = j
	goto b
H:
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cn + 1
aX:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if R != 0 {
		goto aY
	}
	o = 245
	p = J
	goto b
aF:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto Y
	}
	dl = m.G13
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bp, dm)
	a = m.M
	if dn != 0 {
		goto aZ
	}
	d = 240
	goto a
Y:
	bq = Fn10282(m, al)
	a = m.M
	if bq != 0 {
		e = bq
		goto I
	}
	d = 240
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
K:
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ch {
		goto Z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cj = 240
	if I == 0 {
		d = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ck {
		d = cj
		goto a
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cl
	cm = 240
	if cl == 0 {
		at = cm
		au = I
		goto n
	}
	d = cm
	goto a
i:
	I = 0
	Q = P
	goto K
aG:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto a0
	}
	dq = m.G13
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bt, dr)
	a = m.M
	if ds == 0 {
		P = e
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bu = Fn10282(m, am)
	a = m.M
	if bu == 0 {
		P = e
		goto i
	}
	k = bu
	goto J
aH:
	dw = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	w = dw
	goto aI
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
a1:
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < by {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = by + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto aa
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	x = ao
	F = an
	bB = b + 64
	bC = 2
	goto aK
aL:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ + 1
a3:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
a4:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto ab
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	y = aq
	bN = 2
	bO = b + 64
	H = ap
	goto aM
aN:
	bV = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= bV {
		bW = bV
		goto aO
	}
	o = 240
	p = l
	goto b
aP:
	dI = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	g = dI
	goto aQ
aR:
	b1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= b1 {
		b2 = b1
		goto aS
	}
	o = 240
	p = g
	goto b
aT:
	dQ = m.Env.PyObject_GetAttr(m, c, b5)
	a = m.M
	r = dQ
	goto aU
aV:
	cc = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cc < 0 {
		o = b7
		p = n
		goto b
	}
	cd = cc
	goto aW
aY:
	dZ = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < co {
		goto a5
	}
	d0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(d0))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = J
	d1 = m.G22
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = d1
	q = R
	goto d
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dG, b, dH, aI, aJ, bi, aK, dI, dJ, w, ah, dK, dL, dM, ai int32
	var bj, I, bk, aj, bl, dN, bm, bn, J, dO, ak, dP, dQ, dR, bo, bp int32
	var dS, bq, br, bs, bt, bu, bv, i, bw, d, aL, aM, bx, by, dT, dU int32
	var dV, dW, K, dX, bz, aN, dY, bA, dZ, d0, n, al, am, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, bB, bC, eg, bD int32
	var aO, eh, bE, ei, ej, p, bF, an, bG, ek, bH, bI, x, el, em, bJ int32
	var bK, bL, bM, s, bN, bO, en, L, eo, ep, eq, er, es, j, bP, bQ int32
	var bR, bS, o, N, bT, bU, bV, bW, bX, et, eu, bY, bZ, b0, ao, ap int32
	var ev, b1, aP, aq, l, b2, q, g, h, ew, ex, b3, ey, aQ, b4, aR int32
	var b5, b6, aS, aT, b7, b8, ez, eA, eB, b9, ca, cb, cc, cd, ce, cf int32
	var c, ar, cg, eC, eD, ch, ci, as, cj, eE, ck, aU, cl, cm, O, eF int32
	var eG, eH, eI, aV, cn, co, eJ, eK, eL, at, cp, aW, cq, aX, cr, cs int32
	var P, Q, ct, cu, k, cv, cw, eM, aY, t, R, cx, eN, eO, cy, cz int32
	var cA, cB, cC, e, f, cD, cE, cF, cG, cH, eP, eQ, u, cI, cJ, cK int32
	var cL, cM, cN, cO, r, cP, aZ, cQ, cR, eR, a0, eS, eT, cS, cT, a1 int32
	var cU, cV, cW, a2, eU, cX, cY, eV, eW, eX, y, z, cZ, a3, a4, a5 int32
	var a6, au, H, av, aw, ax, ay, c0, c1, c2, S, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, az, aA, aB, aC, aD, df, dg, dh, di int32
	var dj, dk, a7, a8, a9, ba, aE, bb, bc, bd, be, bf, dl, dm, T, U int32
	var V, W, X, Y, Z, aa, dn, do, ab, A, aF, B, C, D, ac, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, bg, ad, ae, af, dy, dz, E, F int32
	var dA, dB, v, G, dC, dD, aG, dE, dF, ag int32
	var eY, aH int64
	_, _, _, _, _, _, _, _ = dM, dO, dR, ef, el, eI, eL, eX
	bh = 0
	dG = m.G0
	b = dG - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	dH = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eY
	if l3 == bh {
		goto y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto b
	}
	if aI == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak + 122704
	dP = m.G10
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_Format(m, dQ, ak+122245, b+64)
	a = m.M
b:
	bv = m.G1
	Fn10771(m, bv+94781, 180, bv+2309)
	a = m.M
	ag = 0
d:
	m.G0 = b + 144
	return ag
c:
	dC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aG == 0 {
		ag = v
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dE {
		ag = v
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dF
	if dF != 0 {
		ag = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ag = v
	goto d
ac:
	by = 0
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[459])))
	dV = m.G22
	dW = m.Env.PyDict_SetItem(m, d, dU, dV)
	a = m.M
	if by <= dW {
		goto ad
	}
	K = 0
	T = K
	U = by
	V = 182
	W = K
	X = K
	Y = K
	Z = d
	aa = K
B:
	dn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dn {
		ab = T
		A = U
		aF = V
		B = W
		C = X
		D = Y
		ac = aa
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = do
	if do != 0 {
		ab = T
		A = U
		aF = V
		B = W
		C = X
		D = Y
		ac = aa
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ab = T
	A = U
	aF = V
	B = W
	C = X
	D = Y
	ac = aa
g:
	if A == 0 {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dp {
		goto h
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dq
	if dq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dr {
		goto i
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ds
	if ds != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if D == 0 {
		goto k
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	dx = m.G1
	Fn10771(m, dx+94781, aF, dx+2309)
	a = m.M
	bg = 0
	if ab == bg {
		E = bg
		F = ac
		goto l
	}
	ad = ab
	ae = bg
	af = ac
C:
	dy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dy {
		E = ae
		F = af
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dz
	if dz != 0 {
		E = ae
		F = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	E = ae
	F = af
l:
	if F == 0 {
		v = E
		G = i
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dA {
		v = E
		G = i
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dB
	if dB != 0 {
		v = E
		G = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	G = i
	goto c
m:
	bx = m.G1
	Fn10771(m, bx+94781, aL, bx+2309)
	a = m.M
	v = 0
	G = aM
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
ae:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto ac
	}
	aL = 182
	aM = i
	goto m
E:
	dS = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	bq = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, aj, 0)
	a = m.M
	if bq != 0 {
		i = bq
		goto D
	}
	br = 180
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		aL = br
		aM = bs
		goto m
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	aL = br
	aM = bu
	goto m
af:
	if w == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
n:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[460])))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[461])))
	if bl < 1 {
		goto E
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dN != 12 {
		goto E
	}
	bm = m.G1
	bn = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[461]))) = bn
	J = *(*int32)(unsafe.Add(a, uint32(bm+1003972+bn<<2)+2464))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	dO = m.Env.PyObject_Init(m, J, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	i = J
	goto D
y:
	if l2 != 1 {
		goto ab
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	I = ai
	goto n
z:
	aK = 0
	dI = m.G1
	dJ = Fn10889(m, l3, l1+l2<<2, b+128, aK, b+140, l2, aI, dI+94949, aK)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dJ < aK {
		goto af
	}
	if l2 != 0 {
		I = w
		goto n
	}
	if w != 0 {
		I = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah + 94949
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah + 122704
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, ah+122245, b+96)
	a = m.M
	goto b
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bi {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bi + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	goto z
ad:
	dX = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[462])))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bA == 0 {
		goto ai
	}
	dZ = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, aN, bz)
	a = m.M
	n = dZ
aj:
	al = 183
	am = 0
	if n != 0 {
		goto ak
	}
	db = am
	dc = al
	dd = d
	de = 0
al:
	az = db
	aA = dc
	aB = dd
	aC = 0
	aD = de
o:
	df = az
	dg = aA
	dh = aB
	di = 0
	dj = aC
	dk = aD
am:
	a7 = 0
	a8 = df
	a9 = a7
	ba = dg
	aE = dh
	bb = a7
	bc = a7
	bd = di
	be = dj
	bf = dk
an:
	dl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
F:
	if be == 0 {
		ab = a8
		A = a9
		aF = ba
		B = bb
		C = bc
		D = bd
		ac = bf
		goto g
	}
	T = a8
	U = a9
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
	aa = bf
	goto B
ai:
	d0 = m.Env.PyObject_GetAttr(m, aN, bz)
	a = m.M
	n = d0
	goto aj
ak:
	d1 = m.G5
	if n == d1 {
		d2 = m.G1
		d3 = m.G10
		d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
		m.Env.PyErr_SetString(m, d4, d2+61584)
		a = m.M
		d5 = m.G5
		az = am
		aA = al
		aB = d
		aC = d5
		aD = 0
		goto o
	}
	d6 = m.Env.PyDict_Update(m, d, n)
	a = m.M
	if -1 < d6 {
		goto ao
	}
	d7 = m.G4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_ExceptionMatches(m, d8)
	a = m.M
	if d9 != 0 {
		goto ap
	}
	az = am
	aA = al
	aB = d
	aC = n
	aD = 0
	goto o
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	eg = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[463])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if bE == 0 {
		goto aq
	}
	ei = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, aO, bD)
	a = m.M
	p = ei
ar:
	if p != 0 {
		goto as
	}
	c8 = 186
	c9 = 0
at:
	da = m.G1
	Fn10771(m, da+94781, c8, da+2309)
	a = m.M
	ad = d
	ae = 0
	af = c9
	goto C
ap:
	ea = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	ec = m.G1
	ed = m.G10
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, ec+54983, b)
	a = m.M
	az = am
	aA = al
	aB = d
	aC = n
	aD = 0
	goto o
aq:
	ej = m.Env.PyObject_GetAttr(m, aO, bD)
	a = m.M
	p = ej
	goto ar
as:
	bF = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[464])))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[465])))
	if bG < 1 {
		goto H
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ek != 32 {
		goto H
	}
	bH = m.G1
	bI = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[465]))) = bI
	x = *(*int32)(unsafe.Add(a, uint32(bH+1003972+bI<<2)+2500))
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(x))) = aH
	el = m.Env.PyObject_Init(m, x, an)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	s = x
au:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
av:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
aw:
	en = m.G2
	L = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[466])))
	ep = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[467])))
	eq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[468])))
	er = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[469])))
	es = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[470])))
	j = Fn10907(m, eo, en+5930, ep, s, eq, er, es)
	a = m.M
	if j == 0 {
		N = s
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto I
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto ax
	}
	c8 = 187
	c9 = j
	goto at
q:
	db = d
	dc = bT
	dd = p
	de = 0
	goto al
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	et = m.G28
	if bX == et {
		goto ay
	}
	eu = m.G29
	if bX != eu {
		goto az
	}
ay:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		aP = bY
		aq = bY
		l = j
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ + 1
	b0 = 0
	aP = b0
	aq = b0
	l = j
K:
	b2 = 0
	q = aP
	g = b2
	h = b2
r:
	if aq != 0 {
		goto aA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ex = m.G28
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ew != ex {
		goto aB
	}
	if b3 <= q {
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ey+q<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b4 < 1073741824 {
		b6 = b4
		aS = aQ
		goto L
	}
	aT = aQ
M:
	c = aT
	ar = q + 1
aC:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eC = m.G29
	if cg == eC {
		goto aD
	}
	eD = m.G28
	if cg != eD {
		goto aE
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != 2 {
		O = ch
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		ck = ci
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cj + 1
	eE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = eE
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(aU)))
	if cl <= 1073741823 {
		aX = aU
		cr = as
		cs = cl
		goto O
	}
	P = aU
	Q = as
P:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		e = P
		f = Q
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu == 0 {
		cA = P
		cB = Q
		cC = c
		goto Q
	}
	e = P
	f = Q
f:
	if h == 0 {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto s
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cF {
		goto t
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cH = m.Env.PyDict_GetItemWithError(m, d, f)
	a = m.M
	if cH != 0 {
		u = cH
		goto R
	}
	eP = m.G5
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		u = eP
		goto R
	}
	cP = 0
aG:
	aZ = 0
	au = e
	H = f
	av = aZ
	aw = aZ
	ax = aZ
	ay = cP
u:
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	c2 = av
	S = au
	c3 = aw
	c4 = ax
	c5 = ay
aH:
	if S == 0 {
		goto v
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c6 {
		goto v
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c7
	if c7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	a8 = d
	a9 = c2
	ba = 187
	aE = l
	bb = c3
	bc = c4
	bd = c5
	be = o
	bf = j
	goto an
p:
	bT = 186
	bU = m.G1
	Fn10771(m, bU+34948, bT, bU+2309)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto q
H:
	em = *(*int32)(unsafe.Add(a, uint32(an)+152))
	bJ = m.T0[em].(func(*base.Module, int32, int32) int32)(m, an, 0)
	a = m.M
	if bJ != 0 {
		s = bJ
		goto au
	}
	bK = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < bL {
		N = bK
		goto p
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = bL + 1
	N = bM
	goto p
az:
	ao = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ao == 0 {
		ap = 0
		T = d
		U = ap
		V = 187
		W = ap
		X = ap
		Y = ap
		Z = o
		aa = j
		goto B
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ev)+112))
	if b1 != 0 {
		aP = -1
		aq = b1
		l = ao
		goto K
	}
	df = d
	dg = 187
	dh = ao
	di = 0
	dj = o
	dk = j
	goto am
T:
	if h == 0 {
		c2 = a3
		S = g
		c3 = a4
		c4 = a5
		c5 = a6
		goto aH
	}
	au = g
	H = h
	av = a3
	aw = a4
	ax = a5
	ay = a6
	goto u
a:
	cZ = 0
	a3 = y
	a4 = z
	a5 = cZ
	a6 = cZ
	goto T
aI:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto U
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	a2 = 0
	eU = Fn10910(m)
	a = m.M
	if eU == a2 {
		goto aJ
	}
	y = a2
	z = t
	goto a
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	if h == 0 {
		goto w
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ad = d
	ae = o
	af = j
	goto C
aA:
	b7 = m.T0[aq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if b7 != 0 {
		c = b7
		ar = q
		goto aC
	}
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto e
	}
	ez = m.G18
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = Fn10795(m, b8, eA)
	a = m.M
	if eB != 0 {
		goto aK
	}
	b9 = 0
	y = b9
	z = b9
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(aS))) = b6 + 1
	aT = aS
	goto M
aB:
	if b3 <= q {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l+16+q<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b5 {
		aT = aR
		goto M
	}
	b6 = b5
	aS = aR
	goto L
aK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
W:
	goto aI
Q:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	e = cA
	f = cB
	goto f
aE:
	k = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if k != 0 {
		goto aL
	}
	y = c
	z = 0
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cs + 1
	P = aX
	Q = cr
	goto P
aM:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cp {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cp + 1
aN:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741824 <= cq {
		P = aW
		Q = at
		goto P
	}
	aX = aW
	cr = at
	cs = cq
	goto O
N:
	if O < 3 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	eF = m.G1
	eG = m.G17
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, eF+122329, b+16)
	a = m.M
	y = c
	z = 0
	goto a
aD:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cm == 2 {
		goto aM
	}
	O = cm
	goto N
aO:
	aV = 0
	if O < aV {
		y = c
		z = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	cn = m.G1
	if O == 1 {
		goto aP
	}
	co = 27185
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn + co
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, cn+52540, b+32)
	a = m.M
	y = c
	z = aV
	goto a
aP:
	co = 122704
	goto aQ
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	eM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(eM)+112))
	t = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if t == 0 {
		cU = 0
		goto W
	}
	R = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if R == 0 {
		cU = 1
		goto W
	}
	cx = 0
	eN = m.T0[aY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	eO = Fn10908(m, eN)
	a = m.M
	if !(cx <= eO) {
		a3 = cx
		a4 = t
		a5 = R
		a6 = k
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cy {
		e = R
		f = t
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cz
	if cz != 0 {
		e = R
		f = t
		goto f
	}
	cA = R
	cB = t
	cC = k
	goto Q
aR:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = e
	eR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if eR <= a0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a0 + 1
	eS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eS+a0<<2))) = r
	q = ar
	g = e
	h = f
	goto r
R:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cI + 1
aV:
	cJ = 0
	cK = Fn10909(m, e, u)
	a = m.M
	if !(cJ <= cK) {
		cL = 0
		au = e
		H = f
		av = u
		aw = cL
		ax = cL
		ay = cJ
		goto u
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Y:
	if cK == 0 {
		q = ar
		g = e
		h = f
		goto r
	}
	cO = 0
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r != 0 {
		goto aR
	}
	cP = cO
	goto aG
aU:
	eT = m.Env.PyList_Append(m, o, r)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	a1 = 0
	if eT == a1 {
		q = ar
		g = e
		h = f
		goto r
	}
	au = e
	H = f
	av = r
	aw = a1
	ax = a1
	ay = cO
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	cX = m.G1
	if t != 0 {
		goto aW
	}
	cY = 27185
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX + cY
	eV = m.G17
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_Format(m, eW, cX+52540, b+48)
	a = m.M
	y = a2
	z = t
	goto a
aW:
	cY = 122704
	goto aX
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, aN, cW, O, aO, am, aP, an, aQ, ao, cX, cY, ap, aR, aq int32
	var aS, P, cZ, c0, c1, ar, c2, c3, aT, as, at, aU, c4, aV, aW, au int32
	var v, w, c5, c6, c7, c8, aX, c, av, aY, aZ, c9, aw, da, E, a0 int32
	var a1, db, dc, dd, a2, ax, i, a3, de, df, a4, dg, dh, di, r, dj int32
	var dk, Q, ay, a5, a6, a7, a8, x, F, a9, ba, dl, dm, bb, R, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, dn, az, do, G, bo int32
	var bp, dp, dq, dr, bq, aA, j, br, ds, dt, bs, du, dv, dw, y, bt int32
	var dx, dy, S, T, bu, bv, bw, bx, H, z, by, bz, dz, dA, bA, U int32
	var bB, bC, bD, bE, bF, bG, V, bH, bI, bJ, A, bK, dB, dC, d, bL int32
	var bM, bN, bO, aB, aC, dD, bP, dE, dF, dG, bQ, dH, dI, bR, dJ, bS int32
	var bT, bU, bV, s, aD, bW, dK, dL, aE, aF, bX, bY, dM, W, X, I int32
	var aG, aH, bZ, b0, b1, b2, b3, t, u, k, b4, b5, b6, b7, Y, l int32
	var n, dN, aI, b8, b9, aJ, ca, cb, aK, cc, dO, aL, dP, J, cd, ce int32
	var dQ, dR, dS, cf, e, dT, dU, Z, aM, cg, ch, ci, cj, ck, K, cl int32
	var cm, cn, dV, aa, co, cp, cq, cr, ab, cs, ct, cu, cv, cw, cx, cy int32
	var ac, ad, ae, cz, cA, o, p, q, af, cB, cC, cD, cE, f, g, h int32
	var ag, cF, cG, cH, B, C, D, cI, cJ, cK, cL, ah, cM, cN, ai, cO int32
	var cP, L, aj, dW, dX, dY, ak, cQ, cR, al, cS, cT, cU, N int32
	var dZ int64
	_, _, _ = c1, dG, dY
	cV = m.G0
	b = cV - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aN = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	dZ = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	if l3 == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto d
	}
	if O == 0 {
		goto u
	}
	aO = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 103121
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P + 27185
	cZ = m.G10
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+122245, b+16)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
j:
	cU = m.G1
	Fn11121(m, cU+103094, 438, cU+2982)
	a = m.M
	N = 0
f:
	m.G0 = b + 112
	return N
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ak == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj + 103121
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj + 27185
	dW = m.G10
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_Format(m, dX, aj+122245, b+48)
	a = m.M
	goto d
Z:
	L = v + 2
	goto c
aa:
	L = v + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	aZ = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[473])))
	aw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[474])))
	da = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aw, da)
	a = m.M
	if E == aY {
		goto ab
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	i = E
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G9
	df = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[475])))
	if a3 == de {
		goto ae
	}
	dg = m.G33
	if a3 != dg {
		goto af
	}
ae:
	dh = Fn11266(m, c, a4)
	a = m.M
	r = dh
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r != 0 {
		goto ah
	}
	t = 439
	u = 0
b:
	o = t
	p = u
	q = 0
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		f = o
		g = p
		h = q
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cB {
		f = o
		g = p
		h = q
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cC
	if cC != 0 {
		f = o
		g = p
		h = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	f = o
	g = p
	h = q
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag == 0 {
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cF {
		goto k
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cG
	if cG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	cH = m.G1
	Fn11121(m, cH+103094, f, cH+2982)
	a = m.M
	B = 0
	C = g
	D = h
w:
	if D == 0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto l
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cK {
		goto m
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto n
	}
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cM {
		goto n
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cN
	if cN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		N = B
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		N = B
		goto f
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		N = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	N = B
	goto f
x:
	aT = (2 - l2) & 3
	if aT == 0 {
		au = l2
		goto ai
	}
	as = l2
	at = b + 72 + l2<<2
	aU = aT
aj:
	c4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if c4 == 0 {
		L = as
		goto c
	}
	aV = as + 1
	aW = aU + -1
	if aW != 0 {
		as = aV
		at = at + 4
		aU = aW
		goto aj
	}
	au = aV
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	v = au
	w = b + 72 + au<<2
ak:
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if c5 == 0 {
		L = v
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if c6 != 0 {
		goto al
	}
	L = v + 1
	goto c
W:
	ar = 0
	c2 = m.G1
	c3 = Fn11252(m, l3, aO, b+80, ar, b+72, l2, O, c2+103121, ar)
	a = m.M
	if c3 < ar {
		goto d
	}
	goto x
u:
	if l2 != 2 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	goto g
v:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = 0
	cX = m.G1
	cY = Fn11252(m, l3, aO, b+80, ao, b+72, l2, O, cX+103121, ao)
	a = m.M
	if cY < ao {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	goto v
al:
	c7 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if c7 == 0 {
		goto Z
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if c8 == 0 {
		goto aa
	}
	aX = v + 4
	if aX != 2 {
		v = aX
		w = w + 16
		goto ak
	}
	goto g
y:
	cE = 0
	f = cD
	g = cE
	h = cE
	goto a
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto A
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	l = Y
	n = Y
aq:
	dN = Fn11264(m, k, b5, b+100, b+108, b+104, b4)
	a = m.M
	switch dN + 1 {
	case 0:
		ac = 441
		ad = l
		ae = n
		goto B
	case 1:
		goto ar
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	cc = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[473])))
	aL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[474])))
	dP = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aL, dP)
	a = m.M
	if J == aK {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cd {
		e = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cd + 1
	e = J
C:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dU = m.G27
	if dT == dU {
		goto at
	}
	ck = 0
	K = e
	cl = -2147483645
	cm = b + 80 | 4
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cn = 0
	dV = Fn11107(m, K, cm, cl, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dV
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa == cn {
		goto q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto q
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ab == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = aJ
	n = aI
	goto aq
F:
	k = s
	b4 = bV
	b5 = 0
	goto z
av:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	bn = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[473])))
	az = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[474])))
	do = *(*int32)(unsafe.Add(a, uint32(az)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dn, az, do)
	a = m.M
	if G == bm {
		goto aw
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	j = G
ay:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G9
	dt = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[476])))
	if br == ds {
		goto az
	}
	du = m.G33
	if br != du {
		goto aA
	}
az:
	dv = Fn11266(m, c, bs)
	a = m.M
	y = dv
aB:
	bt = 440
	if y != 0 {
		goto aC
	}
	t = bt
	u = 0
	goto b
H:
	f = 439
	g = 0
	h = bj
	goto a
ab:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto I
	}
	db = m.G13
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, a1, dc)
	a = m.M
	if dd != 0 {
		goto aD
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	bj = a2
	goto H
I:
	ax = Fn11124(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	if ax != 0 {
		i = ax
		goto ad
	}
	cD = 439
	goto y
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
af:
	di = m.Env.PyObject_GetItem(m, c, a4)
	a = m.M
	r = di
	goto ag
ah:
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = m.G27
	if dj == dk {
		goto aE
	}
	x = 0
	F = i
	a9 = b + 80 | 4
	ba = -2147483645
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	bb = 0
	R = Fn11107(m, F, a9, ba, bb)
	a = m.M
	if x == bb {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if R != 0 {
		goto av
	}
	bj = bg
	goto H
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a5 + 1
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a6 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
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
	x = ay
	F = Q
	a9 = b + 80
	ba = 4
	goto aF
aw:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto M
	}
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_GivenExceptionMatches(m, bp, dq)
	a = m.M
	if dr != 0 {
		goto aI
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	t = 440
	u = bq
	goto b
M:
	aA = Fn11124(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	if aA != 0 {
		j = aA
		goto ay
	}
	t = 440
	u = 0
	goto b
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dw = m.Env.PyObject_GetItem(m, c, bs)
	a = m.M
	y = dw
	goto aB
aC:
	dx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dy = m.G27
	if dx == dy {
		goto aJ
	}
	H = j
	z = 0
	by = b + 80 | 4
	bz = -2147483645
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	bA = 0
	U = Fn11107(m, H, by, bz, bA)
	a = m.M
	if z == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	if U == V {
		o = bt
		p = V
		q = V
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
aL:
	A = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	if A == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bK = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dC, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto R
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = 441
	if d != 0 {
		goto aN
	}
	f = aC
	g = 0
	h = aB
	goto a
aJ:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bv + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto S
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	H = T
	z = S
	by = b + 80
	bz = 4
	goto aK
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b0 <= 1073741823 {
		goto aQ
	}
	cD = 441
	goto y
aN:
	dD = m.G5
	if d == dD {
		bP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bP + 19817
		dE = m.G4
		dF = *(*int32)(unsafe.Add(a, uint32(dE)))
		dG = m.Env.PyErr_Format(m, dF, bP+122409, b)
		a = m.M
		t = 441
		u = 0
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = m.G9
	dI = m.G1
	if bQ == dH {
		goto aR
	}
	bR = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[479])))
	dJ = m.G33
	if bQ != dJ {
		goto aS
	}
aR:
	bS = m.Env.PyDict_Size(m, d)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1073741823 {
		goto aT
	}
	I = d
	aG = 1
	aH = bS
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	bZ = 0
	if I == bZ {
		f = aC
		g = bZ
		h = aB
		goto a
	}
	k = I
	b4 = aG
	b5 = aH
	goto z
aS:
	if bR == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bV = 0
	s = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483647), bV)
	a = m.M
	if s != 0 {
		goto aV
	}
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	f = aC
	g = aD
	h = aD
	goto a
aT:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT + bU
	I = d
	aG = bU
	aH = bS
	goto T
i:
	I = W
	aG = 0
	aH = X
	goto T
aU:
	dM = m.Env.PyObject_GetIter(m, d)
	a = m.M
	W = dM
	X = 0
	goto i
aV:
	bW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dK = m.G29
	if bW == dK {
		goto F
	}
	dL = m.G28
	if bW == dL {
		goto F
	}
	aE = m.Env.PyObject_GetIter(m, s)
	a = m.M
	aF = 0
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		W = aE
		X = aF
		goto i
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		W = aE
		X = aF
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	W = aE
	X = aF
	goto i
aQ:
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	b2 = 0
	b3 = 441
	if b1 != 0 {
		t = b3
		u = b2
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = b3
	u = b2
	goto b
B:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		o = ac
		p = ad
		q = ae
		goto h
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		o = ac
		p = ad
		q = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = ac
	p = ad
	q = ae
	goto h
r:
	ac = 442
	ad = aJ
	ae = aI
	goto B
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cu {
		goto U
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cv
	if cv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cw = m.G5
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		B = cw
		C = l
		D = n
		goto w
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx + 1
	B = cy
	C = l
	D = n
	goto w
as:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto aW
	}
	dQ = m.G13
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, ce, dR)
	a = m.M
	if dS == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cf = Fn11124(m, aL)
	a = m.M
	if cf == 0 {
		goto r
	}
	e = cf
	goto C
at:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg + 1
aX:
	ch = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ch {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ch + 1
aY:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto V
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	ck = Z
	K = aM
	cl = 4
	cm = b + 80
	goto au
}
