//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p54"
	"unsafe"
)

func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, dL, b, a4, ac, a5, aw, a6, ax, a7, ay, a8, dM, dN, az, a9 int32
	var aA, ba, aB, bb, ad, dO, dP, dQ, dR, dS, bc, bd, aC, aD, dT, aE int32
	var aF, A, B, dU, dV, dW, dX, be, bf, H, t, c, dY, aG, dZ, I int32
	var bg, bh, d0, d1, d2, bi, k, d3, d4, aH, aI, bj, bk, bl, bm, bn int32
	var J, C, bo, h, bp, bq, br, bs, d5, d6, d7, d8, bt, bu, bv, bw int32
	var bx, by, d9, aJ, ea, K, bz, bA, eb, ec, ed, bB, bC, bD, u, bE int32
	var ee, aK, ef, L, bF, bG, eg, eh, ei, bH, v, bI, bJ, bK, bL, bM int32
	var bN, bO, ej, aL, ek, N, bP, bQ, el, em, en, bR, eo, bS, ep, bT int32
	var eq, er, w, bU, bV, bW, bX, es, aM, et, O, bY, bZ, eu, ev, ew int32
	var b0, P, b1, b2, i, ex, ey, b3, ez, b4, eA, eB, g, aN, b5, aO int32
	var eC, eD, f, b6, aP, b7, b8, b9, eE, eF, eG, ca, cb, cc, eH, ae int32
	var aQ, cd, s, Q, ce, cf, cg, ch, ci, eI, aR, eJ, R, cj, ck, eK int32
	var eL, eM, cl, l, eN, eO, aS, aT, cm, cn, co, cp, S, cq, D, cr int32
	var cs, ct, cu, cv, cw, cx, af, cy, cz, n, eP, cA, eQ, cB, eR, eS int32
	var o, cC, cD, eT, eU, aU, aV, cE, cF, cG, cH, E, T, cI, cJ, eV int32
	var eW, ag, cK, cL, cM, cN, cO, cP, cQ, p, eX, cR, eY, cS, eZ, e0 int32
	var q, cT, cU, e1, e2, aW, aX, cV, cW, cX, cY, U, F, cZ, c0, e3 int32
	var e4, ah, c1, c2, c3, c4, c5, c6, c7, ai, aj, ak, al, aY, aZ, a0 int32
	var c8, c9, x, y, z, da, db, V, W, X, Y, dc, dd, am, de, j int32
	var e5, df, e6, dg, e7, e8, r, an, dh, e9, fa, a1, a2, di, dj, dk int32
	var dl, G, Z, dm, dn, fb, fc, ao, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, d, dx, e, ap, dy, dz, aq, dA, dB, ar, dC, dD, aa, as, fd int32
	var fe, ff, at, dE, dF, au, dG, dH, av, dI, dJ, dK, ab int32
	var fg, fh int64
	_, _ = dQ, ff
	a3 = 0
	dL = m.G0
	b = dL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = m.G1
	fg = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fh
	if l3 == a3 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto e
	}
	if ac == 0 {
		goto y
	}
	a5 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aq
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 27635
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, ad+124861, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == 0 {
		goto l
	}
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dH
	if dH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto m
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto m
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
m:
	dK = m.G1
	Fn2451(m, dK+72407, 284, dK+3214)
	a = m.M
	ab = 0
g:
	m.G0 = b + 96
	return ab
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if at == 0 {
		goto f
	}
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as + 27635
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, as+124861, b+32)
	a = m.M
	goto e
at:
	aa = B + 2
	goto c
au:
	aa = B + 3
	goto c
av:
	aa = l2 + aD
	goto c
h:
	bf = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	aG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[3])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aG, dZ)
	a = m.M
	if I == 0 {
		goto aw
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		k = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	k = I
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d4 = m.G12
	if d3 == d4 {
		goto ax
	}
	bn = b + 84
	J = k
	C = 0
	bo = -2147483646
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	h = Fn2440(m, J, bn, bo)
	a = m.M
	if C == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto C
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	if h == 0 {
		goto o
	}
	d5 = m.G18
	if h == d5 {
		goto D
	}
	d6 = m.G17
	if h == d6 {
		goto D
	}
	d7 = m.G5
	if h != d7 {
		goto az
	}
D:
	d8 = m.G18
	bv = base.B2i32(h == d8)
aA:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if bv != 0 {
		goto aB
	}
	by = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[4])))
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, d9, aJ, ea)
	a = m.M
	if K == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		j = K
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bz + 1
	j = K
F:
	e5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[5])))
	e6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if dg == 0 {
		goto aD
	}
	e7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, j, df)
	a = m.M
	r = e7
aE:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		goto aF
	}
	if 1073741823 < an {
		goto G
	}
	dh = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G12
	if e9 == fa {
		goto aG
	}
	G = 0
	Z = r
	dm = b + 80 | 4
	dn = -2147483645
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	fb = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc
	ao = Fn2440(m, Z, dm, dn)
	a = m.M
	if G == 0 {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	dq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dq {
		goto H
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dr
	if dr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	if ao != 0 {
		goto aI
	}
	d = 300
a:
	dx = m.G1
	Fn2451(m, dx+72407, d, dx+3214)
	a = m.M
I:
	e = 0
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto q
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dz
	if dz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto r
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
r:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar == 0 {
		ab = e
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		ab = e
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		ab = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	ab = e
	goto g
J:
	bc = 3
	bd = l2 & bc
	if bd == bc {
		aF = l2
		goto aJ
	}
	aC = b + 64 + l2<<2
	aD = 0
aK:
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT == 0 {
		goto av
	}
	aE = aD + 1
	if bd^aE != 3 {
		aC = aC + 4
		aD = aE
		goto aK
	}
	aF = l2 + aE
aJ:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 64 + aF<<2
	B = aF
aL:
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU == 0 {
		aa = B
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dV != 0 {
		goto aM
	}
	aa = B + 1
	goto c
aq:
	dR = m.G1
	dS = Fn2537(m, l3, a5, b+80, b+64, l2, ac, dR+72443)
	a = m.M
	if dS < 0 {
		goto e
	}
	goto J
y:
	if l2 != 3 {
		goto as
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	goto h
z:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a8 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a8 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dM = m.G1
	dN = Fn2537(m, l3, a5, b+80, b+64, l2, ac, dM+72443)
	a = m.M
	if dN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
A:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a7 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a7 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	goto z
ar:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a6 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a6 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	goto A
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dW == 0 {
		goto at
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if dX == 0 {
		goto au
	}
	be = B + 4
	if be != 3 {
		A = A + 16
		B = be
		goto aL
	}
	goto h
o:
	d = 299
	goto a
aw:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aT
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, bh, d1)
	a = m.M
	if d2 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bi = Fn2454(m, aG)
	a = m.M
	if bi == 0 {
		goto o
	}
	k = bi
	goto B
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bj + 1
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bk {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bk + 1
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bn = b + 80
	J = aH
	C = aI
	bo = 3
	goto ay
i:
	de = m.G1
	Fn2451(m, de+72407, am, de+3214)
	a = m.M
	goto I
s:
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		am = Y
		goto i
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dd
	if dd != 0 {
		am = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	am = Y
	goto i
j:
	if V == 0 {
		am = W
		goto i
	}
	X = V
	Y = W
	goto s
d:
	da = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < da {
		V = x
		W = z
		goto j
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = db
	if db != 0 {
		V = x
		W = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	V = x
	W = z
	goto j
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto M
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	if aZ == 0 {
		V = aY
		W = a0
		goto j
	}
	x = aY
	y = aZ
	z = a0
	goto d
k:
	al = ai
	aY = 0
	aZ = aj
	a0 = ak
	goto L
az:
	bt = 0
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bt <= bu {
		bv = bu
		goto aA
	}
	ai = h
	aj = bt
	ak = 299
	goto k
aB:
	bC = 303
	bD = m.Env.PyObject_Size(m, c)
	a = m.M
	if bD == -1 {
		d = bC
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	if u == 0 {
		d = bC
		goto a
	}
	bE = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	aK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	ef = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aK, ef)
	a = m.M
	if L == 0 {
		goto aW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		v = L
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bF + 1
	v = L
N:
	bI = 0
	bJ = Fn2577(m, u, v)
	a = m.M
	if bI <= bJ {
		goto aX
	}
	al = u
	aY = v
	aZ = bI
	a0 = 303
	goto L
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto O
	}
	eb = m.G22
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_GivenExceptionMatches(m, bA, ec)
	a = m.M
	if ed != 0 {
		goto aY
	}
	d = 300
	goto a
O:
	bB = Fn2454(m, aJ)
	a = m.M
	if bB != 0 {
		j = bB
		goto F
	}
	d = 300
	goto a
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
P:
	ai = u
	aj = 0
	ak = 303
	goto k
aW:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto aZ
	}
	eg = m.G22
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bG, eh)
	a = m.M
	if ei == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bH = Fn2454(m, aK)
	a = m.M
	if bH == 0 {
		goto P
	}
	v = bH
	goto N
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bK {
		goto Q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bL
	if bL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if bJ == 0 {
		goto a0
	}
	bO = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[2])))
	aL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[4])))
	ek = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aL, ek)
	a = m.M
	if N == 0 {
		goto a1
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bP {
		p = N
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bP + 1
	p = N
S:
	eX = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[5])))
	eY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(eY)+72))
	if cS == 0 {
		goto a2
	}
	eZ = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, p, cR)
	a = m.M
	q = eZ
a3:
	if q != 0 {
		goto a4
	}
	x = 0
	y = p
	z = 304
	goto d
a0:
	eo = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[8])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bT == 0 {
		goto a5
	}
	eq = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	w = eq
a6:
	if w != 0 {
		goto a7
	}
	d = 307
	goto a
a1:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto T
	}
	el = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bQ, em)
	a = m.M
	if en != 0 {
		goto a8
	}
	d = 304
	goto a
T:
	bR = Fn2454(m, aL)
	a = m.M
	if bR != 0 {
		p = bR
		goto S
	}
	d = 304
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
a5:
	er = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	w = er
	goto a6
a7:
	bU = m.Env.PySequence_Contains(m, w, t)
	a = m.M
	if !(0 <= bU) {
		X = w
		Y = 307
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if bU != 1 {
		goto a9
	}
	bX = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[2])))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	et = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, es, aM, et)
	a = m.M
	if O == 0 {
		goto ba
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	n = O
V:
	eP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[5])))
	eQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if cB == 0 {
		goto bb
	}
	eR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, n, cA)
	a = m.M
	o = eR
bc:
	if o != 0 {
		goto bd
	}
	ai = n
	aj = 0
	ak = 308
	goto k
a9:
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto be
	}
	d = 310
	goto a
ba:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto W
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bZ, ev)
	a = m.M
	if ew != 0 {
		goto bf
	}
	d = 308
	goto a
W:
	b0 = Fn2454(m, aM)
	a = m.M
	if b0 != 0 {
		n = b0
		goto V
	}
	d = 308
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b1 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = t
	b2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b2 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = H
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		X = P
		Y = 310
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ex))) = P
	ey = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[8])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if b4 == 0 {
		goto bi
	}
	eA = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, c, b3)
	a = m.M
	g = eA
bj:
	aN = 310
	if g != 0 {
		goto bk
	}
	x = 0
	y = i
	z = aN
	goto d
bi:
	eB = m.Env.PyObject_GetAttr(m, c, b3)
	a = m.M
	g = eB
	goto bj
bk:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b5 + 1
bl:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	f = m.Env.PyObject_VectorcallMethod(m, eD, b+80, int32(-2147483647), aO)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto t
	}
	aP = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		b8 = aP
		goto bm
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto t
	}
	b8 = b7
bm:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	if b9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		x = aO
		y = i
		z = aN
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eF = m.G14
	if eE != eF {
		goto X
	}
	eG = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if eG == 0 {
		goto X
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)))
	if ca <= 1073741823 {
		goto bn
	}
	s = f
u:
	Q = m.Env.PyNumber_Add(m, i, s)
	a = m.M
	if Q != 0 {
		goto bo
	}
	ai = s
	aj = i
	ak = 310
	goto k
Y:
	if 1073741823 < aQ {
		s = ae
		goto u
	}
	cd = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		s = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = ae
	goto u
X:
	cc = m.Env.PySequence_List(m, f)
	a = m.M
	if cc != 0 {
		goto bp
	}
	x = f
	y = i
	z = aN
	goto d
bn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	ae = f
	aQ = cb
	goto Y
bp:
	eH = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = cc
	aQ = eH
	goto Y
bo:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto aa
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ci = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[10])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eI, aR, eJ)
	a = m.M
	if R == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		l = R
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	l = R
ab:
	eN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eO = m.G12
	if eN == eO {
		goto br
	}
	S = l
	cq = b + 84
	D = 0
	cr = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	cs = Fn2440(m, S, cq, cr)
	a = m.M
	if D == 0 {
		goto v
	}
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto v
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	if cs != 0 {
		af = cs
		goto bt
	}
ad:
	cx = m.G1
	Fn2451(m, cx+72407, 311, cx+3214)
	a = m.M
	af = 0
bt:
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cy {
		e = af
		goto b
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cz
	if cz != 0 {
		e = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = af
	goto b
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bu
	}
	eK = m.G22
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = m.Env.PyErr_GivenExceptionMatches(m, ck, eL)
	a = m.M
	if eM == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	cl = Fn2454(m, aR)
	a = m.M
	if cl == 0 {
		goto ad
	}
	l = cl
	goto ab
br:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cm {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cm + 1
bv:
	cn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cn + 1
bw:
	co = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < co {
		goto ae
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cp
	if cp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	S = aS
	cq = b + 80
	D = aT
	cr = 2
	goto bs
bb:
	eS = m.Env.PyObject_GetAttr(m, n, cA)
	a = m.M
	o = eS
	goto bc
bd:
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eU = m.G12
	if eT == eU {
		goto bx
	}
	E = 0
	T = o
	cI = b + 84
	cJ = -2147483646
by:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	ag = Fn2440(m, T, cI, cJ)
	a = m.M
	if E == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto w
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cM {
		goto ag
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cN
	if cN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	if ag != 0 {
		goto bz
	}
	d = 308
	goto a
bx:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cE {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cE + 1
bA:
	cF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cF + 1
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	E = aV
	T = aU
	cI = b + 80
	cJ = 3
	goto by
bz:
	cO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ + 1
	e = c
	goto b
a2:
	e0 = m.Env.PyObject_GetAttr(m, p, cR)
	a = m.M
	q = e0
	goto a3
a4:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e2 = m.G12
	if e1 == e2 {
		goto bC
	}
	U = q
	F = 0
	cZ = b + 84
	c0 = -2147483647
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e4
	ah = Fn2440(m, U, cZ, c0)
	a = m.M
	if F == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c4
	if c4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	if ah != 0 {
		goto bE
	}
	d = 304
	goto a
bC:
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cV {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cV + 1
bF:
	cW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cW {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cW + 1
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto al
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	U = aW
	F = aX
	cZ = b + 80
	c0 = 2
	goto bD
bE:
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c7 + 1
	e = c
	goto b
aD:
	e8 = m.Env.PyObject_GetAttr(m, j, df)
	a = m.M
	r = e8
	goto aE
aF:
	if 1073741823 < an {
		goto an
	}
	dv = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	dw = m.G1
	Fn2451(m, dw+72407, 300, dw+3214)
	a = m.M
	goto I
aG:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	di = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < di {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = di + 1
bH:
	dj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dj {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dj + 1
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	G = a2
	Z = a1
	dm = b + 80
	dn = 4
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ds {
		goto ap
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dt
	if dt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ap:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	e = c
	goto b
}
func Fn4304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h2, b, cy, h3, bq, cz, bI, cA, bJ, cB, h4, h5, bK, cC, bL, cD int32
	var br, h6, h7, h8, h9, ia, cE, bM, bN, cF, ib, cG, cH, bO, V, W int32
	var ic, id, ie, ig, cI, ih, cJ, h, c, ii, cK, ij, ik, o, cL, il int32
	var im, in, io, J, cM, cN, cO, cP, bs, ip, iq, cQ, bt, ir, is, cR int32
	var cS, cT, it, bP, iu, aq, cU, cV, iv, iw, ix, cW, K, cX, iy, bQ int32
	var iz, ar, cY, cZ, iA, iB, iC, c0, z, iD, iE, bR, bS, c1, c2, c3 int32
	var c4, X, c5, as, c6, iF, iG, Y, c7, c8, c9, da, bT, db, at, dc int32
	var dd, de, df, iH, iI, au, dg, dh, di, dj, dk, dl, dm, dn, do, bu int32
	var iJ, iK, dp, dq, dr, iL, bU, iM, av, ds, dt, iN, iO, iP, du, L int32
	var dv, iQ, bV, iR, aw, dw, dx, iS, iT, iU, dy, A, iV, iW, bW, bX int32
	var dz, dA, dB, dC, Z, dD, ax, dE, iX, iY, aa, dF, dG, dH, dI, bY int32
	var bZ, ay, dJ, dK, dL, dM, iZ, i0, az, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, i1, i2, dY, b0, b1, dZ, bv, i3, i4, d0, d1, d2 int32
	var d3, i5, b2, i6, aA, d4, d5, i7, i8, i9, d6, B, d7, ja, b3, jb int32
	var aB, d8, d9, jc, jd, je, ea, C, jf, jg, b4, b5, eb, ec, ed, ee int32
	var ef, aC, ab, eg, jh, ji, ac, eh, ei, ej, ek, b6, el, aD, em, en int32
	var eo, ep, jj, jk, aE, eq, er, es, et, eu, ev, ew, ex, ey, jl, ez int32
	var jm, eA, jn, jo, P, eB, N, jp, jq, eC, eD, eE, aF, eF, jr, b7 int32
	var js, aG, eG, eH, jt, ju, jv, eI, D, jw, jx, b8, b9, eJ, eK, eL int32
	var eM, ad, eN, aH, eO, jy, eP, eQ, eR, eS, f, ca, eT, bw, jz, jA int32
	var eU, jB, jC, d, eV, jD, jE, ae, jF, aI, cb, eW, cc, eX, eY, eZ int32
	var e0, aJ, e1, cd, ce, cf, jG, jH, cg, e2, e3, jI, e4, e5, jJ, jK int32
	var e6, e7, bx, jL, jM, e8, e9, fa, jN, ch, jO, aK, fb, fc, jP, jQ int32
	var jR, fd, w, Q, jS, by, af, fe, ff, ag, fg, fh, fi, fj, jT, jU int32
	var aL, fk, fl, jV, jW, aM, fm, fn, fo, fp, fq, fr, fs, ft, jX, ci int32
	var jY, aN, fu, fv, jZ, j0, j1, fw, E, R, fx, j2, cj, ah, fy, fz int32
	var ai, fA, fB, fC, fD, j3, j4, aO, fE, fF, j5, j6, aP, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, j7, j8, fQ, fR, fS, fT, fU, fV, fW int32
	var j9, ka, kb, kc, fX, fY, fZ, f0, f1, f2, f3, aQ, f4, bz, f5, f6 int32
	var f7, kd, ck, ke, aR, f8, f9, kf, kg, kh, ga, O, gb, ki, cl, kj int32
	var aS, gc, gd, kk, kl, km, ge, F, kn, ko, cm, cn, gf, gg, gh, gi int32
	var aj, gj, aT, gk, kp, kq, ak, gl, gm, gn, gp, bA, co, al, gq, gr int32
	var gs, gt, gu, aU, gv, gw, gx, kr, ks, aV, gy, gz, gA, gB, gC, gD int32
	var gE, gF, kt, cp, ku, aW, gG, gH, kv, kw, kx, gI, G, gJ, ky, cq int32
	var kz, aX, gK, gL, kA, kB, kC, gM, H, kD, kE, cr, cs, gN, gO, gP int32
	var gQ, am, gR, aY, gS, kF, kG, an, gT, gU, gV, gW, bB, gX, ao, gY int32
	var gZ, g0, g1, g2, aZ, g3, g4, kH, kI, a0, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, a1, a2 int32
	var a3, a4, a5, a6, a7, hp, ct, a8, hq, hr, cu, cv, cw, hs, ht, hu int32
	var hv, hw, hx, hy, a9, ba, bb, bc, ap, bd, be, hz, bf, bg, bh, bi int32
	var hA, p, q, r, s, t, u, hB, i, j, v, k, l, n, I, x int32
	var y, bC, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, cx int32
	var bj, bk, bl, bm, hP, hQ, S, T, U, hR, hS, g, e, bD, hT, hU int32
	var bE, hV, hW, bn, bF, kJ, kK, kL, bG, hX, hY, bH, hZ, h0, h1, bo int32
	var bp int32
	var kM int64
	_, _, _ = h8, kb, kL
	h2 = m.G0
	b = h2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cy = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h3
	kM = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kM
	if l3 == 0 {
		goto K
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto j
	}
	if bq == 0 {
		goto K
	}
	cz = l1 + l2<<2
	switch l2 {
	case 0:
		goto bv
	case 1:
		goto L
	case 2:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br + 54824
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br + 27635
	h6 = m.G15
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, br+124861, b+16)
	a = m.M
k:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bH == 0 {
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hZ {
		goto q
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = h0
	if h0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
q:
	h1 = m.G1
	Fn4121(m, h1+54808, 822, h1+3506)
	a = m.M
	bo = 0
	bp = b
l:
	m.G0 = bp + 96
	return bo
j:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bG == 0 {
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hX {
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hY
	if hY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF + 54824
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF + 27635
	kJ = m.G15
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, bF+124861, b+48)
	a = m.M
	goto j
by:
	bn = V + 2
	goto e
bz:
	bn = V + 3
	goto e
m:
	ih = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[15])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if cK == 0 {
		goto bA
	}
	ij = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	o = ij
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	cL = 823
	if o == 0 {
		ap = cL
		goto d
	}
	il = m.G18
	if o == il {
		goto M
	}
	im = m.G17
	if o == im {
		goto M
	}
	in = m.G5
	if o != in {
		goto bC
	}
M:
	io = m.G18
	cN = base.B2i32(o == io)
bD:
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto N
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	if cN == bs {
		goto r
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[16])))
	cQ = Fn4293(m, h, iq)
	a = m.M
	if 0 <= cQ {
		goto bE
	}
	bd = bs
	be = 828
n:
	hz = 0
	bf = bd
	bg = hz
	bh = hz
	bi = be
o:
	hA = 0
	p = bf
	q = bg
	r = bh
	s = hA
	t = hA
	u = bi
b:
	hB = 0
	i = p
	j = q
	v = b
	k = r
	l = s
	n = t
	I = u
	x = hB
	y = hB
c:
	bC = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if bC == 0 {
		goto s
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hC {
		goto s
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hD
	if hD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hE {
		goto t
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hF
	if hF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if l == 0 {
		goto u
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hG {
		goto u
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hH
	if hH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto v
	}
	hI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hI {
		goto v
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hJ
	if hJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if k == 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hK {
		goto w
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hL
	if hL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if i == 0 {
		goto x
	}
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hM {
		goto x
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if hN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	hO = m.G1
	Fn4121(m, hO+54808, I, hO+3506)
	a = m.M
	cx = 0
	if y == cx {
		S = cx
		T = v
		U = x
		goto y
	}
	bj = cx
	bk = v
	bl = x
	bm = y
O:
	hP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hP {
		S = bj
		T = bk
		U = bl
		goto y
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hQ
	if hQ != 0 {
		S = bj
		T = bk
		U = bl
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	S = bj
	T = bk
	U = bl
y:
	if U == 0 {
		g = S
		e = T
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hR {
		g = S
		e = T
		goto a
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hS
	if hS != 0 {
		g = S
		e = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	g = S
	e = T
a:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if bD == 0 {
		goto z
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hT {
		goto z
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hU
	if hU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+76))
	if bE == 0 {
		bo = g
		bp = e
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hV {
		bo = g
		bp = e
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hW
	if hW != 0 {
		bo = g
		bp = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bo = g
	bp = e
	goto l
P:
	cE = (2 - l2) & 3
	if cE == 0 {
		bO = l2
		goto bF
	}
	bM = l2
	bN = b + 72 + l2<<2
	cF = cE
bG:
	ib = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ib == 0 {
		bn = bM
		goto e
	}
	cG = bM + 1
	cH = cF + -1
	if cH != 0 {
		bM = cG
		bN = bN + 4
		cF = cH
		goto bG
	}
	bO = cG
bF:
	if uint32(l2+1) < 3 {
		goto m
	}
	V = bO
	W = b + 72 + bO<<2
bH:
	ic = *(*int32)(unsafe.Add(a, uint32(W)))
	if ic == 0 {
		bn = V
		goto e
	}
	id = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if id != 0 {
		goto bI
	}
	bn = V + 1
	goto e
bv:
	h9 = m.G1
	ia = Fn4214(m, l3, cz, b+80, b+72, l2, bq, h9+54824)
	a = m.M
	if ia < 0 {
		goto j
	}
	goto P
K:
	if l2 != 2 {
		goto bx
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cC + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cD + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	goto m
L:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cB + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	h4 = m.G1
	h5 = Fn4214(m, l3, cz, b+80, b+72, l2, bq, h4+54824)
	a = m.M
	if h5 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto P
bw:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cA {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cA + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	goto L
bI:
	ie = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if ie == 0 {
		goto by
	}
	ig = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if ig == 0 {
		goto bz
	}
	cI = V + 4
	if cI != 2 {
		V = cI
		W = W + 16
		goto bH
	}
	goto m
bA:
	ik = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	o = ik
	goto bB
d:
	bd = 0
	be = ap
	goto n
bC:
	J = 0
	cM = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cM < J {
		i = J
		j = J
		v = b
		k = J
		l = J
		n = J
		I = cL
		x = J
		y = J
		goto c
	}
	cN = cM
	goto bD
f:
	p = a9
	q = ba
	r = bb
	s = 0
	t = c
	u = bc
	goto b
Q:
	hy = 0
	a9 = hy
	ba = hy
	bb = bt
	bc = 830
	goto f
R:
	p = hv
	q = 0
	r = hw
	s = K
	t = c
	u = hx
	goto b
S:
	hv = 0
	hw = bt
	hx = 830
	goto R
T:
	bf = c
	bg = 0
	bh = bu
	bi = 833
	goto o
U:
	hu = 0
	p = c
	q = hu
	r = hs
	s = hu
	t = L
	u = ht
	goto b
V:
	hs = bu
	ht = 833
	goto U
A:
	bf = cu
	bg = cv
	bh = c
	bi = cw
	goto o
W:
	cu = 0
	cv = bv
	cw = 837
	goto A
X:
	cu = B
	cv = bv
	cw = 837
	goto A
Y:
	cu = hq
	cv = 0
	cw = hr
	goto A
r:
	jl = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[17])))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if eA == 0 {
		goto bN
	}
	jn = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, c, ez)
	a = m.M
	P = jn
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	eB = 839
	if P == 0 {
		bd = bs
		be = eB
		goto n
	}
	N = 0
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[18])))
	eC = Fn4293(m, P, jq)
	a = m.M
	if eC < N {
		i = N
		j = N
		v = b
		k = N
		l = N
		n = N
		I = eB
		x = N
		y = N
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	if eC == aF {
		goto bP
	}
	eF = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[19])))
	b7 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[20])))
	js = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, jr, b7, js)
	a = m.M
	if aG == 0 {
		goto bQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eG {
		D = aG
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eG + 1
	D = aG
aa:
	jw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	jx = m.G12
	if jw == jx {
		goto bR
	}
	ad = 0
	eN = b + 84
	aH = D
	eO = -2147483647
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	jy = Fn4130(m, aH, eN, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jy
	if ad == 0 {
		goto B
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eP {
		goto B
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eQ
	if eQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	eR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eR {
		goto ab
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eS
	if eS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ab:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f == 0 {
		goto C
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	eT = m.Env.PyObject_Size(m, f)
	a = m.M
	if eT == -1 {
		ct = ca
		goto D
	}
	bw = m.Env.PyLong_FromSsize_t(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	if bw == 0 {
		ct = ca
		goto D
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	jA = m.G26
	if jz == jA {
		d = bw
		goto bT
	}
	eU = 0
	jB = Fn4306(m, b+92)
	a = m.M
	if jB < eU {
		ct = eU
		goto D
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = jC
bT:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	jD = m.G5
	jE = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[21])))
	if d == jD {
		goto ac
	}
	jF = m.G5
	if ae == jF {
		goto ac
	}
	if d == ae {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aI != cb {
		goto bU
	}
	aJ = int32(uint32(aI) >> 3)
bV:
	if aJ == 0 {
		goto p
	}
	if aJ == 1 {
		goto bW
	}
	e1 = aJ<<2 + 8
	cd = d + e1
	ce = ae + e1
	cf = aJ
bX:
	jG = *(*int32)(unsafe.Add(a, uint32(cd)))
	jH = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = jG - jH
	if uint32(cf) < 2 {
		aQ = cg
		goto ad
	}
	e2 = -4
	if cg == 0 {
		cd = cd + e2
		ce = ce + e2
		cf = cf + -1
		goto bX
	}
	aQ = cg
ad:
	if aQ == 0 {
		goto p
	}
	if aI&2 != 0 {
		goto bY
	}
	f4 = aQ
bZ:
	bz = f4
E:
	f5 = int32(uint32(bz) >> 31)
b0:
	if f5 == 0 {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
b1:
	f7 = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[19])))
	ck = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[22])))
	ke = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kd, ck, ke)
	a = m.M
	if aR == 0 {
		goto b2
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f8 {
		O = aR
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f8 + 1
	O = aR
ae:
	gb = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[19])))
	cl = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[23])))
	kj = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cl, kj)
	a = m.M
	if aS == 0 {
		goto b3
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gc {
		F = aS
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gc + 1
	F = aS
af:
	kn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ko = m.G12
	if kn == ko {
		goto b4
	}
	aj = 0
	gj = b + 84
	aT = F
	gk = -2147483646
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kq
	ak = Fn4130(m, aT, gj, gk)
	a = m.M
	if aj == 0 {
		goto F
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gl {
		goto F
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gm
	if gm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	gn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gn {
		goto ag
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gp
	if gp != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	bA = 843
	co = 0
	if ak == co {
		hh = co
		hi = bA
		goto ah
	}
	al = Fn4233(m, O, ak, 0)
	a = m.M
	if al != 0 {
		goto b6
	}
	i = co
	j = ak
	v = b
	k = c
	l = O
	n = 0
	I = bA
	x = d
	y = f
	goto c
bE:
	if cQ == 0 {
		goto ai
	}
	bt = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[25])))
	cR = Fn4305(m, h, is)
	a = m.M
	if bt <= cR {
		goto b7
	}
	b0 = bt
	b1 = 829
aj:
	dZ = 0
	bf = dZ
	bg = dZ
	bh = b0
	bi = b1
	goto o
b8:
	if dY == 0 {
		goto r
	}
	bv = 0
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[26])))
	d0 = Fn4305(m, h, i4)
	a = m.M
	if bv <= d0 {
		goto b9
	}
	d1 = 0
	bf = d1
	bg = bv
	bh = d1
	bi = dX
	goto o
ai:
	dW = 0
	dX = 836
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[27])))
	dY = Fn4281(m, i2, h)
	a = m.M
	if dW <= dY {
		goto b8
	}
	b0 = dW
	b1 = dX
	goto aj
b7:
	if cR == 0 {
		goto ca
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cS + 1
cb:
	cT = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[19])))
	bP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[28])))
	iu = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, it, bP, iu)
	a = m.M
	if aq == 0 {
		goto cc
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		K = aq
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
	K = aq
ak:
	cX = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	iz = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iy, bQ, iz)
	a = m.M
	if ar == 0 {
		goto cd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		z = ar
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
	z = ar
al:
	iD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iE = m.G12
	if iD == iE {
		goto ce
	}
	X = 0
	c5 = b + 84
	as = z
	c6 = -2147483646
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	Y = Fn4130(m, as, c5, c6)
	a = m.M
	if X == 0 {
		goto G
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
am:
	bT = 830
	db = 0
	if Y != 0 {
		goto cg
	}
	hv = db
	hw = 0
	hx = bT
	goto R
ca:
	bu = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[29])))
	dp = Fn4305(m, h, iK)
	a = m.M
	if bu <= dp {
		goto ch
	}
	b0 = bu
	b1 = 832
	goto aj
cc:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto ci
	}
	iv = m.G22
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, cV, iw)
	a = m.M
	if ix == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	cW = Fn4134(m, bP)
	a = m.M
	if cW == 0 {
		goto Q
	}
	K = cW
	goto ak
cd:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto cj
	}
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, cZ, iB)
	a = m.M
	if iC == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	c0 = Fn4134(m, bQ)
	a = m.M
	if c0 == 0 {
		goto S
	}
	z = c0
	goto al
ce:
	bR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c1 + 1
ck:
	c2 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < c2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = c2 + 1
cl:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c3 {
		goto an
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c4
	if c4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	X = bS
	c5 = b + 80
	as = bR
	c6 = 3
	goto cf
cg:
	at = Fn4233(m, K, Y, 0)
	a = m.M
	if at == 0 {
		p = db
		q = Y
		r = 0
		s = K
		t = c
		u = bT
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	au = m.Env.PyObject_VectorcallMethod(m, iI, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto aq
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	di = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < di {
		goto ar
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dj
	if dj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	if au == 0 {
		ap = bT
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dk {
		goto as
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dl
	if dl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		g = dm
		e = b
		goto a
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = dn + 1
	g = do
	e = b
	goto a
ch:
	if dp == 0 {
		goto ai
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
cm:
	dr = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[19])))
	bU = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[31])))
	iM = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iL, bU, iM)
	a = m.M
	if av == 0 {
		goto cn
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		L = av
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
	L = av
at:
	dv = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[19])))
	bV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[23])))
	iR = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, bV, iR)
	a = m.M
	if aw == 0 {
		goto co
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dw {
		A = aw
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw + 1
	A = aw
au:
	iV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iW = m.G12
	if iV == iW {
		goto cp
	}
	Z = 0
	dD = b + 84
	ax = A
	dE = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iY
	aa = Fn4130(m, ax, dD, dE)
	a = m.M
	if Z == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	dH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
av:
	bY = 833
	bZ = 0
	if aa == bZ {
		hs = bZ
		ht = bY
		goto U
	}
	ay = Fn4233(m, L, aa, 0)
	a = m.M
	if ay != 0 {
		goto cr
	}
	p = c
	q = aa
	r = bZ
	s = 0
	t = L
	u = bY
	goto b
cn:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto cs
	}
	iN = m.G22
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = m.Env.PyErr_GivenExceptionMatches(m, dt, iO)
	a = m.M
	if iP == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	du = Fn4134(m, bU)
	a = m.M
	if du == 0 {
		goto T
	}
	L = du
	goto at
co:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ct
	}
	iS = m.G22
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, dx, iT)
	a = m.M
	if iU == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	dy = Fn4134(m, bV)
	a = m.M
	if dy == 0 {
		goto V
	}
	A = dy
	goto au
cp:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dz + 1
cu:
	dA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dA + 1
cv:
	dB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dB {
		goto aw
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dC
	if dC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	Z = bX
	dD = b + 80
	ax = bW
	dE = 3
	goto cq
cr:
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto ax
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	dL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dL {
		goto ay
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dM
	if dM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	az = m.Env.PyObject_VectorcallMethod(m, i0, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aA:
	if az == 0 {
		ap = bY
		goto d
	}
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dR {
		goto aB
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dS
	if dS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		g = dT
		e = b
		goto a
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU + 1
	g = dV
	e = b
	goto a
b9:
	if d0 == 0 {
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
cw:
	d3 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[19])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[33])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i5, b2, i6)
	a = m.M
	if aA == 0 {
		goto cx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		B = aA
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	B = aA
aC:
	d7 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[19])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[23])))
	jb = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ja, b3, jb)
	a = m.M
	if aB == 0 {
		goto cy
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d8 {
		C = aB
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8 + 1
	C = aB
aD:
	jf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jg = m.G12
	if jf == jg {
		goto cz
	}
	ef = b + 84
	aC = C
	ab = 0
	eg = -2147483646
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ji
	ac = Fn4130(m, aC, ef, eg)
	a = m.M
	if ab == 0 {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto I
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto aE
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	b6 = 837
	if ac == 0 {
		hq = B
		hr = b6
		goto Y
	}
	el = 0
	aD = Fn4233(m, B, ac, el)
	a = m.M
	if aD != 0 {
		goto cB
	}
	p = B
	q = ac
	r = c
	s = el
	t = 0
	u = b6
	goto b
cx:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto cC
	}
	i7 = m.G22
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, d5, i8)
	a = m.M
	if i9 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	d6 = Fn4134(m, b2)
	a = m.M
	if d6 == 0 {
		goto W
	}
	B = d6
	goto aC
cy:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cD
	}
	jc = m.G22
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, d9, jd)
	a = m.M
	if je == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	ea = Fn4134(m, b3)
	a = m.M
	if ea == 0 {
		goto X
	}
	C = ea
	goto aD
cz:
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eb {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = eb + 1
cE:
	ec = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ec {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ec + 1
cF:
	ed = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ed {
		goto aF
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ee
	if ee != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aF:
	ef = b + 80
	aC = b4
	ab = b5
	eg = 3
	goto cA
cB:
	em = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eo {
		goto aH
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ep
	if ep != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aE = m.Env.PyObject_VectorcallMethod(m, jk, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eq {
		goto aI
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = er
	if er != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto aJ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if aE == 0 {
		ap = b6
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	ew = m.G5
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ex {
		g = ew
		e = b
		goto a
	}
	ey = m.G5
	*(*int32)(unsafe.Add(a, uint32(ey))) = ex + 1
	g = ey
	e = b
	goto a
bN:
	jo = m.Env.PyObject_GetAttr(m, c, ez)
	a = m.M
	P = jo
	goto bO
C:
	bd = 0
	be = 840
	goto n
D:
	a8 = 0
	i = ct
	j = a8
	v = b
	k = a8
	l = a8
	n = a8
	I = 841
	x = a8
	y = f
	goto c
g:
	hp = 0
	i = a1
	j = a2
	v = a3
	k = a4
	l = hp
	n = hp
	I = a5
	x = a6
	y = a7
	goto c
aL:
	a1 = hm
	a2 = 0
	a3 = b
	a4 = hn
	a5 = ho
	a6 = d
	a7 = f
	goto g
aM:
	hm = hk
	hn = 0
	ho = hl
	goto aL
aN:
	hm = 0
	hn = c
	ho = 843
	goto aL
ah:
	hj = 0
	i = hh
	j = hj
	v = b
	k = c
	l = O
	n = hj
	I = hi
	x = d
	y = f
	goto c
aO:
	hh = 0
	hi = 843
	goto ah
aP:
	hk = 0
	hl = hg
	goto aM
aQ:
	hf = 0
	a1 = hf
	a2 = c
	a3 = b
	a4 = hf
	a5 = 845
	a6 = d
	a7 = f
	goto g
aR:
	a1 = 0
	a2 = c
	a3 = b
	a4 = G
	a5 = 845
	a6 = d
	a7 = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hc = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		bj = hc
		bk = b
		bl = d
		bm = f
		goto O
	}
	he = m.G5
	*(*int32)(unsafe.Add(a, uint32(he))) = hd + 1
	bj = he
	bk = b
	bl = d
	bm = f
	goto O
aS:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	goto h
p:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gE + 1
cG:
	gF = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[19])))
	cp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[35])))
	ku = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kt, cp, ku)
	a = m.M
	if aW == 0 {
		goto cH
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gG {
		G = aW
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gG + 1
	G = aW
aT:
	gJ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[19])))
	cq = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[23])))
	kz = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, ky, cq, kz)
	a = m.M
	if aX == 0 {
		goto cI
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gK {
		H = aX
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = gK + 1
	H = aX
aU:
	kD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kE = m.G12
	if kD == kE {
		goto cJ
	}
	am = 0
	gR = b + 84
	aY = H
	gS = -2147483646
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kG
	an = Fn4130(m, aY, gR, gS)
	a = m.M
	if am == 0 {
		goto J
	}
	gT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gT {
		goto J
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gU
	if gU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gV {
		goto aV
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gW
	if gW != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	bB = 845
	gX = 0
	if an != 0 {
		goto cL
	}
	a1 = gX
	a2 = c
	a3 = b
	a4 = G
	a5 = bB
	a6 = d
	a7 = f
	goto g
aW:
	f3 = 0
	p = f0
	q = f3
	r = f1
	s = aF
	t = f3
	u = f2
	goto b
aX:
	fZ = 0
	a9 = fX
	ba = fZ
	bb = fZ
	bc = fY
	goto f
aY:
	fX = bx
	fY = 848
	goto aX
aZ:
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fW + 67157
	j9 = m.G4
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fW+125025, b)
	a = m.M
	kc = m.G5
	p = kc
	q = fS
	r = fT
	s = aF
	t = fU
	u = fV
	goto b
a0:
	f0 = 0
	f1 = c
	f2 = 850
	goto aW
a1:
	p = fQ
	q = fR
	r = c
	s = 0
	t = E
	u = cj
	goto b
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aQ = j7 - j8
	goto ad
bP:
	e5 = 847
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[27])))
	e6 = Fn4281(m, jK, h)
	a = m.M
	if 0 <= e6 {
		goto cM
	}
	e7 = 0
	f0 = e7
	f1 = e7
	f2 = e5
	goto aW
bQ:
	eH = m.Env.PyErr_Occurred(m)
	a = m.M
	if eH == 0 {
		goto cN
	}
	jt = m.G22
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = m.Env.PyErr_GivenExceptionMatches(m, eH, ju)
	a = m.M
	if jv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	eI = Fn4134(m, b7)
	a = m.M
	if eI == 0 {
		goto C
	}
	D = eI
	goto aa
bR:
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eJ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = eJ + 1
cO:
	eK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = eK + 1
cP:
	eL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eL {
		goto a2
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eM
	if eM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	ad = b9
	eN = b + 80
	aH = b8
	eO = 2
	goto bS
ac:
	e3 = 0
	jI = m.Env.PyObject_RichCompare(m, d, ae, e3)
	a = m.M
	e4 = Fn4224(m, jI)
	a = m.M
	if e3 <= e4 {
		f5 = e4
		goto b0
	}
	hk = eV
	hl = 842
	goto aM
bU:
	eW = 3
	cc = aI & eW
	eX = cb & eW
	if !(uint32(cc) <= uint32(eX)) {
		bz = -1
		goto E
	}
	if !(uint32(eX) <= uint32(cc)) {
		bz = 1
		goto E
	}
	eY = 3
	eZ = int32(uint32(aI) >> (uint(eY) % 32))
	e0 = (eZ - int32(uint32(cb)>>(uint(eY)%32))) * (1 - cc)
	if e0 != 0 {
		bz = e0
		goto E
	}
	aJ = eZ
	goto bV
cM:
	if e6 == 0 {
		goto a3
	}
	bx = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[26])))
	e8 = Fn4305(m, h, jM)
	a = m.M
	if e8 < bx {
		bd = bx
		be = e5
		goto n
	}
	if e8 == 0 {
		goto a3
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
cQ:
	fa = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[19])))
	ch = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[36])))
	jO = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jN, ch, jO)
	a = m.M
	if aK == 0 {
		goto cR
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fb {
		w = aK
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb + 1
	w = aK
a4:
	Q = m.Env.PyObject_Repr(m, h)
	a = m.M
	if Q != 0 {
		goto cS
	}
	a9 = bx
	ba = w
	bb = 0
	bc = 848
	goto f
i:
	fN = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		g = fN
		e = b
		goto a
	}
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(fP))) = fO + 1
	g = fP
	e = b
	goto a
a5:
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	goto i
a3:
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fs + 1
cT:
	ft = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[19])))
	ci = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[37])))
	jY = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jX, ci, jY)
	a = m.M
	if aN == 0 {
		goto cU
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		E = aN
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
	E = aN
a6:
	R = m.Env.PyObject_Repr(m, h)
	a = m.M
	if R != 0 {
		goto cV
	}
	fx = 0
	p = fx
	q = fx
	r = c
	s = aF
	t = E
	u = 850
	goto b
cR:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cW
	}
	jP = m.G22
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fc, jQ)
	a = m.M
	if jR == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fd = Fn4134(m, ch)
	a = m.M
	if fd == 0 {
		goto aY
	}
	w = fd
	goto a4
cS:
	jS = m.G5
	if Q == jS {
		fS = w
		fT = 0
		fU = c
		fV = 848
		goto aZ
	}
	by = 848
	af = m.Env.PyUnicode_AsASCIIString(m, Q)
	a = m.M
	if af == 0 {
		a9 = Q
		ba = w
		bb = 0
		bc = by
		goto f
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto a7
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a7:
	ag = m.Env.PyNumber_Add(m, w, af)
	a = m.M
	if ag == 0 {
		a9 = 0
		ba = w
		bb = af
		bc = by
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto a8
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a8:
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto a9
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a9:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[38])))
	aL = m.Env.PyNumber_Add(m, ag, jU)
	a = m.M
	if aL == 0 {
		fX = ag
		fY = by
		goto aX
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto ba
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, jW, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto bb
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fn
	if fn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	fo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fo {
		goto bc
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fp
	if fp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bc:
	if aM == 0 {
		ap = by
		goto d
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fq {
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fr
	if fr == 0 {
		fM = aM
		goto a5
	}
	goto i
cU:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cX
	}
	jZ = m.G22
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, fv, j0)
	a = m.M
	if j1 == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	fw = Fn4134(m, ci)
	a = m.M
	if fw == 0 {
		goto a0
	}
	E = fw
	goto a6
cV:
	j2 = m.G5
	if R == j2 {
		fS = 0
		fT = c
		fU = E
		fV = 850
		goto aZ
	}
	cj = 850
	ah = m.Env.PyUnicode_AsASCIIString(m, R)
	a = m.M
	if ah == 0 {
		fQ = R
		fR = 0
		goto a1
	}
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		goto bd
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bd:
	ai = m.Env.PyNumber_Add(m, E, ah)
	a = m.M
	if ai == 0 {
		fQ = 0
		fR = ah
		goto a1
	}
	fA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fA {
		goto be
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fB
	if fB != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	fC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fC {
		goto bf
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fD
	if fD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bf:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[39])))
	aO = m.Env.PyNumber_Add(m, ai, j4)
	a = m.M
	if aO == 0 {
		hq = ai
		hr = cj
		goto Y
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fE {
		goto bg
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fF
	if fF != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aP = m.Env.PyObject_VectorcallMethod(m, j6, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto bh
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	fI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fI {
		goto bi
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ
	if fJ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bi:
	if aP == 0 {
		ap = cj
		goto d
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto i
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto i
	}
	fM = aP
	goto a5
bY:
	f4 = 0 - aQ
	goto bZ
b2:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cY
	}
	kf = m.G22
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, f9, kg)
	a = m.M
	if kh == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	ga = Fn4134(m, ck)
	a = m.M
	if ga == 0 {
		goto aN
	}
	O = ga
	goto ae
b3:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto cZ
	}
	kk = m.G22
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, gd, kl)
	a = m.M
	if km == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	ge = Fn4134(m, cl)
	a = m.M
	if ge == 0 {
		goto aO
	}
	F = ge
	goto af
b4:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gf {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gf + 1
c0:
	gg = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gg {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gg + 1
c1:
	gh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gh {
		goto bj
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gi
	if gi != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bj:
	aj = cn
	gj = b + 80
	aT = cm
	gk = 3
	goto b5
b6:
	gq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gq {
		goto bk
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gr
	if gr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	gs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gs {
		goto bl
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gt
	if gt != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	gu = 0
	aU = Fn4233(m, al, f, gu)
	a = m.M
	if aU == 0 {
		gv = 0
		i = gu
		j = gv
		v = b
		k = c
		l = gv
		n = al
		I = bA
		x = d
		y = f
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gw {
		goto bm
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gx
	if gx != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aV = m.Env.PyObject_VectorcallMethod(m, ks, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto bn
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	gA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gA {
		goto bo
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gB
	if gB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bo:
	if aV == 0 {
		hg = bA
		goto aP
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gD
	if gD == 0 {
		hb = aV
		goto aS
	}
	goto h
cH:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto c2
	}
	kv = m.G22
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_GivenExceptionMatches(m, gH, kw)
	a = m.M
	if kx == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	gI = Fn4134(m, cp)
	a = m.M
	if gI == 0 {
		goto aQ
	}
	G = gI
	goto aT
cI:
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto c3
	}
	kA = m.G22
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, gL, kB)
	a = m.M
	if kC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	gM = Fn4134(m, cq)
	a = m.M
	if gM == 0 {
		goto aR
	}
	H = gM
	goto aU
cJ:
	cr = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gN {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = gN + 1
c4:
	gO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gO {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO + 1
c5:
	gP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gP {
		goto bp
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gQ
	if gQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bp:
	am = cs
	gR = b + 80
	aY = cr
	gS = 3
	goto cK
cL:
	ao = Fn4233(m, G, an, 0)
	a = m.M
	if ao == 0 {
		i = gX
		j = c
		v = b
		k = G
		l = 0
		n = an
		I = bB
		x = d
		y = f
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gY {
		goto bq
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gZ
	if gZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g0 {
		goto br
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	if g1 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	g2 = 0
	aZ = Fn4233(m, ao, f, g2)
	a = m.M
	if aZ == 0 {
		a1 = ao
		a2 = c
		a3 = b
		a4 = g2
		a5 = bB
		a6 = d
		a7 = f
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g3 {
		goto bs
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g4
	if g4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	a0 = m.Env.PyObject_VectorcallMethod(m, kI, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g5 {
		goto bt
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g6
	if g6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	g7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g7 {
		goto bu
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g8
	if g8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	if a0 == 0 {
		hg = bB
		goto aP
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g9 {
		goto h
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ha
	if ha != 0 {
		goto h
	}
	hb = a0
	goto aS
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ha, b, aK, hb, cr, bo, bp, cs, bq, ct, br, cu, bs, cv, bt, cw int32
	var bu, cx, hc, hd, cy, aL, cz, L, he, bv, hf, bw, hg, bx, hh, by int32
	var hi, aM, cA, bz, bA, cB, bB, cC, bC, cD, bD, cE, bE, cF, aN, cG int32
	var ar, hj, cH, cI, hk, hl, hm, w, hn, cJ, cK, bF, j, bG, cL, ho int32
	var bH, hp, as, cM, cN, hq, hr, hs, aO, bI, bJ, A, ht, hu, aP, aQ int32
	var cO, cP, cQ, cR, cS, ad, at, cT, cU, d, cV, cW, bK, cX, cY, cZ int32
	var c0, hv, bL, hw, au, c1, c2, hx, hy, hz, c3, x, hA, c4, hB, c5 int32
	var hC, hD, N, bM, c6, c7, c8, c9, da, hE, B, db, hF, hG, bN, dc int32
	var dd, de, df, dg, dh, di, dj, hH, O, dk, hI, hJ, bO, dl, dm, dn int32
	var do, dp, c, dq, dr, hK, bP, hL, av, ds, dt, hM, hN, hO, du, bQ int32
	var C, hP, dv, hQ, dw, hR, hS, ae, hT, hU, aR, bR, dx, dy, dz, dA int32
	var aw, af, dB, dC, ax, dD, dE, dF, dG, dH, dI, dJ, bS, dK, dL, dM int32
	var hV, dN, hW, dO, hX, hY, o, n, dP, hZ, h0, ag, dQ, bT, dR, dS int32
	var dT, aS, h1, dU, dV, P, h2, dW, dX, h3, h4, dY, i, dZ, h5, d0 int32
	var d1, Q, bU, d2, d3, bV, h6, D, bW, h7, aT, bX, d4, d5, d6, d7 int32
	var d8, ay, d9, ea, eb, aU, aV, ec, ed, ee, ef, eg, eh, bY, ei, ej int32
	var ek, aW, h8, bZ, R, h9, el, b0, em, b1, en, ia, S, r, s, eo int32
	var ib, ep, ic, eq, id, ie, y, T, er, ig, ih, ii, E, es, ij, ik int32
	var ah, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, il, eJ, im, eK, in, aX, eL, eM, U, aY, eN, eO, F, az, aZ int32
	var eP, eQ, eR, eS, eT, b2, b3, b4, ai, io, eU, ip, iq, ir, eV, is int32
	var it, iu, iv, p, eW, eX, eY, eZ, iw, ix, iy, iz, iA, b5, e0, e1 int32
	var iB, b6, e2, a0, e3, e4, e5, e6, aA, e7, e8, iC, iD, e9, iE, iF int32
	var iG, iH, aj, fa, fb, fc, fd, iI, iJ, b7, fe, ff, fg, k, fh, b8 int32
	var iK, iL, t, fi, fj, fk, fl, iM, iN, iO, iP, fm, fn, fo, fp, fq int32
	var b9, fr, iQ, iR, z, ca, fs, iS, iT, iU, iV, iW, ak, aB, ft, fu int32
	var cb, cc, fv, fw, V, aC, a1, a2, cd, fx, fy, fz, fA, fB, q, fC int32
	var fD, iX, ce, iY, aD, fE, fF, iZ, i0, i1, fG, cf, W, i2, fH, i3 int32
	var fI, i4, i5, l, fJ, fK, fL, fM, i6, i7, i8, fN, i9, cg, ja, aE int32
	var fO, fP, jb, jc, jd, fQ, u, je, fR, jf, fS, jg, jh, al, fT, ji int32
	var jj, ch, ci, fU, fV, fW, fX, aF, am, fY, fZ, cj, f0, f1, f2, f3 int32
	var f4, f5, jk, jl, a3, ck, f6, f7, f8, f9, ga, an, gb, gc, jm, X int32
	var gd, jn, jo, cl, ge, gf, gg, gh, gi, gj, aG, gk, cm, cn, co, cp int32
	var gl, gm, G, H, I, J, K, gn, gp, a4, a5, a6, a7, e, f, g int32
	var h, Y, Z, aa, ab, ac, a8, gq, gr, gs, gt, gu, aH, gv, a9, gw int32
	var gx, ba, gy, gz, gA, gB, gC, ao, ap, aq, v, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, bb, gL, gM, bc, gN, gO, bd, gP, gQ, be, gR, gS, bf int32
	var gT, gU, bg, gV, gW, aI, bh, jp, jq, jr, bi, gX, gY, bj, gZ, g0 int32
	var bk, g1, g2, bl, g3, g4, bm, g5, g6, bn, g7, g8, g9, aJ int32
	var cq, js, jt, ju int64
	_, _, _, _, _ = hj, hm, iU, i8, jr
	ha = m.G0
	b = ha - 176
	m.G0 = b
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cq
	aK = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hb
	js = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto j
	}
	if bo == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto a4
	default:
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 85575
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 27635
	hj = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto a6
	}
	cH = ar + 6745
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cH
	if l2 < 5 {
		goto a8
	}
	cI = 6
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	hk = m.G15
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, ar+124861, b)
	a = m.M
f:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bj == 0 {
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto k
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bk == 0 {
		goto l
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g1 {
		goto l
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g2
	if g2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == 0 {
		goto m
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g3 {
		goto m
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g4
	if g4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bm == 0 {
		goto n
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g5 {
		goto n
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g6
	if g6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bn == 0 {
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g7 {
		goto o
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g8
	if g8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
o:
	g9 = m.G1
	Fn5700(m, g9+85524, 1756, g9+3818)
	a = m.M
	aJ = 0
g:
	m.G0 = b + 176
	return aJ
j:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi == 0 {
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto f
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh + 85575
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 27635
	jp = m.G15
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, bh+124861, b+64)
	a = m.M
	goto j
b:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	cL = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[44])))
	bH = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[45])))
	hp = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bH, hp)
	a = m.M
	if as == bG {
		goto ba
	}
	cM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cM {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cM + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	A = as
bc:
	ht = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hu = m.G12
	if ht == hu {
		goto bd
	}
	cS = b + 100
	ad = 0
	at = A
	cT = -2147483648
be:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	d = Fn5687(m, at, cS, cT)
	a = m.M
	if ad == cU {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		goto p
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW
	if cW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if d != 0 {
		goto bf
	}
	cZ = 0
	e = cZ
	f = bK
	g = cZ
	h = 1776
a:
	Y = e
	Z = f
	aa = 0
	ab = g
	ac = h
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a8 == 0 {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		goto q
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
q:
	gs = ab
	gt = Y
	gu = Z
	aH = aa
	gv = ac
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a9 == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gw {
		goto r
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gx
	if gx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	if aH == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	gC = m.G1
	Fn5700(m, gC+85524, gv, gC+3818)
	a = m.M
	ao = gs
	ap = gt
	aq = gu
	v = 0
ad:
	if ap == 0 {
		goto u
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gD {
		goto u
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gE
	if gE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	if aq == 0 {
		goto v
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto v
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gG
	if gG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
v:
	if ao == 0 {
		goto w
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gH {
		goto w
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gI
	if gI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gJ {
		goto x
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	if gK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gL {
		goto y
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gM
	if gM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto z
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gO
	if gO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd == 0 {
		goto A
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gP {
		goto A
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gQ
	if gQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if be == 0 {
		goto B
	}
	gR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gR {
		goto B
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gS
	if gS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bf == 0 {
		goto C
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gT {
		goto C
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gU
	if gU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		aJ = v
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gV {
		aJ = v
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gW
	if gW != 0 {
		aJ = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aJ = v
	goto g
V:
	switch l2 + -5 {
	case 0:
		bz = 0
		goto ae
	case 1:
		goto bh
	default:
		goto a5
	}
W:
	hc = m.G1
	hd = Fn5903(m, l3, l1+l2<<2, b+96, b+128, l2, bo, hc+85575)
	a = m.M
	if hd < 0 {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cy != 0 {
		L = cy
		goto bi
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	L = aL
bi:
	if 4 < uint32(l2) {
		w = L
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if he != 0 {
		goto bk
	}
	aI = l2
	goto d
X:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto W
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto X
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto Y
aa:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto Z
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ct {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ct + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto aa
a4:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cs {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cs + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bp
	goto ab
bk:
	bv = l2 + 1
	if bv == 5 {
		w = L
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hf == 0 {
		aI = bv
		goto d
	}
	bw = l2 + 2
	if bw == 5 {
		w = L
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hg == 0 {
		aI = bw
		goto d
	}
	bx = l2 + 3
	if bx == 5 {
		w = L
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b+128+bx<<2)))
	if hh == 0 {
		aI = bx
		goto d
	}
	by = l2 + 4
	if by == 5 {
		w = L
		goto b
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b+128+by<<2)))
	if hi == 0 {
		aI = by
		goto d
	}
	w = L
	goto b
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cB + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cD {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cD + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cF {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cF + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	if bz != 0 {
		w = bz
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cG {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cG + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	w = aN
	goto b
bh:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	bz = aM
	goto ae
a6:
	cH = ar + 7219
	goto a7
a8:
	cI = 5
	goto a9
ba:
	cN = m.Env.PyErr_Occurred(m)
	a = m.M
	if cN == 0 {
		goto af
	}
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, cN, hr)
	a = m.M
	if hs != 0 {
		goto by
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aO
	e = aO
	f = aO
	g = aO
	h = 1776
	goto a
af:
	bI = Fn5703(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bI
	if bI != 0 {
		A = bI
		goto bc
	}
	bJ = 0
	e = bJ
	f = bJ
	g = bJ
	h = 1776
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bd:
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cO {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cO + 1
bz:
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	cS = b + 96
	ad = aP
	at = aQ
	cT = 1
	goto be
bf:
	c0 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[44])))
	bL = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[46])))
	hw = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hv, bL, hw)
	a = m.M
	if au == 0 {
		goto bB
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c1 {
		x = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = c1 + 1
	x = au
ah:
	hA = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[47])))
	hB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if c5 == 0 {
		goto bC
	}
	hC = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, x, c4)
	a = m.M
	N = hC
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto bE
	}
	bM = 0
	G = bM
	H = bM
	I = bM
	J = x
	K = 1778
e:
	gn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gn {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gp
	if gp != 0 {
		a4 = G
		a5 = H
		a6 = I
		a7 = K
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	a4 = G
	a5 = H
	a6 = I
	a7 = K
D:
	Y = d
	Z = a5
	aa = a6
	ab = a4
	ac = a7
	goto c
ai:
	e = d
	f = bK
	g = 0
	h = 1778
	goto a
bB:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bF
	}
	hx = m.G22
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, c2, hy)
	a = m.M
	if hz == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	c3 = Fn5703(m, bL)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	x = c3
	goto ah
bC:
	hD = m.Env.PyObject_GetAttr(m, x, c4)
	a = m.M
	N = hD
	goto bD
aj:
	Y = d
	Z = c
	aa = 0
	ab = q
	ac = 1797
	goto c
bE:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto al
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if w != N {
		goto bG
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hE = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	if B == 0 {
		dh = d
		goto bI
	}
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = db + 1
bJ:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[49])))
	bN = m.Env.PyObject_VectorcallMethod(m, hG, b+96, int32(-2147483646), B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bN
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		goto am
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dd
	if dd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
am:
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
an:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dg
	if bN != 0 {
		c = bN
		goto ao
	}
	dh = dg
bI:
	di = 0
	cm = di
	cn = di
	co = dh
	cp = 1779
bK:
	gl = 0
	if co != 0 {
		G = cm
		H = cn
		I = gl
		J = co
		K = cp
		goto e
	}
	a4 = cm
	a5 = cn
	a6 = gl
	a7 = cp
	goto D
ap:
	G = q
	H = c
	I = 0
	J = l
	K = 1801
	goto e
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gm {
		ao = q
		ap = d
		aq = c
		v = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = gm + 1
	ao = q
	ap = d
	aq = c
	v = aG
	goto ad
ao:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dq
	dr = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[44])))
	bP = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[50])))
	hL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bP, hL)
	a = m.M
	if av == dq {
		goto bM
	}
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ds + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	C = av
bO:
	hP = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[51])))
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dw == 0 {
		goto bP
	}
	hR = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, j, dv)
	a = m.M
	ae = hR
bQ:
	if ae != 0 {
		goto bR
	}
	e = d
	f = c
	g = 0
	h = 1782
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	hH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[48])))
	if O == 0 {
		goto bT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dk + 1
bU:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[52])))
	bO = m.Env.PyObject_VectorcallMethod(m, hJ, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	if bO != 0 {
		c = bO
		goto ao
	}
bT:
	dp = 0
	e = d
	f = dp
	g = dp
	h = 1781
	goto a
bV:
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
as:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dM
	hV = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[53])))
	hW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hW)+72))
	if dO == dM {
		goto bW
	}
	hX = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, j, dN)
	a = m.M
	o = hX
bX:
	n = 1784
	if o != 0 {
		goto bY
	}
	e = d
	f = c
	g = 0
	h = n
	goto a
E:
	gs = 0
	gt = d
	gu = c
	aH = bS
	gv = 1782
	goto bg
bM:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto at
	}
	hM = m.G22
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, dt, hN)
	a = m.M
	if hO != 0 {
		goto bZ
	}
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	bS = du
	goto E
at:
	bQ = Fn5703(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	if bQ != 0 {
		C = bQ
		goto bO
	}
	bS = 0
	goto E
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bP:
	hS = m.Env.PyObject_GetAttr(m, j, dv)
	a = m.M
	ae = hS
	goto bQ
bR:
	hT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hU = m.G12
	if hT == hU {
		goto b0
	}
	aw = C
	af = 0
	dB = b + 96 | 4
	dC = -2147483645
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ax = Fn5687(m, aw, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	if af == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		goto au
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dG
	if dG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
au:
	dH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dJ
	if ax != 0 {
		goto bV
	}
	bS = dJ
	goto E
b0:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dx {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dx + 1
b2:
	dy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dy {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dy + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto aw
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	aw = aR
	af = bR
	dB = b + 96
	dC = 4
	goto b1
bW:
	hY = m.Env.PyObject_GetAttr(m, j, dN)
	a = m.M
	o = hY
	goto bX
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dP {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dP + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ag = m.Env.PyObject_VectorcallMethod(m, h0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if dQ < 1073741824 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
G:
	aS = 0
	if ag == aS {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	h1 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[55])))
	P = m.Env.X_PyType_Lookup(m, dU, dV)
	a = m.M
	if P == 0 {
		goto b6
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(h2)+136))
	if dW != 0 {
		goto b7
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		i = P
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dX + 1
	i = P
ax:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	h5 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[56])))
	Q = m.Env.X_PyType_Lookup(m, d0, d1)
	a = m.M
	if Q == dZ {
		goto b8
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)+136))
	if d2 != 0 {
		goto b9
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d3 {
		D = Q
		bW = bU
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3 + 1
	D = Q
	bW = bU
ay:
	h7 = m.G12
	if bW == h7 {
		goto ca
	}
	d8 = 0
	ay = D
	d9 = b + 100
	ea = -2147483648
cb:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d8
	aU = Fn5687(m, ay, d9, ea)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aV == eb {
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ec {
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ed
	if ed != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	if aU == 0 {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eg {
		goto aA
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eh
	if eh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ei = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ei {
		goto aB
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ej
	if ej != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aB:
	ek = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	bZ = h8
cc:
	R = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if R == 0 {
		goto cd
	}
	h9 = m.G5
	if R != h9 {
		goto ce
	}
cd:
	el = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if el != 0 {
		bZ = el
		goto cc
	}
	b0 = 0
	S = b0
	r = b0
	s = b0
cf:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eo {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eo + 1
cg:
	ib = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[57])))
	ic = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if eq == 0 {
		goto ch
	}
	id = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, c, ep)
	a = m.M
	y = id
ci:
	if y != 0 {
		goto cj
	}
	U = 1786
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aY == 0 {
		F = j
		az = U
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eN {
		F = j
		az = U
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO
	if eO != 0 {
		F = j
		az = U
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	F = j
	az = U
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aZ == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
K:
	if F == 0 {
		goto L
	}
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto L
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	eT = m.G1
	Fn5700(m, eT+85524, az, eT+3818)
	a = m.M
	Fn6011(m, aW, b+168, b+164, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ai = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ai == 0 {
		goto M
	}
	io = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(io)+64))
	if eU != 0 {
		goto ck
	}
	ip = m.Env.PyObject_Call(m, i, ai, int32(0))
	a = m.M
	p = ip
aC:
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eW {
		goto aD
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eX
	if eX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aD:
	eY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eY {
		goto aE
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eZ
	if eZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aE:
	if p == 0 {
		goto M
	}
	iw = m.G18
	if p == iw {
		goto aF
	}
	ix = m.G17
	if p == ix {
		goto aF
	}
	iy = m.G5
	if p != iy {
		goto cl
	}
aF:
	iz = m.G18
	b5 = base.B2i32(p == iz)
cm:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto aG
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e1
	if e1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cn
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
M:
	e2 = *(*int32)(unsafe.Add(a, uint32(aW)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = S
	if a0 == 0 {
		goto N
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e3 {
		goto N
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e4
	if e4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e5 {
		goto O
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e6
	if e6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	aA = 0
	if s == aA {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e7 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e8
	if e8 != 0 {
		e = d
		f = c
		g = aA
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = d
	f = c
	g = aA
	h = n
	goto a
b5:
	bT = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dS = bT
cp:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto G
co:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR
	goto cp
b7:
	dY = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, P, ag, dU)
	a = m.M
	if dY == 0 {
		e = d
		f = c
		g = aS
		h = n
		goto a
	}
	i = dY
	goto ax
b6:
	h3 = m.G4
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	m.Env.PyErr_SetObject(m, h4, dV)
	a = m.M
	e = d
	f = c
	g = aS
	h = n
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cq:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	t = m.Env.PyObject_VectorcallMethod(m, iL, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aH
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fk
	fl = 1794
	if t == fk {
		Y = d
		Z = c
		aa = b8
		ab = k
		ac = fl
		goto c
	}
	iM = m.G18
	if t == iM {
		goto aI
	}
	iN = m.G17
	if t == iN {
		goto aI
	}
	iO = m.G5
	if t != iO {
		goto cr
	}
aI:
	iP = m.G18
	fo = base.B2i32(t == iP)
cs:
	fp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if fo == b9 {
		goto ct
	}
	q = k
cu:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[44])))
	ce = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[59])))
	iY = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, iX, ce, iY)
	a = m.M
	if aD == fC {
		goto cv
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fE + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	W = aD
cx:
	i2 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[60])))
	i3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if fI == 0 {
		goto cy
	}
	i4 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, W, fH)
	a = m.M
	l = i4
cz:
	if l == 0 {
		goto aj
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fJ {
		goto aK
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fK
	if fK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	if q != 0 {
		goto cA
	}
	fM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM + 85598
	i6 = m.G41
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, fM+9038, b+48)
	a = m.M
	G = 0
	H = c
	I = fL
	J = l
	K = 1799
	goto e
cn:
	Fn5650(m, b2)
	a = m.M
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fg
	Fn5650(m, b3)
	a = m.M
	Fn5650(m, b4)
	a = m.M
	Fn6015(m, aW, r, S, s)
	a = m.M
	k = fg
	goto i
I:
	b7 = 0
	fe = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fe {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ff
	if ff != 0 {
		e = d
		f = c
		g = b7
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = d
	f = c
	g = b7
	h = n
	goto a
b8:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, d1)
	a = m.M
	goto I
b9:
	bV = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, Q, ag, d0)
	a = m.M
	if bV == 0 {
		goto I
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	D = bV
	bW = h6
	goto ay
ca:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	bX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d4 + 1
cB:
	d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < d5 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = d5 + 1
cC:
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d6 {
		goto aL
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d7
	if d7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	d8 = aT
	ay = bX
	d9 = b + 96
	ea = 1
	goto cb
ce:
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = em + 1
cD:
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = en + 1
cE:
	ia = m.Env.PyException_GetTraceback(m, R)
	a = m.M
	S = R
	r = b1
	s = ia
	goto cf
ch:
	ie = m.Env.PyObject_GetAttr(m, c, ep)
	a = m.M
	y = ie
	goto ci
P:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aM:
	if aj == 0 {
		e = d
		f = c
		g = ah
		h = n
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fc {
		k = ah
		goto i
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fd
	if fd != 0 {
		k = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	k = ah
	goto i
cF:
	iC = m.G1
	iD = m.Env.Py_EnterRecursiveCall(m, iC+12782)
	a = m.M
	if iD != 0 {
		goto aN
	}
	e9 = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, i, eJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e9 != 0 {
		aj = e9
		goto P
	}
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE != 0 {
		goto aN
	}
	iF = m.G1
	iG = m.G20
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.Env.PyErr_SetString(m, iH, iF+51519)
	a = m.M
aN:
	aj = 0
	goto P
cj:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	if T != 0 {
		goto cG
	}
	aX = 1787
cH:
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		U = aX
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		U = aX
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	U = aX
	goto J
cG:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
cI:
	ig = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(ig))) = c
	ih = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	ii = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	if E == 0 {
		goto cJ
	}
	es = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < es {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = es + 1
cK:
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[62])))
	ah = m.Env.PyObject_VectorcallMethod(m, ik, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto aO
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ev {
		goto aP
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ew
	if ew != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aP:
	ex = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ex {
		goto aQ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ey
	if ey != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eA {
		goto aR
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eB
	if eB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ah != 0 {
		goto cL
	}
	F = ez
	az = 1785
	goto h
cJ:
	aX = 1785
	goto cH
cL:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	if r == eC {
		goto Q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eD {
		goto Q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eE
	if eE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if S == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
R:
	if s == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	il = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[63])))
	im = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(im)+64))
	if eK != 0 {
		goto cF
	}
	in = m.Env.PyObject_Call(m, i, eJ, int32(0))
	a = m.M
	aj = in
	goto P
ck:
	iq = m.G1
	ir = m.Env.Py_EnterRecursiveCall(m, iq+12782)
	a = m.M
	if ir != 0 {
		goto aS
	}
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32) int32)(m, i, ai, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eV != 0 {
		p = eV
		goto aC
	}
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto aS
	}
	it = m.G1
	iu = m.G20
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.Env.PyErr_SetString(m, iv, it+51519)
	a = m.M
aS:
	p = 0
	goto aC
cl:
	iA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	b5 = iA
	goto cm
cr:
	fm = 0
	fn = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fn < fm {
		Y = d
		Z = c
		aa = fm
		ab = k
		ac = fl
		goto c
	}
	fo = fn
	goto cs
ct:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fr
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[64])))
	z = Fn5681(m, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	ca = 1795
	if z == fr {
		Y = d
		Z = c
		aa = b9
		ab = k
		ac = ca
		goto c
	}
	if k == 0 {
		fs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs + 85598
		iS = m.G41
		iT = *(*int32)(unsafe.Add(a, uint32(iS)))
		iU = m.Env.PyErr_Format(m, iT, fs+9038, b+32)
		a = m.M
		e = d
		f = c
		g = 0
		h = ca
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iW = m.G12
	if iV == iW {
		goto cM
	}
	V = z
	aC = 0
	a1 = -2147483646
	a2 = ek
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	cd = Fn5687(m, V, a2, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cd
	Fn5650(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto aT
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fz
	if cd == fz {
		e = d
		f = c
		g = k
		h = ca
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fA {
		goto aU
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fB
	if fB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q = cd
	goto cu
cM:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft + 1
cN:
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fu + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	cb = 3
	cc = b + 96
	fv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fv {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	if fw != 0 {
		V = ak
		aC = aB
		a1 = cb
		a2 = cc
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	V = ak
	aC = aB
	a1 = cb
	a2 = cc
	goto T
cv:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aV
	}
	iZ = m.G22
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, fF, i0)
	a = m.M
	if i1 != 0 {
		goto cP
	}
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fG
	Y = d
	Z = c
	aa = fG
	ab = q
	ac = 1797
	goto c
aV:
	cf = Fn5703(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	if cf == 0 {
		goto aj
	}
	W = cf
	goto cx
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cy:
	i5 = m.Env.PyObject_GetAttr(m, W, fH)
	a = m.M
	l = i5
	goto cz
cA:
	fN = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[44])))
	cg = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[65])))
	ja = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, i9, cg, ja)
	a = m.M
	if aE == 0 {
		goto cQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fO {
		u = aE
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fO + 1
	u = aE
aW:
	je = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[66])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fS == 0 {
		goto cR
	}
	jg = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	al = jg
cS:
	fT = 1801
	if al == 0 {
		G = q
		H = c
		I = u
		J = l
		K = fT
		goto e
	}
	ji = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jj = m.G12
	if ji == jj {
		goto cT
	}
	aF = u
	am = 0
	fY = -2147483647
	fZ = ek
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	cj = Fn5687(m, aF, fZ, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cj
	if am == 0 {
		goto U
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f0 {
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f1
	if f1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	f2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f2 {
		goto aX
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = f3
	if f3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	f4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f4 {
		goto aY
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f5
	if f5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aY:
	if cj != 0 {
		goto cV
	}
	G = q
	H = c
	I = 0
	J = l
	K = fT
	goto e
cQ:
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto cW
	}
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fP, jc)
	a = m.M
	if jd == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	fQ = Fn5703(m, cg)
	a = m.M
	if fQ == 0 {
		goto ap
	}
	u = fQ
	goto aW
cR:
	jh = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	al = jh
	goto cS
cT:
	ch = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fU {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fU + 1
cX:
	fV = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fV + 1
cY:
	fW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fW {
		goto aZ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fX
	if fX != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aZ:
	aF = ch
	am = ci
	fY = 2
	fZ = b + 96
	goto cU
cV:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jl = m.G12
	if jk == jl {
		goto cZ
	}
	ga = 0
	an = l
	gb = -2147483648
	gc = b + 96 | 4
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	jm = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[67])))
	if X == 0 {
		gk = an
		goto c1
	}
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gd + 1
c2:
	jn = m.Env.PyObject_Vectorcall(m, an, gc, gb, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5650(m, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ge = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ge {
		goto a0
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gf
	if gf != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gg {
		goto a1
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gh
	if gh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a1:
	gi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gi {
		goto a2
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gj
	if gj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a2:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aG != 0 {
		goto bL
	}
	gk = 0
c1:
	cm = q
	cn = c
	co = gk
	cp = 1797
	goto bK
cZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f6 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f6 + 1
c3:
	f7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f7 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = f7 + 1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f8 {
		goto a3
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f9
	if f9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	ga = a3
	an = ck
	gb = 1
	gc = b + 96
	goto c0
}
func Fn8286(m *base.Module) int32 {
	a := m.M
	var ba, b, af, c, z, bb, bc, bd, be, bf, bg, ag, S, bh, bi, bj int32
	var bk, ah, T, bl, bm, bn, bo, ai, x, bp, bq, br, bs, bt, bu, bv int32
	var aj, e, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ak, H, cd int32
	var ce, cf, cg, ch, al, r, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, am, l, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, an, p, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, ao, o, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, ap, s, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, aq, t, dq, dr, ds, dt, du, dv, dw, dx, dy, ar int32
	var U, dz, dA, dB, dC, as, V, dD, dE, dF, dG, at, A, dH, dI, dJ int32
	var dK, dL, dM, au, I, dN, dO, dP, dQ, dR, av, B, dS, dT, dU, dV int32
	var dW, dX, aw, W, dY, dZ, d0, d1, ax, X, d2, d3, d4, d5, ay, u int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, az, J, ef, eg, eh, ei, ej int32
	var aA, C, ek, el, em, en, eo, ep, aB, f, eq, er, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, aC int32
	var g, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, aD, h, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, aE, i, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, aF, j, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he int32
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, aG, k, hq, hr, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, aH int32
	var d, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it int32
	var iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, aI, iF, iG, iH, aJ int32
	var D, iI, iJ, iK, iL, iM, iN, aK, K, iO, iP, iQ, iR, iS, aL, w int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, aM, L, i1, i2, i3, i4, i5, aN int32
	var E, i6, i7, i8, i9, ja, jb, aO, N, jc, jd, je, jf, jg, aP, F int32
	var jh, ji, jj, jk, jl, jm, aQ, O, jn, jo, jp, jq, jr, aR, P, js int32
	var jt, ju, jv, jw, aS, Q, jx, jy, jz, jA, jB, aT, Y, jC, jD, jE int32
	var jF, aU, G, jG, jH, jI, jJ, jK, jL, aV, Z, jM, jN, jO, jP, aW int32
	var aa, jQ, jR, jS, jT, aX, y, jU, jV, jW, jX, jY, jZ, j0, aY, v int32
	var j1, j2, j3, j4, j5, j6, j7, j8, j9, aZ, R, ka, kb, kc, kd, ke int32
	var a0, ab, kf, kg, kh, ki, a1, q, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, a2, n, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, a3, kJ, kK, kL, a4, a5, a6, ad, a7, ae, a8, a9 int32
	var ac int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI int64
	ba = m.G0
	b = ba - 592
	m.G0 = b
	af = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = af
		goto b
	}
	z = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bd
	kM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kM
	be = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	ag = Fn8326(m, b+392, b+400, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bh
	kN = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kN
	bi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	bj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[78])))
	bk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
	ah = Fn8326(m, b+384, b+400, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bl
	kO = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kO
	bm = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[73])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[74])))
	ai = Fn8326(m, b+376, b+400, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[82]))) = ai
	if ai == 0 {
		goto a
	}
	x = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bs
	kP = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kP
	bt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
	bu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	bv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	aj = Fn8326(m, b+368, b+400, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))) = aj
	if aj == 0 {
		goto a
	}
	e = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = bH
	kQ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kQ
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bN
	kR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kR
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	kS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kS
	ak = Fn8326(m, b+360, b+400, cc, cb, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134]))) = ak
	if ak == 0 {
		goto a
	}
	H = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ce
	kT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kT
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[136])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[137])))
	al = Fn8326(m, b+352, b+400, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cq
	kU = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kU
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	am = Fn8326(m, b+344, b+400, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150]))) = am
	if am == 0 {
		goto a
	}
	l = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	kV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kV
	an = Fn8326(m, b+336, b+400, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = an
	if an == 0 {
		goto a
	}
	p = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cY
	kW = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kW
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	ao = Fn8326(m, b+328, b+400, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = da
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dd
	kX = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kX
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	ap = Fn8326(m, b+320, b+400, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180]))) = ap
	if ap == 0 {
		goto a
	}
	s = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	kY = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kY
	dn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[72])))
	do = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	dp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	aq = Fn8326(m, b+312, b+400, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186]))) = aq
	if aq == 0 {
		goto a
	}
	t = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dv
	kZ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kZ
	dw = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[72])))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	ar = Fn8326(m, b+304, b+400, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192]))) = ar
	if ar == 0 {
		goto a
	}
	U = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dz
	k0 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k0
	dA = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[72])))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	dC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
	as = Fn8326(m, b+296, b+400, dA, dB, dC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[196]))) = as
	if as == 0 {
		goto a
	}
	V = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dD
	k1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[198])))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[199])))
	at = Fn8326(m, b+288, b+400, dE, dF, dG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[200]))) = at
	if at == 0 {
		goto a
	}
	A = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dJ
	k2 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k2
	dK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	dM = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[205])))
	au = Fn8326(m, b+280, b+400, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206]))) = au
	if au == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dO
	k3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k3
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	av = Fn8326(m, b+272, b+400, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[209]))) = av
	if av == 0 {
		goto a
	}
	B = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = dU
	k4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k4
	dV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72])))
	dW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	aw = Fn8326(m, b+264, b+400, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[212]))) = aw
	if aw == 0 {
		goto a
	}
	W = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dY
	k5 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k5
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[72])))
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[214])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[215])))
	ax = Fn8326(m, b+256, b+400, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[216]))) = ax
	if ax == 0 {
		goto a
	}
	X = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d2
	k6 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k6
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	d4 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[218])))
	d5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[219])))
	ay = Fn8326(m, b+248, b+400, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[220]))) = ay
	if ay == 0 {
		goto a
	}
	u = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	k7 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k7
	ec = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[72])))
	ed = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	az = Fn8326(m, b+240, b+400, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228]))) = az
	if az == 0 {
		goto a
	}
	J = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eg
	k8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k8
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[230])))
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[231])))
	aA = Fn8326(m, b+232, b+400, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232]))) = aA
	if aA == 0 {
		goto a
	}
	C = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = el
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = em
	k9 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = k9
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	ep = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	aB = Fn8326(m, b+224, b+400, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[238]))) = aB
	if aB == 0 {
		goto a
	}
	f = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = es
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ey
	la = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = la
	ez = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	lb = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lb
	aC = Fn8326(m, b+216, b+400, e0, eZ, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = aC
	if aC == 0 {
		goto a
	}
	g = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e9
	lc = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lc
	fa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	fA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	fB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	ld = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	aD = Fn8326(m, b+208, b+400, fB, fA, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[247]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fK
	le = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = le
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[242])))
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	lf = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lf
	aE = Fn8326(m, b+200, b+400, gc, gb, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250]))) = aE
	if aE == 0 {
		goto a
	}
	i = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gl
	lg = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = lg
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	lh = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lh
	aF = Fn8326(m, b+192, b+400, gO, gN, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[253]))) = aF
	if aF == 0 {
		goto a
	}
	j = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = gX
	li = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = li
	gY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	lj = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lj
	aG = Fn8326(m, b+184, b+400, hp, ho, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256]))) = aG
	if aG == 0 {
		goto a
	}
	k = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hw
	lk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = lk
	hx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hD
	ll = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ll
	hE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[258])))
	hW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	hX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	lm = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lm
	aH = Fn8326(m, b+176, b+400, hX, hW, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260]))) = aH
	if aH == 0 {
		goto a
	}
	d = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = h7
	ln = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ln
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = il
	im = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = im
	in = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = in
	io = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = is
	it = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = iE
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aI
	iF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	iG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	iH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	lo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	aJ = Fn8326(m, b+168, b+400, iH, iG, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270]))) = aJ
	if aJ == 0 {
		goto a
	}
	D = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iK
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272])))
	aK = Fn8326(m, b+160, b+400, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[273]))) = aK
	if aK == 0 {
		goto a
	}
	K = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iP
	lq = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	iQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	iR = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[276])))
	iS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[277])))
	aL = Fn8326(m, b+152, b+400, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278]))) = aL
	if aL == 0 {
		goto a
	}
	w = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iX
	lr = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	iY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	iZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282])))
	i0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283])))
	aM = Fn8326(m, b+144, b+400, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[284]))) = aM
	if aM == 0 {
		goto a
	}
	L = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i2
	ls = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	i3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[72])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	i5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[286])))
	aN = Fn8326(m, b+136, b+400, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[287]))) = aN
	if aN == 0 {
		goto a
	}
	E = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = i8
	lt = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lt
	i9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	jb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[205])))
	aO = Fn8326(m, b+128, b+400, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[289]))) = aO
	if aO == 0 {
		goto a
	}
	N = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jd
	lu = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lu
	je = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	jf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	jg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	aP = Fn8326(m, b+120, b+400, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[291]))) = aP
	if aP == 0 {
		goto a
	}
	F = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jj
	lv = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lv
	jk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	jl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	jm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[211])))
	aQ = Fn8326(m, b+112, b+400, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[293]))) = aQ
	if aQ == 0 {
		goto a
	}
	O = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jo
	lw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lw
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[72])))
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[296])))
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[297])))
	aR = Fn8326(m, b+104, b+400, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[298]))) = aR
	if aR == 0 {
		goto a
	}
	P = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jt
	lx = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lx
	ju = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	jv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[300])))
	jw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[301])))
	aS = Fn8326(m, b+96, b+400, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[302]))) = aS
	if aS == 0 {
		goto a
	}
	Q = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jy
	ly = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ly
	jz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[72])))
	jA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[300])))
	jB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[304])))
	aT = Fn8326(m, b+88, b+400, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305]))) = aT
	if aT == 0 {
		goto a
	}
	Y = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jC
	lz = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lz
	jD = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[72])))
	jE = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[300])))
	jF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[307])))
	aU = Fn8326(m, b+80, b+400, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[308]))) = aU
	if aU == 0 {
		goto a
	}
	G = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jI
	lA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lA
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	jK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[300])))
	jL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[310])))
	aV = Fn8326(m, b+72, b+400, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[311]))) = aV
	if aV == 0 {
		goto a
	}
	Z = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jM
	lB = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lB
	jN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[72])))
	jO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[313])))
	jP = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[314])))
	aW = Fn8326(m, b+64, b+400, jN, jO, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[315]))) = aW
	if aW == 0 {
		goto a
	}
	aa = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jQ
	lC = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lC
	jR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	jS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[194])))
	jT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195])))
	aX = Fn8326(m, b+56, b+400, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[317]))) = aX
	if aX == 0 {
		goto a
	}
	y = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jX
	lD = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lD
	jY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	jZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[321])))
	j0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[322])))
	aY = Fn8326(m, b+48, b+400, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[323]))) = aY
	if aY == 0 {
		goto a
	}
	v = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j6
	lE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lE
	j7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[327])))
	j9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[328])))
	aZ = Fn8326(m, b+40, b+400, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329]))) = aZ
	if aZ == 0 {
		goto a
	}
	R = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kb
	lF = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lF
	kc = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	kd = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[333])))
	ke = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334])))
	a0 = Fn8326(m, b+32, b+400, kc, kd, ke, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kf
	lG = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lG
	kg = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
	kh = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[338])))
	ki = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[339])))
	a1 = Fn8326(m, b+24, b+400, kg, kh, ki, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[340]))) = a1
	if a1 == 0 {
		goto a
	}
	q = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kt
	lH = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lH
	ku = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72])))
	kv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[338])))
	kw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[343])))
	a2 = Fn8326(m, b+16, b+400, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[344]))) = a2
	if a2 == 0 {
		goto a
	}
	n = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = kI
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = a3
	lI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[338])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	a4 = Fn8326(m, b+8, b+400, kJ, kK, kL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ac = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = 0
	if a6 == ad {
		a9 = ad
		goto c
	}
	ac = ad
b:
	m.G0 = b + 592
	return ac
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ac = af
		goto b
	}
	ae = -1
	a8 = a7 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ac = ae
		goto b
	}
	a9 = ae
	goto c
}
func Fn10252(m *base.Module) int32 {
	a := m.M
	var e3, b, bF, e4, bG, aL, e5, e6, bH, bI, e7, bJ, bK, bL, e8, bM int32
	var bN, e9, bO, fa, fb, bP, bQ, fc, bR, bS, c, fd, fe, ff, fg, fh int32
	var bT, aM, fi, fj, bU, bV, fk, bW, d, fl, fm, fn, bX, e, fo, fp int32
	var fq, bY, aN, fr, bZ, b0, f, fs, ft, fu, b1, aO, fv, b2, b3, aP int32
	var b4, fw, b5, g, fx, fy, fz, b6, b7, aQ, b8, h, fA, fB, fC, b9 int32
	var aR, ca, fD, cb, i, fE, fF, fG, cc, aS, fH, cd, ce, j, fI, fJ int32
	var fK, cf, aT, fL, cg, k, fM, fN, fO, ch, l, fP, fQ, fR, ci, n int32
	var fS, fT, fU, cj, o, fV, fW, fX, ck, p, fY, fZ, f0, cl, q, f1 int32
	var f2, f3, cm, aU, cn, f4, co, aV, f5, cp, cq, r, f6, f7, f8, cr int32
	var cs, aW, ct, aX, cu, f9, cv, s, ga, gb, gc, cw, aY, cx, gd, cy int32
	var t, ge, gf, gg, cz, u, gh, gi, gj, cA, v, gk, gl, gm, cB, aZ int32
	var gn, cC, cD, w, gp, gq, gr, cE, a0, cF, gs, cG, x, gt, gu, gv int32
	var cH, a1, gw, cI, cJ, y, gx, gy, gz, cK, z, gA, gB, gC, cL, A int32
	var gD, gE, gF, cM, B, gG, gH, gI, cN, cO, a2, cP, C, gJ, gK, gL int32
	var cQ, a3, gM, cR, cS, D, gN, gO, gP, cT, a4, cU, gQ, cV, a5, cW int32
	var gR, cX, cY, a6, cZ, a7, c0, gS, c1, E, gT, gU, gV, c2, F, gW int32
	var gX, gY, c3, c4, a8, c5, a9, c6, gZ, c7, G, g0, g1, g2, c8, ba int32
	var c9, g3, da, H, g4, g5, g6, db, bb, g7, dc, dd, I, g8, g9, ha int32
	var de, bc, df, hb, dg, J, hc, hd, he, dh, bd, di, hf, dj, K, hg int32
	var hh, hi, dk, L, hj, hk, hl, dl, N, hm, hn, ho, dm, O, hp, hq int32
	var hr, dn, be, hs, do, dp, bf, ht, dq, dr, bg, ds, hu, dt, du, bh int32
	var dv, bi, dw, hv, dx, P, hw, hx, hy, dy, Q, hz, hA, hB, dz, R int32
	var hC, hD, hE, dA, S, hF, hG, hH, dB, T, hI, hJ, hK, dC, U, hL int32
	var hM, hN, dD, bj, dE, hO, dF, bk, dG, hP, dH, bl, dI, hQ, dJ, V int32
	var hR, hS, hT, dK, bm, hU, dL, dM, W, hV, hW, hX, dN, bn, dO, hY int32
	var dP, X, hZ, h0, h1, dQ, Y, h2, h3, h4, dR, Z, h5, h6, h7, dS int32
	var aa, h8, h9, ia, dT, ab, ib, ic, id, dU, ac, ie, ig, ih, dV, ad int32
	var ii, ij, ik, dW, bo, dX, il, dY, ae, im, in, io, dZ, af, ip, iq int32
	var ir, d0, ag, is, it, iu, d1, ah, iv, iw, ix, d2, bp, d3, iy, d4 int32
	var ai, iz, iA, iB, d5, bq, d6, iC, d7, aj, iD, iE, iF, d8, ak, iG int32
	var iH, iI, d9, al, iJ, iK, iL, ea, am, iM, iN, iO, eb, an, iP, iQ int32
	var iR, ec, br, ed, iS, ee, bs, iT, ef, eg, ao, iU, iV, iW, eh, ap int32
	var iX, iY, iZ, ei, aq, i0, i1, i2, ej, ar, i3, i4, i5, ek, as, i6 int32
	var i7, i8, el, bt, em, i9, en, at, ja, jb, jc, eo, bu, ep, jd, eq int32
	var bv, je, er, es, bw, jf, et, eu, au, jg, jh, ji, ev, av, jj, jk int32
	var jl, ew, aw, jm, jn, jo, ex, ax, jp, jq, jr, ey, ay, js, jt, ju int32
	var ez, az, jv, jw, jx, eA, aA, jy, jz, jA, eB, eC, bx, eD, aB, jB int32
	var jC, jD, eE, aC, jE, jF, jG, eF, aD, jH, jI, jJ, eG, by, jK, eH int32
	var eI, aE, jL, jM, jN, eJ, aF, jO, jP, jQ, eK, aG, jR, jS, jT, eL int32
	var bz, jU, eM, eN, bA, eO, jV, eP, aH, jW, jX, jY, eQ, aI, jZ, j0 int32
	var j1, eR, bB, eS, j2, eT, aJ, j3, j4, j5, eU, eV, bC, eW, eX, bD int32
	var eY, bE, eZ, j6, e0, aK, j7, j8, j9, e1, e2 int32
	var ka int64
	e3 = m.G0
	b = e3 - 32
	m.G0 = b
	bF = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e4
	bG = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[349]))) = bG
	if bG == 0 {
		goto a
	}
	aL = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	bH = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[352]))) = bH
	if bH == 0 {
		goto a
	}
	bI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[353])))
	bJ = m.G5
	bK = m.Env.PySlice_New(m, bJ, e7, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[354]))) = bK
	if bK == 0 {
		goto a
	}
	bL = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e8
	bM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[356]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	bO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[358]))) = bO
	if bO == 0 {
		goto a
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	fb = m.G1
	bP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[359]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[360])))
	bR = m.G5
	bS = m.Env.PySlice_New(m, bR, fc, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[361]))) = bS
	if bS == 0 {
		goto a
	}
	c = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	bT = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366]))) = bT
	if bT == 0 {
		goto a
	}
	aM = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	bU = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[369]))) = bU
	if bU == 0 {
		goto a
	}
	bV = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	bW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[371]))) = bW
	if bW == 0 {
		goto a
	}
	d = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fn
	bX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[374]))) = bX
	if bX == 0 {
		goto a
	}
	e = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fq
	bY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378]))) = bY
	if bY == 0 {
		goto a
	}
	aN = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fr
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[380]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	b1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[383]))) = b1
	if b1 == 0 {
		goto a
	}
	aO = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fv
	b2 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	b3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[384]))) = b3
	if b3 == 0 {
		goto a
	}
	aP = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	fw = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fw
	b5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[387]))) = b5
	if b5 == 0 {
		goto a
	}
	g = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fz
	b6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[390]))) = b6
	if b6 == 0 {
		goto a
	}
	b7 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	b8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[391]))) = b8
	if b8 == 0 {
		goto a
	}
	h = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	b9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[393]))) = b9
	if b9 == 0 {
		goto a
	}
	aR = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	fD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	cb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[394]))) = cb
	if cb == 0 {
		goto a
	}
	i = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fG
	cc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[398]))) = cc
	if cc == 0 {
		goto a
	}
	aS = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fH
	cd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[401]))) = ce
	if ce == 0 {
		goto a
	}
	j = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	cf = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[405]))) = cf
	if cf == 0 {
		goto a
	}
	aT = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	ka = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ka
	cg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[408]))) = cg
	if cg == 0 {
		goto a
	}
	k = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	ch = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[409]))) = ch
	if ch == 0 {
		goto a
	}
	l = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	ci = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[413]))) = ci
	if ci == 0 {
		goto a
	}
	n = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fU
	cj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[415]))) = cj
	if cj == 0 {
		goto a
	}
	o = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fX
	ck = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[419]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	cl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[420]))) = cl
	if cl == 0 {
		goto a
	}
	q = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	cm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[423]))) = cm
	if cm == 0 {
		goto a
	}
	aU = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	f4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f4
	co = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[425]))) = co
	if co == 0 {
		goto a
	}
	aV = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	cq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[426]))) = cq
	if cq == 0 {
		goto a
	}
	r = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f8
	cr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[429]))) = cr
	if cr == 0 {
		goto a
	}
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	ct = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[431]))) = ct
	if ct == 0 {
		goto a
	}
	aX = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	f9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f9
	cv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[432]))) = cv
	if cv == 0 {
		goto a
	}
	s = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gc
	cw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[436]))) = cw
	if cw == 0 {
		goto a
	}
	aY = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	gd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gd
	cy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[437]))) = cy
	if cy == 0 {
		goto a
	}
	t = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gg
	cz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[440]))) = cz
	if cz == 0 {
		goto a
	}
	u = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gj
	cA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[442]))) = cA
	if cA == 0 {
		goto a
	}
	v = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gm
	cB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[446]))) = cB
	if cB == 0 {
		goto a
	}
	aZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	cD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[447]))) = cD
	if cD == 0 {
		goto a
	}
	w = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gr
	cE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[451]))) = cE
	if cE == 0 {
		goto a
	}
	a0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cF
	gs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gs
	cG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[454]))) = cG
	if cG == 0 {
		goto a
	}
	x = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	cH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[457]))) = cH
	if cH == 0 {
		goto a
	}
	a1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gw
	cI = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[459]))) = cJ
	if cJ == 0 {
		goto a
	}
	y = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gz
	cK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[462]))) = cK
	if cK == 0 {
		goto a
	}
	z = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gC
	cL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[465]))) = cL
	if cL == 0 {
		goto a
	}
	A = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gF
	cM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[467]))) = cM
	if cM == 0 {
		goto a
	}
	B = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	cN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[469]))) = cN
	if cN == 0 {
		goto a
	}
	cO = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	cP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[470]))) = cP
	if cP == 0 {
		goto a
	}
	C = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	cQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[472]))) = cQ
	if cQ == 0 {
		goto a
	}
	a3 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	cR = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cR
	cS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[475]))) = cS
	if cS == 0 {
		goto a
	}
	D = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gP
	cT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[476]))) = cT
	if cT == 0 {
		goto a
	}
	a4 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	gQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	cV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[477]))) = cV
	if cV == 0 {
		goto a
	}
	a5 = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	gR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	cX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[478]))) = cX
	if cX == 0 {
		goto a
	}
	cY = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	cZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[479]))) = cZ
	if cZ == 0 {
		goto a
	}
	a7 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	gS = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gS
	c1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[480]))) = c1
	if c1 == 0 {
		goto a
	}
	E = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gV
	c2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[481]))) = c2
	if c2 == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gY
	c3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[484]))) = c3
	if c3 == 0 {
		goto a
	}
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	c5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[486]))) = c5
	if c5 == 0 {
		goto a
	}
	a9 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	gZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gZ
	c7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[487]))) = c7
	if c7 == 0 {
		goto a
	}
	G = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g2
	c8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[489]))) = c8
	if c8 == 0 {
		goto a
	}
	ba = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c9
	g3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g3
	da = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[490]))) = da
	if da == 0 {
		goto a
	}
	H = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g6
	db = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[492]))) = db
	if db == 0 {
		goto a
	}
	bb = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	dc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	dd = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[494]))) = dd
	if dd == 0 {
		goto a
	}
	I = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ha
	de = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[497]))) = de
	if de == 0 {
		goto a
	}
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = df
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	hb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hb
	dg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[498]))) = dg
	if dg == 0 {
		goto a
	}
	J = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = he
	dh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[500]))) = dh
	if dh == 0 {
		goto a
	}
	bd = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	hf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hf
	dj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[501]))) = dj
	if dj == 0 {
		goto a
	}
	K = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hi
	dk = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[502]))) = dk
	if dk == 0 {
		goto a
	}
	L = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hl
	dl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[505]))) = dl
	if dl == 0 {
		goto a
	}
	N = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ho
	dm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[506]))) = dm
	if dm == 0 {
		goto a
	}
	O = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hr
	dn = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[508]))) = dn
	if dn == 0 {
		goto a
	}
	be = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hs
	do = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = do
	dp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[509]))) = dp
	if dp == 0 {
		goto a
	}
	bf = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	dq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[511]))) = dr
	if dr == 0 {
		goto a
	}
	bg = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hu
	dt = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[512]))) = dt
	if dt == 0 {
		goto a
	}
	du = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	dv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[513]))) = dv
	if dv == 0 {
		goto a
	}
	bi = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dw
	hv = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	dx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[515]))) = dx
	if dx == 0 {
		goto a
	}
	P = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hy
	dy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[518]))) = dy
	if dy == 0 {
		goto a
	}
	Q = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	dz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[520]))) = dz
	if dz == 0 {
		goto a
	}
	R = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hE
	dA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[522]))) = dA
	if dA == 0 {
		goto a
	}
	S = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hH
	dB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[523]))) = dB
	if dB == 0 {
		goto a
	}
	T = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hK
	dC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[526]))) = dC
	if dC == 0 {
		goto a
	}
	U = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hN
	dD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[528]))) = dD
	if dD == 0 {
		goto a
	}
	bj = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = dE
	hO = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hO
	dF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[529]))) = dF
	if dF == 0 {
		goto a
	}
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dG
	hP = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hP
	dH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[530]))) = dH
	if dH == 0 {
		goto a
	}
	bl = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dI
	hQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hQ
	dJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[531]))) = dJ
	if dJ == 0 {
		goto a
	}
	V = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hT
	dK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[532]))) = dK
	if dK == 0 {
		goto a
	}
	bm = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	dL = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	dM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[533]))) = dM
	if dM == 0 {
		goto a
	}
	W = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX
	dN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[535]))) = dN
	if dN == 0 {
		goto a
	}
	bn = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	*(*int32)(unsafe.Add(a, uint32(b))) = dO
	hY = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hY
	dP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[536]))) = dP
	if dP == 0 {
		goto a
	}
	X = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1
	dQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[538]))) = dQ
	if dQ == 0 {
		goto a
	}
	Y = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h4
	dR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[541]))) = dR
	if dR == 0 {
		goto a
	}
	Z = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h7
	dS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[544]))) = dS
	if dS == 0 {
		goto a
	}
	aa = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia
	dT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[547]))) = dT
	if dT == 0 {
		goto a
	}
	ab = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = id
	dU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[549]))) = dU
	if dU == 0 {
		goto a
	}
	ac = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ih
	dV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[550]))) = dV
	if dV == 0 {
		goto a
	}
	ad = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ik
	dW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[554]))) = dW
	if dW == 0 {
		goto a
	}
	bo = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	il = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il
	dY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[556]))) = dY
	if dY == 0 {
		goto a
	}
	ae = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	in = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = io
	dZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[557]))) = dZ
	if dZ == 0 {
		goto a
	}
	af = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ir
	d0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[559]))) = d0
	if d0 == 0 {
		goto a
	}
	ag = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = is
	it = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	d1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[561]))) = d1
	if d1 == 0 {
		goto a
	}
	ah = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ix
	d2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[562]))) = d2
	if d2 == 0 {
		goto a
	}
	bp = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d3
	iy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iy
	d4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[563]))) = d4
	if d4 == 0 {
		goto a
	}
	ai = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iB
	d5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[565]))) = d5
	if d5 == 0 {
		goto a
	}
	bq = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	iC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	d7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[566]))) = d7
	if d7 == 0 {
		goto a
	}
	aj = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iF
	d8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[569]))) = d8
	if d8 == 0 {
		goto a
	}
	ak = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iI
	d9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[570]))) = d9
	if d9 == 0 {
		goto a
	}
	al = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iL
	ea = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[572]))) = ea
	if ea == 0 {
		goto a
	}
	am = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iO
	eb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[574]))) = eb
	if eb == 0 {
		goto a
	}
	an = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iR
	ec = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[576]))) = ec
	if ec == 0 {
		goto a
	}
	br = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ed
	iS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iS
	ee = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[579]))) = ee
	if ee == 0 {
		goto a
	}
	bs = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	ef = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ef
	eg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[581]))) = eg
	if eg == 0 {
		goto a
	}
	ao = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iW
	eh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[582]))) = eh
	if eh == 0 {
		goto a
	}
	ap = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	ei = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[585]))) = ei
	if ei == 0 {
		goto a
	}
	aq = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	ej = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[587]))) = ej
	if ej == 0 {
		goto a
	}
	ar = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i5
	ek = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[589]))) = ek
	if ek == 0 {
		goto a
	}
	as = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i8
	el = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[592]))) = el
	if el == 0 {
		goto a
	}
	bt = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = em
	i9 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i9
	en = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[594]))) = en
	if en == 0 {
		goto a
	}
	at = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jc
	eo = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[595]))) = eo
	if eo == 0 {
		goto a
	}
	bu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ep
	jd = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jd
	eq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[596]))) = eq
	if eq == 0 {
		goto a
	}
	bv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = je
	er = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er
	es = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[597]))) = es
	if es == 0 {
		goto a
	}
	bw = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jf
	et = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[598]))) = eu
	if eu == 0 {
		goto a
	}
	au = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ji
	ev = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[600]))) = ev
	if ev == 0 {
		goto a
	}
	av = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jl
	ew = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[602]))) = ew
	if ew == 0 {
		goto a
	}
	aw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jo
	ex = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[604]))) = ex
	if ex == 0 {
		goto a
	}
	ax = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	ey = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[608]))) = ey
	if ey == 0 {
		goto a
	}
	ay = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b))) = js
	jt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ju
	ez = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[611]))) = ez
	if ez == 0 {
		goto a
	}
	az = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jx
	eA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[612]))) = eA
	if eA == 0 {
		goto a
	}
	aA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jA
	eB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[615]))) = eB
	if eB == 0 {
		goto a
	}
	eC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	eD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[616]))) = eD
	if eD == 0 {
		goto a
	}
	aB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	eE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[617]))) = eE
	if eE == 0 {
		goto a
	}
	aC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jG
	eF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[620]))) = eF
	if eF == 0 {
		goto a
	}
	aD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jJ
	eG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[621]))) = eG
	if eG == 0 {
		goto a
	}
	by = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	eH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[622]))) = eI
	if eI == 0 {
		goto a
	}
	aE = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jN
	eJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[623]))) = eJ
	if eJ == 0 {
		goto a
	}
	aF = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jQ
	eK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[625]))) = eK
	if eK == 0 {
		goto a
	}
	aG = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jT
	eL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[626]))) = eL
	if eL == 0 {
		goto a
	}
	bz = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jU
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eM
	eN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[627]))) = eN
	if eN == 0 {
		goto a
	}
	bA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eO
	jV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jV
	eP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[628]))) = eP
	if eP == 0 {
		goto a
	}
	aH = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY
	eQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[631]))) = eQ
	if eQ == 0 {
		goto a
	}
	aI = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j1
	eR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[634]))) = eR
	if eR == 0 {
		goto a
	}
	bB = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eS
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j2
	eT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[635]))) = eT
	if eT == 0 {
		goto a
	}
	aJ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j5
	eU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[636]))) = eU
	if eU == 0 {
		goto a
	}
	eV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	eW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[637]))) = eW
	if eW == 0 {
		goto a
	}
	eX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	eY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[638]))) = eY
	if eY == 0 {
		goto a
	}
	bE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b))) = eZ
	j6 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j6
	e0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[639]))) = e0
	if e0 == 0 {
		goto a
	}
	aK = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j9
	e1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[640]))) = e1
	if e1 != 0 {
		e2 = 0
		goto b
	}
a:
	e2 = -1
b:
	m.G0 = b + 32
	return e2
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c5, hE, b, hF, b4, b5, c6, hG, hH, ad, bb, hI, hJ, hK, bc, c7 int32
	var c, ae, c8, c9, hL, b6, hM, aB, da, bd, hN, hO, hP, db, dc, dd int32
	var hQ, hR, hS, de, b7, df, aC, dg, dh, di, dj, dk, dl, dm, dn, hT int32
	var b8, hU, aD, do, dp, hV, hW, hX, dq, b9, G, hY, hZ, be, ca, dr int32
	var ds, dt, du, aE, dv, as, dw, h0, h1, d, dx, dy, dz, dA, dB, h2 int32
	var h3, x, h4, dC, h5, cb, h6, dD, y, cc, h7, h8, h9, ia, ib, bf int32
	var dE, dF, ic, aF, cd, dG, ce, dH, dI, dJ, dK, aG, dL, cf, cg, ch int32
	var id, ie, ci, dM, ig, ih, aH, dN, dO, ii, ij, dP, cj, ik, il, ck int32
	var dQ, dR, im, dS, dT, dU, g, dV, dW, in, cl, io, aI, dX, dY, ip int32
	var iq, ir, is, it, dZ, z, iu, d0, iv, d1, iw, ix, v, iy, d2, d3 int32
	var d4, d5, iz, iA, bg, bh, d6, d7, d8, d9, ea, at, eb, aJ, f, ec int32
	var ed, ee, ef, eg, eh, iB, cm, iC, ei, iD, iE, H, iF, iG, ej, iH int32
	var ek, iI, iJ, A, iK, el, em, iL, iM, bi, cn, en, eo, ep, eq, er int32
	var aK, es, et, eu, iN, iO, ev, ew, aL, iP, ex, ey, ez, iQ, eA, bj int32
	var iR, iS, e, eB, eC, iT, aM, eD, iU, iV, eE, iW, iX, iY, i, iZ int32
	var eF, i0, i1, i2, i3, eG, eH, i4, eI, eJ, eK, eL, eM, i5, i6, eN int32
	var i7, i8, i9, B, ja, co, bk, jb, eO, jc, eP, jd, je, af, jf, eQ int32
	var eR, cp, jg, jh, au, ji, eS, eT, eU, jj, jk, jl, jm, eV, eW, eX int32
	var jn, cq, jo, aN, eY, eZ, jp, jq, jr, e0, js, cr, jt, e1, e2, ju int32
	var jv, I, e3, e4, jw, jx, bl, av, e5, e6, jy, bm, jz, jA, jB, J int32
	var jC, e7, jD, e8, jE, jF, ag, jG, e9, fa, jH, jI, bn, cs, fb, fc int32
	var fd, fe, aO, ct, ff, fg, ah, fh, fi, fj, fk, fl, fm, cu, jJ, K int32
	var bo, cv, jK, fn, jL, jM, jN, jO, jP, ai, fo, cw, jQ, jR, L, N int32
	var jS, bp, fp, fq, fr, w, fs, ft, jT, jU, jV, fu, jW, O, jX, fv int32
	var fw, fx, fy, bq, jY, jZ, j0, j1, fz, aP, br, j2, j3, aw, fA, ax int32
	var j4, j5, cx, cy, bs, j6, j7, j8, j9, fB, fC, fD, fE, fF, fG, ka int32
	var kb, kc, kd, cz, bt, ke, P, kf, fH, kg, fI, kh, ki, C, fJ, fK int32
	var kj, kk, aQ, aR, fL, fM, cA, cB, fN, fO, bu, aj, aS, bv, fP, fQ int32
	var fR, kl, ay, fS, fT, fU, aT, aU, km, kn, ko, kp, fV, aV, aW, kq int32
	var cC, Q, R, S, cD, cE, cF, cG, fW, fX, fY, fZ, f0, f1, bw, aX int32
	var aY, f2, cH, aZ, f3, bx, f4, f5, kr, cI, ks, a0, f6, f7, kt, ku int32
	var kv, f8, cJ, f9, ga, ak, kw, gb, kx, gc, ky, kz, j, al, cK, gd int32
	var ge, gf, gg, kA, cL, kB, a1, gh, gi, kC, kD, kE, gj, cM, T, kF int32
	var kG, by, cN, gk, gl, gm, gn, a2, am, gp, gq, kH, U, gr, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, bz, k, gB, gC, gD, gE, gF, gG, kI int32
	var kJ, cO, gH, cP, gI, gJ, gK, cQ, a3, gL, gM, kK, cR, kL, a4, gN int32
	var gO, kM, kN, kO, gP, D, kP, gQ, kQ, gR, kR, kS, E, cS, bA, bB int32
	var bC, bD, gS, gT, kT, kU, bE, cT, gU, gV, gW, gX, a5, gY, gZ, g0 int32
	var g1, kV, bF, g2, g3, g4, g5, g6, a6, g7, g8, g9, ha, hb, bG, bH int32
	var bI, bJ, bK, bL, cU, l, n, o, p, q, r, bM, bN, bO, an, s int32
	var V, W, h, t, u, X, Y, Z, aa, ab, bP, hc, hd, he, hf, bQ int32
	var hg, hh, hi, hj, hk, hl, bR, hm, hn, bS, ho, hp, hq, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, bT, bU, bV, bW, bX, bY, bZ, b0, hr, hs, a7 int32
	var az, a8, ao, ap, aq, ar, ht, hu, hv, hw, hx, hy, hz, hA, kW, b1 int32
	var c3, c4, b2, hB, ac, F, b3, hC, hD, a9, ba int32
	var kX int64
	var aA float64
	_, _, _ = hK, hP, jN
	c5 = 0
	hE = m.G0
	b = hE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	hF = m.G1
	kX = *(*int64)(unsafe.Add(a, uint32(hF)+uint32(_consts[641])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kX
	if l3 == c5 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 < 0 {
		goto e
	}
	if b4 == 0 {
		goto N
	}
	switch l2 {
	case 0:
		goto O
	case 1:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd + 63550
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bd + 125320
	hN = m.G15
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, bd+124861, b+16)
	a = m.M
e:
	df = m.G1
	Fn10791(m, df+63523, 137, df+3429)
	a = m.M
	a9 = 0
	ba = b
h:
	m.G0 = ba + 128
	return a9
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if b3 == 0 {
		a9 = ac
		ba = F
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hC {
		a9 = ac
		ba = F
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hD
	if hD != 0 {
		a9 = ac
		ba = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a9 = ac
	ba = F
	goto h
P:
	if 1073741823 < c3 {
		ac = b1
		F = b2
		goto f
	}
	hB = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hB
	if hB != 0 {
		ac = b1
		F = b2
		goto f
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	ac = b1
	F = b2
	goto f
i:
	if ao == 0 {
		goto p
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ht {
		goto p
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hu
	if hu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	if ap == 0 {
		goto q
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hv {
		goto q
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hw
	if hw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
q:
	if ar == 0 {
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hx {
		goto r
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hy
	if hy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
r:
	if aq == 0 {
		goto s
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hz {
		goto s
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hA
	if hA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if az == 0 {
		ac = a7
		F = a8
		goto f
	}
	kW = *(*int32)(unsafe.Add(a, uint32(az)))
	b1 = a7
	c3 = kW
	c4 = az
	b2 = a8
	goto P
Q:
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		a7 = bT
		az = bV
		a8 = bW
		ao = bX
		ap = bY
		aq = bZ
		ar = b0
		goto i
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs
	if hs != 0 {
		a7 = bT
		az = bV
		a8 = bW
		ao = bX
		ap = bY
		aq = bZ
		ar = b0
		goto i
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a7 = bT
	az = bV
	a8 = bW
	ao = bX
	ap = bY
	aq = bZ
	ar = b0
	goto i
R:
	if cW == 0 {
		a7 = cV
		az = cX
		a8 = cY
		ao = cZ
		ap = c0
		aq = c1
		ar = c2
		goto i
	}
	bT = cV
	bU = cW
	bV = cX
	bW = cY
	bX = cZ
	bY = c0
	bZ = c1
	b0 = c2
	goto Q
b:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+124))
	if bP == 0 {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if bQ == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto w
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if u == 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hk {
		goto x
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hl
	if hl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if bR == 0 {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hm {
		goto y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn
	if hn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
y:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if bS == 0 {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ho {
		goto z
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hp
	if hp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
z:
	hq = m.G1
	Fn10791(m, hq+63523, Y, hq+3429)
	a = m.M
	cV = 0
	cW = V
	cX = W
	cY = h
	cZ = X
	c0 = Z
	c1 = aa
	c2 = ab
	goto R
j:
	an = 0
	s = an
	V = an
	W = c
	h = b
	t = an
	u = bN
	X = an
	Y = bO
	Z = an
	aa = an
	ab = an
	goto b
a5:
	dn = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[642])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[643])))
	hU = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hT, b8, hU)
	a = m.M
	if aD == 0 {
		goto a6
	}
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = do + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	G = aD
a8:
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G12
	if hY == hZ {
		goto a9
	}
	aE = G
	dv = b + 76
	as = 0
	dw = -2147483646
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	d = Fn10786(m, aE, dv, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	if as == 0 {
		goto A
	}
	dx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dx {
		goto A
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dy
	if dy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto S
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dA
	if dA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
S:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	if d != 0 {
		goto bb
	}
	bN = dB
	bO = 147
	goto j
bc:
	dm = dk + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dm
	b1 = c
	c3 = dm
	c4 = c
	b2 = b
	goto P
T:
	bN = dl
	bO = 144
	goto j
U:
	dl = 0
	goto T
V:
	dg = m.Env.PyObject_IsInstance(m, c, aC)
	a = m.M
	if dg == -1 {
		goto U
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto W
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dj
	if dg == dj {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if dk <= 1073741823 {
		goto bc
	}
	ac = c
	F = b
	goto f
bd:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto X
	}
	hQ = m.G22
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, dd, hR)
	a = m.M
	if hS != 0 {
		goto be
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	dl = de
	goto T
bf:
	if ad == 0 {
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto e
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto e
B:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c8 + 1
bg:
	c9 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[642])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[644])))
	hM = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hL, b6, hM)
	a = m.M
	if aB == 0 {
		goto bd
	}
	da = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	aC = aB
	goto V
N:
	if l2 != 1 {
		goto a4
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c7 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c7 + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	c = bc
	goto B
O:
	hG = m.G1
	hH = Fn10838(m, l3, l1+l2<<2, b+72, b+68, l2, b4, hG+63550)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if hH < 0 {
		goto bf
	}
	if l2 != 0 {
		c = ad
		goto B
	}
	if ad != 0 {
		c = ad
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 63550
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 125320
	hI = m.G15
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, bb+124861, b+48)
	a = m.M
	goto e
a3:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c6 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c6 + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	goto O
X:
	b7 = Fn10793(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if b7 != 0 {
		aC = b7
		goto V
	}
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
a6:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto Y
	}
	hV = m.G22
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dp, hW)
	a = m.M
	if hX != 0 {
		goto bk
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dq
	bN = dq
	bO = 147
	goto j
Y:
	b9 = Fn10793(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	if b9 != 0 {
		G = b9
		goto a8
	}
	bN = 0
	bO = 147
	goto j
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
a9:
	be = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dr {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dr + 1
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ds {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ds + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto Z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Z:
	aE = be
	dv = b + 72
	as = ca
	dw = 3
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h2 = m.G5
	if d == h2 {
		goto bn
	}
	h3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[645])))
	h4 = m.G5
	if x == h4 {
		goto aa
	}
	if d == x {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h5 = m.G10
	if dC != h5 {
		goto bo
	}
	aA = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 15 < uint32(cb) {
		goto bp
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if base.F64_ge(aA, base.F64_convert_i32_s(h6*(1-cb&3))) == 0 {
		goto g
	}
d:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	gM = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[642])))
	cR = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[646])))
	kL = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kK, cR, kL)
	a = m.M
	if a4 == gL {
		goto bq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gN {
		D = a4
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN + 1
	D = a4
ab:
	kP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[647])))
	kQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if gR == 0 {
		goto br
	}
	kR = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, D, gQ)
	a = m.M
	E = kR
bs:
	cS = 151
	if E != 0 {
		goto bt
	}
	bA = d
	bB = c
	bC = D
	bD = cS
C:
	bH = bA
	bI = bB
	bJ = bC
	bK = 0
	bL = bD
D:
	l = 0
	n = bH
	o = bI
	p = bJ
	q = bK
	r = bL
a:
	bM = 0
	s = l
	V = n
	W = o
	h = b
	t = p
	u = q
	X = bM
	Y = r
	Z = bM
	aa = bM
	ab = bM
	goto b
ac:
	cU = 0
	l = cU
	n = d
	o = c
	p = cU
	q = cU
	r = 151
	goto a
bu:
	Fn10844(m, a6)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ha {
		goto ad
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hb
	if hb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ad:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	l = bG
	n = d
	o = c
	p = bG
	q = bG
	r = cS
	goto a
ae:
	g9 = 0
	l = g9
	n = d
	o = c
	p = g9
	q = g7
	r = g8
	goto a
bt:
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto af
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	kT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kU = m.G12
	if kT == kU {
		goto bv
	}
	a5 = E
	gY = 0
	gZ = b + 76
	g0 = -2147483648
bw:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gY
	kV = Fn10786(m, a5, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == g1 {
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g2 {
		goto E
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g3
	if g3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g5 {
		goto ag
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g6
	if g6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 != 0 {
		goto bu
	}
	g7 = g4
	g8 = cS
	goto ae
g:
	f5 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[642])))
	cI = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[648])))
	ks = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cI, ks)
	a = m.M
	if a0 == 0 {
		goto bx
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f6 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = f6 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	ak = a0
bz:
	kw = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[649])))
	kx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if gc == 0 {
		goto bA
	}
	ky = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, ak, gb)
	a = m.M
	j = ky
bB:
	al = 152
	if j != 0 {
		goto bC
	}
	cK = 0
	l = cK
	n = d
	o = c
	p = cK
	q = cK
	r = al
	goto a
ah:
	if f4 != 0 {
		goto d
	}
	goto g
k:
	f4 = int32(uint32(bx^-1) >> 31)
	goto ah
F:
	if aZ == 0 {
		goto d
	}
	if aF&2 != 0 {
		goto bD
	}
	f3 = aZ
bE:
	bx = f3
	goto k
ai:
	cH = 0
	l = cH
	n = f2
	o = g
	p = cH
	q = cH
	r = 157
	goto a
l:
	aY = 0
	s = aY
	V = aX
	W = g
	h = b
	t = aY
	u = bw
	X = aX
	Y = 159
	Z = aY
	aa = aY
	ab = aY
	goto b
aj:
	f1 = 0
	s = fW
	V = fX
	W = g
	h = b
	t = fY
	u = fZ
	X = f
	Y = f0
	Z = e
	aa = f1
	ab = f1
	goto b
G:
	fW = cD
	fX = cE
	fY = 0
	fZ = cF
	f0 = cG
	goto aj
c:
	cD = 0
	cE = Q
	cF = R
	cG = S
	goto G
ak:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + 1
bF:
	e4 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bl = 0
	av = m.Env.PyObject_VectorcallMethod(m, jx, b+72, int32(-2147483646), bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto al
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e6
	if e6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	jy = m.G5
	bm = 165
	if av == 0 {
		Q = jy
		R = bl
		S = bm
		goto c
	}
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[646])))
	jB = m.G5
	J = Fn10784(m, jA)
	a = m.M
	if J == 0 {
		Q = jB
		R = bl
		S = bm
		goto c
	}
	jC = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[647])))
	jD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if e8 == 0 {
		goto bG
	}
	jE = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, J, e7)
	a = m.M
	ag = jE
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	jG = m.G5
	if ag != 0 {
		goto bI
	}
	fW = 0
	fX = jG
	fY = J
	fZ = bl
	f0 = bm
	goto aj
bJ:
	ju = *(*int32)(unsafe.Add(a, uint32(d)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aZ = ju - jv
	goto F
bn:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+87)))
	if ij&8 == 0 {
		g = c
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dP {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dP + 1
bK:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ck = m.Env.PyObject_VectorcallMethod(m, il, b+72, int32(-2147483647), cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	im = m.G5
	if ck != 0 {
		goto bL
	}
	dS = 0
	l = dS
	n = im
	o = c
	p = dS
	q = cj
	r = 155
	goto a
m:
	dN = 0
	if dN <= aH {
		f4 = aH
		goto ah
	}
	dO = 0
	l = dO
	n = d
	o = c
	p = dO
	q = dN
	r = 149
	goto a
aa:
	ig = m.Env.PyObject_RichCompare(m, d, x, int32(5))
	a = m.M
	ih = Fn10870(m, ig)
	a = m.M
	aH = ih
	goto m
bo:
	ic = m.G26
	if dC != ic {
		goto aa
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aF != cd {
		goto bM
	}
	aG = int32(uint32(aF) >> 3)
bN:
	if aG == 0 {
		goto d
	}
	if aG == 1 {
		goto bJ
	}
	dL = aG<<2 + 8
	cf = aG
	cg = d + dL
	ch = x + dL
bO:
	id = *(*int32)(unsafe.Add(a, uint32(cg)))
	ie = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = id - ie
	if uint32(cf) < 2 {
		aZ = ci
		goto F
	}
	dM = -4
	if ci == 0 {
		cf = cf + -1
		cg = cg + dM
		ch = ch + dM
		goto bO
	}
	aZ = ci
	goto F
bp:
	if uint64(base.I64_reinterpret_f64(aA)<<1) < 18437736874454810624 {
		goto bP
	}
	if base.F64_ge(aA, float64(0)) != 0 {
		goto d
	}
	goto g
bP:
	dD = cb & 3
	if base.F64_ge(aA, float64(0)) == 0 {
		goto bQ
	}
	if 1 < uint32(dD) {
		goto d
	}
	if base.F64_lt(aA, float64(1.073741824e+09)) != 0 {
		goto g
	}
bR:
	y = m.Env.PyObject_RichCompare(m, d, x, int32(5))
	a = m.M
	if y != 0 {
		goto bS
	}
	cc = 0
	l = cc
	n = d
	o = c
	p = cc
	q = cc
	r = 149
	goto a
bQ:
	if dD == 0 {
		goto g
	}
	if base.F64_gt(aA, float64(-1.073741824e+09)) != 0 {
		goto d
	}
	goto bR
bS:
	h7 = m.G18
	if y == h7 {
		goto ao
	}
	h8 = m.G17
	if y == h8 {
		goto ao
	}
	h9 = m.G5
	if y != h9 {
		goto bT
	}
ao:
	ia = m.G18
	bf = base.B2i32(y == ia)
bU:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		aH = bf
		goto m
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		aH = bf
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aH = bf
	goto m
bT:
	ib = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	bf = ib
	goto bU
bM:
	dG = 3
	ce = aF & dG
	dH = cd & dG
	if !(uint32(ce) <= uint32(dH)) {
		bx = -1
		goto k
	}
	if !(uint32(dH) <= uint32(ce)) {
		bx = 1
		goto k
	}
	dI = 3
	dJ = int32(uint32(aF) >> (uint(dI) % 32))
	dK = (dJ - int32(uint32(cd)>>(uint(dI)%32))) * (1 - ce)
	if dK != 0 {
		bx = dK
		goto k
	}
	aG = dJ
	goto bN
am:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dV
	dW = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[642])))
	cl = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[653])))
	io = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, in, cl, io)
	a = m.M
	if aI == dV {
		goto bV
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dX {
		z = aI
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX + 1
	z = aI
ap:
	iu = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[654])))
	iv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if d1 == 0 {
		goto bW
	}
	iw = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, z, d0)
	a = m.M
	v = iw
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	iy = m.G5
	d2 = 157
	if v != 0 {
		goto bY
	}
	d3 = 0
	l = z
	n = iy
	o = g
	p = d3
	q = d3
	r = d2
	goto a
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = ck
	goto am
bV:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto bZ
	}
	ip = m.G22
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.G5
	is = m.Env.PyErr_GivenExceptionMatches(m, dY, iq)
	a = m.M
	if is == 0 {
		f2 = ir
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	it = m.G5
	dZ = Fn10793(m, cl)
	a = m.M
	if dZ == 0 {
		f2 = it
		goto ai
	}
	z = dZ
	goto ap
bW:
	ix = m.Env.PyObject_GetAttr(m, z, d0)
	a = m.M
	v = ix
	goto bX
bY:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto ar
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	iz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iA = m.G12
	if iz == iA {
		goto b0
	}
	ea = b + 76
	at = 0
	eb = -2147483647
	aJ = v
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	f = Fn10786(m, aJ, ea, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if at == 0 {
		goto H
	}
	ec = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ec {
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ed
	if ed != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
H:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ef {
		goto as
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eg
	if eg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
as:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eh
	iB = m.G5
	if f == eh {
		bA = iB
		bB = g
		bC = ee
		bD = d2
		goto C
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	iC = m.G5
	if f != iC {
		goto b2
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[646])))
	H = Fn10784(m, iE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	iF = m.G5
	if H == ei {
		bw = cm
		aX = iF
		goto l
	}
	iG = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[647])))
	iH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if ek == 0 {
		goto b3
	}
	iI = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, H, ej)
	a = m.M
	A = iI
b4:
	iK = m.G5
	if A == 0 {
		bw = cm
		aX = iK
		goto l
	}
	el = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < el {
		goto at
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = em
	if em != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iM = m.G12
	if iL == iM {
		goto b5
	}
	er = 0
	aK = A
	es = b + 76
	et = -2147483648
b6:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	iN = Fn10786(m, aK, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10776(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iP = m.G5
	if aL != 0 {
		goto b7
	}
	bw = 0
	aX = iP
	goto l
b0:
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = d6 + 1
b8:
	d7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = d7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bh
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	ea = b + 72
	at = bg
	eb = 2
	aJ = bh
	goto b1
b2:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eA + 1
ca:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	e = m.Env.PyObject_VectorcallMethod(m, iS, b+72, int32(-2147483647), bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	eB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	iT = m.G5
	if e != 0 {
		goto cb
	}
	aM = 0
	s = aM
	V = iT
	W = g
	h = b
	t = aM
	u = bj
	X = f
	Y = 161
	Z = aM
	aa = aM
	ab = aM
	goto b
b3:
	iJ = m.Env.PyObject_GetAttr(m, H, ej)
	a = m.M
	A = iJ
	goto b4
b5:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	cn = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < en {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = en + 1
cc:
	eo = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < eo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = eo + 1
cd:
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto ax
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	er = bi
	aK = cn
	es = b + 72
	et = 1
	goto b6
b7:
	Fn10844(m, aL)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ay:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ez
	iQ = m.G5
	bw = ez
	aX = iQ
	goto l
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iU = m.G16
	iV = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[656])))
	if eD == iU {
		goto ce
	}
	iW = m.G35
	if eD != iW {
		goto cf
	}
ce:
	iX = Fn10881(m, e, eE)
	a = m.M
	i = iX
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	iZ = m.G5
	eF = 162
	if i == 0 {
		Q = iZ
		R = bj
		S = eF
		goto c
	}
	i0 = m.G18
	if i == i0 {
		goto az
	}
	i1 = m.G17
	if i == i1 {
		goto az
	}
	i2 = m.G5
	if i != i2 {
		goto ch
	}
az:
	i3 = m.G18
	eI = base.B2i32(i == i3)
ci:
	eJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eL
	if eI == eL {
		goto cj
	}
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i5 = m.G16
	i6 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[656])))
	if eM == i5 {
		goto ck
	}
	i7 = m.G35
	if eM != i7 {
		goto cl
	}
ck:
	i8 = Fn10881(m, e, eN)
	a = m.M
	B = i8
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	ja = m.G5
	co = 0
	bk = 163
	if B == co {
		Q = ja
		R = co
		S = bk
		goto c
	}
	jb = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[657])))
	jc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eP == 0 {
		goto cn
	}
	jd = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, B, eO)
	a = m.M
	af = jd
co:
	jf = m.G5
	if af == 0 {
		Q = jf
		R = co
		S = bk
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	cp = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[658])))
	au = Fn10788(m, af, jh, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	ji = m.G5
	if au == cp {
		cD = af
		cE = ji
		cF = cp
		cG = bk
		goto G
	}
	eS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	eU = 0
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[656])))
	jl = m.Env.PyObject_SetItem(m, e, jk, au)
	a = m.M
	jm = m.G5
	if jl < eU {
		Q = jm
		R = eU
		S = bk
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
cj:
	eX = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[642])))
	cq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[659])))
	jo = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cq, jo)
	a = m.M
	if aN == 0 {
		goto cp
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	I = aN
	goto ak
cf:
	iY = m.Env.PyObject_GetItem(m, e, eE)
	a = m.M
	i = iY
	goto cg
ch:
	eG = 0
	eH = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	i4 = m.G5
	if eH < eG {
		Q = i4
		R = eG
		S = eF
		goto c
	}
	eI = eH
	goto ci
cl:
	i9 = m.Env.PyObject_GetItem(m, e, eN)
	a = m.M
	B = i9
	goto cm
cn:
	je = m.Env.PyObject_GetAttr(m, B, eO)
	a = m.M
	af = je
	goto co
cp:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto aE
	}
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, eZ, jq)
	a = m.M
	if jr != 0 {
		goto cr
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e0
	js = m.G5
	e1 = js
	e2 = e0
cs:
	cD = 0
	cE = e1
	cF = e2
	cG = 165
	goto G
aE:
	cr = Fn10793(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cr
	jt = m.G5
	if cr != 0 {
		I = cr
		goto ak
	}
	e1 = jt
	e2 = 0
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bG:
	jF = m.Env.PyObject_GetAttr(m, J, e7)
	a = m.M
	ag = jF
	goto bH
bI:
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	jH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jI = m.G12
	if jH == jI {
		goto ct
	}
	aO = I
	ct = 0
	ff = b + 76
	fg = -2147483646
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	ah = Fn10786(m, aO, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	Fn10776(m, ct)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fh {
		goto aG
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fi
	if fi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fj {
		goto aH
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fk
	if fk != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fl {
		goto aI
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fm
	if fm != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aI:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cu
	jJ = m.G5
	if ah == cu {
		Q = jJ
		R = cu
		S = bm
		goto c
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bo = 0
	if K == bo {
		aV = bo
		aW = bo
		goto n
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	jK = m.G5
	if e != jK {
		goto cv
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 20102
	jL = m.G4
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, fn+125025, b)
	a = m.M
	aV = 0
	aW = cv
n:
	Fn10776(m, aV)
	a = m.M
	Fn10776(m, aW)
	a = m.M
	kq = m.G5
	cC = 0
	s = cC
	V = kq
	W = g
	h = b
	t = cC
	u = bo
	X = f
	Y = 166
	Z = e
	aa = cC
	ab = ah
	goto b
ct:
	bn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fb + 1
cw:
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fc + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	aO = bn
	ct = cs
	ff = b + 72
	fg = 3
	goto cu
cv:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[660])))
	ai = Fn10876(m, e, jP, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	fo = 0
	if ai == fo {
		aV = fo
		aW = cv
		goto n
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = cw
	N = cw
aK:
	jS = Fn10875(m, ai, jR, b+108, b+112, b+116, jQ)
	a = m.M
	switch jS + 1 {
	case 0:
		aV = L
		aW = N
		goto n
	case 1:
		goto cy
	default:
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto I
	}
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto I
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
I:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fr
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == fr {
		goto J
	}
	fs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ft
	if ft != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jT = m.G5
	if w == jT {
		L = bp
		N = w
		goto aK
	}
	jU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jV = m.G26
	if jU != jV {
		goto cz
	}
	fu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fu {
		O = w
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fu + 1
	O = w
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	if O == 0 {
		goto aM
	}
	jX = m.Env.PyDict_SetItem(m, K, bp, O)
	a = m.M
	if jX != 0 {
		goto aM
	}
	fv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fv {
		goto aN
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fw
	if fw != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	L = bp
	N = w
	goto aK
aM:
	aV = bp
	aW = w
	goto n
cy:
	fx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fx {
		goto aO
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fy
	if fy != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	Fn10776(m, L)
	a = m.M
	Fn10776(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[650])))
	j0 = m.Env.PyDict_SetItem(m, K, jZ, ah)
	a = m.M
	j1 = m.G5
	if bq <= j0 {
		goto cA
	}
	fz = 0
	s = fz
	V = j1
	W = g
	h = b
	t = fz
	u = bq
	X = f
	Y = 167
	Z = e
	aa = K
	ab = ah
	goto b
cz:
	jW = m.Env.PyNumber_Long(m, w)
	a = m.M
	O = jW
	goto aL
cA:
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10850(m, aP, b+96, b+92, b+88)
	a = m.M
	br = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[644])))
	aw = Fn10784(m, j3)
	a = m.M
	if aw == br {
		cy = br
		goto aP
	}
	fA = 0
	ax = m.Env.PyDict_Copy(m, K)
	a = m.M
	if ax == fA {
		cy = fA
		goto aP
	}
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[661])))
	cx = Fn10788(m, aw, j5, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	if cx != 0 {
		goto cB
	}
	cy = ax
aP:
	Fn10776(m, aw)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	Fn10776(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10776(m, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10776(m, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bs
	j8 = m.G9
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	fB = Fn10842(m, aP, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fB
	if fB != 0 {
		goto cC
	}
	aT = br
	aU = 170
o:
	km = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10845(m, aP, km, kn, ko)
	a = m.M
	kp = m.G5
	fV = 0
	s = fV
	V = kp
	W = g
	h = b
	t = aT
	u = fV
	X = f
	Y = aU
	Z = e
	aa = K
	ab = ah
	goto b
cC:
	cz = m.G1
	Fn10791(m, cz+63523, 170, cz+3429)
	a = m.M
	Fn10843(m, aP, b+116, b+120, b+124)
	a = m.M
	bt = 172
	ke = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[646])))
	P = Fn10784(m, ke)
	a = m.M
	if P == 0 {
		aT = br
		aU = bt
		goto o
	}
	kf = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[647])))
	kg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if fI == 0 {
		goto cD
	}
	kh = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, P, fH)
	a = m.M
	C = kh
cE:
	if C != 0 {
		goto cF
	}
	aT = P
	aU = bt
	goto o
cB:
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fC {
		goto aQ
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD
	if fD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		goto aR
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aR:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fG
	ka = *(*int32)(unsafe.Add(a, uint32(b)+96))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10845(m, aP, ka, kb, kc)
	a = m.M
	kd = m.G5
	bT = cx
	bU = kd
	bV = g
	bW = b
	bX = f
	bY = e
	bZ = K
	b0 = ah
	goto Q
cD:
	ki = m.Env.PyObject_GetAttr(m, P, fH)
	a = m.M
	C = ki
	goto cE
cF:
	fJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fJ {
		goto aS
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fK
	if fK != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aS:
	kj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kk = m.G12
	if kj == kk {
		goto cG
	}
	bu = -2147483648
	aj = C
	aS = 0
	bv = b + 76
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	fP = Fn10786(m, aj, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fP
	Fn10776(m, aS)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		ay = fP
		goto cH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cI:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = kl
cH:
	if ay != 0 {
		goto cJ
	}
	aT = 0
	aU = bt
	goto o
cG:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fL + 1
cK:
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fM {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fM + 1
cL:
	cA = 1
	cB = b + 72
	fN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fN {
		bu = cA
		aj = aQ
		aS = aR
		bv = cB
		goto K
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fO
	if fO != 0 {
		bu = cA
		aj = aQ
		aS = aR
		bv = cB
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bu = cA
	aj = aQ
	aS = aR
	bv = cB
	goto K
cJ:
	Fn10844(m, ay)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fU
	aT = fU
	aU = bt
	goto o
bD:
	f3 = 0 - aZ
	goto bE
bx:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto aU
	}
	kt = m.G22
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, f7, ku)
	a = m.M
	if kv != 0 {
		goto cM
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f8
	f9 = f8
cN:
	ga = 0
	l = ga
	n = d
	o = c
	p = ga
	q = f9
	r = 152
	goto a
aU:
	cJ = Fn10793(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	if cJ != 0 {
		ak = cJ
		goto bz
	}
	f9 = 0
	goto cN
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
bA:
	kz = m.Env.PyObject_GetAttr(m, ak, gb)
	a = m.M
	j = kz
	goto bB
bC:
	gd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gd {
		goto aV
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ge
	if ge != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aV:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gf
	gg = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[642])))
	cL = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[662])))
	kB = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, kA, cL, kB)
	a = m.M
	if a1 == gf {
		goto cO
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gh + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	T = a1
cQ:
	kF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kG = m.G12
	if kF == kG {
		goto cR
	}
	a2 = T
	am = 0
	gp = b + 76
	gq = -2147483648
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	kH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	if U == 0 {
		bH = d
		bI = c
		bJ = j
		bK = am
		bL = al
		goto D
	}
	gr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gr {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gr + 1
cT:
	gs = m.Env.PyObject_Vectorcall(m, a2, gp, gq, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gs
	if am == 0 {
		goto L
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto L
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	gv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aW:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aX:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gA
	if gs == gA {
		bH = d
		bI = c
		bJ = j
		bK = gx
		bL = al
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = Fn10865(m, j, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	if k == 0 {
		bA = d
		bB = c
		bC = j
		bD = al
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto aY
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aY:
	gD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gD {
		goto aZ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gE
	if gE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gF {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gF + 1
cU:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gG
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	cO = m.Env.PyObject_VectorcallMethod(m, kJ, b+72, int32(-2147483647), gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	gH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gH {
		goto M
	}
	cP = gH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		gJ = cP
		goto cV
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gI {
		goto M
	}
	gJ = gI
cV:
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	if gK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cQ
	if cO == cQ {
		g7 = cQ
		g8 = al
		goto ae
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a3
	cV = cO
	cW = d
	cX = c
	cY = b
	cZ = a3
	c0 = a3
	c1 = a3
	c2 = a3
	goto R
cO:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto a0
	}
	kC = m.G22
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, gi, kD)
	a = m.M
	if kE != 0 {
		goto cW
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gj
	bH = d
	bI = c
	bJ = j
	bK = gj
	bL = al
	goto D
a0:
	cM = Fn10793(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cM
	if cM == 0 {
		bA = d
		bB = c
		bC = j
		bD = al
		goto C
	}
	T = cM
	goto cQ
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cR:
	by = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gk {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gk + 1
cX:
	gl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gl {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gl + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	gm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a1:
	a2 = by
	am = cN
	gp = b + 72
	gq = 1
	goto cS
bq:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto cZ
	}
	kM = m.G22
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, gO, kN)
	a = m.M
	if kO == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	gP = Fn10793(m, cR)
	a = m.M
	if gP == 0 {
		goto ac
	}
	D = gP
	goto ab
br:
	kS = m.Env.PyObject_GetAttr(m, D, gQ)
	a = m.M
	E = kS
	goto bs
bv:
	bE = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	cT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gU {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gU + 1
c0:
	gV = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gV {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gV + 1
c1:
	gW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	a5 = cT
	gY = bE
	gZ = b + 72
	g0 = 1
	goto bw
}
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i6, b, ec, i7, bY, ed, cX, ee, cY, ef, cZ, i8, i9, c0, eg, c1 int32
	var eh, bZ, ja, jb, jc, c2, jd, je, ei, c3, c4, ej, jf, ek, el, c5 int32
	var a7, a8, jg, jh, ji, jj, em, r, g, aq, d, a9, en, b0, jk, jl int32
	var B, eo, ep, c6, ba, eq, jm, jn, er, es, b1, bB, et, eu, ev, ew int32
	var ex, ey, b2, jo, ez, ae, c7, T, eA, eB, eC, s, t, jp, jq, eD int32
	var bb, jr, c8, eE, c9, eF, da, eG, js, db, dc, eH, eI, jt, ju, jv int32
	var dd, eJ, eK, eL, eM, eN, eO, jw, eP, jx, eQ, jy, jz, af, bC, eR int32
	var eS, ag, Y, jA, eT, eU, ah, e, eV, eW, eX, eY, jB, eZ, jC, e0 int32
	var jD, jE, ar, e1, e2, e3, e4, de, b3, n, e5, e6, e7, jF, e8, jG int32
	var df, u, v, c, e9, jH, dg, fa, jI, C, dh, fb, jJ, f, fc, fd int32
	var fe, ff, fg, jK, jL, fh, jM, fi, jN, jO, as, fj, fk, di, fl, fm int32
	var dj, jP, b4, jQ, jR, jS, fn, jT, fo, fp, jU, jV, jW, jX, fq, fr int32
	var jY, fs, ft, jZ, fu, j0, fv, j1, fw, j2, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, dk, kc, fx, kd, fy, fz, fA, ke, fB, fC, kf, fD, kg int32
	var fE, fF, kh, ki, fG, kj, fH, fI, bD, bc, kk, kl, fJ, fK, km, fL int32
	var kn, fM, ko, fN, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, U int32
	var b5, kA, fO, b6, fP, kB, dl, kC, kD, kE, dm, b7, dn, fQ, fR, fS int32
	var fT, kF, fU, kG, fV, kH, kI, D, kJ, kK, fW, fX, b8, Z, fY, fZ int32
	var aa, do, kL, kM, kN, kO, kP, dp, kQ, kR, kS, kT, kU, kV, f0, bd int32
	var kW, f1, kX, kY, f2, kZ, k0, k1, k2, f3, b9, f4, f5, f6, f7, f8 int32
	var f9, be, bf, ga, gb, bg, dq, gc, gd, o, w, k3, k4, ge, gf, gg int32
	var k5, k6, k7, k8, gh, k9, gi, la, lb, E, gj, lc, ld, le, lf, gk int32
	var gl, ca, gm, gn, gp, dr, h, x, gq, gr, gs, lg, gt, lh, gu, y int32
	var z, li, ds, gv, lj, ab, dt, gw, lk, p, gx, gy, gz, gA, ll, gB int32
	var lm, gC, ln, lo, at, gD, gE, du, gF, gG, lp, lq, gH, cb, gI, lr int32
	var gJ, ls, lt, lu, dv, cc, gK, gL, gM, lv, gN, gO, lw, gP, lx, gQ int32
	var ly, lz, ac, lA, lB, gR, gS, ai, gT, gU, au, dw, lC, lD, lE, lF int32
	var lG, dx, lH, cd, gV, gW, gX, gY, gZ, g0, dy, dz, g1, lI, lJ, g2 int32
	var g3, lK, lL, lM, lN, g4, lO, g5, lP, lQ, j, aj, g6, k, lR, lS int32
	var lT, lU, lV, dA, lW, lX, lY, lZ, l4, l5, g7, bh, l6, g8, l7, g9 int32
	var l8, l9, ha, ma, mb, mc, md, hb, hc, hd, he, hf, hg, dB, ak, al int32
	var am, an, ao, bi, hh, hi, hj, hk, hl, hm, bE, bF, bG, bH, bI, hn int32
	var ce, cf, cg, ch, bJ, bK, bL, bM, bN, dC, ho, hp, hq, hr, bO, bP int32
	var dD, i, hs, me, mf, ht, hu, ci, hv, mg, hw, dE, hx, hy, bQ, mh int32
	var mi, mj, mk, dF, hz, hA, ml, mm, mn, cj, hB, dG, hC, hD, hE, dH int32
	var bR, bS, hF, hG, A, hH, hI, mo, dI, ap, bT, hJ, mp, mq, hK, hL int32
	var hM, hN, hO, l, V, hP, hQ, hR, hS, mr, hT, ms, hU, mt, mu, av int32
	var hV, hW, hX, hY, mv, hZ, mw, h0, mx, my, W, dJ, h1, h2, h3, h4 int32
	var mz, mA, mB, mC, X, h5, h6, mD, h7, mE, h8, mF, mG, F, h9, ia int32
	var ib, mH, mI, mJ, mK, ic, id, ie, ig, ih, mL, dK, dL, ii, ij, ik int32
	var ck, il, im, in, dM, mM, io, ip, mN, mO, mP, cl, iq, dN, dO, dP int32
	var cm, cn, co, cp, bj, bk, bl, bm, bn, bo, ir, is, aw, cq, cr, cs int32
	var ct, it, iu, iv, bU, G, H, I, q, J, K, L, N, O, P, Q int32
	var R, S, iw, ix, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, iy, iz, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, iA, iB, iC, iD, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, cu, cv, cw, cx, cy, cz, cA, cB, cC, iE int32
	var iF, cD, cE, cF, cG, cH, cI, cJ, aR, iG, iH, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, iI, d2, d3, d4, d5, d6, d7, d8, d9, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, iJ, iK, a1, ad, a2, a3, a4, a5, a6, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, iT, iU, cS, iV, iW, cT, iX, iY, bV, cU int32
	var mQ, mR, mS, cV, iZ, i0, cW, i1, i2, i3, bW, bX int32
	var mT int64
	var mU, mV, i4, ea, mW, i5, eb, mX float64
	_, _, _, _, _, _, _ = jc, ka, kx, mk, mn, mP, mS
	i6 = m.G0
	b = i6 - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ec = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i7
	mT = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[665])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mT
	if l3 == 0 {
		goto ae
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY < 0 {
		goto m
	}
	if bY == 0 {
		goto ae
	}
	ed = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto af
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ + 59563
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ + 27635
	ja = m.G15
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, bZ+124861, b+80)
	a = m.M
n:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cW == 0 {
		goto y
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < i1 {
		goto y
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = i2
	if i2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
y:
	i3 = m.G1
	Fn10905(m, i3+59523, 179, i3+2645)
	a = m.M
	bW = b
	bX = 0
o:
	m.G0 = bW + 176
	return bX
m:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cV == 0 {
		goto n
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iZ {
		goto n
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = i0
	if i0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	goto n
g:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU + 59563
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cU + 27635
	mQ = m.G15
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, cU+124861, b+112)
	a = m.M
	goto m
bc:
	bV = a7 + 2
	goto g
bd:
	bV = a7 + 3
	goto g
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aq = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto be
	}
	a9 = 0
	aS = a9
	aT = b
	aU = a9
	aV = a9
	aW = a9
	aX = aq
	aY = 180
	aZ = a9
	a0 = a9
e:
	iI = m.G1
	Fn10905(m, iI+59523, aY, iI+2645)
	a = m.M
	d2 = aS
	d3 = aT
	d4 = aU
	d5 = aV
	d6 = aW
	d7 = aX
	d8 = aZ
	d9 = a0
bf:
	if d5 == 0 {
		a1 = d2
		ad = d3
		a2 = d4
		a3 = d6
		a4 = d7
		a5 = d8
		a6 = d9
		goto z
	}
	cK = d2
	cL = d3
	cM = d4
	cN = d5
	cO = d6
	cP = d7
	cQ = d8
	cR = d9
bg:
	iJ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < iJ {
		a1 = cK
		ad = cL
		a2 = cM
		a3 = cO
		a4 = cP
		a5 = cQ
		a6 = cR
		goto z
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = iK
	if iK != 0 {
		a1 = cK
		ad = cL
		a2 = cM
		a3 = cO
		a4 = cP
		a5 = cQ
		a6 = cR
		goto z
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	a1 = cK
	ad = cL
	a2 = cM
	a3 = cO
	a4 = cP
	a5 = cQ
	a6 = cR
z:
	if a6 == 0 {
		goto A
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iL {
		goto A
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iM
	if iM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
A:
	if a3 == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iN {
		goto B
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iO
	if iO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	if a5 == 0 {
		goto C
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iP {
		goto C
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iQ
	if iQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	if a1 == 0 {
		goto D
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iR {
		goto D
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iS
	if iS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
D:
	if a2 == 0 {
		goto E
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iT {
		goto E
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iU
	if iU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	cS = *(*int32)(unsafe.Add(a, uint32(ad)+152))
	if cS == 0 {
		goto F
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iV {
		goto F
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = iW
	if iW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
F:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)+156))
	if cT == 0 {
		bW = ad
		bX = a4
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iX {
		bW = ad
		bX = a4
		goto o
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iY
	if iY != 0 {
		bW = ad
		bX = a4
		goto o
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bW = ad
	bX = a4
	goto o
ag:
	ei = (2 - l2) & 3
	if ei == 0 {
		c5 = l2
		goto bh
	}
	c3 = l2
	c4 = b + 152 + l2<<2
	ej = ei
bi:
	jf = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jf == 0 {
		bV = c3
		goto g
	}
	ek = c3 + 1
	el = ej + -1
	if el != 0 {
		c3 = ek
		c4 = c4 + 4
		ej = el
		goto bi
	}
	c5 = ek
bh:
	if uint32(l2+1) < 3 {
		goto p
	}
	a7 = c5
	a8 = b + 152 + c5<<2
bj:
	jg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if jg == 0 {
		bV = a7
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	if jh != 0 {
		goto bk
	}
	bV = a7 + 1
	goto g
a9:
	c2 = 0
	jd = m.G1
	je = Fn10971(m, l3, ed, b+136, c2, b+152, l2, bY, jd+59563, c2)
	a = m.M
	if je < c2 {
		goto m
	}
	goto ag
ae:
	if l2 != 2 {
		goto bb
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eg + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eh {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eh + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c1
	goto p
af:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ef {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ef + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cY
	cZ = 0
	i8 = m.G1
	i9 = Fn10971(m, l3, ed, b+136, cZ, b+152, l2, bY, i8+59563, cZ)
	a = m.M
	if i9 < cZ {
		goto m
	}
	if 1 < uint32(l2) {
		goto p
	}
	goto ag
ba:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ee {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ee + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	goto af
bk:
	ji = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	if ji == 0 {
		goto bc
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	if jj == 0 {
		goto bd
	}
	em = a7 + 4
	if em != 2 {
		a7 = em
		a8 = a8 + 16
		goto bj
	}
	goto p
be:
	en = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < en {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = en + 1
bp:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	B = m.Env.PyObject_VectorcallMethod(m, jl, b+136, int32(-2147483647), b0)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	c6 = 180
	if B != 0 {
		goto bq
	}
	ba = 0
	et = ba
	eu = ba
	ev = ba
	ew = ba
	ex = ba
	ey = ba
br:
	b2 = 0
	G = et
	H = eu
	I = ev
	q = d
	J = ew
	K = c6
	L = ex
	N = ey
	O = b0
	P = b2
	Q = b2
	R = b2
	S = b2
b:
	iw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iw {
		goto ai
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ix
	if ix != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	dQ = G
	dR = H
	dS = I
	dT = O
	dU = J
	dV = K
	dW = L
	dX = N
	dY = P
	dZ = Q
	d0 = R
	d1 = S
bs:
	if dS == 0 {
		ax = dQ
		ay = dR
		az = dT
		aA = dU
		aB = dV
		aC = dW
		aD = dX
		aE = dY
		aF = dZ
		aG = d0
		aH = d1
		goto G
	}
	bp = dQ
	bq = dR
	br = dS
	bs = dT
	bt = dU
	bu = dV
	bv = dW
	bw = dX
	bx = dY
	by = dZ
	bz = d0
	bA = d1
H:
	iy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iy {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		aC = bv
		aD = bw
		aE = bx
		aF = by
		aG = bz
		aH = bA
		goto G
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iz
	if iz != 0 {
		ax = bp
		ay = bq
		az = bs
		aA = bt
		aB = bu
		aC = bv
		aD = bw
		aE = bx
		aF = by
		aG = bz
		aH = bA
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ax = bp
	ay = bq
	az = bs
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
	aF = by
	aG = bz
	aH = bA
G:
	if aE == 0 {
		goto I
	}
	iA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iA {
		goto I
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iB
	if iB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	if aF == 0 {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iC {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iD
	if iD != 0 {
		aI = ax
		aJ = ay
		aK = az
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aG
		aQ = aH
		goto h
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aI = ax
	aJ = ay
	aK = az
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aG
	aQ = aH
h:
	if aP == 0 {
		cD = aI
		cE = aJ
		cF = aK
		cG = aL
		cH = aM
		cI = aN
		cJ = aO
		aR = aQ
		goto J
	}
	cu = aI
	cv = aJ
	cw = aK
	cx = aL
	cy = aM
	cz = aN
	cA = aO
	cB = aP
	cC = aQ
bt:
	iE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iE {
		cD = cu
		cE = cv
		cF = cw
		cG = cx
		cH = cy
		cI = cz
		cJ = cA
		aR = cC
		goto J
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iF
	if iF != 0 {
		cD = cu
		cE = cv
		cF = cw
		cG = cx
		cH = cy
		cI = cz
		cJ = cA
		aR = cC
		goto J
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	cD = cu
	cE = cv
	cF = cw
	cG = cx
	cH = cy
	cI = cz
	cJ = cA
	aR = cC
J:
	if aR == 0 {
		goto K
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iG {
		goto K
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iH
	if iH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
K:
	aS = cD
	aT = b
	aU = cE
	aV = cF
	aW = cG
	aX = aq
	aY = cH
	aZ = cI
	a0 = cJ
	goto e
aj:
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto ak
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	eC = 0
	s = eC
	t = eC
al:
	if c7 != 0 {
		goto bu
	}
	jp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jq = m.G14
	eD = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if jp != jq {
		goto bv
	}
	if eD <= bb {
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jr+bb<<2)))
	eE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if eE < 1073741824 {
		da = c8
		eG = eE
		goto am
	}
	db = bb
	dc = c8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db + 1
	i = dc
bw:
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	me = m.G13
	if hs == me {
		goto bx
	}
	mf = m.G14
	if hs != mf {
		goto by
	}
	ht = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ht != 2 {
		bQ = ht
		goto ao
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hv {
		hw = hu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hv + 1
	mg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hw = mg
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hx <= 1073741823 {
		hD = hx
		hE = ci
		dH = dE
		goto ap
	}
	bR = ci
	bS = dE
aq:
	hF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hF {
		l = bR
		V = bS
		goto r
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	if hG == 0 {
		hM = i
		hN = bR
		hO = bS
		goto ar
	}
	l = bR
	V = bS
r:
	if t == 0 {
		goto L
	}
	hP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hP {
		goto L
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hQ
	if hQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if s == 0 {
		goto M
	}
	hR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hR {
		goto M
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hS
	if hS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	mr = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[667])))
	ms = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hU == 0 {
		goto bA
	}
	mt = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, r, hT)
	a = m.M
	av = mt
bB:
	if av == 0 {
		goto as
	}
	hV = 0
	hW = m.Env.PySequence_Contains(m, av, l)
	a = m.M
	if hW < hV {
		dK = av
		dL = hV
		goto N
	}
	hX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hX {
		goto at
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hY
	if hY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	if hW == 1 {
		goto au
	}
	mv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[668])))
	mw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if h0 == 0 {
		goto bC
	}
	mx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, r, hZ)
	a = m.M
	W = mx
bD:
	dJ = 0
	if W != 0 {
		goto bE
	}
	ii = 0
	ij = dJ
bF:
	ik = 0
	bj = V
	bk = l
	bl = ii
	bm = ik
	bn = ik
	bo = ij
O:
	ir = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ir {
		aw = bj
		cq = bl
		cr = bm
		cs = bn
		ct = bo
		goto P
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = is
	if is != 0 {
		aw = bj
		cq = bl
		cr = bm
		cs = bn
		ct = bo
		goto P
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	aw = bj
	cq = bl
	cr = bm
	cs = bn
	ct = bo
P:
	it = 0
	if aw == it {
		goto Q
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iu {
		goto Q
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iv
	if iv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	bU = 0
	G = bU
	H = bU
	I = cq
	q = d
	J = bU
	K = c6
	L = bU
	N = bU
	O = it
	P = T
	Q = cr
	R = cs
	S = ct
	goto b
bG:
	jo = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jo)+112))
	if ez != 0 {
		c7 = ez
		T = b1
		goto aj
	}
	ae = 0
	G = ae
	H = ae
	I = B
	q = d
	J = ae
	K = c6
	L = ae
	N = ae
	O = b0
	P = b1
	Q = ae
	R = ae
	S = ae
	goto b
bq:
	eq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	jm = m.G14
	if eq == jm {
		goto bH
	}
	jn = m.G13
	if eq != jn {
		goto bI
	}
bH:
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = er + 1
bJ:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	c7 = es
	T = B
	goto aj
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	b1 = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if b1 != 0 {
		goto bG
	}
	bB = 0
	et = bB
	eu = bB
	ev = B
	ew = bB
	ex = bB
	ey = bB
	goto br
R:
	if t == 0 {
		aw = s
		cq = cm
		cr = cn
		cs = co
		ct = cp
		goto P
	}
	bj = s
	bk = t
	bl = cm
	bm = cn
	bn = co
	bo = cp
	goto O
S:
	cm = 0
	cn = dN
	co = dO
	cp = dP
	goto R
s:
	iq = 0
	cm = i
	cn = iq
	co = iq
	cp = cl
	goto R
av:
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dM = 0
	mM = Fn10990(m)
	a = m.M
	if mM == dM {
		goto bK
	}
	dN = ap
	dO = 0
	dP = dM
	goto S
as:
	ck = 0
	bj = V
	bk = l
	bl = ck
	bm = ck
	bn = ck
	bo = ck
	goto O
bL:
	ii = dK
	ij = dL
	goto bF
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eJ {
		goto ax
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eK
	if eK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if t == 0 {
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eL {
		goto T
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eM
	if eM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	if s == 0 {
		goto U
	}
	eN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eN {
		goto U
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eO
	if eO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	jw = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[669])))
	jx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if eQ == 0 {
		goto bM
	}
	jy = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, g, eP)
	a = m.M
	af = jy
bN:
	if af != 0 {
		goto bO
	}
	bC = 0
	aS = bC
	aT = b
	aU = bC
	aV = d
	aW = bC
	aX = aq
	aY = 181
	aZ = bC
	a0 = bC
	goto e
bu:
	eH = m.T0[c7].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if eH != 0 {
		i = eH
		goto bw
	}
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI == 0 {
		goto q
	}
	jt = m.G25
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	jv = Fn10997(m, eI, ju)
	a = m.M
	if jv != 0 {
		goto bP
	}
	dd = 0
	dN = dd
	dO = dd
	dP = dd
	goto S
am:
	*(*int32)(unsafe.Add(a, uint32(da))) = eG + 1
	js = *(*int32)(unsafe.Add(a, uint32(b)+168))
	db = js
	dc = da
	goto an
bv:
	if eD <= bb {
		goto q
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(T+16+bb<<2)))
	eF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < eF {
		db = bb
		dc = c9
		goto an
	}
	da = c9
	eG = eF
	goto am
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bM:
	jz = m.Env.PyObject_GetAttr(m, g, eP)
	a = m.M
	af = jz
	goto bN
bO:
	eR = 181
	eS = 0
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		Y = 0
		G = Y
		H = Y
		I = Y
		q = af
		J = eS
		K = eR
		L = Y
		N = Y
		O = d
		P = Y
		Q = Y
		R = Y
		S = Y
		goto b
	}
	jA = m.Env.PyDict_Pop(m, d, af, b+136)
	a = m.M
	if jA != 0 {
		goto bQ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eT + 1
bR:
	e = ag
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto ay
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eW
	if eW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	jB = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[670])))
	jC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(jC)+72))
	if e0 == 0 {
		goto bT
	}
	jD = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, g, eZ)
	a = m.M
	ar = jD
bU:
	if ar != 0 {
		goto bV
	}
	bO = 0
	bP = 183
t:
	dD = 0
	aS = dD
	aT = b
	aU = bO
	aV = d
	aW = dD
	aX = aq
	aY = bP
	aZ = dD
	a0 = e
	goto e
bQ:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eU != 0 {
		e = eU
		goto bS
	}
	ah = 0
	G = ah
	H = ah
	I = ah
	q = af
	J = eS
	K = eR
	L = ah
	N = ah
	O = d
	P = ag
	Q = ah
	R = ah
	S = ah
	goto b
bT:
	jE = m.Env.PyObject_GetAttr(m, g, eZ)
	a = m.M
	ar = jE
	goto bU
bV:
	e1 = 0
	e2 = m.Env.PyDict_Contains(m, d, ar)
	a = m.M
	if e1 <= e2 {
		goto bW
	}
	ak = ar
	al = 183
	am = e
	an = e1
	ao = 0
d:
	bi = 0
	bp = bi
	bq = bi
	br = ak
	bs = d
	bt = bi
	bu = al
	bv = bi
	bw = am
	bx = an
	by = bi
	bz = bi
	bA = ao
	goto H
aA:
	hr = 0
	aS = hr
	aT = b
	aU = ho
	aV = d
	aW = hp
	aX = aq
	aY = hq
	aZ = hr
	a0 = e
	goto e
i:
	dC = 0
	bp = bJ
	bq = bK
	br = d
	bs = d
	bt = bL
	bu = bM
	bv = n
	bw = e
	bx = bN
	by = dC
	bz = dC
	bA = dC
	goto H
V:
	bJ = C
	bK = f
	bL = c
	bM = 191
	bN = 0
	goto i
u:
	aI = ce
	aJ = cf
	aK = d
	aL = h
	aM = cg
	aN = x
	aO = e
	aP = d
	aQ = ch
	goto h
aB:
	ce = ab
	cf = p
	cg = 201
	ch = hn
	goto u
j:
	cK = bE
	cL = b
	cM = bG
	cN = d
	cO = bH
	cP = bF
	cQ = bI
	cR = e
	goto bg
aC:
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	bE = hh
	bF = hi
	bG = hj
	bH = hk
	bI = hl
	goto j
bW:
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aD:
	if e2 != 1 {
		goto bX
	}
	de = 0
	b3 = m.Env.PyList_New(m, de)
	a = m.M
	if b3 != 0 {
		goto bY
	}
	bO = de
	bP = 184
	goto t
bX:
	k8 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[671])))
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if gi == 0 {
		goto bZ
	}
	la = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, g, gh)
	a = m.M
	E = la
b0:
	gj = 0
	if E != 0 {
		goto b1
	}
	bO = gj
	bP = 196
	goto t
bY:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ho = de
		hp = b3
		hq = 186
		goto aA
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e5
	e6 = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e7 {
		e8 = e6
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e7 + 1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e8 = jF
b2:
	jG = m.Env.PyDict_Size(m, d)
	a = m.M
	if e8 == jG {
		goto b3
	}
	ge = 0
	gf = e5
	gg = b3
b4:
	k5 = m.G1
	k6 = m.G6
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	m.Env.PyErr_SetString(m, k7, k5+48711)
	a = m.M
	bJ = ge
	bK = gf
	bL = gg
	bM = 187
	bN = 0
	goto i
b3:
	df = 0
	u = df
	v = df
	c = b3
	e9 = df
b5:
	jH = m.Env.PyDict_Next(m, d, b+168, b+136, b+172)
	a = m.M
	if jH == 0 {
		goto b6
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fa = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < fa {
		C = dg
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = fa + 1
	jI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	C = jI
b7:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fb = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fb {
		f = dh
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fb + 1
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	f = jJ
b8:
	if u == 0 {
		goto W
	}
	fc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fc {
		goto W
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fd
	if fd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto X
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	if e9 == 0 {
		goto b9
	}
	fg = 0
	jK = m.Env.PyDict_SetItem(m, n, C, f)
	a = m.M
	if jK < fg {
		goto ca
	}
	o = c
	w = 1
a:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	k4 = m.Env.PyDict_Size(m, d)
	a = m.M
	if k3 == k4 {
		u = C
		v = f
		c = o
		e9 = w
		goto b5
	}
	ge = C
	gf = f
	gg = o
	goto b4
v:
	dq = 1
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if gc <= 1073741823 {
		goto cb
	}
	o = bg
	w = dq
	goto a
aE:
	bJ = C
	bK = f
	bL = c
	bM = 194
	bN = gb
	goto i
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fS {
		goto aF
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fT
	if fT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	kF = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[672])))
	kG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kG)+72))
	if fV == 0 {
		goto cc
	}
	kH = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, g, fU)
	a = m.M
	D = kH
cd:
	if D != 0 {
		goto ce
	}
	aS = u
	aT = b
	aU = v
	aV = d
	aW = c
	aX = aq
	aY = 195
	aZ = n
	a0 = e
	goto e
b9:
	jL = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[670])))
	jM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fi == 0 {
		goto cf
	}
	jN = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, g, fh)
	a = m.M
	as = jN
cg:
	if as != 0 {
		goto ch
	}
	bJ = C
	bK = f
	bL = c
	bM = 190
	bN = 0
	goto i
ca:
	bJ = C
	bK = f
	bL = c
	bM = 189
	bN = fg
	goto i
cf:
	jO = m.Env.PyObject_GetAttr(m, g, fh)
	a = m.M
	as = jO
	goto cg
ch:
	fj = 0
	fk = Fn10989(m, C, as)
	a = m.M
	if !(fj <= fk) {
		di = 0
		G = C
		H = f
		I = d
		q = as
		J = c
		K = 190
		L = n
		N = e
		O = d
		P = di
		Q = fj
		R = di
		S = di
		goto b
	}
	fl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aG:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fk == 0 {
		goto ci
	}
	jP = m.G10
	if dj != jP {
		goto cj
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jQ = m.G10
	if b4 != jQ {
		goto ck
	}
	mU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	mV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jR = m.Env.PyFloat_FromDouble(m, base.F64_add(mU, mV))
	a = m.M
	U = jR
c:
	if U != 0 {
		bg = U
		goto v
	}
cl:
	b5 = 0
	dQ = C
	dR = f
	dS = d
	dT = d
	dU = c
	dV = 191
	dW = n
	dX = e
	dY = b5
	dZ = b5
	d0 = b5
	d1 = b5
	goto bs
ci:
	kA = m.G14
	if dj != kA {
		goto cm
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fO <= b6 {
		goto aH
	}
	if b6 <= fO>>1 {
		goto aH
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fP {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fP + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b6 + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kB+b6<<2))) = f
	o = c
	w = 0
	goto a
co:
	kz = m.Env.PyLong_FromSsize_t(m, fB+fy)
	a = m.M
	U = kz
	goto c
cp:
	ky = m.Env.PyNumber_InPlaceAdd(m, c, f)
	a = m.M
	U = ky
	goto c
Y:
	fJ = *(*int32)(unsafe.Add(a, uint32(dk)+48))
	if fJ == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == 0 {
		goto w
	}
	km = m.G33
	fL = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if km != fL {
		U = fL
		goto c
	}
	kn = m.G33
	fM = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < fM {
		goto w
	}
	ko = m.G33
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = fN
	if fN != 0 {
		goto w
	}
	kp = m.G33
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 15659
	kq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kr
	ku = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 136
	kv = m.G15
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+125165, b+64)
	a = m.M
	goto cl
Z:
	mX = *(*float64)(unsafe.Add(a, uint32(f)+8))
	kl = m.Env.PyFloat_FromDouble(m, base.F64_add(eb, mX))
	a = m.M
	U = kl
	goto c
cq:
	eb = base.F64_convert_i32_s(fH)
	goto Z
cr:
	i5 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(i5, float64(-1)) != 0 {
		eb = i5
		goto Z
	}
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto V
	}
	eb = float64(-1)
	goto Z
k:
	*(*int32)(unsafe.Add(a, uint32(bc))) = bD + 1
	bg = bc
	goto v
cj:
	kb = m.G26
	if dj != kb {
		goto cp
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kc = m.G26
	if dk != kc {
		goto cs
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fx) {
		goto ct
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fy = kd * (1 - fx&3)
	if fy != 0 {
		goto cu
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if fz < 1073741824 {
		bD = fz
		bc = f
		goto k
	}
	bg = f
	goto v
ck:
	jS = m.G26
	if b4 != jS {
		goto cv
	}
	fn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fn) {
		goto cw
	}
	jT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fo = jT * (1 - fn&3)
	if fo != 0 {
		goto cx
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)))
	if fp < 1073741824 {
		bD = fp
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cv:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+87)))
	if jW&1 == 0 {
		goto aa
	}
	jX = m.G10
	fq = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if fq == 0 {
		goto aa
	}
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	if fr == 0 {
		goto aa
	}
	jY = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	U = jY
	goto c
ab:
	mW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jV = m.Env.PyFloat_FromDouble(m, base.F64_add(ea, mW))
	a = m.M
	U = jV
	goto c
cx:
	ea = base.F64_convert_i32_s(fo)
	goto ab
cw:
	i4 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(i4, float64(-1)) != 0 {
		ea = i4
		goto ab
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		ea = float64(-1)
		goto ab
	}
	goto V
aa:
	fs = *(*int32)(unsafe.Add(a, uint32(b4)+48))
	if fs == 0 {
		goto x
	}
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft == 0 {
		goto x
	}
	jZ = m.G33
	fu = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if jZ != fu {
		U = fu
		goto c
	}
	j0 = m.G33
	fv = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < fv {
		goto x
	}
	j1 = m.G33
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = fw
	if fw != 0 {
		goto x
	}
	j2 = m.G33
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 15659
	j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j4
	j7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 136
	j8 = m.G15
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_Format(m, j9, j7+125165, b+48)
	a = m.M
	goto V
cs:
	ki = m.G10
	if dk != ki {
		goto Y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fG) {
		goto cr
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = kj * (1 - fG&3)
	if fH != 0 {
		goto cq
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= fI {
		bg = f
		goto v
	}
	bD = fI
	bc = f
	goto k
aI:
	kg = m.G26
	fE = *(*int32)(unsafe.Add(a, uint32(kg)+48))
	if fE == 0 {
		goto Y
	}
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if fF == 0 {
		goto Y
	}
	kh = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	U = kh
	goto c
ct:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if kf&1 == 0 {
		goto aI
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD < 1073741824 {
		bD = fD
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cu:
	fA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fA) {
		goto aI
	}
	ke = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fB = ke * (1 - fA&3)
	if fB != 0 {
		goto co
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if fC < 1073741824 {
		bD = fC
		bc = c
		goto k
	}
	o = c
	w = 1
	goto a
cm:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	dm = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, kE, b+136, int32(-2147483646), dm)
	a = m.M
	if b7 == dm {
		gb = dm
		goto aE
	}
	dn = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fQ {
		o = c
		w = dn
		goto a
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fR
	if fR != 0 {
		o = c
		w = dn
		goto a
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	o = c
	w = dn
	goto a
aH:
	dl = 0
	kC = m.Env.PyList_Append(m, c, f)
	a = m.M
	if dl <= kC {
		o = c
		w = dl
		goto a
	}
	gb = dl
	goto aE
cc:
	kI = m.Env.PyObject_GetAttr(m, g, fU)
	a = m.M
	D = kI
	goto cd
ce:
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = m.G13
	if kJ != kK {
		goto cy
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		Z = c
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
	Z = c
aJ:
	fY = 195
	fZ = 0
	aa = m.Env.PyDict_Copy(m, n)
	a = m.M
	if aa != 0 {
		goto cz
	}
	do = 0
	G = u
	H = v
	I = D
	q = Z
	J = c
	K = fY
	L = n
	N = e
	O = d
	P = do
	Q = fZ
	R = do
	S = do
	goto b
cy:
	fX = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if fX != 0 {
		Z = fX
		goto aJ
	}
	b8 = 0
	bp = u
	bq = v
	br = D
	bs = d
	bt = c
	bu = 195
	bv = n
	bw = e
	bx = b8
	by = b8
	bz = b8
	bA = b8
	goto H
cz:
	kL = m.G5
	if e != kL {
		goto cA
	}
	kM = m.G1
	kN = m.G15
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	m.Env.PyErr_SetString(m, kO, kM+62604)
	a = m.M
	kP = m.G5
	be = kP
	bf = fZ
l:
	ga = 0
	G = u
	H = v
	I = D
	q = Z
	J = c
	K = fY
	L = n
	N = be
	O = d
	P = aa
	Q = bf
	R = ga
	S = ga
	goto b
cA:
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(dp)+84))
	kR = m.G35
	if dp == kR {
		goto aK
	}
	if kQ&536870912 != 0 {
		goto aK
	}
	kS = m.G35
	kT = m.Env.PyType_IsSubtype(m, dp, kS)
	a = m.M
	if kT == 0 {
		goto cB
	}
aK:
	kU = Fn11012(m, aa, e)
	a = m.M
	f0 = kU
cC:
	bd = 0
	if f0 < bd {
		be = e
		bf = bd
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(kW)+64))
	if f1 == 0 {
		goto cD
	}
	kX = m.G1
	kY = m.Env.Py_EnterRecursiveCall(m, kX+12782)
	a = m.M
	if kY != 0 {
		be = e
		bf = bd
		goto l
	}
	f2 = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, D, Z, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f2 != 0 {
		b9 = f2
		goto aL
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		be = e
		bf = bd
		goto l
	}
	k0 = m.G1
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	m.Env.PyErr_SetString(m, k2, k0+51519)
	a = m.M
	be = e
	bf = bd
	goto l
cB:
	kV = Fn11013(m, aa, e)
	a = m.M
	f0 = kV
	goto cC
aL:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aM
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f6 {
		goto aN
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f7
	if f7 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aN:
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f8 {
		bE = u
		bF = b9
		bG = v
		bH = c
		bI = n
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f9
	if f9 == 0 {
		hh = u
		hi = b9
		hj = v
		hk = c
		hl = n
		hm = aa
		goto aC
	}
	bE = u
	bF = b9
	bG = v
	bH = c
	bI = n
	goto j
cD:
	f3 = m.Env.PyObject_Call(m, D, Z, aa)
	a = m.M
	if f3 == 0 {
		be = e
		bf = bd
		goto l
	}
	b9 = f3
	goto aL
cb:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	if gd != 0 {
		o = bg
		w = dq
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = bg
	w = dq
	goto a
bZ:
	lb = m.Env.PyObject_GetAttr(m, g, gh)
	a = m.M
	E = lb
	goto b0
b1:
	lc = m.G18
	if E == lc {
		goto aO
	}
	ld = m.G17
	if E == ld {
		goto aO
	}
	le = m.G5
	if E != le {
		goto cE
	}
aO:
	lf = m.G18
	gm = base.B2i32(E == lf)
cF:
	gn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gn {
		goto aP
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	if gp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	if gm == 0 {
		goto cG
	}
	dr = 0
	h = m.Env.PyList_New(m, dr)
	a = m.M
	if h != 0 {
		goto cH
	}
	bO = dr
	bP = 197
	goto t
cE:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cF
	}
	ca = 0
	aI = ca
	aJ = ca
	aK = d
	aL = ca
	aM = 196
	aN = ca
	aO = e
	aP = E
	aQ = gk
	goto h
cG:
	lN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[672])))
	lO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if g5 == 0 {
		goto cI
	}
	lP = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, g, g4)
	a = m.M
	j = lP
cJ:
	aj = 206
	if j == 0 {
		bO = gj
		bP = aj
		goto t
	}
	g6 = 0
	k = m.Env.PyDict_Copy(m, d)
	a = m.M
	if k != 0 {
		goto cK
	}
	ak = j
	al = aj
	am = e
	an = 0
	ao = g6
	goto d
cH:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		ho = dr
		hp = h
		hq = 198
		goto aA
	}
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	gr = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gs {
		gt = gr
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gs + 1
	lg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gt = lg
cL:
	lh = m.Env.PyDict_Size(m, d)
	a = m.M
	if gt != lh {
		g2 = 0
		g3 = gq
		goto aQ
	}
	gu = 0
	y = gu
	z = gu
cM:
	li = m.Env.PyDict_Next(m, d, b+164, b+136, b+172)
	a = m.M
	if li == 0 {
		goto cN
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+136))
	gv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gv {
		ab = ds
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gv + 1
	lj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ab = lj
cO:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gw = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gw {
		p = dt
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gw + 1
	lk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p = lk
cP:
	if y == 0 {
		goto ac
	}
	gx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gx {
		goto ac
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gy
	if gy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if z == 0 {
		goto ad
	}
	gz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gz {
		goto ad
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gA
	if gA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	ll = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[671])))
	lm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if gC == 0 {
		goto cQ
	}
	ln = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, g, gB)
	a = m.M
	at = ln
cR:
	if at != 0 {
		goto cS
	}
	ce = ab
	cf = p
	cg = 200
	ch = 0
	goto u
aQ:
	lK = m.G1
	lL = m.G6
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+48711)
	a = m.M
	ce = g2
	cf = g3
	cg = 199
	ch = 0
	goto u
cT:
	g2 = ab
	g3 = p
	goto aQ
f:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lJ = m.Env.PyDict_Size(m, d)
	a = m.M
	if lI == lJ {
		y = ab
		z = p
		goto cM
	}
	goto cT
cN:
	gN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gN {
		goto aR
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gO
	if gO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aR:
	lw = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[672])))
	lx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if gQ == 0 {
		goto cU
	}
	ly = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, g, gP)
	a = m.M
	ac = ly
cV:
	if ac != 0 {
		goto cW
	}
	aS = y
	aT = b
	aU = z
	aV = d
	aW = h
	aX = aq
	aY = 204
	aZ = x
	a0 = e
	goto e
cQ:
	lo = m.Env.PyObject_GetAttr(m, g, gB)
	a = m.M
	at = lo
	goto cR
cS:
	gD = 0
	gE = m.Env.PySequence_Contains(m, at, ab)
	a = m.M
	if !(gD <= gE) {
		du = 0
		G = ab
		H = p
		I = gD
		q = at
		J = h
		K = 200
		L = x
		N = e
		O = d
		P = du
		Q = du
		R = d
		S = du
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto aS
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	if gE != 1 {
		goto cX
	}
	lp = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lq = m.G14
	if lp != lq {
		goto cY
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= cb {
		goto aT
	}
	if cb <= gH>>1 {
		goto aT
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gI {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gI + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cb + 1
	lr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lr+cb<<2))) = p
	goto f
cX:
	gM = 0
	lv = m.Env.PyDict_SetItem(m, x, ab, p)
	a = m.M
	if gM <= lv {
		goto f
	}
	ce = ab
	cf = p
	cg = 203
	ch = gM
	goto u
cY:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	dv = 0
	cc = m.Env.PyObject_VectorcallMethod(m, lu, b+136, int32(-2147483646), dv)
	a = m.M
	if cc == dv {
		hn = dv
		goto aB
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gK {
		goto f
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gL
	if gL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto f
aT:
	gJ = 0
	ls = m.Env.PyList_Append(m, h, p)
	a = m.M
	if gJ <= ls {
		goto f
	}
	hn = gJ
	goto aB
cU:
	lz = m.Env.PyObject_GetAttr(m, g, gP)
	a = m.M
	ac = lz
	goto cV
cW:
	lA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lB = m.G13
	if lA != lB {
		goto c0
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gR {
		ai = h
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gR + 1
	ai = h
aU:
	gT = 204
	gU = 0
	au = m.Env.PyDict_Copy(m, x)
	a = m.M
	if au != 0 {
		goto c1
	}
	dw = 0
	G = y
	H = z
	I = gU
	q = ai
	J = h
	K = gT
	L = x
	N = e
	O = d
	P = dw
	Q = dw
	R = ac
	S = dw
	goto b
c0:
	gS = m.Env.PySequence_Tuple(m, h)
	a = m.M
	if gS != 0 {
		ai = gS
		goto aU
	}
	cu = y
	cv = z
	cw = d
	cx = h
	cy = 204
	cz = x
	cA = e
	cB = ac
	cC = 0
	goto bt
c1:
	lC = m.G5
	if e != lC {
		goto c2
	}
	lD = m.G1
	lE = m.G15
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+62604)
	a = m.M
	lG = m.G5
	dy = gU
	dz = lG
aV:
	g1 = 0
	G = y
	H = z
	I = dy
	q = ai
	J = h
	K = gT
	L = x
	N = dz
	O = d
	P = au
	Q = g1
	R = ac
	S = g1
	goto b
c2:
	dx = 0
	lH = Fn11014(m, au, e)
	a = m.M
	if lH < dx {
		dy = dx
		dz = e
		goto aV
	}
	cd = Fn10977(m, ac, ai, au)
	a = m.M
	if cd == 0 {
		dy = dx
		dz = e
		goto aV
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gV {
		goto aW
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW
	if gW != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	gX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gX {
		goto aX
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		bE = y
		bF = cd
		bG = z
		bH = h
		bI = x
		goto j
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		bE = y
		bF = cd
		bG = z
		bH = h
		bI = x
		goto j
	}
	hh = y
	hi = cd
	hj = z
	hk = h
	hl = x
	hm = au
	goto aC
cI:
	lQ = m.Env.PyObject_GetAttr(m, g, g4)
	a = m.M
	j = lQ
	goto cJ
cK:
	lR = m.G5
	if e == lR {
		lS = m.G1
		lT = m.G15
		lU = *(*int32)(unsafe.Add(a, uint32(lT)))
		m.Env.PyErr_SetString(m, lU, lS+62604)
		a = m.M
		lV = m.G5
		ak = j
		al = aj
		am = lV
		an = k
		ao = g6
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	lX = m.G35
	if dA == lX {
		goto aY
	}
	if lW&536870912 != 0 {
		goto aY
	}
	lY = m.G35
	lZ = m.Env.PyType_IsSubtype(m, dA, lY)
	a = m.M
	if lZ == 0 {
		goto c3
	}
aY:
	l4 = Fn11012(m, k, e)
	a = m.M
	g7 = l4
c4:
	bh = 0
	if g7 < bh {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	l6 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[674])))
	l7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l7)+64))
	if g9 == 0 {
		goto c5
	}
	l8 = m.G1
	l9 = m.Env.Py_EnterRecursiveCall(m, l8+12782)
	a = m.M
	if l9 != 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	ha = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, j, g8, k)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ha != 0 {
		hc = ha
		goto aZ
	}
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma != 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	mb = m.G1
	mc = m.G20
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	m.Env.PyErr_SetString(m, md, mb+51519)
	a = m.M
	ak = j
	al = aj
	am = e
	an = k
	ao = bh
	goto d
c3:
	l5 = Fn11013(m, k, e)
	a = m.M
	g7 = l5
	goto c4
aZ:
	hd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hd {
		goto a0
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = he
	if he != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	hf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hf {
		goto a1
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hg
	if hg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a1:
	dB = 0
	d2 = dB
	d3 = b
	d4 = 0
	d5 = d
	d6 = dB
	d7 = hc
	d8 = dB
	d9 = e
	goto bf
c5:
	hb = m.Env.PyObject_Call(m, j, g8, k)
	a = m.M
	if hb == 0 {
		ak = j
		al = aj
		am = e
		an = k
		ao = bh
		goto d
	}
	hc = hb
	goto aZ
ar:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	l = hN
	V = hO
	goto r
by:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto c6
	}
	cl = 0
	goto s
ap:
	*(*int32)(unsafe.Add(a, uint32(dH))) = hD + 1
	bR = hE
	bS = dH
	goto aq
c7:
	cj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hB + 1
c8:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741824 <= hC {
		bR = cj
		bS = dG
		goto aq
	}
	hD = hC
	hE = cj
	dH = dG
	goto ap
ao:
	if bQ < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mh = m.G1
	mi = m.G9
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_Format(m, mj, mh+124945, b)
	a = m.M
	cl = 0
	goto s
bx:
	hy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hy == 2 {
		goto c7
	}
	bQ = hy
	goto ao
c9:
	dF = 0
	if bQ < dF {
		cl = dF
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	hz = m.G1
	if bQ == 1 {
		goto da
	}
	hA = 27635
db:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hz + hA
	ml = m.G9
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, hz+53039, b+16)
	a = m.M
	cl = dF
	goto s
da:
	hA = 125320
	goto db
c6:
	hH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hH {
		goto a2
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	if hI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a2:
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	ap = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ap == 0 {
		il = 0
		goto av
	}
	bT = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bT == 0 {
		il = 1
		goto av
	}
	hJ = 0
	mp = m.T0[dI].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mq = Fn11000(m, mp)
	a = m.M
	if mq < hJ {
		cm = hJ
		cn = ap
		co = bT
		cp = A
		goto R
	}
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hK {
		l = ap
		V = bT
		goto r
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hL
	if hL != 0 {
		l = ap
		V = bT
		goto r
	}
	hM = A
	hN = ap
	hO = bT
	goto ar
bA:
	mu = m.Env.PyObject_GetAttr(m, r, hT)
	a = m.M
	av = mu
	goto bB
N:
	goto bL
au:
	mL = m.Env.PyDict_SetItem(m, d, l, V)
	a = m.M
	if mL == 0 {
		s = V
		t = l
		goto al
	}
	goto as
bC:
	my = m.Env.PyObject_GetAttr(m, r, hZ)
	a = m.M
	W = my
	goto bD
bE:
	h1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+52))
	h3 = *(*int32)(unsafe.Add(a, uint32(h1)+56))
	if h3 == 0 {
		goto a3
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	if h4 == 0 {
		goto a3
	}
	mz = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, W, l)
	a = m.M
	X = mz
a4:
	if X == 0 {
		dK = W
		dL = dJ
		goto N
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h5 {
		goto a5
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h6
	if h6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	mD = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[675])))
	mE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if h8 == 0 {
		goto dc
	}
	mF = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, X, h7)
	a = m.M
	F = mF
dd:
	if F != 0 {
		goto de
	}
	h9 = 0
	bj = V
	bk = l
	bl = h9
	bm = h9
	bn = X
	bo = dJ
	goto O
a3:
	if h2 == 0 {
		goto df
	}
	mA = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	if mA != 0 {
		mB = Fn10909(m, W, l)
		a = m.M
		X = mB
		goto a4
	}
df:
	mC = Fn10910(m, W, l)
	a = m.M
	X = mC
	goto a4
dc:
	mG = m.Env.PyObject_GetAttr(m, X, h7)
	a = m.M
	F = mG
	goto dd
de:
	ia = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	mH = m.G18
	if F == mH {
		goto a7
	}
	mI = m.G17
	if F == mI {
		goto a7
	}
	mJ = m.G5
	if F != mJ {
		goto dg
	}
a7:
	mK = m.G18
	ie = base.B2i32(F == mK)
dh:
	ig = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ig {
		goto a8
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ih
	if ih != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	if ie == 0 {
		s = V
		t = l
		goto al
	}
	goto au
dg:
	ic = 0
	id = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if id < ic {
		dK = F
		dL = ic
		goto N
	}
	ie = id
	goto dh
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	io = m.G1
	if ap != 0 {
		goto di
	}
	ip = 27635
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = io + ip
	mN = m.G9
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_Format(m, mO, io+53039, b+32)
	a = m.M
	dN = ap
	dO = 0
	dP = dM
	goto S
di:
	ip = 125320
	goto dj
}
