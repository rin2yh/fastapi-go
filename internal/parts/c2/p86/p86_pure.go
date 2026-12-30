//go:build !arm64 && !amd64

package p86

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p85"
	"unsafe"
)

func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dv, b, U, dw, V, aC, a9, aD, ba, aE, bb, aF, bc, dx, dy, aG int32
	var bd, aH, aI, aJ, be, bf, aK, aL, bg, dz, bh, bi, dA, dB, aM, bj int32
	var aN, bk, dC, bl, dD, dE, bm, dF, W, bn, X, bo, dG, Y, bp, Z int32
	var bq, dH, br, dI, bs, aa, bt, dJ, bu, dK, bv, ab, bw, aO, bx, aP int32
	var dL, by, bz, aQ, p, q, dM, dN, dO, dP, bA, aR, ac, bB, bC, ad int32
	var bD, aS, aT, aU, bE, aV, bF, dQ, ae, bG, bH, dR, af, bI, bJ, dS int32
	var ag, dT, bK, dU, aW, w, r, ah, s, c, bL, aX, bM, dV, aY, dW int32
	var x, bN, y, dX, bO, bP, dY, dZ, d0, bQ, d1, d2, d3, bR, i, bS int32
	var d4, aZ, d5, z, bT, bU, d6, d7, d8, bV, f, d9, ea, a0, a1, bW int32
	var bX, bY, bZ, A, b0, b1, t, b2, B, b3, b4, b5, b6, b7, eb, ec int32
	var e, b8, b9, ca, cb, cc, cd, ce, ed, cf, ee, cg, ef, eg, d, ai int32
	var eh, ei, ej, ek, ch, ci, cj, ck, cl, cm, el, a2, em, C, cn, co int32
	var en, eo, ep, cp, g, eq, cq, er, cr, es, et, u, cs, ct, eu, ev int32
	var aj, cu, cv, cw, cx, cy, cz, cA, ew, a3, ex, D, cB, cC, ey, ez int32
	var eA, cD, cE, cF, h, eB, eC, a4, a5, cG, cH, cI, cJ, j, cK, cL int32
	var n, eD, o, cM, cN, cO, cP, cQ, cR, cS, cT, k, cU, cV, cW, a6 int32
	var E, v, F, G, H, cX, cY, ak, al, am, an, cZ, c0, I, J, K int32
	var L, N, O, c1, c2, P, ao, c3, a7, Q, R, c4, c5, l, ap, c6 int32
	var c7, aq, c8, c9, ar, da, db, as, dc, dd, at, de, df, au, dg, dh int32
	var S, av, eE, eF, eG, aw, di, dj, ax, dk, dl, ay, dm, dn, az, do int32
	var dp, aA, dq, dr, aB, ds, dt, du, T int32
	var a8, eH, eI, eJ int64
	_, _, _ = dX, d0, eG
	dv = m.G0
	b = dv - 128
	m.G0 = b
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	U = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dw
	eH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eJ
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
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
		goto F
	case 4:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	dX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ah
	}
	bO = y + 6718
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bO
	if l2 < 2 {
		goto aj
	}
	bP = 4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	dY = m.G15
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, y+124398, b)
	a = m.M
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ax == 0 {
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dk {
		goto l
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dl
	if dl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
l:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dn
	if dn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto n
	}
	do = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < do {
		goto n
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dp
	if dp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aA == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dq {
		goto o
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dr
	if dr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aB == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
p:
	du = m.G1
	Fn1486(m, du+50705, 878, du+4243)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < di {
		goto e
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dj
	if dj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 50802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 27538
	eE = m.G15
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, av+124398, b+32)
	a = m.M
	goto d
al:
	S = p + 2
	goto b
am:
	S = p + 3
	goto b
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap == 0 {
		goto q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ar == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto t
	}
	dc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dc {
		goto t
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dd
	if dd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto u
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		T = l
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		T = l
		goto f
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	T = l
	goto f
v:
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c4 {
		l = R
		goto c
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c5
	if c5 != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	c3 = m.G1
	Fn1486(m, c3+50705, ao, c3+4243)
	a = m.M
	a7 = 0
	if P == a7 {
		l = a7
		goto c
	}
	Q = P
	R = a7
	goto v
w:
	c1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c1 {
		P = L
		ao = N
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		P = L
		ao = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ao = N
	goto g
h:
	if K == 0 {
		P = I
		ao = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
G:
	cZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cZ {
		I = ak
		J = am
		K = an
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c0
	if c0 != 0 {
		I = ak
		J = am
		K = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	I = ak
	J = am
	K = an
	goto h
i:
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	ak = E
	al = F
	am = G
	an = H
	goto G
I:
	a6 = 0
	E = a6
	v = c
	F = a6
	G = 891
	H = a6
	goto i
x:
	bS = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aZ, d5)
	a = m.M
	if z == 0 {
		goto an
	}
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		f = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bT + 1
	f = z
J:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ea = m.G12
	if d9 == ea {
		goto ao
	}
	A = f
	b0 = b + 68
	b1 = -2147483646
	t = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	b2 = 0
	B = Fn1478(m, A, b0, b1, b2)
	a = m.M
	if t == b2 {
		goto y
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b5 {
		goto K
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b6
	if b6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if B != 0 {
		goto aq
	}
	b7 = 0
	E = b7
	v = c
	F = i
	G = 894
	H = b7
	goto i
ar:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto as
	}
	d1 = m.G22
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bQ, d2)
	a = m.M
	if d3 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	bR = Fn1488(m, aY)
	a = m.M
	if bR == 0 {
		goto I
	}
	i = bR
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
at:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bM = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[6])))
	dW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aY, dW)
	a = m.M
	if x == 0 {
		goto ar
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bN {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bN + 1
	i = x
	goto x
B:
	aR = 0
	switch l2 + -2 {
	case 0:
		aS = aR
		aT = aR
		goto L
	case 1:
		bC = aR
		goto M
	case 2:
		goto au
	default:
		goto ag
	}
C:
	dx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+87)))
	if dy&4 == 0 {
		goto av
	}
	aG = l2 << 2
	bd = l1 + aG
	aH = b + 64 + aG
	aI = 0
aw:
	aJ = aI << 2
	be = *(*int32)(unsafe.Add(a, uint32(l3+16+aJ)))
	bf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bf == 0 {
		goto ax
	}
	aK = aH + 4
	aL = b + 96 + aG
	bg = bf
ay:
	dz = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dz == be {
		goto az
	}
	bh = 4
	bi = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bi != 0 {
		aK = aK + bh
		aL = aL + bh
		bg = bi
		goto ay
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dA = m.G1
	dB = Fn1533(m, be, b+64, aH, b+124, dA+50802)
	a = m.M
	switch dB + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aA
	}
N:
	bl = aI + 1
	if bl != V {
		aI = bl
		goto aw
	}
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bm != 0 {
		X = bm
		goto aC
	}
	dF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[7])))
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bn {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bn + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	X = W
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bo != 0 {
		Z = bo
		goto aE
	}
	dG = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[7])))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = Y
aE:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bq != 0 {
		aa = bq
		goto aG
	}
	dH = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < br {
		goto aH
	}
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(dI))) = br + 1
aH:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	aa = bs
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bt != 0 {
		ab = bt
		goto aI
	}
	dJ = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < bu {
		goto aJ
	}
	dK = m.G5
	*(*int32)(unsafe.Add(a, uint32(dK))) = bu + 1
aJ:
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	ab = bv
aI:
	if 1 < l2 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	bw = (2 - l2) & 3
	if bw == 0 {
		aQ = l2
		goto aK
	}
	aO = l2
	bx = bw
	aP = b + 96 + l2<<2
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dL == 0 {
		S = aO
		goto b
	}
	by = aO + 1
	bz = bx + -1
	if bz != 0 {
		aO = by
		bx = bz
		aP = aP + 4
		goto aL
	}
	aQ = by
aK:
	if uint32(l2+1) < 3 {
		w = aa
		r = X
		ah = ab
		s = Z
		goto j
	}
	p = aQ
	q = b + 96 + aQ<<2
aM:
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if dM == 0 {
		S = p
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dN != 0 {
		goto aN
	}
	S = p + 1
	goto b
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	goto D
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	goto E
af:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a9 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a9 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	goto F
av:
	dD = m.G1
	dE = Fn1534(m, l3, b+64, b+96, l2, V, dD+50802, 1)
	a = m.M
	if dE < 0 {
		goto d
	}
	goto aB
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
aS:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dC<<2))) = aN
	goto N
az:
	aM = *(*int32)(unsafe.Add(a, uint32(bd+aJ)))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	goto N
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dO == 0 {
		goto al
	}
	dP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dP == 0 {
		goto am
	}
	bA = p + 4
	if bA != 2 {
		p = bA
		q = q + 16
		goto aM
	}
	w = aa
	r = X
	ah = ab
	s = Z
	goto j
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bE + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bF + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	if aS != 0 {
		bH = aS
		goto aW
	}
	dQ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bG {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bG + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	bH = ae
aW:
	if aT != 0 {
		bJ = aT
		goto aY
	}
	dR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bJ = af
aY:
	dS = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(dS)))
	if ag < 1073741824 {
		goto a0
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dT
O:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	w = aW
	r = bH
	ah = aW
	s = bJ
	goto j
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aS = ad
	aT = bC
	goto L
au:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bB + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bC = ac
	goto M
a0:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	if ag == 1073741823 {
		goto O
	}
	dU = m.G5
	*(*int32)(unsafe.Add(a, uint32(dU))) = ag + 2
	goto O
ah:
	bO = y + 7192
	goto ai
aj:
	bP = 2
	goto ak
P:
	cW = 0
	E = cW
	v = c
	F = i
	G = 894
	H = cW
	goto i
an:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto a3
	}
	d6 = m.G22
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bU, d7)
	a = m.M
	if d8 == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bV = Fn1488(m, aZ)
	a = m.M
	if bV == 0 {
		goto P
	}
	f = bV
	goto J
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bW {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bW + 1
a4:
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bX {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	A = a0
	b0 = b + 64
	b1 = 3
	t = a1
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ec, b+64, int32(-2147483642), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	if e == 0 {
		ce = m.G1
		Fn1486(m, ce+50705, 889, ce+4243)
		a = m.M
		l = 0
		goto c
	}
	ed = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[9])))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ee)+72))
	if cg == 0 {
		goto a6
	}
	ef = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	d = ef
a7:
	ai = 896
	if d == 0 {
		k = ai
		goto a
	}
	eh = m.G18
	if d == eh {
		goto U
	}
	ei = m.G17
	if d == ei {
		goto U
	}
	ej = m.G5
	if d != ej {
		goto a8
	}
U:
	ek = m.G18
	ci = base.B2i32(d == ek)
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto V
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if ci == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cl + 1
ba:
	cm = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[10])))
	em = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, el, a2, em)
	a = m.M
	if C == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cn {
		g = C
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cn + 1
	g = C
W:
	eq = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[11])))
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cr == 0 {
		goto bc
	}
	es = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, g, cq)
	a = m.M
	u = es
bd:
	if u != 0 {
		goto be
	}
	ak = e
	al = g
	am = 899
	an = c
	goto G
a6:
	eg = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	d = eg
	goto a7
X:
	L = e
	N = 899
	O = c
	goto w
bf:
	cV = 904
	if j == 0 {
		L = e
		N = cV
		O = n
		goto w
	}
	E = e
	v = j
	F = 0
	G = cV
	H = n
	goto i
a:
	cU = m.G1
	Fn1486(m, cU+50705, k, cU+4243)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G12
	if eB == eC {
		goto bg
	}
	j = 0
	cK = b + 64 | 4
	cL = -2147483647
	n = h
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eD = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[12])))
	if o == 0 {
		goto bf
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
bi:
	cN = m.Env.PyObject_Vectorcall(m, n, cK, cL, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cO {
		goto A
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cP
	if cP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cQ {
		goto Y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cR
	if cR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if cN != 0 {
		Q = e
		R = cN
		goto v
	}
	k = 904
	goto a
bj:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		k = ai
		goto a
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF != 0 {
		k = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = ai
	goto a
a8:
	ch = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ch < 0 {
		goto bj
	}
	ci = ch
	goto a9
k:
	cA = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[6])))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ew, a3, ex)
	a = m.M
	if D == 0 {
		goto bk
	}
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cB + 1
	h = D
	goto z
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bl
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, co, eo)
	a = m.M
	if ep == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cp = Fn1488(m, a2)
	a = m.M
	if cp == 0 {
		goto X
	}
	g = cp
	goto W
bc:
	et = m.Env.PyObject_GetAttr(m, g, cq)
	a = m.M
	u = et
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ev, b+64, int32(-2147483642), int32(0))
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cw {
		goto ac
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	if aj == 0 {
		k = 897
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto k
bk:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto ad
	}
	ey = m.G22
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cC, ez)
	a = m.M
	if eA != 0 {
		goto bm
	}
	k = 904
	goto a
ad:
	cD = Fn1488(m, a3)
	a = m.M
	if cD != 0 {
		h = cD
		goto z
	}
	k = 904
	goto a
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bg:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cG {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cG + 1
bn:
	cH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cH + 1
bo:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	j = a5
	cK = b + 64
	cL = 2
	n = a4
	goto bh
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, b, U, dF, V, aD, ba, aE, bb, aF, bc, aG, bd, aH, be, dG int32
	var dH, aI, bf, aJ, aK, aL, bg, bh, aM, aN, bi, dI, bj, bk, dJ, dK int32
	var aO, bl, aP, bm, dL, bn, dM, dN, bo, dO, bp, dP, bq, W, br, dQ int32
	var X, bs, Y, bt, dR, Z, bu, aa, bv, dS, bw, dT, bx, ab, by, aQ int32
	var bz, aR, dU, bA, bB, aS, p, q, dV, dW, dX, dY, bC, r, ac, bD int32
	var bE, ad, bF, bG, bH, ae, bI, aT, aU, aV, aW, bJ, aX, bK, dZ, bL int32
	var d0, bM, bN, d1, af, bO, bP, d2, ag, bQ, bR, d3, bS, d4, bT, ah int32
	var s, ai, t, c, bU, aY, bV, d5, aZ, d6, x, bW, y, d7, bX, bY int32
	var d8, d9, ea, bZ, eb, ec, ed, b0, i, b1, ee, a0, ef, z, b2, b3 int32
	var eg, eh, ei, b4, f, ej, ek, a1, a2, b5, b6, b7, b8, A, b9, ca int32
	var u, cb, B, cc, cd, ce, cf, cg, el, em, e, ch, ci, cj, ck, cl int32
	var cm, cn, en, co, eo, cp, ep, eq, d, aj, er, es, et, eu, cq, cr int32
	var cs, ct, cu, cv, ev, a3, ew, C, cw, cx, ex, ey, ez, cy, g, eA int32
	var cz, eB, cA, eC, eD, v, cB, cC, eE, eF, ak, cD, cE, cF, cG, cH int32
	var cI, cJ, eG, a4, eH, D, cK, cL, eI, eJ, eK, cM, cN, cO, h, eL int32
	var eM, a5, a6, cP, cQ, cR, cS, j, cT, cU, n, eN, o, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, k, c3, c4, c5, a7, E, w, F, G, H, c6 int32
	var c7, al, am, an, ao, c8, c9, I, J, K, L, N, O, da, db, P int32
	var ap, dc, a8, Q, R, dd, de, l, aq, df, dg, ar, dh, di, as, dj int32
	var dk, at, dl, dm, au, dn, do, av, dp, dq, S, aw, eO, eP, eQ, ax int32
	var dr, ds, ay, dt, du, az, dv, dw, aA, dx, dy, aB, dz, dA, aC, dB int32
	var dC, dD, T int32
	var a9, eR, eS, eT int64
	_, _, _ = d7, ea, eQ
	dE = m.G0
	b = dE - 128
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	U = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dF
	eR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	if l3 == 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto d
	}
	if V == 0 {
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
		goto F
	case 4:
		goto G
	case 5:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 40265
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	d7 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ai
	}
	bX = y + 6718
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	if l2 < 2 {
		goto ak
	}
	bY = 5
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, y+124398, b)
	a = m.M
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	if du != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dv {
		goto m
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dw
	if dw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dx {
		goto n
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dy
	if dy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dz {
		goto o
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dA
	if dA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aC == 0 {
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dB {
		goto p
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dC
	if dC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
p:
	dD = m.G1
	Fn1486(m, dD+40151, 944, dD+4243)
	a = m.M
	T = 0
f:
	m.G0 = b + 128
	return T
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dr {
		goto e
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ds
	if ds != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 40265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 27538
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aw+124398, b+32)
	a = m.M
	goto d
am:
	S = p + 2
	goto b
an:
	S = p + 3
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dg
	if dg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto r
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto u
	}
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto u
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = do
	if do != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		T = l
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		T = l
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		T = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	T = l
	goto f
v:
	dd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dd {
		l = R
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = de
	if de != 0 {
		l = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = R
	goto c
g:
	dc = m.G1
	Fn1486(m, dc+40151, ap, dc+4243)
	a = m.M
	a8 = 0
	if P == a8 {
		l = a8
		goto c
	}
	Q = P
	R = a8
	goto v
w:
	da = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < da {
		P = L
		ap = N
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		P = L
		ap = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	ap = N
	goto g
h:
	if K == 0 {
		P = I
		ap = J
		goto g
	}
	L = I
	N = J
	O = K
	goto w
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c8 {
		I = al
		J = an
		K = ao
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c9
	if c9 != 0 {
		I = al
		J = an
		K = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	I = al
	J = an
	K = ao
	goto h
i:
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto I
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if F == 0 {
		I = E
		J = G
		K = H
		goto h
	}
	al = E
	am = F
	an = G
	ao = H
	goto H
J:
	a7 = 0
	E = a7
	w = c
	F = a7
	G = 957
	H = a7
	goto i
x:
	b1 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[18])))
	ef = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ee, a0, ef)
	a = m.M
	if z == 0 {
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b2 {
		f = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 + 1
	f = z
K:
	ej = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ek = m.G12
	if ej == ek {
		goto ap
	}
	A = f
	b9 = b + 68
	ca = -2147483647
	u = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	cb = 0
	B = Fn1478(m, A, b9, ca, cb)
	a = m.M
	if u == cb {
		goto y
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto y
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		goto L
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto ar
	}
	cg = 0
	E = cg
	w = c
	F = i
	G = 960
	H = cg
	goto i
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto at
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bZ, ec)
	a = m.M
	if ed == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	b0 = Fn1488(m, aZ)
	a = m.M
	if b0 == 0 {
		goto J
	}
	i = b0
	goto x
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
au:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[19])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aZ, d6)
	a = m.M
	if x == 0 {
		goto as
	}
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bW {
		i = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bW + 1
	i = x
	goto x
B:
	r = 0
	switch l2 + -2 {
	case 0:
		aT = r
		aU = r
		aV = r
		goto M
	case 1:
		bG = r
		bH = r
		goto N
	case 2:
		bE = r
		goto O
	case 3:
		goto av
	default:
		goto ah
	}
C:
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+87)))
	if dH&4 == 0 {
		goto aw
	}
	aI = l2 << 2
	bf = l1 + aI
	aJ = b + 64 + aI
	aK = 0
ax:
	aL = aK << 2
	bg = *(*int32)(unsafe.Add(a, uint32(l3+16+aL)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bh == 0 {
		goto ay
	}
	aM = aJ + 4
	aN = b + 96 + aI
	bi = bh
az:
	dI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dI == bg {
		goto aA
	}
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bk != 0 {
		aM = aM + bj
		aN = aN + bj
		bi = bk
		goto az
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dJ = m.G1
	dK = Fn1533(m, bg, b+64, aJ, b+124, dJ+40265)
	a = m.M
	switch dK + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aB
	}
P:
	bn = aK + 1
	if bn != V {
		aK = bn
		goto ax
	}
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bo != 0 {
		W = bo
		goto aD
	}
	dO = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bp {
		goto aE
	}
	dP = m.G5
	*(*int32)(unsafe.Add(a, uint32(dP))) = bp + 1
aE:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	W = bq
aD:
	br = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if br != 0 {
		Y = br
		goto aF
	}
	dQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[7])))
	bs = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	Y = X
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bt != 0 {
		aa = bt
		goto aH
	}
	dR = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = Z
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bv != 0 {
		ab = bv
		goto aJ
	}
	dS = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < bw {
		goto aK
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = bw + 1
aK:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	ab = bx
aJ:
	if 1 < l2 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	by = (2 - l2) & 3
	if by == 0 {
		aS = l2
		goto aL
	}
	aQ = l2
	bz = by
	aR = b + 96 + l2<<2
aM:
	dU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if dU == 0 {
		S = aQ
		goto b
	}
	bA = aQ + 1
	bB = bz + -1
	if bB != 0 {
		aQ = bA
		bz = bB
		aR = aR + 4
		goto aM
	}
	aS = bA
aL:
	if uint32(l2+1) < 3 {
		ah = W
		s = Y
		ai = ab
		t = aa
		goto j
	}
	p = aS
	q = b + 96 + aS<<2
aN:
	dV = *(*int32)(unsafe.Add(a, uint32(q)))
	if dV == 0 {
		S = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if dW != 0 {
		goto aO
	}
	S = p + 1
	goto b
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < be {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = be + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	goto C
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	goto D
F:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bc {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	goto E
G:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bb {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bb + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	goto F
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ba {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	goto G
aw:
	dM = m.G1
	dN = Fn1534(m, l3, b+64, b+96, l2, V, dM+40265, 1)
	a = m.M
	if dN < 0 {
		goto d
	}
	goto aC
aB:
	aP = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bm = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bm + 1
aU:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+dL<<2))) = aP
	goto P
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(bf+aL)))
	bl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bl {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bl + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	goto P
aO:
	dX = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if dX == 0 {
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if dY == 0 {
		goto an
	}
	bC = p + 4
	if bC != 2 {
		p = bC
		q = q + 16
		goto aN
	}
	ah = W
	s = Y
	ai = ab
	t = aa
	goto j
M:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bJ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bK {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bK + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	if aT != 0 {
		bN = aT
		goto aY
	}
	dZ = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bL {
		goto aZ
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bL + 1
aZ:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = bM
aY:
	if aU != 0 {
		bP = aU
		goto a0
	}
	d1 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[7])))
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bO + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = af
a0:
	if aV != 0 {
		bR = aV
		goto a2
	}
	d2 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[7])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bQ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	bR = ag
a2:
	d3 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bS {
		goto a4
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = bS + 1
a4:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bT
	ah = bN
	s = bP
	ai = bT
	t = bR
	goto j
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	aT = ae
	aU = bG
	aV = bH
	goto M
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	bG = ad
	bH = bE
	goto N
av:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	bE = ac
	goto O
ai:
	bX = y + 7192
	goto aj
ak:
	bY = 2
	goto al
Q:
	c5 = 0
	E = c5
	w = c
	F = i
	G = 960
	H = c5
	goto i
ao:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a8
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, b3, eh)
	a = m.M
	if ei == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	b4 = Fn1488(m, a0)
	a = m.M
	if b4 == 0 {
		goto Q
	}
	f = b4
	goto K
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b5 + 1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b6 + 1
ba:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto R
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	A = a1
	b9 = b + 64
	ca = 2
	u = a2
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, em, b+64, int32(-2147483642), int32(0))
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	cl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	if e == 0 {
		cn = m.G1
		Fn1486(m, cn+40151, 955, cn+4243)
		a = m.M
		l = 0
		goto c
	}
	en = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[9])))
	eo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if cp == 0 {
		goto bb
	}
	ep = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, co)
	a = m.M
	d = ep
bc:
	aj = 962
	if d == 0 {
		k = aj
		goto a
	}
	er = m.G18
	if d == er {
		goto V
	}
	es = m.G17
	if d == es {
		goto V
	}
	et = m.G5
	if d != et {
		goto bd
	}
V:
	eu = m.G18
	cr = base.B2i32(d == eu)
be:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if cr == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
bf:
	cv = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ev, a3, ew)
	a = m.M
	if C == 0 {
		goto bg
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cw {
		g = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cw + 1
	g = C
X:
	eA = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[11])))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if cA == 0 {
		goto bh
	}
	eC = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, g, cz)
	a = m.M
	v = eC
bi:
	if v != 0 {
		goto bj
	}
	al = e
	am = g
	an = 965
	ao = c
	goto H
bb:
	eq = m.Env.PyObject_GetAttr(m, e, co)
	a = m.M
	d = eq
	goto bc
Y:
	L = e
	N = 965
	O = c
	goto w
bk:
	c4 = 970
	if j == 0 {
		L = e
		N = c4
		O = n
		goto w
	}
	E = e
	w = j
	F = 0
	G = c4
	H = n
	goto i
a:
	c3 = m.G1
	Fn1486(m, c3+40151, k, c3+4243)
	a = m.M
	Q = e
	R = 0
	goto v
z:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G12
	if eL == eM {
		goto bl
	}
	j = 0
	cT = b + 64 | 4
	cU = -2147483646
	n = h
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	eN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[21])))
	if o == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cV {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cV + 1
bn:
	cW = m.Env.PyObject_Vectorcall(m, n, cT, cU, o)
	a = m.M
	if j == 0 {
		goto A
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cX {
		goto A
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto aa
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	if cW != 0 {
		Q = e
		R = cW
		goto v
	}
	k = 970
	goto a
bo:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		k = aj
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aj
	goto a
bd:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if cq < 0 {
		goto bo
	}
	cr = cq
	goto be
k:
	cJ = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[19])))
	eH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, eG, a4, eH)
	a = m.M
	if D == 0 {
		goto bp
	}
	cK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cK {
		h = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cK + 1
	h = D
	goto z
bg:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bq
	}
	ex = m.G22
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_GivenExceptionMatches(m, cx, ey)
	a = m.M
	if ez == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cy = Fn1488(m, a3)
	a = m.M
	if cy == 0 {
		goto Y
	}
	g = cy
	goto X
bh:
	eD = m.Env.PyObject_GetAttr(m, g, cz)
	a = m.M
	v = eD
	goto bi
bj:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ak = m.Env.PyObject_VectorcallMethod(m, eF, b+64, int32(-2147483642), int32(0))
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	if ak == 0 {
		k = 963
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto k
bp:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto ae
	}
	eI = m.G22
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, cL, eJ)
	a = m.M
	if eK != 0 {
		goto br
	}
	k = 970
	goto a
ae:
	cM = Fn1488(m, a4)
	a = m.M
	if cM != 0 {
		h = cM
		goto z
	}
	k = 970
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bl:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cP {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP + 1
bs:
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
bt:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	j = a6
	cT = b + 64
	cU = 3
	n = a5
	goto bm
}
func Fn3717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dg, b, dh, ax, ay, aX, az, di, dj, w, aj, dk, dl, dm, ak int32
	var aY, I, aA, aZ, al, a0, dn, a1, a2, R, do, am, dp, dq, dr, a3 int32
	var a4, ds, a5, a6, a7, a8, a9, ba, bb, d, bc, dt, x, du, dv, bd int32
	var aB, aC, c, be, bf, dw, aD, dx, S, bg, bh, dy, dz, dA, bi, aE int32
	var y, dB, bj, dC, bk, dD, dE, n, o, bl, bm, dF, dG, an, aF, bn int32
	var bo, bp, bq, T, J, br, bs, bt, p, bu, bv, bw, bx, t, dH, by int32
	var bz, z, dI, bA, bB, bC, f, dJ, bD, bE, A, bF, bG, bH, ao, dK int32
	var bI, B, dL, ap, aG, bJ, bK, bL, bM, K, U, bN, bO, aH, g, bP int32
	var bQ, bR, bS, bT, bU, bV, aq, dM, aI, C, dN, bW, aJ, bX, aK, bY int32
	var dO, D, E, F, e, bZ, aL, aM, aN, V, q, b0, b1, b2, b3, dP int32
	var dQ, dR, dS, b4, b5, b6, b7, b8, b9, ca, dT, cb, dU, cc, dV, dW int32
	var aO, cd, ce, dX, aP, dY, dZ, cf, d0, d1, d2, d3, L, cg, ch, ci int32
	var cj, d4, d5, ck, cl, aQ, d6, d7, d8, d9, W, aR, cm, cn, ea, co int32
	var eb, ec, ed, ee, ef, cp, eg, cq, eh, X, cr, ei, ej, ek, cs, ar int32
	var ct, el, cu, cv, G, em, en, cw, cx, cy, cz, cA, eo, ep, eq, cB int32
	var as, cC, er, cD, cE, H, es, et, cF, cG, cH, cI, eu, ev, r, s int32
	var u, cJ, cK, ew, Y, ex, ey, ez, eA, eB, cL, cM, cN, Z, aS, cO int32
	var cP, cQ, v, cR, cS, eC, aa, eD, eE, eF, eG, eH, cT, cU, cV, ab int32
	var aT, cW, cX, cY, h, i, j, k, l, at, cZ, c0, ac, ad, ae, af int32
	var ag, au, c1, c2, av, c3, c4, c5, N, O, ah, P, Q, c6, c7, c8 int32
	var c9, da, db, dc, dd, aw, de, df, ai int32
	var eI, aU, aV int64
	_, _, _, _, _, _, _ = dm, do, dr, ek, em, eq, es
	aW = 0
	dg = m.G0
	b = dg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aW
	dh = m.G1
	eI = *(*int64)(unsafe.Add(a, uint32(dh)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eI
	if l3 == aW {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax < 0 {
		goto c
	}
	if ax == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 39337
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 124857
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, am+124398, b+32)
	a = m.M
c:
	bb = m.G1
	Fn3445(m, bb+39324, 1028, bb+4445)
	a = m.M
	ai = 0
e:
	m.G0 = b + 112
	return ai
h:
	if N == 0 {
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c7
	if c7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	if Q == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	if P == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		ai = O
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < de {
		ai = O
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = df
	if df != 0 {
		ai = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = O
	goto e
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == 0 {
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		goto l
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c2
	if c2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c3 {
		goto m
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c4
	if c4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	c5 = m.G1
	Fn3445(m, c5+39324, af, c5+4445)
	a = m.M
	N = ac
	O = 0
	ah = ad
	P = ae
	Q = ag
	goto h
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		ac = h
		ad = i
		ae = j
		af = k
		ag = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	ac = h
	ad = i
	ae = j
	af = k
	ag = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		x = I
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bc + 1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = dt
ab:
	du = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = m.G27
	if du != dv {
		goto ac
	}
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		c = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bd + 1
	c = x
D:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	bf = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	aD = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	dx = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aD, dx)
	a = m.M
	if S == be {
		goto ad
	}
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bg + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	y = S
af:
	dB = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[25])))
	dC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bk == 0 {
		goto ag
	}
	dD = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, y, bj)
	a = m.M
	n = dD
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	o = 1035
	if n != 0 {
		goto ai
	}
	r = 0
	s = o
b:
	h = c
	i = d
	j = r
	k = s
	l = 0
	goto a
E:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+152))
	a5 = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, al, 0)
	a = m.M
	if a5 != 0 {
		d = a5
		goto C
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		a9 = a6
		goto aj
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	a9 = a8
aj:
	ba = 0
	h = ba
	i = a9
	j = 0
	k = 1028
	l = ba
	goto a
ak:
	if w == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aZ = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[26])))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[27])))
	if a0 < 1 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dn != 12 {
		goto E
	}
	a1 = m.G1
	a2 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27]))) = a2
	R = *(*int32)(unsafe.Add(a, uint32(a1+972676+a2<<2)+3680))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	do = m.Env.PyObject_Init(m, R, al)
	a = m.M
	m.Env.PyObject_GC_Track(m, R)
	a = m.M
	d = R
	goto C
z:
	if l2 != 1 {
		goto aa
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	I = ak
	goto n
A:
	az = 0
	di = m.G1
	dj = Fn3571(m, l3, l1+l2<<2, b+88, az, b+84, l2, ax, di+39337, az)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dj < az {
		goto ak
	}
	if l2 != 0 {
		I = w
		goto n
	}
	if w != 0 {
		I = w
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj + 39337
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj + 124857
	dk = m.G15
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, aj+124398, b+64)
	a = m.M
	goto c
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	goto A
ac:
	aB = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB != 0 {
		c = aB
		goto D
	}
	aC = 0
	ac = aC
	ad = d
	ae = aC
	af = 1034
	ag = aC
	goto d
o:
	aT = 1038
	cW = m.G1
	Fn3445(m, cW+33798, aT, cW+4445)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cX {
		goto F
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cY
	if cY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
an:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cS + 1
ao:
	eC = m.G2
	aa = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	eE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[29])))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	eG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	eH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[32])))
	cT = Fn3583(m, eD, eC+1807, eE, v, eF, eG, eH)
	a = m.M
	if cT == 0 {
		ab = v
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cT
	ah = d
	P = e
	Q = g
	goto h
p:
	aS = 1040
	cO = m.G1
	Fn3445(m, cO+33798, aS, cO+4445)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cP {
		goto I
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cQ
	if cQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cK + 1
aq:
	ew = m.G2
	Y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	cL = Fn3583(m, ex, ew+1806, ey, u, ez, eA, eB)
	a = m.M
	if cL == 0 {
		Z = u
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	N = c
	O = cL
	ah = d
	P = e
	Q = g
	goto h
ad:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto L
	}
	dy = m.G22
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bh, dz)
	a = m.M
	if dA != 0 {
		goto ar
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	r = bi
	s = 1035
	goto b
L:
	aE = Fn3464(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE != 0 {
		y = aE
		goto af
	}
	r = 0
	s = 1035
	goto b
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
ag:
	dE = m.Env.PyObject_GetAttr(m, y, bj)
	a = m.M
	n = dE
	goto ah
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto M
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dG = m.G12
	if dF == dG {
		goto as
	}
	T = n
	J = 0
	br = b + 92
	bs = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bt = 0
	p = Fn3456(m, T, br, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if J == bt {
		goto q
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto q
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	if p == t {
		r = t
		s = o
		goto b
	}
	dH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[34])))
	z = m.Env.X_PyType_Lookup(m, by, bz)
	a = m.M
	if z == 0 {
		goto au
	}
	dI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dI)+136))
	if bA != 0 {
		goto av
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		f = z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
	f = z
O:
	dJ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[35])))
	A = m.Env.X_PyType_Lookup(m, bD, bE)
	a = m.M
	if A == 0 {
		goto aw
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+136))
	if bG != 0 {
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bI = bF
	B = A
az:
	dL = m.G12
	if bI == dL {
		goto aA
	}
	K = 0
	U = B
	bN = b + 92
	bO = -2147483648
aB:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	g = Fn3456(m, U, bN, bO, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if K == aH {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto r
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
r:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
P:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	if g == bT {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	aI = dM
aC:
	C = *(*int32)(unsafe.Add(a, uint32(aI)))
	if C == 0 {
		goto aD
	}
	dN = m.G5
	if C != dN {
		goto aE
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bW != 0 {
		aI = bW
		goto aC
	}
	aJ = 0
	D = aJ
	E = aJ
	F = aJ
aF:
	e = m.Env.PySequence_List(m, g)
	a = m.M
	if e != 0 {
		goto aG
	}
	bZ = m.G1
	Fn3445(m, bZ+39324, 1036, bZ+4445)
	a = m.M
	Fn3446(m, aq, b+104, b+108, b+100)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	V = m.Env.PyTuple_FromArray(m, b+88, int32(3))
	a = m.M
	if V == 0 {
		goto t
	}
	q = Fn3494(m, f, V, 0)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		goto S
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b3
	if b3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	if q == 0 {
		goto t
	}
	dP = m.G18
	if q == dP {
		goto T
	}
	dQ = m.G17
	if q == dQ {
		goto T
	}
	dR = m.G5
	if q != dR {
		goto aH
	}
T:
	dS = m.G18
	aO = base.B2i32(q == dS)
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	if aO < 0 {
		goto t
	}
	if aO != 0 {
		goto aJ
	}
	dX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3484(m, dX, aL, aM, aN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
t:
	Fn3447(m, aq, E, D, F)
	a = m.M
	h = c
	i = d
	j = 0
	k = o
	l = g
	goto a
as:
	an = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bo + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto V
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	T = an
	J = aF
	br = b + 88
	bs = 2
	goto at
au:
	eu = m.G4
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	m.Env.PyErr_SetObject(m, ev, bz)
	a = m.M
	r = t
	s = o
	goto b
av:
	bC = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, z, p, by)
	a = m.M
	if bC == 0 {
		r = t
		s = o
		goto b
	}
	f = bC
	goto O
f:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[36])))
	if c == d7 {
		goto aM
	}
	d8 = m.G5
	if c == d8 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d9 != 1 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = W & 32
	cm = int32(uint32(W)>>2) & 7
	if cm == 1 {
		goto aN
	}
	if cm != 2 {
		goto aO
	}
	if aR == 0 {
		goto aP
	}
	if W&64 != 0 {
		goto aQ
	}
	cn = 28
aR:
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+cn))))
	X = ea
g:
	if X != 46 {
		goto u
	}
aM:
	if e != 0 {
		goto aS
	}
	cr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cr + 25447
	ei = m.G41
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cr+9011, b)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1038
	l = g
	goto a
aJ:
	Fn3426(m, aL)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn3426(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ
	Fn3426(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	Fn3447(m, aq, E, D, F)
	a = m.M
	goto f
s:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		r = t
		s = o
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		r = t
		s = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = t
	s = o
	goto b
aw:
	d4 = m.G4
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	m.Env.PyErr_SetObject(m, d5, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto s
ax:
	ao = m.T0[bG].(func(*base.Module, int32, int32, int32) int32)(m, A, p, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	if ao == 0 {
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bI = dK
	B = ao
	goto az
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ + 1
aT:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bK {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bK + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto W
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	K = aG
	U = ap
	bN = b + 88
	bO = 1
	goto aB
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
aV:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY + 1
aW:
	dO = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	E = aK
	F = dO
	goto aF
v:
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto X
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if L == 0 {
		h = c
		i = d
		j = e
		k = o
		l = g
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ci {
		goto f
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cj
	if cj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
aX:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12755)
	a = m.M
	if dZ != 0 {
		goto Y
	}
	cf = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, f, cb, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cf != 0 {
		L = cf
		goto v
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto Y
	}
	d1 = m.G1
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+51292)
	a = m.M
Y:
	L = 0
	goto v
aH:
	dW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aO = dW
	goto aI
aG:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if E == b4 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto y
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	dT = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[37])))
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(dU)+64))
	if cc != 0 {
		goto aX
	}
	dV = m.Env.PyObject_Call(m, f, cb, int32(0))
	a = m.M
	L = dV
	goto v
u:
	if e != 0 {
		goto aY
	}
	cA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + 25447
	eo = m.G41
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, cA+9011, b+16)
	a = m.M
	h = c
	i = d
	j = 0
	k = 1040
	l = g
	goto a
aO:
	if aR == 0 {
		goto aZ
	}
	if W&64 != 0 {
		goto a0
	}
	cp = 28
a1:
	cq = c + cp
a2:
	eh = *(*int32)(unsafe.Add(a, uint32(cq)))
	X = eh
	goto g
aP:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	X = ef
	goto g
aN:
	if aR == 0 {
		goto a3
	}
	if W&64 != 0 {
		goto a4
	}
	co = 28
a5:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c+co))))
	X = eb
	goto g
aQ:
	cn = 20
	goto aR
a3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	X = ed
	goto g
a4:
	co = 20
	goto a5
aZ:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cq = eg
	goto a2
a0:
	cp = 20
	goto a1
aS:
	cs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[38])))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[39])))
	if ct < 1 {
		goto a6
	}
	el = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if el == 28 {
		cu = m.G1
		cv = ct + -1
		*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[39]))) = cv
		G = *(*int32)(unsafe.Add(a, uint32(cu+972676+cv<<2)+3716))
		*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
		aU = 0
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = aU
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = aU
		*(*int64)(unsafe.Add(a, uint32(G))) = aU
		em = m.Env.PyObject_Init(m, G, ar)
		a = m.M
		m.Env.PyObject_GC_Track(m, G)
		a = m.M
		v = G
		goto G
	}
a6:
	en = *(*int32)(unsafe.Add(a, uint32(ar)+152))
	cw = m.T0[en].(func(*base.Module, int32, int32) int32)(m, ar, 0)
	a = m.M
	if cw != 0 {
		v = cw
		goto G
	}
	cx = m.G5
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < cy {
		ab = cx
		goto o
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = cy + 1
	ab = cz
	goto o
aY:
	cB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[40])))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[41])))
	if cC < 1 {
		goto a7
	}
	er = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if er == 28 {
		cD = m.G1
		cE = cC + -1
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[41]))) = cE
		H = *(*int32)(unsafe.Add(a, uint32(cD+972676+cE<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(H)+24)) = 0
		aV = 0
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = aV
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = aV
		*(*int64)(unsafe.Add(a, uint32(H))) = aV
		es = m.Env.PyObject_Init(m, H, as)
		a = m.M
		m.Env.PyObject_GC_Track(m, H)
		a = m.M
		u = H
		goto J
	}
a7:
	et = *(*int32)(unsafe.Add(a, uint32(as)+152))
	cF = m.T0[et].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	if cF != 0 {
		u = cF
		goto J
	}
	cG = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		Z = cG
		goto p
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = cH + 1
	Z = cI
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aS
	l = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	h = c
	i = d
	j = e
	k = aT
	l = g
	goto a
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aI, c5, R, aJ, ah, aK, ai, aL, c6, c7, aj, aM, ak, aN int32
	var S, c8, c9, da, db, dc, aO, al, am, aP, dd, aQ, aR, an, v, w int32
	var de, df, dg, dh, aS, di, dj, c, dk, dl, dm, dn, e, do, aT, dp int32
	var aU, dq, dr, i, x, T, ds, aV, dt, aW, du, dv, j, aX, aY, dw int32
	var U, dx, dy, dz, aZ, k, a0, a1, a2, dA, dB, dC, a3, C, a4, a5 int32
	var dD, dE, ao, ap, a6, a7, a8, a9, ba, bb, aq, D, E, bc, bd, be int32
	var bf, bg, ar, bh, bi, bj, dF, bk, dG, bl, dH, dI, s, dJ, dK, bm int32
	var bn, bo, bp, bq, dL, as, dM, F, br, bs, dN, dO, dP, bt, l, bu int32
	var dQ, at, dR, G, bv, bw, dS, dT, dU, bx, h, dV, by, dW, bz, dX int32
	var dY, y, H, dZ, d0, au, av, bA, bB, bC, bD, I, z, bE, bF, d1 int32
	var d2, n, bG, bH, bI, bJ, bK, bL, J, bM, K, bN, bO, bP, bQ, d3 int32
	var d4, V, bR, bS, bT, bU, bV, bW, d5, bX, d6, bY, d7, d8, t, d9 int32
	var ea, bZ, b0, b1, eb, b2, ec, b3, ed, ee, f, b4, b5, b6, ef, eg int32
	var W, b7, aw, b8, b9, ca, cb, cc, cd, eh, ei, X, ce, cf, cg, ch int32
	var ci, cj, ej, ax, ek, L, ck, cl, el, em, en, cm, A, eo, ep, Y int32
	var cn, co, cp, cq, cr, cs, eq, ct, er, cu, es, et, g, cv, cw, cx int32
	var eu, ev, Z, cy, ay, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, N int32
	var O, az, aA, aB, aC, aa, ab, cJ, cK, aD, aE, aF, cL, o, p, q int32
	var r, u, cM, cN, cO, cP, cQ, cR, cS, cT, aG, aH, d, cU, B, ac int32
	var cV, cW, ad, cX, cY, P, ae, ew, ex, ey, af, cZ, c0, ag, c1, c2 int32
	var c3, Q int32
	var ez int64
	_, _ = da, ey
	c4 = m.G0
	b = c4 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aI = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c5
	ez = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	if l3 == 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto u
	}
	aJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto v
	case 2:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 45039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27538
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, S+124398, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ag == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c1 {
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c2
	if c2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
j:
	c3 = m.G1
	Fn4106(m, c3+45023, 503, c3+3479)
	a = m.M
	Q = 0
g:
	m.G0 = b + 96
	return Q
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if af == 0 {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		goto f
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c0
	if c0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 45039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 27538
	ew = m.G15
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ae+124398, b+32)
	a = m.M
	goto e
ae:
	P = v + 2
	goto b
af:
	P = v + 3
	goto b
h:
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[44])))
	dl = m.Env.PyObject_HasAttrWithError(m, c, dk)
	a = m.M
	switch dl + 1 {
	case 0:
		d = 507
		goto a
	case 1:
		goto ag
	default:
	}
	dF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[45])))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bl == 0 {
		goto ah
	}
	dH = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	s = dH
ai:
	if s != 0 {
		goto aj
	}
	d = 510
a:
	cU = m.G1
	Fn4106(m, cU+45023, d, cU+3479)
	a = m.M
	B = 0
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		goto k
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cW
	if cW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		Q = B
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		Q = B
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	Q = B
	goto g
x:
	aO = (2 - l2) & 3
	if aO == 0 {
		an = l2
		goto ak
	}
	al = l2
	am = b + 64 + l2<<2
	aP = aO
al:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		P = al
		goto b
	}
	aQ = al + 1
	aR = aP + -1
	if aR != 0 {
		al = aQ
		am = am + 4
		aP = aR
		goto al
	}
	an = aQ
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	v = an
	w = b + 64 + an<<2
am:
	de = *(*int32)(unsafe.Add(a, uint32(w)))
	if de == 0 {
		P = v
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if df != 0 {
		goto an
	}
	P = v + 1
	goto b
ab:
	db = m.G1
	dc = Fn4198(m, l3, aJ, b+80, b+64, l2, R, db+45039)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c6 = m.G1
	c7 = Fn4198(m, l3, aJ, b+80, b+64, l2, R, c6+45039)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aK + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto v
an:
	dg = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dg == 0 {
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dh == 0 {
		goto af
	}
	aS = v + 4
	if aS != 2 {
		v = aS
		w = w + 16
		goto am
	}
	goto h
l:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aG
	goto a
c:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if q == 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cO {
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cP
	if cP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if r == 0 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto n
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if p == 0 {
		d = o
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		d = o
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		d = o
		goto a
	}
	aG = o
	aH = p
	goto l
o:
	cL = 0
	o = aD
	p = aE
	q = cL
	r = cL
	u = aF
	goto c
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cJ {
		d = aa
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cK
	if cK == 0 {
		aG = aa
		aH = ab
		goto l
	}
	d = aa
	goto a
A:
	aD = 511
	aE = 0
	aF = c
	goto o
p:
	o = az
	p = aA
	q = 0
	r = aB
	u = aC
	goto c
ag:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[46])))
	e = Fn4103(m, dn)
	a = m.M
	if e == 0 {
		d = 508
		goto a
	}
	do = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[47])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if aU == 0 {
		goto as
	}
	dq = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, c, aT)
	a = m.M
	i = dq
at:
	x = 0
	T = 509
	if i == x {
		aD = T
		aE = x
		aF = e
		goto o
	}
	ds = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[48])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if aW == 0 {
		goto au
	}
	du = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, i, aV)
	a = m.M
	j = du
av:
	if j != 0 {
		goto aw
	}
	o = T
	p = x
	q = i
	r = 0
	u = e
	goto c
as:
	dr = m.Env.PyObject_GetAttr(m, c, aT)
	a = m.M
	i = dr
	goto at
au:
	dv = m.Env.PyObject_GetAttr(m, i, aV)
	a = m.M
	j = dv
	goto av
aw:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	dw = m.G1
	U = m.Env.PyObject_Str(m, j)
	a = m.M
	if U == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[49])))
	dy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dz = m.G27
	if dy == dz {
		k = U
		goto ax
	}
	aZ = Fn4241(m, U, dx)
	a = m.M
	if aZ == 0 {
		az = T
		aA = x
		aB = j
		aC = e
		goto p
	}
	k = aZ
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a2 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	C = Fn4245(m, b+80, 3, dC+48, a3<<25>>31+int32(uint32(a3)>>2)&7)
	a = m.M
	if C == 0 {
		o = 508
		p = x
		q = k
		r = 0
		u = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G12
	if dD == dE {
		goto ay
	}
	ba = -2147483647
	bb = b + 76
	aq = 0
	D = e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	E = Fn4115(m, D, bb, ba)
	a = m.M
	Fn4091(m, aq)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	bg = 508
	if E == 0 {
		d = bg
		goto a
	}
	ar = 0
	Fn4154(m, E, ar, ar, ar)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		d = bg
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	bj = 508
	if bi == 0 {
		aG = bj
		aH = E
		goto l
	}
	d = bj
	goto a
ay:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aB:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	ba = 2
	bb = b + 72
	aq = ap
	D = ao
	goto az
ah:
	dI = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	s = dI
	goto ai
aj:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[52])))
	bm = Fn4277(m, s, dK)
	a = m.M
	if !(0 <= bm) {
		aa = 510
		ab = s
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if bm == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aC:
	bq = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	as = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[54])))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dL, as, dM)
	a = m.M
	if F == 0 {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		l = F
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = br + 1
	l = F
I:
	bu = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[53])))
	at = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[55])))
	dR = *(*int32)(unsafe.Add(a, uint32(at)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, at, dR)
	a = m.M
	if G == 0 {
		goto aE
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		h = G
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bv + 1
	h = G
J:
	dV = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[45])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bz == 0 {
		goto aF
	}
	dX = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	y = dX
aG:
	H = 511
	if y != 0 {
		goto aH
	}
	o = H
	p = h
	q = 0
	r = l
	u = c
	goto c
d:
	az = N
	aA = O
	aB = l
	aC = c
	goto p
K:
	N = 511
	O = 0
	goto d
L:
	aD = 515
	aE = 0
	aF = c
	goto o
aI:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cH {
		N = H
		O = J
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cI
	if cI != 0 {
		N = H
		O = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	N = H
	O = J
	goto d
i:
	d5 = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[45])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bY == 0 {
		goto aJ
	}
	d7 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	t = d7
aK:
	if t != 0 {
		goto aL
	}
	d = 512
	goto a
aD:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aM
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bs, dO)
	a = m.M
	if dP == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bt = Fn4119(m, as)
	a = m.M
	if bt == 0 {
		goto A
	}
	l = bt
	goto I
aE:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto aN
	}
	dS = m.G22
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bw, dT)
	a = m.M
	if dU == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bx = Fn4119(m, at)
	a = m.M
	if bx == 0 {
		goto K
	}
	h = bx
	goto J
aF:
	dY = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	y = dY
	goto aG
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d0 = m.G12
	if dZ == d0 {
		goto aO
	}
	I = h
	z = 0
	bE = b + 84
	bF = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d2
	n = Fn4115(m, I, bE, bF)
	a = m.M
	if z == 0 {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	J = 0
	if n == J {
		N = H
		O = J
		goto d
	}
	bM = 0
	K = Fn4217(m, l, n, bM)
	a = m.M
	if K == bM {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, d4, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto R
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	if V != 0 {
		goto aQ
	}
	d = 511
	goto a
aO:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bA + 1
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bB + 1
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	I = au
	z = av
	bE = b + 80
	bF = 3
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto i
aJ:
	d8 = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	t = d8
	goto aK
aL:
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	bZ = Fn4277(m, t, ea)
	a = m.M
	if !(0 <= bZ) {
		aa = 512
		ab = t
		goto z
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if bZ == 0 {
		goto r
	}
	eb = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[59])))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if b3 == 0 {
		goto aT
	}
	ed = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, c, b2)
	a = m.M
	f = ed
aU:
	b4 = 513
	if f == 0 {
		d = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aV:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	W = m.Env.PyObject_VectorcallMethod(m, eg, b+80, int32(-2147483647), b6)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto s
	}
	aw = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		b9 = aw
		goto aW
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8
aW:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if W == 0 {
		d = b4
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto r
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cd + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dj
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	X = m.Env.PyObject_VectorcallMethod(m, ei, b+80, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if X != 0 {
		goto aY
	}
	d = 514
	goto a
aT:
	ee = m.Env.PyObject_GetAttr(m, c, b2)
	a = m.M
	f = ee
	goto aU
aY:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aZ:
	cj = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[53])))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[62])))
	ek = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ej, ax, ek)
	a = m.M
	if L == 0 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ck {
		A = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ck + 1
	A = L
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, ep, b+80, int32(-2147483646), int32(0))
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto X
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		goto Y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if Y != 0 {
		goto a1
	}
	d = 515
	goto a
a0:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto a2
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, cl, em)
	a = m.M
	if en == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cm = Fn4119(m, ax)
	a = m.M
	if cm == 0 {
		goto L
	}
	A = cm
	goto W
a1:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cr {
		goto Z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cs
	if cs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Z:
	eq = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[59])))
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if cu == 0 {
		goto a3
	}
	es = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	g = es
a4:
	cv = 516
	if g == 0 {
		d = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cw + 1
a5:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cx
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	Z = m.Env.PyObject_VectorcallMethod(m, ev, b+80, int32(-2147483647), cx)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cy {
		goto t
	}
	ay = cy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		cA = ay
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto t
	}
	cA = cz
a6:
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if Z == 0 {
		d = cv
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	cE = m.G5
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		B = cE
		goto w
	}
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(cG))) = cF + 1
	B = cG
	goto w
a3:
	et = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	g = et
	goto a4
}
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dh, b, aT, di, X, aU, ap, aV, aq, aW, dj, dk, ar, aX, as, aY int32
	var Y, dl, dm, dn, do, dp, aZ, at, au, a0, dq, a1, a2, av, z, A int32
	var dr, ds, dt, du, a3, a4, v, h, dv, aw, dw, H, a5, a6, dx, dy int32
	var dz, a7, l, dA, a8, dB, a9, dC, dD, k, ba, bb, bc, dE, ax, dF int32
	var I, bd, be, dG, dH, dI, bf, B, dJ, dK, ay, az, bg, bh, bi, bj int32
	var J, bk, C, bl, c, bm, bn, bo, bp, bq, br, bs, dL, aA, dM, K int32
	var bt, bu, bv, dN, dO, dP, aB, dQ, aC, L, bw, dR, dS, bx, Z, by int32
	var dT, bz, dU, dV, dW, bA, aa, bB, bC, bD, bE, bF, bG, bH, bI, dX int32
	var aD, dY, N, bJ, bK, dZ, d0, d1, bL, n, d2, bM, d3, bN, d4, d5 int32
	var o, bO, bP, d6, d7, aE, aF, bQ, bR, bS, bT, O, bU, D, bV, d int32
	var bW, bX, bY, bZ, d8, d9, ea, eb, b0, b1, ec, ed, b2, aG, ee, ef int32
	var p, eg, eh, aH, aI, b3, b4, b5, b6, b7, P, aJ, b8, ei, ej, Q int32
	var b9, ca, aK, cb, cc, cd, ek, aL, el, ce, em, en, eo, ep, E, aM int32
	var eq, er, R, cf, cg, aN, ch, ci, cj, es, ck, et, cl, eu, ev, j int32
	var aO, ew, ex, cm, cn, co, q, ey, cp, ez, eA, cq, eB, eC, eD, eE int32
	var cr, cs, i, ct, cu, cv, cw, cx, cy, cz, eF, aP, eG, S, cA, cB int32
	var eH, eI, eJ, cC, w, eK, cD, cE, eL, eM, cF, ab, cG, eN, eO, eP int32
	var eQ, cH, ac, cI, cJ, cK, cL, cM, T, cN, cO, cP, cQ, cR, aQ, aR int32
	var e, f, g, cS, cT, ad, ae, af, ag, cU, cV, ah, ai, aj, cW, cX int32
	var cY, cZ, c0, c1, c2, F, G, U, c3, aS, r, s, t, c4, c5, x int32
	var y, c6, c7, u, ak, c8, c9, al, da, db, V, am, eR, eS, eT, an int32
	var dc, dd, ao, de, df, dg, W int32
	var eU int64
	_, _ = dn, eT
	dh = m.G0
	b = dh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aT = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = di
	eU = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eU
	if l3 == 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto d
	}
	if X == 0 {
		goto w
	}
	aU = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto x
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 48845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27538
	dl = m.G15
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, Y+124398, b)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao == 0 {
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		goto l
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = df
	if df != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	dg = m.G1
	Fn4106(m, dg+48827, 1694, dg+3479)
	a = m.M
	W = 0
f:
	m.G0 = b + 80
	return W
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 48845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27538
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, am+124398, b+32)
	a = m.M
	goto d
ai:
	V = z + 2
	goto b
aj:
	V = z + 3
	goto b
g:
	a4 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dv = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[53])))
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	dw = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aw, dw)
	a = m.M
	if H == 0 {
		goto ak
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		l = H
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
	l = H
y:
	dA = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[67])))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if a9 == 0 {
		goto al
	}
	dC = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, l, a8)
	a = m.M
	k = dC
am:
	if k != 0 {
		goto an
	}
	ah = l
	ai = 0
	aj = 1695
ao:
	cW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cW {
		F = 0
		G = ai
		U = aj
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cX
	cY = 0
	if cX != 0 {
		F = cY
		G = ai
		U = aj
		goto h
	}
	cZ = cY
	c0 = ah
	c1 = ai
	c2 = aj
ap:
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	F = cZ
	G = c1
	U = c2
h:
	c3 = m.G1
	Fn4106(m, c3+48827, U, c3+3479)
	a = m.M
	aS = 0
	if G == aS {
		x = F
		y = aS
		goto m
	}
	r = F
	s = aS
	t = G
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		x = r
		y = s
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		x = r
		y = s
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = r
	y = s
m:
	if x == 0 {
		u = y
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		u = y
		goto i
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		u = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = y
i:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		W = u
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		W = u
		goto f
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		W = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	W = u
	goto f
z:
	aZ = (2 - l2) & 3
	if aZ == 0 {
		av = l2
		goto aq
	}
	at = l2
	au = b + 56 + l2<<2
	a0 = aZ
ar:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if dq == 0 {
		V = at
		goto b
	}
	a1 = at + 1
	a2 = a0 + -1
	if a2 != 0 {
		at = a1
		au = au + 4
		a0 = a2
		goto ar
	}
	av = a1
aq:
	if uint32(l2+1) < 3 {
		goto g
	}
	z = av
	A = b + 56 + av<<2
as:
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	if dr == 0 {
		V = z
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ds != 0 {
		goto at
	}
	V = z + 1
	goto b
af:
	do = m.G1
	dp = Fn4198(m, l3, aU, b+64, b+56, l2, X, do+48845)
	a = m.M
	if dp < 0 {
		goto d
	}
	goto z
w:
	if l2 != 2 {
		goto ah
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aW {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	dj = m.G1
	dk = Fn4198(m, l3, aU, b+64, b+56, l2, X, dj+48845)
	a = m.M
	if dk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aV {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aV + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	goto x
at:
	dt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dt == 0 {
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if du == 0 {
		goto aj
	}
	a3 = z + 4
	if a3 != 2 {
		z = a3
		A = A + 16
		goto as
	}
	goto g
A:
	cU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cU {
		F = ad
		G = af
		U = ag
		goto h
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cV
	if cV != 0 {
		F = ad
		G = af
		U = ag
		goto h
	}
	cZ = ad
	c0 = ae
	c1 = af
	c2 = ag
	goto ap
B:
	cT = 0
	ad = cT
	ae = k
	af = cT
	ag = 1695
	goto A
a:
	cS = m.G1
	Fn4106(m, cS+48827, g, cS+3479)
	a = m.M
	r = e
	s = 0
	t = f
	goto c
o:
	bI = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[53])))
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[68])))
	dY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dX, aD, dY)
	a = m.M
	if N == 0 {
		goto ay
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		n = N
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	n = N
C:
	d2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[67])))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bN == 0 {
		goto az
	}
	d4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, n, bM)
	a = m.M
	o = d4
aA:
	if o != 0 {
		goto aB
	}
	ah = n
	ai = c
	aj = 1699
	goto ao
D:
	e = 0
	f = c
	g = 1696
	goto a
p:
	bH = m.G1
	Fn4106(m, bH+48827, 1695, bH+3479)
	a = m.M
	u = 0
	goto i
ak:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aC
	}
	dx = m.G22
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a6, dy)
	a = m.M
	if dz == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	a7 = Fn4119(m, aw)
	a = m.M
	if a7 == 0 {
		goto p
	}
	l = a7
	goto y
al:
	dD = m.Env.PyObject_GetAttr(m, l, a8)
	a = m.M
	k = dD
	goto am
an:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bc = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[53])))
	ax = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[69])))
	dF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ax, dF)
	a = m.M
	if I == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		B = I
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bd + 1
	B = I
F:
	dJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dK = m.G12
	if dJ == dK {
		goto aE
	}
	J = k
	bk = b + 68
	C = 0
	bl = -2147483646
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	c = Fn4115(m, J, bk, bl)
	a = m.M
	if C == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	if c == 0 {
		goto p
	}
	bs = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[53])))
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[69])))
	dM = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aA, dM)
	a = m.M
	if K == 0 {
		goto aG
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if bt < 1073741824 {
		goto aH
	}
	if c != K {
		goto r
	}
	goto o
aD:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto aI
	}
	dG = m.G22
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, be, dH)
	a = m.M
	if dI == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bf = Fn4119(m, ax)
	a = m.M
	if bf == 0 {
		goto B
	}
	B = bf
	goto F
aE:
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	J = ay
	bk = b + 64
	C = az
	bl = 3
	goto aF
r:
	dR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dS = m.G14
	if dR != dS {
		goto aL
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bx <= Z {
		goto J
	}
	if Z <= bx>>1 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z + 1
	dT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(dT+Z<<2))) = c
j:
	bD = 0
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		r = bD
		s = bE
		t = c
		goto c
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	r = bD
	s = bG
	t = c
	goto c
K:
	if 1073741823 < aC {
		goto L
	}
	bw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if c == L {
		goto o
	}
	goto r
aG:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aN
	}
	dN = m.G22
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bv, dO)
	a = m.M
	if dP == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	aB = Fn4119(m, aA)
	a = m.M
	if aB == 0 {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = dQ
	L = aB
	goto K
aH:
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	aC = bu
	L = K
	goto K
L:
	if c == L {
		goto o
	}
	goto r
aL:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bA = 0
	aa = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), bA)
	a = m.M
	if aa != 0 {
		goto aO
	}
	e = bA
	f = c
	g = 1697
	goto a
J:
	bz = 0
	dU = m.Env.PyList_Append(m, h, c)
	a = m.M
	if bz <= dU {
		goto j
	}
	e = bz
	f = c
	g = 1697
	goto a
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto j
s:
	e = 0
	f = c
	g = 1699
	goto a
ay:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aP
	}
	dZ = m.G22
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, bK, d0)
	a = m.M
	if d1 == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bL = Fn4119(m, aD)
	a = m.M
	if bL == 0 {
		goto s
	}
	n = bL
	goto C
az:
	d5 = m.Env.PyObject_GetAttr(m, n, bM)
	a = m.M
	o = d5
	goto aA
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d7 = m.G12
	if d6 == d7 {
		goto aQ
	}
	O = o
	bU = b + 68
	D = 0
	bV = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	d = Fn4115(m, O, bU, bV)
	a = m.M
	if D == 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto t
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto N
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	if d == 0 {
		goto s
	}
	d8 = m.G18
	if d == d8 {
		goto O
	}
	d9 = m.G17
	if d == d9 {
		goto O
	}
	ea = m.G5
	if d != ea {
		goto aS
	}
O:
	eb = m.G18
	b1 = base.B2i32(d == eb)
aT:
	if b1 != 0 {
		goto aU
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[71])))
	b2 = Fn4289(m, v, ed)
	a = m.M
	if 0 <= b2 {
		goto aV
	}
	e = d
	f = c
	g = 1701
	goto a
aQ:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bQ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bQ + 1
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bR {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bR + 1
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	O = aE
	bU = b + 64
	D = aF
	bV = 2
	goto aR
aS:
	b0 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b0 {
		b1 = b0
		goto aT
	}
	e = d
	f = c
	g = 1700
	goto a
u:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = d
	f = c
	g = aR
	goto a
aU:
	es = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[72])))
	et = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cl == 0 {
		goto aY
	}
	eu = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	j = eu
aZ:
	aO = 1705
	if j == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ex = m.G13
	if ew != ex {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		q = d
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cm + 1
	q = d
Q:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ey)+64))
	if cp == 0 {
		goto a1
	}
	ez = m.G1
	eA = m.Env.Py_EnterRecursiveCall(m, ez+12755)
	a = m.M
	if eA != 0 {
		goto v
	}
	cq = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, j, q, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cq != 0 {
		i = cq
		goto R
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB != 0 {
		goto v
	}
	eC = m.G1
	eD = m.G20
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	m.Env.PyErr_SetString(m, eE, eC+51292)
	a = m.M
v:
	T = q
a2:
	cN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cN {
		goto S
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cO
	if cO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if T == 0 {
		e = d
		f = c
		g = aO
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		e = d
		f = c
		g = aO
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	cR = 1705
	if cQ != 0 {
		e = d
		f = c
		g = cR
		goto a
	}
	aQ = T
	aR = cR
	goto u
aV:
	if b2 == 0 {
		goto a3
	}
	aG = 1703
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[73])))
	p = Fn4103(m, ef)
	a = m.M
	if p == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G12
	if eg == eh {
		goto a4
	}
	b7 = b + 68
	P = p
	aJ = 0
	b8 = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	ei = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	Q = Fn4115(m, P, b7, b8)
	a = m.M
	Fn4091(m, aJ)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto T
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	if Q == 0 {
		e = d
		f = c
		g = aG
		goto a
	}
	aK = 0
	Fn4154(m, Q, aK, aK, aK)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cb {
		e = d
		f = c
		g = aG
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc
	cd = 1703
	if cc == 0 {
		aQ = Q
		aR = cd
		goto u
	}
	e = d
	f = c
	g = cd
	goto a
a3:
	ek = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[75])))
	el = m.G5
	if aL == el {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	en = m.G27
	if ce == en {
		goto U
	}
	if em&268435456 == 0 {
		goto U
	}
a6:
	eo = m.Env.PyNumber_Remainder(m, aL, v)
	a = m.M
	E = eo
a7:
	aM = 1704
	if E == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	eq = m.G9
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	R = Fn4115(m, er, b+68, -2147483647)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		goto V
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if R == 0 {
		e = d
		f = c
		g = aM
		goto a
	}
	aN = 0
	Fn4154(m, R, aN, aN, aN)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ch {
		e = d
		f = c
		g = aM
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ci
	cj = 1704
	if ci == 0 {
		aQ = R
		aR = cj
		goto u
	}
	e = d
	f = c
	g = cj
	goto a
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b3 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = b3 + 1
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b4 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b4 + 1
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	b7 = b + 64
	P = aH
	aJ = aI
	b8 = 2
	goto a5
U:
	ep = m.Env.PyUnicode_Format(m, aL, v)
	a = m.M
	E = ep
	goto a7
aY:
	ev = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	j = ev
	goto aZ
a0:
	cn = 0
	co = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if co == cn {
		T = cn
		goto a2
	}
	q = co
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cv {
		goto Y
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cz = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[66])))
	eG = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aP, eG)
	a = m.M
	if S == 0 {
		goto ba
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		w = S
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cA + 1
	w = S
aa:
	eK = m.Env.PyObject_SetItem(m, w, v, i)
	a = m.M
	if 0 <= eK {
		goto bb
	}
	ad = d
	ae = w
	af = i
	ag = 1706
	goto A
a1:
	cr = 0
	cs = m.Env.PyObject_Call(m, j, q, cr)
	a = m.M
	if cs == cr {
		goto v
	}
	i = cs
	goto R
ab:
	e = d
	f = i
	g = 1706
	goto a
ba:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bc
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cB, eI)
	a = m.M
	if eJ == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cC = Fn4119(m, aP)
	a = m.M
	if cC == 0 {
		goto ab
	}
	w = cC
	goto aa
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cD {
		goto ac
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cE
	if cE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	eL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eM = m.G14
	if eL != eM {
		goto bd
	}
	cF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF <= ab {
		goto ad
	}
	if ab <= cF>>1 {
		goto ad
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cG + 1
be:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab + 1
	eN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(eN+ab<<2))) = i
k:
	cK = m.G5
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL <= 1073741823 {
		goto bf
	}
	r = d
	s = cK
	t = i
	goto c
ae:
	e = d
	f = i
	g = 1707
	goto a
bd:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	cH = 0
	ac = m.Env.PyObject_VectorcallMethod(m, eQ, b+64, int32(-2147483646), cH)
	a = m.M
	if ac == cH {
		goto ae
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto k
ad:
	eO = m.Env.PyList_Append(m, h, i)
	a = m.M
	if 0 <= eO {
		goto k
	}
	goto ae
bf:
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL + 1
	r = d
	s = cM
	t = i
	goto c
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var du, d, b, dv, dw, be, dx, dy, dz, h, au, bf, bg, dA, av, dB int32
	var aw, bh, X, bi, bj, K, D, dC, c, L, dD, e, bk, dE, dF, ax int32
	var bl, dG, bm, u, dH, dI, dJ, dK, dL, Y, bn, bo, dM, bp, dN, Z int32
	var ay, bq, br, bs, bt, bu, N, bv, bw, az, aA, aB, dO, dP, bx, by int32
	var dQ, aC, bz, dR, bA, v, dS, dT, dU, dV, dW, aa, bB, bC, dX, dY int32
	var dZ, d0, d1, bD, d2, aD, d3, d4, d5, aE, bE, d6, d7, aF, d8, d9 int32
	var bF, ea, aG, eb, ec, aH, bG, ed, ab, ee, bH, ef, bI, eg, aI, eh int32
	var ei, ac, ej, bJ, ek, bK, el, aJ, em, w, en, eo, ep, eq, er, ad int32
	var bL, bM, aK, aL, E, bN, es, et, f, bO, bP, G, bQ, bR, eu, ev int32
	var ae, bS, bT, bU, bV, bW, ew, ex, aM, bX, o, O, bY, ey, ez, bZ int32
	var b0, b1, aN, af, eA, b2, b3, p, aO, x, eB, eC, b4, eD, aP, b5 int32
	var aQ, b6, aR, b7, aS, b8, b9, eE, eF, eG, ca, cb, ag, cc, cd, eH int32
	var ah, eI, eJ, eK, ce, eL, ai, eM, cf, cg, g, aT, ch, ci, eN, aU int32
	var eO, aV, cj, aj, ck, cl, aW, eP, cm, aX, cn, co, H, cp, n, cq int32
	var k, aY, cr, cs, eQ, ct, aZ, cu, eR, a0, cv, ak, cw, cx, cy, eS int32
	var a1, eT, P, cz, cA, eU, eV, eW, cB, y, eX, eY, a2, a3, cC, cD int32
	var cE, cF, Q, I, cG, cH, eZ, e0, e1, e2, J, cI, cJ, cK, cL, a4 int32
	var e3, cM, cN, cO, al, e4, a5, cP, e5, e6, cQ, e7, e8, a6, cR, am int32
	var cS, cT, e9, fa, fb, cU, fc, a7, fd, cV, cW, cX, fe, ff, a8, cY int32
	var cZ, c0, R, fg, fh, fi, fj, c1, c2, c3, fk, fl, an, fm, fn, S int32
	var c4, c5, c6, a9, c7, fo, c8, ao, c9, da, ap, db, aq, dc, dd, T int32
	var fp, fq, fr, fs, de, df, dg, ar, ft, ba, dh, fu, fv, di, dj, dk int32
	var q, r, s, t, z, A, F, B, C, dl, dm, dn, do, dp, dq, dr int32
	var ds, i, j, l, bb, fw, dt, U, as, at, bc, bd int32
	var fx, fy, V, W float64
	du = m.G0
	d = du - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dv {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
		bc = d
		bd = 0
	}
A:
	m.G0 = bc + 16
	return bd
i:
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = -1
	Fn5015(m, U)
	a = m.M
	bc = as
	bd = at
	goto A
c:
	bb = 0
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fw == bb {
		U = i
		as = j
		at = bb
		goto i
	}
	dt = m.G1
	Fn5126(m)
	a = m.M
	Fn5002(m, dt+18822, l, dt+1555)
	a = m.M
	U = i
	as = j
	at = bb
	goto i
f:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto B
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if z == 0 {
		goto m
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto m
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if C == 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		i = l0
		j = d
		l = A
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		i = l0
		j = d
		l = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = l0
	j = d
	l = A
	goto c
d:
	z = q
	A = r
	F = s
	B = t
	C = 0
	goto f
o:
	q = p
	r = 329
	s = o
	t = 0
	goto d
C:
	q = 0
	r = di
	s = dj
	t = dk
	goto d
j:
	o = m.Env.PyList_New(m, int32(0))
	a = m.M
	if o != 0 {
		goto ab
	}
	i = l0
	j = d
	l = 329
	goto c
aa:
	if l2 != 0 {
		goto ac
	}
	i = l0
	j = d
	l = 344
	goto c
Z:
	dw = m.G5
	if l2 == dw {
		goto j
	}
	be = 327
	if l2 == 0 {
		i = l0
		j = d
		l = be
		goto c
	}
	dx = m.G1
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	m.Env.PyErr_SetString(m, dz, dx+36494)
	a = m.M
	i = l0
	j = d
	l = be
	goto c
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		bg = au
		goto ad
	}
	bf = au + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	bg = bf
ad:
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA < 1 {
		aM = bg
		goto D
	}
	av = 0
ae:
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(dB+av<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bh {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh + 1
af:
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	if X == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto p
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bj
	if bj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	K = 347
	D = 0
	dC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = Fn5099(m, dC, D, D)
	a = m.M
	if c == D {
		di = K
		dj = h
		dk = D
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = m.G10
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L != dD {
		goto ag
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dE = m.G10
	if bk != dE {
		goto ah
	}
	fx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_ne(fx, fy) != 0 {
		goto a
	}
	f = 1
b:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto E
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if f == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bQ + 1
ai:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	ae = m.Env.PyObject_VectorcallMethod(m, ev, d, int32(-2147483647), bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto F
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if ae != 0 {
		goto aj
	}
	q = 0
	r = 348
	s = h
	t = D
	goto d
D:
	if 1073741823 < aM {
		goto j
	}
	bX = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto j
ak:
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = ex
	goto D
al:
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	et = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = base.B2i32(es-et == 0)
	goto b
e:
	bN = 0
	if bN <= E {
		f = E
		goto b
	}
	z = c
	A = K
	F = h
	B = 0
	C = bN
	goto f
q:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	E = aK
	goto e
g:
	w = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if w == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	en = m.G18
	if w == en {
		goto G
	}
	eo = m.G17
	if w == eo {
		goto G
	}
	ep = m.G5
	if w != ep {
		goto am
	}
G:
	eq = m.G18
	ad = base.B2i32(w == eq)
an:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		E = ad
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		E = ad
		goto e
	}
	aK = ad
	aL = w
	goto q
a:
	f = 0
	goto b
ag:
	dM = m.G26
	if L != dM {
		goto ao
	}
	if c == e {
		f = 1
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dN = m.G26
	if bp != dN {
		goto ap
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Z != ay {
		goto aq
	}
	N = int32(uint32(Z) >> 3)
ar:
	if N == 0 {
		f = 1
		goto b
	}
	if N == 1 {
		goto al
	}
	bv = N << 2
	bw = 8
	az = c + bv + bw
	aA = N
	aB = e + bv + bw
as:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	dP = *(*int32)(unsafe.Add(a, uint32(aB)))
	bx = dO - dP
	if uint32(aA) < 2 {
		goto at
	}
	by = -4
	if bx == 0 {
		az = az + by
		aA = aA + -1
		aB = aB + by
		goto as
	}
at:
	f = base.B2i32(bx == 0)
	goto b
ah:
	dF = m.G26
	if bk != dF {
		goto g
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ax) {
		goto au
	}
	bl = 1
	dG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_eq(V, base.F64_convert_i32_s(dG*(bl-ax&3))) != 0 {
		f = bl
		goto b
	}
	goto a
au:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(V)<<1) {
		goto a
	}
	bm = ax & 3
	if base.F64_ge(V, float64(0)) == 0 {
		goto av
	}
	if 1 < uint32(bm) {
		goto a
	}
	if base.F64_lt(V, float64(1.073741824e+09)) != 0 {
		goto a
	}
aw:
	u = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if u == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dH = m.G18
	if u == dH {
		goto H
	}
	dI = m.G17
	if u == dI {
		goto H
	}
	dJ = m.G5
	if u != dJ {
		goto ax
	}
H:
	dK = m.G18
	Y = base.B2i32(u == dK)
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		E = Y
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo == 0 {
		aK = Y
		aL = u
		goto q
	}
	E = Y
	goto e
av:
	if bm == 0 {
		goto a
	}
	if base.F64_gt(V, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aw
ax:
	dL = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	Y = dL
	goto ay
ao:
	dX = m.G27
	if L != dX {
		goto az
	}
	if c != e {
		goto aA
	}
	f = 1
	goto b
ap:
	dQ = m.G10
	if bp != dQ {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aC) {
		goto aB
	}
	bz = 1
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(W, base.F64_convert_i32_s(dR*(bz-aC&3))) != 0 {
		f = bz
		goto b
	}
	goto a
aq:
	bq = 3
	br = Z & bq
	if br != ay&bq {
		f = 0
		goto b
	}
	bs = 0
	bt = 3
	bu = int32(uint32(Z) >> (uint(bt) % 32))
	if base.B2i32(bu-int32(uint32(ay)>>(uint(bt)%32)) != bs)&base.B2i32(br != 1) != 0 {
		f = bs
		goto b
	}
	N = bu
	goto ar
aB:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		goto a
	}
	bA = aC & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto aC
	}
	if 1 < uint32(bA) {
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		goto a
	}
aD:
	v = m.Env.PyObject_RichCompare(m, c, e, int32(2))
	a = m.M
	if v == 0 {
		q = c
		r = K
		s = h
		t = D
		goto d
	}
	dS = m.G18
	if v == dS {
		goto I
	}
	dT = m.G17
	if v == dT {
		goto I
	}
	dU = m.G5
	if v != dU {
		goto aE
	}
I:
	dV = m.G18
	aa = base.B2i32(v == dV)
aF:
	bB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bB {
		E = aa
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bC
	if bC == 0 {
		aK = aa
		aL = v
		goto q
	}
	E = aa
	goto e
aC:
	if bA == 0 {
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aD
aE:
	dW = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	aa = dW
	goto aF
az:
	d1 = m.G31
	if L != d1 {
		goto aG
	}
	if c != e {
		goto aH
	}
	f = 1
	goto b
aA:
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = m.G27
	if dY != dZ {
		goto g
	}
	d0 = m.Env.PyUnicode_Equal(m, c, e)
	a = m.M
	f = base.B2i32(d0 != 0)
	goto b
aG:
	ec = m.G32
	if L != ec {
		goto g
	}
	aH = 1
	if c == e {
		f = aH
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ed = m.G32
	if bG != ed {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab != ee {
		goto a
	}
	if ab == 0 {
		f = aH
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if ef != eg {
		goto a
	}
	aI = 1
	if ab == aI {
		f = aI
		goto b
	}
	eh = m.Env.Memcmp(m, bH, bI, ab)
	a = m.M
	if eh != 0 {
		goto a
	}
	f = aI
	goto b
aH:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d2 = m.G31
	if bD != d2 {
		goto aJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD != d3 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if d4 != d5 {
		goto a
	}
	aE = 1
	if aD == aE {
		f = aE
		goto b
	}
	bE = 16
	d6 = m.Env.Memcmp(m, c+bE, e+bE, aD)
	a = m.M
	if d6 == 0 {
		f = aE
		goto b
	}
	goto a
aJ:
	d7 = m.G32
	if bD != d7 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != d8 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if d9 != ea {
		goto a
	}
	aG = 1
	if aF == aG {
		f = aG
		goto b
	}
	eb = m.Env.Memcmp(m, c+16, bF, aF)
	a = m.M
	if eb == 0 {
		f = aG
		goto b
	}
	goto a
aI:
	ei = m.G31
	if bG != ei {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ac != ej {
		goto a
	}
	if ac == 0 {
		f = aH
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bK = e + 16
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if ek != el {
		goto a
	}
	aJ = 1
	if ac == aJ {
		f = aJ
		goto b
	}
	em = m.Env.Memcmp(m, bJ, bK, ac)
	a = m.M
	if em == 0 {
		f = aJ
		goto b
	}
	goto a
am:
	er = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	ad = er
	goto an
k:
	bW = av + 1
	ew = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bW < ew {
		av = bW
		goto ae
	}
	goto ak
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bU {
		goto k
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bV
	if bV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto k
ab:
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ey = m.G14
	if bY == ey {
		goto aK
	}
	ez = m.G13
	if bY != ez {
		goto aL
	}
aK:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bZ {
		b0 = 0
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ + 1
	b0 = 0
aM:
	b3 = 0
	p = O
	aO = b0
aN:
	x = b3
r:
	if aO != 0 {
		goto aO
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eC = m.G14
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eB != eC {
		goto aP
	}
	if b4 <= x {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(eD+x<<2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b5 < 1073741824 {
		aR = aP
		b7 = b5
		goto J
	}
	aS = aP
K:
	ap = x + 1
	db = aS
aQ:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = db
	if aq == 0 {
		goto s
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fp = m.G18
	if T == fp {
		goto L
	}
	fq = m.G17
	if T == fq {
		goto L
	}
	fr = m.G5
	if T != fr {
		goto aR
	}
L:
	fs = m.G18
	dg = base.B2i32(T == fs)
aS:
	if dg == 0 {
		x = ap
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ft <= ba {
		goto aT
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ba + 1
	fu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(fu+ba<<2))) = ar
	x = ap
	goto r
aL:
	b1 = 329
	aN = 0
	af = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if af == aN {
		di = b1
		dj = o
		dk = aN
		goto C
	}
	eA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	if b2 == 0 {
		q = af
		r = b1
		s = o
		t = aN
		goto d
	}
	b3 = -1
	p = af
	aO = b2
	goto aN
l:
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	if ag == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
t:
	eH = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+8))
	if eJ != 0 {
		goto aV
	}
	eK = m.G5
	if 1073741823 < ah {
		U = l0
		as = d
		at = eK
		goto i
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = ah + 1
	U = l0
	as = d
	at = ce
	goto i
aO:
	b8 = m.T0[aO].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if b8 != 0 {
		ap = x
		db = b8
		goto aQ
	}
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto l
	}
	eE = m.G25
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = Fn5026(m, b9, eF)
	a = m.M
	if eG == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(aR))) = b7 + 1
	aS = aR
	goto K
aP:
	if b4 <= x {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p+16+x<<2)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		aS = aQ
		goto K
	}
	aR = aQ
	b7 = b6
	goto J
aV:
	if 1073741823 < ah {
		goto aW
	}
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(eL))) = ah + 1
aW:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	if ai == 0 {
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto u
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg
	if cg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		ci = aT
		goto aX
	}
	ch = aT + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	ci = ch
aX:
	eN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eN < 1 {
		a8 = ci
		goto N
	}
	aU = 0
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(eO+aU<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cj + 1
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	if aj == 0 {
		goto v
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ck {
		goto v
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cl
	if cl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
v:
	aW = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = Fn5099(m, eP, aW, aW)
	a = m.M
	if cm != 0 {
		goto a0
	}
	q = aW
	r = 335
	s = g
	t = 0
	goto d
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fg = m.G18
	if R == fg {
		goto O
	}
	fh = m.G17
	if R == fh {
		goto O
	}
	fi = m.G5
	if R != fi {
		goto a1
	}
O:
	fj = m.G18
	c2 = base.B2i32(R == fj)
a2:
	if c2 != 0 {
		goto a3
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fl
	an = 343
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	S = Fn4996(m, fn, d+4, -2147483647)
	a = m.M
	if S == c3 {
		i = l0
		j = d
		l = an
		goto c
	}
	c4 = 0
	Fn5037(m, S, c4, c4)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c5 {
		i = l0
		j = d
		l = an
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c6
	if c6 != 0 {
		i = l0
		j = d
		l = an
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	i = l0
	j = d
	l = an
	goto c
P:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto h
a4:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto h
	}
	goto P
N:
	if 1073741823 < a8 {
		goto h
	}
	cY = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cY
	if cY == 0 {
		goto P
	}
	goto h
a5:
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = ff
	goto N
a0:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	H = 336
	cp = 0
	n = m.Env.PyList_New(m, cp)
	a = m.M
	if n == 0 {
		cq = 0
		z = cq
		A = H
		F = g
		B = cq
		C = cp
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		cs = aY
		goto a6
	}
	cr = aY + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	cs = cr
a6:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if eQ < 1 {
		a6 = cs
		goto R
	}
	ct = 0
	aZ = ct
	cu = ct
a7:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(eR+aZ)))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cv {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cv + 1
a8:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if ak == 0 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
w:
	cy = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[79])))
	eT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eS, a1, eT)
	a = m.M
	if P == 0 {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cz {
		y = P
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cz + 1
	y = P
S:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eY = m.G12
	if eX == eY {
		goto ba
	}
	Q = y
	I = 0
	cG = -2147483645
	cH = d | 4
bb:
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e2
	J = Fn4996(m, Q, cH, cG)
	a = m.M
	if I == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
x:
	cK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	a4 = 0
	if J == a4 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = m.Env.PySequence_Contains(m, J, e3)
	a = m.M
	if 0 <= cM {
		goto bc
	}
	z = n
	A = H
	F = g
	B = k
	C = J
	goto f
R:
	if 1073741823 < a6 {
		goto U
	}
	cR = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	if am == 0 {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cS {
		goto y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cT
	if cT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	if fa == 0 {
		goto a4
	}
	fb = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < cU {
		goto bd
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = cU + 1
bd:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	cV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cV {
		goto V
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cW
	if cW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
V:
	cX = aU + 1
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cX < fe {
		aU = cX
		goto aY
	}
	goto a5
be:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = e8
	goto R
a9:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto bf
	}
	eU = m.G22
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = m.Env.PyErr_GivenExceptionMatches(m, cA, eV)
	a = m.M
	if eW == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cB = Fn5005(m, a1)
	a = m.M
	if cB == 0 {
		q = n
		r = H
		s = g
		t = k
		goto d
	}
	y = cB
	goto S
ba:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cC + 1
bg:
	cD = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cD {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cD + 1
bh:
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	Q = a2
	I = a3
	cG = 4
	cH = d
	goto bb
bc:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	if cM != 1 {
		goto Y
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e4 <= a5 {
		goto bi
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cP + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a5 + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(e5+a5<<2))) = al
Y:
	cQ = cu + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cQ < e7 {
		aZ = aZ + 4
		cu = cQ
		goto a7
	}
	goto be
bi:
	e6 = m.Env.PyList_Append(m, n, al)
	a = m.M
	if e6 != 0 {
		z = n
		A = H
		F = g
		B = k
		C = a4
		goto f
	}
	goto Y
a1:
	c1 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= c1 {
		c2 = c1
		goto a2
	}
	i = l0
	j = d
	l = 342
	goto c
a3:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c7 {
		c8 = a9
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = fo
bk:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bc = d
	bd = c8
	goto A
aR:
	de = 0
	df = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if de <= df {
		dg = df
		goto aS
	}
	q = p
	r = 329
	s = o
	t = de
	goto d
aT:
	fv = m.Env.PyList_Append(m, o, ar)
	a = m.M
	if fv == 0 {
		x = ap
		goto r
	}
	goto o
	goto o
}
func Fn6034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, b, aP, eg, ao, bx, aQ, by, aR, bz, aS, bA, aT, bB, eh, ei int32
	var aU, bC, aV, bD, aW, bE, aX, bF, ap, ej, ek, el, em, en, bG, bH int32
	var aY, bI, aZ, eo, bJ, bK, a0, D, E, ep, eq, er, es, bL, bM, et int32
	var d, eu, F, bN, ev, ew, c, bO, bP, bQ, bR, ex, ey, bS, bT, aq int32
	var bU, ez, bV, a1, bW, bX, J, eA, eB, eC, eD, bY, bZ, eE, eF, eG int32
	var ar, b0, a2, b1, b2, a3, b3, K, L, b4, b5, g, b6, b7, eH, a4 int32
	var q, N, b8, eI, eJ, O, b9, ca, cb, cc, cd, i, j, ce, eK, a5 int32
	var eL, P, cf, cg, eM, eN, eO, ch, k, eP, ci, eQ, cj, eR, eS, e int32
	var ck, cl, eT, cm, eU, cn, eV, eW, f, as, co, eX, a6, eY, Q, cp int32
	var cq, eZ, e0, e1, cr, h, e2, cs, e3, ct, e4, e5, G, cu, cv, e6 int32
	var e7, a7, a8, cw, cx, cy, cz, R, cA, H, cB, l, cC, cD, cE, cF int32
	var cG, cH, at, e8, cI, e9, cJ, fa, fb, n, fc, cK, fd, cL, fe, ff int32
	var p, fg, cM, fh, cN, fi, fj, r, fk, fl, a9, ba, cO, cP, cQ, cR int32
	var cS, I, cT, s, fm, t, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, u, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, fn, dz, dA, fo, fp int32
	var fq, v, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, S, T, U, V int32
	var W, X, Y, Z, aa, ab, dB, dC, ac, ad, ae, af, ag, ah, ai, w int32
	var aj, dD, dE, au, av, aw, ax, ay, az, aA, aB, dF, dG, x, y, z int32
	var ak, aC, A, al, dH, dI, dJ, dK, dL, dM, dN, dO, dP, bw, aD, aE int32
	var aF, dQ, dR, B, C, dS, dT, dU, dV, dW, o, aG, dX, dY, aH, dZ int32
	var d0, aI, d1, d2, aJ, d3, d4, am, aK, fr, fs, ft, aL, d5, d6, aM int32
	var d7, d8, aN, d9, ea, aO, eb, ec, ed, an int32
	var ee, fu, fv int64
	_, _, _, _, _ = el, eD, eG, fq, ft
	ef = m.G0
	b = ef - 160
	m.G0 = b
	ee = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	aP = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eg
	fu = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fv
	if l3 == 0 {
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto y
	}
	bx = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap + 84675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap + 27538
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ap+124398, b+48)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d7 {
		goto i
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d8
	if d8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
i:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
k:
	ed = m.G1
	Fn5680(m, ed+84624, 1301, ed+3791)
	a = m.M
	an = 0
e:
	m.G0 = b + 160
	return an
c:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aL == 0 {
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d5 {
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d6
	if d6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 84675
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 27538
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_Format(m, fs, aK+124398, b+80)
	a = m.M
	goto c
ak:
	am = E + 2
	goto a
al:
	am = E + 3
	goto a
f:
	et = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eu
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F
	c = m.Env.PyObject_VectorcallMethod(m, ew, b+128, int32(-2147483644), int32(0))
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if c != 0 {
		goto an
	}
	bQ = m.G1
	Fn5680(m, bQ+84624, 1308, bQ+3791)
	a = m.M
	o = 0
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aG == 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto m
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d1 {
		goto n
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d2
	if d2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aJ == 0 {
		an = o
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d3 {
		an = o
		goto e
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d4
	if d4 != 0 {
		an = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	an = o
	goto e
D:
	bG = 0
	bH = (bG - l2) & 3
	if bH == bG {
		a0 = l2
		goto ao
	}
	aY = b + 112 + l2<<2
	bI = bH
	aZ = l2
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if eo == 0 {
		am = aZ
		goto a
	}
	bJ = aZ + 1
	bK = bI + -1
	if bK != 0 {
		aY = aY + 4
		bI = bK
		aZ = bJ
		goto ap
	}
	a0 = bJ
ao:
	if uint32(l2+-1) < 3 {
		goto f
	}
	D = b + 112 + a0<<2
	E = a0
aq:
	ep = *(*int32)(unsafe.Add(a, uint32(D)))
	if ep == 0 {
		am = E
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if eq != 0 {
		goto ar
	}
	am = E + 1
	goto a
ah:
	em = m.G1
	en = Fn5882(m, l3, bx, b+128, b+112, l2, ao, em+84675)
	a = m.M
	if en < 0 {
		goto c
	}
	goto D
y:
	if l2 != 4 {
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bD {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bD + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aX
	goto f
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	eh = m.G1
	ei = Fn5882(m, l3, bx, b+128, b+112, l2, ao, eh+84675)
	a = m.M
	if ei < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto f
	}
	goto D
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	goto z
B:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bz + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	goto A
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	goto B
ar:
	er = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if er == 0 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if es == 0 {
		goto al
	}
	bL = 4
	bM = E + bL
	if bM != bL {
		D = D + 16
		E = bM
		goto aq
	}
	goto f
an:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = m.G13
	if bR == ex {
		goto aA
	}
	ey = m.G14
	if bR != ey {
		goto aB
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bS != 2 {
		J = bS
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bU {
		bV = bT
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bU + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = ez
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bW <= 1073741823 {
		b2 = bW
		a3 = a1
		b3 = aq
		goto F
	}
	K = a1
	L = aq
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		i = K
		j = L
		goto g
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if b5 == 0 {
		cb = c
		cc = K
		cd = L
		goto H
	}
	i = K
	j = L
g:
	ce = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[85])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[86])))
	eL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a5, eL)
	a = m.M
	if P == 0 {
		goto aD
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cf {
		k = P
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cf + 1
	k = P
I:
	eP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[87])))
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cj == 0 {
		goto aE
	}
	eR = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, k, ci)
	a = m.M
	e = eR
aF:
	if e != 0 {
		goto aG
	}
	dl = 0
	dm = k
	dn = 1309
aH:
	do = 0
	bb = dl
	bc = dm
	bd = do
	be = dn
	bf = do
J:
	bg = bb
	bh = 0
	bi = bc
	bj = bd
	bk = be
	bl = bf
K:
	dp = bg
	dq = bh
	dr = bi
	ds = bj
	dt = 0
	du = bk
	dv = bl
aI:
	S = dp
	T = dq
	U = dr
	V = ds
	W = dt
	X = i
	Y = du
	Z = dv
	aa = 0
	ab = j
L:
	dB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dB {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dC
	if dC != 0 {
		ac = S
		ad = T
		ae = V
		af = W
		ag = X
		ah = Y
		ai = Z
		w = aa
		aj = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	ac = S
	ad = T
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
	w = aa
	aj = ab
o:
	if w == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if ac == 0 {
		x = ad
		y = ae
		z = af
		ak = ag
		aC = ah
		A = ai
		al = aj
		goto q
	}
	au = ac
	av = ad
	aw = ae
	ax = af
	ay = ag
	az = ah
	aA = ai
	aB = aj
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dF {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dG
	if dG != 0 {
		x = av
		y = aw
		z = ax
		ak = ay
		aC = az
		A = aA
		al = aB
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	x = av
	y = aw
	z = ax
	ak = ay
	aC = az
	A = aA
	al = aB
q:
	if y == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if A == 0 {
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto s
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto t
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto u
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dO
	if dO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	dP = m.G1
	Fn5680(m, dP+84624, aC, dP+3791)
	a = m.M
	bw = 0
	if al == bw {
		B = bw
		C = ak
		goto v
	}
	aD = bw
	aE = ak
	aF = al
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		B = aD
		C = aE
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		B = aD
		C = aE
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	B = aD
	C = aE
v:
	if C == 0 {
		o = B
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		o = B
		goto b
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		o = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = B
	goto b
h:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto M
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	dW = m.G1
	Fn5680(m, dW+84624, 1308, dW+3791)
	a = m.M
	o = 0
	goto b
N:
	if bo == 0 {
		ac = bm
		ad = bn
		ae = bp
		af = bq
		ag = br
		ah = bs
		ai = bt
		w = bu
		aj = bv
		goto o
	}
	S = bm
	T = bn
	U = bo
	V = bp
	W = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	goto L
O:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto P
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dy
	if dy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	fn = Fn5898(m)
	a = m.M
	if fn != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	dz = m.G1
	if q != 0 {
		goto aM
	}
	dA = 27538
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dz + dA
	fo = m.G9
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, dz+52812, b+32)
	a = m.M
aL:
	v = 0
	bm = v
	bn = v
	bo = q
	bp = v
	bq = v
	br = v
	bs = 1308
	bt = v
	bu = v
	bv = 0
	goto N
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	i = cc
	j = cd
	goto g
aB:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if g == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto Q
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	eH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(eH)+112))
	q = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if q != 0 {
		goto aO
	}
	dw = 0
	goto O
F:
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
	K = a3
	L = b3
	goto G
aP:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aQ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741824 <= b1 {
		K = a2
		L = ar
		goto G
	}
	b2 = b1
	a3 = a2
	b3 = ar
	goto F
E:
	if J < 3 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eA = m.G1
	eB = m.G9
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_Format(m, eC, eA+124482, b)
	a = m.M
	goto h
aA:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX == 2 {
		goto aP
	}
	J = bX
	goto E
aR:
	if J < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	bY = m.G1
	if J == 1 {
		goto aS
	}
	bZ = 27538
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bZ
	eE = m.G9
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, bY+52812, b+16)
	a = m.M
	goto h
aS:
	bZ = 124857
	goto aT
aO:
	N = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N == 0 {
		dw = 1
		goto O
	}
	b8 = 0
	eI = m.T0[a4].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	eJ = Fn5901(m, eI, 2)
	a = m.M
	if !(b8 <= eJ) {
		O = 0
		S = g
		T = O
		U = q
		V = b8
		W = O
		X = O
		Y = 1308
		Z = O
		aa = N
		ab = O
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		i = N
		j = q
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		i = N
		j = q
		goto g
	}
	cb = g
	cc = N
	cd = q
	goto H
R:
	dl = e
	dm = f
	dn = 1312
	goto aH
S:
	aD = dk
	aE = i
	aF = j
	goto aK
T:
	dj = m.G1
	Fn5680(m, dj+84624, 1309, dj+3791)
	a = m.M
	dk = 0
	goto S
aD:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aU
	}
	eM = m.G22
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, cg, eN)
	a = m.M
	if eO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	ch = Fn5683(m, a5)
	a = m.M
	if ch == 0 {
		goto T
	}
	k = ch
	goto I
aE:
	eS = m.Env.PyObject_GetAttr(m, k, ci)
	a = m.M
	e = eS
	goto aF
aG:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto U
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	eT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[88])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cn == 0 {
		goto aV
	}
	eV = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, d, cm)
	a = m.M
	f = eV
aW:
	if f != 0 {
		goto aX
	}
	as = 0
	au = e
	av = as
	aw = as
	ax = as
	ay = i
	az = 1311
	aA = as
	aB = j
	goto aJ
aV:
	eW = m.Env.PyObject_GetAttr(m, d, cm)
	a = m.M
	f = eW
	goto aW
aX:
	co = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[85])))
	a6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[89])))
	eY = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a6, eY)
	a = m.M
	if Q == 0 {
		goto aY
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		h = Q
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	h = Q
V:
	e2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[90])))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ct == 0 {
		goto aZ
	}
	e4 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	G = e4
a0:
	cu = 1312
	if G != 0 {
		goto a1
	}
	cv = 0
	bg = e
	bh = h
	bi = f
	bj = cv
	bk = cu
	bl = cv
	goto K
aY:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a2
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cq, e0)
	a = m.M
	if e1 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	cr = Fn5683(m, a6)
	a = m.M
	if cr == 0 {
		goto R
	}
	h = cr
	goto V
aZ:
	e5 = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	G = e5
	goto a0
a1:
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = m.G12
	if e6 == e7 {
		goto a3
	}
	R = h
	cA = b + 132
	H = 0
	cB = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	l = Fn5667(m, R, cA, cB)
	a = m.M
	if H == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto W
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cF
	if cF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	at = 0
	if l != 0 {
		goto a5
	}
	bb = e
	bc = f
	bd = 0
	be = cu
	bf = at
	goto J
a3:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cw + 1
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cx {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx + 1
a7:
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cy {
		goto Y
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	R = a7
	cA = b + 128
	H = a8
	cB = 2
	goto a4
a5:
	e8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[91])))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cJ == 0 {
		goto a8
	}
	fa = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, d, cI)
	a = m.M
	n = fa
a9:
	if n != 0 {
		goto ba
	}
	bb = e
	bc = f
	bd = l
	be = 1313
	bf = at
	goto J
a8:
	fb = m.Env.PyObject_GetAttr(m, d, cI)
	a = m.M
	n = fb
	goto a9
ba:
	fc = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[92])))
	fd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cL == 0 {
		goto bb
	}
	fe = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, d, cK)
	a = m.M
	p = fe
bc:
	if p != 0 {
		goto bd
	}
	bg = e
	bh = n
	bi = f
	bj = l
	bk = 1314
	bl = at
	goto K
bb:
	ff = m.Env.PyObject_GetAttr(m, d, cK)
	a = m.M
	p = ff
	goto bc
bd:
	fg = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[93])))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if cN == 0 {
		goto be
	}
	fi = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, d, cM)
	a = m.M
	r = fi
bf:
	if r != 0 {
		goto bg
	}
	dp = e
	dq = n
	dr = f
	ds = l
	dt = p
	du = 1315
	dv = at
	goto aI
be:
	fj = m.Env.PyObject_GetAttr(m, d, cM)
	a = m.M
	r = fj
	goto bf
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fl = m.G12
	if fk == fl {
		goto bh
	}
	cS = b + 128 | 4
	I = e
	cT = -2147483647
	s = 0
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	fm = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[94])))
	if t != 0 {
		goto bj
	}
	dc = I
	dd = n
	de = f
	df = l
	dg = p
	dh = r
	di = s
bk:
	bm = dc
	bn = dd
	bo = de
	bp = df
	bq = dg
	br = i
	bs = 1309
	bt = dh
	bu = di
	bv = j
	goto N
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cO {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
bl:
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cP {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
bm:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	cS = b + 128
	I = a9
	cT = 2
	s = ba
	goto bi
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cU {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cU + 1
bn:
	cV = m.Env.PyObject_Vectorcall(m, I, cS, cT, t)
	a = m.M
	if s == 0 {
		goto x
	}
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto x
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cX
	if cX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto ab
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto ac
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	if cV != 0 {
		dk = cV
		goto S
	}
	u = 0
	dc = u
	dd = u
	de = u
	df = u
	dg = u
	dh = u
	di = u
	goto bk
aM:
	dA = 124857
	goto aN
}
func Fn6311(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, k, f, B, l, C, D, b, n, d, E, g, h, o, F, p int32
	var i, q, G, H, r, s, I, J, K, L, N, O, P, t, Q, R int32
	var j, u, v, w, c, S, x, y, z, e int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if l == 0 {
		goto f
	}
	C = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, k)
	a = m.M
	b = C
g:
	n = -1
	if b == 0 {
		e = n
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.G40
	if d == E {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	F = m.G40
	if o != F {
		h = o
		goto i
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J & -113
	c = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		e = x
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	D = m.Env.PyObject_GetAttr(m, f, k)
	a = m.M
	b = D
	goto g
a:
	return e
c:
	K = m.G23
	if d == K {
		goto k
	}
	L = m.G23
	N = m.Env.PyType_IsSubtype(m, d, L)
	a = m.M
	if N == 0 {
		c = b
		goto b
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if P&32 != 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		c = b
		goto b
	}
	Q = m.G5
	if t == Q {
		c = b
		goto b
	}
	R = m.G1
	j = 0
	u = m.Env.PyCMethod_New(m, R+858140, b, j, j)
	a = m.M
	if u == j {
		e = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = u
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p < 1 {
		goto c
	}
	i = g + 16
	q = p
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = m.G40
	if G == H {
		goto d
	}
	r = q + -1
	if r == 0 {
		goto c
	}
	i = i + 4
	q = r
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	e = 0
	goto a
}
func Fn6505(m *base.Module) int32 {
	a := m.M
	var aJ, b, S, d, D, aK, aL, aM, aN, T, E, aO, aP, aQ, aR, U int32
	var x, aS, aT, aU, aV, aW, V, F, aX, aY, aZ, a0, W, G, a1, a2 int32
	var a3, a4, X, H, a5, a6, a7, a8, Y, n, a9, ba, bb, bc, bd, be int32
	var bf, Z, I, bg, bh, bi, bj, aa, c, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, ab, bP, O, P, bQ, bR, bS, bT int32
	var bU, ac, r, bV, bW, bX, bY, bZ, b0, ad, s, b1, b2, b3, b4, b5 int32
	var b6, ae, y, b7, b8, b9, ca, cb, af, h, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, ag, J, cl, cm, cn, co, ah, k, cp, cq, cr, cs, ai int32
	var ct, cu, cv, aj, z, cw, cx, cy, cz, cA, ak, i, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, al, o, cK, cL, cM, cN, cO, cP, cQ, am, f int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, an, p, c8, c9, da, db, dc, dd, de, ao, t, df, dg, ap, dh int32
	var di, dj, aq, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, ar, e, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, as, j, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, at, u, dZ, d0, d1, d2, d3, d4, au, v, d5, d6, d7, d8, d9 int32
	var ea, av, A, eb, ec, ed, ee, aw, w, ef, eg, eh, ei, ej, ek, ax int32
	var B, el, em, en, eo, ep, ay, K, eq, er, es, et, az, L, eu, ev int32
	var ew, ex, aA, l, ey, ez, eA, eB, eC, eD, eE, eF, aB, q, eG, eH int32
	var eI, eJ, eK, eL, eM, aC, C, eN, eO, eP, eQ, eR, aD, aE, aF, Q int32
	var aG, R, aH, aI, N int32
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq int64
	aJ = m.G0
	b = aJ - 448
	m.G0 = b
	S = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		N = S
		goto b
	}
	D = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aK
	eS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eS
	aL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	T = Fn6525(m, b+264, b+272, aL, aM, aN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[100]))) = T
	if T == 0 {
		goto a
	}
	E = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aO
	eT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	U = Fn6525(m, b+256, b+272, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))) = U
	if U == 0 {
		goto a
	}
	x = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aT
	eU = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	V = Fn6525(m, b+248, b+272, aU, aV, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109]))) = V
	if V == 0 {
		goto a
	}
	F = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aX
	eV = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	aY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[97])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	W = Fn6525(m, b+240, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	eW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[116])))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	X = Fn6525(m, b+232, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	eX = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eX
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[97])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[120])))
	a8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	Y = Fn6525(m, b+224, b+272, a6, a7, a8, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122]))) = Y
	if Y == 0 {
		goto a
	}
	n = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bc
	eY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eY
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	Z = Fn6525(m, b+216, b+272, bd, be, bf, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129]))) = Z
	if Z == 0 {
		goto a
	}
	I = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bg
	eZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eZ
	bh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	bi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	aa = Fn6525(m, b+208, b+272, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134]))) = aa
	if aa == 0 {
		goto a
	}
	c = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bO
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ab
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bP
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = P
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	ac = Fn6525(m, b+200, b+272, bU, bT, bS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = ac
	if ac == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bX
	e1 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e1
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	ad = Fn6525(m, b+192, b+272, bY, bZ, b0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175]))) = ad
	if ad == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b3
	e2 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e2
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
	ae = Fn6525(m, b+184, b+272, b4, b5, b6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	e3 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[184])))
	af = Fn6525(m, b+176, b+272, b9, ca, cb, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185]))) = af
	if af == 0 {
		goto a
	}
	h = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ch
	e4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e4
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	ag = Fn6525(m, b+168, b+272, ci, cj, ck, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192]))) = ag
	if ag == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cl
	e5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e5
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	cn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[194])))
	co = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[195])))
	ah = Fn6525(m, b+160, b+272, cm, cn, co, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[196]))) = ah
	if ah == 0 {
		goto a
	}
	k = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ai
	e6 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e6
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	aj = Fn6525(m, b+152, b+272, ct, cu, cv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cx
	e7 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e7
	cy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	ak = Fn6525(m, b+144, b+272, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[208]))) = ak
	if ak == 0 {
		goto a
	}
	i = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	e8 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e8
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	al = Fn6525(m, b+136, b+272, cH, cI, cJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cN
	e9 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e9
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	am = Fn6525(m, b+128, b+272, cO, cP, cQ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = am
	if am == 0 {
		goto a
	}
	f = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = c4
	fa = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fa
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	an = Fn6525(m, b+120, b+272, c5, c6, c7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = da
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = db
	fb = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fb
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[240])))
	de = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	ao = Fn6525(m, b+112, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	fc = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fc
	dh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	di = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[245])))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	aq = Fn6525(m, b+104, b+272, dh, di, dj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[247]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = du
	fd = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fd
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	dx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	ar = Fn6525(m, b+96, b+272, dv, dw, dx, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253]))) = ar
	if ar == 0 {
		goto a
	}
	e = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dM
	fe = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	dN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	as = Fn6525(m, b+88, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266]))) = as
	if as == 0 {
		goto a
	}
	j = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dV
	ff = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ff
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[272])))
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	at = Fn6525(m, b+80, b+272, dW, dX, dY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[274]))) = at
	if at == 0 {
		goto a
	}
	u = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	fg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fg
	d2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[97])))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	au = Fn6525(m, b+72, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[279]))) = au
	if au == 0 {
		goto a
	}
	v = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	fh = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fh
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281])))
	ea = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	av = Fn6525(m, b+64, b+272, d8, d9, ea, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[283]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eb
	fi = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fj
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[97])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	ee = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	aw = Fn6525(m, b+56, b+272, ec, ed, ee, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[287]))) = aw
	if aw == 0 {
		goto a
	}
	w = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eh
	fk = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fk
	ei = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	ej = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289])))
	ek = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[290])))
	ax = Fn6525(m, b+48, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291]))) = ax
	if ax == 0 {
		goto a
	}
	B = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	fl = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fl
	en = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	eo = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[277])))
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[293])))
	ay = Fn6525(m, b+40, b+272, en, eo, ep, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[294]))) = ay
	if ay == 0 {
		goto a
	}
	K = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eq
	fm = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fm
	er = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97])))
	es = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	et = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[297])))
	az = Fn6525(m, b+32, b+272, er, es, et, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[298]))) = az
	if az == 0 {
		goto a
	}
	L = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eu
	fn = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fn
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[300])))
	ex = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[301])))
	aA = Fn6525(m, b+24, b+272, ev, ew, ex, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302]))) = aA
	if aA == 0 {
		goto a
	}
	l = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eC
	fo = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fo
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[307])))
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[308])))
	aB = Fn6525(m, b+16, b+272, eD, eE, eF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eJ
	fp = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fp
	eK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	eL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[311])))
	eM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[312])))
	aC = Fn6525(m, b+8, b+272, eK, eL, eM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313]))) = aC
	if aC == 0 {
		goto a
	}
	C = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eO
	fq = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b))) = fq
	eP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[316])))
	eR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[317])))
	aD = Fn6525(m, b, b+272, eP, eQ, eR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[318]))) = aD
	if aD == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		N = 0
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	Q = 0
	if aF == Q {
		aI = Q
		goto c
	}
	N = Q
b:
	m.G0 = b + 448
	return N
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = aI
	goto b
a:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		N = S
		goto b
	}
	R = -1
	aH = aG + R
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		N = R
		goto b
	}
	aI = R
	goto c
}
func Fn6998(m *base.Module, l0 int32) int32 {
	a := m.M
	var db, d, dc, aW, dd, de, df, aX, aY, aa, aq, aZ, a0, a1, a2, a3 int32
	var a4, ar, dg, dh, di, dj, as, a5, at, a6, dk, a7, au, dl, a8, dm int32
	var a9, ba, bb, bc, bd, be, bf, av, p, T, bg, bh, aw, dn, do, J int32
	var ab, z, dp, dq, bi, bj, dr, bk, bl, ax, U, ds, dt, ay, ac, az int32
	var aA, ad, ae, aB, af, aC, aD, du, dv, bm, bn, ag, dw, ah, bo, bp int32
	var dx, bq, br, dy, bs, ai, aE, aF, bt, bu, aG, dz, dA, dB, bv, dC int32
	var bw, V, bx, by, bz, bA, dD, dE, bB, dF, dG, dH, dI, aH, dJ, dK int32
	var dL, dM, aI, dN, dO, bC, dP, dQ, s, aJ, dR, dS, bD, dT, K, dU int32
	var A, bE, dV, bF, L, bG, dW, dX, dY, bH, bI, bJ, bK, bL, dZ, d0 int32
	var B, bM, d1, bN, N, bO, d2, d3, d4, bP, bQ, bR, bS, bT, d5, r int32
	var bU, bV, aj, bW, O, bX, d6, d7, d8, bY, bZ, P, b0, d9, ea, eb int32
	var b1, b2, b3, b4, b5, ec, Q, aK, b6, ed, ee, ef, b7, b8, eg, eh int32
	var x, ei, b9, ej, ca, ek, el, C, cb, cc, aL, cd, em, en, eo, ce int32
	var cf, ep, eq, R, e, cg, ch, ci, ak, f, cj, ck, cl, i, cm, aM int32
	var cn, er, es, g, et, eu, co, cp, q, aN, cq, ev, ew, ex, cr, ey int32
	var ez, eA, eB, eC, eD, cs, eE, eF, ct, cu, cv, eG, eH, D, eI, cw int32
	var eJ, eK, eL, cx, cy, cz, cA, cB, cC, cD, cE, o, cF, al, cG, eM int32
	var eN, eO, cH, cI, eP, eQ, eR, aO, cJ, eS, eT, eU, am, eV, eW, eX int32
	var eY, y, eZ, W, cK, cL, e0, e1, e2, cM, cN, S, cO, cP, e3, e4 int32
	var e5, cQ, cR, an, ao, aP, aQ, aR, cS, j, h, k, l, n, cT, cU int32
	var t, u, v, w, cV, cW, X, Y, Z, E, F, G, cX, cY, H, I int32
	var cZ, c0, c1, e6, e7, e8, aS, aT, c2, c3, c4, c5, b, c, e9, c6 int32
	var fa, fb, aU, c7, ap, fc, c8, c9, fd, fe, ff, fg, fh, fi, da, aV int32
	var fj, fk int64
	_, _, _ = dk, eI, eZ
	db = m.G0
	d = db - 256
	m.G0 = d
	dc = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[319])))
	if aW == 0 {
		goto L
	}
	if aW != l0 {
		goto M
	}
	aV = 0
m:
	m.G0 = d + 256
	return aV
L:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX + 1
N:
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[319]))) = l0
	aa = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[320]))) = aa
	aq = 0
	if aa != 0 {
		goto O
	}
	b = aq
	c = 1
a:
	e9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[319])))
	if c6 == 0 {
		goto P
	}
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[320])))
	if b^1|base.B2i32(fb == 0) != 0 {
		ap = c6
		goto Q
	}
	aU = m.G1
	Fn7011(m, aU+42752, c, aU+2836)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[319])))
	if c7 == 0 {
		goto c
	}
	ap = c7
Q:
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[319]))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c8 {
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c9
	if c9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c:
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[319])))
	if fi != 0 {
		goto R
	}
	da = -1
S:
	aV = da
	goto m
M:
	dd = m.G1
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+121512)
	a = m.M
	aV = -1
	goto m
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ + 1
T:
	a0 = m.G1
	a1 = m.Env.PyImport_AddModuleRef(m, a0+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[321]))) = a1
	if a1 == 0 {
		b = aq
		c = 1
		goto a
	}
	a2 = m.G1
	a3 = m.Env.PyImport_AddModuleRef(m, a2+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[322]))) = a3
	if a3 == 0 {
		b = aq
		c = 1
		goto a
	}
	a4 = 0
	ar = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[319])))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[321])))
	di = m.Env.PyObject_SetAttrString(m, dg, ar+95542, dh)
	a = m.M
	if !(a4 <= di) {
		b = a4
		c = 1
		goto a
	}
	dj = m.G7
	as = *(*int32)(unsafe.Add(a, uint32(dj)))
	if as&-65536 == 51314688 {
		goto U
	}
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(as) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(as)>>(uint(a5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at + 42757
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = at + 54148
	a6 = d + 48
	dk = m.Env.PyOS_snprintf(m, a6, int32(200), at+72410, d+a5)
	a = m.M
	a7 = 1
	au = 0
	dl = m.Env.PyErr_WarnEx(m, au, a6, a7)
	a = m.M
	if dl < au {
		b = au
		c = a7
		goto a
	}
U:
	a8 = 0
	dm = m.G1
	a9 = m.Env.PyTuple_New(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[323]))) = a9
	if a9 == 0 {
		b = a8
		c = 1
		goto a
	}
	ba = 0
	bb = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, bb+124857, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[324]))) = bc
	if bc == 0 {
		b = ba
		c = 1
		goto a
	}
	bd = 0
	be = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, be+124857, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[325]))) = bf
	if bf == 0 {
		b = bd
		c = 1
		goto a
	}
	av = 0
	p = m.Env.PyBytes_FromStringAndSize(m, av, int32(707))
	a = m.M
	if p == av {
		b = av
		c = 1
		goto a
	}
	T = p + 16
	bg = 0
	bh = bg
	aw = bg
V:
	dn = m.G1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn+473024+aw))))
	J = bh
	ab = do | 65280
	z = aw + 1
W:
	if ab&1 == 0 {
		goto X
	}
	dp = m.G1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+473024+z))))
	*(*uint8)(unsafe.Add(a, uint32(T+J))) = uint8(dq)
	bi = 1
	ad = J + bi
	ae = z + bi
Y:
	if 707 <= uint32(ad) {
		goto Z
	}
	if ab&512 == 0 {
		bh = ad
		aw = ae
		goto V
	}
	J = ad
	ab = int32(uint32(ab) >> 1)
	z = ae
	goto W
Z:
	if ae != 507 {
		goto aa
	}
	aB = 0
	af = aB
	aC = aB
	aD = aB
ab:
	du = m.G1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du+472848+af))))
	bm = dv & 63
	bn = 0
	ag = m.Env.PyUnicode_DecodeUTF8(m, T+aC, bm, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ag
	if ag == bn {
		ah = ag
		goto n
	}
	if uint32(aD) < 7 {
		ah = ag
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ah = dw
n:
	if ah != 0 {
		goto ac
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto h
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	b = 0
	c = 1
	goto a
X:
	bj = z + 2
	dr = m.G1
	bk = dr + 473024 + z
	bl = int32(*(*int8)(unsafe.Add(a, uint32(bk))))
	ax = bl & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bk+1))))
	if bl <= -1 {
		goto ad
	}
	ay = bj
	ac = U
	az = ax
o:
	aA = ac + 3
	if aA == 0 {
		goto ae
	}
	base.MemoryCopy(m, T+J, T+(J-(az+ac))+-3, aA)
ae:
	ad = aA + J
	ae = ay
	goto Y
ad:
	if !(base.I32_extend8_s(U) < 0) {
		ay = bj
		ac = U & 31
		az = U<<2&384 + ax
		goto o
	}
	ds = m.G1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds+473024+z+2))))
	ay = z + 3
	ac = dt
	az = U<<7&16256 + ax
	goto o
p:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	b = c4
	c = c5
	goto a
aa:
	e6 = m.G1
	e7 = m.G6
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	m.Env.PyErr_SetString(m, e8, e6+71391)
	a = m.M
	aS = 0
	aT = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c2 {
		b = aS
		c = aT
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c3
	if c3 != 0 {
		b = aS
		c = aT
		goto a
	}
	c4 = aS
	c5 = aT
	goto p
af:
	dy = m.G1
	bs = m.Env.PyBytes_FromStringAndSize(m, T+bq, int32(46))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[326]))) = bs
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if bs != 0 {
		goto ag
	}
	aE = 0
	aF = 1
	if 1073741823 < ai {
		b = aE
		c = aF
		goto a
	}
	bt = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt == 0 {
		c4 = aE
		c5 = aF
		goto p
	}
	b = aE
	c = aF
	goto a
ac:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx+1010756+af+88))) = ah
	bq = aC + bm
	br = aD + 1
	if br != 44 {
		af = af + 4
		aC = bq
		aD = br
		goto ab
	}
	goto af
ag:
	if 1073741823 < ai {
		goto q
	}
	bu = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aG = 88
ah:
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz+1010756+aG)))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		goto h
	}
	bv = aG + 4
	if bv != 268 {
		aG = bv
		goto ah
	}
	dC = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	bw = 1
	V = m.Env.PyTuple_Pack(m, bw, d)
	a = m.M
	if V == 0 {
		goto ai
	}
	bx = m.G1
	by = Fn6999(m, 0, bx+868304, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[327]))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bz {
		bB = by
		goto aj
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bA
	if bA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[327])))
	bB = dE
aj:
	if bB != 0 {
		goto al
	}
ai:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF != 0 {
		b = 1
		c = bw
		goto a
	}
al:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG != 0 {
		goto d
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[328])))
	if dI == 0 {
		goto am
	}
	aH = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[319])))
	dK = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[329])))
	dL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[330])))
	dM = m.Env.PyObject_SetAttr(m, dJ, dK, dL)
	a = m.M
	if dM < 0 {
		goto d
	}
am:
	aI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aI == 0 {
		goto d
	}
	dN = m.G1
	dO = m.Env.PyDict_GetItemString(m, aI, dN+42757)
	a = m.M
	if dO != 0 {
		goto an
	}
	bC = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[319])))
	dQ = m.Env.PyDict_SetItemString(m, aI, bC+42757, dP)
	a = m.M
	if dQ < 0 {
		goto d
	}
an:
	s = m.G1
	aJ = m.G16
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[331]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[332]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[333]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[334]))) = s + 1011016
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[335]))) = s + 1010984
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[336]))) = s + 1010980
	dR = Fn7000(m)
	a = m.M
	if dR < 0 {
		goto d
	}
	dS = Fn7001(m)
	a = m.M
	if dS < 0 {
		goto d
	}
	bD = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dT
	K = 1
	dU = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[338])))
	A = Fn7002(m, dU, d+48, K)
	a = m.M
	if A != 0 {
		goto ao
	}
	b = K
	c = 3
	goto a
d:
	c1 = 1
	b = c1
	c = c1
	goto a
ao:
	bE = 3
	dV = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[337])))
	L = Fn7003(m, A, bF)
	a = m.M
	if L == 0 {
		an = bE
		ao = A
		goto f
	}
	bG = 0
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[320])))
	dY = m.Env.PyDict_SetItem(m, dX, bF, L)
	a = m.M
	if bG <= dY {
		goto ap
	}
	j = bE
	h = A
	k = bG
	l = L
	n = 0
b:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto r
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if l == 0 {
		X = j
		Y = k
		Z = n
		goto i
	}
	t = j
	u = k
	v = l
	w = n
e:
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		X = t
		Y = u
		Z = w
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		X = t
		Y = u
		Z = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	X = t
	Y = u
	Z = w
i:
	if Z == 0 {
		H = X
		I = Y
		goto j
	}
	E = X
	F = Y
	G = Z
g:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		H = E
		I = F
		goto j
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		H = E
		I = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	H = E
	I = F
j:
	if I == 0 {
		b = K
		c = H
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		b = K
		c = H
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		b = K
		c = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	b = K
	c = H
	goto a
k:
	cS = 0
	j = aP
	h = aQ
	k = aR
	l = cS
	n = cS
	goto b
f:
	aP = an
	aQ = ao
	aR = 0
	goto k
ap:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	bL = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[340])))
	B = Fn7002(m, d0, d+48, 1)
	a = m.M
	if B == 0 {
		b = 1
		c = 5
		goto a
	}
	bM = 5
	d1 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[339])))
	N = Fn7003(m, B, bN)
	a = m.M
	if N == 0 {
		an = bM
		ao = B
		goto f
	}
	bO = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[320])))
	d4 = m.Env.PyDict_SetItem(m, d3, bN, N)
	a = m.M
	if !(bO <= d4) {
		j = bM
		h = B
		k = bO
		l = N
		n = 0
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	bT = m.G1
	fj = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fj
	d5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[342])))
	r = Fn7002(m, d5, d+48, 2)
	a = m.M
	if r == 0 {
		b = 1
		c = 6
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[343])))
	aj = 6
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[341])))
	O = Fn7003(m, r, bW)
	a = m.M
	if O == 0 {
		an = aj
		ao = r
		goto f
	}
	bX = 0
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[320])))
	d8 = m.Env.PyDict_SetItem(m, d7, bW, O)
	a = m.M
	if !(bX <= d8) {
		j = aj
		h = r
		k = bX
		l = O
		n = 0
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto w
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bZ
	if bZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	P = Fn7003(m, r, bV)
	a = m.M
	if P == 0 {
		an = aj
		ao = r
		goto f
	}
	b0 = 0
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[320])))
	eb = m.Env.PyDict_SetItem(m, ea, bV, P)
	a = m.M
	if !(b0 <= eb) {
		j = aj
		h = r
		k = b0
		l = P
		n = 0
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		goto x
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
x:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	b5 = m.G1
	fk = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fk
	ec = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ec
	Q = Fn7004(m, d+48, 3)
	a = m.M
	if Q == 0 {
		b = 1
		c = 8
		goto a
	}
	aK = 0
	b6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[320])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[346])))
	ef = m.Env.PyDict_SetItem(m, ed, ee, Q)
	a = m.M
	if !(aK <= ef) {
		aP = 8
		aQ = Q
		aR = aK
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[339])))
	x = Fn7005(m, eh)
	a = m.M
	if x == 0 {
		b = 1
		c = 14
		goto a
	}
	ei = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[347])))
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if ca == 0 {
		goto aq
	}
	ek = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, x, b9)
	a = m.M
	C = ek
ar:
	if C != 0 {
		goto as
	}
	aP = 14
	aQ = x
	aR = aK
	goto k
aq:
	el = m.Env.PyObject_GetAttr(m, x, b9)
	a = m.M
	C = el
	goto ar
as:
	cb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	aL = 0
	cd = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[320])))
	en = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[347])))
	eo = m.Env.PyDict_SetItem(m, em, en, C)
	a = m.M
	if !(aL <= eo) {
		t = 14
		u = 0
		v = C
		w = aL
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[337])))
	R = Fn7005(m, eq)
	a = m.M
	if R == 0 {
		b = 1
		c = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = R
	e = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if e == 0 {
		t = 17
		u = 0
		v = R
		w = aL
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto C
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
at:
	ak = 17
	f = Fn7006(m, e)
	a = m.M
	if f == 0 {
		cj = 0
		j = ak
		h = e
		k = cj
		l = e
		n = cj
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto D
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	i = Fn7007(m, f)
	a = m.M
	if i == 0 {
		cm = 0
		j = ak
		h = e
		k = cm
		l = cm
		n = f
		goto b
	}
	aM = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[344])))
	er = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[348])))
	es = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[349])))
	g = Fn7008(m, i, f, cn, cn, er, es)
	a = m.M
	if g == 0 {
		j = ak
		h = e
		k = 0
		l = i
		n = f
		goto b
	}
	if f == e {
		goto au
	}
	et = m.G1
	eu = m.Env.PyDict_SetItemString(m, g, et+96495, e)
	a = m.M
	if eu < 0 {
		j = ak
		h = e
		k = g
		l = i
		n = f
		goto b
	}
au:
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		t = 17
		u = g
		v = i
		w = f
		goto e
	}
	aN = 17
	cq = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[350])))
	ew = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[351])))
	ex = m.Env.PyDict_SetItem(m, q, ev, ew)
	a = m.M
	if ex < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cr = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[352])))
	ez = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[353])))
	eA = m.Env.PyDict_SetItem(m, q, ey, ez)
	a = m.M
	if eA < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eC = m.G16
	eD = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[354])))
	if eB != eC {
		goto av
	}
	eE = m.Env.PyDict_SetItem(m, g, cs, q)
	a = m.M
	ct = eE
aw:
	if ct < 0 {
		j = aN
		h = q
		k = g
		l = i
		n = f
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cu {
		goto F
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cv
	if cv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[344])))
	D = Fn7009(m, i, eH, f, g)
	a = m.M
	if D != 0 {
		goto ax
	}
	t = 17
	u = g
	v = i
	w = f
	goto e
av:
	eF = m.Env.PyObject_SetItem(m, g, cs, q)
	a = m.M
	ct = eF
	goto aw
ax:
	eI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cw = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[320])))
	eK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[344])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, D)
	a = m.M
	if !(0 <= eL) {
		j = 17
		h = D
		k = g
		l = i
		n = f
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto G
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		goto H
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto I
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cD {
		goto J
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	if cE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 32
		goto a
	}
	cF = 0
	al = 32
	cG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[355])))
	eN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[341])))
	eO = m.Env.PyDict_SetItem(m, o, eM, eN)
	a = m.M
	if eO < cF {
		E = al
		F = cF
		G = o
		goto g
	}
	cH = 0
	cI = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[356])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[357])))
	eR = m.Env.PyDict_SetItem(m, o, eP, eQ)
	a = m.M
	if eR < cH {
		E = al
		F = cH
		G = o
		goto g
	}
	aO = 0
	cJ = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[358])))
	eT = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[344])))
	eU = m.Env.PyDict_SetItem(m, o, eS, eT)
	a = m.M
	if eU < aO {
		E = al
		F = aO
		G = o
		goto g
	}
	am = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[345])))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[348])))
	eX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[320])))
	eY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[359])))
	y = Fn7010(m, eV, eW, eX, eY)
	a = m.M
	if y == 0 {
		E = al
		F = aO
		G = o
		goto g
	}
	eZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = o
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	if W == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	cK = 0
	cL = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[320])))
	e1 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[345])))
	e2 = m.Env.PyDict_SetItem(m, e0, e1, y)
	a = m.M
	if !(cK <= e2) {
		t = 32
		u = 0
		v = y
		w = cK
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		goto d
	}
	cO = 0
	cP = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[320])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[360])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, S)
	a = m.M
	if !(cO <= e5) {
		t = 1
		u = 0
		v = S
		w = cO
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cQ {
		goto c
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cR
	if cR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto c
P:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd != 0 {
		goto c
	}
	fe = m.G1
	ff = m.G3
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	m.Env.PyErr_SetString(m, fg, fe+42752)
	a = m.M
	goto c
R:
	da = 0
	goto S
}
func Fn8422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, cj, b, d, ck, c, g, r, s, aS, cl, cm, cn, t, aT, co int32
	var u, aU, cp, v, aV, cq, w, aW, cr, x, aX, cs, y, aY, ct, z int32
	var aZ, cu, A, a0, cv, B, a1, cw, C, a2, cx, D, a3, cy, E, a4 int32
	var cz, F, a5, cA, G, a6, cB, H, a7, cC, I, a8, cD, J, a9, cE int32
	var K, ba, cF, L, bb, cG, N, bc, cH, O, bd, cI, P, be, cJ, Q int32
	var bf, cK, R, bg, cL, S, bh, cM, T, bi, cN, U, bj, cO, V, bk int32
	var cP, W, bl, cQ, X, bm, cR, Y, bn, cS, Z, bo, cT, aa, bp, cU int32
	var ab, bq, cV, ac, br, cW, ad, bs, bt, h, bu, ae, cX, i, cY, cZ int32
	var c0, j, bv, c1, af, bw, c2, ag, bx, c3, ah, by, c4, ai, bz, c5 int32
	var aj, bA, c6, ak, bB, c7, al, bC, c8, am, bD, c9, an, bE, da, ao int32
	var bF, db, ap, bG, dc, aq, bH, dd, ar, bI, de, as, bJ, df, at, bK int32
	var dg, au, bL, dh, av, bM, di, aw, bN, dj, ax, bO, dk, ay, bP, dl int32
	var az, bQ, dm, aA, bR, dn, aB, bS, do, aC, bT, dp, aD, bU, dq, aE int32
	var bV, dr, aF, bW, ds, aG, bX, dt, aH, bY, du, aI, bZ, dv, aJ, b0 int32
	var dw, aK, b1, dx, aL, b2, dy, aM, b3, dz, aN, b4, dA, aO, b5, b6 int32
	var k, b7, l, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, aP, aQ, n, b8, b9, ca, cb, cc int32
	var o, ec, ed, ee, p, aR, q, cd, ce, cf, cg, ch, ci, e int32
	_, _ = c0, ee
	f = 0
	cj = m.G0
	b = cj - 384
	m.G0 = b
	base.MemoryFill(m, b+224, f, int32(152))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == f {
		e = f
		goto a
	}
	ck = m.G1
	base.MemoryCopy(m, b+64, ck+889296, int32(156))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < g {
		p = g
		goto c
	}
	if r == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 124857
	ec = m.G15
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, o+124398, b)
	a = m.M
	p = 0
c:
	aR = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+224+aR)))
	if q == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cd {
		goto d
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	cf = aR + 4
	if cf != 152 {
		aR = cf
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto h
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ci = m.G1
	Fn8298(m, ci+91627, 220, ci+2515)
	a = m.M
	e = f
a:
	m.G0 = b + 384
	return e
b:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+276))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+364))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+368))
	aP = Fn8424(m, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, l, d)
	a = m.M
	aQ = 0
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+224+aQ)))
	if n == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	ca = aQ + 4
	if ca != 152 {
		aQ = ca
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		e = aP
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		e = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aP
	goto a
f:
	if l2 != 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if bv < 1073741824 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = af
p:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c2 != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bx {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bx + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ag
q:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if c3 != 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ah
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c4 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bz {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ai
u:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c5 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bA + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aj
w:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c6 != 0 {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bB {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bB + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ak
y:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if c7 != 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c8 != 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = am
C:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 != 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bE + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = an
E:
	da = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if da != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bF {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bF + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ao
G:
	db = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if db != 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bG + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ap
I:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dc != 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aq
K:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if dd != 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bI + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ar
M:
	de = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if de != 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = as
O:
	df = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if df != 0 {
		goto Q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bK + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = at
Q:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dg != 0 {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = au
S:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dh != 0 {
		goto U
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = av
U:
	di = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if di != 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aw
W:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if dj != 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bO + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ax
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dk != 0 {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ay
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if dl != 0 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bQ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = az
ac:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dm != 0 {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aA
ae:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if dn != 0 {
		goto ag
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aB
ag:
	do = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if do != 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bT + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aC
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if dp != 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = aD
ak:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dq != 0 {
		goto am
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aE
am:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if dr != 0 {
		goto ao
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bW + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = aF
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ds != 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bX + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aG
aq:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if dt != 0 {
		goto as
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bY + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = aH
as:
	du = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if du != 0 {
		goto au
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aI
au:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if dv != 0 {
		goto aw
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aJ
aw:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if dw != 0 {
		goto ay
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+132))
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aK
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if dx != 0 {
		goto aA
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aL
aA:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dy != 0 {
		goto aC
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aM
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if dz != 0 {
		goto aE
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+144))
	b4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = b4 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = aN
aE:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if dA != 0 {
		goto aG
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+148))
	b5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = b5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aO
aG:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if b6 != 0 {
		l = b6
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+152))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b7 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = k
	l = k
	goto b
g:
	cl = m.G1
	cm = Fn8423(m, l3, l1+l2<<2, b+64, d, b+224, l2, r, cl+93776, 1)
	a = m.M
	if cm < 0 {
		p = g
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cn != 0 {
		goto aJ
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = t
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if co != 0 {
		goto aL
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aU + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = u
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cp != 0 {
		goto aN
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = v
aN:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cq != 0 {
		goto aP
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
aP:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cr != 0 {
		goto aR
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = x
aR:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cs != 0 {
		goto aT
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
aT:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct != 0 {
		goto aV
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = z
aV:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cu != 0 {
		goto aX
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a0 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = A
aX:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cv != 0 {
		goto aZ
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
aZ:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cw != 0 {
		goto a1
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a2 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if cx != 0 {
		goto a3
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a3 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = D
a3:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cy != 0 {
		goto a5
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = E
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cz != 0 {
		goto a7
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a5 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = F
a7:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cA != 0 {
		goto a9
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a6 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cB != 0 {
		goto bb
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = H
bb:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cC != 0 {
		goto bd
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+68))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a8 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = I
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cD != 0 {
		goto bf
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+72))
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = J
bf:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cE != 0 {
		goto bh
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ba + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = K
bh:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cF != 0 {
		goto bj
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bb + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
bj:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cG != 0 {
		goto bl
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bc + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = N
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cH != 0 {
		goto bn
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bd + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = O
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cI != 0 {
		goto bp
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+92))
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = be + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
bp:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if cJ != 0 {
		goto br
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bf {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = Q
br:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cK != 0 {
		goto bt
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = R
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if cL != 0 {
		goto bv
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bh {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = S
bv:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if cM != 0 {
		goto bx
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bi + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = T
bx:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if cN != 0 {
		goto bz
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+112))
	bj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bj {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bj + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = U
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cO != 0 {
		goto bB
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bk + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = V
bB:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if cP != 0 {
		goto bD
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bl {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bl + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = W
bD:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if cQ != 0 {
		goto bF
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = X
bF:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if cR != 0 {
		goto bH
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = Y
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cS != 0 {
		goto bJ
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bo {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Z
bJ:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if cT != 0 {
		goto bL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bp + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = aa
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cU != 0 {
		goto bN
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ab
bN:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if cV != 0 {
		goto bP
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+144))
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < br {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = br + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ac
bP:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cW != 0 {
		goto bR
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = ad
bR:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bt != 0 {
		ae = bt
		goto bT
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bu + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = h
	ae = h
bT:
	if l2 != 0 {
		l = ae
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cX != 0 {
		l = ae
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 124857
	cY = m.G15
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, i+124398, b+32)
	a = m.M
	p = g
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = s
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c1 != 0 {
		goto p
	}
	goto i
	goto i
}
func Fn9062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, cu, b, aU, G, aV, aj, aW, ak, aX, al, aY, cv, cw, am, aZ int32
	var an, a0, ao, a1, H, cx, cy, cz, cA, cB, a2, a3, ap, aq, cC, ar int32
	var as, u, v, cD, cE, cF, cG, a4, d, e, c, z, cH, a5, cI, cJ int32
	var cK, cL, a6, cM, A, at, a7, au, a8, a9, ba, bb, B, bc, av, aw int32
	var ax, cN, cO, ay, bd, cP, az, cQ, be, n, cR, cS, cT, cU, cV, I int32
	var bf, bg, cW, cX, cY, bh, cZ, c0, bi, c1, J, aA, K, c2, c3, aB int32
	var bj, c4, L, bk, c5, c6, c7, bl, c8, c9, da, db, o, dc, dd, de int32
	var df, dg, N, bm, bn, s, bo, dh, di, bp, C, bq, O, dj, br, bs int32
	var dk, dl, dm, bt, dn, bu, aC, do, aD, bv, dp, dq, t, bw, dr, bx int32
	var by, ds, dt, du, dv, bz, dw, bA, k, aE, bB, bC, dx, dy, p, dz int32
	var dA, dB, dC, dD, aF, bD, bE, bF, bG, bH, bI, w, dE, bJ, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, P, dQ, bK, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, Q, g, aG, d2, bL, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, D, x, aH, ee, bM, ef, eg, eh, ei int32
	var ej, ek, el, em, en, eo, ep, R, q, aI, eq, er, es, bN, et, eu int32
	var ev, bO, aJ, aK, aL, aM, bP, bQ, bR, bS, aN, bT, bU, bV, bW, ew int32
	var ex, S, T, bX, bY, aO, bZ, aP, ey, b0, ez, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, U, l, aQ, eK, b1, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, V, b2, r, b3, eW, eX, b4, eY, eZ, aR, b5 int32
	var b6, b7, b8, W, b9, ca, cb, cc, cd, aS, ce, h, i, j, cf, X int32
	var Y, Z, aa, ab, cg, f, ac, ch, ci, ad, cj, ck, ae, cl, cm, E int32
	var af, e0, e1, e2, ag, cn, co, ah, cp, cq, ai, cr, cs, ct, F int32
	var e3, e4 int64
	var e5, e6, y, e7, e8 float64
	_, _ = cz, e2
	aT = 0
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e4
	if l3 == aT {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto h
	}
	if G == 0 {
		goto u
	}
	aV = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 13767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27538
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, H+124398, b)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	ct = m.G1
	Fn8736(m, ct+13746, 2846, ct+3760)
	a = m.M
	F = 0
j:
	m.G0 = b + 112
	return F
h:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 13767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 27538
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, af+124398, b+32)
	a = m.M
	goto h
aa:
	E = v + 2
	goto g
ab:
	E = v + 3
	goto g
ac:
	E = l2 + aq
	goto g
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = m.G10
	if z != cH {
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G10
	if a5 != cI {
		goto ae
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(e5, e6) == 0 {
		goto a
	}
b:
	do = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[363])))
	bv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bv {
		f = aD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv + 1
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[363])))
	f = dq
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		goto p
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto q
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cj {
		goto q
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ck
	if ck != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		F = f
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		F = f
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		F = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	F = f
	goto j
x:
	a2 = 3
	a3 = l2 & a2
	if a3 == a2 {
		as = l2
		goto af
	}
	ap = b + 64 + l2<<2
	aq = 0
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cC == 0 {
		goto ac
	}
	ar = aq + 1
	if a3^ar != 3 {
		ap = ap + 4
		aq = ar
		goto ag
	}
	as = l2 + ar
af:
	if uint32(l2) < 3 {
		goto k
	}
	u = b + 64 + as<<2
	v = as
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	if cD == 0 {
		E = v
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cE != 0 {
		goto ai
	}
	E = v + 1
	goto g
X:
	cA = m.G1
	cB = Fn8873(m, l3, aV, b+80, b+64, l2, G, cA+13767)
	a = m.M
	if cB < 0 {
		goto h
	}
	goto x
u:
	if l2 != 3 {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto k
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	cv = m.G1
	cw = Fn8873(m, l3, aV, b+80, b+64, l2, G, cv+13767)
	a = m.M
	if cw < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto x
w:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto v
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto w
ai:
	cF = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cF == 0 {
		goto aa
	}
	cG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if cG == 0 {
		goto ab
	}
	a4 = v + 4
	if a4 != 3 {
		u = u + 16
		v = a4
		goto ah
	}
	goto k
l:
	Fn8704(m, Z)
	a = m.M
	Fn8704(m, X)
	a = m.M
	Fn8704(m, Y)
	a = m.M
	Fn8704(m, aa)
	a = m.M
	cg = m.G1
	Fn8736(m, cg+13746, ab, cg+3760)
	a = m.M
	f = 0
	goto c
d:
	cf = 0
	X = cf
	Y = cf
	Z = h
	aa = i
	ab = j
	goto l
r:
	ce = 0
	h = ce
	i = ce
	j = aS
	goto d
y:
	h = cd
	i = 0
	j = 2848
	goto d
ap:
	t = 0
	bw = Fn8874(m, c, d)
	a = m.M
	if t <= bw {
		goto aq
	}
	h = 0
	i = t
	j = 2850
	goto d
a:
	dj = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[364])))
	if d == br {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = m.G26
	if bs != dk {
		goto ar
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = dl & 1
z:
	if aC == 0 {
		goto ap
	}
	goto b
m:
	if 0 < O {
		goto b
	}
	goto a
s:
	if C == 0 {
		goto a
	}
	if A&2 != 0 {
		goto as
	}
	bq = C
at:
	O = bq
	goto m
t:
	aS = 2848
	goto r
A:
	if bp == 0 {
		goto a
	}
	goto b
au:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	di = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = dh - di
	goto s
e:
	bo = 0
	if bo <= s {
		bp = s
		goto A
	}
	cd = bo
	goto y
f:
	o = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if o == 0 {
		goto t
	}
	dc = m.G18
	if o == dc {
		goto B
	}
	dd = m.G17
	if o == dd {
		goto B
	}
	de = m.G5
	if o != de {
		goto av
	}
B:
	df = m.G18
	N = base.B2i32(o == df)
aw:
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		s = N
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		s = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = N
	goto e
ad:
	cL = m.G26
	if z != cL {
		goto ax
	}
	if c == d {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G26
	if a6 != cM {
		goto ay
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != at {
		goto az
	}
	B = int32(uint32(A) >> 3)
aA:
	if B == 0 {
		goto a
	}
	if B == 1 {
		goto au
	}
	bc = B<<2 + 8
	av = B
	aw = c + bc
	ax = d + bc
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aw)))
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cN - cO
	if uint32(av) < 2 {
		C = ay
		goto s
	}
	bd = -4
	if ay == 0 {
		av = av + -1
		aw = aw + bd
		ax = ax + bd
		goto aB
	}
	C = ay
	goto s
ae:
	cJ = m.G26
	if a5 != cJ {
		goto f
	}
	cK = Fn8972(m, c, d)
	a = m.M
	s = cK
	goto e
ax:
	cW = m.G27
	if z != cW {
		goto aC
	}
	if c == d {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G27
	if cX != cY {
		goto f
	}
	bh = m.Env.PyUnicode_Compare(m, c, d)
	a = m.M
	if bh != -1 {
		goto aD
	}
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ != 0 {
		goto t
	}
aD:
	if bh <= 0 {
		goto a
	}
	goto b
ay:
	cP = m.G10
	if a6 != cP {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(az) {
		goto aE
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_lt(y, base.F64_convert_i32_s(cQ*(1-az&3))) == 0 {
		goto a
	}
	goto b
az:
	a7 = 3
	au = A & a7
	a8 = at & a7
	if !(uint32(au) <= uint32(a8)) {
		O = -1
		goto m
	}
	if !(uint32(a8) <= uint32(au)) {
		O = 1
		goto m
	}
	a9 = 3
	ba = int32(uint32(A) >> (uint(a9) % 32))
	bb = (ba - int32(uint32(at)>>(uint(a9)%32))) * (1 - au)
	if bb != 0 {
		O = bb
		goto m
	}
	B = ba
	goto aA
aE:
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto aF
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto a
	}
	goto b
aF:
	be = az & 3
	if base.F64_ge(y, float64(0)) == 0 {
		goto aG
	}
	if 1 < uint32(be) {
		goto a
	}
	if base.F64_lt(y, float64(1.073741824e+09)) != 0 {
		goto b
	}
aH:
	n = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	if n == 0 {
		goto t
	}
	cR = m.G18
	if n == cR {
		goto C
	}
	cS = m.G17
	if n == cS {
		goto C
	}
	cT = m.G5
	if n != cT {
		goto aI
	}
C:
	cU = m.G18
	I = base.B2i32(n == cU)
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		s = I
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		s = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = I
	goto e
aG:
	if be == 0 {
		goto b
	}
	if base.F64_gt(y, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aH
aI:
	cV = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	I = cV
	goto aJ
aC:
	c0 = m.G31
	if z != c0 {
		goto aK
	}
	if c == d {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G31
	if bi != c1 {
		goto aL
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J < aA {
		goto aM
	}
	K = aA
aN:
	if K != 0 {
		goto aO
	}
	if J == 0 {
		goto a
	}
	goto b
aK:
	c7 = m.G32
	if z != c7 {
		goto f
	}
	if c == d {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c8 = m.G32
	if bl != c8 {
		goto aP
	}
	c9 = Fn9064(m, c, d)
	a = m.M
	if c9 == 0 {
		goto a
	}
	goto b
aL:
	c5 = m.G32
	if bi != c5 {
		goto f
	}
	c6 = Fn9063(m, c, d)
	a = m.M
	if c6 == 0 {
		goto a
	}
	goto b
aO:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aB = c2 - c3
	if K < 2 {
		L = aB
		goto D
	}
	if aB != 0 {
		L = aB
		goto D
	}
	bj = 16
	c4 = m.Env.Memcmp(m, c+bj, d+bj, K)
	a = m.M
	L = c4
D:
	if L != 0 {
		goto aQ
	}
	bk = J - aA
aR:
	if 0 < bk {
		goto b
	}
	goto a
aM:
	K = J
	goto aN
aQ:
	bk = L
	goto aR
aP:
	da = m.G31
	if bl != da {
		goto f
	}
	db = Fn9065(m, c, d)
	a = m.M
	bp = db
	goto A
av:
	dg = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	N = dg
	goto aw
as:
	bq = 0 - C
	goto at
ar:
	dm = m.G10
	if bs == dm {
		e7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		aC = base.F64_eq(e7, float64(0))
		goto z
	}
	bt = 0
	dn = m.Env.PyObject_RichCompare(m, d, br, int32(2))
	a = m.M
	bu = Fn8889(m, dn)
	a = m.M
	if bu < bt {
		cd = bt
		goto y
	}
	aC = bu
	goto z
aq:
	if bw == 0 {
		goto aS
	}
	dr = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[365])))
	if c == bx {
		goto aT
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G26
	if by != ds {
		goto aU
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt&-6 != 8 {
		goto E
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = base.B2i32(du == 1)
F:
	if aO == 0 {
		goto E
	}
aT:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bZ {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ + 1
	f = e
	goto c
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ey = m.G27
	if aP != ey {
		goto aV
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		l = e
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b0 + 1
	l = e
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = m.G27
	if aQ != eK {
		goto aW
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		r = c
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b1 + 1
	r = c
H:
	b3 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	eY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = 2
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = 25
	b7 = 31
	b8 = 7
	W = Fn8908(m, b+80, 4, eY+eZ+aR, b5<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b5)>>(uint(aR)%32))&b8|(b4<<(uint(b6)%32)>>(uint(b7)%32)+int32(uint32(b4)>>(uint(aR)%32))&b8))
	a = m.M
	if W != 0 {
		goto aX
	}
	X = l
	Y = r
	Z = 0
	aa = t
	ab = 2851
	goto l
aS:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	aE = 2852
	if k != 0 {
		goto aY
	}
	h = 0
	i = t
	j = aE
	goto d
aU:
	dv = m.G10
	if by == dv {
		e8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aO = base.F64_eq(e8, float64(1))
		goto F
	}
	bz = 0
	dw = m.Env.PyObject_RichCompare(m, c, bx, int32(2))
	a = m.M
	bA = Fn8889(m, dw)
	a = m.M
	if bz <= bA {
		aO = bA
		goto F
	}
	h = bz
	i = 0
	j = 2851
	goto d
aY:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[368])))
	p = m.Env.PyObject_RichCompare(m, k, dy, int32(2))
	a = m.M
	if p == 0 {
		h = k
		i = t
		j = aE
		goto d
	}
	dz = m.G18
	if p == dz {
		goto I
	}
	dA = m.G17
	if p == dA {
		goto I
	}
	dB = m.G5
	if p != dB {
		goto a1
	}
I:
	dC = m.G18
	aF = base.B2i32(p == dC)
a2:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bF = 0
	if aF < bF {
		h = k
		i = bF
		j = aE
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF == bI {
		goto a3
	}
	dE = m.G27
	if w != dE {
		goto a4
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
a6:
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[369])))
	S = Fn8905(m, b+108, ex)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		goto a7
	}
	h = T
	i = 0
	j = 2853
	goto d
a1:
	dD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aF = dD
	goto a2
a3:
	dQ = m.G27
	if w != dQ {
		goto a8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		g = e
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bK + 1
	g = e
L:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d2 = m.G27
	if aG != d2 {
		goto a9
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	x = c
bb:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ee = m.G27
	if aH != ee {
		goto bc
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		q = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bM + 1
	q = d
M:
	aI = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	et = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aJ = 25
	aK = 31
	aL = 2
	aM = 7
	bP = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bQ = Fn8908(m, b+80, 6, et+eu+ev+3, bO<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bO)>>(uint(aL)%32))&aM|(bN<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bN)>>(uint(aL)%32))&aM)|(bP<<(uint(aJ)%32)>>(uint(aK)%32)+int32(uint32(bP)>>(uint(aL)%32))&aM))
	a = m.M
	if bQ != 0 {
		goto bd
	}
	X = 0
	Y = q
	Z = x
	aa = g
	ab = 2854
	goto l
a4:
	dF = m.G26
	if w != dF {
		goto be
	}
	dG = m.G26
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+44))
	dI = m.T0[dH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	P = dI
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	if P != 0 {
		goto a6
	}
	aS = 2853
	goto r
be:
	dJ = m.G10
	if w == dJ {
		dK = m.G10
		dL = *(*int32)(unsafe.Add(a, uint32(dK)+44))
		dM = m.T0[dL].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		P = dM
		goto N
	}
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[371])))
	dP = m.Env.PyObject_Format(m, e, dO)
	a = m.M
	P = dP
	goto N
a8:
	dR = m.G26
	if w != dR {
		goto bf
	}
	dS = m.G26
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+44))
	dU = m.T0[dT].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Q = dU
O:
	if Q != 0 {
		g = Q
		goto L
	}
	aS = 2854
	goto r
bf:
	dV = m.G10
	if w == dV {
		dW = m.G10
		dX = *(*int32)(unsafe.Add(a, uint32(dW)+44))
		dY = m.T0[dX].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Q = dY
		goto O
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[371])))
	d1 = m.Env.PyObject_Format(m, e, d0)
	a = m.M
	Q = d1
	goto O
a9:
	d3 = m.G26
	if aG != d3 {
		goto bg
	}
	d4 = m.G26
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+44))
	d6 = m.T0[d5].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = d6
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	if D != 0 {
		x = D
		goto bb
	}
	h = 0
	i = g
	j = 2854
	goto d
bg:
	d7 = m.G10
	if aG == d7 {
		d8 = m.G10
		d9 = *(*int32)(unsafe.Add(a, uint32(d8)+44))
		ea = m.T0[d9].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		D = ea
		goto P
	}
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[371])))
	ed = m.Env.PyObject_Format(m, c, ec)
	a = m.M
	D = ed
	goto P
bc:
	ef = m.G26
	if aH != ef {
		goto bh
	}
	eg = m.G26
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+44))
	ei = m.T0[eh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	R = ei
Q:
	if R != 0 {
		q = R
		goto M
	}
	h = x
	i = g
	j = 2854
	goto d
bh:
	ej = m.G10
	if aH == ej {
		ek = m.G10
		el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
		em = m.T0[el].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		R = em
		goto Q
	}
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[371])))
	ep = m.Env.PyObject_Format(m, d, eo)
	a = m.M
	R = ep
	goto Q
bd:
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	f = bQ
	goto c
a7:
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		f = S
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		f = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	f = S
	goto c
aV:
	ez = m.G26
	if aP != ez {
		goto bi
	}
	eA = m.G26
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+44))
	eC = m.T0[eB].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	U = eC
U:
	if U != 0 {
		l = U
		goto G
	}
	h = 0
	i = t
	j = 2851
	goto d
bi:
	eD = m.G10
	if aP == eD {
		eE = m.G10
		eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
		eG = m.T0[eF].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		U = eG
		goto U
	}
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[371])))
	eJ = m.Env.PyObject_Format(m, e, eI)
	a = m.M
	U = eJ
	goto U
aW:
	eL = m.G26
	if aQ != eL {
		goto bj
	}
	eM = m.G26
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+44))
	eO = m.T0[eN].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = eO
V:
	if V != 0 {
		r = V
		goto H
	}
	b2 = 0
	X = l
	Y = b2
	Z = b2
	aa = t
	ab = 2851
	goto l
bj:
	eP = m.G10
	if aQ == eP {
		eQ = m.G10
		eR = *(*int32)(unsafe.Add(a, uint32(eQ)+44))
		eS = m.T0[eR].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		V = eS
		goto V
	}
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[371])))
	eV = m.Env.PyObject_Format(m, c, eU)
	a = m.M
	V = eV
	goto V
aX:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b9 {
		goto W
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ca
	if ca != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if !(cb <= 1073741823) {
		f = W
		goto c
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cc
	if cc != 0 {
		f = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = W
	goto c
}
func Fn10533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, b, bg, dS, at, bh, aN, bi, aO, bj, aP, dT, dU, aQ, bk, aR int32
	var bl, au, dV, dW, dX, aS, dY, dZ, bm, aT, aU, bn, d0, bo, bp, aV int32
	var S, T, d1, d2, d3, d4, bq, d5, br, E, g, d6, bs, d7, d8, p int32
	var bt, d9, aW, ea, af, bu, bv, eb, ec, ed, bw, F, bx, by, bz, bA int32
	var bB, G, ee, aX, H, ef, bC, aY, av, bD, ag, bE, aZ, bF, eg, U int32
	var q, r, bG, eh, a0, ei, ah, bH, bI, ej, ek, el, bJ, h, em, bK int32
	var en, bL, eo, ep, V, eq, er, ai, aj, bM, bN, a1, a2, bO, bP, A int32
	var I, aw, ax, bQ, B, bR, bS, bT, bU, bV, bW, es, bX, et, bY, eu int32
	var ev, bZ, ay, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, ew, cf, a3, J, C, ex, cg, ey, ez, eA, eB, eC, a4, ch int32
	var a5, ci, eD, cj, a6, ck, eE, eF, a7, W, cl, d, cm, cn, eG, co int32
	var i, cp, n, cq, cr, cs, ct, ak, cu, cv, cw, cx, s, j, k, cy int32
	var cz, a8, eH, cA, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, az int32
	var cB, o, cC, e, eT, cD, eU, cE, eV, eW, c, X, a9, eX, cF, cG int32
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, aA, e9, ba, aB, cH int32
	var f, aC, fa, fb, fc, cI, fd, fe, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var bb, ff, l, aD, cR, cS, fg, cT, cU, cV, Y, bc, al, am, bd, cW int32
	var fh, cX, cY, cZ, fi, c0, c1, c2, c3, c4, c5, aE, fj, fk, an, c6 int32
	var c7, c8, c9, be, fl, fm, fn, da, db, dc, dd, de, aF, aG, bf, Z int32
	var aa, ab, ac, ad, df, K, L, N, O, P, Q, R, dg, aH, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, t, u, v, w int32
	var x, y, z, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, ao int32
	var ap, dH, ae, D, aI, dI, dJ, aJ, dK, dL, aq, aK, fo, fp, fq, aL int32
	var dM, dN, aM, dO, dP, dQ, ar, as int32
	var fr int64
	_, _ = dX, fq
	dR = m.G0
	b = dR - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	fr = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fr
	if l3 == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto f
	}
	if at == 0 {
		goto G
	}
	bh = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto H
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 56485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au + 27538
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, au+124398, b)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		goto n
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
n:
	dQ = m.G1
	Fn10467(m, dQ+56466, 186, dQ+3285)
	a = m.M
	ar = 0
	as = b
h:
	m.G0 = as + 112
	return ar
f:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dM {
		goto g
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN
	if dN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 56485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 27538
	fo = m.G15
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_Format(m, fp, aK+124398, b+32)
	a = m.M
	goto f
aj:
	aq = S + 2
	goto d
ak:
	aq = S + 3
	goto d
i:
	d5 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[374])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bs == 0 {
		goto al
	}
	d7 = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, g, br)
	a = m.M
	p = d7
am:
	if p != 0 {
		goto an
	}
	ao = b
	ap = 187
j:
	dH = m.G1
	Fn10467(m, dH+56466, ap, dH+3285)
	a = m.M
	ae = 0
	D = ao
I:
	aI = *(*int32)(unsafe.Add(a, uint32(D)+64))
	if aI == 0 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		goto o
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if aJ == 0 {
		ar = ae
		as = D
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dK {
		ar = ae
		as = D
		goto h
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dL
	if dL != 0 {
		ar = ae
		as = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ar = ae
	as = D
	goto h
J:
	bm = (2 - l2) & 3
	if bm == 0 {
		aV = l2
		goto ao
	}
	aT = l2
	aU = b + 64 + l2<<2
	bn = bm
ap:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d0 == 0 {
		aq = aT
		goto d
	}
	bo = aT + 1
	bp = bn + -1
	if bp != 0 {
		aT = bo
		aU = aU + 4
		bn = bp
		goto ap
	}
	aV = bo
ao:
	if uint32(l2+1) < 3 {
		goto i
	}
	S = aV
	T = b + 64 + aV<<2
aq:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d1 == 0 {
		aq = S
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d2 != 0 {
		goto ar
	}
	aq = S + 1
	goto d
ag:
	aS = 0
	dY = m.G1
	dZ = Fn10509(m, l3, bh, b+80, aS, b+64, l2, at, dY+56485, aS)
	a = m.M
	if dZ < aS {
		goto f
	}
	goto J
G:
	if l2 != 2 {
		goto ai
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	goto i
H:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bj {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bj + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = 0
	dT = m.G1
	dU = Fn10509(m, l3, bh, b+80, aP, b+64, l2, at, dT+56485, aP)
	a = m.M
	if dU < aP {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto J
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto H
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if d3 == 0 {
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if d4 == 0 {
		goto ak
	}
	bq = S + 4
	if bq != 2 {
		S = bq
		T = T + 16
		goto aq
	}
	goto i
al:
	d8 = m.Env.PyObject_GetAttr(m, g, br)
	a = m.M
	p = d8
	goto am
an:
	bt = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[375])))
	aW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[376])))
	ea = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aW, ea)
	a = m.M
	if af == 0 {
		goto aw
	}
	bu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bu {
		F = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bu + 1
	F = af
K:
	bx = m.Env.PyObject_IsInstance(m, p, F)
	a = m.M
	if bx == -1 {
		av = F
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto M
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	if bx != 0 {
		goto k
	}
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aX = ee
ax:
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	if H == 0 {
		goto ay
	}
	ef = m.G5
	if H != ef {
		goto az
	}
ay:
	bC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bC != 0 {
		aX = bC
		goto ax
	}
	aY = 0
	U = aY
	q = aY
	r = aY
aA:
	bG = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[375])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[376])))
	ei = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eh, a0, ei)
	a = m.M
	if ah == 0 {
		goto aB
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		h = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
	h = ah
O:
	em = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[374])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bL == 0 {
		goto aC
	}
	eo = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, g, bK)
	a = m.M
	V = eo
aD:
	if V == 0 {
		goto aE
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	er = m.G12
	if eq == er {
		goto aF
	}
	A = 0
	I = h
	aw = b + 84
	ax = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	bQ = 0
	B = Fn10462(m, I, aw, ax, bQ)
	a = m.M
	if A == bQ {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if B == 0 {
		goto a
	}
	es = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[374])))
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(et)+76))
	if bY == 0 {
		goto aG
	}
	eu = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, g, bX, B)
	a = m.M
	bZ = eu
aH:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if bZ < 0 {
		goto aI
	}
	if 1073741823 < ay {
		goto R
	}
	b0 = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if r == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if U == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if q == 0 {
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto k
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < b8 {
		ae = b7
		D = b
		goto I
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = b8 + 1
	ae = b9
	D = b
	goto I
b:
	if v == 0 {
		goto t
	}
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto t
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if z == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if x == 0 {
		goto w
	}
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dB {
		goto w
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dC
	if dC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if w == 0 {
		ao = b
		ap = u
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		ao = b
		ap = u
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		ao = b
		ap = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ao = b
	ap = u
	goto j
S:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	t = dn
	u = dp
	v = dq
	w = dr
	x = ds
	y = dt
	z = du
	goto b
l:
	dg = *(*int32)(unsafe.Add(a, uint32(G)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = U
	if aH == 0 {
		goto y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		goto y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = di
	if di != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
y:
	if r == 0 {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if q == 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dl {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dm
	if dm != 0 {
		t = K
		u = L
		v = N
		w = O
		x = P
		y = Q
		z = R
		goto b
	}
	dn = K
	do = q
	dp = L
	dq = N
	dr = O
	ds = P
	dt = Q
	du = R
	goto S
c:
	df = 0
	K = df
	L = Z
	N = aa
	O = df
	P = ab
	Q = ac
	R = ad
	goto l
A:
	bf = 0
	Z = cf
	aa = a3
	ab = bf
	ac = bf
	ad = bf
	goto c
T:
	eT = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[374])))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if cE == 0 {
		goto aJ
	}
	eV = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, g, cD)
	a = m.M
	c = eV
aK:
	X = 191
	if c == 0 {
		Z = X
		aa = j
		ab = e
		ac = k
		ad = d
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = m.G27
	if a9 != eX {
		goto aL
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if cF <= 1073741823 {
		goto aM
	}
	f = c
B:
	aC = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	cI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	fd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cJ = fd + fe + 37
	cK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cL = 25
	cM = 31
	cN = 2
	cO = 7
	cP = cK<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cK)>>(uint(cN)%32))&cO | (cI<<(uint(cL)%32)>>(uint(cM)%32) + int32(uint32(cI)>>(uint(cN)%32))&cO)
	cQ = 4
	if cP < cQ {
		goto aN
	}
	bb = cQ
aO:
	ff = *(*int32)(unsafe.Add(a, uint32(aC+720848+bb<<2)))
	l = m.Env.PyUnicode_New(m, cJ, ff)
	a = m.M
	if l == 0 {
		aF = f
		aG = e
		goto C
	}
	aD = bb >> 1
	cR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if cR&32 == 0 {
		goto aP
	}
	if cR&64 != 0 {
		goto aQ
	}
	cS = 28
aR:
	cT = l + cS
aS:
	cU = int32(base.Ui32(int32(2147483647)) >> (uint(aD) % 32))
	if cU < cJ {
		goto U
	}
	cV = 0
	Y = cV
	bc = cV
aT:
	al = *(*int32)(unsafe.Add(a, uint32(b+80+bc)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if am == 0 {
		c0 = Y
		goto aU
	}
	if cU-am < Y {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if bd&32 == 0 {
		goto aV
	}
	if bd&64 != 0 {
		goto aW
	}
	cW = 28
aX:
	cX = al + cW
aY:
	if int32(uint32(bd)>>2)&7 != int32(1)<<(uint(aD)%32) {
		goto aZ
	}
	cY = am << (uint(aD) % 32)
	if cY == 0 {
		goto D
	}
	base.MemoryCopy(m, int32(int64(cT)+int64(Y<<(uint(aD)%32))), cX, cY)
D:
	c0 = am + Y
aU:
	c1 = bc + 4
	if c1 != 20 {
		Y = c0
		bc = c1
		goto aT
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto V
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c4 {
		goto W
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c5
	if c5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	fj = m.G9
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	an = Fn10462(m, fk, b+76, -2147483647, aE)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	if an == 0 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	Fn10521(m, an)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c8 {
		Z = X
		aa = j
		ab = aE
		ac = k
		ad = d
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c9
	be = 0
	if c9 != 0 {
		Z = X
		aa = j
		ab = be
		ac = k
		ad = d
		goto c
	}
	dc = be
	dd = be
	de = an
a0:
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	aF = dc
	aG = dd
C:
	K = 0
	L = X
	N = j
	O = aF
	P = aG
	Q = k
	R = d
	goto l
a1:
	cB = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	o = 0
	cC = 187
	if cB != 0 {
		t = o
		u = cC
		v = av
		w = o
		x = o
		y = o
		z = o
		goto b
	}
	dn = o
	do = p
	dp = cC
	dq = av
	dr = o
	ds = o
	dt = o
	du = o
	goto S
a:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ew = m.G9
	cf = 189
	a3 = 0
	if ce == a3 {
		goto A
	}
	J = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ew)))
	if J == C {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	if cg&67108864 == 0 {
		goto a2
	}
	ey = Fn10534(m, J, C)
	a = m.M
	a7 = ey
Y:
	W = 0
	if a7 == W {
		K = W
		L = cf
		N = a3
		O = W
		P = W
		Q = W
		R = W
		goto l
	}
E:
	cl = m.G1
	Fn10467(m, cl+56466, 189, cl+3285)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(G)+88))
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = cm
	if d != 0 {
		goto a3
	}
	cn = *(*int32)(unsafe.Add(a, uint32(G)+92))
	eG = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	s = eG
	j = cm
	k = co
e:
	if s == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eH = m.G27
	if a8 != eH {
		goto a4
	}
	cA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cA + 1
a5:
	e = E
	goto T
Z:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto a
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto a
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	if cc != 0 {
		goto a
	}
	cd = h
	goto Z
aI:
	if 1073741823 < ay {
		goto a
	}
	ca = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ca
	if ca == 0 {
		cd = B
		goto Z
	}
	goto a
az:
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bE + 1
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bF + 1
a7:
	eg = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	U = H
	q = eg
	r = aZ
	goto aA
L:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD <= 1073741823 {
		goto a1
	}
	ag = 0
	t = ag
	u = 187
	v = av
	w = ag
	x = ag
	y = ag
	z = ag
	goto b
aw:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto a8
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bv, ec)
	a = m.M
	if ed == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	bw = Fn10469(m, aW)
	a = m.M
	if bw != 0 {
		F = bw
		goto K
	}
a9:
	av = 0
	goto L
aB:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto ba
	}
	ej = m.G22
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_GivenExceptionMatches(m, bI, ek)
	a = m.M
	if el == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bJ = Fn10469(m, a0)
	a = m.M
	if bJ == 0 {
		goto a
	}
	h = bJ
	goto O
aC:
	ep = m.Env.PyObject_GetAttr(m, g, bK)
	a = m.M
	V = ep
	goto aD
aF:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM + 1
bb:
	bN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bN {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bN + 1
bc:
	a1 = 2
	a2 = b + 80
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		A = aj
		I = ai
		aw = a2
		ax = a1
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	A = aj
	I = ai
	aw = a2
	ax = a1
	goto p
aG:
	ev = m.Env.PyObject_SetAttr(m, g, bX, B)
	a = m.M
	bZ = ev
	goto aH
a2:
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto m
	}
	if -1 < cg {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if eB&1073741824 == 0 {
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if eC&64 == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if a4 == 0 {
		goto bd
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if ch < 1 {
		goto A
	}
	a5 = a4 + 16
	ci = ch
be:
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if eD == C {
		goto E
	}
	cj = ci + -1
	if cj == 0 {
		goto A
	}
	a5 = a5 + 4
	ci = cj
	goto be
m:
	eF = m.Env.PyErr_GivenExceptionMatches(m, J, C)
	a = m.M
	a7 = eF
	goto Y
bd:
	a6 = J
bf:
	if a6 == 0 {
		goto bg
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if ck != C {
		a6 = ck
		goto bf
	}
	goto E
bg:
	eE = m.G24
	a7 = base.B2i32(C == eE)
	goto Y
a3:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cp + 1
bh:
	n = m.Env.PyException_GetTraceback(m, d)
	a = m.M
	if n == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cq + 1
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cr {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cr + 1
bi:
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cs + 1
bj:
	ct = *(*int32)(unsafe.Add(a, uint32(G)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = d
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if n == 0 {
		s = ak
		j = i
		k = 0
		goto e
	}
bk:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		s = ak
		j = i
		k = n
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		s = ak
		j = i
		k = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = ak
	j = i
	k = n
	goto e
ab:
	if n != 0 {
		goto bk
	}
	s = ak
	j = i
	k = 0
	goto e
a4:
	eI = m.G26
	if a8 != eI {
		goto bl
	}
	eJ = m.G26
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+44))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	az = eL
ac:
	if az != 0 {
		e = az
		goto T
	}
	Z = 191
	aa = j
	ab = 0
	ac = k
	ad = d
	goto c
bl:
	eM = m.G10
	if a8 == eM {
		eN = m.G10
		eO = *(*int32)(unsafe.Add(a, uint32(eN)+44))
		eP = m.T0[eO].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		az = eP
		goto ac
	}
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[380])))
	eS = m.Env.PyObject_Format(m, E, eR)
	a = m.M
	az = eS
	goto ac
aJ:
	eW = m.Env.PyObject_GetAttr(m, g, cD)
	a = m.M
	c = eW
	goto aK
ad:
	if 1073741823 < ba {
		f = aB
		goto B
	}
	cH = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cH
	if cH != 0 {
		f = aB
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = aB
	goto B
aL:
	eY = m.G26
	if a9 != eY {
		goto bm
	}
	eZ = m.G26
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+44))
	e1 = m.T0[e0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aA = e1
ae:
	if aA != 0 {
		goto bn
	}
	K = c
	L = X
	N = j
	O = 0
	P = e
	Q = k
	R = d
	goto l
aM:
	cG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	ba = cG
	aB = c
	goto ad
bm:
	e2 = m.G10
	if a9 == e2 {
		e3 = m.G10
		e4 = *(*int32)(unsafe.Add(a, uint32(e3)+44))
		e5 = m.T0[e4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aA = e5
		goto ae
	}
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[380])))
	e8 = m.Env.PyObject_Format(m, c, e7)
	a = m.M
	aA = e8
	goto ae
bn:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = e9
	aB = aA
	goto ad
aN:
	bb = cP
	goto aO
aP:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cT = fg
	goto aS
aQ:
	cS = 20
	goto aR
af:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		aF = f
		aG = e
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		aF = f
		aG = e
		goto C
	}
	dc = f
	dd = e
	de = l
	goto a0
U:
	fl = m.G1
	fm = m.G34
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	m.Env.PyErr_SetString(m, fn, fl+55153)
	a = m.M
	goto af
aV:
	fh = *(*int32)(unsafe.Add(a, uint32(al)+28))
	cX = fh
	goto aY
aW:
	cW = 20
	goto aX
aZ:
	cZ = 0
	fi = m.Env.PyUnicode_CopyCharacters(m, l, Y, al, cZ, am)
	a = m.M
	if fi < cZ {
		goto af
	}
	goto D
	goto D
}
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, dF, b, bd, ab, be, aB, bf, aC, bg, aD, bh, aE, dG, dH, aF int32
	var bi, aG, bj, aH, bk, ac, dI, dJ, dK, aI, dL, dM, bl, bm, aJ, aK int32
	var dN, aL, aM, C, D, dO, dP, dQ, dR, bn, h, f, bo, ad, dS, bp int32
	var dT, bq, dU, dV, q, dW, dX, dY, dZ, br, bs, bt, bu, bv, aN, d0 int32
	var bw, d1, bx, d2, d3, E, by, aO, d4, d, bz, bA, aP, aQ, bB, aR int32
	var d5, d6, bC, d7, bD, d8, d9, s, ea, bE, eb, bF, ec, ed, r, ae int32
	var bG, bH, bI, ee, ef, eg, bJ, c, bK, aS, bL, bM, bN, eh, ei, ej int32
	var ek, bO, bP, bQ, bR, el, bS, em, bT, en, eo, v, ep, w, bU, eq int32
	var er, g, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, es, et, b5, b6 int32
	var af, b7, eu, b8, aT, b9, ca, O, ev, ew, ex, ey, cb, cc, cd, ez int32
	var eA, eB, ag, ce, aU, cf, aV, cg, ch, P, Q, ci, cj, o, ck, cl int32
	var eC, aW, u, R, cm, eD, eE, cn, co, cp, cq, cr, e, p, cs, ct int32
	var eF, eG, eH, eI, cu, cv, eJ, eK, t, x, cw, eL, eM, cx, eN, cy int32
	var eO, eP, F, cz, eQ, eR, aX, aY, cA, cB, cC, cD, cE, aZ, cF, S int32
	var T, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, eS int32
	var cU, cV, eT, eU, eV, ah, cW, ai, aj, ak, G, al, am, an, cX, cY int32
	var y, z, A, B, cZ, c0, c1, c2, c3, a0, a1, a2, a3, a4, a5, U int32
	var c4, c5, ao, ap, aq, ar, as, c6, c7, a6, a7, a8, a9, ba, bb, c8 int32
	var c9, da, V, W, X, H, eW, I, db, eX, eY, at, dc, dd, de, df int32
	var dg, dh, di, i, j, k, l, n, dj, J, K, L, Y, N, dk, dl int32
	var dm, dn, do, dp, dq, dr, au, ds, dt, av, du, dv, aw, dw, dx, Z int32
	var ax, eZ, e0, e1, ay, dy, dz, az, dA, dB, aA, dC, dD, dE, aa int32
	var e2, e3 int64
	_, _, _, _, _ = dK, ey, eB, eV, e1
	bc = 0
	dF = m.G0
	b = dF - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bd = m.G1
	e2 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e3
	if l3 == bc {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto d
	}
	if ab == 0 {
		goto u
	}
	be = l1 + l2<<2
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto af
	default:
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 27564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac + 27538
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, ac+124398, b+48)
	a = m.M
e:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if az == 0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dA {
		goto i
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dB
	if dB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == 0 {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto j
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
j:
	dE = m.G1
	Fn10566(m, dE+27540, 455, dE+2275)
	a = m.M
	aa = 0
f:
	m.G0 = b + 160
	return aa
d:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay == 0 {
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dy {
		goto e
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dz
	if dz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 27564
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 27538
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, ax+124398, b+80)
	a = m.M
	goto d
ah:
	Z = D + 2
	goto b
ai:
	Z = D + 3
	goto b
aj:
	Z = l2 + aK
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
ak:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dS = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[383])))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bq == 0 {
		goto al
	}
	dU = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, h, bp)
	a = m.M
	q = dU
am:
	if q != 0 {
		goto an
	}
	aP = 0
	aQ = 456
x:
	bB = 0
	i = bB
	j = bB
	k = aP
	l = f
	n = aQ
a:
	dj = m.G1
	Fn10566(m, dj+27540, n, dj+2275)
	a = m.M
	J = i
	K = j
	L = k
	Y = l
	N = 0
y:
	if K == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	if J == 0 {
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto l
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	if L == 0 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aw == 0 {
		aa = N
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		aa = N
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dx
	if dx != 0 {
		aa = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aa = N
	goto f
A:
	bl = 3
	bm = l2 & bl
	if bm == bl {
		aM = l2
		goto ao
	}
	aJ = b + 112 + l2<<2
	aK = 0
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dN == 0 {
		goto aj
	}
	aL = aK + 1
	if bm^aL != 3 {
		aJ = aJ + 4
		aK = aL
		goto ap
	}
	aM = l2 + aL
ao:
	if uint32(l2) < 3 {
		goto g
	}
	C = b + 112 + aM<<2
	D = aM
aq:
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if dO == 0 {
		Z = D
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dP != 0 {
		goto ar
	}
	Z = D + 1
	goto b
ae:
	aI = 0
	dL = m.G1
	dM = Fn10684(m, l3, be, b+128, aI, b+112, l2, ab, dL+27564, aI)
	a = m.M
	if dM < aI {
		goto d
	}
	goto A
u:
	if l2 != 3 {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bi {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bi + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bj {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bj + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	goto g
v:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = 0
	dG = m.G1
	dH = Fn10684(m, l3, be, b+128, aE, b+112, l2, ab, dG+27564, aE)
	a = m.M
	if dH < aE {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto A
w:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	goto v
af:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bf + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	goto w
ar:
	dQ = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dQ == 0 {
		goto ah
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if dR == 0 {
		goto ai
	}
	bn = D + 4
	if bn != 3 {
		C = C + 16
		D = bn
		goto aq
	}
	goto g
al:
	dV = m.Env.PyObject_GetAttr(m, h, bp)
	a = m.M
	q = dV
	goto am
p:
	eW = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[384])))
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = db + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	at = m.Env.PyObject_VectorcallMethod(m, eY, b+128, int32(-2147483644), int32(0))
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto B
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if at != 0 {
		goto az
	}
	i = V
	j = W
	k = X
	l = H
	n = 465
	goto a
C:
	i = 0
	j = d
	k = c9
	l = f
	n = da
	goto a
D:
	c9 = c8
	da = 459
	goto C
q:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	i = a7
	j = a8
	k = a9
	l = ba
	n = bb
	goto a
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if c6 <= 1073741823 {
		goto aA
	}
	i = ap
	j = d
	k = aq
	l = ar
	n = as
	goto a
F:
	if U == 0 {
		goto r
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c4 {
		goto r
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c5
	if c5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	if a1 != 0 {
		ao = a1
		ap = a2
		aq = a3
		ar = a4
		as = a5
		goto E
	}
	i = a2
	j = d
	k = a3
	l = a4
	n = a5
	goto a
aB:
	c3 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	a0 = 0
	if c3 == a0 {
		a6 = y
		a7 = z
		a8 = A
		a9 = a0
		ba = f
		bb = B
		goto q
	}
	i = z
	j = A
	k = a0
	l = f
	n = B
	goto a
G:
	i = c0
	j = c1
	k = 0
	l = f
	n = c2
	goto a
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if cZ <= 1073741823 {
		goto aB
	}
	c0 = z
	c1 = A
	c2 = B
	goto G
aC:
	aR = 0
	d5 = m.Env.PyDict_Pop(m, d, ad, aR)
	a = m.M
	if d5 != -1 {
		goto aD
	}
	c9 = aR
	da = 458
	goto C
an:
	dW = m.G18
	if q == dW {
		goto H
	}
	dX = m.G17
	if q == dX {
		goto H
	}
	dY = m.G5
	if q != dY {
		goto aE
	}
H:
	dZ = m.G18
	bt = base.B2i32(q == dZ)
aF:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	if bt != 0 {
		goto aG
	}
	aN = 0
	V = aN
	W = aN
	X = aN
	H = f
	goto p
aE:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if br <= bs {
		bt = bs
		goto aF
	}
	y = q
	z = 0
	A = br
	B = 456
	goto c
aG:
	d0 = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[386])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if bx == 0 {
		goto aH
	}
	d2 = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, h, bw)
	a = m.M
	E = d2
aI:
	by = 457
	if E != 0 {
		goto aJ
	}
	aP = 0
	aQ = by
	goto x
aH:
	d3 = m.Env.PyObject_GetAttr(m, h, bw)
	a = m.M
	E = d3
	goto aI
aJ:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	d4 = m.G16
	d = Fn10563(m, d4, b+132, -2147483647, aO)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if d != 0 {
		goto aC
	}
	aP = aO
	aQ = by
	goto x
aD:
	d6 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[387])))
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bD == 0 {
		goto aK
	}
	d8 = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, h, bC)
	a = m.M
	s = d8
aL:
	if s == 0 {
		c8 = aR
		goto D
	}
	ea = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[388])))
	eb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bF == 0 {
		goto aM
	}
	ec = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, s, bE)
	a = m.M
	r = ec
aN:
	if r != 0 {
		goto aO
	}
	ae = 0
	ai = ae
	aj = f
	ak = 459
	G = s
	al = ae
	am = ae
	an = ae
s:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto K
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	a1 = am
	a2 = ai
	a3 = an
	a4 = aj
	a5 = ak
	U = al
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, h, bC)
	a = m.M
	s = d9
	goto aL
aM:
	ed = m.Env.PyObject_GetAttr(m, s, bE)
	a = m.M
	r = ed
	goto aN
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bI + 1
aP:
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	bJ = 0
	c = m.Env.PyObject_VectorcallMethod(m, eg, b+128, int32(-2147483645), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto t
	}
	aS = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		bM = aS
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL
aQ:
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		c8 = bJ
		goto D
	}
	eh = m.G18
	if c == eh {
		goto M
	}
	ei = m.G17
	if c == ei {
		goto M
	}
	ej = m.G5
	if c != ej {
		goto aR
	}
M:
	ek = m.G18
	bQ = base.B2i32(c == ek)
aS:
	if bQ != 0 {
		goto aT
	}
	V = c
	W = d
	X = 0
	H = f
	goto p
aR:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto aS
	}
	i = c
	j = d
	k = bO
	l = f
	n = 460
	goto a
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
aU:
	el = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[390])))
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bT == 0 {
		goto aV
	}
	en = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, h, bS)
	a = m.M
	v = en
aW:
	if v != 0 {
		goto aX
	}
	ao = c
	ap = c
	aq = 0
	ar = f
	as = 461
	goto E
aV:
	eo = m.Env.PyObject_GetAttr(m, h, bS)
	a = m.M
	v = eo
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	ep = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[391])))
	if w != 0 {
		goto aY
	}
	b2 = c
	b3 = v
aZ:
	a1 = b2
	a2 = c
	a3 = 0
	a4 = f
	a5 = 461
	U = b3
	goto F
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = m.G13
	if b4 == es {
		goto a1
	}
	et = m.G14
	if b4 != et {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b5 != 2 {
		O = b5
		goto N
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		b8 = b6
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = eu
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if b9 <= 1073741823 {
		aV = aT
		cg = af
		ch = b9
		goto O
	}
	P = aT
	Q = af
P:
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		e = P
		p = Q
		goto h
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj == 0 {
		cp = g
		cq = P
		cr = Q
		goto Q
	}
	e = P
	p = Q
h:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto R
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	eF = m.G18
	if e == eF {
		goto S
	}
	eG = m.G17
	if e == eG {
		goto S
	}
	eH = m.G5
	if e != eH {
		goto a4
	}
S:
	eI = m.G18
	cv = base.B2i32(e == eI)
a5:
	if cv != 0 {
		goto a6
	}
	V = c
	W = d
	X = e
	H = p
	goto p
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bU + 1
a7:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[392])))
	g = m.Env.PyObject_VectorcallMethod(m, er, b+128, int32(-2147483645), w)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto T
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto U
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if g != 0 {
		goto a0
	}
	b1 = 0
	b2 = b1
	b3 = b1
	goto aZ
W:
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	eS = Fn10717(m)
	a = m.M
	if eS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cU = m.G1
	if u != 0 {
		goto a9
	}
	cV = 27538
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cU + cV
	eT = m.G9
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, cU+52812, b+32)
	a = m.M
a8:
	ah = 0
	cW = 461
	if u == ah {
		c0 = c
		c1 = d
		c2 = cW
		goto G
	}
	ai = c
	aj = f
	ak = cW
	G = u
	al = ah
	am = ah
	an = ah
	goto s
Q:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	e = cq
	p = cr
	goto h
a2:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bb
	}
	y = g
	z = c
	A = d
	B = 461
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(aV))) = ch + 1
	P = aV
	Q = cg
	goto P
bc:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ce {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ce + 1
bd:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741824 <= cf {
		P = aU
		Q = ag
		goto P
	}
	aV = aU
	cg = ag
	ch = cf
	goto O
N:
	if O < 3 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ev = m.G1
	ew = m.G9
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, ev+124482, b)
	a = m.M
	y = g
	z = c
	A = d
	B = 461
	goto c
a1:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ca == 2 {
		goto bc
	}
	O = ca
	goto N
be:
	cb = 461
	if O < 0 {
		y = g
		z = c
		A = d
		B = cb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	cc = m.G1
	if O == 1 {
		goto bf
	}
	cd = 27538
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc + cd
	ez = m.G9
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, cc+52812, b+16)
	a = m.M
	y = g
	z = c
	A = d
	B = cb
	goto c
bf:
	cd = 124857
	goto bg
bb:
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ck {
		goto Y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cl
	if cl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	eC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(eC)+112))
	u = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if u == 0 {
		cR = 0
		goto W
	}
	R = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if R == 0 {
		cR = 1
		goto W
	}
	cm = 0
	eD = m.T0[aW].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	eE = Fn10720(m, eD, 2)
	a = m.M
	if !(cm <= eE) {
		ai = c
		aj = f
		ak = 461
		G = u
		al = R
		am = o
		an = cm
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(cn <= 1073741823) {
		e = R
		p = u
		goto h
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		e = R
		p = u
		goto h
	}
	cp = o
	cq = R
	cr = u
	goto Q
a4:
	cu = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cu {
		cv = cu
		goto a5
	}
	i = c
	j = d
	k = e
	l = p
	n = 462
	goto a
a6:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[393])))
	t = Fn10555(m, eK)
	a = m.M
	if t == 0 {
		i = c
		j = d
		k = e
		l = p
		n = 463
		goto a
	}
	x = m.Env.PyList_New(m, int32(1))
	a = m.M
	if x != 0 {
		goto bh
	}
	cz = 0
bi:
	ai = c
	aj = p
	ak = 463
	G = t
	al = 0
	am = cz
	an = e
	goto s
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eR = m.G12
	if eQ == eR {
		goto bk
	}
	cE = b + 132
	aZ = 0
	cF = -2147483646
	S = t
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	T = Fn10563(m, S, cE, cF, 0)
	a = m.M
	Fn10537(m, aZ)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	cK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	cM = 463
	if T == 0 {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cN = 0
	Fn10603(m, T, cN, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cO {
		i = c
		j = d
		k = e
		l = p
		n = cM
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cP
	cQ = 463
	if cP == 0 {
		a6 = T
		a7 = c
		a8 = d
		a9 = e
		ba = p
		bb = cQ
		goto q
	}
	i = c
	j = d
	k = e
	l = p
	n = cQ
	goto a
bh:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
bm:
	eL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(eL))) = e
	eM = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[390])))
	eN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if cy == 0 {
		goto bn
	}
	eO = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, h, cx)
	a = m.M
	F = eO
bo:
	if F != 0 {
		goto bj
	}
	cz = x
	goto bi
bn:
	eP = m.Env.PyObject_GetAttr(m, h, cx)
	a = m.M
	F = eP
	goto bo
bk:
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cA {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA + 1
bp:
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cB + 1
bq:
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ac:
	cE = b + 128
	aZ = aY
	cF = 3
	S = aX
	goto bl
a9:
	cV = 124857
	goto ba
aA:
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		i = ap
		j = d
		k = aq
		l = ar
		n = as
		goto a
	}
	a6 = ao
	a7 = ap
	a8 = d
	a9 = aq
	ba = ar
	bb = as
	goto q
az:
	de = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ad:
	dg = m.G5
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if !(dh <= 1073741823) {
		J = V
		K = W
		L = X
		Y = H
		N = dg
		goto y
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = dh + 1
	J = V
	K = W
	L = X
	Y = H
	N = di
	goto y
}
