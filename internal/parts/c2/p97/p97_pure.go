//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p96"
	"unsafe"
)

func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10630
	dp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	bP = k + 6718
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
	bR = k + 27538
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bR
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, k+124398, b)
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
	Fn1382(m, cq+10503, 329, cq+4195)
	a = m.M
	cr = 0
D:
	m.G0 = b + 160
	return cr
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 10630
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 124857
	dE = m.G15
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, R+124398, b+32)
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
	Fn1382(m, cj+10503, f, cj+4195)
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
	dl = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e == dl {
		goto o
	}
	dm = m.G17
	if e == dm {
		goto o
	}
	dn = m.G5
	if e != dn {
		goto M
	}
o:
	do = m.G18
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
	cx = Fn1429(m, aC, b+64, X, b+156, cw+10630)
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
	cA = Fn1430(m, l3, b+64, b+112, l2, z, cz+10630, 1)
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
	bP = k + 7192
	goto x
y:
	bQ = 1
	goto z
A:
	bR = k + 124857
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
func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b5, b, b6, V, W, ak, X, b7, b8, o, G, b9, ca, cb, H int32
	var al, h, am, an, Y, cc, cd, k, ao, ce, cf, i, ap, aq, ar, as int32
	var Z, cg, at, au, p, ch, av, aw, I, ci, cj, ck, ax, ay, cl, cm int32
	var az, aA, d, cn, aB, aC, q, aD, aE, aF, J, co, aG, r, cp, K int32
	var aa, aH, aI, aJ, aK, C, w, aL, aM, ab, c, aN, aO, aP, aQ, aR int32
	var aS, aT, D, cq, ac, s, cr, aU, ad, aV, ae, aW, cs, L, e, f int32
	var aX, aY, ct, cu, N, aZ, a0, a1, a2, O, a3, a4, a5, a6, a7, a8 int32
	var a9, cv, ba, cw, bb, cx, bc, x, y, z, A, cy, bd, cz, cA, cB int32
	var be, cC, cD, cE, cF, g, bf, bg, bh, bi, cG, cH, cI, cJ, cK, af int32
	var bj, bk, cL, ag, bl, P, bm, bn, bo, bp, E, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, Q, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, cM, cN, bL, cO, cP, cQ, cR, B, bM, bN, bO, bP, cS, cT, ah int32
	var bQ, bR, t, u, j, R, bS, bT, bU, bV, S, bW, bX, T, bY, bZ int32
	var b0, ai, l, n, b1, b2, v, U, b3, b4, F int32
	var cU int64
	_, _ = cb, ck
	aj = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	b6 = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	if l3 == aj {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 23194
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 124857
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, I+124398, b)
	a = m.M
b:
	aA = m.G1
	Fn3445(m, aA+23181, 972, aA+4445)
	a = m.M
	F = 0
e:
	m.G0 = b + 80
	return F
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		F = v
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		F = v
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		F = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	F = v
	goto e
c:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b1 {
		v = n
		goto f
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		v = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = n
	goto f
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto g
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	b0 = m.G1
	Fn3445(m, b0+23181, 976, b0+4445)
	a = m.M
	ai = 0
	if u == ai {
		v = ai
		goto f
	}
	l = u
	n = ai
	goto c
a:
	u = 0
	j = t
	goto d
k:
	cn = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[10])))
	q = m.Env.X_PyType_Lookup(m, aB, aC)
	a = m.M
	if q == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+136))
	if aE != 0 {
		goto U
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	aG = aD
	r = q
W:
	cp = m.G12
	if aG == cp {
		goto X
	}
	C = r
	w = 0
	aL = b + 60
	aM = -2147483648
Y:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	c = Fn3456(m, C, aL, aM, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if w == ab {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	if c == aR {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ac = cq
Z:
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if s == 0 {
		goto aa
	}
	cr = m.G5
	if s != cr {
		goto ab
	}
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aU != 0 {
		ac = aU
		goto Z
	}
	ad = 0
	L = ad
	e = ad
	f = ad
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ad:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	if N == a1 {
		goto ae
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = L
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	if O == a3 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	cv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[12])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cw)+64))
	if bb != 0 {
		goto af
	}
	cx = m.Env.PyObject_Call(m, d, ba, int32(0))
	a = m.M
	B = cx
F:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto G
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if B != 0 {
		goto ag
	}
	u = c
	j = 0
	goto d
ah:
	az = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, p, i, at)
	a = m.M
	if az != 0 {
		d = az
		goto k
	}
	t = 0
	goto a
ai:
	cl = m.G4
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	m.Env.PyErr_SetObject(m, cm, au)
	a = m.M
	t = 0
	goto a
aj:
	if o == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
q:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	Y = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	k = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	if k == 0 {
		t = h
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
al:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[16])))
	i = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483647), k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto H
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto I
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	if i == Z {
		t = Z
		goto a
	}
	cg = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[17])))
	p = m.Env.X_PyType_Lookup(m, at, au)
	a = m.M
	if p == 0 {
		goto ai
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ch)+136))
	if av != 0 {
		goto ah
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	d = p
	goto k
A:
	if l2 != 1 {
		goto S
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	h = H
	goto q
B:
	X = 0
	b7 = m.G1
	b8 = Fn3571(m, l3, l1+l2<<2, b+56, X, b+52, l2, V, b7+23194, X)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b8 < X {
		goto aj
	}
	if l2 != 0 {
		h = o
		goto q
	}
	if o != 0 {
		h = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 23194
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 124857
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, G+124398, b+32)
	a = m.M
	goto b
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto B
m:
	ah = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		t = ah
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		t = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = ah
	goto a
T:
	cS = m.G4
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	m.Env.PyErr_SetObject(m, cT, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto m
U:
	J = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, q, i, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	if J == 0 {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = co
	r = J
	goto W
X:
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH + 1
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aI + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto J
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	C = K
	w = aa
	aL = b + 56
	aM = 1
	goto Y
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
aq:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW + 1
ar:
	cs = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	L = s
	e = ae
	f = cs
	goto ac
af:
	cM = m.G1
	cN = m.Env.Py_EnterRecursiveCall(m, cM+12755)
	a = m.M
	if cN != 0 {
		goto K
	}
	bL = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, d, ba, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bL != 0 {
		B = bL
		goto F
	}
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO != 0 {
		goto K
	}
	cP = m.G1
	cQ = m.G20
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.Env.PyErr_SetString(m, cR, cP+51292)
	a = m.M
K:
	B = 0
	goto F
ae:
	bc = m.G1
	Fn3445(m, bc+23181, 977, bc+4445)
	a = m.M
	Fn3446(m, D, b+68, b+76, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if A == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if bd != 0 {
		goto as
	}
	cz = m.Env.PyObject_Call(m, d, A, int32(0))
	a = m.M
	g = cz
L:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto N
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	if g == 0 {
		goto r
	}
	cG = m.G18
	if g == cG {
		goto O
	}
	cH = m.G17
	if g == cH {
		goto O
	}
	cI = m.G5
	if g != cI {
		goto at
	}
O:
	cJ = m.G18
	af = base.B2i32(g == cJ)
au:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto P
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	if af < 0 {
		goto r
	}
	if af != 0 {
		goto av
	}
	cL = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, cL, x, y, z)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
r:
	bl = *(*int32)(unsafe.Add(a, uint32(D)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = L
	if P == 0 {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto s
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	E = 0
	if f == E {
		u = c
		j = E
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		u = c
		j = E
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		u = c
		j = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = c
	j = E
	goto d
av:
	if x == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		goto u
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	if y == bu {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	if z == bx {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	if Q == bB {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if e == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if f == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < bJ {
		l = c
		n = bI
		goto c
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	l = c
	n = bK
	goto c
as:
	cA = m.G1
	cB = m.Env.Py_EnterRecursiveCall(m, cA+12755)
	a = m.M
	if cB != 0 {
		goto Q
	}
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, d, A, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be != 0 {
		g = be
		goto L
	}
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC != 0 {
		goto Q
	}
	cD = m.G1
	cE = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetString(m, cF, cD+51292)
	a = m.M
Q:
	g = 0
	goto L
at:
	cK = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	af = cK
	goto au
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bO {
		l = c
		n = N
		goto c
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bP
	if bP != 0 {
		l = c
		n = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	l = c
	n = N
	goto c
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, cb, b, am, U, V, an, W, ao, X, ap, Y, cc, cd, aq, ce int32
	var ar, cf, as, G, cg, Z, ch, H, at, aa, ab, au, ac, av, ci, aw int32
	var cj, ax, w, ck, ay, az, cl, cm, cn, g, aA, h, aB, co, ad, cp int32
	var x, aC, aD, cq, cr, cs, aE, i, ct, aF, cu, aG, cv, cw, c, aH int32
	var aI, aJ, cx, ae, cy, y, aK, aL, cz, cA, cB, aM, e, aN, aO, cC int32
	var cD, z, aP, aQ, aR, cE, cF, af, ag, aS, aT, aU, aV, A, p, aW int32
	var aX, aY, B, aZ, a0, a1, a2, a3, a4, cG, cH, ah, ai, a5, a6, a7 int32
	var a8, q, C, a9, ba, bb, I, bc, bd, be, bf, bg, bh, bi, bj, cI int32
	var cJ, cK, cL, bk, bl, bm, cM, aj, cN, D, bn, bo, cO, cP, cQ, bp int32
	var f, cR, bq, cS, br, cT, cU, j, J, cV, cW, ak, al, bs, bt, bu int32
	var bv, l, k, bw, bx, cX, cY, n, by, K, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, o, r, s, bO, bP, bQ, bR int32
	var t, E, u, bS, bT, bU, bV, d, bW, v, L, bX, bY, N, bZ, b0 int32
	var O, b1, b2, b3, P, cZ, c0, c1, Q, b4, b5, R, b6, b7, S, b8 int32
	var b9, ca, F int32
	var c2, c3 int64
	_, _, _ = ck, cn, c1
	T = 0
	cb = m.G0
	b = cb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	c2 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c3
	if l3 == T {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto g
	}
	if U == 0 {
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
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	ck = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto U
	}
	ay = w + 6718
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto W
	}
	az = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, w+124398, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	if b7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b8 {
		goto i
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b9
	if b9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	ca = m.G1
	Fn3445(m, ca+52454, 1367, ca+4445)
	a = m.M
	F = 0
d:
	m.G0 = b + 96
	return F
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 52467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27538
	cZ = m.G15
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_Format(m, c0, P+124398, b+32)
	a = m.M
	goto g
b:
	aA = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	co = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
	ad = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[21])))
	cp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, co, ad, cp)
	a = m.M
	if x == 0 {
		goto Y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		i = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	i = x
t:
	ct = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aG == 0 {
		goto Z
	}
	cv = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, i, aF)
	a = m.M
	c = cv
aa:
	if c != 0 {
		goto ab
	}
	o = i
	r = 0
	s = 1368
e:
	bO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if r == 0 {
		d = s
		goto a
	}
	bQ = r
	bR = s
ac:
	t = 0
	E = bQ
	u = bR
v:
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if t == 0 {
		d = u
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		d = u
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = u
a:
	bW = m.G1
	Fn3445(m, bW+52454, d, bW+4445)
	a = m.M
	v = 0
x:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		F = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		F = v
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		F = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	F = v
	goto d
o:
	switch l2 + -2 {
	case 0:
		aa = T
		goto y
	case 1:
		goto ad
	default:
		goto T
	}
p:
	Y = 0
	cc = m.G1
	cd = Fn3571(m, l3, l1+l2<<2, b+80, Y, b+64, l2, U, cc+52467, Y)
	a = m.M
	if cd < Y {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq != 0 {
		G = aq
		goto ae
	}
	ce = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ar {
		goto af
	}
	cf = m.G17
	*(*int32)(unsafe.Add(a, uint32(cf))) = ar + 1
af:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	G = as
ae:
	if 1 < uint32(l2) {
		g = G
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cg == 0 {
		b3 = l2
		goto s
	}
	Z = l2 + 1
	if Z == 2 {
		g = G
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if ch == 0 {
		b3 = Z
		goto s
	}
	g = G
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	goto p
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto q
S:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	goto r
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if aa != 0 {
		g = aa
		goto b
	}
	ci = m.G17
	aw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < aw {
		goto al
	}
	cj = m.G17
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw + 1
al:
	ax = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	g = ax
	goto b
ad:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	aa = H
	goto y
U:
	ay = w + 7192
	goto V
W:
	az = 2
	goto X
Y:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aD, cr)
	a = m.M
	if cs != 0 {
		goto an
	}
	d = 1368
	goto a
z:
	aE = Fn3464(m, ad)
	a = m.M
	if aE != 0 {
		i = aE
		goto t
	}
	d = 1368
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Z:
	cw = m.Env.PyObject_GetAttr(m, i, aF)
	a = m.M
	c = cw
	goto aa
A:
	t = 0
	E = c
	u = 1368
	goto v
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto B
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aJ = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if y == 0 {
		goto ao
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		e = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	e = y
C:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
ap:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	z = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aR = 1368
	if z == 0 {
		t = e
		E = c
		u = aR
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G12
	if cE == cF {
		goto aq
	}
	A = e
	p = 0
	aW = b + 84
	aX = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	aY = 0
	B = Fn3456(m, A, aW, aX, aY)
	a = m.M
	if p == aY {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if B == 0 {
		bQ = c
		bR = aR
		goto ac
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G12
	if cG == cH {
		goto as
	}
	q = 0
	C = c
	a9 = b + 84
	ba = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bb = 0
	I = Fn3456(m, C, a9, ba, bb)
	a = m.M
	if q == bb {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if I != 0 {
		goto au
	}
	d = 1368
	goto a
ao:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto av
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aL, cA)
	a = m.M
	if cB == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aM = Fn3464(m, ae)
	a = m.M
	if aM == 0 {
		goto A
	}
	e = aM
	goto C
aq:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aT + 1
ax:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto I
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	A = af
	p = ag
	aW = b + 80
	aX = 2
	goto ar
as:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
ay:
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a6 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a6 + 1
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	q = ai
	C = ah
	a9 = b + 80
	ba = 3
	goto at
au:
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
K:
	cI = m.G18
	if g == cI {
		goto L
	}
	cJ = m.G17
	if g == cJ {
		goto L
	}
	cK = m.G5
	if g != cK {
		goto aA
	}
L:
	cL = m.G18
	bl = base.B2i32(g == cL)
aB:
	if bl == 0 {
		goto f
	}
	bm = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[25])))
	cN = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cM, aj, cN)
	a = m.M
	if D == 0 {
		goto aC
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		f = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bn + 1
	f = D
M:
	cR = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[26])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if br == 0 {
		goto aD
	}
	cT = m.T0[br].(func(*base.Module, int32, int32) int32)(m, h, bq)
	a = m.M
	j = cT
aE:
	J = 1370
	if j != 0 {
		goto aF
	}
	o = f
	r = 0
	s = J
	goto e
aA:
	bk = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aB
	}
	d = 1369
	goto a
aG:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		o = l
		r = k
		s = J
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		o = l
		r = k
		s = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = l
	r = k
	s = J
	goto e
f:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		v = bJ
		goto x
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	v = bL
	goto x
aC:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto N
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bo, cP)
	a = m.M
	if cQ != 0 {
		goto aH
	}
	d = 1370
	goto a
N:
	bp = Fn3464(m, aj)
	a = m.M
	if bp != 0 {
		f = bp
		goto M
	}
	d = 1370
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aD:
	cU = m.Env.PyObject_GetAttr(m, h, bq)
	a = m.M
	j = cU
	goto aE
aF:
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = m.G12
	if cV == cW {
		goto aI
	}
	l = f
	k = 0
	bw = b + 80 | 4
	bx = -2147483646
aJ:
	cX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	cY = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[27])))
	if n == 0 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = by + 1
aK:
	K = m.Env.PyObject_Vectorcall(m, l, bw, bx, n)
	a = m.M
	if k == 0 {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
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
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto Q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if K != 0 {
		goto aL
	}
	d = 1370
	goto a
aI:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bt + 1
aN:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	l = ak
	k = al
	bw = b + 80
	bx = 3
	goto aJ
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
}
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b7, b, b8, W, X, aq, b9, ca, q, N, cb, cc, cd, O, ar int32
	var c, as, ce, Y, cf, A, at, P, cg, ch, ci, au, av, aw, cj, ck int32
	var cl, ax, i, ay, az, cm, cn, aA, B, aB, aC, co, cp, Z, aa, aD int32
	var aE, aF, aG, aH, C, v, aI, cq, cr, d, aJ, aK, aL, aM, aN, aO int32
	var aP, cs, ct, aQ, cu, ab, aR, aS, ac, cv, cw, cx, cy, aT, aU, aV int32
	var aW, cz, cA, cB, ad, aX, ae, aY, D, aZ, a0, h, a1, a2, cC, a3 int32
	var E, cD, cE, af, Q, a4, a5, a6, a7, a8, a9, ba, bb, cF, bc, cG int32
	var cH, cI, bd, be, e, bf, cJ, ag, cK, F, bg, bh, cL, cM, cN, bi int32
	var r, bj, bk, bl, G, cO, cP, f, R, cQ, cR, j, cS, ah, cT, bm int32
	var cU, cV, cW, cX, w, S, bn, cY, cZ, ai, aj, bo, bp, bq, br, H int32
	var bs, ak, bt, I, bu, bv, bw, bx, al, by, bz, bA, c0, c1, J, bB int32
	var bC, bD, am, c2, c3, bE, c4, c5, an, c6, c7, bF, c8, bG, c9, da int32
	var db, dc, g, bH, bI, dd, de, bJ, T, bK, df, dg, dh, di, U, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, s, t, u, bT, bU, k, bV, n, o int32
	var p, bW, bX, bY, bZ, b0, x, K, b1, ao, y, z, b2, b3, l, V int32
	var b4, b5, b6, L int32
	var dj int64
	_, _, _, _, _ = cd, ci, cy, cB, cI
	ap = 0
	b7 = m.G0
	b = b7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	b8 = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	if l3 == ap {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 66977
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 124857
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, P+124398, b+48)
	a = m.M
b:
	b6 = m.G1
	Fn4106(m, b6+66959, 1495, b6+3479)
	a = m.M
	L = 0
i:
	m.G0 = b + 128
	return L
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		L = l
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		L = l
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		L = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = l
	goto i
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		l = z
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
	goto c
e:
	b1 = m.G1
	Fn4106(m, b1+66959, K, b1+3479)
	a = m.M
	ao = 0
	if x == ao {
		l = ao
		goto c
	}
	y = x
	z = ao
	goto j
q:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	x = bZ
	K = b0
	goto e
d:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		x = o
		K = p
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		x = o
		K = p
		goto e
	}
	bY = n
	bZ = o
	b0 = p
	goto q
a:
	bV = m.G1
	Fn4106(m, bV+66959, k, bV+3479)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		x = t
		K = u
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		x = t
		K = u
		goto e
	}
	bY = s
	bZ = t
	b0 = u
	goto q
g:
	bf = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if F == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
	r = F
r:
	bj = Fn4326(m, e, r)
	a = m.M
	if 0 <= bj {
		goto U
	}
	n = r
	o = e
	p = 1497
	goto d
V:
	be = m.G1
	Fn4106(m, be+66959, 1496, be+3479)
	a = m.M
	l = 0
	goto c
h:
	bd = m.G1
	Fn4106(m, bd+66959, 1496, bd+3479)
	a = m.M
	l = 0
	goto c
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aA = 0
	B = m.Env.PyObject_VectorcallMethod(m, cn, b+112, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		af = aA
		Q = i
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G12
	if co == cp {
		goto X
	}
	aH = b + 116
	C = i
	v = 0
	aI = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	d = Fn4115(m, C, aH, aI)
	a = m.M
	if v == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G13
	if aP == cs {
		goto Z
	}
	ct = m.G14
	if aP != ct {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 1 {
		ac = aQ
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR <= 1073741823 {
		ae = ab
		aY = aR
		goto x
	}
	D = ab
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = D
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 == 0 {
		a8 = d
		a9 = D
		goto z
	}
	e = D
	goto g
ab:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aw, ck)
	a = m.M
	if cl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4119(m, Y)
	a = m.M
	if ax == 0 {
		goto h
	}
	i = ax
	goto l
ad:
	if q == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	as = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if A == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	c = O
	goto n
p:
	b9 = m.G1
	ca = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, W, b9+66977)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca < 0 {
		goto ad
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 66977
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 124857
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+124398, b+80)
	a = m.M
	goto b
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto p
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cF = Fn4247(m)
	a = m.M
	if cF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 27538
	cG = m.G9
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, bc+52812, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	e = a9
	goto g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		e = E
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		e = E
		goto g
	}
	a8 = h
	a9 = E
	goto z
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if af == 0 {
		goto V
	}
	s = af
	t = 0
	u = 1496
	goto f
X:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aH = b + 112
	C = Z
	v = aa
	aI = 3
	goto Y
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	E = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		goto ag
	}
	cD = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cE = Fn4252(m, cD, 1)
	a = m.M
	if 0 <= cE {
		goto ah
	}
	af = h
	Q = E
	goto t
E:
	n = d
	o = 0
	p = 1496
	goto d
aa:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
	D = ae
	goto y
al:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		D = ad
		goto y
	}
	ae = ad
	aY = aX
	goto x
w:
	if ac < 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cv = m.G1
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+124482, b)
	a = m.M
	goto E
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 1 {
		goto al
	}
	ac = aS
	goto w
am:
	aT = 0
	aU = 1496
	if ac < aT {
		n = d
		o = aT
		p = aU
		goto d
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 27538
	cz = m.G9
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, aW+52812, b+16)
	a = m.M
	n = d
	o = aV
	p = aU
	goto d
T:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto F
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto an
	}
	k = 1497
	goto a
F:
	bi = Fn4119(m, ag)
	a = m.M
	if bi != 0 {
		r = bi
		goto r
	}
	k = 1497
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
U:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bj == 0 {
		goto ao
	}
	G = 1498
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[35])))
	f = Fn4103(m, cP)
	a = m.M
	if f == 0 {
		k = G
		goto a
	}
	R = 1499
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[34])))
	j = Fn4103(m, cR)
	a = m.M
	if j == 0 {
		s = f
		t = e
		u = R
		goto f
	}
	cS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[36])))
	cT = m.G5
	if ah == cT {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	cV = m.G27
	if bm == cV {
		goto H
	}
	if cU&268435456 == 0 {
		goto H
	}
ap:
	cW = m.Env.PyNumber_Remainder(m, ah, j)
	a = m.M
	w = cW
aq:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ar
	}
	if 1073741823 < S {
		goto I
	}
	bn = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = m.G12
	if cY == cZ {
		goto as
	}
	H = f
	bs = b + 116
	ak = 0
	bt = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn4115(m, H, bs, bt)
	a = m.M
	Fn4091(m, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		k = G
		goto a
	}
	al = 0
	Fn4154(m, I, al, al, al)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		k = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		k = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	goto a
ar:
	if 1073741823 < S {
		s = f
		t = e
		u = R
		goto f
	}
	bS = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		s = f
		t = e
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = f
	t = e
	u = R
	goto f
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c1, b+112, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bD = 1500
	if J == 0 {
		k = bD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	bE = b + 112 | 4
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	c5 = m.G27
	an = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c4 != an {
		goto av
	}
	bF = 24
aw:
	c8 = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(c8+bF)))
	if bG == 0 {
		goto M
	}
	c9 = m.G27
	da = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c9, bE, -2147483645, 0)
	a = m.M
	g = da
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if g == 0 {
		k = bD
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G14
	if dd != de {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= T {
		goto O
	}
	if T <= bJ>>1 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+T<<2))) = g
k:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		y = e
		z = bP
		goto j
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	y = e
	z = bR
	goto j
H:
	cX = m.Env.PyUnicode_Format(m, ah, j)
	a = m.M
	w = cX
	goto aq
as:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	H = ai
	bs = b + 112
	ak = aj
	bt = 2
	goto at
M:
	db = m.G27
	dc = m.Env.PyObject_VectorcallDict(m, db, bE, int32(-2147483645), int32(0))
	a = m.M
	g = dc
	goto ax
av:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if c6&8 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bF = c7
	goto aw
ay:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	U = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	if U != 0 {
		goto aC
	}
	n = g
	o = e
	p = 1500
	goto d
O:
	dg = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= dg {
		goto k
	}
	n = g
	o = e
	p = 1500
	goto d
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
}
func Fn4356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b7, b, b8, W, X, aq, b9, ca, q, N, cb, cc, cd, O, ar int32
	var c, as, ce, Y, cf, A, at, P, cg, ch, ci, au, av, aw, cj, ck int32
	var cl, ax, i, ay, az, cm, cn, aA, B, aB, aC, co, cp, Z, aa, aD int32
	var aE, aF, aG, aH, C, v, aI, cq, cr, d, aJ, aK, aL, aM, aN, aO int32
	var aP, cs, ct, aQ, cu, ab, aR, aS, ac, cv, cw, cx, cy, aT, aU, aV int32
	var aW, cz, cA, cB, ad, aX, ae, aY, D, aZ, a0, h, a1, a2, cC, a3 int32
	var E, cD, cE, af, Q, a4, a5, a6, a7, a8, a9, ba, bb, cF, bc, cG int32
	var cH, cI, bd, be, e, bf, cJ, ag, cK, F, bg, bh, cL, cM, cN, bi int32
	var r, bj, bk, bl, G, cO, cP, f, R, cQ, cR, j, cS, ah, cT, bm int32
	var cU, cV, cW, cX, w, S, bn, cY, cZ, ai, aj, bo, bp, bq, br, H int32
	var bs, ak, bt, I, bu, bv, bw, bx, al, by, bz, bA, c0, c1, J, bB int32
	var bC, bD, am, c2, c3, bE, c4, c5, an, c6, c7, bF, c8, bG, c9, da int32
	var db, dc, g, bH, bI, dd, de, bJ, T, bK, df, dg, dh, di, U, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, s, t, u, bT, bU, k, bV, n, o int32
	var p, bW, bX, bY, bZ, b0, x, K, b1, ao, y, z, b2, b3, l, V int32
	var b4, b5, b6, L int32
	var dj int64
	_, _, _, _, _ = cd, ci, cy, cB, cI
	ap = 0
	b7 = m.G0
	b = b7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	b8 = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	if l3 == ap {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 110440
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 124857
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, P+124398, b+48)
	a = m.M
b:
	b6 = m.G1
	Fn4106(m, b6+110422, 1503, b6+3479)
	a = m.M
	L = 0
i:
	m.G0 = b + 128
	return L
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		L = l
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		L = l
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		L = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = l
	goto i
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b2 {
		l = z
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b3
	if b3 != 0 {
		l = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = z
	goto c
e:
	b1 = m.G1
	Fn4106(m, b1+110422, K, b1+3479)
	a = m.M
	ao = 0
	if x == ao {
		l = ao
		goto c
	}
	y = x
	z = ao
	goto j
q:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	x = bZ
	K = b0
	goto e
d:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		x = o
		K = p
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		x = o
		K = p
		goto e
	}
	bY = n
	bZ = o
	b0 = p
	goto q
a:
	bV = m.G1
	Fn4106(m, bV+110422, k, bV+3479)
	a = m.M
	y = e
	z = 0
	goto j
f:
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		x = t
		K = u
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		x = t
		K = u
		goto e
	}
	bY = s
	bZ = t
	b0 = u
	goto q
g:
	bf = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[29])))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cJ, ag, cK)
	a = m.M
	if F == 0 {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		r = F
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
	r = F
r:
	bj = Fn4326(m, e, r)
	a = m.M
	if 0 <= bj {
		goto U
	}
	n = r
	o = e
	p = 1505
	goto d
V:
	be = m.G1
	Fn4106(m, be+110422, 1504, be+3479)
	a = m.M
	l = 0
	goto c
h:
	bd = m.G1
	Fn4106(m, bd+110422, 1504, bd+3479)
	a = m.M
	l = 0
	goto c
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
W:
	az = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aA = 0
	B = m.Env.PyObject_VectorcallMethod(m, cn, b+112, int32(-2147483646), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if B == 0 {
		af = aA
		Q = i
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G12
	if co == cp {
		goto X
	}
	aH = b + 116
	C = i
	v = 0
	aI = -2147483646
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	d = Fn4115(m, C, aH, aI)
	a = m.M
	if v == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if d == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G13
	if aP == cs {
		goto Z
	}
	ct = m.G14
	if aP != ct {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ != 1 {
		ac = aQ
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(cu)))
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR <= 1073741823 {
		ae = ab
		aY = aR
		goto x
	}
	D = ab
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = D
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 == 0 {
		a8 = d
		a9 = D
		goto z
	}
	e = D
	goto g
ab:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ac
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aw, ck)
	a = m.M
	if cl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ax = Fn4119(m, Y)
	a = m.M
	if ax == 0 {
		goto h
	}
	i = ax
	goto l
ad:
	if q == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	as = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[29])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[30])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if A == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		i = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
	i = A
	goto l
o:
	if l2 != 1 {
		goto S
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	c = O
	goto n
p:
	b9 = m.G1
	ca = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, W, b9+110440)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ca < 0 {
		goto ad
	}
	if l2 != 0 {
		c = q
		goto n
	}
	if q != 0 {
		c = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 110440
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 124857
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, N+124398, b+80)
	a = m.M
	goto b
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	goto p
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	cF = Fn4247(m)
	a = m.M
	if cF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 27538
	cG = m.G9
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, bc+52812, b+32)
	a = m.M
	goto h
z:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	e = a9
	goto g
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		e = E
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		e = E
		goto g
	}
	a8 = h
	a9 = E
	goto z
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
B:
	if af == 0 {
		goto V
	}
	s = af
	t = 0
	u = 1504
	goto f
X:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
aj:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	aH = b + 112
	C = Z
	v = aa
	aI = 3
	goto Y
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	E = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if E == 0 {
		goto ag
	}
	cD = m.T0[a3].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cE = Fn4252(m, cD, 1)
	a = m.M
	if 0 <= cE {
		goto ah
	}
	af = h
	Q = E
	goto t
E:
	n = d
	o = 0
	p = 1504
	goto d
aa:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	goto E
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY + 1
	D = ae
	goto y
al:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741824 <= aX {
		D = ad
		goto y
	}
	ae = ad
	aY = aX
	goto x
w:
	if ac < 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cv = m.G1
	cw = m.G9
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, cv+124482, b)
	a = m.M
	goto E
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 1 {
		goto al
	}
	ac = aS
	goto w
am:
	aT = 0
	aU = 1504
	if ac < aT {
		n = d
		o = aT
		p = aU
		goto d
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 27538
	cz = m.G9
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, aW+52812, b+16)
	a = m.M
	n = d
	o = aV
	p = aU
	goto d
T:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto F
	}
	cL = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_GivenExceptionMatches(m, bh, cM)
	a = m.M
	if cN != 0 {
		goto an
	}
	k = 1505
	goto a
F:
	bi = Fn4119(m, ag)
	a = m.M
	if bi != 0 {
		r = bi
		goto r
	}
	k = 1505
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
U:
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if bj == 0 {
		goto ao
	}
	G = 1506
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[35])))
	f = Fn4103(m, cP)
	a = m.M
	if f == 0 {
		k = G
		goto a
	}
	R = 1507
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[34])))
	j = Fn4103(m, cR)
	a = m.M
	if j == 0 {
		s = f
		t = e
		u = R
		goto f
	}
	cS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[43])))
	cT = m.G5
	if ah == cT {
		goto ap
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	cV = m.G27
	if bm == cV {
		goto H
	}
	if cU&268435456 == 0 {
		goto H
	}
ap:
	cW = m.Env.PyNumber_Remainder(m, ah, j)
	a = m.M
	w = cW
aq:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if w == 0 {
		goto ar
	}
	if 1073741823 < S {
		goto I
	}
	bn = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bn
	if bn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = m.G12
	if cY == cZ {
		goto as
	}
	H = f
	bs = b + 116
	ak = 0
	bt = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	I = Fn4115(m, H, bs, bt)
	a = m.M
	Fn4091(m, ak)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if I == 0 {
		k = G
		goto a
	}
	al = 0
	Fn4154(m, I, al, al, al)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < by {
		k = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bz
	if bz != 0 {
		k = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	goto a
ar:
	if 1073741823 < S {
		s = f
		t = e
		u = R
		goto f
	}
	bS = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		s = f
		t = e
		u = R
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	s = f
	t = e
	u = R
	goto f
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c1, b+112, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto L
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	bD = 1508
	if J == 0 {
		k = bD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	am = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c3
	bE = b + 112 | 4
	c4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[39])))
	c5 = m.G27
	an = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c4 != an {
		goto av
	}
	bF = 24
aw:
	c8 = m.G27
	bG = *(*int32)(unsafe.Add(a, uint32(c8+bF)))
	if bG == 0 {
		goto M
	}
	c9 = m.G27
	da = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c9, bE, -2147483645, 0)
	a = m.M
	g = da
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
N:
	if g == 0 {
		k = bD
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	de = m.G14
	if dd != de {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ <= T {
		goto O
	}
	if T <= bJ>>1 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T + 1
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(df+T<<2))) = g
k:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		y = e
		z = bP
		goto j
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	y = e
	z = bR
	goto j
H:
	cX = m.Env.PyUnicode_Format(m, ah, j)
	a = m.M
	w = cX
	goto aq
as:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bo {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bo + 1
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aB:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto Q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	H = ai
	bs = b + 112
	ak = aj
	bt = 2
	goto at
M:
	db = m.G27
	dc = m.Env.PyObject_VectorcallDict(m, db, bE, int32(-2147483645), int32(0))
	a = m.M
	g = dc
	goto ax
av:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+85)))
	if c6&8 == 0 {
		goto M
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bF = c7
	goto aw
ay:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	U = m.Env.PyObject_VectorcallMethod(m, di, b+112, int32(-2147483646), int32(0))
	a = m.M
	if U != 0 {
		goto aC
	}
	n = g
	o = e
	p = 1508
	goto d
O:
	dg = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= dg {
		goto k
	}
	n = g
	o = e
	p = 1508
	goto d
aC:
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto k
}
func Fn5121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, cO, b, cP, ay, az, a0, cQ, cR, x, aj, cS, cT, cU, ak, a1 int32
	var k, i, a2, al, cV, cW, cX, a3, a4, a5, a6, a7, cY, cZ, c0, a8 int32
	var a9, c1, c2, c3, aA, Q, c4, c5, c6, c7, d, am, R, ba, c, bb int32
	var c8, c9, bc, bd, be, an, da, bf, e, aB, ao, aC, y, g, db, dc int32
	var bg, dd, aD, bh, aE, bi, bj, aF, aG, bk, bl, de, df, dg, bm, bn int32
	var bo, bp, bq, dh, aH, di, S, br, bs, dj, dk, dl, bt, bu, l, dm int32
	var dn, aI, aJ, bv, bw, bx, by, bz, G, T, bA, aK, bB, bC, bD, bE int32
	var z, do, p, bF, bG, bH, bI, bJ, h, dp, dq, bK, bL, bM, dr, aL int32
	var ap, bN, bO, j, bP, bQ, bR, ds, aM, dt, U, bS, bT, du, dv, dw int32
	var bU, f, bV, dx, aN, dy, V, bW, bX, dz, dA, dB, bY, n, dC, dD int32
	var aO, aP, bZ, b0, b1, b2, W, b3, H, b4, X, b5, b6, b7, b8, dE int32
	var dF, aQ, aR, b9, ca, cb, cc, I, Y, cd, ce, A, cf, cg, ch, ci int32
	var cj, ck, cl, dG, aS, dH, aT, cm, cn, aq, aU, co, q, r, s, aV int32
	var aW, cp, cq, cr, aX, cs, ct, cu, cv, cw, ar, as, at, au, av, cx int32
	var B, J, K, L, N, O, P, cy, cz, Z, aa, ab, ac, ad, ae, cA int32
	var cB, af, C, aw, ag, D, cC, cD, cE, cF, cG, aY, t, u, v, cH int32
	var cI, E, F, cJ, cK, o, w, ax, cL, cM, cN, ah, ai int32
	var dI int64
	_, _ = cU, cX
	aZ = 0
	cO = m.G0
	b = cO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	cP = m.G1
	dI = *(*int64)(unsafe.Add(a, uint32(cP)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	if l3 == aZ {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto a
	}
	if ay == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 24332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 124857
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, al+124398, b)
	a = m.M
a:
	cN = m.G1
	Fn5002(m, cN+24301, 326, cN+1555)
	a = m.M
	ah = b
	ai = 0
e:
	m.G0 = ah + 64
	return ai
b:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if ax == 0 {
		ah = o
		ai = w
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cL {
		ah = o
		ai = w
		goto e
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cM
	if cM != 0 {
		ah = o
		ai = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ah = o
	ai = w
	goto e
W:
	a5 = 0
	a6 = 327
	a7 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[45])))
	cZ = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[46])))
	c0 = m.Env.PyDict_SetItem(m, i, cY, cZ)
	a = m.M
	if c0 < a5 {
		cv = a5
		goto z
	}
	a8 = 0
	a9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	c3 = m.Env.PyDict_SetItem(m, i, c1, c2)
	a = m.M
	if c3 < a8 {
		cv = a8
		goto z
	}
	aA = 0
	Q = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	d = Fn5000(m, Q+839136, aA, c4, aA, c5, c6, c7)
	a = m.M
	if d != 0 {
		goto X
	}
	am = 0
	B = i
	J = am
	K = aA
	L = a6
	N = am
	O = am
	P = am
f:
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto A
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if N == 0 {
		af = J
		C = K
		aw = L
		ag = O
		D = P
		goto j
	}
	Z = J
	aa = K
	ab = L
	ac = N
	ad = O
	ae = P
B:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		af = Z
		C = aa
		aw = ab
		ag = ad
		D = ae
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		af = Z
		C = aa
		aw = ab
		ag = ad
		D = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	af = Z
	C = aa
	aw = ab
	ag = ad
	D = ae
j:
	if D == 0 {
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto k
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if C == 0 {
		goto l
	}
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cE {
		goto l
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cF
	if cF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	cG = m.G1
	Fn5002(m, cG+24301, aw, cG+1555)
	a = m.M
	aY = 0
	if ag == aY {
		E = af
		F = aY
		goto m
	}
	t = af
	u = aY
	v = ag
c:
	cH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cH {
		E = t
		F = u
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cI
	if cI != 0 {
		E = t
		F = u
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = t
	F = u
m:
	if E == 0 {
		o = b
		w = F
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cJ {
		o = b
		w = F
		goto b
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cK
	if cK != 0 {
		o = b
		w = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = b
	w = F
	goto b
Y:
	if x == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
n:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto W
	}
	a2 = m.G1
	Fn5002(m, a2+24301, 327, a2+1555)
	a = m.M
	o = b
	w = 0
	goto b
x:
	if l2 != 1 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1 + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	k = ak
	goto n
y:
	cQ = m.G1
	cR = Fn5104(m, l3, l1+l2<<2, b+56, b+52, l2, ay, cQ+24332)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cR < 0 {
		goto Y
	}
	if l2 != 0 {
		k = x
		goto n
	}
	if x != 0 {
		k = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 24332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 124857
	cS = m.G15
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_Format(m, cT, aj+124398, b+32)
	a = m.M
	goto a
U:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	goto y
g:
	cx = 0
	B = ar
	J = as
	K = cx
	L = at
	N = au
	O = av
	P = cx
	goto f
z:
	cw = 0
	ar = i
	as = cw
	at = a6
	au = cw
	av = cv
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	if R == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ba = 0
	c = m.Env.PyList_New(m, ba)
	a = m.M
	if c != 0 {
		goto ab
	}
	cs = 350
	ct = 0
ac:
	cu = m.G1
	Fn5002(m, cu+24301, cs, cu+1555)
	a = m.M
	t = ct
	u = ba
	v = d
	goto c
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G14
	if bb == c8 {
		goto ad
	}
	c9 = m.G13
	if bb != c9 {
		goto ae
	}
ad:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		e = k
		aB = bc
		ao = bc
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + 1
	be = 0
	e = k
	aB = be
	ao = be
C:
	aC = b + 60
	y = aB
	g = 0
af:
	if ao != 0 {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G14
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if db != dc {
		goto ah
	}
	if bg <= y {
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dd+y<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bh < 1073741824 {
		bj = bh
		aF = aD
		goto D
	}
	aG = aD
E:
	bO = y + 1
	j = aG
ai:
	if g == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bR = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[51])))
	aM = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
	dt = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ds, aM, dt)
	a = m.M
	if U == 0 {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		f = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bS + 1
	f = U
F:
	bV = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[51])))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[54])))
	dy = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dx, aN, dy)
	a = m.M
	if V == 0 {
		goto ak
	}
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		n = V
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
	n = V
G:
	dC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dD = m.G12
	if dC == dD {
		goto al
	}
	W = n
	b3 = -2147483647
	H = 0
	b4 = aC
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	X = Fn4996(m, W, b4, b3)
	a = m.M
	if H == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b7 {
		goto H
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b8
	if b8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	if X != 0 {
		goto an
	}
	q = f
	r = 0
	s = j
d:
	aV = 350
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cp {
		B = e
		J = aW
		K = q
		L = aV
		N = c
		O = d
		P = r
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq != 0 {
		B = e
		J = aW
		K = q
		L = aV
		N = c
		O = d
		P = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	B = e
	J = aW
	K = q
	L = aV
	N = c
	O = d
	P = r
	goto f
i:
	aX = 0
	Z = aX
	aa = aX
	ab = 350
	ac = c
	ad = d
	ae = aX
	goto B
I:
	ar = cr
	as = 0
	at = 350
	au = c
	av = d
	goto g
ae:
	an = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if an == 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(da)+112))
	if bf == 0 {
		cr = an
		goto I
	}
	e = an
	aB = -1
	ao = bf
	goto C
r:
	co = 0
	q = co
	r = co
	s = aU
	goto d
s:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dn = m.G12
	if dm == dn {
		goto ao
	}
	bz = -2147483647
	G = 0
	T = l
	bA = aC
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aK = Fn4996(m, T, bA, bz)
	a = m.M
	if G == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if aK == 0 {
		goto i
	}
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		cr = aK
		goto I
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(do))) = aK
	p = m.Env.PyNumber_Add(m, c, z)
	a = m.M
	if p != 0 {
		goto aq
	}
	bF = 0
	Z = bF
	aa = z
	ab = 350
	ac = c
	ad = d
	ae = bF
	goto B
ar:
	bu = 0
	if g == bu {
		goto as
	}
	aU = g
	goto r
h:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if g == 0 {
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bq = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[51])))
	aH = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	di = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aH, di)
	a = m.M
	if S == 0 {
		goto at
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		l = S
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
	l = S
	goto s
ag:
	bk = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if bk != 0 {
		bO = y
		j = bk
		goto ai
	}
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto h
	}
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = Fn5026(m, bl, df)
	a = m.M
	if dg == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bj + 1
	aG = aF
	goto E
ah:
	if bg <= y {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+16+y<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bi {
		aG = aE
		goto E
	}
	bj = bi
	aF = aE
	goto D
at:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto au
	}
	dj = m.G22
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bs, dk)
	a = m.M
	if dl == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	bt = Fn5005(m, aH)
	a = m.M
	if bt == 0 {
		goto i
	}
	l = bt
	goto s
as:
	ar = e
	as = bu
	at = 350
	au = c
	av = d
	goto g
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bv {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bv + 1
av:
	bw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bw + 1
aw:
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bz = 2
	G = aJ
	T = aI
	bA = b + 56
	goto ap
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto M
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	h = Fn5122(m, p)
	a = m.M
	if h == 0 {
		cs = 351
		ct = p
		goto ac
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dq = m.G13
	if dp != dq {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if bK <= 1073741823 {
		goto ay
	}
	t = p
	u = h
	v = d
	goto c
O:
	if 1073741823 < aL {
		t = p
		u = ap
		v = d
		goto c
	}
	bN = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bN
	if bN != 0 {
		t = p
		u = ap
		v = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = p
	u = ap
	v = d
	goto c
ax:
	bM = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if bM != 0 {
		goto az
	}
	ar = h
	as = p
	at = 351
	au = 0
	av = d
	goto g
ay:
	bL = bK + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	aL = bL
	ap = h
	goto O
az:
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = dr
	ap = bM
	goto O
aj:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aA
	}
	du = m.G22
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bT, dv)
	a = m.M
	if dw == 0 {
		aU = j
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bU = Fn5005(m, aM)
	a = m.M
	if bU == 0 {
		aU = j
		goto r
	}
	f = bU
	goto F
ak:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto P
	}
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_GivenExceptionMatches(m, bX, dA)
	a = m.M
	if dB != 0 {
		goto aB
	}
	q = f
	r = 0
	s = j
	goto d
P:
	bY = Fn5005(m, aN)
	a = m.M
	if bY != 0 {
		n = bY
		goto G
	}
	q = f
	r = 0
	s = j
	goto d
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
al:
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bZ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bZ + 1
aC:
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
aD:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	W = aO
	b3 = 2
	H = aP
	b4 = b + 56
	goto am
an:
	dE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G12
	if dE == dF {
		goto aE
	}
	I = 0
	Y = f
	cd = -2147483647
	ce = aC
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	A = Fn4996(m, Y, ce, cd)
	a = m.M
	if I == 0 {
		goto v
	}
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto R
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
S:
	cl = 0
	if A != 0 {
		goto aG
	}
	q = cl
	r = 0
	s = j
	goto d
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = b9 + 1
aH:
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ca + 1
aI:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	I = aR
	Y = aQ
	cd = 2
	ce = b + 56
	goto aF
aG:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dG <= aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aS + 1
	dH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dH+aS<<2))) = A
	aq = 0
w:
	if aq == 0 {
		y = bO
		g = j
		goto af
	}
	q = cl
	r = A
	s = j
	goto d
aJ:
	aT = m.Env.PyList_Append(m, c, A)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		aq = aT
		goto w
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cn
	if cn != 0 {
		aq = aT
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aq = aT
	goto w
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cB, b, aN, S, aO, am, aP, an, aQ, ao, aR, cC, cD, ap, aS int32
	var aq, aT, ar, aU, T, cE, cF, cG, cH, cI, aV, aW, as, at, cJ, au int32
	var av, A, B, cK, cL, cM, cN, aX, aY, f, H, aZ, cO, cP, a0, a1 int32
	var U, a2, cQ, a3, aw, a4, d, ax, a5, h, g, e, cR, cS, a6, cT int32
	var ay, a7, az, a8, a9, aA, aB, ba, bb, cU, cV, cW, bc, bd, be, bf int32
	var bg, c, I, bh, bi, cX, bj, cY, bk, cZ, c0, n, bl, bm, bn, bo int32
	var bp, c1, V, c2, W, c3, c4, i, bq, br, bs, bt, bu, bv, c5, c6 int32
	var c7, c8, k, bw, bx, by, bz, C, bA, c9, aC, X, da, db, dc, bB int32
	var j, dd, bC, de, bD, df, dg, o, dh, Y, di, dj, dk, bE, l, bF int32
	var bG, aD, dl, dm, dn, bH, do, dp, bI, bJ, bK, bL, bM, J, bN, bO int32
	var bP, bQ, bR, bS, bT, K, dq, dr, L, bU, bV, Z, bW, bX, ds, dt int32
	var p, bY, bZ, du, aE, b0, b1, b2, q, r, b3, b4, b5, b6, aa, ab int32
	var ac, ad, ae, aF, aG, aH, aI, aJ, aK, aL, s, t, u, v, w, D int32
	var x, y, z, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, N int32
	var O, P, cj, E, F, G, ck, cl, cm, cn, af, co, cp, ag, cq, cr int32
	var ah, cs, ct, Q, ai, dv, dw, dx, aj, cu, cv, ak, cw, cx, al, cy int32
	var cz, cA, R int32
	var dy, dz int64
	_, _ = cG, dx
	aM = 0
	cB = m.G0
	b = cB - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aN = m.G1
	dy = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	if l3 == aM {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto x
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 22694
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 27538
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+124398, b)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak == 0 {
		goto k
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto k
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto l
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	cA = m.G1
	Fn5180(m, cA+22626, 494, cA+3137)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cu {
		goto d
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cv
	if cv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai + 22694
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai + 27538
	dv = m.G15
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ai+124398, b+32)
	a = m.M
	goto c
V:
	Q = B + 2
	goto b
W:
	Q = B + 3
	goto b
X:
	Q = l2 + at
	goto b
f:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cO = m.G14
	if aZ == cO {
		goto Y
	}
	cP = m.G13
	if aZ != cP {
		goto Z
	}
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a0 {
		a1 = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a0 + 1
	a1 = 0
aa:
	a4 = 0
	d = H
	ax = a1
ab:
	a5 = 0
	h = a4
	g = a5
	e = a5
g:
	if ax != 0 {
		goto ac
	}
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G14
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cR != cS {
		goto ad
	}
	if a6 <= h {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(cT+h<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if a7 < 1073741824 {
		a9 = a7
		aA = ay
		goto A
	}
	aB = ay
B:
	c = aB
	I = h + 1
ae:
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
	cX = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[57])))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bk == 0 {
		goto af
	}
	cZ = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, f, bj)
	a = m.M
	n = cZ
ag:
	bl = 499
	if n == 0 {
		b6 = bl
		goto C
	}
	bm = 0
	bn = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	if bn < bm {
		b3 = n
		b4 = bl
		b5 = bm
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	c1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[57])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bn != 1 {
		goto ah
	}
	if W == 0 {
		goto ai
	}
	c3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	i = c3
aj:
	bq = 0
	br = 503
	if i != 0 {
		goto ak
	}
	aF = 0
	aG = c
	aH = d
	aI = e
	aJ = br
	aK = bq
F:
	aL = 0
	s = aF
	t = aL
	u = aL
	v = aL
	w = aG
	D = aH
	x = aI
	y = aJ
	z = aK
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto G
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if s == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if t == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if v == 0 {
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto r
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if z == 0 {
		N = w
		O = x
		P = y
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		N = w
		O = x
		P = y
		goto i
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		N = w
		O = x
		P = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	N = w
	O = x
	P = y
i:
	cj = m.G1
	Fn5180(m, cj+22626, P, cj+3137)
	a = m.M
	E = 0
	F = N
	G = O
H:
	if F == 0 {
		goto s
	}
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto s
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	if G == 0 {
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cm {
		goto t
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cn
	if cn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		R = E
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		R = E
		goto e
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		R = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = E
	goto e
I:
	aV = 3
	aW = l2 & aV
	if aW == aV {
		av = l2
		goto al
	}
	as = b + 56 + l2<<2
	at = 0
am:
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if cJ == 0 {
		goto X
	}
	au = at + 1
	if aW^au != 3 {
		as = as + 4
		at = au
		goto am
	}
	av = l2 + au
al:
	if uint32(l2) < 3 {
		goto f
	}
	A = b + 56 + av<<2
	B = av
an:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if cK == 0 {
		Q = B
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cL != 0 {
		goto ao
	}
	Q = B + 1
	goto b
S:
	cH = m.G1
	cI = Fn5221(m, l3, aO, b+80, b+56, l2, S, cH+22694)
	a = m.M
	if cI < 0 {
		goto c
	}
	goto I
x:
	if l2 != 3 {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aU + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	goto f
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	cC = m.G1
	cD = Fn5221(m, l3, aO, b+80, b+56, l2, S, cC+22694)
	a = m.M
	if cD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto I
z:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto y
T:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto z
ao:
	cM = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cM == 0 {
		goto V
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cN == 0 {
		goto W
	}
	aX = B + 4
	if aX != 3 {
		A = A + 16
		B = aX
		goto an
	}
	goto f
j:
	aF = aa
	aG = ab
	aH = ac
	aI = ad
	aJ = ae
	aK = 0
	goto F
Z:
	U = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if U == 0 {
		a2 = 0
		N = a2
		O = a2
		P = 498
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cQ)+112))
	if a3 != 0 {
		a4 = -1
		d = U
		ax = a3
		goto ab
	}
	aw = 0
	aa = aw
	ab = aw
	ac = U
	ad = aw
	ae = 498
	goto j
C:
	aa = 0
	ab = c
	ac = d
	ad = e
	ae = b6
	goto j
D:
	aF = b3
	aG = c
	aH = d
	aI = e
	aJ = b4
	aK = b5
	goto F
a:
	aa = q
	ab = c
	ac = d
	ad = k
	ae = r
	goto j
av:
	b2 = 0
	s = C
	t = b2
	u = j
	v = o
	w = c
	D = d
	x = k
	y = 507
	z = b2
	goto n
h:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	be = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bf {
		E = be
		F = g
		G = e
		goto H
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf + 1
	E = bg
	F = g
	G = e
	goto H
ac:
	ba = m.T0[ax].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ba != 0 {
		c = ba
		I = h
		goto ae
	}
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto h
	}
	cU = m.G25
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = Fn5237(m, bb, cV)
	a = m.M
	if cW != 0 {
		goto aw
	}
	aa = 0
	ab = g
	ac = d
	ad = e
	ae = 498
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
	aB = aA
	goto B
ad:
	if a6 <= h {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		aB = az
		goto B
	}
	a9 = a8
	aA = az
	goto A
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
af:
	c0 = m.Env.PyObject_GetAttr(m, f, bj)
	a = m.M
	n = c0
	goto ag
K:
	goto av
ah:
	if W == 0 {
		goto ax
	}
	ds = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	p = ds
ay:
	bY = 510
	if p == 0 {
		b6 = bY
		goto C
	}
	bZ = 0
	du = m.Env.PyObject_SetItem(m, p, c, aY)
	a = m.M
	if bZ <= du {
		goto az
	}
	aE = 0
	s = bZ
	t = p
	u = aE
	v = aE
	w = c
	D = d
	x = e
	y = bY
	z = aE
	goto n
ai:
	c4 = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	i = c4
	goto aj
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+52))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if bu == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto L
	}
	c5 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, c)
	a = m.M
	k = c5
M:
	if k == 0 {
		b3 = i
		b4 = br
		b5 = bq
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if e == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		goto w
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	C = 0
	bA = Fn5240(m, k, aY)
	a = m.M
	if C <= bA {
		goto aA
	}
	q = C
	r = 504
	goto a
L:
	if bt == 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if c6 != 0 {
		c7 = Fn5235(m, i, c)
		a = m.M
		k = c7
		goto M
	}
aB:
	c8 = Fn5236(m, i, c)
	a = m.M
	k = c8
	goto M
aA:
	if bA == 0 {
		h = I
		g = c
		e = k
		goto g
	}
	c9 = m.G1
	aC = 506
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X == 0 {
		q = C
		r = aC
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = m.G27
	if db == dc {
		j = X
		goto aC
	}
	bB = Fn5222(m, X, da)
	a = m.M
	if bB == 0 {
		q = C
		r = aC
		goto a
	}
	j = bB
aC:
	dd = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[59])))
	de = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(de)+72))
	if bD == 0 {
		goto aD
	}
	df = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, f, bC)
	a = m.M
	o = df
aE:
	if o != 0 {
		goto aF
	}
	bN = 507
	bO = 0
aG:
	bP = 0
	s = C
	t = bP
	u = j
	v = bP
	w = c
	D = d
	x = k
	y = bN
	z = bO
	goto n
aD:
	dg = m.Env.PyObject_GetAttr(m, f, bC)
	a = m.M
	o = dg
	goto aE
aH:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dq = m.G15
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	L = Fn5183(m, dr, b+76, -2147483647)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	Z = 505
	if L == 0 {
		q = K
		r = Z
		goto a
	}
	Fn5231(m, L)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bW {
		q = K
		r = Z
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bX
	if bX != 0 {
		q = K
		r = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	q = K
	r = Z
	goto a
aF:
	dh = m.G1
	Y = m.Env.PyObject_Repr(m, o)
	a = m.M
	if Y == 0 {
		goto K
	}
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	dj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dk = m.G27
	if dj == dk {
		l = Y
		goto aI
	}
	bE = Fn5222(m, Y, di)
	a = m.M
	if bE == 0 {
		goto K
	}
	l = bE
aI:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bF {
		goto R
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bG
	if bG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	aD = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	do = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = 25
	bK = 31
	bL = 2
	bM = 7
	J = Fn5259(m, b+80, 5, do+dp+52, bI<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bI)>>(uint(bL)%32))&bM|(bH<<(uint(bJ)%32)>>(uint(bK)%32)+int32(uint32(bH)>>(uint(bL)%32))&bM))
	a = m.M
	if J != 0 {
		goto aH
	}
	bN = aC
	bO = l
	goto aG
ax:
	dt = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	p = dt
	goto ay
az:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		h = I
		g = c
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		h = I
		g = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = I
	g = c
	goto g
}
func Fn5373(m *base.Module) int32 {
	a := m.M
	var ag, b, D, d, r, ah, ai, aj, ak, al, E, t, am, an, ao, ap int32
	var F, u, aq, ar, as, at, G, v, au, av, aw, ax, H, w, ay, az int32
	var aA, aB, I, s, aC, aD, aE, aF, aG, J, g, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, K, j, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, L, n, a4, a5, a6, a7, a8, a9, ba, N, k, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, O, o, bk, bl, bm, bn, bo, bp int32
	var bq, P, p, br, A, bs, bt, bu, bv, bw, Q, c, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, R, b8, b9, ca, cb, cc, S, f, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, T, h, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, U, e, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, V int32
	var i, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, W int32
	var x, df, dg, dh, di, X, y, dj, dk, dl, dm, Y, q, dn, do, dp int32
	var dq, dr, ds, Z, l, dt, du, dv, dw, dx, dy, dz, aa, ab, ac, B int32
	var ad, C, ae, af, z int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW int64
	ag = m.G0
	b = ag - 352
	m.G0 = b
	D = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		z = D
		goto b
	}
	r = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	dA = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	aj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	E = Fn5392(m, b+168, b+176, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	dB = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	an = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	ao = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	F = Fn5392(m, b+160, b+176, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[74]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	dC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	G = Fn5392(m, b+152, b+176, ar, as, at, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[76]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	dD = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	H = Fn5392(m, b+144, b+176, av, aw, ax, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80]))) = H
	if H == 0 {
		goto a
	}
	w = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	dE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[66])))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[83])))
	I = Fn5392(m, b+136, b+176, az, aA, aB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84]))) = I
	if I == 0 {
		goto a
	}
	s = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	dF = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	aF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	J = Fn5392(m, b+128, b+176, aE, aF, aG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[90]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aR
	dG = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	K = Fn5392(m, b+120, b+176, aS, aT, aU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = K
	if K == 0 {
		goto a
	}
	j = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	dH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	L = Fn5392(m, b+112, b+176, a1, a2, a3, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114]))) = L
	if L == 0 {
		goto a
	}
	n = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a7
	dI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	N = Fn5392(m, b+104, b+176, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bg
	dJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	O = Fn5392(m, b+96, b+176, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bn
	dK = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	P = Fn5392(m, b+88, b+176, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135]))) = P
	if P == 0 {
		goto a
	}
	p = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = br
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	dL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	Q = Fn5392(m, b+80, b+176, bu, bv, bw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142]))) = Q
	if Q == 0 {
		goto a
	}
	c = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bR
	dM = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = dM
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = b7
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	dN = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	S = Fn5392(m, b+72, b+176, cc, cb, ca, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = S
	if S == 0 {
		goto a
	}
	f = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cp
	dO = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	T = Fn5392(m, b+64, b+176, cq, cr, cs, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = T
	if T == 0 {
		goto a
	}
	h = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cD
	dP = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dP
	cE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	cF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	U = Fn5392(m, b+56, b+176, cE, cF, cG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	dQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	V = Fn5392(m, b+48, b+176, cY, cZ, c0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = V
	if V == 0 {
		goto a
	}
	i = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = da
	db = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = db
	dR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	W = Fn5392(m, b+40, b+176, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = df
	dS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	dh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	di = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	X = Fn5392(m, b+32, b+176, dg, dh, di, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	dT = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dT
	dk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	dl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[216])))
	dm = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[217])))
	Y = Fn5392(m, b+24, b+176, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218]))) = Y
	if Y == 0 {
		goto a
	}
	q = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dp
	dU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dU
	dq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66])))
	dr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[223])))
	ds = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[224])))
	Z = Fn5392(m, b+16, b+176, dq, dr, ds, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[225]))) = Z
	if Z == 0 {
		goto a
	}
	l = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dt
	dV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dV
	du = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dw
	dW = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	dx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[230])))
	dz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[231])))
	aa = Fn5392(m, b+8, b+176, dx, dy, dz, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	z = B
b:
	m.G0 = b + 352
	return z
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		z = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		z = C
		goto b
	}
	af = C
	goto c
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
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
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 45222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124398, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn5680(m, bI+45160, 650, bI+3791)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 45222
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 27538
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+124398, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 44910
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+62460, b)
	a = m.M
	n = 0
	o = 651
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn5630(m, R)
	a = m.M
	Fn5630(m, V)
	a = m.M
	Fn5630(m, Q)
	a = m.M
	Fn5630(m, T)
	a = m.M
	Fn5630(m, S)
	a = m.M
	by = m.G1
	Fn5680(m, by+45160, U, by+3791)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn5882(m, l3, az, b+112, b+96, l2, F, bQ+45222)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn5882(m, l3, az, b+112, b+96, l2, F, bL+45222)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 652
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[235])))
	e = Fn5661(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn5891(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 653
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G18
	if h == cW {
		goto v
	}
	cX = m.G17
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G18
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[240])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 655
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[241])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 44910
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+62460, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 653
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G27
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G27
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G27
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G26
	if aj == cb {
		cc = m.G26
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G10
	if aj == cf {
		cg = m.G10
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[242])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 653
	goto x
al:
	co = m.G26
	if ak != co {
		goto ar
	}
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G10
	if ak == cs {
		ct = m.G10
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[242])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G26
	if J != cB {
		goto as
	}
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 653
	goto x
as:
	cF = m.G10
	if J == cF {
		cG = m.G10
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[242])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G10
	if ap == cT {
		goto j
	}
	cU = m.G26
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G27
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G27
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 657
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G12
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn5667(m, B, bq, br)
	a = m.M
	Fn5630(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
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
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn5715(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn6002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b4, b, au, b5, A, av, S, aw, T, ax, b6, b7, U, ay, V, az int32
	var B, b8, b9, ca, cb, cc, aA, W, X, aB, cd, aC, aD, Y, n, o int32
	var ce, cf, cg, ch, aE, Z, aF, ci, cj, ck, aG, cl, aa, cm, s, aH int32
	var aI, cn, co, cp, ab, cq, ac, cr, t, aJ, aK, cs, ct, cu, aL, e int32
	var cv, aM, cw, aN, cx, cy, ad, aO, aP, ae, cz, cA, af, u, aQ, aR int32
	var ag, ah, ai, aS, aT, g, C, D, cB, aU, aV, aW, aj, aX, aY, j int32
	var cC, aZ, cD, a0, cE, cF, c, a1, a2, a3, cG, E, cH, cI, cJ, a4 int32
	var cK, cL, k, ak, a5, a6, a7, a8, cM, al, cN, F, a9, ba, cO, cP int32
	var cQ, bb, cR, cS, am, an, bc, bd, be, bf, bg, v, p, bh, cT, G int32
	var bi, bj, bk, bl, ao, bm, bn, bo, bp, bq, br, bs, cU, ap, cV, w int32
	var bt, bu, cW, cX, cY, aq, H, cZ, bv, c0, bw, c1, c2, f, bx, ar int32
	var by, bz, c3, c4, as, at, bA, bB, bC, bD, x, bE, bF, q, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, I, J, K, L, bO, bP, h, l, i, bQ int32
	var bR, bS, bT, d, bU, r, N, bV, bW, O, bX, bY, y, P, c5, c6 int32
	var c7, Q, bZ, b0, R, b1, b2, b3, z int32
	var c8 int64
	_, _ = ca, c7
	b4 = m.G0
	b = b4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	c8 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == 0 {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto r
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 82786
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, B+124398, b)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	b3 = m.G1
	Fn5680(m, b3+82735, 778, b3+3791)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b0
	if b0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 82786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27538
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, P+124398, b+32)
	a = m.M
	goto c
P:
	y = n + 2
	goto b
Q:
	y = n + 3
	goto b
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[245])))
	if cj < aF {
		goto R
	}
	cl = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[246])))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cm)
	a = m.M
	if s == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
U:
	cC = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[247])))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a0 == 0 {
		goto V
	}
	cE = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	c = cE
W:
	a1 = 780
	if c == 0 {
		I = a1
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	cG = m.G1
	E = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if E != 0 {
		goto X
	}
	bM = 0
	bN = 781
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h = bM
	l = c
	i = bN
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if h == 0 {
		d = i
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		d = i
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = i
a:
	bU = m.G1
	Fn5680(m, bU+82735, d, bU+3791)
	a = m.M
	r = 0
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		z = r
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		z = r
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		z = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	z = r
	goto e
v:
	aA = (2 - l2) & 3
	if aA == 0 {
		Y = l2
		goto Z
	}
	W = l2
	X = b + 56 + l2<<2
	aB = aA
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	if cd == 0 {
		y = W
		goto b
	}
	aC = W + 1
	aD = aB + -1
	if aD != 0 {
		W = aC
		X = X + 4
		aB = aD
		goto aa
	}
	Y = aC
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Y
	o = b + 56 + Y<<2
ab:
	ce = *(*int32)(unsafe.Add(a, uint32(o)))
	if ce == 0 {
		y = n
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cf != 0 {
		goto ac
	}
	y = n + 1
	goto b
M:
	cb = m.G1
	cc = Fn5882(m, l3, av, b+64, b+56, l2, A, cb+82786)
	a = m.M
	if cc < 0 {
		goto c
	}
	goto v
q:
	if l2 != 2 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	b6 = m.G1
	b7 = Fn5882(m, l3, av, b+64, b+56, l2, A, b6+82786)
	a = m.M
	if b7 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto r
ac:
	cg = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cg == 0 {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ch == 0 {
		goto Q
	}
	aE = n + 4
	if aE != 2 {
		n = aE
		o = o + 16
		goto ab
	}
	goto f
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	if J == 0 {
		d = K
		goto a
	}
	h = 0
	l = J
	i = K
	goto h
R:
	cq = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[248])))
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, aG, ac, cr)
	a = m.M
	if t == 0 {
		goto ah
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		e = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	e = t
w:
	cv = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[249])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aN == 0 {
		goto ai
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	ad = cx
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	if ad != 0 {
		goto ak
	}
	h = 0
	l = e
	i = 788
	goto h
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto x
	}
	cn = m.G22
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_GivenExceptionMatches(m, aI, co)
	a = m.M
	if cp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 780
	goto a
x:
	ab = Fn5683(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	if ab != 0 {
		j = ab
		goto U
	}
	d = 780
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	J = 0
	K = 788
	goto k
ah:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aK, ct)
	a = m.M
	if cu == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn5683(m, ac)
	a = m.M
	if aL == 0 {
		goto y
	}
	e = aL
	goto w
ai:
	cy = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	ad = cy
	goto aj
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cA = m.G12
	if cz == cA {
		goto an
	}
	g = 0
	C = -2147483647
	D = b + 68
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = Fn5667(m, cB, D, C)
	a = m.M
	if g == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if aU != 0 {
		r = aU
		goto u
	}
	d = 788
	goto a
an:
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ah = 2
	ai = b + 64
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		g = u
		C = ah
		D = ai
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT
	if aT != 0 {
		g = u
		C = ah
		D = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = u
	C = ah
	D = ai
	goto m
V:
	cF = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	c = cF
	goto W
g:
	J = 0
	K = I
	goto k
X:
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[242])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cJ = m.G27
	if cI != cJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
ar:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[250])))
	k = Fn6004(m, b+76, cL)
	a = m.M
	if k != 0 {
		goto as
	}
	J = c
	K = 781
	goto k
aq:
	a4 = Fn6003(m, E, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 != 0 {
		goto ar
	}
	h = 0
	l = c
	i = 781
	goto h
as:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[245])))
	al = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[251])))
	cN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cM, al, cN)
	a = m.M
	if F == a7 {
		goto at
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a9 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
av:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G12
	if cR == cS {
		goto aw
	}
	bg = b + 68
	v = c
	p = 0
	bh = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	cT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cT
	G = Fn5667(m, v, bg, bh)
	a = m.M
	if p == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if G == 0 {
		I = a1
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bs = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[245])))
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[248])))
	cV = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cU, ap, cV)
	a = m.M
	if w == 0 {
		goto ay
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bt + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	H = w
aA:
	cZ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[252])))
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bw == 0 {
		goto aB
	}
	c1 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, H, bv)
	a = m.M
	f = c1
aC:
	bx = 787
	if f == 0 {
		I = bx
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c4 = m.G12
	if c3 == c4 {
		goto aD
	}
	x = f
	bE = -2147483648
	bF = b + 68
	q = 0
aE:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bH = Fn5667(m, x, bF, bE)
	a = m.M
	if q == bG {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bH == 0 {
		I = bx
		goto g
	}
	r = bH
	goto u
at:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cO = m.G22
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, ba, cP)
	a = m.M
	if cQ != 0 {
		goto aF
	}
	bM = k
	bN = 785
	goto Y
I:
	bb = Fn5683(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	if bb != 0 {
		goto av
	}
	h = k
	l = c
	i = 785
	goto h
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aw:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bc + 1
aG:
	bd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bd + 1
aH:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bg = b + 64
	v = am
	p = an
	bh = 3
	goto ax
ay:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto K
	}
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, bu, cX)
	a = m.M
	if cY != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	d = 787
	goto a
K:
	aq = Fn5683(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	if aq != 0 {
		H = aq
		goto aA
	}
	d = 787
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aB:
	c2 = m.Env.PyObject_GetAttr(m, H, bv)
	a = m.M
	f = c2
	goto aC
aD:
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bA + 1
aJ:
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bB + 1
aK:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	x = as
	bE = 1
	bF = b + 64
	q = at
	goto aE
}
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bE, b, ai, bF, H, aj, T, ak, U, al, bG, bH, V, am, W, an int32
	var I, bI, bJ, bK, bL, bM, ao, X, Y, ap, bN, aq, ar, Z, r, s int32
	var bO, bP, bQ, bR, as, h, c, at, bS, bT, au, bU, bV, bW, e, bX int32
	var y, bY, bZ, aa, b0, b1, b2, av, j, b3, b4, b5, b6, b7, ab, aw int32
	var ax, b8, z, ay, az, aA, b9, ca, aB, cb, aC, cc, cd, d, ce, aD int32
	var cf, aE, cg, ch, k, ci, aF, cj, aG, ck, cl, g, aH, aI, aJ, cm int32
	var cn, aK, t, aL, ac, aM, aN, aO, co, ad, cp, aP, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, J, cB, aQ, cC, aR, cD, cE, f, cF int32
	var A, cG, cH, ae, cI, cJ, cK, aS, l, cL, cM, cN, cO, cP, af, aT int32
	var aU, cQ, B, aV, aW, aX, aY, cR, cS, aZ, cT, cU, cV, u, cW, cX int32
	var a0, a1, a2, a3, a4, a5, i, a6, cY, cZ, c0, a7, C, K, a8, c1 int32
	var c2, D, a9, ba, bb, c3, bc, c4, bd, c5, be, c6, bf, c7, bg, bh int32
	var bi, c8, n, o, bj, ag, bk, L, bl, bm, bn, N, E, v, ah, bo int32
	var bp, bq, br, w, x, bs, bt, q, bu, p, O, bv, bw, P, bx, by int32
	var F, Q, c9, da, db, R, bz, bA, S, bB, bC, bD, G int32
	var dc int64
	_, _ = bK, db
	bE = m.G0
	b = bE - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ai = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bF
	dc = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dc
	if l3 == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto t
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto u
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 27538
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, I+124398, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
n:
	bD = m.G1
	Fn7079(m, bD+81852, 103, bD+3565)
	a = m.M
	G = 0
g:
	m.G0 = b + 96
	return G
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 82053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Q+124398, b+32)
	a = m.M
	goto e
Q:
	F = r + 2
	goto c
R:
	F = r + 3
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G16
	bT = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[255])))
	if at == bS {
		goto S
	}
	bU = m.G35
	if at != bU {
		goto T
	}
S:
	bV = Fn7132(m, c, au)
	a = m.M
	e = bV
U:
	if e != 0 {
		goto V
	}
	q = 115
b:
	bu = m.G1
	Fn7079(m, bu+81852, q, bu+3565)
	a = m.M
	p = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		G = p
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bx {
		G = p
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = by
	if by != 0 {
		G = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = p
	goto g
v:
	ao = (2 - l2) & 3
	if ao == 0 {
		Z = l2
		goto W
	}
	X = l2
	Y = b + 64 + l2<<2
	ap = ao
X:
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bN == 0 {
		F = X
		goto c
	}
	aq = X + 1
	ar = ap + -1
	if ar != 0 {
		X = aq
		Y = Y + 4
		ap = ar
		goto X
	}
	Z = aq
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = Z
	s = b + 64 + Z<<2
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if bO == 0 {
		F = r
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bP != 0 {
		goto Z
	}
	F = r + 1
	goto c
N:
	bL = m.G1
	bM = Fn7124(m, l3, aj, b+80, b+64, l2, H, bL+82053)
	a = m.M
	if bM < 0 {
		goto e
	}
	goto v
t:
	if l2 != 2 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	goto h
u:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bG = m.G1
	bH = Fn7124(m, l3, aj, b+80, b+64, l2, H, bG+82053)
	a = m.M
	if bH < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
O:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto u
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bQ == 0 {
		goto Q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bR == 0 {
		goto R
	}
	as = r + 4
	if as != 2 {
		r = as
		s = s + 16
		goto Y
	}
	goto h
T:
	bW = m.Env.PyObject_GetItem(m, c, au)
	a = m.M
	e = bW
	goto U
V:
	bX = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[256])))
	bY = m.G5
	if y != bY {
		goto ae
	}
	bZ = m.G5
	if e != bZ {
		goto i
	}
	z = 1
j:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G35
	ca = m.G16
	aB = base.B2i32(aA == ca) | base.B2i32(aA == b9)
	if z == 0 {
		goto af
	}
	cb = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[257])))
	if aB == 0 {
		goto ag
	}
	cc = Fn7132(m, c, aC)
	a = m.M
	d = cc
ah:
	if d != 0 {
		goto ai
	}
	q = 116
	goto b
k:
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		q = x
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		q = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = x
	goto b
aj:
	b8 = m.Env.PyUnicode_Equal(m, e, y)
	a = m.M
	z = base.B2i32(b8 != 0)
	goto j
i:
	av = 115
	j = m.Env.PyObject_RichCompare(m, e, y, int32(2))
	a = m.M
	if j == 0 {
		w = e
		x = av
		goto k
	}
	b3 = m.G18
	if j == b3 {
		goto x
	}
	b4 = m.G17
	if j == b4 {
		goto x
	}
	b5 = m.G5
	if j != b5 {
		goto ak
	}
x:
	b6 = m.G18
	ab = base.B2i32(j == b6)
al:
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if 0 <= ab {
		z = ab
		goto j
	}
	w = e
	x = av
	goto k
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = m.G10
	if aa == b0 {
		goto i
	}
	b1 = m.G26
	if aa != b1 {
		goto am
	}
	if e != y {
		goto i
	}
	z = 1
	goto j
am:
	b2 = m.G27
	if aa != b2 {
		goto i
	}
	if e != y {
		goto aj
	}
	z = 1
	goto j
ak:
	b7 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	ab = b7
	goto al
p:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if v == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	p = ah
	goto d
A:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	bn = m.G1
	Fn7079(m, bn+81852, bk, bn+3565)
	a = m.M
	N = 0
	if ag == N {
		p = N
		goto d
	}
	E = ag
	v = N
	ah = N
	goto p
a:
	bj = m.G1
	Fn7079(m, bj+81852, n, bj+3565)
	a = m.M
	E = d
	v = o
	ah = 0
	goto p
r:
	a6 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	C = Fn7133(m, b+80, c0+100, a7<<25>>31+int32(uint32(a7)>>2)&7)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if C == 0 {
		goto an
	}
	if 1073741823 < K {
		goto C
	}
	a8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	c1 = m.G66
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	D = Fn7078(m, c2, b+76, -2147483647)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	bb = 119
	c3 = m.G5
	if D == 0 {
		n = bb
		o = c3
		goto a
	}
	Fn7134(m, D)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	c4 = m.G5
	if 1073741823 < bc {
		n = bb
		o = c4
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	c5 = m.G5
	be = 119
	if bd == 0 {
		bh = be
		bi = D
		goto E
	}
	n = be
	o = c5
	goto a
F:
	E = d
	v = t
	ah = t
	goto p
af:
	cC = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[255])))
	if aB == 0 {
		goto ao
	}
	cD = Fn7132(m, c, aR)
	a = m.M
	f = cD
ap:
	if f != 0 {
		goto aq
	}
	q = 124
	goto b
ag:
	cd = m.Env.PyObject_GetItem(m, c, aC)
	a = m.M
	d = cd
	goto ah
ai:
	ce = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[260])))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aE == 0 {
		goto ar
	}
	cg = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, h, aD)
	a = m.M
	k = cg
as:
	if k != 0 {
		goto at
	}
	n = 117
	o = 0
	goto a
ar:
	ch = m.Env.PyObject_GetAttr(m, h, aD)
	a = m.M
	k = ch
	goto as
at:
	ci = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[261])))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aG == 0 {
		goto au
	}
	ck = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, k, aF)
	a = m.M
	g = ck
av:
	if g != 0 {
		goto aw
	}
	ag = d
	bk = 117
	L = k
	goto A
au:
	cl = m.Env.PyObject_GetAttr(m, k, aF)
	a = m.M
	g = cl
	goto av
aw:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto G
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aK = 0
	t = m.Env.PyObject_VectorcallMethod(m, cn, b+80, int32(-2147483646), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto s
	}
	ac = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		aN = ac
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM
ay:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if t == 0 {
		n = 117
		o = aK
		goto a
	}
	co = m.G5
	if t != co {
		goto az
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G27
	if ad != cp {
		goto aA
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		i = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
	i = d
	goto r
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	goto F
aA:
	cq = m.G26
	if ad != cq {
		goto aB
	}
	cr = m.G26
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = ct
H:
	cB = m.G5
	if J != 0 {
		i = J
		goto r
	}
	n = 120
	o = cB
	goto a
aB:
	cu = m.G10
	if ad == cu {
		cv = m.G10
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		J = cx
		goto H
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[263])))
	cA = m.Env.PyObject_Format(m, d, cz)
	a = m.M
	J = cA
	goto H
ao:
	cE = m.Env.PyObject_GetItem(m, c, aR)
	a = m.M
	f = cE
	goto ap
aq:
	cF = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[264])))
	cG = m.G5
	if A != cG {
		goto aC
	}
	cH = m.G5
	if f != cH {
		goto l
	}
	B = 1
m:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto I
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if B == 0 {
		goto aD
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX + 1
aE:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G16
	cS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[265])))
	if aY == cR {
		goto aF
	}
	cT = m.G35
	if aY != cT {
		goto aG
	}
aF:
	cU = Fn7132(m, c, aZ)
	a = m.M
	u = cU
aH:
	if u != 0 {
		goto aI
	}
	ag = 0
	bk = 125
	L = h
	goto A
aJ:
	cQ = m.Env.PyUnicode_Equal(m, f, A)
	a = m.M
	B = base.B2i32(cQ != 0)
	goto m
l:
	aS = 124
	l = m.Env.PyObject_RichCompare(m, f, A, int32(2))
	a = m.M
	if l == 0 {
		w = f
		x = aS
		goto k
	}
	cL = m.G18
	if l == cL {
		goto J
	}
	cM = m.G17
	if l == cM {
		goto J
	}
	cN = m.G5
	if l != cN {
		goto aK
	}
J:
	cO = m.G18
	af = base.B2i32(l == cO)
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if af < 0 {
		w = f
		x = aS
		goto k
	}
	B = af
	goto m
aC:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = m.G10
	if ae == cI {
		goto l
	}
	cJ = m.G26
	if ae != cJ {
		goto aM
	}
	if f != A {
		goto l
	}
	B = 1
	goto m
aM:
	cK = m.G27
	if ae != cK {
		goto l
	}
	if f != A {
		goto aJ
	}
	B = 1
	goto m
aK:
	cP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	af = cP
	goto aL
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		p = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
	p = c
	goto d
aG:
	cV = m.Env.PyObject_GetItem(m, c, aZ)
	a = m.M
	u = cV
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	a0 = m.Env.PyObject_VectorcallMethod(m, cX, b+80, int32(-2147483646), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto L
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto M
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	if a0 != 0 {
		p = a0
		goto d
	}
	q = 125
	goto b
E:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c8 = m.G5
	n = bh
	o = c8
	goto a
an:
	c6 = m.G5
	if !(K <= 1073741823) {
		n = 120
		o = c6
		goto a
	}
	bf = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	c7 = m.G5
	bg = 120
	if bf != 0 {
		n = bg
		o = c7
		goto a
	}
	bh = bg
	bi = i
	goto E
}
func Fn7434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cP, b, aO, cQ, X, aP, am, aQ, an, aR, ao, cR, cS, ap, aS, aq int32
	var aT, Y, cT, cU, cV, ar, cW, cX, aU, as, at, aV, cY, aW, aX, au int32
	var F, G, cZ, c0, c1, c2, aY, aZ, c3, c4, c5, av, c6, K, a0, a1 int32
	var c7, c8, c9, a2, i, a3, da, aw, db, L, a4, a5, dc, dd, de, a6 int32
	var n, df, dg, ax, ay, a7, a8, a9, ba, bb, v, bc, o, dh, w, bd int32
	var g, be, bf, bg, bh, bi, bj, bk, bl, bm, di, dj, bn, bo, bp, bq int32
	var Z, br, dk, bs, dl, aa, az, ab, ac, bt, ad, c, N, bu, x, e int32
	var f, dm, dn, bv, do, aA, bw, aB, bx, aC, by, aD, bz, bA, dp, dq int32
	var dr, bB, bC, bD, bE, bF, bG, bH, d, bI, ds, dt, bJ, bK, ae, bL int32
	var du, bM, aE, bN, bO, O, dv, dw, dx, dy, bP, bQ, dz, dA, dB, af int32
	var bR, aF, bS, bT, aG, bU, P, Q, bV, bW, h, bX, bY, dC, aH, p int32
	var R, dD, dE, bZ, b0, b1, b2, b3, j, k, b4, b5, b6, b7, dF, b8 int32
	var dG, b9, dH, ca, dI, dJ, y, cb, cc, cd, ce, cf, ag, cg, ch, ci int32
	var cj, ck, cl, dK, cm, cn, dL, dM, dN, q, z, A, B, co, cp, cq int32
	var aI, aJ, aK, cr, r, s, C, t, u, cs, ct, cu, cv, cw, cx, S int32
	var T, cy, cz, cA, cB, aL, aM, aN, H, I, J, cC, cD, D, l, E int32
	var cE, cF, ah, cG, cH, ai, cI, cJ, U, aj, dO, dP, dQ, ak, cK, cL int32
	var al, cM, cN, cO, V, W int32
	var dR int64
	_, _, _, _, _ = cV, dy, dB, dN, dQ
	cP = m.G0
	b = cP - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aO = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	dR = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto e
	}
	if X == 0 {
		goto w
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto x
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 52116
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 27538
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, Y+124398, b+48)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if al == 0 {
		goto k
	}
	cM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cM {
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cN
	if cN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cO = m.G1
	Fn7328(m, cO+52090, 358, cO+2057)
	a = m.M
	V = 0
	W = b
g:
	m.G0 = W + 128
	return V
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak == 0 {
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cK {
		goto f
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL
	if cL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 52116
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 27538
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+124398, b+80)
	a = m.M
	goto e
aa:
	U = F + 2
	goto b
ab:
	U = F + 3
	goto b
h:
	aZ = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[269])))
	av = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[270])))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c5, av, c6)
	a = m.M
	if K == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		i = K
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	i = K
y:
	a3 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[269])))
	aw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[271])))
	db = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, da, aw, db)
	a = m.M
	if L == 0 {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		n = L
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a4 + 1
	n = L
z:
	df = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = m.G12
	if df == dg {
		goto ae
	}
	bb = b + 112 | 4
	v = i
	bc = -2147483646
	o = 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dh = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[272])))
	if w == 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bd {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bd + 1
ah:
	g = m.Env.PyObject_Vectorcall(m, v, bb, bc, w)
	a = m.M
	if o == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	if g == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	di = m.G14
	if bm == di {
		goto ai
	}
	dj = m.G13
	if bm != dj {
		goto aj
	}
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn <= 1073741823 {
		goto ak
	}
	ad = 0
	c = g
	N = 0
n:
	bu = 0
	x = ad
	e = bu
	f = bu
al:
	if N != 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = m.G14
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dm != dn {
		goto an
	}
	if bv <= x {
		goto i
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(do+x<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bw < 1073741824 {
		aC = aA
		by = bw
		goto D
	}
	aD = aA
E:
	bH = x + 1
	d = aD
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = m.G13
	if bI == ds {
		goto ap
	}
	dt = m.G14
	if bI != dt {
		goto aq
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bJ != 2 {
		O = bJ
		goto F
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		bM = bK
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL + 1
	du = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = du
ar:
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bN <= 1073741823 {
		bT = ae
		aG = aE
		bU = bN
		goto G
	}
	P = ae
	Q = aE
H:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		j = P
		k = Q
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW == 0 {
		b1 = P
		b2 = d
		b3 = Q
		goto I
	}
	j = P
	k = Q
j:
	if e == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if j == k {
		x = bH
		e = j
		f = k
		goto al
	}
	dF = m.G17
	b8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < b8 {
		goto as
	}
	dG = m.G17
	*(*int32)(unsafe.Add(a, uint32(dG))) = b8 + 1
as:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	dH = m.G17
	if 1073741823 < b9 {
		H = j
		I = dH
		J = k
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	dI = m.G17
	if ca != 0 {
		H = j
		I = dI
		J = k
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dJ = m.G17
	H = j
	I = dJ
	J = k
q:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		D = I
		l = b
		E = J
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		D = I
		l = b
		E = J
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	D = I
	l = b
	E = J
r:
	if E == 0 {
		goto s
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+104))
	if ah == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cG {
		goto t
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cH
	if cH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if ai == 0 {
		V = D
		W = l
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cI {
		V = D
		W = l
		goto g
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cJ
	if cJ != 0 {
		V = D
		W = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = D
	W = l
	goto g
J:
	aU = (2 - l2) & 3
	if aU == 0 {
		au = l2
		goto at
	}
	as = l2
	at = b + 104 + l2<<2
	aV = aU
au:
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if cY == 0 {
		U = as
		goto b
	}
	aW = as + 1
	aX = aV + -1
	if aX != 0 {
		as = aW
		at = at + 4
		aV = aX
		goto au
	}
	au = aW
at:
	if uint32(l2+1) < 3 {
		goto h
	}
	F = au
	G = b + 104 + au<<2
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if cZ == 0 {
		U = F
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if c0 != 0 {
		goto aw
	}
	U = F + 1
	goto b
X:
	ar = 0
	cW = m.G1
	cX = Fn7379(m, l3, aP, b+112, ar, b+104, l2, X, cW+52116, ar)
	a = m.M
	if cX < ar {
		goto e
	}
	goto J
w:
	if l2 != 2 {
		goto Z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	goto h
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = 0
	cR = m.G1
	cS = Fn7379(m, l3, aP, b+112, ao, b+104, l2, X, cR+52116, ao)
	a = m.M
	if cS < ao {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto J
Y:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	goto x
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if c1 == 0 {
		goto aa
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if c2 == 0 {
		goto ab
	}
	aY = F + 4
	if aY != 2 {
		F = aY
		G = G + 16
		goto av
	}
	goto h
K:
	if aL == 0 {
		D = aM
		l = b
		E = aN
		goto r
	}
	H = aL
	I = aM
	J = aN
	goto q
L:
	cB = m.G1
	Fn7328(m, cB+52090, 367, cB+2057)
	a = m.M
	aL = cz
	aM = 0
	aN = cA
	goto K
m:
	cy = 0
	cz = cy
	cA = cy
	goto L
ac:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aB
	}
	c7 = m.G22
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, a1, c8)
	a = m.M
	if c9 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a2 = Fn7330(m, av)
	a = m.M
	if a2 == 0 {
		goto m
	}
	i = a2
	goto y
c:
	cz = S
	cA = T
	goto L
d:
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		goto M
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ct
	if ct != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	if s == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		S = t
		T = u
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		S = t
		T = u
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		S = t
		T = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	S = t
	T = u
	goto c
v:
	cr = 0
	r = cr
	s = cr
	C = aI
	t = aJ
	u = aK
	goto d
N:
	cq = 0
	aI = i
	aJ = cq
	aK = cq
	goto v
ad:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto aC
	}
	dc = m.G22
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, a5, dd)
	a = m.M
	if de == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a6 = Fn7330(m, aw)
	a = m.M
	if a6 == 0 {
		goto N
	}
	n = a6
	goto z
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a8 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a8 + 1
aE:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bb = b + 112
	v = ax
	bc = 3
	o = ay
	goto af
a:
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	if z == 0 {
		S = A
		T = B
		goto c
	}
	aI = z
	aJ = A
	aK = B
	goto v
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto R
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	cl = 0
	dK = Fn7406(m)
	a = m.M
	if dK != 0 {
		r = p
		s = cl
		C = c
		t = e
		u = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cm = m.G1
	if p != 0 {
		goto aF
	}
	cn = 27538
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm + cn
	dL = m.G9
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, cm+52812, b+32)
	a = m.M
	r = p
	s = cl
	C = c
	t = e
	u = f
	goto d
S:
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	r = cc
	s = ce
	C = cf
	t = cb
	u = cd
	goto d
ag:
	y = 0
	if o == y {
		r = y
		s = n
		C = v
		t = y
		u = y
		goto d
	}
	cb = y
	cc = y
	cd = y
	ce = n
	cf = v
	ag = o
	goto S
U:
	if 1073741823 < az {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	bt = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bt
	if bt != 0 {
		ad = aa
		c = ab
		N = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ad = aa
	c = ab
	N = ac
	goto n
aj:
	bq = 0
	Z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if Z != 0 {
		goto aH
	}
	br = 0
	q = g
	z = br
	A = bq
	B = br
	goto a
ak:
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = 0
	aa = bp
	az = bo
	ab = g
	ac = bp
	goto U
aH:
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	if bs == 0 {
		q = g
		z = Z
		A = bq
		B = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = -1
	az = dl
	ab = Z
	ac = bs
	goto U
i:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto V
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	bD = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		bG = bD
		goto aI
	}
	bF = m.G18
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	bG = bF
aI:
	aL = e
	aM = bG
	aN = f
	goto K
am:
	bz = m.T0[N].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bz != 0 {
		bH = x
		d = bz
		goto ao
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto i
	}
	dp = m.G25
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = Fn7399(m, bA, dq)
	a = m.M
	if dr == 0 {
		aI = c
		aJ = e
		aK = f
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(aC))) = by + 1
	aD = aC
	goto E
an:
	if bv <= x {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bx {
		aD = aB
		goto E
	}
	aC = aB
	by = bx
	goto D
I:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b1
	k = b3
	goto j
aq:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h == 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto W
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(dC)+112))
	p = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto aJ
	}
	ci = 0
	goto Q
G:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bU + 1
	P = bT
	Q = aG
	goto H
aK:
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bR + 1
aL:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741824 <= bS {
		P = af
		Q = aF
		goto H
	}
	bT = af
	aG = aF
	bU = bS
	goto G
F:
	if O < 3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dv = m.G1
	dw = m.G9
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, dv+124482, b)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
ap:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO == 2 {
		goto aK
	}
	O = bO
	goto F
aM:
	if O < 0 {
		q = d
		z = c
		A = e
		B = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	bP = m.G1
	if O == 1 {
		goto aN
	}
	bQ = 27538
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP + bQ
	dz = m.G9
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, bP+52812, b+16)
	a = m.M
	q = d
	z = c
	A = e
	B = f
	goto a
aN:
	bQ = 124857
	goto aO
aJ:
	R = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if R == 0 {
		ci = 1
		goto Q
	}
	dD = m.T0[aH].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dE = Fn7409(m, dD)
	a = m.M
	if !(0 <= dE) {
		cb = e
		cc = p
		cd = f
		ce = R
		cf = c
		ag = h
		goto S
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		j = p
		k = R
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		j = p
		k = R
		goto j
	}
	b1 = p
	b2 = h
	b3 = R
	goto I
aF:
	cn = 124857
	goto aG
}
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, b, ca, W, X, av, Y, aw, cb, cc, cd, P, ce, cf, cg, Q int32
	var ax, ay, Z, az, aa, aA, e, aB, ab, aC, ch, i, o, q, R, ci int32
	var cj, ck, S, aD, aE, aF, cl, aG, cm, cn, co, aH, cp, cq, aI, aJ int32
	var aK, ac, cr, cs, j, ad, l, ct, aL, cu, aM, cv, cw, y, cx, cy int32
	var cz, B, aN, aO, aP, aQ, ae, aR, aS, aT, af, aU, aV, aW, cA, cB int32
	var ag, ah, aX, aY, aZ, a0, a1, ai, F, a2, a3, cC, cD, G, a4, a5 int32
	var a6, a7, aj, ak, a8, a9, ba, bb, cE, bc, bd, be, d, bf, cF, cG int32
	var al, am, bg, bh, bi, bj, C, H, bk, bl, c, bm, bn, bo, bp, cH int32
	var bq, cI, cJ, br, cK, cL, cM, bs, bt, bu, bv, cN, an, cO, I, bw int32
	var bx, cP, cQ, cR, by, p, cS, cT, ao, ap, bz, bA, bB, bC, bD, J int32
	var D, bE, n, bF, bG, bH, bI, cU, cV, cW, cX, bJ, bK, bL, bM, cY int32
	var cZ, bN, bO, bP, bQ, k, c0, bR, aq, c1, c2, bS, c3, c4, c5, c6 int32
	var bT, T, bU, bV, r, s, t, u, bW, bX, ar, as, at, au, f, g int32
	var h, bY, v, w, x, K, L, N, bZ, b0, E, z, A, b1, b2, b3 int32
	var b4, U, b5, b6, V, b7, b8, O int32
	var c7 int64
	_, _ = cg, ck
	b9 = m.G0
	b = b9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ca = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	if l3 == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto p
	}
	switch l2 + -1 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 38394
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 27538
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, R+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	aF = m.G1
	Fn7462(m, aF+38363, 28, aF+1676)
	a = m.M
	O = 0
e:
	m.G0 = b + 80
	return O
f:
	if z == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b1 {
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b2
	if b2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b3 {
		goto r
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b4
	if b4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		O = A
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		O = A
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	if b8 != 0 {
		O = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	O = A
	goto e
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		E = K
		z = L
		A = N
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		E = K
		z = L
		A = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	E = K
	z = L
	A = N
	goto f
b:
	if i == 0 {
		E = v
		z = w
		A = x
		goto f
	}
	K = v
	L = w
	N = x
	goto k
a:
	bY = m.G1
	Fn7462(m, bY+38363, g, bY+1676)
	a = m.M
	v = f
	w = h
	x = 0
	goto b
Q:
	cl = m.G27
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aG {
		goto R
	}
	cm = m.G27
	*(*int32)(unsafe.Add(a, uint32(cm))) = aG + 1
R:
	cn = m.G27
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cn
	co = m.G31
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto S
	}
	cp = m.G31
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
S:
	cq = m.G31
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = cq
	aI = m.Env.PyObject_IsSubclass(m, i, q)
	a = m.M
	if aI != -1 {
		goto T
	}
	r = q
	s = e
	t = 38
	u = 0
c:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		f = s
		g = t
		h = u
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		f = s
		g = t
		h = u
		goto a
	}
	ar = r
	as = s
	at = t
	au = u
s:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	f = as
	g = at
	h = au
	goto a
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
U:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aC {
		i = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC + 1
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = ch
V:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto Q
	}
	f = e
	g = 38
	h = 0
	goto a
p:
	if l2 != 2 {
		goto P
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto l
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto d
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	cb = m.G1
	cc = Fn7553(m, l3, l1+l2<<2, b+64, b+56|4, l2+-1, W, cb+38394)
	a = m.M
	if cc < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto l
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 38394
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, P+124398, b+32)
	a = m.M
	goto g
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto q
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if aI == 0 {
		goto aa
	}
	ac = 39
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[276])))
	j = Fn7458(m, cs)
	a = m.M
	if j != 0 {
		goto ab
	}
	f = e
	g = ac
	h = 0
	goto a
aa:
	cE = m.G13
	if i != cE {
		d = e
		goto u
	}
	bc = m.Env.PySequence_List(m, e)
	a = m.M
	if bc != 0 {
		goto ac
	}
	f = e
	g = 51
	h = 0
	goto a
ab:
	ad = 0
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == ad {
		B = ad
		goto v
	}
	ct = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[277])))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aM == 0 {
		goto ad
	}
	cv = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	y = cv
ae:
	if y == 0 {
		B = ad
		goto v
	}
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[278])))
	cz = m.Env.PyDict_SetItem(m, l, cy, y)
	a = m.M
	if 0 <= cz {
		goto af
	}
	B = y
v:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if l == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ae = 0
	aR = 42
	if B == ae {
		f = e
		g = aR
		h = ae
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		f = e
		g = aR
		h = ae
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	af = 0
	aU = 42
	if aT == af {
		ar = B
		as = e
		at = aU
		au = af
		goto s
	}
	f = e
	g = aU
	h = af
	goto a
af:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cB = m.G12
	if cA == cB {
		goto ag
	}
	a1 = b + 64 | 4
	ai = 0
	F = j
	a2 = -2147483645
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	a3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	G = Fn7459(m, F, a1, a2)
	a = m.M
	Fn7445(m, ai)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	aj = 0
	if G == aj {
		f = e
		g = ac
		h = aj
		goto a
	}
	ak = 0
	Fn7495(m, G, ak, ak, ak)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		f = e
		g = ac
		h = aj
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	ba = 0
	bb = 39
	if a9 != 0 {
		f = e
		g = bb
		h = ba
		goto a
	}
	ar = G
	as = e
	at = bb
	au = ba
	goto s
ad:
	cw = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	y = cw
	goto ae
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
aj:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto A
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a1 = b + 64
	ai = ah
	F = ag
	a2 = 4
	goto ah
u:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bf + 1
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cG = m.G12
	if cF == cG {
		goto al
	}
	C = 0
	H = o
	bk = b + 68
	bl = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn7459(m, H, bk, bl)
	a = m.M
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto B
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if c != 0 {
		goto an
	}
	f = d
	g = 53
	h = 0
	goto a
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	d = bc
	goto u
al:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bg + 1
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	C = am
	H = al
	bk = b + 64
	bl = 2
	goto am
an:
	cH = m.G14
	if i != cH {
		goto aq
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq < 1073741824 {
		bt = bq
		goto E
	}
F:
	K = d
	L = c
	N = c
	goto k
ar:
	bv = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[274])))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[275])))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cN, an, cO)
	a = m.M
	if I == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		p = I
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bw + 1
	p = I
G:
	cS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cT = m.G12
	if cS == cT {
		goto at
	}
	bD = b + 68
	J = p
	D = 0
	bE = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	n = Fn7459(m, J, bD, bE)
	a = m.M
	if D == 0 {
		goto o
	}
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto o
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto H
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if n != 0 {
		goto av
	}
	f = d
	g = 63
	h = c
	goto a
aw:
	bu = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bu == 0 {
		goto ax
	}
	K = d
	L = c
	N = bu
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = bt + 1
	goto F
aq:
	cI = m.G46
	cJ = m.Env.PyObject_IsSubclass(m, i, cI)
	a = m.M
	switch cJ + 1 {
	case 0:
		f = d
		g = 58
		h = c
		goto a
	case 1:
		goto ay
	default:
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br <= 1073741823 {
		goto az
	}
	v = d
	w = c
	x = c
	goto b
ay:
	cK = m.G13
	if i != cK {
		goto ar
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = m.G13
	if cL != cM {
		goto aw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= bs {
		goto F
	}
	bt = bs
	goto E
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	v = d
	w = c
	x = c
	goto b
ax:
	f = d
	g = 62
	h = c
	goto a
as:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto I
	}
	cP = m.G22
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bx, cQ)
	a = m.M
	if cR != 0 {
		goto aA
	}
	f = d
	g = 63
	h = c
	goto a
I:
	by = Fn7469(m, an)
	a = m.M
	if by != 0 {
		p = by
		goto G
	}
	f = d
	g = 63
	h = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
at:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bz + 1
aB:
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bA + 1
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bD = b + 64
	J = ao
	D = ap
	bE = 2
	goto au
av:
	cU = m.G18
	if n == cU {
		goto K
	}
	cV = m.G17
	if n == cV {
		goto K
	}
	cW = m.G5
	if n != cW {
		goto aD
	}
K:
	cX = m.G18
	bK = base.B2i32(n == cX)
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	if bK == 0 {
		goto aF
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = m.G13
	if cY != cZ {
		goto aG
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		k = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
	k = c
M:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c0)+64))
	if bR == 0 {
		goto aH
	}
	aq = 64
	c1 = m.G1
	c2 = m.Env.Py_EnterRecursiveCall(m, c1+12755)
	a = m.M
	if c2 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	bS = m.T0[bR].(func(*base.Module, int32, int32, int32) int32)(m, i, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bS != 0 {
		T = bS
		goto N
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 != 0 {
		r = k
		s = d
		t = aq
		u = c
		goto c
	}
	c4 = m.G1
	c5 = m.G20
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	m.Env.PyErr_SetString(m, c6, c4+51292)
	a = m.M
	r = k
	s = d
	t = aq
	u = c
	goto c
aD:
	bJ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aE
	}
	r = n
	s = d
	t = 63
	u = c
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = Fn7459(m, i, b+68, -2147483647)
	a = m.M
	if bQ == bP {
		goto aI
	}
	v = d
	w = c
	x = bQ
	goto b
aG:
	bO = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if bO != 0 {
		k = bO
		goto M
	}
	f = d
	g = 64
	h = c
	goto a
aI:
	f = d
	g = 67
	h = c
	goto a
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bU <= 1073741823 {
		goto aJ
	}
	v = d
	w = c
	x = T
	goto b
aH:
	bT = m.Env.PyObject_Call(m, i, k, int32(0))
	a = m.M
	if bT != 0 {
		T = bT
		goto N
	}
	r = k
	s = d
	t = 64
	u = c
	goto c
aJ:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		v = d
		w = c
		x = T
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = d
	w = c
	x = T
	goto b
}
func Fn8367(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, N, O, ch, P, Q, c, R, S, ci, T, U, d, V, W, cj int32
	var X, Y, e, Z, aa, ck, ab, ac, f, ad, ae, cl, af, ag, g, ah int32
	var ai, cm, aj, ak, h, al, am, cn, an, ao, i, ap, aq, co, ar, as int32
	var j, at, au, cp, av, aw, k, ax, ay, cq, az, aA, l, aB, aC, cr int32
	var aD, aE, n, aF, aG, cs, aH, aI, o, aJ, aK, ct, aL, aM, p, aN int32
	var aO, cu, aP, aQ, q, aR, aS, cv, aT, aU, r, aV, aW, cw, aX, aY int32
	var s, aZ, a0, cx, a1, a2, t, a3, a4, cy, a5, a6, u, a7, a8, cz int32
	var a9, ba, v, bb, bc, cA, bd, be, w, bf, bg, cB, bh, bi, x, bj int32
	var bk, cC, bl, bm, y, bn, bo, cD, bp, bq, z, br, bs, cE, bt, bu int32
	var A, bv, bw, cF, bx, by, B, bz, bA, cG, bB, bC, C, bD, bE, cH int32
	var bF, bG, D, bH, bI, cI, bJ, bK, E, bL, bM, cJ, bN, bO, F, bP int32
	var bQ, cK, bR, bS, G, bT, bU, cL, bV, bW, H, bX, bY, cM, bZ, b0 int32
	var I, b1, b2, cN, b3, b4, J, b5, b6, cO, b7, b8, K, b9, ca, cP int32
	var cb, cc, L, cd, ce, cQ, cf, cg int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		ch = m.G5
		*(*int32)(unsafe.Add(a, uint32(ch))) = O + 1
	}
	if b == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
	} else {
		ci = m.G5
		*(*int32)(unsafe.Add(a, uint32(ci))) = S + 1
	}
	if c == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = U
			if U != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
	} else {
		cj = m.G5
		*(*int32)(unsafe.Add(a, uint32(cj))) = W + 1
	}
	if d == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = Y
			if Y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
	} else {
		ck = m.G5
		*(*int32)(unsafe.Add(a, uint32(ck))) = aa + 1
	}
	if e == 0 {
	} else {
		ab = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = ac
			if ac != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
	} else {
		cl = m.G5
		*(*int32)(unsafe.Add(a, uint32(cl))) = ae + 1
	}
	if f == 0 {
	} else {
		af = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = ag
			if ag != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
	} else {
		cm = m.G5
		*(*int32)(unsafe.Add(a, uint32(cm))) = ai + 1
	}
	if g == 0 {
	} else {
		aj = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ak
			if ak != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = al
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
	} else {
		cn = m.G5
		*(*int32)(unsafe.Add(a, uint32(cn))) = am + 1
	}
	if h == 0 {
	} else {
		an = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < an {
		} else {
			ao = an + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = ao
			if ao != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
	} else {
		co = m.G5
		*(*int32)(unsafe.Add(a, uint32(co))) = aq + 1
	}
	if i == 0 {
	} else {
		ar = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < ar {
		} else {
			as = ar + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = as
			if as != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
	} else {
		cp = m.G5
		*(*int32)(unsafe.Add(a, uint32(cp))) = au + 1
	}
	if j == 0 {
	} else {
		av = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < av {
		} else {
			aw = av + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = aw
			if aw != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
	} else {
		cq = m.G5
		*(*int32)(unsafe.Add(a, uint32(cq))) = ay + 1
	}
	if k == 0 {
	} else {
		az = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < az {
		} else {
			aA = az + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = aA
			if aA != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
	} else {
		cr = m.G5
		*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
	}
	if l == 0 {
	} else {
		aD = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < aD {
		} else {
			aE = aD + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aE
			if aE != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
	} else {
		cs = m.G5
		*(*int32)(unsafe.Add(a, uint32(cs))) = aG + 1
	}
	if n == 0 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aH {
		} else {
			aI = aH + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aI
			if aI != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
	} else {
		ct = m.G5
		*(*int32)(unsafe.Add(a, uint32(ct))) = aK + 1
	}
	if o == 0 {
	} else {
		aL = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < aL {
		} else {
			aM = aL + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aM
			if aM != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
	} else {
		cu = m.G5
		*(*int32)(unsafe.Add(a, uint32(cu))) = aO + 1
	}
	if p == 0 {
	} else {
		aP = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < aP {
		} else {
			aQ = aP + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = aQ
			if aQ != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
	} else {
		cv = m.G5
		*(*int32)(unsafe.Add(a, uint32(cv))) = aS + 1
	}
	if q == 0 {
	} else {
		aT = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aT {
		} else {
			aU = aT + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aU
			if aU != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, q)
				a = m.M
			}
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
	} else {
		cw = m.G5
		*(*int32)(unsafe.Add(a, uint32(cw))) = aW + 1
	}
	if r == 0 {
	} else {
		aX = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < aX {
		} else {
			aY = aX + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aY
			if aY != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
	} else {
		cx = m.G5
		*(*int32)(unsafe.Add(a, uint32(cx))) = a0 + 1
	}
	if s == 0 {
	} else {
		a1 = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < a1 {
		} else {
			a2 = a1 + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = a2
			if a2 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, s)
				a = m.M
			}
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
	} else {
		cy = m.G5
		*(*int32)(unsafe.Add(a, uint32(cy))) = a4 + 1
	}
	if t == 0 {
	} else {
		a5 = *(*int32)(unsafe.Add(a, uint32(t)))
		if 1073741823 < a5 {
		} else {
			a6 = a5 + -1
			*(*int32)(unsafe.Add(a, uint32(t))) = a6
			if a6 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, t)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
	} else {
		cz = m.G5
		*(*int32)(unsafe.Add(a, uint32(cz))) = a8 + 1
	}
	if u == 0 {
	} else {
		a9 = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < a9 {
		} else {
			ba = a9 + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = ba
			if ba != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, u)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
	} else {
		cA = m.G5
		*(*int32)(unsafe.Add(a, uint32(cA))) = bc + 1
	}
	if v == 0 {
	} else {
		bd = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < bd {
		} else {
			be = bd + -1
			*(*int32)(unsafe.Add(a, uint32(v))) = be
			if be != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, v)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
	} else {
		cB = m.G5
		*(*int32)(unsafe.Add(a, uint32(cB))) = bg + 1
	}
	if w == 0 {
	} else {
		bh = *(*int32)(unsafe.Add(a, uint32(w)))
		if 1073741823 < bh {
		} else {
			bi = bh + -1
			*(*int32)(unsafe.Add(a, uint32(w))) = bi
			if bi != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, w)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
	} else {
		cC = m.G5
		*(*int32)(unsafe.Add(a, uint32(cC))) = bk + 1
	}
	if x == 0 {
	} else {
		bl = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < bl {
		} else {
			bm = bl + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = bm
			if bm != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, x)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bo {
	} else {
		cD = m.G5
		*(*int32)(unsafe.Add(a, uint32(cD))) = bo + 1
	}
	if y == 0 {
	} else {
		bp = *(*int32)(unsafe.Add(a, uint32(y)))
		if 1073741823 < bp {
		} else {
			bq = bp + -1
			*(*int32)(unsafe.Add(a, uint32(y))) = bq
			if bq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, y)
				a = m.M
			}
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
	} else {
		cE = m.G5
		*(*int32)(unsafe.Add(a, uint32(cE))) = bs + 1
	}
	if z == 0 {
	} else {
		bt = *(*int32)(unsafe.Add(a, uint32(z)))
		if 1073741823 < bt {
		} else {
			bu = bt + -1
			*(*int32)(unsafe.Add(a, uint32(z))) = bu
			if bu != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, z)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
	} else {
		cF = m.G5
		*(*int32)(unsafe.Add(a, uint32(cF))) = bw + 1
	}
	if A == 0 {
	} else {
		bx = *(*int32)(unsafe.Add(a, uint32(A)))
		if 1073741823 < bx {
		} else {
			by = bx + -1
			*(*int32)(unsafe.Add(a, uint32(A))) = by
			if by != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, A)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
	} else {
		cG = m.G5
		*(*int32)(unsafe.Add(a, uint32(cG))) = bA + 1
	}
	if B == 0 {
	} else {
		bB = *(*int32)(unsafe.Add(a, uint32(B)))
		if 1073741823 < bB {
		} else {
			bC = bB + -1
			*(*int32)(unsafe.Add(a, uint32(B))) = bC
			if bC != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, B)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
	} else {
		cH = m.G5
		*(*int32)(unsafe.Add(a, uint32(cH))) = bE + 1
	}
	if C == 0 {
	} else {
		bF = *(*int32)(unsafe.Add(a, uint32(C)))
		if 1073741823 < bF {
		} else {
			bG = bF + -1
			*(*int32)(unsafe.Add(a, uint32(C))) = bG
			if bG != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, C)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < bI {
	} else {
		cI = m.G5
		*(*int32)(unsafe.Add(a, uint32(cI))) = bI + 1
	}
	if D == 0 {
	} else {
		bJ = *(*int32)(unsafe.Add(a, uint32(D)))
		if 1073741823 < bJ {
		} else {
			bK = bJ + -1
			*(*int32)(unsafe.Add(a, uint32(D))) = bK
			if bK != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, D)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
	} else {
		cJ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cJ))) = bM + 1
	}
	if E == 0 {
	} else {
		bN = *(*int32)(unsafe.Add(a, uint32(E)))
		if 1073741823 < bN {
		} else {
			bO = bN + -1
			*(*int32)(unsafe.Add(a, uint32(E))) = bO
			if bO != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, E)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
	} else {
		cK = m.G5
		*(*int32)(unsafe.Add(a, uint32(cK))) = bQ + 1
	}
	if F == 0 {
	} else {
		bR = *(*int32)(unsafe.Add(a, uint32(F)))
		if 1073741823 < bR {
		} else {
			bS = bR + -1
			*(*int32)(unsafe.Add(a, uint32(F))) = bS
			if bS != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, F)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
	} else {
		cL = m.G5
		*(*int32)(unsafe.Add(a, uint32(cL))) = bU + 1
	}
	if G == 0 {
	} else {
		bV = *(*int32)(unsafe.Add(a, uint32(G)))
		if 1073741823 < bV {
		} else {
			bW = bV + -1
			*(*int32)(unsafe.Add(a, uint32(G))) = bW
			if bW != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, G)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
	} else {
		cM = m.G5
		*(*int32)(unsafe.Add(a, uint32(cM))) = bY + 1
	}
	if H == 0 {
	} else {
		bZ = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < bZ {
		} else {
			b0 = bZ + -1
			*(*int32)(unsafe.Add(a, uint32(H))) = b0
			if b0 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, H)
				a = m.M
			}
		}
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
	} else {
		cN = m.G5
		*(*int32)(unsafe.Add(a, uint32(cN))) = b2 + 1
	}
	if I == 0 {
	} else {
		b3 = *(*int32)(unsafe.Add(a, uint32(I)))
		if 1073741823 < b3 {
		} else {
			b4 = b3 + -1
			*(*int32)(unsafe.Add(a, uint32(I))) = b4
			if b4 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, I)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < b6 {
	} else {
		cO = m.G5
		*(*int32)(unsafe.Add(a, uint32(cO))) = b6 + 1
	}
	if J == 0 {
	} else {
		b7 = *(*int32)(unsafe.Add(a, uint32(J)))
		if 1073741823 < b7 {
		} else {
			b8 = b7 + -1
			*(*int32)(unsafe.Add(a, uint32(J))) = b8
			if b8 != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, J)
				a = m.M
			}
		}
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
	} else {
		cP = m.G5
		*(*int32)(unsafe.Add(a, uint32(cP))) = ca + 1
	}
	if K == 0 {
	} else {
		cb = *(*int32)(unsafe.Add(a, uint32(K)))
		if 1073741823 < cb {
		} else {
			cc = cb + -1
			*(*int32)(unsafe.Add(a, uint32(K))) = cc
			if cc != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, K)
				a = m.M
			}
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ce {
	} else {
		cQ = m.G5
		*(*int32)(unsafe.Add(a, uint32(cQ))) = ce + 1
	}
	if L == 0 {
	} else {
		cf = *(*int32)(unsafe.Add(a, uint32(L)))
		if 1073741823 < cf {
		} else {
			cg = cf + -1
			*(*int32)(unsafe.Add(a, uint32(L))) = cg
			if cg != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, L)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b9, b, av, I, ad, ae, aw, af, ax, ag, ay, ca, cb, az, J int32
	var aA, ah, aB, K, aC, ai, cc, L, cd, ce, cf, N, aD, aE, O, aF int32
	var aG, P, aH, aj, ak, al, aI, Q, aJ, am, R, aK, f, e, an, cg int32
	var aL, ch, ci, r, cj, aM, aN, aO, ck, cl, cm, S, aP, aQ, T, aR int32
	var aS, aT, ao, ap, aU, aV, aW, aX, aY, s, aZ, v, k, a0, a1, a2 int32
	var a3, aq, a4, cn, ar, co, w, a5, a6, cp, cq, cr, a7, g, cs, a8 int32
	var ct, a9, cu, cv, j, U, ba, cw, cx, as, at, bb, bc, bd, be, x int32
	var bf, t, bg, h, bh, bi, bj, bk, u, cy, cz, cA, cB, bl, bm, au int32
	var bn, bo, bp, bq, br, bs, cC, cD, cE, V, bt, bu, c, bv, cF, cG int32
	var bw, d, bx, by, cH, bz, cI, bA, cJ, cK, i, cL, bB, cM, bC, cN int32
	var cO, bD, cP, cQ, cR, cS, bE, l, bF, bG, cT, cU, cV, cW, bH, bI int32
	var cX, cY, cZ, c0, bJ, bK, bL, c1, c2, W, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, y, z, A, B, bU, bV, X, Y, Z, n, o, p, q, bW int32
	var C, D, E, F, bX, bY, bZ, b0, b1, b2, aa, b3, b4, ab, b5, b6 int32
	var ac, b7, b8, G int32
	var c3, c4 int64
	_, _, _, _ = cf, cj, cm, cE
	H = 0
	b9 = m.G0
	b = b9 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	av = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == H {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto g
	}
	if ad == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 72598
	cj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aM = r + 6718
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto W
	}
	aN = 3
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto Y
	}
	aO = r + 27538
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, r+124398, b)
	a = m.M
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if T == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	aT = m.G1
	Fn8736(m, aT+72543, 561, aT+3760)
	a = m.M
	G = 0
d:
	m.G0 = b + 112
	return G
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	k = Fn8729(m, v, aZ, aY)
	a = m.M
	if s == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if k != 0 {
		goto aa
	}
	aq = 0
	n = aq
	o = aq
	p = 566
	q = aq
a:
	bW = m.G1
	Fn8736(m, bW+72543, p, bW+3760)
	a = m.M
	C = 0
	D = n
	E = o
	F = q
ab:
	if E == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		G = C
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b7 {
		G = C
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b8
	if b8 != 0 {
		G = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = C
	goto d
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aU {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU + 1
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV + 1
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aY = 3
	s = ap
	aZ = b + 80
	v = ao
	goto x
e:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aL + 1
af:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = m.G12
	if ch == ci {
		goto ac
	}
	aY = -2147483646
	s = 0
	aZ = b + 84
	v = e
	goto x
t:
	switch l2 + -1 {
	case 0:
		aj = 0
		ak = H
		goto A
	case 1:
		aG = H
		goto B
	case 2:
		goto ag
	default:
		goto T
	}
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	if aE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
u:
	ca = m.G1
	cb = Fn8873(m, l3, l1+l2<<2, b+80, b+96, l2, ad, ca+72598)
	a = m.M
	if cb < 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az != 0 {
		ah = az
		goto ah
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	ah = J
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		ai = aB
		goto aj
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	ai = K
aj:
	if l2 != 0 {
		f = ah
		e = ai
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cc != 0 {
		f = ah
		e = ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 72598
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 124857
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, L+124398, b+48)
	a = m.M
	goto g
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	goto u
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	goto v
S:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	goto w
A:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	if aj != 0 {
		am = aj
		goto ap
	}
	Q = *(*int32)(unsafe.Add(a, uint32(I)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	am = Q
ap:
	if ak != 0 {
		f = am
		e = ak
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	f = am
	e = R
	goto e
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	aj = P
	ak = aG
	goto A
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	aG = O
	goto B
U:
	aM = r + 7192
	goto V
W:
	aN = 1
	goto X
Y:
	aO = r + 124857
	goto Z
aa:
	a4 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[283])))
	ar = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[284])))
	co = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cn, ar, co)
	a = m.M
	if w == 0 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		g = w
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a5 + 1
	g = w
C:
	cs = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[285])))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a9 == 0 {
		goto av
	}
	cu = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, g, a8)
	a = m.M
	j = cu
aw:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto ax
	}
	if 1073741823 < U {
		goto D
	}
	ba = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = m.G12
	if cw == cx {
		goto ay
	}
	x = j
	bf = b + 84
	t = 0
	bg = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	h = Fn8729(m, x, bf, bg)
	a = m.M
	if t == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	u = 0
	if h != 0 {
		goto aA
	}
	Y = u
	Z = 567
q:
	n = Y
	o = k
	p = Z
	q = 0
	goto a
f:
	Y = 0
	Z = X
	goto q
F:
	X = 567
	goto f
au:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aB
	}
	cp = m.G22
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_GivenExceptionMatches(m, a6, cq)
	a = m.M
	if cr == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	a7 = Fn8739(m, ar)
	a = m.M
	if a7 == 0 {
		goto F
	}
	g = a7
	goto C
av:
	cv = m.Env.PyObject_GetAttr(m, g, a8)
	a = m.M
	j = cv
	goto aw
r:
	bU = *(*int32)(unsafe.Add(a, uint32(A)))
	if bU <= 1073741823 {
		goto aC
	}
	n = u
	o = y
	p = z
	q = B
	goto a
G:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto H
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if bo != 0 {
		goto aD
	}
	c = k
s:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bw = 0
	d = m.Env.PyObject_VectorcallMethod(m, cG, b+80, int32(-2147483646), bw)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if d != 0 {
		goto aF
	}
	n = 0
	o = c
	p = 569
	q = bw
	goto a
ax:
	au = 567
	if 1073741823 < U {
		X = au
		goto f
	}
	bn = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		X = au
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = au
	goto f
ay:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bb + 1
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bc {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + 1
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	x = as
	bf = b + 80
	t = at
	bg = 2
	goto az
aA:
	cy = m.G18
	if h == cy {
		goto K
	}
	cz = m.G17
	if h == cz {
		goto K
	}
	cA = m.G5
	if h != cA {
		goto aI
	}
K:
	cB = m.G18
	bo = base.B2i32(h == cB)
	goto G
aI:
	bl = 0
	bm = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bl <= bm {
		bo = bm
		goto G
	}
	y = k
	z = 567
	A = h
	B = bl
	goto r
aD:
	br = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if br == 0 {
		bs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs + 22468
		cC = m.G11
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, bs+62460, b+32)
		a = m.M
		Y = u
		Z = 568
		goto q
	}
	V = Fn8920(m, br, an, k)
	a = m.M
	if V == 0 {
		Y = u
		Z = 568
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		c = V
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		c = V
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = V
	goto s
aF:
	cH = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[287])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bA == 0 {
		goto aJ
	}
	cJ = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, c, bz)
	a = m.M
	i = cJ
aK:
	if i != 0 {
		goto aL
	}
	bS = 0
	bT = 570
aM:
	n = bS
	o = c
	p = bT
	q = d
	goto a
aJ:
	cK = m.Env.PyObject_GetAttr(m, c, bz)
	a = m.M
	i = cK
	goto aK
aL:
	cL = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[288])))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bC == 0 {
		goto aN
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+12755)
	a = m.M
	if cO != 0 {
		goto L
	}
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, i, bB, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD != 0 {
		l = bD
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G20
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+51292)
	a = m.M
L:
	y = c
	z = 570
	A = i
	B = d
	goto r
M:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto N
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	cT = m.G18
	if l == cT {
		goto O
	}
	cU = m.G17
	if l == cU {
		goto O
	}
	cV = m.G5
	if l != cV {
		goto aO
	}
O:
	cW = m.G18
	bI = base.B2i32(l == cW)
aP:
	if bI == 0 {
		goto b
	}
	cX = m.G18
	if c == cX {
		goto P
	}
	cY = m.G17
	if c == cY {
		goto P
	}
	cZ = m.G5
	if c != cZ {
		goto aQ
	}
P:
	c0 = m.G18
	bK = base.B2i32(c == c0)
aR:
	if bK == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bL + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	W = m.Env.PyObject_VectorcallMethod(m, c2, b+80, int32(-2147483646), int32(0))
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto Q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if W != 0 {
		goto aT
	}
	bR = 572
aU:
	bS = l
	bT = bR
	goto aM
aN:
	bE = m.Env.PyObject_Call(m, i, bB, int32(0))
	a = m.M
	if bE != 0 {
		l = bE
		goto M
	}
	y = c
	z = 570
	A = i
	B = d
	goto r
R:
	bR = 571
	goto aU
aO:
	bH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bH < 0 {
		goto R
	}
	bI = bH
	goto aP
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aV:
	C = d
	D = l
	E = c
	F = d
	goto ab
aQ:
	bJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bJ < 0 {
		goto R
	}
	bK = bJ
	goto aR
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bP
	if bP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto b
aC:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bV
	if bV != 0 {
		n = u
		o = y
		p = z
		q = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = u
	o = y
	p = z
	q = B
	goto a
}
func Fn8934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, cn, b, aE, ak, al, aF, am, aG, an, aH, co, cp, aI, cq, aJ int32
	var cr, aK, N, cs, ao, ct, O, aL, ap, aq, aM, ar, aN, cu, aO, cv int32
	var aP, B, cw, aQ, aR, cx, cy, cz, c, h, o, j, aS, aT, C, cA int32
	var cB, e, aU, aV, as, aW, P, cC, D, cD, cE, at, cF, cG, cH, cI int32
	var aX, k, cJ, cK, cL, cM, cN, au, aY, aZ, a0, a1, cO, cP, E, cQ int32
	var cR, av, cS, cT, cU, a2, l, cV, cW, cX, cY, cZ, aw, a3, a4, a5 int32
	var c0, F, a6, a7, y, a8, c1, a9, ba, bb, G, bc, bd, be, d, bf int32
	var c2, c3, bg, bh, bi, Q, c4, bj, f, ax, R, i, n, c5, c6, bk int32
	var c7, ay, bl, az, bm, aA, bn, aB, bo, bp, c8, c9, da, bq, br, bs int32
	var bt, g, S, bu, bv, bw, bx, by, bz, bA, db, dc, dd, de, p, aC int32
	var bB, df, r, bC, dg, dh, z, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, di, bN, bO, H, I, J, K, bP, bQ, bR, bS, bT, bU, s, T int32
	var U, A, t, V, u, bV, bW, bX, bY, bZ, b0, b1, b2, W, X, Y int32
	var b3, dj, Z, aa, ab, aD, b4, v, w, x, b5, b6, b7, b8, q, ac int32
	var b9, ca, ad, cb, cc, ae, cd, ce, cf, af, dk, dl, dm, ag, cg, ch int32
	var ah, ci, cj, ai, ck, cl, cm, L int32
	var dn, do int64
	_, _, _ = cw, cz, dm
	aj = 0
	cn = m.G0
	b = cn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aE = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == aj {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto k
	}
	if ak == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7241
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	cw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ab
	}
	aQ = B + 6718
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto ad
	}
	aR = 3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, B+124398, b)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ci {
		goto l
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cj
	if cj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ck {
		goto m
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cl
	if cl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	cm = m.G1
	Fn8736(m, cm+7201, 593, cm+3760)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto d
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 7241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27538
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+124398, b+32)
	a = m.M
	goto k
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto af
	}
	aS = m.G1
	Fn8736(m, aS+7201, 599, aS+3760)
	a = m.M
	q = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ca
	if ca != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ae == 0 {
		L = q
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cd {
		L = q
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ce
	if ce != 0 {
		L = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	L = q
	goto e
z:
	switch l2 + -2 {
	case 0:
		ap = aj
		goto E
	case 1:
		goto ag
	default:
		goto aa
	}
A:
	co = m.G1
	cp = Fn8873(m, l3, l1+l2<<2, b+64, b+80, l2, ak, co+7241)
	a = m.M
	if cp < 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI != 0 {
		N = aI
		goto ah
	}
	cq = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aJ {
		goto ai
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aJ + 1
ai:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	N = aK
ah:
	if 1 < uint32(l2) {
		c = N
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cs == 0 {
		cf = l2
		goto D
	}
	ao = l2 + 1
	if ao == 2 {
		c = N
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+80+ao<<2)))
	if ct == 0 {
		cf = ao
		goto D
	}
	c = N
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	goto A
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	goto B
Z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	goto C
E:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aN {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aN + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	if ap != 0 {
		c = ap
		goto a
	}
	cu = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aO {
		goto ao
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aO + 1
ao:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	c = aP
	goto a
ag:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aL + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ap = O
	goto E
ab:
	aQ = B + 7192
	goto ac
ad:
	aR = 2
	goto ae
af:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
aq:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.Env.PyObject_VectorcallMethod(m, cB, b+64, int32(-2147483647), C)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if e != 0 {
		goto ar
	}
	W = C
	X = 0
	Y = 600
p:
	b3 = m.G1
	Fn8736(m, b3+7201, Y, b3+3760)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = W
	aa = 0
	ab = X
	aD = dj
as:
	if 1073741823 < aD {
		v = Z
		w = aa
		x = ab
		goto q
	}
	b4 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		v = Z
		w = aa
		x = ab
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = Z
	w = aa
	x = ab
q:
	if x == 0 {
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if v == 0 {
		q = w
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b7 {
		q = w
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b8
	if b8 != 0 {
		q = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto f
ar:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		P = as
		goto at
	}
	aW = as + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	P = aW
at:
	cC = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[293])))
	cD = m.G5
	if D != cD {
		goto au
	}
	cE = m.G5
	if c != cE {
		goto g
	}
	G = P
s:
	if G <= 1073741823 {
		goto av
	}
	d = e
b:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c2 = m.G14
	if bf == c2 {
		goto aw
	}
	c3 = m.G13
	if bf != c3 {
		goto ax
	}
aw:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		f = d
		ax = bg
		R = bg
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bh + 1
	bi = 0
	f = d
	ax = bi
	R = bi
G:
	i = 0
	n = ax
t:
	if R != 0 {
		goto ay
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c5 != c6 {
		goto az
	}
	if bk <= n {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c7+n<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bl < 1073741824 {
		aA = ay
		bn = bl
		goto H
	}
	aB = ay
I:
	g = aB
	S = n + 1
aA:
	if i == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bw {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bw + 1
aB:
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+56))
	if bz == 0 {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto J
	}
	db = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, h, g)
	a = m.M
	p = db
K:
	aC = 604
	bB = 0
	if p != 0 {
		goto aC
	}
	s = 0
	T = g
	U = d
	A = f
	t = o
	V = aC
	u = bB
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if u == 0 {
		goto w
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto w
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto x
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	W = T
	X = U
	Y = V
	goto p
M:
	bU = 0
	s = bU
	T = bP
	U = bQ
	A = bR
	t = bU
	V = bS
	u = bT
	goto v
c:
	bP = H
	bQ = I
	bR = J
	bS = K
	bT = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	d = be
	goto b
O:
	H = 0
	I = e
	J = c
	K = bb
	goto c
P:
	if a1 != 0 {
		goto aD
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	G = cO
	goto s
g:
	aX = 601
	k = m.Env.PyObject_RichCompare(m, c, D, int32(3))
	a = m.M
	if k == 0 {
		bb = aX
		goto O
	}
	cJ = m.G18
	if k == cJ {
		goto Q
	}
	cK = m.G17
	if k == cK {
		goto Q
	}
	cL = m.G5
	if k != cL {
		goto aE
	}
Q:
	cM = m.G18
	au = base.B2i32(k == cM)
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto R
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	a0 = 0
	if au < a0 {
		H = a0
		I = e
		J = c
		K = aX
		goto c
	}
	a1 = au
	goto P
au:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = m.G10
	if at == cF {
		goto g
	}
	cG = m.G26
	if at != cG {
		goto aG
	}
	if c == D {
		G = P
		goto s
	}
	goto g
aG:
	cH = m.G27
	if at != cH {
		goto g
	}
	if c == D {
		G = P
		goto s
	}
	cI = m.Env.PyUnicode_Equal(m, c, D)
	a = m.M
	a1 = base.B2i32(cI == 0)
	goto P
aE:
	cN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	au = cN
	goto aF
aD:
	cP = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[294])))
	cQ = m.G5
	if E != cQ {
		goto aH
	}
	cR = m.G5
	if c != cR {
		goto i
	}
	F = 0
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto S
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if F != 0 {
		goto aI
	}
	d = e
	goto b
aJ:
	c0 = m.Env.PyUnicode_Equal(m, c, E)
	a = m.M
	F = base.B2i32(c0 == 0)
	goto j
i:
	a2 = 601
	l = m.Env.PyObject_RichCompare(m, c, E, int32(3))
	a = m.M
	if l == 0 {
		bb = a2
		goto O
	}
	cV = m.G18
	if l == cV {
		goto T
	}
	cW = m.G17
	if l == cW {
		goto T
	}
	cX = m.G5
	if l != cX {
		goto aK
	}
T:
	cY = m.G18
	aw = base.B2i32(l == cY)
aL:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto U
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	a5 = 0
	if aw < a5 {
		H = a5
		I = e
		J = c
		K = a2
		goto c
	}
	F = aw
	goto j
aH:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G10
	if av == cS {
		goto i
	}
	cT = m.G26
	if av != cT {
		goto aM
	}
	if c != E {
		goto i
	}
	F = 0
	goto j
aM:
	cU = m.G27
	if av != cU {
		goto i
	}
	if c != E {
		goto aJ
	}
	F = 0
	goto j
aK:
	cZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aw = cZ
	goto aL
aI:
	y = m.Env.PySequence_List(m, e)
	a = m.M
	if y == 0 {
		W = C
		X = e
		Y = 602
		goto p
	}
	a8 = 0
	c1 = m.Env.PyList_Sort(m, y)
	a = m.M
	if !(a8 <= c1) {
		H = a8
		I = e
		J = y
		K = 602
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		d = y
		goto b
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba == 0 {
		bd = e
		be = y
		goto N
	}
	d = y
	goto b
av:
	bc = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		d = e
		goto b
	}
	bd = c
	be = e
	goto N
ax:
	Q = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if Q == 0 {
		W = C
		X = d
		Y = 603
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	if bj != 0 {
		f = Q
		ax = -1
		R = bj
		goto G
	}
	H = 0
	I = d
	J = Q
	K = 603
	goto c
h:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		goto V
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs <= 1073741823 {
		goto aN
	}
	v = i
	w = j
	x = d
	goto q
ay:
	bo = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bo != 0 {
		g = bo
		S = n
		goto aA
	}
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto h
	}
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn8760(m, bp, c9)
	a = m.M
	if da != 0 {
		goto aO
	}
	bP = i
	bQ = d
	bR = f
	bS = 603
	bT = 0
	goto M
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bn + 1
	aB = aA
	goto I
az:
	if bk <= n {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16+n<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bm {
		aB = az
		goto I
	}
	aA = az
	bn = bm
	goto H
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aN:
	bt = bs + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	Z = i
	aa = j
	ab = d
	aD = bt
	goto as
J:
	if by == 0 {
		goto aP
	}
	dc = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if dc != 0 {
		dd = Fn8740(m, h, g)
		a = m.M
		p = dd
		goto K
	}
aP:
	de = Fn8741(m, h, g)
	a = m.M
	p = de
	goto K
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	df = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[295])))
	if r == 0 {
		bK = p
		bL = o
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bC + 1
aR:
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[296])))
	z = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), r)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto W
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto Y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	if z != 0 {
		goto aS
	}
	bJ = 0
	bK = bJ
	bL = bJ
aQ:
	s = bK
	T = g
	U = d
	A = f
	t = bL
	V = aC
	u = bB
	goto v
aS:
	bM = 0
	di = m.Env.PyDict_SetItem(m, j, g, z)
	a = m.M
	if !(bM <= di) {
		s = bM
		T = g
		U = d
		A = f
		t = 0
		V = aC
		u = z
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		i = g
		n = S
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		i = g
		n = S
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	i = g
	n = S
	goto t
}
func Fn10387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cc, b, ao, cd, J, ap, U, aq, V, ar, ce, cf, W, as, X, at int32
	var K, cg, ch, ci, cj, ck, au, Y, Z, av, cl, aw, ax, aa, r, s int32
	var cm, cn, co, cp, ay, c, az, f, cq, aA, aB, cr, ab, cs, y, aC int32
	var aD, ct, cu, cv, aE, cw, aF, cx, ac, cy, z, aG, aH, cz, cA, cB int32
	var aI, cC, ad, cD, A, aJ, aK, cE, cF, cG, aL, l, aM, aN, aO, cH int32
	var aP, cI, aQ, cJ, cK, k, cL, aR, cM, aS, cN, cO, aT, aU, aV, cP int32
	var aW, cQ, aX, cR, cS, B, aY, L, cT, cU, h, cV, cW, N, n, aZ int32
	var a0, a1, a2, a3, cX, a4, ae, a5, cY, a6, o, C, a7, a8, a9, ba int32
	var D, bb, bc, bd, be, af, bf, bg, bh, bi, bj, bk, O, bl, bm, bn int32
	var i, cZ, c0, ag, ah, bo, bp, bq, br, bs, E, t, bt, p, bu, bv int32
	var bw, bx, c1, by, c2, bz, c3, c4, bA, bB, bC, j, c5, c6, ai, aj int32
	var bD, bE, bF, bG, bH, F, u, bI, q, bJ, bK, bL, bM, c7, bN, c8 int32
	var bO, c9, da, bP, v, w, bQ, bR, bS, bT, ak, al, g, db, bU, dc int32
	var bV, dd, de, bW, bX, bY, bZ, am, an, d, e, b0, x, G, b1, b2 int32
	var P, b3, b4, Q, b5, b6, H, R, df, dg, dh, S, b7, b8, T, b9 int32
	var ca, cb, I int32
	var di int64
	_, _ = ci, dh
	cc = m.G0
	b = cc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	di = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = di
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto o
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto p
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, K+124398, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto i
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	cb = m.G1
	Fn10248(m, cb+90213, 66, cb+2765)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, R+124398, b+32)
	a = m.M
	goto d
N:
	H = r + 2
	goto c
O:
	H = r + 3
	goto c
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
P:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	if aA&100663296 == 0 {
		goto Q
	}
	aB = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[299])))
	ab = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[300])))
	cs = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ab, cs)
	a = m.M
	if y == 0 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		j = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aC + 1
	j = y
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c6 = m.G12
	if c5 == c6 {
		goto S
	}
	bH = b + 60
	F = j
	u = 0
	bI = -2147483647
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	q = Fn10241(m, F, bH, bI)
	a = m.M
	if u == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if q != 0 {
		goto U
	}
	d = c
	e = 70
a:
	b0 = m.G1
	Fn10248(m, b0+90213, e, b0+2765)
	a = m.M
	x = 0
	G = d
s:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto t
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = x
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		I = x
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		I = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = x
	goto f
u:
	au = (2 - l2) & 3
	if au == 0 {
		aa = l2
		goto V
	}
	Y = l2
	Z = b + 72 + l2<<2
	av = au
W:
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cl == 0 {
		H = Y
		goto c
	}
	aw = Y + 1
	ax = av + -1
	if ax != 0 {
		Y = aw
		Z = Z + 4
		av = ax
		goto W
	}
	aa = aw
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = aa
	s = b + 72 + aa<<2
X:
	cm = *(*int32)(unsafe.Add(a, uint32(s)))
	if cm == 0 {
		H = r
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if cn != 0 {
		goto Y
	}
	H = r + 1
	goto c
K:
	cj = m.G1
	ck = Fn10381(m, l3, ap, b+56, b+72, l2, J, cj+93776)
	a = m.M
	if ck < 0 {
		goto d
	}
	goto u
o:
	if l2 != 2 {
		goto M
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto g
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	ce = m.G1
	cf = Fn10381(m, l3, ap, b+56, b+72, l2, J, ce+93776)
	a = m.M
	if cf < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto u
L:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto p
Y:
	co = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if co == 0 {
		goto N
	}
	cp = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cp == 0 {
		goto O
	}
	ay = r + 4
	if ay != 2 {
		r = ay
		s = s + 16
		goto X
	}
	goto g
l:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	d = c
	e = an
	goto a
b:
	db = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[301])))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bV == 0 {
		goto ad
	}
	dd = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, f, bU, g)
	a = m.M
	bW = dd
ae:
	if 0 <= bW {
		goto af
	}
	d = g
	e = 80
	goto a
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = al
	goto b
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		g = c
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		g = c
		goto b
	}
	ak = q
	al = c
	goto m
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		d = c
		e = w
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR == 0 {
		am = v
		an = w
		goto l
	}
	d = c
	e = w
	goto a
Q:
	cw = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[299])))
	if aA&268435456 == 0 {
		goto ah
	}
	cx = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[302])))
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aF, ac, cy)
	a = m.M
	if z == 0 {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		i = z
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aG + 1
	i = z
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c0 = m.G12
	if cZ == c0 {
		goto aj
	}
	bs = b + 60
	E = i
	t = 0
	bt = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	p = Fn10241(m, E, bs, bt)
	a = m.M
	if t == 0 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto w
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if p != 0 {
		goto al
	}
	d = c
	e = 72
	goto a
R:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto x
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aD, cu)
	a = m.M
	if cv != 0 {
		goto am
	}
	d = c
	e = 70
	goto a
x:
	aE = Fn10251(m, ab)
	a = m.M
	if aE != 0 {
		j = aE
		goto q
	}
	d = c
	e = 70
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ah:
	cC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[303])))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aF, ad, cD)
	a = m.M
	if A == 0 {
		goto an
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		l = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ + 1
	l = A
y:
	aM = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	if aM != -1 {
		goto ao
	}
	v = l
	w = 73
	goto h
ai:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto z
	}
	cz = m.G22
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aH, cA)
	a = m.M
	if cB != 0 {
		goto ap
	}
	d = c
	e = 72
	goto a
z:
	aI = Fn10251(m, ac)
	a = m.M
	if aI != 0 {
		i = aI
		goto v
	}
	d = c
	e = 72
	goto a
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
an:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto A
	}
	cE = m.G22
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, aK, cF)
	a = m.M
	if cG != 0 {
		goto aq
	}
	d = c
	e = 73
	goto a
A:
	aL = Fn10251(m, ad)
	a = m.M
	if aL != 0 {
		l = aL
		goto y
	}
	d = c
	e = 73
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aM == 0 {
		goto ar
	}
	cH = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[304])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aQ == 0 {
		goto as
	}
	cJ = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	k = cJ
at:
	if k != 0 {
		goto au
	}
	d = c
	e = 74
	goto a
C:
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		d = c
		e = L
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bm
	bn = 77
	if bm != 0 {
		d = c
		e = bn
		goto a
	}
	am = O
	an = bn
	goto l
av:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	O = N
	goto C
aw:
	bi = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		g = B
		goto b
	}
	ak = c
	al = B
	goto m
ar:
	L = 77
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[305])))
	h = Fn10234(m, cU)
	a = m.M
	if h == 0 {
		d = c
		e = L
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G12
	if cV != cW {
		goto ax
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ + 1
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	a3 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[307])))
	if a4 == 0 {
		goto av
	}
	o = a4
	C = N
	a7 = n
	a8 = b + 56
	a9 = 1
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ba + 1
aB:
	D = m.Env.PyObject_Vectorcall(m, C, a8, a9, o)
	a = m.M
	Fn10214(m, a7)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if D == 0 {
		d = c
		e = L
		goto a
	}
	af = 0
	Fn10286(m, D, af, af, af)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		d = c
		e = L
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	bh = 77
	if bg == 0 {
		am = D
		an = bh
		goto l
	}
	d = c
	e = bh
	goto a
as:
	cK = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	k = cK
	goto at
au:
	cL = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[304])))
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aS == 0 {
		goto aC
	}
	cN = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, f, aR, k)
	a = m.M
	aT = cN
aD:
	if 0 <= aT {
		goto aE
	}
	v = k
	w = 74
	goto h
aC:
	cO = m.Env.PyObject_SetAttr(m, f, aR, k)
	a = m.M
	aT = cO
	goto aD
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	cP = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[301])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aX == 0 {
		goto aF
	}
	cR = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	B = cR
aG:
	if B != 0 {
		goto aH
	}
	d = c
	e = 75
	goto a
aF:
	cS = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	B = cS
	goto aG
aH:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY <= 1073741823 {
		goto aw
	}
	g = B
	goto b
ax:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	a5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[307])))
	if a6 == ae {
		O = h
		goto C
	}
	o = a6
	C = h
	a7 = ae
	a8 = b + 60
	a9 = -2147483648
	goto aA
aj:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bs = b + 56
	E = ag
	t = ah
	bt = 2
	goto ak
al:
	c1 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[304])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c2)+76))
	if bz == 0 {
		goto aK
	}
	c3 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, f, by, p)
	a = m.M
	bA = c3
aL:
	if 0 <= bA {
		goto aM
	}
	v = p
	w = 72
	goto h
aK:
	c4 = m.Env.PyObject_SetAttr(m, f, by, p)
	a = m.M
	bA = c4
	goto aL
aM:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bB {
		g = c
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	if bC == 0 {
		ak = p
		al = c
		goto m
	}
	g = c
	goto b
S:
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bD + 1
aN:
	bE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bE + 1
aO:
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto J
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	bH = b + 56
	F = ai
	u = aj
	bI = 2
	goto T
U:
	c7 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[304])))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bO == 0 {
		goto aP
	}
	c9 = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, f, bN, q)
	a = m.M
	bP = c9
aQ:
	if 0 <= bP {
		goto ag
	}
	v = q
	w = 70
	goto h
aP:
	da = m.Env.PyObject_SetAttr(m, f, bN, q)
	a = m.M
	bP = da
	goto aQ
ad:
	de = m.Env.PyObject_SetAttr(m, f, bU, g)
	a = m.M
	bW = de
	goto ae
af:
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		x = bX
		G = g
		goto s
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	x = bZ
	G = g
	goto s
}
func Fn11714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, cn, b, ah, I, aM, ai, aN, aj, aO, ak, aP, al, aQ, am, aR int32
	var an, co, cp, ao, aS, ap, aT, aq, aU, ar, aV, as, aW, J, cq, cr int32
	var cs, at, ct, cu, aX, au, aY, av, cv, aZ, a0, aw, u, v, cw, cx int32
	var cy, cz, a1, cA, K, a2, a3, w, cB, ax, r, cC, a4, ay, a5, az int32
	var a6, cD, e, f, g, h, cE, cF, cG, a7, a8, a9, ba, bb, bc, x int32
	var bd, be, bf, aA, aB, cH, c, bg, cI, cJ, i, cK, bh, cL, bi, cM int32
	var cN, d, bj, bk, cO, cP, y, z, bl, bm, aC, aD, bn, bo, L, s int32
	var A, N, bp, B, bq, br, cQ, cR, C, D, bs, bt, aE, aF, bu, bv int32
	var O, t, P, E, aG, bw, bx, by, bz, bA, Q, bB, aH, bC, bD, aI int32
	var bE, bF, aJ, bG, bH, bI, cS, bJ, cT, cU, bK, bL, j, k, l, R int32
	var S, bM, bN, F, n, o, p, T, bO, bP, U, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, aK, V, bZ, b0, q, W, b1, b2, X, b3, b4, Y int32
	var b5, b6, Z, b7, b8, aa, b9, ca, G, ab, cV, cW, cX, ac, cb, cc int32
	var ad, cd, ce, ae, cf, cg, af, ch, ci, ag, cj, ck, cl, H int32
	var cm, cY, cZ, c0 int64
	_, _ = cs, cX
	aL = 0
	cn = m.G0
	b = cn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	ah = m.G1
	cY = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c0
	if l3 == aL {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto A
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 65511
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27538
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+124398, b)
	a = m.M
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
i:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ag == 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	cl = m.G1
	Fn11507(m, cl+65481, 955, cl+2541)
	a = m.M
	H = 0
e:
	m.G0 = b + 128
	return H
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 65511
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 27538
	cV = m.G15
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, ab+124398, b+32)
	a = m.M
	goto c
R:
	G = v + 2
	goto a
S:
	G = v + 3
	goto a
f:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	a3 = b + 68
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ax = cB
T:
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	if r == 0 {
		goto U
	}
	cC = m.G5
	if r != cC {
		goto V
	}
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if a4 != 0 {
		ax = a4
		goto T
	}
	ay = 0
	e = ay
	f = ay
	g = ay
W:
	h = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if h != 0 {
		goto X
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn11660(m, w, cF)
	a = m.M
	if cG != 0 {
		goto Y
	}
	Fn11661(m, w, e, f, g)
	a = m.M
	bd = 965
	be = 0
Z:
	bf = 0
	F = bd
	n = be
	o = bf
	p = bf
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if T == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
n:
	if p == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bU {
		goto p
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bY = m.G1
	Fn11507(m, bY+65481, F, bY+2541)
	a = m.M
	aK = 0
	if h == aK {
		q = aK
		goto h
	}
	V = aK
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bZ {
		q = V
		goto h
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b0
	if b0 != 0 {
		q = V
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if W == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if X == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aa == 0 {
		H = q
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b9 {
		H = q
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ca
	if ca != 0 {
		H = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	H = q
	goto e
F:
	aX = (1 - l2) & 3
	if aX == 0 {
		aw = l2
		goto ab
	}
	au = b + 96 + l2<<2
	aY = aX
	av = l2
ac:
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if cv == 0 {
		G = av
		goto a
	}
	aZ = av + 1
	a0 = aY + -1
	if a0 != 0 {
		au = au + 4
		aY = a0
		av = aZ
		goto ac
	}
	aw = aZ
ab:
	if uint32(l2+-2) < 3 {
		goto f
	}
	u = b + 96 + aw<<2
	v = aw
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if cw == 0 {
		G = v
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cx != 0 {
		goto ae
	}
	G = v + 1
	goto a
O:
	at = 0
	ct = m.G1
	cu = Fn11625(m, l3, aM, b+64, at, b+96, l2, I, ct+65511, at)
	a = m.M
	if cu < at {
		goto c
	}
	goto F
A:
	if l2 != 5 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = 0
	co = m.G1
	cp = Fn11625(m, l3, aM, b+64, an, b+96, l2, I, co+65511, an)
	a = m.M
	if cp < an {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto F
C:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aQ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ak
	goto C
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	goto D
P:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	goto E
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cy == 0 {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cz == 0 {
		goto S
	}
	a1 = v + 4
	if a1 != 5 {
		u = u + 16
		v = a1
		goto ad
	}
	goto f
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a5 + 1
ap:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a6 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a6 + 1
aq:
	cD = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	e = az
	f = r
	g = cD
	goto W
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11661(m, w, e, f, g)
	a = m.M
	S = 967
	if R == 0 {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		F = S
		n = j
		o = k
		p = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = S
	n = j
	o = k
	p = l
	goto g
G:
	j = bK
	k = bL
	l = 0
	goto b
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = h
	cS = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < bJ {
		goto at
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = bJ + 1
at:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cU
	V = x
	goto aa
Y:
	aA = m.G1
	Fn11507(m, aA+65481, 965, aA+2541)
	a = m.M
	Fn11653(m, w, b+124, b+120, b+116)
	a = m.M
	aB = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[311])))
	c = Fn11493(m, cH)
	a = m.M
	if c != 0 {
		goto au
	}
	bg = 0
	j = bg
	k = bg
	l = aB
	goto b
X:
	if e == 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto w
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	if x != 0 {
		goto ar
	}
	bd = 968
	be = 0
	goto Z
au:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[312])))
	i = Fn11493(m, cJ)
	a = m.M
	if i == 0 {
		j = 0
		k = c
		l = aB
		goto b
	}
	cK = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[313])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if bi == 0 {
		goto av
	}
	cM = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	d = cM
aw:
	if d == 0 {
		j = i
		k = c
		l = aB
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto H
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = m.G12
	if cO == cP {
		goto ax
	}
	L = a3
	s = d
	A = 0
	N = -2147483648
y:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	B = Fn11494(m, s, L, N, bp)
	a = m.M
	Fn11476(m, A)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if B != 0 {
		goto ay
	}
	bK = 0
	bL = c
	goto G
av:
	cN = m.Env.PyObject_GetAttr(m, i, bh)
	a = m.M
	d = cN
	goto aw
ax:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
aA:
	aC = 1
	aD = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		L = aD
		s = y
		A = z
		N = aC
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		L = aD
		s = y
		A = z
		N = aC
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = aD
	s = y
	A = z
	N = aC
	goto y
ay:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = m.G12
	if cQ == cR {
		goto aB
	}
	O = a3
	t = c
	P = -2147483646
	E = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aG = Fn11494(m, t, O, P, 0)
	a = m.M
	Fn11476(m, E)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bA = 0
	if aG != 0 {
		goto aC
	}
	bK = bA
	bL = 0
	goto G
aB:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bs {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bs + 1
aD:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bt + 1
aE:
	aE = 3
	aF = b + 64
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		O = aF
		t = C
		P = aE
		E = D
		goto z
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		O = aF
		t = C
		P = aE
		E = D
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = aF
	t = C
	P = aE
	E = D
	goto z
aC:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q == 0 {
		j = bA
		k = 0
		l = aG
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bE {
		goto M
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	Fn11661(m, w, e, f, g)
	a = m.M
	q = Q
	goto h
}
