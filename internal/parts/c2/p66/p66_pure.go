//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p65"
	"unsafe"
)

func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, fJ, b, bZ, a2, a3, b0, a4, b1, a5, b2, fK, fL, b3, fM, au int32
	var b4, a6, b5, fN, b6, fO, b7, a7, fP, av, fQ, fR, fS, aw, b8, b9 int32
	var ax, ca, cb, ay, cc, a8, a9, ba, cd, fT, az, ce, bb, fU, cf, fV int32
	var cg, af, d, c, bc, ch, fW, bd, fX, ag, ci, O, fY, cj, ck, cl int32
	var fZ, f0, f1, aA, cm, cn, aB, co, cp, cq, cr, f2, f3, f4, cs, h int32
	var f5, f6, f7, f8, ct, cu, cv, cw, cx, cy, cz, f9, be, ga, ah, cA int32
	var cB, gb, gc, gd, cC, n, ge, gf, aC, bf, cD, cE, cF, cG, cH, ai int32
	var cI, cJ, cK, aD, aE, cL, cM, cN, cO, cP, cQ, cR, cS, gg, bg, gh int32
	var aj, cT, cU, gi, gj, gk, cV, bh, C, gl, cW, gm, cX, gn, gp, i int32
	var cY, cZ, c0, gq, gr, aF, bi, c1, c2, c3, c4, P, c5, ak, c6, c7 int32
	var D, c8, c9, da, db, al, gs, dc, gt, dd, gu, gv, de, df, dg, dh int32
	var di, dj, gw, bj, gx, am, dk, dl, gy, gz, gA, dm, j, gB, dn, gC int32
	var do, gD, gE, k, aG, dp, gF, gG, aH, aI, dq, dr, ds, dt, an, du int32
	var Q, dv, dw, E, dx, dy, dz, dA, dB, gH, dC, gI, dD, gJ, gK, dE int32
	var dF, dG, dH, aJ, bk, dI, bl, o, dJ, gL, dK, gM, dL, gN, gO, dM int32
	var bm, dN, dO, bn, aK, p, bo, bp, gP, dP, gQ, dQ, gR, gS, dR, dS int32
	var dT, dU, dV, dW, gT, bq, gU, ao, dX, dY, gV, gW, gX, dZ, br, bs int32
	var bt, d0, q, r, d1, e, gY, d2, gZ, g0, g1, bu, g2, g3, d3, d4 int32
	var g4, bv, F, bw, g5, d5, d6, d7, g6, g7, bx, by, d8, d9, g8, R int32
	var u, ea, G, eb, ec, ap, ed, s, t, g9, ha, bz, ee, ef, bA, eg int32
	var eh, ei, hb, hc, hd, aq, ej, ek, el, em, he, en, eo, ep, hf, hg int32
	var H, hh, eq, hi, hj, hk, hl, hm, v, er, es, bB, f, g, hn, ho int32
	var hp, bC, et, eu, ev, bD, ew, ex, ey, hq, hr, hs, ar, ez, eA, eB int32
	var eC, eD, eE, bE, ht, hu, eF, bF, eG, hv, eH, eI, eJ, eK, bG, eL int32
	var w, hw, bH, bI, hx, eM, eN, hy, bJ, eO, bK, eP, eQ, hz, bL, bM int32
	var aL, I, eR, eS, eT, eU, eV, hA, hB, aM, eW, eX, eY, eZ, x, hC int32
	var hD, e0, S, hE, bN, e1, bO, e2, bP, e3, hF, bQ, bR, e4, T, e5 int32
	var e6, e7, hG, hH, aN, e8, e9, fa, fb, bS, fc, bT, fd, fe, hI, hJ int32
	var hK, ff, bU, bV, bW, bX, bY, aO, fg, fh, fi, fj, fk, fl, fm, U int32
	var V, W, fn, l, y, z, A, B, fo, fp, J, fq, K, L, N, aP int32
	var aQ, aR, aS, fr, aT, aU, aV, aW, aX, fs, ft, X, Y, Z, aa, aY int32
	var fu, fv, fw, ab, ac, ad, ae, fx, fy, fz, fA, fB, fC, aZ, fD, fE int32
	var a0, fF, fG, a1, fH, fI, as int32
	var hL, hM int64
	_, _, _, _, _ = fS, fY, f1, g1, hk
	at = 0
	fJ = m.G0
	b = fJ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bZ = m.G1
	hL = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hM
	if l3 == at {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a2 < 0 {
		goto l
	}
	if a2 == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 93776
	fY = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aK
	}
	cj = O + 6718
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	if l2 < 1 {
		goto aM
	}
	ck = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if l2 < 1 {
		goto aO
	}
	cl = O + 27538
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, O+124398, b)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aA == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto n
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
n:
	cq = m.G1
	Fn433(m, cq+88388, 75, cq+2336)
	a = m.M
	as = 0
i:
	m.G0 = b + 160
	return as
o:
	if ad == 0 {
		goto p
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto p
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	if ae == 0 {
		goto q
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fz {
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fA
	if fA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
q:
	if ab == 0 {
		goto r
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto r
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aZ == 0 {
		goto s
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fD {
		goto s
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fE
	if fE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto t
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fF {
		goto t
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fG
	if fG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a1 == 0 {
		as = ac
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fH {
		as = ac
		goto i
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fI
	if fI != 0 {
		as = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	as = ac
	goto i
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aY == 0 {
		goto u
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fu {
		goto u
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fv
	if fv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
u:
	fw = m.G1
	Fn433(m, fw+88388, aa, fw+2336)
	a = m.M
	ab = X
	ac = 0
	ad = Y
	ae = Z
	goto o
K:
	fs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fs {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ft
	if ft != 0 {
		X = aT
		Y = aU
		Z = aV
		aa = aW
		goto e
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	X = aT
	Y = aU
	Z = aV
	aa = aW
	goto e
v:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fr == 0 {
		X = aP
		Y = aQ
		Z = aR
		aa = aS
		goto e
	}
	aT = aP
	aU = aQ
	aV = aR
	aW = aS
	aX = fr
	goto K
c:
	aP = 0
	aQ = K
	aR = L
	aS = N
	goto v
d:
	fq = 0
	K = fq
	L = fq
	N = J
	goto c
L:
	J = 76
	goto d
w:
	f5 = m.G18
	if h == f5 {
		goto M
	}
	f6 = m.G17
	if h == f6 {
		goto M
	}
	f7 = m.G5
	if h != f7 {
		goto aQ
	}
M:
	f8 = m.G18
	cv = base.B2i32(h == f8)
aR:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if cv != 0 {
		goto j
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	cz = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[2])))
	be = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[3])))
	ga = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f9, be, ga)
	a = m.M
	if ah == cy {
		goto aS
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		n = ah
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA + 1
	n = ah
O:
	ge = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gf = m.G12
	if ge == gf {
		goto aT
	}
	cH = b + 116
	ai = n
	cI = 0
	cJ = -2147483648
aU:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI
	aD = Fn443(m, ai, cH, cJ)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aE == cK {
		goto x
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto x
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
x:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
P:
	if aD != 0 {
		goto aV
	}
	K = cN
	L = 0
	N = 77
	goto c
aW:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto aX
	}
	f2 = m.G22
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cr, f3)
	a = m.M
	if f4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	cs = Fn450(m, bd)
	a = m.M
	if cs == 0 {
		goto L
	}
	h = cs
	goto w
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	ch = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[2])))
	bd = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[4])))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bd, fX)
	a = m.M
	if ag == bc {
		goto aW
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		h = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
	h = ag
	goto w
G:
	switch l2 + -1 {
	case 0:
		a8 = at
		a9 = 0
		goto Q
	case 1:
		cb = at
		goto R
	case 2:
		goto aY
	default:
		goto aJ
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b9
	if b9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto h
H:
	fK = m.G1
	fL = Fn537(m, l3, l1+l2<<2, b+112, b+96, l2, a2, fK+93776)
	a = m.M
	if fL < 0 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b3 != 0 {
		a6 = b3
		goto aZ
	}
	fM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[5])))
	b4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b4 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b4 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	a6 = au
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b5 != 0 {
		a7 = b5
		goto a1
	}
	fN = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto a2
	}
	fO = m.G18
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
a2:
	b7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	a7 = b7
a1:
	if l2 != 0 {
		af = a7
		d = a6
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fP != 0 {
		af = a7
		d = a6
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av + 124857
	fQ = m.G15
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, av+124398, b+64)
	a = m.M
	goto l
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b2 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	goto H
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	goto I
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	goto J
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	if a9 != 0 {
		bb = a9
		goto a7
	}
	fT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[5])))
	ce = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ce {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ce + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	bb = az
a7:
	if a8 != 0 {
		af = a8
		d = bb
		goto k
	}
	fU = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < cf {
		goto a9
	}
	fV = m.G18
	*(*int32)(unsafe.Add(a, uint32(fV))) = cf + 1
a9:
	cg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	af = cg
	d = bb
	goto k
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	a8 = cb
	a9 = ay
	goto Q
aY:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ca {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ca + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	cb = ax
	goto R
aK:
	cj = O + 7192
	goto aL
aM:
	ck = 1
	goto aN
aO:
	cl = O + 124857
	goto aP
S:
	J = 77
	goto d
T:
	J = 79
	goto d
b:
	fo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	aP = B
	aQ = y
	aR = z
	aS = A
	goto v
f:
	fn = 0
	l = U
	y = V
	z = fn
	A = W
	B = fn
	goto b
aQ:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if ct <= cu {
		cv = cu
		goto aR
	}
	U = h
	V = ct
	W = 76
	goto f
j:
	cS = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[6])))
	gh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bg, gh)
	a = m.M
	if aj == 0 {
		goto bc
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cT {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cT + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	C = aj
be:
	gl = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[7])))
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cX == 0 {
		goto bf
	}
	gn = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, C, cW)
	a = m.M
	i = gn
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	cY = 78
	if i == 0 {
		J = cY
		goto d
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gr = m.G12
	if gq == gr {
		goto bh
	}
	P = 0
	c5 = b + 116
	ak = i
	c6 = -2147483648
bi:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	D = Fn443(m, ak, c5, c6)
	a = m.M
	if P == c7 {
		goto y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto W
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
W:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if D == al {
		aP = al
		aQ = al
		aR = al
		aS = cY
		goto v
	}
	gs = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[8])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if dd == 0 {
		goto bj
	}
	gu = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, c, dc, D)
	a = m.M
	de = gu
bk:
	df = 0
	if df <= de {
		goto bl
	}
	U = D
	V = df
	W = 78
	goto f
aS:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bm
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, cB, gc)
	a = m.M
	if gd == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cC = Fn450(m, be)
	a = m.M
	if cC == 0 {
		goto S
	}
	n = cC
	goto O
aT:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aC
	bf = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cD {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD + 1
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cE {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cE + 1
bo:
	cF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cF {
		goto X
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cG
	if cG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	cH = b + 112
	ai = bf
	cI = aC
	cJ = 1
	goto aU
aV:
	cQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto j
Y:
	gY = m.G5
	if e != gY {
		goto bp
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2 + 20011
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, d2+124562, b+32)
	a = m.M
	J = 82
	goto d
a:
	d1 = 0
	X = d1
	Y = q
	Z = d1
	aa = r
	goto e
bc:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto Z
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cU, gj)
	a = m.M
	if gk != 0 {
		goto bq
	}
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cV
	q = cV
	r = 78
	goto a
Z:
	bh = Fn450(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if bh != 0 {
		C = bh
		goto be
	}
	q = 0
	r = 78
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bf:
	gp = m.Env.PyObject_GetAttr(m, C, cW)
	a = m.M
	i = gp
	goto bg
bh:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c1 + 1
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = c2 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto aa
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	P = bi
	c5 = b + 112
	ak = aF
	c6 = 1
	goto bi
bj:
	gv = m.Env.PyObject_SetAttr(m, c, dc, D)
	a = m.M
	de = gv
	goto bk
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dg {
		goto ab
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dh
	if dh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	dj = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[9])))
	gx = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bj, gx)
	a = m.M
	if am == di {
		goto bt
	}
	dk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dk {
		j = am
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dk + 1
	j = am
ac:
	gB = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[7])))
	gC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if do == 0 {
		goto bu
	}
	gD = m.T0[do].(func(*base.Module, int32, int32) int32)(m, j, dn)
	a = m.M
	k = gD
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto bw
	}
	if 1073741823 < aG {
		goto ad
	}
	dp = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ad:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G12
	if gF == gG {
		goto bx
	}
	an = k
	du = b + 116
	Q = 0
	dv = -2147483648
by:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	E = Fn443(m, an, du, dv)
	a = m.M
	if Q == dw {
		goto z
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		goto z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if E != 0 {
		goto bz
	}
	q = dz
	r = 79
	goto a
bt:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bA
	}
	gy = m.G22
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dl, gz)
	a = m.M
	if gA == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dm = Fn450(m, bj)
	a = m.M
	if dm == 0 {
		goto T
	}
	j = dm
	goto ac
bu:
	gE = m.Env.PyObject_GetAttr(m, j, dn)
	a = m.M
	k = gE
	goto bv
bw:
	bs = 79
	bt = 0
	if 1073741823 < aG {
		q = bt
		r = bs
		goto a
	}
	d0 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d0
	if d0 != 0 {
		q = bt
		r = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = bt
	r = bs
	goto a
bx:
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq + 1
bB:
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dr + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	ds = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	an = aI
	du = b + 112
	Q = aH
	dv = 1
	goto by
bz:
	gH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[10])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if dD == 0 {
		goto bD
	}
	gJ = m.T0[dD].(func(*base.Module, int32, int32, int32) int32)(m, c, dC, E)
	a = m.M
	dE = gJ
bE:
	dF = 0
	if dF <= dE {
		goto bF
	}
	U = E
	V = dF
	W = 79
	goto f
bD:
	gK = m.Env.PyObject_SetAttr(m, c, dC, E)
	a = m.M
	dE = gK
	goto bE
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		J = 80
		goto d
	}
	bk = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bk
	dI = 80
	bl = 0
	if bk == bl {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		U = aJ
		V = bl
		W = dI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aJ
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dJ
	gL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[11])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if dL == dJ {
		goto bG
	}
	gN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, o)
	a = m.M
	dM = gN
bH:
	bm = 0
	if bm <= dM {
		goto bI
	}
	K = bm
	L = 0
	N = 80
	goto c
bG:
	gO = m.Env.PyObject_SetAttr(m, c, dK, o)
	a = m.M
	dM = gO
	goto bH
bI:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto ah
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	bn = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bn
	if bn == 0 {
		K = bm
		L = 0
		N = 81
		goto c
	}
	aK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	if aK == 0 {
		q = 0
		r = 81
		goto a
	}
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p == 0 {
		bo = 0
		aT = bo
		aU = bo
		aV = bo
		aW = 81
		aX = aK
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bn
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bp
	gP = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[12])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gQ)+76))
	if dQ == bp {
		goto bJ
	}
	gR = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, p)
	a = m.M
	dR = gR
bK:
	dS = 0
	if dS <= dR {
		goto bL
	}
	U = p
	V = dS
	W = 81
	goto f
bJ:
	gS = m.Env.PyObject_SetAttr(m, c, dP, p)
	a = m.M
	dR = gS
	goto bK
bL:
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	dW = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	bq = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[13])))
	gU = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bq, gU)
	a = m.M
	if ao == dV {
		goto bM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	e = ao
	goto Y
bM:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aj
	}
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dY, gW)
	a = m.M
	if gX != 0 {
		goto bO
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	q = dZ
	r = 82
	goto a
aj:
	br = Fn450(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	if br != 0 {
		e = br
		goto Y
	}
	q = 0
	r = 82
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = m.G16
	g3 = m.G1
	if bu == g2 {
		goto bP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[14])))
	d4 = m.G35
	g4 = base.B2i32(bu == d4)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g4
	if bu == d4 {
		goto ak
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bv
	if d3 == bv {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	F = m.Env.PyObject_VectorcallMethod(m, d3, b+112, int32(-2147483647), int32(0))
	a = m.M
	if F != 0 {
		goto bR
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	K = bw
	L = bw
	N = 82
	goto c
al:
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto am
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ec
	if ec != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	ed = ea
	s = ap
	t = ap
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ha = Fn538(m, G, g9, b+148, b+152, b+156, ed)
	a = m.M
	switch ha + 1 {
	case 0:
		l = G
		y = s
		z = t
		A = 82
		B = ap
		goto b
	case 1:
		goto bT
	default:
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s == 0 {
		goto A
	}
	ee = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ee {
		goto A
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ef
	if ef != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t == 0 {
		goto B
	}
	eg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eg {
		goto B
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eh
	if eh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ei {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ei + 1
bU:
	hb = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hd, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bV
	}
	l = G
	y = bz
	z = bA
	A = 83
	B = 0
	goto b
ao:
	ea = 0
	G = F
	goto al
g:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	if u != 0 {
		ea = R
		G = u
		goto al
	}
	J = 82
	goto d
bQ:
	g8 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	R = bv
	u = g8
	goto g
bR:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g6 = m.G13
	if d7 == g6 {
		goto ao
	}
	g7 = m.G14
	if d7 == g7 {
		goto ao
	}
	bx = m.Env.PyObject_GetIter(m, F)
	a = m.M
	by = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		R = by
		u = bx
		goto g
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d9
	if d9 != 0 {
		R = by
		u = bx
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	R = by
	u = bx
	goto g
ak:
	g5 = m.Env.PyDict_Size(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g5
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		R = 1
		u = e
		goto g
	}
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = d5 + d6
	R = d6
	u = e
	goto g
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	goto ak
bT:
	en = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ep
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[16])))
	H = Fn437(m, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if H != 0 {
		goto bW
	}
	X = ep
	Y = s
	Z = t
	aa = 84
	goto e
bV:
	el = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ed = he
	s = bz
	t = bA
	goto bS
bW:
	hh = m.G5
	if H != hh {
		goto bX
	}
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq + 20011
	hi = m.G4
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_Format(m, hj, eq+124562, b+48)
	a = m.M
bY:
	K = s
	L = t
	N = 84
	goto c
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	f = s
	g = t
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hp = Fn538(m, v, hn, b+144, b+152, b+156, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		l = v
		y = f
		z = g
		A = 84
		B = bB
		goto b
	case 1:
		goto b1
	default:
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ev
	bD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == ev {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ey + 1
b2:
	hq = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	ar = m.Env.PyObject_VectorcallMethod(m, hs, b+112, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if ar != 0 {
		goto b3
	}
	l = v
	y = bC
	z = bD
	A = 85
	B = 0
	goto b
bX:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[14])))
	v = Fn539(m, H, hm, b+148, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto bZ
	}
	goto bY
b1:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eD {
		goto at
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	if eE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
at:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = m.G14
	if bE == ht {
		goto b4
	}
	hu = m.G13
	if bE != hu {
		goto b5
	}
b4:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
b6:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	eG = d + 12
	hv = m.G14
	eH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bE == hv {
		goto b7
	}
	eK = 1
	if eH < eK {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eL < 1073741824 {
		bK = bG
		eP = eL
		goto au
	}
	bL = bG
	bM = eK
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bM
	aL = bL
	I = d
	eR = 1
	eS = eG
	eT = 0
	eU = d + 8
b8:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aM = m.Env.PyObject_VectorcallMethod(m, hB, b+112, int32(-2147483645), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	if aM != 0 {
		goto ca
	}
	fl = aL
cb:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	l = I
	y = f
	z = g
	A = 87
	B = fl
	goto b
b3:
	eB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eB {
		goto ax
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	if eC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f = bC
	g = bD
	goto b0
ay:
	fg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
az:
	fi = m.G5
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < fj {
		ab = bY
		ac = fi
		ad = f
		ae = g
		goto o
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = fj + 1
	ab = bY
	ac = fk
	ad = f
	ae = g
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	bY = bU
	aO = bV
	goto ay
aA:
	ff = 0
	bU = x
	bV = I
	bW = ff
	bX = ff
	goto E
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fd
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == fd {
		goto aC
	}
	hI = m.G25
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = Fn471(m, fe, hJ)
	a = m.M
	if hK != 0 {
		goto cc
	}
	l = bS
	y = f
	z = g
	A = 86
	B = bT
	goto b
au:
	eQ = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + eQ
	hz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bL = bK
	bM = hz + eQ
	goto av
b7:
	eN = 1
	if eH < eN {
		bU = bF
		bV = d
		bW = eI
		bX = eJ
		goto E
	}
	hy = *(*int32)(unsafe.Add(a, uint32(eG)))
	bJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eO {
		bL = bJ
		bM = eN
		goto av
	}
	bK = bJ
	eP = eO
	goto au
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = -1
	w = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if w == 0 {
		K = f
		L = g
		N = 86
		goto c
	}
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	if bH == 0 {
		l = w
		y = f
		z = g
		A = 86
		B = 0
		goto b
	}
	bI = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eM = m.T0[bH].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if eM == bI {
		bS = w
		fc = hx
		bT = bI
		goto aB
	}
	aL = eM
	I = w
	eR = bI
	eS = w + 12
	eT = bH
	eU = w + 8
	goto b8
ca:
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eY {
		goto aD
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ
	if eZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	x = aL
F:
	if eR == 0 {
		goto cd
	}
	hC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hD = m.G14
	e0 = *(*int32)(unsafe.Add(a, uint32(eU)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if hC != hD {
		goto ce
	}
	if e0 <= S {
		goto aA
	}
	hE = *(*int32)(unsafe.Add(a, uint32(eS)))
	bN = *(*int32)(unsafe.Add(a, uint32(hE+S<<2)))
	e1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if e1 < 1073741824 {
		bP = bN
		e3 = e1
		goto aE
	}
	bQ = S
	bR = bN
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bQ + 1
	T = bR
cf:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto aG
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, hH, b+112, int32(-2147483645), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		goto aH
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	if aN != 0 {
		goto ch
	}
	fl = T
	goto cb
cd:
	e4 = m.T0[eT].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if e4 != 0 {
		T = e4
		goto cf
	}
	bS = I
	fc = 0
	bT = x
	goto aB
aE:
	*(*int32)(unsafe.Add(a, uint32(bP))) = e3 + 1
	hF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bQ = hF
	bR = bP
	goto aF
ce:
	if e0 <= S {
		goto aA
	}
	bO = *(*int32)(unsafe.Add(a, uint32(I+16+S<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e2 {
		bQ = S
		bR = bO
		goto aF
	}
	bP = bO
	e3 = e2
	goto aE
ch:
	fa = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fa {
		x = T
		goto F
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fb
	if fb != 0 {
		x = T
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	x = T
	goto F
aC:
	bY = bT
	aO = bS
	goto ay
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
}
func Fn2832(m *base.Module, l0 int32) int32 {
	a := m.M
	var fF, b, fG, bV, fH, fI, fJ, bW, bX, aZ, bk, bY, bZ, b0, b1, b2 int32
	var b3, bl, fK, fL, fM, fN, bm, b4, bn, b5, fO, b6, bo, fP, b7, fQ int32
	var b8, b9, ca, cb, cc, cd, ce, bp, s, ar, cf, cg, bq, fR, fS, O int32
	var a0, I, fT, fU, ch, ci, fV, cj, ck, br, as, fW, fX, bs, a1, bt int32
	var bu, a2, a3, bv, a4, bw, bx, fY, fZ, cl, cm, a5, f0, a6, cn, co int32
	var f1, cp, cq, f2, at, cr, f3, cs, f4, ct, f5, cu, f6, cv, cw, cx int32
	var by, f7, f8, f9, cy, ga, cz, au, cA, cB, cC, cD, gb, gc, bz, gd int32
	var ge, gf, cE, cF, cG, cH, cI, cJ, cK, gg, gh, gi, gj, gk, gl, bA int32
	var gm, gn, gp, gq, bB, gr, gs, cL, gt, gu, gv, bC, gw, cM, gx, gy int32
	var gz, gA, f, gB, gC, gD, cN, P, cO, cP, gE, gF, gG, cQ, cR, bD int32
	var gH, gI, Q, cS, gJ, gK, gL, cT, cU, a7, gM, gN, R, cV, gO, gP int32
	var gQ, cW, cX, bE, gR, gS, gT, z, cY, cZ, a8, c0, S, c1, gU, gV int32
	var gW, c2, c3, T, c4, gX, gY, gZ, c5, c6, c7, c8, a9, g0, g1, g2 int32
	var g3, t, bF, c9, da, U, db, V, dc, g4, g5, g6, dd, de, W, df int32
	var g7, g8, g9, dg, dh, X, di, ha, hb, hc, dj, dk, dl, dm, dn, hd int32
	var he, av, hf, hg, Y, do, dp, dq, dr, hh, hi, hj, ds, dt, du, hk int32
	var hl, aw, hm, hn, Z, dv, dw, dx, dy, ho, hp, hq, dz, dA, dB, hr int32
	var hs, ax, ht, hu, aa, dC, dD, dE, dF, hv, hw, hx, dG, dH, dI, hy int32
	var hz, ay, hA, hB, ab, dJ, dK, dL, dM, hC, hD, hE, dN, dO, dP, hF int32
	var hG, az, hH, hI, ac, dQ, dR, bG, dS, hJ, hK, hL, dT, dU, hM, hN int32
	var E, hO, dV, hP, dW, hQ, hR, F, dX, dY, hS, hT, ad, bH, B, bI int32
	var dZ, d0, d1, d2, hU, hV, J, bJ, d3, hW, hX, ae, af, d4, d5, d6 int32
	var d7, d8, i, d9, ea, eb, ec, ed, g, ee, ef, eg, eh, ei, h, ej int32
	var bK, ek, hY, hZ, e, el, h0, h1, em, en, bL, k, eo, ba, C, ep int32
	var eq, h2, h3, h4, bb, aA, h5, h6, h7, h8, D, h9, aB, ia, ib, ic int32
	var er, id, ie, es, et, eu, ev, aC, u, ew, ex, ey, ig, ih, ii, ez int32
	var eA, ij, ik, il, bc, aD, im, in, io, ip, A, iq, ir, aE, is, it int32
	var iu, eB, iv, iw, eC, eD, eE, eF, ix, iy, G, iz, eG, eH, eI, eJ int32
	var iA, iB, iC, eK, eL, eM, eN, eO, eP, eQ, eR, v, eS, bM, eT, iD int32
	var iE, iF, eU, eV, iG, iH, iI, bd, aF, iJ, iK, iL, iM, H, iN, aG int32
	var eW, eX, iO, iP, iQ, eY, eZ, ag, e0, e1, iR, iS, iT, e2, e3, be int32
	var bf, bg, e4, e5, e6, e7, e8, e9, fa, bh, bi, ah, ai, aj, ak, bN int32
	var w, x, y, bO, fb, fc, fd, fe, ff, fg, l, j, n, o, p, q int32
	var r, fh, fi, al, am, an, ao, ap, aq, fj, fk, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, fl, fm, aR, aS, aT, aU, aV, aW, aX, aY, fn int32
	var fo, K, L, N, fp, fq, fr, fs, ft, bP, bQ, fu, fv, iU, iV, iW int32
	var bR, bS, fw, fx, fy, fz, c, d, iX, fA, iY, iZ, bT, fB, bj, i0 int32
	var fC, fD, i1, i2, i3, i4, i5, i6, fE, bU int32
	var i7 int64
	_, _, _, _, _, _ = fO, h9, iq, ir, iz, iN
	fF = m.G0
	b = fF - 256
	m.G0 = b
	fG = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[18])))
	if bV == 0 {
		goto an
	}
	if bV != l0 {
		goto ao
	}
	bU = 0
s:
	m.G0 = b + 256
	return bU
an:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bW {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bW + 1
ap:
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[18]))) = l0
	aZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[19]))) = aZ
	bk = 0
	if aZ != 0 {
		goto aq
	}
	c = bk
	d = 1
a:
	iX = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[18])))
	if fA == 0 {
		goto ar
	}
	iY = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[19])))
	if c^1|base.B2i32(iZ == 0) != 0 {
		bj = fA
		goto as
	}
	bT = m.G1
	Fn2851(m, bT+36227, d, bT+2605)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	if fB == 0 {
		goto e
	}
	bj = fB
as:
	i0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[18]))) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fC {
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fD
	if fD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
e:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[18])))
	if i6 != 0 {
		goto at
	}
	fE = -1
au:
	bU = fE
	goto s
ao:
	fH = m.G1
	fI = m.G6
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+121012)
	a = m.M
	bU = -1
	goto s
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
av:
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[20]))) = b0
	if b0 == 0 {
		c = bk
		d = 1
		goto a
	}
	b1 = m.G1
	b2 = m.Env.PyImport_AddModuleRef(m, b1+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[21]))) = b2
	if b2 == 0 {
		c = bk
		d = 1
		goto a
	}
	b3 = 0
	bl = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[18])))
	fL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[20])))
	fM = m.Env.PyObject_SetAttrString(m, fK, bl+95542, fL)
	a = m.M
	if !(b3 <= fM) {
		c = b3
		d = 1
		goto a
	}
	fN = m.G7
	bm = *(*int32)(unsafe.Add(a, uint32(fN)))
	if bm&-65536 == 51314688 {
		goto aw
	}
	b4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bm)>>(uint(b4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bn + 36232
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn + 54148
	b5 = b + 48
	fO = m.Env.PyOS_snprintf(m, b5, int32(200), bn+72410, b+b4)
	a = m.M
	b6 = 1
	bo = 0
	fP = m.Env.PyErr_WarnEx(m, bo, b5, b6)
	a = m.M
	if fP < bo {
		c = bo
		d = b6
		goto a
	}
aw:
	b7 = 0
	fQ = m.G1
	b8 = m.Env.PyTuple_New(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[22]))) = b8
	if b8 == 0 {
		c = b7
		d = 1
		goto a
	}
	b9 = 0
	ca = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, ca+124857, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[23]))) = cb
	if cb == 0 {
		c = b9
		d = 1
		goto a
	}
	cc = 0
	cd = m.G1
	ce = m.Env.PyUnicode_FromStringAndSize(m, cd+124857, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[24]))) = ce
	if ce == 0 {
		c = cc
		d = 1
		goto a
	}
	bp = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bp, int32(1767))
	a = m.M
	if s == bp {
		c = bp
		d = 1
		goto a
	}
	ar = s + 16
	cf = 0
	cg = cf
	bq = cf
ax:
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+266640+bq))))
	O = cg
	a0 = fS | 65280
	I = bq + 1
ay:
	if a0&1 == 0 {
		goto az
	}
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+266640+I))))
	*(*uint8)(unsafe.Add(a, uint32(ar+O))) = uint8(fU)
	ch = 1
	a2 = O + ch
	a3 = I + ch
aA:
	if 1767 <= uint32(a2) {
		goto aB
	}
	if a0&512 == 0 {
		cg = a2
		bq = a3
		goto ax
	}
	O = a2
	a0 = int32(uint32(a0) >> 1)
	I = a3
	goto ay
aB:
	if a3 != 1238 {
		goto aC
	}
	bv = 0
	a4 = bv
	bw = bv
	bx = bv
aD:
	fY = m.G1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY+266320+a4))))
	cl = fZ & 1023
	cm = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, ar+bw, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	if a5 == cm {
		a6 = a5
		goto t
	}
	if uint32(bx) < 12 {
		a6 = a5
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = f0
t:
	if a6 != 0 {
		goto aE
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	c = 0
	d = 1
	goto a
az:
	ci = I + 2
	fV = m.G1
	cj = fV + 266640 + I
	ck = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	br = ck & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cj+1))))
	if ck <= -1 {
		goto aF
	}
	bs = ci
	a1 = as
	bt = br
u:
	bu = a1 + 3
	if bu == 0 {
		goto aG
	}
	base.MemoryCopy(m, ar+O, ar+(O-(bt+a1))+-3, bu)
aG:
	a2 = bu + O
	a3 = bs
	goto aA
aF:
	if !(base.I32_extend8_s(as) < 0) {
		bs = ci
		a1 = as & 31
		bt = as<<2&384 + br
		goto u
	}
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+266640+I+2))))
	bs = I + 3
	a1 = fX
	bt = as<<7&16256 + br
	goto u
v:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = fy
	d = fz
	goto a
aC:
	iU = m.G1
	iV = m.G6
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+71391)
	a = m.M
	bR = 0
	bS = 1
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		c = bR
		d = bS
		goto a
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		c = bR
		d = bS
		goto a
	}
	fy = bR
	fz = bS
	goto v
aH:
	f2 = m.G1
	at = ar + cp
	cr = m.Env.PyBytes_FromStringAndSize(m, at, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[25]))) = cr
	if cr == 0 {
		goto g
	}
	f3 = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, at+37, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[26]))) = cs
	if cs == 0 {
		goto g
	}
	f4 = m.G1
	ct = m.Env.PyBytes_FromStringAndSize(m, at+56, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[27]))) = ct
	if ct == 0 {
		goto g
	}
	f5 = m.G1
	cu = m.Env.PyBytes_FromStringAndSize(m, at+61, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[28]))) = cu
	if cu == 0 {
		goto g
	}
	f6 = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, at+112, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[29]))) = cv
	if cv == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto w
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cx
	if cx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	by = 132
aI:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7+969236+by)))
	f9 = m.Env.PyObject_Hash(m, f8)
	a = m.M
	if f9 == -1 {
		goto i
	}
	cy = by + 4
	if cy != 460 {
		by = cy
		goto aI
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ga
	cz = 1
	au = m.Env.PyTuple_Pack(m, cz, b)
	a = m.M
	if au == 0 {
		goto aJ
	}
	cA = m.G1
	cB = Fn2833(m, 0, cA+806752, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[30]))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cC {
		bz = cB
		goto aK
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cD
	if cD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aL:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[30])))
	bz = gc
aK:
	if bz != 0 {
		cE = bz
		goto x
	}
aJ:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto aM
	}
	c = 1
	d = cz
	goto a
aE:
	f1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f1+969236+a4+132))) = a6
	cp = bw + cl
	cq = bx + 1
	if cq != 77 {
		a4 = a4 + 4
		bw = cp
		bx = cq
		goto aD
	}
	goto aH
g:
	bP = 0
	bQ = 1
	fu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fu {
		c = bP
		d = bQ
		goto a
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fv
	if fv == 0 {
		fy = bP
		fz = bQ
		goto v
	}
	c = bP
	d = bQ
	goto a
x:
	cF = m.G1
	cG = 0
	cH = Fn2833(m, cE, cF+806840, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[31]))) = cH
	if cH == cG {
		goto aN
	}
	cI = m.G1
	cJ = 0
	cK = Fn2833(m, cJ, cI+806860, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[32]))) = cK
	if cK != 0 {
		goto aO
	}
aN:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto b
	}
aO:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto b
	}
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi != 0 {
		goto b
	}
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj != 0 {
		goto b
	}
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[33])))
	if gl == 0 {
		goto aP
	}
	bA = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[18])))
	gn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
	gp = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	gq = m.Env.PyObject_SetAttr(m, gm, gn, gp)
	a = m.M
	if gq < 0 {
		goto b
	}
aP:
	bB = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bB == 0 {
		goto b
	}
	gr = m.G1
	gs = m.Env.PyDict_GetItemString(m, bB, gr+36232)
	a = m.M
	if gs != 0 {
		goto aQ
	}
	cL = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[18])))
	gu = m.Env.PyDict_SetItemString(m, bB, cL+36232, gt)
	a = m.M
	if gu < 0 {
		goto b
	}
aQ:
	gv = Fn2834(m)
	a = m.M
	if gv < 0 {
		goto b
	}
	bC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	i7 = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i7
	cM = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[38]))) = cM
	if cM == 0 {
		goto b
	}
	gx = Fn2835(m)
	a = m.M
	if gx < 0 {
		goto b
	}
	gy = Fn2836(m)
	a = m.M
	if gy < 0 {
		goto b
	}
	gz = Fn2837(m)
	a = m.M
	if gz < 0 {
		goto b
	}
	gA = Fn2838(m)
	a = m.M
	if gA < 0 {
		goto b
	}
	f = 1
	gB = Fn2839(m)
	a = m.M
	if 0 <= gB {
		goto aR
	}
	c = f
	d = 1
	goto a
aM:
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[30])))
	cE = gf
	goto x
b:
	ft = 1
	c = ft
	d = ft
	goto a
aR:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[39])))
	cN = 0
	P = Fn2840(m, gD, cN, cN)
	a = m.M
	if P == 0 {
		c = f
		d = 4
		goto a
	}
	cO = 0
	cP = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[19])))
	gF = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[39])))
	gG = m.Env.PyDict_SetItem(m, gE, gF, P)
	a = m.M
	if cO <= gG {
		goto aS
	}
	w = 4
	x = P
	y = cO
d:
	bO = 0
	fb = w
	fc = x
	fd = bO
	fe = y
	ff = bO
	fg = bO
aT:
	l = fb
	j = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = fg
c:
	fh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if n == 0 {
		aH = l
		aI = o
		aJ = p
		aK = q
		aL = r
		goto j
	}
	al = l
	am = n
	an = o
	ao = p
	ap = q
	aq = r
k:
	fj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fj {
		aH = al
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		goto j
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fk
	if fk != 0 {
		aH = al
		aI = an
		aJ = ao
		aK = ap
		aL = aq
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aH = al
	aI = an
	aJ = ao
	aK = ap
	aL = aq
j:
	if aK == 0 {
		aR = aH
		aS = aI
		aT = aJ
		aU = aL
		goto l
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
z:
	fl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fl {
		aR = aM
		aS = aN
		aT = aO
		aU = aQ
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fm
	if fm != 0 {
		aR = aM
		aS = aN
		aT = aO
		aU = aQ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	aR = aM
	aS = aN
	aT = aO
	aU = aQ
l:
	if aS == 0 {
		K = aR
		L = aT
		N = aU
		goto m
	}
	aV = aR
	aW = aS
	aX = aT
	aY = aU
A:
	fn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fn {
		K = aV
		L = aX
		N = aY
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fo
	if fo != 0 {
		K = aV
		L = aX
		N = aY
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	K = aV
	L = aX
	N = aY
m:
	if N == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if L == 0 {
		c = f
		d = K
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		c = f
		d = K
		goto a
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		c = f
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	c = f
	d = K
	goto a
aS:
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
B:
	bD = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[40])))
	Q = Fn2840(m, gI, bD, bD)
	a = m.M
	if Q == 0 {
		c = f
		d = 5
		goto a
	}
	cS = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[19])))
	gK = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[40])))
	gL = m.Env.PyDict_SetItem(m, gJ, gK, Q)
	a = m.M
	if !(0 <= gL) {
		w = 5
		x = Q
		y = bD
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	a7 = 0
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[41])))
	R = Fn2840(m, gN, a7, a7)
	a = m.M
	if R == 0 {
		c = f
		d = 6
		goto a
	}
	cV = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[19])))
	gP = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[41])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, R)
	a = m.M
	if !(0 <= gQ) {
		w = 6
		x = R
		y = a7
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cW {
		goto D
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	bE = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
	z = Fn2840(m, gT, b+48, 2)
	a = m.M
	if z == 0 {
		c = f
		d = 7
		goto a
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[43])))
	a8 = 7
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[42])))
	S = Fn2841(m, z, c0)
	a = m.M
	if S == 0 {
		w = a8
		x = z
		y = a7
		goto d
	}
	c1 = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[19])))
	gW = m.Env.PyDict_SetItem(m, gV, c0, S)
	a = m.M
	if gW < c1 {
		ah = a8
		ai = z
		aj = S
		ak = c1
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	T = Fn2841(m, z, cZ)
	a = m.M
	if T == 0 {
		bh = a8
		bi = z
		goto h
	}
	c4 = 0
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[19])))
	gZ = m.Env.PyDict_SetItem(m, gY, cZ, T)
	a = m.M
	if gZ < c4 {
		ah = a8
		ai = z
		aj = T
		ak = c4
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c5 {
		goto F
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c6
	if c6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c7 {
		goto G
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c8
	if c8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	a9 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[48])))
	t = Fn2840(m, g3, b+48, 3)
	a = m.M
	if t != 0 {
		goto aU
	}
	c = f
	d = 8
	goto a
f:
	bN = 0
	l = ah
	j = ai
	n = aj
	o = bN
	p = ak
	q = bN
	r = bN
	goto c
h:
	w = bh
	x = bi
	y = 0
	goto d
aU:
	bF = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[47])))
	da = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[46])))
	U = 8
	db = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[45])))
	V = Fn2841(m, t, db)
	a = m.M
	if V == 0 {
		bh = U
		bi = t
		goto h
	}
	dc = 0
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[19])))
	g6 = m.Env.PyDict_SetItem(m, g5, db, V)
	a = m.M
	if g6 < dc {
		ah = U
		ai = t
		aj = V
		ak = dc
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto H
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	W = Fn2841(m, t, da)
	a = m.M
	if W == 0 {
		bh = U
		bi = t
		goto h
	}
	df = 0
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[19])))
	g9 = m.Env.PyDict_SetItem(m, g8, da, W)
	a = m.M
	if g9 < df {
		ah = U
		ai = t
		aj = W
		ak = df
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	X = Fn2841(m, t, c9)
	a = m.M
	if X == 0 {
		bh = U
		bi = t
		goto h
	}
	di = 0
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[19])))
	hc = m.Env.PyDict_SetItem(m, hb, c9, X)
	a = m.M
	if hc < di {
		ah = U
		ai = t
		aj = X
		ak = di
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dl {
		goto K
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dm
	if dm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dn = 10
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[47])))
	av = Fn2842(m, he)
	a = m.M
	if av == 0 {
		c = f
		d = dn
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hg
	Y = Fn2843(m, av, b+52, -2147483647)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < do {
		goto L
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dp
	if dp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	if Y == 0 {
		c = f
		d = dn
		goto a
	}
	dq = 0
	dr = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[19])))
	hi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[49])))
	hj = m.Env.PyDict_SetItem(m, hh, hi, Y)
	a = m.M
	if !(dq <= hj) {
		w = 10
		x = Y
		y = dq
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto M
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	du = 11
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[47])))
	aw = Fn2842(m, hl)
	a = m.M
	if aw == 0 {
		c = f
		d = du
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	Z = Fn2843(m, aw, b+52, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	if Z == 0 {
		c = f
		d = du
		goto a
	}
	dx = 0
	dy = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[19])))
	hp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[50])))
	hq = m.Env.PyDict_SetItem(m, ho, hp, Z)
	a = m.M
	if !(dx <= hq) {
		w = 11
		x = Z
		y = dx
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	dB = 12
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[47])))
	ax = Fn2842(m, hs)
	a = m.M
	if ax == 0 {
		c = f
		d = dB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hu
	aa = Fn2843(m, ax, b+52, -2147483647)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
P:
	if aa == 0 {
		c = f
		d = dB
		goto a
	}
	dE = 0
	dF = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[19])))
	hw = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[51])))
	hx = m.Env.PyDict_SetItem(m, hv, hw, aa)
	a = m.M
	if !(dE <= hx) {
		w = 12
		x = aa
		y = dE
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	dI = 13
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[47])))
	ay = Fn2842(m, hz)
	a = m.M
	if ay == 0 {
		c = f
		d = dI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	ab = Fn2843(m, ay, b+52, -2147483647)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto R
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	if dK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	if ab == 0 {
		c = f
		d = dI
		goto a
	}
	dL = 0
	dM = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[19])))
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[52])))
	hE = m.Env.PyDict_SetItem(m, hC, hD, ab)
	a = m.M
	if !(dL <= hE) {
		w = 13
		x = ab
		y = dL
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dN {
		goto S
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO
	if dO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
S:
	dP = 14
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[46])))
	az = Fn2842(m, hG)
	a = m.M
	if az == 0 {
		c = f
		d = dP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hI
	ac = Fn2843(m, az, b+52, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	if ac == 0 {
		c = f
		d = dP
		goto a
	}
	bG = 0
	dS = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[19])))
	hK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[53])))
	hL = m.Env.PyDict_SetItem(m, hJ, hK, ac)
	a = m.M
	if !(bG <= hL) {
		w = 14
		x = ac
		y = bG
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dT {
		goto U
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	if dU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[39])))
	E = Fn2842(m, hN)
	a = m.M
	if E == 0 {
		c = f
		d = 18
		goto a
	}
	hO = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[54])))
	hP = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dW == 0 {
		goto aV
	}
	hQ = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, E, dV)
	a = m.M
	F = hQ
aW:
	if F != 0 {
		goto aX
	}
	w = 18
	x = E
	y = bG
	goto d
aV:
	hR = m.Env.PyObject_GetAttr(m, E, dV)
	a = m.M
	F = hR
	goto aW
aX:
	dX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dX {
		goto V
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dY
	if dY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[50])))
	ad = Fn2842(m, hT)
	a = m.M
	if ad == 0 {
		bH = 0
		aM = 18
		aN = bH
		aO = bH
		aP = F
		aQ = bH
		goto z
	}
	B = Fn2844(m, F, ad)
	a = m.M
	if B == 0 {
		bI = 0
		fb = 18
		fc = ad
		fd = bI
		fe = bI
		ff = F
		fg = bI
		goto aT
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto W
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	d1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d1 {
		goto X
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d2
	if d2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[45])))
	J = Fn2842(m, hV)
	a = m.M
	if J != 0 {
		goto aY
	}
	be = 19
	bf = B
	bg = 0
o:
	e4 = be
	e5 = bf
	e6 = 0
	e7 = bg
aZ:
	e8 = 0
	al = e4
	am = e5
	an = e6
	ao = e8
	ap = e7
	aq = e8
	goto k
Y:
	l = 17
	j = e
	n = g
	o = h
	p = e9
	q = fa
	r = 0
	goto c
aY:
	bJ = 0
	d3 = 19
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[50])))
	ae = Fn2842(m, hX)
	a = m.M
	if ae == bJ {
		ah = d3
		ai = J
		aj = B
		ak = bJ
		goto f
	}
	af = Fn2844(m, J, ae)
	a = m.M
	if af == 0 {
		d4 = 0
		l = d3
		j = J
		n = B
		o = d4
		p = bJ
		q = ae
		r = d4
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d5 {
		goto Z
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d6
	if d6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	i = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if i == 0 {
		e4 = 17
		e5 = B
		e6 = af
		e7 = 0
		goto aZ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d9 {
		goto ab
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ea
	if ea != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	eb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eb {
		goto ac
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ec
	if ec != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ac:
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ed + 1
a0:
	g = Fn2845(m, i)
	a = m.M
	if g == 0 {
		ee = 0
		aM = 17
		aN = i
		aO = ee
		aP = i
		aQ = ee
		goto z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto ad
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	eh = 17
	ei = 0
	h = Fn2846(m, g)
	a = m.M
	if h == 0 {
		ej = 0
		al = eh
		am = g
		an = ej
		ao = ej
		ap = i
		aq = ei
		goto k
	}
	bK = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[55])))
	hY = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[56])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[57])))
	e = Fn2847(m, h, g, ek, ek, hY, hZ)
	a = m.M
	if e == 0 {
		al = eh
		am = g
		an = h
		ao = 0
		ap = i
		aq = ei
		goto k
	}
	if g == i {
		goto a1
	}
	el = 0
	h0 = m.G1
	h1 = m.Env.PyDict_SetItemString(m, e, h0+96495, i)
	a = m.M
	if h1 < el {
		e9 = el
		fa = i
		goto Y
	}
a1:
	em = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < em {
		goto ae
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = en
	if en != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	bL = 0
	k = m.Env.PyList_New(m, bL)
	a = m.M
	if k == 0 {
		eo = 0
		l = 17
		j = e
		n = g
		o = h
		p = bL
		q = eo
		r = eo
		goto c
	}
	ba = 37
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		l = ba
		j = e
		n = g
		o = h
		p = bL
		q = k
		r = 0
		goto c
	}
	ep = 0
	eq = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	h3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[50])))
	h4 = m.Env.PyDict_SetItem(m, C, h2, h3)
	a = m.M
	if h4 < ep {
		l = ba
		j = e
		n = g
		o = h
		p = ep
		q = k
		r = C
		goto c
	}
	bb = 0
	aA = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[56])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	D = Fn2848(m, aA+806704, bb, h5, bb, h6, h7, h8)
	a = m.M
	if D == bb {
		l = ba
		j = e
		n = g
		o = h
		p = bb
		q = k
		r = C
		goto c
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = C
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
	if aB == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	ia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ib = m.G16
	ic = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[61])))
	if ia != ib {
		goto a2
	}
	id = m.Env.PyDict_SetItem(m, e, er, D)
	a = m.M
	es = id
a3:
	et = 0
	if et <= es {
		goto a4
	}
	l = ba
	j = e
	n = g
	o = h
	p = D
	q = k
	r = et
	goto c
a2:
	ie = m.Env.PyObject_SetItem(m, e, er, D)
	a = m.M
	es = ie
	goto a3
a4:
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eu {
		goto af
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ev
	if ev != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	aC = 48
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		ew = 0
		l = aC
		j = e
		n = g
		o = h
		p = ew
		q = k
		r = ew
		goto c
	}
	ex = 0
	ey = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[62])))
	ih = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[49])))
	ii = m.Env.PyDict_SetItem(m, u, ig, ih)
	a = m.M
	if ii < ex {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = ex
		goto c
	}
	ez = 0
	eA = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[58])))
	ik = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
	il = m.Env.PyDict_SetItem(m, u, ij, ik)
	a = m.M
	if il < ez {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = ez
		goto c
	}
	bc = 0
	aD = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	in = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56])))
	io = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[19])))
	ip = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[64])))
	A = Fn2848(m, aD+806720, bc, im, bc, in, io, ip)
	a = m.M
	if A == bc {
		l = aC
		j = e
		n = g
		o = h
		p = u
		q = k
		r = bc
		goto c
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ir = m.Env.PyList_Append(m, k, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = u
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	if aE == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	is = *(*int32)(unsafe.Add(a, uint32(e)+4))
	it = m.G16
	iu = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[65])))
	if is != it {
		goto a5
	}
	iv = m.Env.PyDict_SetItem(m, e, eB, A)
	a = m.M
	eC = iv
a6:
	eD = 0
	if eD <= eC {
		goto a7
	}
	l = aC
	j = e
	n = g
	o = h
	p = eD
	q = k
	r = A
	goto c
a5:
	iw = m.Env.PyObject_SetItem(m, e, eB, A)
	a = m.M
	eC = iw
	goto a6
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[55])))
	G = Fn2849(m, h, iy, g, e)
	a = m.M
	if G == 0 {
		e9 = 0
		fa = k
		goto Y
	}
	iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	Fn2850(m, k, G)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eG {
		goto ah
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eH
	if eH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	eI = 0
	eJ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[19])))
	iB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[55])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, G)
	a = m.M
	if !(eI <= iC) {
		l = 17
		j = e
		n = g
		o = h
		p = eI
		q = 0
		r = G
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto ai
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eM {
		goto aj
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	if eN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto al
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		c = f
		d = 60
		goto a
	}
	eS = 0
	bM = 60
	eT = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[62])))
	iE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[66])))
	iF = m.Env.PyDict_SetItem(m, v, iD, iE)
	a = m.M
	if iF < eS {
		be = bM
		bf = v
		bg = eS
		goto o
	}
	eU = 0
	eV = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	iH = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[67])))
	iI = m.Env.PyDict_SetItem(m, v, iG, iH)
	a = m.M
	if iI < eU {
		be = bM
		bf = v
		bg = eU
		goto o
	}
	bd = 0
	aF = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[68])))
	iK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56])))
	iL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	iM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[69])))
	H = Fn2848(m, aF+806736, bd, iJ, bd, iK, iL, iM)
	a = m.M
	if H == bd {
		be = bM
		bf = v
		bg = bd
		goto o
	}
	iN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = v
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG + 1
	if aG == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	eW = 0
	eX = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[19])))
	iP = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[68])))
	iQ = m.Env.PyDict_SetItem(m, iO, iP, H)
	a = m.M
	if !(eW <= iQ) {
		aV = 60
		aW = H
		aX = 0
		aY = eW
		goto A
	}
	eY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eY {
		goto am
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eZ
	if eZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		goto b
	}
	e0 = 0
	e1 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[19])))
	iS = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[70])))
	iT = m.Env.PyDict_SetItem(m, iR, iS, ag)
	a = m.M
	if !(e0 <= iT) {
		aV = 1
		aW = ag
		aX = 0
		aY = e0
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e2 {
		goto e
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e3
	if e3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto e
ar:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 != 0 {
		goto e
	}
	i2 = m.G1
	i3 = m.G3
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	m.Env.PyErr_SetString(m, i4, i2+36227)
	a = m.M
	goto e
at:
	fE = 0
	goto au
}
func Fn4264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, fl, b, aJ, aK, aL, bm, aM, bn, aN, bo, fm, fn, bp, fo, bq int32
	var fp, br, ad, bs, fq, bt, fr, bu, ae, bv, fs, bw, ft, bx, af, fu int32
	var aO, fv, ag, by, aP, aQ, bz, aR, bA, fw, bB, fx, bC, bD, fy, bE int32
	var fz, fA, fB, bF, fC, bG, fD, Q, fE, bH, bI, fF, fG, fH, I, B int32
	var l, aS, c, aT, bJ, fI, bK, fJ, aU, fK, R, bL, bM, fL, fM, fN int32
	var bN, fO, aV, fP, aW, fQ, bO, fR, bP, fS, e, bQ, fT, fU, bR, bS int32
	var fV, aX, fW, S, bT, bU, fX, fY, fZ, bV, aY, bW, bX, f0, f1, bY int32
	var bZ, f2, aZ, f3, T, b0, b1, f4, f5, f6, b2, a0, U, b3, b4, b5 int32
	var b6, b7, b8, b9, f7, a1, f8, V, ca, cb, f9, ga, gb, cc, o, gc int32
	var a2, gd, cd, ge, gf, gg, gh, C, ce, cf, cg, a3, gi, gj, J, ch int32
	var ci, cj, ah, ck, cl, cm, cn, co, d, gk, cp, gl, gm, cq, a4, gn int32
	var gp, gq, gr, K, cr, ai, cs, ct, gs, cu, gt, cv, gu, gv, cw, cx int32
	var aj, gw, a5, D, gx, cy, a6, cz, a7, cA, gy, L, p, q, gz, cB int32
	var gA, cC, gB, gC, r, gD, cD, gE, cE, gF, gG, cF, ak, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, gH, a8, gI, W, cQ, cR, cS, al, cT int32
	var cU, cV, am, cW, cX, cY, cZ, gJ, an, E, x, gK, c0, gL, gM, gN int32
	var gO, gP, a9, c1, ba, c2, gQ, c3, bb, c4, gR, gS, bc, bd, c5, gT int32
	var ao, gU, gV, X, be, c6, c7, n, c8, ap, c9, da, db, dc, Y, dd int32
	var de, df, gW, gX, gY, dg, bf, y, gZ, dh, g0, di, g1, g2, N, g3 int32
	var g4, aq, ar, dj, dk, dl, dm, O, Z, dn, do, F, dp, dq, dr, ds int32
	var dt, du, dv, dw, g5, dx, g6, dy, g7, g8, dz, bg, dA, dB, dC, g9 int32
	var dD, ha, dE, hb, hc, s, hd, dF, he, dG, hf, hg, z, dH, dI, dJ int32
	var hh, dK, hi, dL, hj, hk, dM, dN, dO, dP, hl, dQ, hm, dR, hn, ho int32
	var t, hp, dS, hq, dT, hr, hs, A, dU, dV, dW, dX, ht, dY, hu, dZ int32
	var hv, hw, d0, bh, d1, d2, G, d3, hx, d4, hy, d5, hz, hA, d6, d7 int32
	var d8, d9, ea, hB, hC, eb, bi, bj, hD, ec, hE, ed, hF, hG, ee, ef int32
	var bk, eg, eh, bl, hH, hI, H, ei, hJ, ej, hK, ek, hL, hM, el, em int32
	var en, eo, ep, eq, er, es, hN, et, hO, hP, eu, ev, hQ, hR, hS, hT int32
	var ew, ex, ey, ez, hU, hV, u, aa, P, hW, eA, hX, eB, hY, hZ, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, as, v, w, f, g, h int32
	var at, eN, eO, i, j, k, au, eP, eQ, eR, eS, av, eT, eU, eV, ab int32
	var aw, eW, eX, ax, eY, eZ, ay, e0, e1, az, e2, e3, aA, e4, e5, aB int32
	var e6, e7, e8, aC, h0, h1, h2, aD, e9, fa, aE, fb, fc, aF, fd, fe int32
	var aG, ff, fg, aH, fh, fi, fj, ac int32
	var fk, h3, h4, h5 int64
	_, _, _ = fE, fH, h2
	aI = 0
	fl = m.G0
	b = fl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	fk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	aJ = m.G1
	h3 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h5
	if l3 == aI {
		goto G
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto k
	}
	if aK == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 27538
	fE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto az
	}
	bH = Q + 6718
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	if l2 < 2 {
		goto aB
	}
	bI = 3
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	fF = m.G15
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, Q+124398, b)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fb {
		goto l
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fc
	if fc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto m
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fd {
		goto m
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	fj = m.G1
	Fn4106(m, fj+90955, 436, fj+3479)
	a = m.M
	ac = 0
f:
	m.G0 = b + 128
	return ac
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aD == 0 {
		goto e
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e9 {
		goto e
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fa
	if fa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 27538
	h0 = m.G15
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_Format(m, h1, aC+124398, b+32)
	a = m.M
	goto k
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bJ + 1
aD:
	fI = m.G5
	if B != fI {
		e = B
		goto aE
	}
	bK = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[74])))
	aU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[75])))
	fK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, aU, fK)
	a = m.M
	if R == 0 {
		goto aF
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		aW = R
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bL + 1
	aW = R
L:
	fQ = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < bO {
		goto M
	}
	fR = m.G5
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = bP
	if bP != 0 {
		goto M
	}
	fS = m.G5
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e = aW
aE:
	bQ = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[76])))
	bR = Fn4223(m, e, fU)
	a = m.M
	if bQ <= bR {
		goto aG
	}
	f = bQ
	g = e
	h = 473
a:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		i = f
		j = g
		k = h
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eN {
		i = f
		j = g
		k = h
		goto b
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eO
	if eO != 0 {
		i = f
		j = g
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	i = f
	j = g
	k = h
b:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eR {
		goto q
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eS
	if eS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto r
	}
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto r
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	eV = m.G1
	Fn4106(m, eV+90955, k, eV+3479)
	a = m.M
	ab = 0
	aw = j
aH:
	eW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eW {
		goto N
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eX
	if eX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ay == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB == 0 {
		ac = ab
		goto f
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		ac = ab
		goto f
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		ac = ab
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = ab
	goto f
G:
	switch l2 + -2 {
	case 0:
		aP = aI
		goto O
	case 1:
		goto aI
	default:
		goto ay
	}
H:
	fm = m.G1
	fn = Fn4198(m, l3, l1+l2<<2, b+64, b+96, l2, aK, fm+93776)
	a = m.M
	if fn < 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bp != 0 {
		ad = bp
		goto aJ
	}
	fo = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bq {
		goto aK
	}
	fp = m.G5
	*(*int32)(unsafe.Add(a, uint32(fp))) = bq + 1
aK:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	ad = br
aJ:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs != 0 {
		ae = bs
		goto aL
	}
	fq = m.G18
	bt = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < bt {
		goto aM
	}
	fr = m.G18
	*(*int32)(unsafe.Add(a, uint32(fr))) = bt + 1
aM:
	bu = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	ae = bu
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv != 0 {
		af = bv
		goto aN
	}
	fs = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bw {
		goto aO
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = bw + 1
aO:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	af = bx
aN:
	if 1 < uint32(l2) {
		I = af
		B = ad
		l = ae
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fu == 0 {
		e8 = l2
		goto K
	}
	aO = l2 + 1
	if aO == 2 {
		I = af
		B = ad
		l = ae
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b+96+aO<<2)))
	if fv == 0 {
		e8 = aO
		goto K
	}
	I = af
	B = ad
	l = ae
	goto g
I:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bo {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	goto H
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bn {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bn + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	goto I
ax:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	goto J
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	if aP != 0 {
		bD = aP
		goto aU
	}
	fw = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bB {
		goto aV
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bB + 1
aV:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	bD = bC
aU:
	fy = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < bE {
		goto aW
	}
	fz = m.G18
	*(*int32)(unsafe.Add(a, uint32(fz))) = bE + 1
aW:
	fA = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fA
	fB = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < bF {
		goto aX
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = bF + 1
aX:
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	fD = m.G18
	I = bG
	B = bD
	l = fD
	goto g
aI:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = by + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	aP = ag
	goto O
az:
	bH = Q + 7192
	goto aA
aB:
	bI = 2
	goto aC
aF:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto P
	}
	fL = m.G22
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, bM, fM)
	a = m.M
	if fN != 0 {
		goto aZ
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	fO = m.G5
	i = bN
	j = fO
	k = 472
	goto b
P:
	aV = Fn4119(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	fP = m.G5
	if aV != 0 {
		aW = aV
		goto L
	}
	i = 0
	j = fP
	k = 472
	goto b
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	if bR == 0 {
		goto a0
	}
	bS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[74])))
	aX = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[77])))
	fW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fV, aX, fW)
	a = m.M
	if S == 0 {
		goto a1
	}
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	cm = S
a3:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d = cm
a4:
	gk = m.G5
	if I == gk {
		goto R
	}
	cp = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[78])))
	cq = Fn4223(m, d, gm)
	a = m.M
	if cp <= cq {
		goto a5
	}
	f = cp
	g = d
	h = 477
	goto a
a0:
	bW = 0
	bX = 475
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[76])))
	bY = Fn4265(m, f1, e)
	a = m.M
	if bY < bW {
		f = bW
		g = e
		h = bX
		goto a
	}
	if bY == 0 {
		goto S
	}
	bZ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[74])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[77])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, f2, aZ, f3)
	a = m.M
	if T == 0 {
		goto a6
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = T
a8:
	b3 = 0
	b4 = Fn4266(m, e, U)
	a = m.M
	if b4 < b3 {
		f = b3
		g = e
		h = bX
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b5 {
		goto T
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	if b6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b7
	if b4 == b7 {
		goto S
	}
	d = e
	goto a4
a1:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto U
	}
	fX = m.G22
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, bU, fY)
	a = m.M
	if fZ != 0 {
		goto a9
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	i = bV
	j = e
	k = 474
	goto b
U:
	aY = Fn4119(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if aY != 0 {
		cm = aY
		goto a3
	}
	i = 0
	j = e
	k = 474
	goto b
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
S:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74])))
	a1 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[77])))
	f8 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, f7, a1, f8)
	a = m.M
	if V == b8 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		o = V
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ca + 1
	o = V
V:
	gc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[79])))
	gd = m.G5
	if a2 == gd {
		goto bb
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	gf = m.G27
	if cd == gf {
		goto W
	}
	if ge&268435456 == 0 {
		goto W
	}
bb:
	gg = m.Env.PyNumber_Remainder(m, a2, o)
	a = m.M
	C = gg
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	ce = 476
	if C == 0 {
		f = o
		g = e
		h = ce
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto X
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	gi = m.G9
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	J = Fn4115(m, gj, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ch {
		goto Y
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ci
	if ci != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cj
	if J == cj {
		f = a3
		g = e
		h = ce
		goto a
	}
	ah = 0
	Fn4154(m, J, ah, ah, ah)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	i = ah
	j = e
	k = 476
	goto b
a6:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aa
	}
	f4 = m.G22
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b1, f5)
	a = m.M
	if f6 != 0 {
		goto bd
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	i = b2
	j = e
	k = 475
	goto b
aa:
	a0 = Fn4119(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	if a0 != 0 {
		U = a0
		goto a8
	}
	i = 0
	j = e
	k = 475
	goto b
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
ab:
	f = 0
	g = e
	h = 476
	goto a
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto be
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cb, ga)
	a = m.M
	if gb == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cc = Fn4119(m, a1)
	a = m.M
	if cc == 0 {
		goto ab
	}
	o = cc
	goto V
W:
	gh = m.Env.PyUnicode_Format(m, a2, o)
	a = m.M
	C = gh
	goto bc
R:
	gs = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[80])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if cv == 0 {
		goto bf
	}
	gu = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, c, cu, I)
	a = m.M
	cw = gu
bg:
	cx = 0
	if cx <= cw {
		goto bh
	}
	f = cx
	g = d
	h = 479
	goto a
a5:
	if cq == 0 {
		goto R
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gp
	gq = m.G9
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	K = Fn4115(m, gr, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	cr = 478
	if K == 0 {
		i = a4
		j = d
		k = cr
		goto b
	}
	ai = 0
	Fn4154(m, K, ai, ai, ai)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	i = ai
	j = d
	k = cr
	goto b
bf:
	gv = m.Env.PyObject_SetAttr(m, c, cu, I)
	a = m.M
	cw = gv
	goto bg
bh:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	a5 = gw
bi:
	D = *(*int32)(unsafe.Add(a, uint32(a5)))
	if D == 0 {
		goto bj
	}
	gx = m.G5
	if D != gx {
		goto bk
	}
bj:
	cy = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if cy != 0 {
		a5 = cy
		goto bi
	}
	a6 = 0
	L = a6
	p = a6
	q = a6
bl:
	gz = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[82])))
	gA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cC == 0 {
		goto bm
	}
	gB = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, aS, cB)
	a = m.M
	r = gB
bn:
	if r == 0 {
		goto h
	}
	gD = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[83])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gE)+76))
	if cE == 0 {
		goto bo
	}
	gF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, r)
	a = m.M
	cF = gF
bp:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if cF < 0 {
		goto bq
	}
	if 1073741823 < ak {
		goto ad
	}
	cG = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	if p == cH {
		goto w
	}
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	cP = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[74])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[84])))
	gI = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, gH, a8, gI)
	a = m.M
	if W == cO {
		goto br
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	y = W
bt:
	gZ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[83])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if di == 0 {
		goto bu
	}
	g1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	N = g1
bv:
	if N != 0 {
		goto bw
	}
	dA = 0
bx:
	f = dA
	g = d
	h = 484
	goto a
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cz + 1
by:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cA + 1
bz:
	gy = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	L = D
	p = a7
	q = gy
	goto bl
bm:
	gC = m.Env.PyObject_GetAttr(m, aS, cB)
	a = m.M
	r = gC
	goto bn
c:
	f = v
	g = d
	h = w
	goto a
i:
	i = 0
	j = d
	k = as
	goto b
bA:
	dB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dB {
		goto ae
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	g9 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[85])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dE == 0 {
		goto bB
	}
	hb = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	s = hb
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	if s == 0 {
		eM = bg
		goto af
	}
	hd = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[82])))
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dG == 0 {
		goto bD
	}
	hf = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, s, dF)
	a = m.M
	z = hf
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto bF
	}
	as = 485
	goto i
bG:
	g5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[85])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(g6)+76))
	if dy == 0 {
		goto bH
	}
	g7 = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, c, dx, F)
	a = m.M
	dz = g7
bI:
	bg = 0
	if bg <= dz {
		goto bA
	}
	dA = bg
	goto bx
ag:
	i = dw
	j = d
	k = 484
	goto b
br:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto ah
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, df, gX)
	a = m.M
	if gY != 0 {
		goto bJ
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	dw = dg
	goto ag
h:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cS
	al = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if al == cS {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cV
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == cV {
		goto A
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	gJ = m.G4
	an = 481
	if cZ == cY {
		n = an
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if E == x {
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gK)+84))
	if c0&67108864 == 0 {
		goto bK
	}
	gL = Fn4120(m, E, x)
	a = m.M
	bc = gL
ai:
	if bc == 0 {
		n = an
		goto d
	}
B:
	bd = m.G1
	Fn4106(m, bd+90955, 481, bd+3479)
	a = m.M
	Fn4107(m, aj, b+124, b+116, b+120)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	gT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gT
	ao = 483
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	X = Fn4115(m, gV, b+68, -2147483647)
	a = m.M
	if X == c5 {
		n = ao
		goto d
	}
	be = 0
	Fn4154(m, X, be, be, be)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c6 {
		n = ao
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c7
	if c7 != 0 {
		n = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	n = ao
d:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = L
	if ap == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto D
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	Y = 0
	if q == Y {
		v = Y
		w = n
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		v = Y
		w = n
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		v = Y
		w = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	v = Y
	w = n
	goto c
bo:
	gG = m.Env.PyObject_SetAttr(m, c, cD, r)
	a = m.M
	cF = gG
	goto bp
bq:
	if 1073741823 < ak {
		goto h
	}
	cR = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto h
bK:
	gM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if -1 < gN {
		goto j
	}
	if -1 < c0 {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if gO&1073741824 == 0 {
		goto j
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gP&64 == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a9 == 0 {
		goto bL
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c1 < 1 {
		n = an
		goto d
	}
	ba = a9 + 16
	c2 = c1
bM:
	gQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if gQ == x {
		goto B
	}
	c3 = c2 + -1
	if c3 == 0 {
		n = an
		goto d
	}
	ba = ba + 4
	c2 = c3
	goto bM
j:
	gS = m.Env.PyErr_GivenExceptionMatches(m, E, x)
	a = m.M
	bc = gS
	goto ai
bL:
	bb = E
bN:
	if bb == 0 {
		goto bO
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c4 != x {
		bb = c4
		goto bN
	}
	goto B
bO:
	gR = m.G24
	bc = base.B2i32(x == gR)
	goto ai
ah:
	bf = Fn4119(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bf
	if bf != 0 {
		y = bf
		goto bt
	}
	as = 484
	goto i
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bu:
	g2 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	N = g2
	goto bv
bw:
	g3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g4 = m.G12
	if g3 == g4 {
		goto bP
	}
	O = 0
	Z = y
	dn = -2147483647
	do = b + 68
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	F = Fn4115(m, Z, do, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	if O == 0 {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dp {
		goto E
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	if dq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto aj
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ds
	if ds != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if F != 0 {
		goto bG
	}
	dw = dv
	goto ag
bP:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dj {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dj + 1
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dk {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dk + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	O = aq
	Z = ar
	dn = 2
	do = b + 64
	goto bQ
bH:
	g8 = m.Env.PyObject_SetAttr(m, c, dx, F)
	a = m.M
	dz = g8
	goto bI
bB:
	hc = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	s = hc
	goto bC
af:
	f = eM
	g = d
	h = 485
	goto a
bD:
	hg = m.Env.PyObject_GetAttr(m, s, dF)
	a = m.M
	z = hg
	goto bE
bF:
	dH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dH {
		goto am
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dI
	if dI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	hh = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[82])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dL == dJ {
		goto bT
	}
	hj = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, c, dK, z)
	a = m.M
	dM = hj
bU:
	dN = 0
	if dM < dN {
		eM = dN
		goto af
	}
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dO {
		goto an
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	hl = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[85])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dR == 0 {
		goto bV
	}
	hn = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, c, dQ)
	a = m.M
	t = hn
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t != 0 {
		goto bX
	}
	as = 486
	goto i
bT:
	hk = m.Env.PyObject_SetAttr(m, c, dK, z)
	a = m.M
	dM = hk
	goto bU
bV:
	ho = m.Env.PyObject_GetAttr(m, c, dQ)
	a = m.M
	t = ho
	goto bW
bX:
	hp = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[87])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dT == 0 {
		goto bY
	}
	hr = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, t, dS)
	a = m.M
	A = hr
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	dU = 486
	if A != 0 {
		goto b0
	}
	f = 0
	g = d
	h = dU
	goto a
bY:
	hs = m.Env.PyObject_GetAttr(m, t, dS)
	a = m.M
	A = hs
	goto bZ
b0:
	dV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dV {
		goto ao
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dW
	if dW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	ht = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[88])))
	hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hu)+76))
	if dZ == dX {
		goto b1
	}
	hv = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, c, dY, A)
	a = m.M
	d0 = hv
b2:
	bh = 0
	if d0 < bh {
		v = bh
		w = dU
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	d3 = 487
	if G == 0 {
		v = bh
		w = d3
		goto c
	}
	hx = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[89])))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hy)+76))
	if d5 == 0 {
		goto b3
	}
	hz = m.T0[d5].(func(*base.Module, int32, int32, int32) int32)(m, c, d4, G)
	a = m.M
	d6 = hz
b4:
	d7 = 0
	if d6 < d7 {
		v = d7
		w = d3
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aq:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	hB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hC = m.G26
	if hB != hC {
		goto b5
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bj = d
b7:
	hD = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[90])))
	hE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hE)+76))
	if ed == 0 {
		goto b8
	}
	hF = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, bj)
	a = m.M
	ee = hF
b9:
	ef = 0
	if ee < ef {
		eL = ef
		goto ar
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eg {
		goto as
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eh
	if eh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
as:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[91])))
	H = Fn4267(m, d, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	ei = 489
	if H == bl {
		v = bl
		w = ei
		goto c
	}
	hJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[92])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hK)+76))
	if ek == 0 {
		goto ca
	}
	hL = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, c, ej, H)
	a = m.M
	el = hL
cb:
	em = 0
	if el < em {
		v = em
		w = ei
		goto c
	}
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto at
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
	es = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[93])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hN)+76))
	if et == ep {
		goto cc
	}
	hO = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, c, es, er)
	a = m.M
	eu = hO
cd:
	ev = 0
	if ev <= eu {
		goto ce
	}
	f = ev
	g = d
	h = 490
	goto a
b1:
	hw = m.Env.PyObject_SetAttr(m, c, dY, A)
	a = m.M
	d0 = hw
	goto b2
b3:
	hA = m.Env.PyObject_SetAttr(m, c, d4, G)
	a = m.M
	d6 = hA
	goto b4
ar:
	f = eL
	g = d
	h = 488
	goto a
b5:
	bi = m.Env.PyNumber_Long(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	if bi == 0 {
		eL = ea
		goto ar
	}
	bj = bi
	goto b7
b8:
	hG = m.Env.PyObject_SetAttr(m, c, ec, bj)
	a = m.M
	ee = hG
	goto b9
ca:
	hM = m.Env.PyObject_SetAttr(m, c, ej, H)
	a = m.M
	el = hM
	goto cb
cc:
	hP = m.Env.PyObject_SetAttr(m, c, es, er)
	a = m.M
	eu = hP
	goto cd
ce:
	hQ = m.G18
	if l == hQ {
		goto au
	}
	hR = m.G17
	if l == hR {
		goto au
	}
	hS = m.G5
	if l != hS {
		goto cf
	}
au:
	hT = m.G18
	ey = base.B2i32(l == hT)
cg:
	if ey != 0 {
		goto ch
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ez + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	P = l
cj:
	hW = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[94])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(hX)+76))
	if eB == 0 {
		goto ck
	}
	hY = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, c, eA, P)
	a = m.M
	eC = hY
cl:
	eD = 0
	if eC < eD {
		eK = eD
		goto av
	}
	eE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eE {
		goto aw
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eF
	if eF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		eJ = eG
		goto cm
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH + 1
	eJ = eI
cm:
	ab = eJ
	aw = d
	goto aH
av:
	f = eK
	g = d
	h = 491
	goto a
cf:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ex < ew {
		eK = ew
		goto av
	}
	ey = ex
	goto cg
ch:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[95])))
	u = Fn4268(m, d, hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	if u == 0 {
		as = 491
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa < 1073741824 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
F:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	P = u
	goto cj
cn:
	*(*int32)(unsafe.Add(a, uint32(u))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	if aa == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto F
ck:
	hZ = m.Env.PyObject_SetAttr(m, c, eA, P)
	a = m.M
	eC = hZ
	goto cl
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, g1, b, g2, b8, b9, cU, g3, g4, K, bJ, g5, g6, g7, bK, cV int32
	var ca, cW, g8, cb, g9, aK, cX, bL, ha, hb, hc, cY, cZ, c0, hd, he int32
	var hf, c1, s, hg, hh, cc, cd, c2, c3, c4, c5, ai, aL, c6, c7, k int32
	var c8, c9, da, db, dc, hi, hj, dd, de, df, dg, dh, bM, bN, hk, di int32
	var dj, hl, ce, bO, bP, bQ, dk, bR, d, aM, aN, cf, n, o, L, i int32
	var dl, hm, hn, dm, ho, cg, dn, ch, do, ci, dp, cj, dq, dr, hp, hq int32
	var hr, ds, dt, du, hs, ck, ht, aO, dv, dw, hu, hv, hw, dx, t, hx int32
	var dy, hy, dz, hz, hA, aP, dA, dB, C, dC, hB, bS, hC, dD, hD, hE int32
	var dE, dF, dG, c, dH, dI, dJ, hF, dK, hG, dL, hH, hI, l, cl, dM int32
	var dN, hJ, hK, j, dO, cm, dP, dQ, dR, dS, dT, hL, dU, hM, dV, hN int32
	var hO, h, dW, dX, hP, cn, hQ, aQ, dY, dZ, hR, hS, hT, d0, u, hU int32
	var d1, hV, d2, hW, hX, aj, d3, d4, d5, hY, hZ, e, d6, d7, d8, d9 int32
	var ea, eb, ak, ec, ed, h0, ee, h1, co, h2, aR, ef, eg, h3, h4, h5 int32
	var h6, h7, eh, v, h8, ei, h9, ej, ia, ib, w, ek, ic, el, em, en int32
	var id, ie, cp, cq, eo, ep, eq, er, aS, es, al, et, p, eu, ev, ew int32
	var ex, ig, ih, ii, ij, ik, ey, il, ez, eA, eB, im, eC, eD, in, io int32
	var eE, ip, cr, iq, aT, eF, eG, ir, is, it, eH, x, iu, eI, iv, eJ int32
	var iw, ix, bT, eK, eL, aU, eM, eN, eO, cs, eP, iy, ct, iz, aV, eQ int32
	var eR, iA, iB, iC, iD, iE, eS, y, iF, eT, iG, eU, iH, iI, q, iJ int32
	var cu, eV, eW, eX, iK, cv, iL, aW, eY, eZ, iM, iN, iO, e0, z, iP int32
	var iQ, cw, cx, e1, e2, e3, e4, aX, am, e5, e6, aY, e7, e8, e9, fa int32
	var iR, iS, cy, cz, fb, fc, fd, fe, an, aZ, ff, fg, f, fh, fi, fj int32
	var fk, fl, fm, iT, iU, iV, iW, iX, fn, iY, fo, iZ, i0, i1, fp, D int32
	var i2, i3, cA, cB, fq, fr, fs, ft, cC, a0, fu, fv, ao, fw, fx, i4 int32
	var cD, i5, fy, fz, fA, fB, fC, g, i6, i7, i8, E, i9, fD, ja, fE int32
	var jb, jc, A, cE, fF, fG, jd, je, cF, cG, fH, fI, fJ, fK, a1, cH int32
	var fL, fM, r, fN, fO, jf, jg, jh, ji, jj, fP, fQ, jk, fR, fS, fT int32
	var jl, jm, jn, F, jo, fU, jp, fV, jq, jr, bU, js, fW, fX, fY, jt int32
	var a2, ju, fZ, jv, jw, cI, f0, jx, a3, jy, f1, jz, jA, f2, f3, f4 int32
	var cJ, cK, bV, cL, cM, bW, cN, cO, cP, bX, a4, bY, bZ, f5, f6, f7 int32
	var f8, f9, ga, N, O, P, Q, R, S, T, gb, gc, b0, gd, ap, aq int32
	var ar, as, at, au, av, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, a5, a6, a7, a8, a9, ba, bb, bc int32
	var cQ, gy, U, V, W, X, Y, Z, gz, gA, gB, gC, gD, gE, gF, gG int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, gH, gI, aw, ax, ay, az, aA int32
	var aB, aC, aD, bm, bn, bo, bp, bq, br, bs, bt, bu, gJ, gK, aa, ab int32
	var ac, ad, ae, af, ag, ah, gL, gM, gN, gO, bv, bw, bx, by, bz, bA int32
	var aE, aF, aG, aH, aI, aJ, b1, b2, b3, b4, cR, b5, b6, gP, cS, bB int32
	var bC, bD, bE, bF, bG, gQ, gR, B, G, H, I, J, gS, gT, gU, gV int32
	var gW, gX, b7, gY, gZ, g0, bH, bI int32
	var jB int64
	_, _ = g7, hc
	cT = 0
	g1 = m.G0
	b = g1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	g2 = m.G1
	jB = *(*int64)(unsafe.Add(a, uint32(g2)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jB
	if l3 == cT {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto b
	}
	if b8 == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + 19947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL + 124857
	ha = m.G15
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bL+124398, b)
	a = m.M
b:
	g0 = m.G1
	Fn5680(m, g0+19911, 361, g0+3791)
	a = m.M
	bH = b
	bI = 0
f:
	m.G0 = bH + 80
	return bI
c:
	if G == 0 {
		goto k
	}
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto k
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if I == 0 {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto l
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gW {
		goto m
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gX
	if gX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if b7 == 0 {
		bH = B
		bI = H
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gY {
		bH = B
		bI = H
		goto f
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gZ
	if gZ != 0 {
		bH = B
		bI = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bH = B
	bI = H
	goto f
n:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gQ {
		B = bC
		G = bD
		H = bE
		I = bF
		J = bG
		goto c
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gR
	if gR != 0 {
		B = bC
		G = bD
		H = bE
		I = bF
		J = bG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	B = bC
	G = bD
	H = bE
	I = bF
	J = bG
	goto c
o:
	gP = m.G1
	Fn5680(m, gP+19911, cR, gP+3791)
	a = m.M
	cS = 0
	if b2 == cS {
		B = b3
		G = b4
		H = cS
		I = b5
		J = b6
		goto c
	}
	bB = b2
	bC = b3
	bD = b4
	bE = cS
	bF = b5
	bG = b6
	goto n
p:
	b1 = 0
	b2 = b1
	b3 = b
	b4 = b1
	cR = 369
	b5 = b1
	b6 = b1
	goto o
q:
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hh = m.G12
	if hg == hh {
		goto aR
	}
	ai = 0
	aL = s
	c6 = b + 68
	c7 = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	k = Fn5667(m, aL, c6, c7)
	a = m.M
	if ai == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	da = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < da {
		goto L
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = db
	if db != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if k == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hi = m.G14
	if dc == hi {
		goto aT
	}
	hj = m.G13
	if dc != hj {
		goto aU
	}
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if dd <= 1073741823 {
		goto aV
	}
	bR = 0
	d = k
	aM = 0
s:
	aN = b + 68
	cf = 0
	n = cf
	o = cf
	L = bR
	i = cf
	dl = 1
aW:
	if aM != 0 {
		goto aX
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = m.G14
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hm != hn {
		goto aY
	}
	if dm <= L {
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ho+L<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dn < 1073741824 {
		ci = cg
		dp = dn
		goto M
	}
	cj = cg
N:
	c = cj
	dH = L + 1
aZ:
	if n == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	hF = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[97])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dL == 0 {
		goto a0
	}
	hH = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	l = hH
a1:
	cl = 0
	if l == cl {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dM + 1
a2:
	dN = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483646), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto u
	}
	cm = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		dQ = cm
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP
a3:
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto O
	}
	if dl&1 != 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto v
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	hL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[97])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dV == 0 {
		goto a4
	}
	hN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	h = hN
a5:
	if h == 0 {
		gy = cl
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
a6:
	dX = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[100])))
	cn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[101])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, hP, cn, hQ)
	a = m.M
	if aQ == 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		u = aQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dY + 1
	u = aQ
Q:
	hU = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[102])))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if d2 == 0 {
		goto a8
	}
	hW = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, u, d1)
	a = m.M
	aj = hW
a9:
	if aj != 0 {
		goto ba
	}
	ap = h
	aq = h
	ar = u
	as = d
	at = 372
	au = i
	av = 0
w:
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ge {
		gq = c
		gr = ap
		gs = ar
		gt = as
		gu = at
		gv = j
		gw = au
		gx = av
		goto bb
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gf
	if gf != 0 {
		a5 = c
		a6 = ar
		a7 = ap
		a8 = as
		a9 = at
		ba = j
		bb = au
		bc = av
		goto x
	}
	gg = c
	gh = ap
	gi = aq
	gj = ar
	gk = as
	gl = at
	gm = j
	gn = au
	gp = av
bc:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	gq = gg
	gr = gh
	gs = gj
	gt = gk
	gu = gl
	gv = gm
	gw = gn
	gx = gp
bb:
	a5 = gq
	a6 = gs
	a7 = gr
	a8 = gt
	a9 = gu
	ba = gv
	bb = gw
	bc = gx
x:
	cQ = 0
	if a8 == cQ {
		aw = a5
		ax = cQ
		ay = a6
		az = a7
		aA = a9
		aB = ba
		aC = bb
		aD = bc
		goto h
	}
	bd = a5
	be = cQ
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
R:
	gH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gH {
		aw = bd
		ax = be
		ay = bf
		az = bg
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gI
	if gI != 0 {
		aw = bd
		ax = be
		ay = bf
		az = bg
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aw = bd
	ax = be
	ay = bf
	az = bg
	aA = bi
	aB = bj
	aC = bk
	aD = bl
h:
	if az == 0 {
		aa = aw
		ab = ax
		ac = b
		ad = ay
		ae = aA
		af = aB
		ag = aC
		ah = aD
		goto y
	}
	bm = aw
	bn = ax
	bo = b
	bp = ay
	bq = az
	br = aA
	bs = aB
	bt = aC
	bu = aD
S:
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gJ {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = br
		af = bs
		ag = bt
		ah = bu
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gK
	if gK != 0 {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = br
		af = bs
		ag = bt
		ah = bu
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = br
	af = bs
	ag = bt
	ah = bu
y:
	if ad == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto z
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ab == 0 {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gN {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO
	if gO != 0 {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bv = aa
	bw = ac
	bx = ae
	by = af
	bz = ag
	bA = ah
i:
	aE = bv
	aF = bw
	aG = by
	aH = bx
	aI = bz
	aJ = bA
d:
	b2 = aE
	b3 = aF
	b4 = aG
	cR = aH
	b5 = aI
	b6 = aJ
	goto o
bd:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto be
	}
	hd = m.G22
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, c0, he)
	a = m.M
	if hf == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	c1 = Fn5683(m, cb)
	a = m.M
	if c1 == 0 {
		goto p
	}
	s = c1
	goto q
bf:
	if K == 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
A:
	cW = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[100])))
	cb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[103])))
	g9 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, g8, cb, g9)
	a = m.M
	if aK == 0 {
		goto bd
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cX {
		s = aK
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + 1
	s = aK
	goto q
J:
	if l2 != 1 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	ca = bK
	goto A
K:
	g3 = m.G1
	g4 = Fn5882(m, l3, l1+l2<<2, b+64, b+60, l2, b8, g3+19947)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g4 < 0 {
		goto bf
	}
	if l2 != 0 {
		ca = K
		goto A
	}
	if K != 0 {
		ca = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 19947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 124857
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bJ+124398, b+32)
	a = m.M
	goto b
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cU {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = cU + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	goto K
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = c2 + 1
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = c3 + 1
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ai = cd
	aL = cc
	c6 = b + 64
	c7 = 2
	goto aS
U:
	gG = 0
	bd = gz
	be = gG
	bf = gG
	bg = gA
	bh = gB
	bi = gC
	bj = gD
	bk = gE
	bl = gF
	goto R
a:
	gz = U
	gA = 0
	gB = V
	gC = W
	gD = X
	gE = Y
	gF = Z
	goto U
O:
	U = c
	V = d
	W = 371
	X = o
	Y = i
	Z = cl
	goto a
P:
	U = c
	V = d
	W = 372
	X = j
	Y = i
	Z = gy
	goto a
V:
	gd = 0
	ap = h
	aq = h
	ar = gd
	as = d
	at = 372
	au = i
	av = gd
	goto w
e:
	gb = *(*int32)(unsafe.Add(a, uint32(O)))
	if gb <= 1073741823 {
		goto bk
	}
	a5 = N
	a6 = 0
	a7 = 0
	a8 = P
	a9 = Q
	ba = R
	bb = S
	bc = T
	goto x
W:
	N = f5
	O = f6
	P = f7
	Q = f8
	R = f9
	S = ga
	T = 0
	goto e
X:
	if 1073741823 < ce {
		bR = bO
		d = bP
		aM = bQ
		goto s
	}
	dk = ce + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		bR = bO
		d = bP
		aM = bQ
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bR = bO
	d = bP
	aM = bQ
	goto s
aU:
	dg = 369
	dh = 0
	bM = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if bM != 0 {
		goto bl
	}
	bN = 0
	N = dh
	O = k
	P = bN
	Q = dg
	R = bN
	S = bN
	T = bN
	goto e
aV:
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	df = 0
	ce = de
	bO = df
	bP = k
	bQ = df
	goto X
bl:
	hk = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if di == 0 {
		dj = 0
		f5 = dh
		f6 = k
		f7 = bM
		f8 = dg
		f9 = dj
		ga = dj
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = hl
	bO = -1
	bP = bM
	bQ = di
	goto X
bm:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	in = m.G5
	io = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[100])))
	if j == in {
		goto bn
	}
	ip = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[101])))
	iq = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, eE, cr, iq)
	a = m.M
	if aT == 0 {
		goto bo
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eF {
		x = aT
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eF + 1
	x = aT
Z:
	iu = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[102])))
	iv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eJ == 0 {
		goto bp
	}
	iw = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, x, eI)
	a = m.M
	bT = iw
bq:
	if bT != 0 {
		goto br
	}
	U = c
	V = x
	W = 380
	X = j
	Y = e
	Z = ak
	goto a
aa:
	U = n
	V = dF
	W = dG
	X = o
	Y = i
	Z = 0
	goto a
g:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	du = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[100])))
	ck = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[101])))
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hs, ck, ht)
	a = m.M
	if aO == 0 {
		goto bs
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		t = aO
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dv + 1
	t = aO
ac:
	hx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[102])))
	hy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dz == 0 {
		goto bt
	}
	hz = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, t, dy)
	a = m.M
	aP = hz
bu:
	if aP != 0 {
		goto bv
	}
	dF = t
	dG = 376
	goto aa
aX:
	dq = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dq != 0 {
		c = dq
		dH = L
		goto aZ
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto g
	}
	hp = m.G25
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = Fn5704(m, dr, hq)
	a = m.M
	if hr != 0 {
		goto bw
	}
	dF = d
	dG = 369
	goto aa
M:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dp + 1
	cj = ci
	goto N
aY:
	if dm <= L {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+16+L<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < do {
		cj = ch
		goto N
	}
	ci = ch
	dp = do
	goto M
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ad:
	b2 = n
	b3 = b
	b4 = o
	cR = 376
	b5 = i
	b6 = 0
	goto o
bs:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bx
	}
	hu = m.G22
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dw, hv)
	a = m.M
	if hw == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dx = Fn5683(m, ck)
	a = m.M
	if dx == 0 {
		goto ad
	}
	t = dx
	goto ac
bt:
	hA = m.Env.PyObject_GetAttr(m, t, dy)
	a = m.M
	aP = hA
	goto bu
bv:
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	C = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if C == 0 {
		dC = 0
		N = n
		O = aP
		P = dC
		Q = 376
		R = o
		S = i
		T = dC
		goto e
	}
	hB = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(hB)))
	if bS < 1073741824 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aP
	hC = m.G17
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = hC
af:
	hE = m.G17
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = hE
	dE = 0
	if n != 0 {
		bB = n
		bC = b
		bD = o
		bE = C
		bF = i
		bG = dE
		goto n
	}
	B = b
	G = o
	H = C
	I = i
	J = dE
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aP
	dD = m.G17
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(dD))) = bS + 1
	if bS == 1073741823 {
		goto af
	}
	hD = m.G17
	*(*int32)(unsafe.Add(a, uint32(hD))) = bS + 2
	goto af
a0:
	hI = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	l = hI
	goto a1
a4:
	hO = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	h = hO
	goto a5
a7:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bz
	}
	hR = m.G22
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dZ, hS)
	a = m.M
	if hT == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	d0 = Fn5683(m, cn)
	a = m.M
	if d0 == 0 {
		goto V
	}
	u = d0
	goto Q
a8:
	hX = m.Env.PyObject_GetAttr(m, u, d1)
	a = m.M
	aj = hX
	goto a9
ba:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	d5 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto ah
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ea {
		goto aj
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	ak = 0
	if e == ak {
		gy = ak
		goto P
	}
	if i == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	h0 = m.G5
	if j != h0 {
		goto ak
	}
	ee = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[100])))
	co = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[105])))
	h2 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, h1, co, h2)
	a = m.M
	if aR == 0 {
		goto bA
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ef {
		v = aR
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef + 1
	v = aR
al:
	h8 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[106])))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if ej == 0 {
		goto bB
	}
	ia = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, v, ei)
	a = m.M
	w = ia
bC:
	ek = 373
	ic = m.G5
	if w != 0 {
		goto bD
	}
	el = 0
	bd = c
	be = v
	bf = el
	bg = el
	bh = d
	bi = ek
	bj = ic
	bk = e
	bl = ak
	goto R
ak:
	goto bm
bA:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto am
	}
	h3 = m.G22
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.G5
	h6 = m.Env.PyErr_GivenExceptionMatches(m, eg, h4)
	a = m.M
	if h6 != 0 {
		goto bE
	}
	U = c
	V = d
	W = 373
	X = h5
	Y = e
	Z = ak
	goto a
am:
	h7 = m.G5
	eh = Fn5683(m, co)
	a = m.M
	if eh != 0 {
		v = eh
		goto al
	}
	U = c
	V = d
	W = 373
	X = h7
	Y = e
	Z = ak
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bB:
	ib = m.Env.PyObject_GetAttr(m, v, ei)
	a = m.M
	w = ib
	goto bC
bD:
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	id = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ie = m.G12
	if id == ie {
		goto bF
	}
	aS = w
	es = -2147483647
	al = 0
	et = aN
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	p = Fn5667(m, aS, et, es)
	a = m.M
	if al == 0 {
		goto C
	}
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto C
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ev
	if ev != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		goto ao
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ao:
	ig = m.G5
	if p != 0 {
		goto bH
	}
	U = c
	V = d
	W = ek
	X = ig
	Y = e
	Z = 0
	goto a
bF:
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eo {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eo + 1
bI:
	ep = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ep {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ep + 1
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto ap
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	aS = cp
	es = 2
	al = cq
	et = b + 64
	goto bG
bH:
	ih = m.G18
	if p == ih {
		goto aq
	}
	ii = m.G17
	if p == ii {
		goto aq
	}
	ij = m.G5
	if p != ij {
		goto bK
	}
aq:
	ik = m.G18
	ez = base.B2i32(p == ik)
bL:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto ar
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	im = m.G5
	if ez != 0 {
		n = c
		o = im
		L = dH
		i = e
		dl = 0
		goto aW
	}
	goto ak
bK:
	ey = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	il = m.G5
	if 0 <= ey {
		ez = ey
		goto bL
	}
	f5 = c
	f6 = p
	f7 = d
	f8 = 373
	f9 = il
	ga = e
	goto W
as:
	bv = c
	bw = b
	bx = 380
	by = j
	bz = e
	bA = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = bX
	bB = c
	bC = b
	bD = j
	bE = a4
	bF = bY
	bG = bZ
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(bW))) = cM + 1
	bX = bW
	a4 = cN
	bY = cO
	bZ = cP
	goto j
bn:
	iy = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[105])))
	iz = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, eE, ct, iz)
	a = m.M
	if aV == 0 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		y = aV
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eQ + 1
	y = aV
at:
	iF = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[107])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eU == 0 {
		goto bN
	}
	iH = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, y, eT)
	a = m.M
	q = iH
bO:
	iJ = m.G5
	if q != 0 {
		goto bP
	}
	cu = 0
	bm = c
	bn = cu
	bo = b
	bp = cu
	bq = y
	br = 382
	bs = iJ
	bt = e
	bu = cu
	goto S
bo:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto bQ
	}
	ir = m.G22
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eG, is)
	a = m.M
	if it == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eH = Fn5683(m, cr)
	a = m.M
	if eH == 0 {
		goto as
	}
	x = eH
	goto Z
bp:
	ix = m.Env.PyObject_GetAttr(m, x, eI)
	a = m.M
	bT = ix
	goto bq
br:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	aU = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aU == 0 {
		eM = 0
		N = c
		O = bT
		P = eM
		Q = 380
		R = j
		S = e
		T = eM
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eN + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = j
	eO = 0
	cs = m.G17
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741824 <= eP {
		bX = cs
		a4 = aU
		bY = e
		bZ = eO
		goto j
	}
	cM = eP
	bW = cs
	cN = aU
	cO = e
	cP = eO
	goto D
E:
	aE = c
	aF = b
	aG = cL
	aH = 382
	aI = e
	aJ = 0
	goto d
bM:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto bS
	}
	iA = m.G22
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.G5
	iD = m.Env.PyErr_GivenExceptionMatches(m, eR, iB)
	a = m.M
	if iD == 0 {
		cL = iC
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	iE = m.G5
	eS = Fn5683(m, ct)
	a = m.M
	if eS == 0 {
		cL = iE
		goto E
	}
	y = eS
	goto at
bN:
	iI = m.Env.PyObject_GetAttr(m, y, eT)
	a = m.M
	q = iI
	goto bO
bP:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eX = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[100])))
	cv = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[108])))
	iL = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iK, cv, iL)
	a = m.M
	if aW == 0 {
		goto bT
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		z = aW
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eY + 1
	z = aW
aw:
	iP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iQ = m.G12
	if iP == iQ {
		goto bU
	}
	aX = z
	am = 0
	e5 = -2147483647
	e6 = aN
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aY = Fn5667(m, aX, e6, e5)
	a = m.M
	if am == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ax:
	if aY == 0 {
		goto G
	}
	iR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iS = m.G12
	if iR == iS {
		goto bW
	}
	an = 0
	aZ = q
	ff = -2147483647
	fg = aN
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	f = Fn5667(m, aZ, fg, ff)
	a = m.M
	if an == 0 {
		goto H
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto H
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ay:
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	iT = m.G5
	if f == 0 {
		cL = iT
		goto E
	}
	iU = m.G18
	if f == iU {
		goto aA
	}
	iV = m.G17
	if f == iV {
		goto aA
	}
	iW = m.G5
	if f != iW {
		goto bY
	}
aA:
	iX = m.G18
	fo = base.B2i32(f == iX)
bZ:
	if fo == 0 {
		g = e
		goto aB
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[109])))
	i1 = m.G5
	fp = 384
	D = Fn5661(m, i0)
	a = m.M
	if D == 0 {
		cJ = i1
		cK = fp
		goto I
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i3 = m.G12
	if i2 == i3 {
		goto b0
	}
	cC = 0
	a0 = D
	fu = -2147483647
	fv = aN
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	ao = Fn5667(m, a0, fv, fu)
	a = m.M
	Fn5630(m, cC)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	i4 = m.G5
	if ao == 0 {
		cJ = i4
		cK = fp
		goto I
	}
	cD = 0
	i5 = m.G5
	fy = Fn5877(m, ao, cD, cD)
	a = m.M
	if fy != 0 {
		goto b2
	}
	gz = c
	gA = cD
	gB = ao
	gC = 384
	gD = i5
	gE = e
	gF = f
	goto U
G:
	bV = 0
	ap = bV
	aq = q
	ar = bV
	as = bV
	at = 382
	au = e
	av = bV
	goto w
bT:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto b3
	}
	iM = m.G22
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eZ, iN)
	a = m.M
	if iO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	e0 = Fn5683(m, cv)
	a = m.M
	if e0 == 0 {
		goto G
	}
	z = e0
	goto aw
bU:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e1 + 1
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e2 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e2 + 1
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	aX = cw
	am = cx
	e5 = 2
	e6 = b + 64
	goto bV
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fb {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fb + 1
b6:
	fc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fc + 1
b7:
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fd {
		goto aE
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fe
	if fe != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	an = cz
	aZ = cy
	ff = 2
	fg = b + 64
	goto bX
I:
	aE = c
	aF = b
	aG = cJ
	aH = cK
	aI = e
	aJ = f
	goto d
bY:
	fn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	iY = m.G5
	if 0 <= fn {
		fo = fn
		goto bZ
	}
	cJ = iY
	cK = 383
	goto I
aB:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[105])))
	i8 = m.G5
	E = Fn5661(m, i7)
	a = m.M
	if E == 0 {
		f4 = i8
		goto aF
	}
	i9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[110])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if fE == 0 {
		goto b8
	}
	jb = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, E, fD)
	a = m.M
	A = jb
b9:
	if A != 0 {
		goto ca
	}
	cE = 0
	ap = cE
	aq = E
	ar = cE
	as = cE
	at = 387
	au = g
	av = f
	goto w
b0:
	cA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fq {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fq + 1
cb:
	fr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fr {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fr + 1
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fs {
		goto aG
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ft
	if ft != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	cC = cB
	a0 = cA
	fu = 2
	fv = b + 64
	goto b1
b2:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto aH
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fB {
		goto aI
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fC
	if fC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	g = fy
	goto aB
aF:
	aE = c
	aF = b
	aG = f4
	aH = 387
	aI = g
	aJ = f
	goto d
b8:
	jc = m.Env.PyObject_GetAttr(m, E, fD)
	a = m.M
	A = jc
	goto b9
ca:
	fF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	jd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	je = m.G12
	if jd == je {
		goto cd
	}
	a1 = A
	cH = 0
	fL = -2147483647
	fM = aN
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	r = Fn5667(m, a1, fM, fL)
	a = m.M
	Fn5630(m, cH)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aK:
	jf = m.G5
	if r == 0 {
		f4 = jf
		goto aF
	}
	jg = m.G18
	if r == jg {
		goto aL
	}
	jh = m.G17
	if r == jh {
		goto aL
	}
	ji = m.G5
	if r != ji {
		goto cf
	}
aL:
	jj = m.G18
	fR = base.B2i32(r == jj)
cg:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto aM
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	if fR == 0 {
		goto ch
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[101])))
	jn = m.G5
	F = Fn5661(m, jm)
	a = m.M
	if F != 0 {
		goto ci
	}
	aE = c
	aF = b
	aG = jn
	aH = 388
	aI = g
	aJ = f
	goto d
cd:
	cF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fH {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fH + 1
cj:
	fI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fI + 1
ck:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	a1 = cF
	cH = cG
	fL = 2
	fM = b + 64
	goto ce
cf:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	jk = m.G5
	if fP <= fQ {
		fR = fQ
		goto cg
	}
	aw = c
	ax = 0
	ay = fP
	az = r
	aA = 387
	aB = jk
	aC = g
	aD = f
	goto h
ch:
	jx = m.G5
	a3 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a3 != 0 {
		goto cl
	}
	aE = c
	aF = b
	aG = jx
	aH = 389
	aI = g
	aJ = f
	goto d
ci:
	jo = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[102])))
	jp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fV == 0 {
		goto cm
	}
	jq = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, F, fU)
	a = m.M
	bU = jq
cn:
	js = m.G5
	if bU != 0 {
		goto co
	}
	fW = 0
	bm = c
	bn = fW
	bo = b
	bp = fW
	bq = F
	br = 388
	bs = js
	bt = g
	bu = f
	goto S
cm:
	jr = m.Env.PyObject_GetAttr(m, F, fU)
	a = m.M
	bU = jr
	goto cn
co:
	fX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	jt = m.G5
	a2 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a2 == 0 {
		N = c
		O = bU
		P = 0
		Q = 388
		R = jt
		S = g
		T = f
		goto e
	}
	ju = m.G18
	fZ = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < fZ {
		goto cp
	}
	jv = m.G18
	*(*int32)(unsafe.Add(a, uint32(jv))) = fZ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = bU
	jw = m.G18
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = jw
	cI = m.G17
	f0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if f0 < 1073741824 {
		cM = f0
		bW = cI
		cN = a2
		cO = g
		cP = f
		goto D
	}
	bX = cI
	a4 = a2
	bY = g
	bZ = f
	goto j
cl:
	jy = m.G17
	f1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < f1 {
		goto cq
	}
	jz = m.G17
	*(*int32)(unsafe.Add(a, uint32(jz))) = f1 + 1
cq:
	jA = m.G17
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = jA
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = g
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f3 < 1073741824 {
		cM = f3
		bW = f
		cN = a3
		cO = g
		cP = f
		goto D
	}
	bX = f
	a4 = a3
	bY = g
	bZ = f
	goto j
bk:
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gc
	b0 = 0
	if gc != 0 {
		a5 = N
		a6 = b0
		a7 = b0
		a8 = P
		a9 = Q
		ba = R
		bb = S
		bc = T
		goto x
	}
	gg = N
	gh = b0
	gi = O
	gj = b0
	gk = P
	gl = Q
	gm = R
	gn = S
	gp = T
	goto bc
}
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, bk, fe, as, bl, aM, bm, aN, bn, ff, fg, aO, bo, aP, bp int32
	var at, fh, fi, fj, fk, fl, bq, aQ, aR, br, fm, bs, bt, aS, O, P int32
	var fn, fo, fp, fq, bu, f, i, bv, bw, fr, fs, bx, ft, fu, fv, z int32
	var aT, by, fw, aU, fx, aa, bz, bA, fy, fz, fA, bB, t, fB, fC, fD int32
	var fE, bC, fF, bD, aV, bE, fG, fH, au, aW, bF, bG, bH, bI, bJ, ab int32
	var bK, bL, fI, fJ, fK, av, bM, bN, aX, bO, bP, bQ, bR, c, bS, fL int32
	var bT, fM, bU, fN, fO, o, bV, bW, fP, fQ, D, A, bX, aY, bY, bZ int32
	var b0, b1, fR, b2, b3, E, fS, b4, b5, fT, fU, b6, g, fV, b7, b8 int32
	var F, b9, ca, cb, aw, fW, G, cc, fX, ax, aZ, cd, ce, cf, cg, ac int32
	var Q, ch, ci, cj, ad, ck, cl, cm, cn, co, cp, cq, cr, cs, ay, fY int32
	var a0, H, fZ, ct, a1, cu, a2, cv, f0, I, j, k, cw, cx, f1, f2 int32
	var cy, f3, f4, f5, R, f6, f7, p, cz, cA, cB, cC, cD, cE, f8, f9 int32
	var S, cF, a3, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ga, cR int32
	var gb, cS, gc, cT, cU, cV, T, U, V, W, gd, cW, ge, gf, gg, cX int32
	var gh, gi, gj, gk, q, cY, cZ, c0, c1, gl, gm, gn, gp, gq, a4, c2 int32
	var c3, gr, a5, c4, az, c5, c6, c7, c8, ae, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, aA, dk, dl, dm, dn, do, a6, dp, dq, a7, gs int32
	var gt, dr, gu, gv, gw, gx, X, ds, dt, du, dv, dw, dx, gy, gz, dy int32
	var dz, e, gA, gB, gC, gD, dA, dB, dC, dD, J, af, d, a8, dE, gE int32
	var gF, dF, dG, dH, ag, dI, dJ, gG, gH, r, dK, dL, dM, dN, dO, dP int32
	var gI, gJ, h, dQ, a9, dR, dS, dT, ba, ah, dU, dV, dW, dX, dY, gK int32
	var bb, gL, ai, dZ, d0, gM, gN, gO, d1, bc, B, gP, gQ, gR, gS, gT int32
	var gU, gV, d2, d3, gW, d4, d5, K, d6, d7, gX, gY, gZ, g0, g1, Y int32
	var Z, d8, d9, bd, be, ea, eb, L, aj, aB, aC, g2, g3, bf, ec, ed int32
	var ee, ef, eg, eh, ei, C, N, ej, ek, g4, g5, g6, el, g7, g8, em int32
	var ak, en, eo, ep, eq, er, bg, es, bh, et, eu, ev, ew, ex, ey, bi int32
	var s, bj, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aD, u, v, l int32
	var w, x, n, y, aE, eJ, eK, aF, eL, eM, eN, eO, aG, eP, eQ, eR int32
	var eS, eT, al, am, an, ao, ap, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, aH, e4, e5, aI, e6, e7, aq, aJ, g9, ha, hb, aK, e8, e9, aL int32
	var fa, fb, fc, ar int32
	var hc int64
	_, _, _ = fj, g6, hb
	fd = m.G0
	b = fd - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	hc = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hc
	if l3 == 0 {
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto T
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto U
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 77216
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 27538
	fh = m.G15
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, at+124398, b+16)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	fc = m.G1
	Fn8736(m, fc+77176, 1966, fc+3760)
	a = m.M
	ar = 0
h:
	m.G0 = b + 112
	return ar
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e8 {
		goto g
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	if e9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 77216
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 27538
	g9 = m.G15
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aJ+124398, b+48)
	a = m.M
	goto f
aI:
	aq = O + 2
	goto c
aJ:
	aq = O + 3
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fr = m.G16
	fs = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[113])))
	if bw == fr {
		goto aK
	}
	ft = m.G35
	if bw != ft {
		goto aL
	}
aK:
	fu = Fn8894(m, i, bx)
	a = m.M
	z = fu
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if z != 0 {
		goto aN
	}
	eE = 1976
aO:
	eF = 0
	eG = eF
	eH = eE
	eI = eF
aP:
	aD = 0
	u = aD
	v = aD
	l = eG
	w = aD
	x = eH
	n = eI
	y = aD
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eL {
		goto m
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eM
	if eM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto p
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	eT = m.G1
	Fn8736(m, eT+77176, x, eT+3760)
	a = m.M
	al = u
	am = v
	an = 0
	ao = w
	ap = y
aQ:
	if z == 0 {
		goto q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if am == 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ap == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		ar = an
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		ar = an
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		ar = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ar = an
	goto h
V:
	bq = (2 - l2) & 3
	if bq == 0 {
		aS = l2
		goto aR
	}
	aQ = l2
	aR = b + 72 + l2<<2
	br = bq
aS:
	fm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fm == 0 {
		aq = aQ
		goto c
	}
	bs = aQ + 1
	bt = br + -1
	if bt != 0 {
		aQ = bs
		aR = aR + 4
		br = bt
		goto aS
	}
	aS = bs
aR:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = aS
	P = b + 72 + aS<<2
aT:
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if fn == 0 {
		aq = O
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fo != 0 {
		goto aU
	}
	aq = O + 1
	goto c
aF:
	fk = m.G1
	fl = Fn8873(m, l3, bl, b+80, b+72, l2, as, fk+77216)
	a = m.M
	if fl < 0 {
		goto f
	}
	goto V
T:
	if l2 != 2 {
		goto aH
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bp + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	goto i
U:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bn + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	ff = m.G1
	fg = Fn8873(m, l3, bl, b+80, b+72, l2, as, ff+77216)
	a = m.M
	if fg < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto U
aU:
	fp = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fp == 0 {
		goto aI
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fq == 0 {
		goto aJ
	}
	bu = O + 4
	if bu != 2 {
		O = bu
		P = P + 16
		goto aT
	}
	goto i
aL:
	fv = m.Env.PyObject_GetItem(m, i, bx)
	a = m.M
	z = fv
	goto aM
aN:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	by = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[114])))
	aU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[115])))
	fx = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aU, fx)
	a = m.M
	if aa == aT {
		goto aZ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bz {
		t = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bz + 1
	t = aa
W:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[116])))
	fD = m.Env.PyObject_GetOptionalAttr(m, z, fC, b+80)
	a = m.M
	if fD != 0 {
		goto a0
	}
	fE = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < bC {
		goto a1
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = bC + 1
a1:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = bD
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fH = m.G12
	if fG == fH {
		goto a3
	}
	bJ = 0
	ab = t
	bK = b + 84
	bL = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fJ
	fK = Fn8729(m, ab, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fK
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c == 0 {
		goto x
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	fL = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[118])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if bU == bS {
		goto a5
	}
	fN = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, f, bT)
	a = m.M
	o = fN
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bV = 1980
	if o != 0 {
		goto a7
	}
	s = 0
a:
	bj = 0
	ez = bj
	eA = bj
	eB = bV
	eC = s
	eD = bj
a8:
	u = ez
	v = c
	l = eA
	w = 0
	x = eB
	n = eC
	y = eD
	goto b
x:
	eE = 1978
	goto aO
aZ:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a9
	}
	fy = m.G22
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, bA, fz)
	a = m.M
	if fA == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bB = Fn8739(m, aU)
	a = m.M
	if bB == 0 {
		goto x
	}
	t = bB
	goto W
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if aV != 0 {
		bE = aV
		goto a2
	}
	eG = t
	eH = 1978
	eI = 0
	goto aP
a3:
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bG + 1
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto Z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	bJ = au
	ab = aW
	bK = b + 80
	bL = 3
	goto a4
a5:
	fO = m.Env.PyObject_GetAttr(m, f, bT)
	a = m.M
	o = fO
	goto a6
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	D = 0
	A = m.Env.PyObject_VectorcallMethod(m, fQ, b+80, int32(-2147483646), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto y
	}
	aY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		bZ = aY
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY
bd:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	if A == b1 {
		s = D
		goto a
	}
	fR = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[120])))
	E = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if E == 0 {
		goto be
	}
	fS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)+136))
	if b4 != 0 {
		goto bf
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		g = E
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b5 + 1
	g = E
aa:
	fV = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[121])))
	F = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if F == 0 {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	if ca != 0 {
		goto bh
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cb + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = F
	cc = b9
bj:
	fX = m.G12
	if cc == fX {
		goto bk
	}
	ac = G
	Q = 0
	ch = b + 84
	ci = -2147483648
bl:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	ad = Fn8729(m, ac, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if Q == cj {
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	if ad == co {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a0 = fY
bm:
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	if H == 0 {
		goto bn
	}
	fZ = m.G5
	if H != fZ {
		goto bo
	}
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ct != 0 {
		a0 = ct
		goto bm
	}
	a1 = 0
	I = a1
	j = a1
	k = a1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f1 = m.G16
	f2 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[122])))
	if cx == f1 {
		goto br
	}
	f3 = m.G35
	if cx != f3 {
		goto bs
	}
br:
	f4 = Fn8894(m, i, cy)
	a = m.M
	R = f4
bt:
	if R == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	p = m.Env.PyObject_VectorcallMethod(m, f7, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	if p == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
bv:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	S = m.Env.PyObject_VectorcallMethod(m, f9, b+80, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if cF < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if S == cJ {
		goto d
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	if j == cK {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	ga = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[125])))
	gb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gb)+64))
	if cS != 0 {
		goto bx
	}
	gc = m.Env.PyObject_Call(m, g, cR, int32(0))
	a = m.M
	X = gc
ag:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto ah
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if X == 0 {
		eu = S
		ev = bV
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		e = S
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		e = S
		goto e
	}
	dw = S
	dx = X
by:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	e = dw
e:
	gA = m.G18
	if c == gA {
		goto aj
	}
	gB = m.G17
	if c == gB {
		goto aj
	}
	gC = m.G5
	if c != gC {
		goto bz
	}
aj:
	gD = m.G18
	dC = base.B2i32(c == gD)
bA:
	if dC == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		d = c
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dD + 1
	d = c
ak:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	dE = 1986
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[126])))
	dF = m.Env.PySequence_Contains(m, d, gF)
	a = m.M
	if dF < a8 {
		bh = a8
		goto F
	}
	dG = 0
	if dF == dG {
		goto bC
	}
	C = d
	N = dG
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ej + 1
bD:
	if e != 0 {
		goto bE
	}
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ek + 79633
	g4 = m.G41
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, ek+9011, b)
	a = m.M
	el = 0
	ez = C
	eA = el
	eB = 1989
	eC = el
	eD = N
	goto a8
bf:
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, E, A, b2)
	a = m.M
	if b6 == 0 {
		s = D
		goto a
	}
	g = b6
	goto aa
be:
	fT = m.G4
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetObject(m, fU, b3)
	a = m.M
	s = D
	goto a
al:
	bi = 0
	u = bi
	v = c
	l = bi
	w = ew
	x = ex
	n = ey
	y = bi
	goto b
ai:
	ew = eu
	ex = ev
	ey = 0
	goto al
A:
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		s = D
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		s = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = D
	goto a
bg:
	gy = m.G4
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetObject(m, gz, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto A
bh:
	aw = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, F, A, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if aw == 0 {
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	G = aw
	cc = fW
	goto bj
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cd + 1
bF:
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ce {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ce + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto am
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ac = ax
	Q = aZ
	ch = b + 80
	ci = 1
	goto bl
bo:
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cu + 1
bH:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv + 1
bI:
	f0 = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	j = a2
	k = f0
	goto bp
bs:
	f5 = m.Env.PyObject_GetItem(m, i, cy)
	a = m.M
	R = f5
	goto bt
bx:
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+12755)
	a = m.M
	if gt != 0 {
		goto an
	}
	dr = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, g, cR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dr != 0 {
		X = dr
		goto ag
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto an
	}
	gv = m.G1
	gw = m.G20
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+51292)
	a = m.M
an:
	X = 0
	goto ag
d:
	cV = m.G1
	Fn8736(m, cV+77176, 1981, cV+3760)
	a = m.M
	Fn8888(m, ay, b+108, b+104, b+100)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	W = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if W == 0 {
		goto G
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+64))
	if cW != 0 {
		goto bJ
	}
	ge = m.Env.PyObject_Call(m, g, W, int32(0))
	a = m.M
	q = ge
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ap
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	if q == 0 {
		goto G
	}
	gl = m.G18
	if q == gl {
		goto ar
	}
	gm = m.G17
	if q == gm {
		goto ar
	}
	gn = m.G5
	if q != gn {
		goto bK
	}
ar:
	gp = m.G18
	a4 = base.B2i32(q == gp)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto as
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if a4 < 0 {
		goto G
	}
	if a4 != 0 {
		goto bM
	}
	gr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8761(m, gr, T, U, V)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = I
	if az == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto I
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ae = 0
	if k == ae {
		s = ae
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		s = ae
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		s = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = ae
	goto a
bu:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
bw:
	a3 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cH = a3
bO:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bN:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG
	goto bO
bM:
	if T == 0 {
		goto J
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		goto J
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if U == dd {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dg
	if V == dg {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = I
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dk
	if aA == dk {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto N
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	a6 = 0
	if k == a6 {
		e = a6
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		e = a6
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dq
	a7 = 0
	if dq == a7 {
		dw = a7
		dx = k
		goto by
	}
	e = a7
	goto e
bJ:
	gf = m.G1
	gg = m.Env.Py_EnterRecursiveCall(m, gf+12755)
	a = m.M
	if gg != 0 {
		goto at
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, g, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		q = cX
		goto ao
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto at
	}
	gi = m.G1
	gj = m.G20
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetString(m, gk, gi+51292)
	a = m.M
at:
	q = 0
	goto ao
bK:
	gq = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a4 = gq
	goto bL
bz:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dA <= dB {
		dC = dB
		goto bA
	}
	ew = e
	ex = 1985
	ey = dA
	goto al
bB:
	J = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J == 0 {
		eu = e
		ev = 1985
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	if af == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	if af != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = J
	goto ak
F:
	et = 0
	u = d
	v = c
	l = et
	w = e
	x = dE
	n = bh
	y = et
	goto b
P:
	es = 0
	u = bg
	v = c
	l = es
	w = e
	x = 1987
	n = es
	y = h
	goto b
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dH + 1
bP:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		dI = 0
		u = d
		v = c
		l = dI
		w = e
		x = dE
		n = i
		y = dI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	dJ = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	r = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	if r == 0 {
		bh = 0
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
bQ:
	dP = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = m.Env.PyObject_VectorcallMethod(m, gJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dQ < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
Q:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	if h == ba {
		bh = ba
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dU = m.G5
	if h != dU {
		goto R
	}
	C = d
	N = dU
	goto j
bR:
	a9 = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dS = a9
bU:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto Q
bT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR
	goto bU
R:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX
	dY = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[115])))
	gL = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bb, gL)
	a = m.M
	if ai == dX {
		goto bV
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	B = ai
bX:
	gP = m.G5
	if d != gP {
		goto bY
	}
	gQ = m.G1
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetString(m, gS, gQ+62359)
	a = m.M
	gT = m.G5
	bg = gT
	goto P
bS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	if ah == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dV = m.G5
	if h != dV {
		goto R
	}
	C = d
	N = dV
	goto j
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dW = m.G5
	if h != dW {
		goto R
	}
	C = d
	N = dW
	goto j
ax:
	d6 = 0
	d7 = 1987
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[126])))
	gZ = m.Env.PyDict_SetItem(m, K, gY, h)
	a = m.M
	if gZ < d6 {
		u = d
		v = c
		l = K
		w = e
		x = d7
		n = d6
		y = h
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g1 = m.G12
	if g0 == g1 {
		goto bZ
	}
	L = B
	aj = 0
	aB = -2147483646
	aC = b + 84
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bf = Fn8729(m, L, aC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	Fn8704(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto ay
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ed
	if ed != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if bf != 0 {
		goto b0
	}
	u = d
	v = c
	l = 0
	w = e
	x = d7
	n = eg
	y = h
	goto b
aA:
	u = d
	v = c
	l = 0
	w = e
	x = 1987
	n = d5
	y = h
	goto b
bV:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto aB
	}
	gM = m.G22
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, d0, gN)
	a = m.M
	if gO != 0 {
		goto b1
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	d5 = d1
	goto aA
aB:
	bc = Fn8739(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	if bc == 0 {
		bg = d
		goto P
	}
	B = bc
	goto bX
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bY:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G16
	if gU != gV {
		goto b2
	}
	d2 = m.Env.PyDict_Copy(m, d)
	a = m.M
	if d2 == 0 {
		bg = d
		goto P
	}
	K = d2
	goto ax
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	gW = m.G16
	d4 = Fn8729(m, gW, b+84, -2147483647)
	a = m.M
	if d4 != 0 {
		K = d4
		goto ax
	}
	d5 = d3
	goto aA
bZ:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d8 + 1
b3:
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bd = 3
	be = b + 80
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		L = Z
		aj = Y
		aB = bd
		aC = be
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		L = Z
		aj = Y
		aB = bd
		aC = be
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	L = Z
	aj = Y
	aB = bd
	aC = be
	goto S
b0:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	C = bf
	N = h
	goto j
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	em = 0
	ak = m.Env.PyObject_VectorcallMethod(m, g8, b+80, int32(-2147483644), em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto aD
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ak == 0 {
		u = C
		v = c
		l = 0
		w = e
		x = 1989
		n = em
		y = N
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
b5:
	al = C
	am = c
	an = e
	ao = e
	ap = N
	goto aQ
}
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, fB, b, fC, bk, bl, ca, bm, cb, bn, cc, fD, fE, fF, aI, fG int32
	var fH, fI, aJ, cd, ce, bo, cf, bp, cg, bq, ch, l, c, ci, v, fJ int32
	var br, w, fK, cj, ab, aK, fL, fM, fN, aL, ck, cl, aM, cm, cn, co int32
	var cp, aN, cq, fO, f, aO, h, cr, fP, fQ, cs, ct, ac, fR, fS, L int32
	var N, cu, cv, bs, bt, cw, cx, x, aP, aQ, B, O, cy, cz, cA, cB int32
	var cC, cD, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bu, ad int32
	var fT, C, y, fU, cP, fV, fW, fX, fY, fZ, bv, cQ, bw, cR, f0, cS int32
	var bx, cT, f1, f2, by, f3, aS, cU, aT, cV, cW, cX, aU, cY, cZ, c0 int32
	var c1, c2, c3, f4, c4, f5, c5, f6, c6, aV, c7, c8, c9, da, ae, aW int32
	var db, dc, f7, i, bz, bA, dd, f8, f9, de, bB, af, ga, gb, d, df int32
	var dg, dh, di, bC, dj, dk, dl, gc, gd, ge, P, gf, bD, bE, gg, gh int32
	var Q, gi, dm, dn, aX, do, dp, gj, dq, ag, gk, gl, e, dr, ds, dt int32
	var z, du, gm, gn, dv, dw, ah, dx, gp, dy, bF, dz, dA, ai, gq, gr int32
	var gs, gt, bG, dB, dC, gu, gv, gw, aj, dD, bH, dE, dF, bI, dG, ak int32
	var al, dH, n, dI, dJ, bJ, gx, bK, R, am, dK, dL, dM, bL, gy, dN int32
	var dO, gz, gA, gB, dP, gC, gD, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var an, S, j, dZ, gE, gF, bM, d0, gG, gH, aY, gI, d1, gJ, d2, gK int32
	var g, aZ, gL, bN, D, gM, d3, bO, d4, bP, d5, gN, T, gO, d6, gP int32
	var d7, gQ, gR, o, d8, d9, gS, gT, A, ea, eb, ec, ed, ee, ef, gU int32
	var gV, gW, gX, U, eg, eh, ei, ej, bQ, a0, ek, el, em, a1, en, eo int32
	var ep, eq, er, es, ao, et, gY, gZ, eu, ap, g0, g1, g2, g3, g4, bR int32
	var a2, g5, q, E, ev, g6, g7, g8, g9, ha, aq, ar, ew, ex, bS, bT int32
	var ey, ez, F, a3, as, a4, eA, hb, hc, V, eB, eC, eD, eE, bU, eF int32
	var eG, bV, bW, bX, bY, bZ, hd, he, hf, a5, eH, hg, hh, eI, hi, eJ int32
	var W, p, hj, eK, eL, hk, hl, b0, eM, eN, eO, hm, b1, at, eP, hn int32
	var ho, hp, hq, X, Y, eQ, eR, b2, b3, eS, eT, G, a6, a7, au, b4 int32
	var eU, eV, eW, eX, b5, av, aw, hr, ax, hs, ht, hu, hv, hw, b6, hx int32
	var Z, ay, hy, hz, eY, az, eZ, e0, b7, e1, e2, aa, hA, hB, hC, hD int32
	var hE, hF, r, s, t, e3, e4, e5, e6, b8, H, I, aA, J, a8, a9 int32
	var ba, K, bb, bc, bd, e7, e8, be, e9, fa, bf, fb, fc, bg, fd, fe int32
	var ff, fg, fh, fi, fj, aB, aC, aD, aE, aF, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, k, u, bh, fv, fw, bi, fx, fy, bj, fz, fA int32
	var aG, aH int32
	var hG int64
	_, _, _, _, _ = fI, fN, gt, gw, gB
	b9 = 0
	fB = m.G0
	b = fB - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	fC = m.G1
	hG = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	if l3 == b9 {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto k
	}
	if bk == 0 {
		goto S
	}
	switch l2 + -2 {
	case 0:
		goto T
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 27538
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aK+124398, b+48)
	a = m.M
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	co = m.G1
	Fn9626(m, co+60496, 2157, co+2429)
	a = m.M
	aG = b
	aH = 0
f:
	m.G0 = aG + 176
	return aH
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aE:
	fP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G26
	if fP != fQ {
		goto aF
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	ac = l
aH:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G12
	if fR == fS {
		goto aI
	}
	x = 0
	aP = ci
	aQ = -2147483647
	B = c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	O = Fn9612(m, B, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	if x == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if O != 0 {
		goto aJ
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
p:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	ad = *(*int32)(unsafe.Add(a, uint32(v)+88))
	fT = m.G9
	if ad == bu {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	y = *(*int32)(unsafe.Add(a, uint32(fT)))
	if C != y {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	aT = ad
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	cX = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO
	if aU == 0 {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	f4 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[133])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if c5 == 0 {
		goto aM
	}
	f6 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	i = f6
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bz = 0
	bA = 2164
	if i == bz {
		H = bz
		I = bA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dd + 1
aO:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f9 = m.G27
	if f8 != f9 {
		goto aP
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = de + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	af = l
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	d = m.Env.PyObject_VectorcallMethod(m, gb, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto X
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	if d == dl {
		H = bC
		I = bA
		goto b
	}
	gc = m.G5
	if d != gc {
		goto aS
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[135])))
	P = Fn9611(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	gf = m.G5
	bD = 2166
	if P == 0 {
		r = gf
		s = bC
		t = bD
		goto a
	}
	bE = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[136])))
	Q = Fn9624(m, P, gh, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	gi = m.G5
	if Q == bE {
		r = gi
		s = bE
		t = bD
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto aa
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn9667(m, Q, aX, aX)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto ab
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gj = m.G5
	r = gj
	s = aX
	t = bD
a:
	e3 = 0
	e4 = r
	e5 = s
	e6 = t
aT:
	b8 = 0
	J = e3
	a8 = b8
	a9 = e4
	ba = b8
	K = e5
	bb = b8
	bc = e6
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bd == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if be == 0 {
		goto w
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto w
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bf == 0 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fb {
		goto x
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		goto z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if K == 0 {
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto A
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	fj = m.G1
	Fn9626(m, fj+60496, bc, fj+2429)
	a = m.M
	aB = a8
	aC = a9
	aD = ba
	aE = 0
	aF = bb
aU:
	if aC == 0 {
		goto B
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fk {
		goto B
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fl
	if fl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	if aF == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aB == 0 {
		k = b
		u = aE
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fq {
		k = b
		u = aE
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fr
	if fr != 0 {
		k = b
		u = aE
		goto c
	}
	fs = aB
	ft = b
	fu = aE
aV:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	k = ft
	u = fu
c:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if bh == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if bi == 0 {
		goto F
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fx {
		goto F
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy
	if fy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if bj == 0 {
		aG = k
		aH = u
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		aG = k
		aH = u
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fA
	if fA != 0 {
		aG = k
		aH = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aG = k
	aH = u
	goto f
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cp + 1
aX:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
aY:
	fO = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	f = fO
	aO = w
	h = aN
	goto U
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ci = b + 132
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+92))
	br = fJ
aZ:
	w = *(*int32)(unsafe.Add(a, uint32(br)))
	if w == 0 {
		goto a0
	}
	fK = m.G5
	if w != fK {
		goto aW
	}
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cj != 0 {
		br = cj
		goto aZ
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	f = ab
	aO = ab
	h = ab
	goto U
S:
	if l2 != 3 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	goto G
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto e
T:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cc + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	fD = m.G1
	fE = Fn9730(m, l3, l1+l2<<2, b+128, b+120, l2+-2, bk, fD+60564)
	a = m.M
	if fE < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI + 60564
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI + 27538
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aI+124398, b+80)
	a = m.M
	goto k
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ca {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ca + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	goto T
a7:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
aF:
	ct = m.Env.PyNumber_Long(m, l)
	a = m.M
	if ct == 0 {
		goto a7
	}
	ac = ct
	goto aH
aI:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cu + 1
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cv + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	bs = 2
	bt = b + 128
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		x = L
		aP = bt
		aQ = bs
		B = N
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		x = L
		aP = bt
		aQ = bs
		B = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = L
	aP = bt
	aQ = bs
	B = N
	goto n
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	if aR == 0 {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if f == 0 {
		k = b
		u = O
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		k = b
		u = O
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL == 0 {
		fs = f
		ft = b
		fu = O
		goto aV
	}
	k = b
	u = O
	goto c
b:
	aA = 0
	J = aA
	a8 = aA
	a9 = aA
	ba = aA
	K = H
	bb = aA
	bc = I
	goto u
aM:
	f7 = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	i = f7
	goto aN
g:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aO
	if aV == 0 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8
	if c8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	ae = 0
	aW = 2160
	if f == ae {
		H = ae
		I = aW
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		H = ae
		I = aW
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		H = ae
		I = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = ae
	I = aW
	goto b
aK:
	fU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	if cP&67108864 == 0 {
		goto ba
	}
	fV = Fn9824(m, C, y)
	a = m.M
	by = fV
ac:
	if by == 0 {
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aS = f3
ad:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cU
	if aS == cU {
		goto q
	}
	aT = aS
	goto aL
ba:
	fW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if -1 < fX {
		goto h
	}
	if -1 < cP {
		goto h
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fY&1073741824 == 0 {
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if fZ&64 == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bv == 0 {
		goto bb
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if cQ < 1 {
		goto g
	}
	bw = bv + 16
	cR = cQ
bc:
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if f0 == y {
		aS = ad
		goto ad
	}
	cS = cR + -1
	if cS == 0 {
		goto g
	}
	bw = bw + 4
	cR = cS
	goto bc
h:
	f2 = m.Env.PyErr_GivenExceptionMatches(m, C, y)
	a = m.M
	by = f2
	goto ac
bb:
	bx = C
bd:
	if bx == 0 {
		goto be
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	if cT != y {
		bx = cT
		goto bd
	}
	aS = ad
	goto ad
be:
	f1 = m.G24
	by = base.B2i32(y == f1)
	goto ac
aP:
	bB = m.Env.PyObject_Str(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	if bB == 0 {
		H = bz
		I = bA
		goto b
	}
	af = bB
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
bf:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	e = m.Env.PyObject_VectorcallMethod(m, gl, b+128, int32(-2147483647), ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto ae
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	z = 2168
	if e == dt {
		r = d
		s = ag
		t = z
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gm = m.G13
	if du == gm {
		goto bg
	}
	gn = m.G14
	if du != gn {
		goto bh
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv != 2 {
		ai = dv
		goto af
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		dy = dw
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dx + 1
	gp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = gp
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah
	bF = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dz <= 1073741823 {
		dF = dz
		bI = bF
		dG = ah
		goto ag
	}
	ak = bF
	al = ah
ah:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if dH <= 1073741823 {
		goto bj
	}
	an = b + 148
	S = ak
	j = al
i:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	gE = m.G5
	if S != gE {
		g = S
		goto L
	}
	gF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[138])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < d0 {
		aY = bM
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = d0 + 1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[138])))
	aY = gH
bk:
	gI = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < d1 {
		g = aY
		goto L
	}
	gJ = m.G5
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = d2
	if d2 != 0 {
		g = aY
		goto L
	}
	gK = m.G5
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	g = aY
L:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	bN = gL
bl:
	D = *(*int32)(unsafe.Add(a, uint32(bN)))
	if D == 0 {
		goto bm
	}
	gM = m.G5
	if D != gM {
		goto bn
	}
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if d3 != 0 {
		bN = d3
		goto bl
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	T = bO
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	gO = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[139])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d7 == 0 {
		goto bp
	}
	gQ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	o = gQ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	if o == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d8 + 1
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d9
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	A = m.Env.PyObject_VectorcallMethod(m, gT, b+128, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if A == 0 {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+52))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+56))
	if ee == 0 {
		goto aj
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if ef == 0 {
		goto aj
	}
	gU = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, o, A)
	a = m.M
	U = gU
ak:
	if U == 0 {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto am
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a0 == bQ {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a1 == em {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < en {
		goto O
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eo
	if eo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ep
	if T == ep {
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9825(m, ao, b+172, b+168, b+164)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gZ = m.G10
	if gY != gZ {
		goto bt
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eu + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	W = j
an:
	p = Fn9830(m, W, U)
	a = m.M
	if p != 0 {
		goto bv
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	av = 0
	aw = hj
j:
	Fn9598(m, av)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn9598(m, hr)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	hs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn9598(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ax
	Fn9598(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ax
	ht = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn9598(m, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	hu = m.G34
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = Fn9826(m, ao, hv)
	a = m.M
	if hw != 0 {
		goto bw
	}
	aa = 2178
d:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9827(m, ao, hA, hB, hC)
	a = m.M
	J = 0
	a8 = U
	a9 = d
	ba = g
	K = ax
	bb = j
	bc = aa
	goto u
ao:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	an = dW
	S = dX
	j = dY
	goto i
bj:
	dT = dH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	dU = b + 148
	if dT != 0 {
		an = dU
		S = ak
		j = al
		goto i
	}
	dV = e
	dW = dU
	dX = ak
	dY = al
	goto ao
bh:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	if n == 0 {
		r = d
		s = ag
		t = z
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	R = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	if R == bJ {
		dK = bJ
		goto bx
	}
	am = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if am != 0 {
		goto by
	}
	dK = 1
bx:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	gy = Fn9636(m)
	a = m.M
	if gy != 0 {
		r = d
		s = bL
		t = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK
	dN = m.G1
	if R != 0 {
		goto bz
	}
	dO = 27538
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN + dO
	gz = m.G9
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, dN+52812, b+32)
	a = m.M
	r = d
	s = bL
	t = z
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dF + 1
	ak = bI
	al = dG
	goto ah
bB:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dD + 1
bC:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dE {
		ak = bH
		al = aj
		goto ah
	}
	dF = dE
	bI = bH
	dG = aj
	goto ag
af:
	if ai < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gq = m.G1
	gr = m.G9
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, gq+124482, b)
	a = m.M
	r = d
	s = ag
	t = z
	goto a
bg:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dA == 2 {
		goto bB
	}
	ai = dA
	goto af
bD:
	bG = 0
	if ai < bG {
		r = d
		s = bG
		t = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dB = m.G1
	if ai == 1 {
		goto bE
	}
	dC = 27538
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB + dC
	gu = m.G9
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, dB+52812, b+16)
	a = m.M
	r = d
	s = bG
	t = z
	goto a
bE:
	dC = 124857
	goto bF
by:
	dP = 0
	gC = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gD = Fn9821(m, gC)
	a = m.M
	if dP <= gD {
		goto bG
	}
	e3 = dP
	e4 = d
	e5 = 0
	e6 = z
	goto aT
bz:
	dO = 124857
	goto bA
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(dQ <= 1073741823) {
		an = b + 152
		S = am
		j = R
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	dS = b + 152
	if dR == 0 {
		dV = n
		dW = dS
		dX = am
		dY = R
		goto ao
	}
	an = dS
	S = am
	j = R
	goto i
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d4 + 1
bH:
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d5 + 1
bI:
	gN = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	T = gN
	goto bo
bp:
	gR = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	o = gR
	goto bq
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn9827(m, ao, hD, hE, hF)
	a = m.M
	aB = U
	aC = d
	aD = g
	aE = b4
	aF = j
	goto aU
bt:
	a5 = Fn9828(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	if a5 != 0 {
		goto bK
	}
	eH = 0
	av = eH
	aw = eH
	goto j
M:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn9598(m, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9598(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn9598(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	g2 = m.G36
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn9826(m, aZ, g3)
	a = m.M
	if g4 != 0 {
		goto bL
	}
	bV = 0
	bW = 2173
ar:
	bX = 0
	bY = bV
	bZ = bW
as:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	he = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9827(m, aZ, hd, he, hf)
	a = m.M
	J = bX
	a8 = ap
	a9 = d
	ba = g
	K = bY
	bb = j
	bc = bZ
	goto u
aj:
	if ed == 0 {
		goto bM
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	if gV != 0 {
		gW = Fn9634(m, o, A)
		a = m.M
		U = gW
		goto ak
	}
bM:
	gX = Fn9635(m, o, A)
	a = m.M
	U = gX
	goto ak
bL:
	bR = m.G1
	Fn9626(m, bR+60496, 2173, bR+2429)
	a = m.M
	Fn9742(m, aZ, b+160, b+156, b+148)
	a = m.M
	a2 = 2175
	g5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[135])))
	q = Fn9611(m, g5)
	a = m.M
	if q == 0 {
		goto at
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bN
	}
	bX = q
	bY = 0
	bZ = a2
	goto as
bO:
	bU = 0
	Fn9667(m, V, bU, bU)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bV = bU
	bW = a2
	goto ar
at:
	bV = 0
	bW = a2
	goto ar
bN:
	ev = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[141])))
	g8 = m.Env.PyDict_SetItem(m, E, g7, g)
	a = m.M
	if g8 < ev {
		bX = q
		bY = E
		bZ = a2
		goto as
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ha = m.G12
	if g9 == ha {
		goto bP
	}
	F = q
	a3 = b + 128 | 4
	as = ev
	a4 = -2147483645
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	eA = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	V = Fn9612(m, F, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	Fn9598(m, as)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if V != 0 {
		goto bO
	}
	goto at
bP:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ew + 1
bQ:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ex {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex + 1
bR:
	bS = 4
	bT = b + 128
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		F = aq
		a3 = bT
		as = ar
		a4 = bS
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	if ez != 0 {
		F = aq
		a3 = bT
		as = ar
		a4 = bS
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	F = aq
	a3 = bT
	as = ar
	a4 = bS
	goto Q
bK:
	hg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hh = m.G10
	if hg == hh {
		W = a5
		goto an
	}
	eI = 0
	hi = Fn9829(m, b+152)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hi < eI {
		av = eI
		aw = eJ
		goto j
	}
	W = eJ
	goto an
bv:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	hk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hl = m.G26
	if hk != hl {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		eN = b0
		goto bT
	}
	eM = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eM
	eN = eM
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	b1 = eN
	at = p
bU:
	if 1073741823 < b1 {
		goto ay
	}
	eP = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = m.G12
	if hn == ho {
		goto bV
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	G = hp
	a6 = -2147483647
	a7 = ci
	au = hq
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	b4 = Fn9612(m, G, a7, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	Fn9598(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto az
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eW {
		goto aA
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eX
	if eX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	if b4 != 0 {
		goto bJ
	}
	av = b5
	aw = b5
	goto j
bS:
	eO = m.Env.PyNumber_Long(m, p)
	a = m.M
	if eO == 0 {
		av = p
		aw = 0
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = hm
	at = eO
	goto bU
bV:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eQ + 1
bW:
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eR + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Y
	b2 = 2
	b3 = b + 128
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		G = Y
		a6 = b2
		a7 = b3
		au = X
		goto R
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		G = Y
		a6 = b2
		a7 = b3
		au = X
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = Y
	a6 = b2
	a7 = b3
	au = X
	goto R
bw:
	b6 = m.G1
	Fn9626(m, b6+60496, 2178, b6+2429)
	a = m.M
	Fn9742(m, ao, b+148, b+160, b+152)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[135])))
	Z = Fn9611(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	ay = 2180
	if Z == 0 {
		aa = ay
		goto d
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[136])))
	eY = 0
	az = Fn9624(m, Z, hz, eY)
	a = m.M
	if az == eY {
		aa = ay
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b7
	Fn9667(m, az, b7, b7)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e1 {
		aa = ay
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	if e2 != 0 {
		aa = ay
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = ay
	goto d
}
func Fn10184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gc, b, gd, bx, by, co, ge, gf, X, aZ, gg, gh, gi, a0, cp int32
	var r, bz, cq, gj, gk, ai, bA, a1, gl, gm, gn, cr, cs, ct, gp, gq int32
	var U, V, bB, gr, cu, bC, a2, cv, e, cw, cx, cy, g, cz, cA, h int32
	var cB, gs, cC, gt, gu, gv, cD, gw, gx, cE, gy, cF, cG, cH, cI, Y int32
	var cJ, cK, cL, gz, gA, bD, bE, cM, cN, gB, a3, a4, ap, bF, bG, j int32
	var cO, cP, cQ, aj, s, t, p, l, k, Z, gC, f, cR, cS, cT, n int32
	var cU, cV, cW, gD, bH, gE, aq, cX, cY, gF, gG, gH, cZ, bI, ar, gI int32
	var gJ, c0, gK, c1, bJ, c, c2, c3, c4, c5, c6, gL, gM, gN, gO, c7 int32
	var c8, c9, da, gP, db, gQ, dc, gR, gS, ak, dd, de, gT, gU, al, as int32
	var df, dg, bK, bL, dh, di, aa, a5, a6, a7, gV, a8, dj, dk, dl, dm int32
	var dn, do, am, d, dp, dq, dr, gW, ds, gX, dt, gY, gZ, u, du, dv int32
	var g0, g1, q, dw, bM, dx, dy, dz, g2, g3, g4, dA, dB, dC, g5, bN int32
	var a9, dD, i, dE, dF, dG, g6, g7, ba, dH, bO, dI, o, g8, at, g9 int32
	var ha, bP, hb, hc, hd, dJ, R, he, hf, hg, hh, hi, bQ, dK, dL, dM int32
	var hj, au, dN, dO, av, aw, hk, hl, y, bR, hm, dP, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ax, dQ, W, hy, hz, v, bS, hA, dR int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, ay, hM, dS, hN, dT int32
	var hO, hP, w, dU, hQ, hR, hS, hT, dV, dW, dX, dY, dZ, hU, bb, hV int32
	var d0, hW, hX, z, d1, d2, bc, d3, hY, hZ, d4, d5, h0, d6, h1, h2 int32
	var az, bd, h3, d7, h4, d8, h5, h6, be, x, d9, bf, ea, h7, h8, eb int32
	var ec, ed, ee, bg, ef, eg, an, ab, bT, h9, eh, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, bh, S, bU, im, in, io, ei, ip, iq, ej int32
	var ek, el, em, en, ao, eo, ep, eq, er, es, ir, is, aA, aB, et, eu int32
	var bV, bW, ev, ew, ac, bi, bj, aC, aD, ex, ey, ez, eA, eB, aE, eC int32
	var eD, ad, bX, it, eE, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var bk, T, bY, iF, iG, iH, eF, iI, iJ, eG, eH, eI, eJ, eK, aF, eL int32
	var eM, eN, eO, iK, iL, iM, bZ, b0, eP, eQ, eR, eS, eT, b1, eU, aG int32
	var aH, eV, eW, eX, eY, aI, eZ, e0, e1, e2, e3, e4, e5, b2, b3, b4 int32
	var A, B, e6, e7, e8, e9, b5, b6, fa, b7, b8, b9, fb, fc, fd, fe int32
	var ff, fg, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, fu, fv, aJ, aK, aL, aM, aN int32
	var aO, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, cm, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, ae, af, ag, ah, bu, fG, fH, bv, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, bw, f9, ga, gb, aY int32
	var iN int64
	_, _, _ = gi, gn, gv
	cn = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	gd = m.G1
	iN = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iN
	if l3 == cn {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto c
	}
	if bx == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + 17034
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 124857
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, a1+124398, b+16)
	a = m.M
c:
	gb = m.G1
	Fn10027(m, gb+17005, 209, gb+1596)
	a = m.M
	aY = 0
f:
	m.G0 = b + 112
	return aY
T:
	if aT == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	if aV == 0 {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if aU == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if aQ == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aW == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw == 0 {
		aY = aR
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f9 {
		aY = aR
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ga
	if ga != 0 {
		aY = aR
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aY = aR
	goto f
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto x
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	fS = m.G1
	Fn10027(m, fS+17005, bq, fS+1596)
	a = m.M
	aP = bl
	aQ = bm
	aR = 0
	aS = bn
	aT = bo
	aU = bp
	aV = br
	aW = bs
	aX = bt
	goto T
U:
	cm = 0
	bl = fw
	bm = fx
	bn = fy
	bo = fz
	bp = fA
	bq = fB
	br = fC
	bs = fD
	bt = fE
	ae = fF
	af = cm
	ag = cm
	ah = cm
	goto g
e:
	aO = 0
	fw = aO
	fx = aJ
	fy = aO
	fz = aK
	fA = aL
	fB = aM
	fC = aN
	fD = aO
	fE = aO
	fF = aO
	goto U
aO:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[145])))
	U = Fn10019(m, ai, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U != 0 {
		goto aP
	}
	V = 0
	cb = V
	cc = V
	cd = ai
	ce = V
	cf = ct
	cg = V
	ch = 210
	ci = V
	cj = V
	ck = V
	cl = V
V:
	fh = cb
	fi = cc
	fj = cd
	fk = ce
	fl = cf
	fm = cg
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = 0
aQ:
	ft = 0
	C = fh
	D = fi
	E = fj
	F = fk
	G = fl
	H = fm
	I = fn
	J = fo
	K = fp
	L = fq
	N = fr
	O = fs
	P = ft
	Q = ft
b:
	fu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fu {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fv
	if fv != 0 {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = C
	bm = D
	bn = F
	bo = G
	bp = H
	bq = I
	br = J
	bs = K
	bt = L
	ae = N
	af = O
	ag = P
	ah = Q
	goto g
aR:
	if X == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
z:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	cq = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[146])))
	ai = Fn10018(m, gk, b+80, 1)
	a = m.M
	if ai != 0 {
		goto aO
	}
	bA = 0
	aJ = bA
	aK = bz
	aL = bA
	aM = 210
	aN = bA
	goto e
R:
	if l2 != 1 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	r = a0
	goto z
S:
	ge = m.G1
	gf = Fn10147(m, l3, l1+l2<<2, b+80, b+68, l2, bx, ge+17034)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gf < 0 {
		goto aR
	}
	if l2 != 0 {
		r = X
		goto z
	}
	if X != 0 {
		r = X
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 17034
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 124857
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aZ+124398, b+48)
	a = m.M
	goto c
aM:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	goto S
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gr != 0 {
		bC = bB
		a2 = 0
		goto W
	}
	if bB <= 1073741823 {
		goto aU
	}
	e = U
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aV
	}
	cz = 0
	aJ = cz
	aK = e
	aL = cw
	aM = 212
	aN = cz
	goto e
W:
	if 1073741823 < bC {
		e = a2
		goto A
	}
	cv = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		e = a2
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = a2
	goto A
aU:
	cu = bB + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	bC = cu
	a2 = U
	goto W
aV:
	cA = 0
	h = m.Env.PyList_New(m, cA)
	a = m.M
	if h == 0 {
		aJ = cA
		aK = e
		aL = 0
		aM = 213
		aN = g
		goto e
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gs = m.G5
	if r != gs {
		goto aW
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 20011
	gt = m.G4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, cC+124562, b)
	a = m.M
	cK = cB
aX:
	aJ = cK
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
Y:
	cQ = b + 76
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	s = aj
	t = aj
	p = aj
	l = aj
	k = aj
h:
	Z = 0
	gC = Fn10179(m, j, cO, b+108, b+104, b+100, cP)
	a = m.M
	switch gC + 1 {
	case 0:
		C = s
		D = t
		E = j
		F = p
		G = e
		H = h
		I = 214
		J = g
		K = l
		L = k
		N = Z
		O = Z
		P = Z
		Q = Z
		goto b
	case 1:
		goto aY
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == cT {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cW = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[147])))
	bH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[148])))
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bH, gE)
	a = m.M
	if aq == 0 {
		goto aZ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = aq
a1:
	gI = m.Env.PyObject_GetOptionalAttr(m, n, ar, b+80)
	a = m.M
	if gI != 0 {
		goto a2
	}
	gJ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < c0 {
		goto a3
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = c0 + 1
a3:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	c = c1
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Z:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	if p == c4 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gL = m.G18
	if c == gL {
		goto aa
	}
	gM = m.G17
	if c == gM {
		goto aa
	}
	gN = m.G5
	if c != gN {
		goto a5
	}
aa:
	gO = m.G18
	c9 = base.B2i32(c == gO)
a6:
	if c9 == 0 {
		s = n
		t = f
		p = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a7:
	gP = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[149])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dc == 0 {
		goto a8
	}
	gR = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	ak = gR
a9:
	dd = 217
	if ak != 0 {
		goto ba
	}
	de = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = dd
	J = g
	K = l
	L = k
	N = Z
	O = de
	P = de
	Q = e
	goto b
ab:
	j = Y
	cO = 0
	cP = cI
	goto Y
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if ap != 0 {
		j = ap
		cO = bF
		cP = bG
		goto Y
	}
	aJ = 0
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
i:
	ap = a3
	bF = a4
	bG = 0
	goto E
bb:
	gB = m.Env.PyObject_GetIter(m, r)
	a = m.M
	a3 = gB
	a4 = 0
	goto i
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gz = m.G13
	if cL == gz {
		goto ab
	}
	gA = m.G14
	if cL == gA {
		goto ab
	}
	bD = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bE = 0
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		a3 = bD
		a4 = bE
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		a3 = bD
		a4 = bE
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	a3 = bD
	a4 = bE
	goto i
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gw = m.G16
	gx = m.G1
	if cD == gw {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[150])))
	gy = m.G35
	if cD != gy {
		goto be
	}
bd:
	cF = m.Env.PyDict_Size(m, r)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if cG <= 1073741823 {
		goto bf
	}
	ap = r
	bF = cF
	bG = 1
	goto E
be:
	if cE == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cI = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cE, b+80, int32(-2147483647), cI)
	a = m.M
	if Y != 0 {
		goto bc
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = cJ
	goto aX
bf:
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + cH
	ap = r
	bF = cF
	bG = cH
	goto E
F:
	cb = n
	cc = f
	cd = j
	ce = p
	cf = e
	cg = h
	ch = 215
	ci = g
	cj = l
	ck = k
	cl = ca
	goto V
ac:
	fg = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = fb
	J = g
	K = fc
	L = fd
	N = fe
	O = fg
	P = fg
	Q = ff
	goto b
G:
	fb = b7
	fc = b8
	fd = b9
	fe = 0
	ff = am
	goto ac
H:
	b7 = 218
	b8 = d
	b9 = k
	goto G
I:
	fa = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = b5
	J = g
	K = d
	L = i
	N = fa
	O = fa
	P = b6
	Q = am
	goto b
ad:
	e9 = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e6
	J = g
	K = d
	L = i
	N = e7
	O = e9
	P = e8
	Q = e9
	goto b
a:
	cb = n
	cc = f
	cd = j
	ce = c
	cf = e
	cg = h
	ch = A
	ci = g
	cj = d
	ck = i
	cl = B
	goto V
J:
	fb = b2
	fc = d
	fd = i
	fe = b3
	ff = b4
	goto ac
ae:
	b2 = 221
	b3 = av
	b4 = y
	goto J
af:
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e2
	J = g
	K = d
	L = i
	N = e3
	O = e4
	P = 0
	Q = e5
	goto b
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	it = m.G27
	if bX != it {
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		T = d
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eE + 1
	T = d
ah:
	bY = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eH = 25
	eI = 31
	eJ = 2
	eK = 7
	aF = Fn10166(m, b+80, 5, iI+iJ+106, eG<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eG)>>(uint(eJ)%32))&eK|(eF<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eF)>>(uint(eJ)%32))&eK))
	a = m.M
	if aF != 0 {
		goto bh
	}
	e2 = 221
	e3 = av
	e4 = T
	e5 = y
	goto af
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G27
	if bT != h9 {
		goto bi
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		S = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
	S = d
aj:
	bU = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = im
	in = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	ip = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ek = 25
	el = 31
	em = 2
	en = 7
	ao = Fn10166(m, b+80, 5, ip+iq+66, ej<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ej)>>(uint(em)%32))&en|(ei<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ei)>>(uint(em)%32))&en))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		e2 = W
		e3 = v
		e4 = S
		e5 = am
		goto af
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G12
	if ir == is {
		goto bj
	}
	ac = v
	bi = -2147483647
	bj = cQ
	aC = eq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	aD = Fn10026(m, ac, bj, bi)
	a = m.M
	Fn10003(m, aC)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	if aD == 0 {
		A = W
		B = ez
		goto a
	}
	aE = 0
	Fn10062(m, aD, aE, aE)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		A = W
		B = aE
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		A = W
		B = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	A = W
	B = aE
	goto a
d:
	b7 = an
	b8 = d
	b9 = i
	goto G
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bg != 0 {
		goto bk
	}
	fw = s
	fx = t
	fy = p
	fz = e
	fA = h
	fB = 231
	fC = g
	fD = l
	fE = k
	fF = 0
	goto U
aZ:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ap
	}
	gF = m.G22
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cY, gG)
	a = m.M
	if gH != 0 {
		goto bl
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	ca = cZ
	goto F
ap:
	bI = Fn10030(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI == 0 {
		ca = Z
		goto F
	}
	ar = bI
	goto a1
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if bJ == 0 {
		ca = Z
		goto F
	}
	c = bJ
	goto a4
a8:
	gS = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	ak = gS
	goto a9
bm:
	fh = n
	fi = f
	fj = j
	fk = c
	fl = e
	fm = h
	fn = 216
	fo = g
	fp = l
	fq = k
	fr = 0
	fs = c7
	goto aQ
a5:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c8 < c7 {
		goto bm
	}
	c9 = c8
	goto a6
ba:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G12
	if gT == gU {
		goto bn
	}
	aa = e
	a5 = 0
	a6 = b + 84
	a7 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	gV = Fn10026(m, aa, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gV
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d != 0 {
		goto bo
	}
	b7 = dd
	b8 = l
	b9 = k
	goto G
bn:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bq:
	bK = 2
	bL = b + 80
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = as
	a5 = al
	a6 = bL
	a7 = bK
	goto L
bo:
	if l == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[155])))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dt == dr {
		goto br
	}
	gY = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	u = gY
bs:
	if u == 0 {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bt:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	q = m.Env.PyObject_VectorcallMethod(m, g1, b+80, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto O
	}
	bM = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		dy = bM
		goto bu
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if q == 0 {
		goto H
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G14
	if g2 != g3 {
		goto as
	}
	g4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if g4 == 0 {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if dA <= 1073741823 {
		goto bv
	}
	i = q
P:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	if k == dE {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g6 == 0 {
		goto bw
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g7)))
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dH {
		o = ba
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH + 1
	o = ba
at:
	g8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[157])))
	g9 = m.G5
	if at != g9 {
		goto bx
	}
	ha = m.G5
	if o != ha {
		goto j
	}
	au = 1
k:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	if au == 0 {
		goto by
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = 220
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[158])))
	y = Fn10020(m, hl)
	a = m.M
	if y == av {
		A = aw
		B = av
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hm = m.G27
	if bR != hm {
		goto bz
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	ad = f
	goto ag
br:
	gZ = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	u = gZ
	goto bs
av:
	if 1073741823 < bN {
		i = a9
		goto P
	}
	dD = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		i = a9
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = a9
	goto P
as:
	dC = m.Env.PySequence_List(m, q)
	a = m.M
	if dC == 0 {
		goto H
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = g5
	a9 = dC
	goto av
bv:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	bN = dB
	a9 = q
	goto av
bB:
	hj = m.Env.PyUnicode_Equal(m, o, at)
	a = m.M
	au = base.B2i32(hj != 0)
	goto k
j:
	dJ = 219
	R = m.Env.PyObject_RichCompare(m, o, at, int32(2))
	a = m.M
	if R == 0 {
		b5 = dJ
		b6 = o
		goto I
	}
	he = m.G18
	if R == he {
		goto aw
	}
	hf = m.G17
	if R == hf {
		goto aw
	}
	hg = m.G5
	if R != hg {
		goto bC
	}
aw:
	hh = m.G18
	bQ = base.B2i32(R == hh)
bD:
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	dM = 0
	if dM <= bQ {
		au = bQ
		goto k
	}
	e6 = dJ
	e7 = dM
	e8 = o
	goto ad
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = m.G10
	if bP == hb {
		goto j
	}
	hc = m.G26
	if bP != hc {
		goto bE
	}
	if o != at {
		goto j
	}
	au = 1
	goto k
bF:
	A = 219
	B = bO
	goto a
bw:
	bO = 0
	dI = Fn10153(m, i, bO)
	a = m.M
	if dI == bO {
		goto bF
	}
	o = dI
	goto at
bE:
	hd = m.G27
	if bP != hd {
		goto j
	}
	if o != at {
		goto bB
	}
	au = 1
	goto k
bC:
	hi = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bQ = hi
	goto bD
by:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dQ == 2 {
		goto bG
	}
	if dQ != -1 {
		goto bH
	}
	an = 224
	goto d
bz:
	hn = m.G26
	if bR != hn {
		goto bI
	}
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	hq = m.T0[hp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ax = hq
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	if ax != 0 {
		ad = ax
		goto ag
	}
	goto ae
bI:
	hr = m.G10
	if bR == hr {
		hs = m.G10
		ht = *(*int32)(unsafe.Add(a, uint32(hs)+44))
		hu = m.T0[ht].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ax = hu
		goto ay
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[159])))
	hx = m.Env.PyObject_Format(m, f, hw)
	a = m.M
	ax = hx
	goto ay
bG:
	hM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[160])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dT == 0 {
		goto bJ
	}
	hO = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	w = hO
bK:
	dU = 227
	if w == 0 {
		an = dU
		goto d
	}
	hQ = m.G18
	if w == hQ {
		goto az
	}
	hR = m.G17
	if w == hR {
		goto az
	}
	hS = m.G5
	if w != hS {
		goto bL
	}
az:
	hT = m.G18
	dX = base.B2i32(w == hT)
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto aA
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dZ
	if dZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dX == 0 {
		goto bN
	}
	hV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[149])))
	if bb == 0 {
		goto bO
	}
	hW = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	z = hW
bP:
	d1 = 228
	if z == 0 {
		an = d1
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d2 <= bc {
		goto aB
	}
	if bc <= d2>>1 {
		goto aB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bc<<2))) = z
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bS:
	s = n
	t = f
	p = c
	l = d
	k = i
	goto h
bH:
	W = 225
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[158])))
	v = Fn10020(m, hz)
	a = m.M
	if v == 0 {
		an = W
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hA = m.G27
	if bS != hA {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ab = f
	goto ai
bT:
	hB = m.G26
	if bS != hB {
		goto bV
	}
	hC = m.G26
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	hE = m.T0[hD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = hE
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ay != 0 {
		ab = ay
		goto ai
	}
	b2 = W
	b3 = v
	b4 = am
	goto J
bV:
	hF = m.G10
	if bS == hF {
		hG = m.G10
		hH = *(*int32)(unsafe.Add(a, uint32(hG)+44))
		hI = m.T0[hH].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = hI
		goto aC
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[159])))
	hL = m.Env.PyObject_Format(m, f, hK)
	a = m.M
	ay = hL
	goto aC
bJ:
	hP = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	w = hP
	goto bK
bL:
	dV = 0
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < dV {
		e6 = dU
		e7 = dV
		e8 = w
		goto ad
	}
	dX = dW
	goto bM
bN:
	h0 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[161])))
	if bb == 0 {
		goto bW
	}
	h1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	az = h1
bX:
	bd = 230
	if az == 0 {
		an = bd
		goto d
	}
	h3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[149])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if d8 == 0 {
		goto bY
	}
	h5 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	be = h5
bZ:
	if be == 0 {
		b5 = bd
		b6 = az
		goto I
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		goto b0
	}
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = bd
	J = g
	K = d
	L = i
	N = be
	O = 0
	P = az
	Q = am
	goto b
bO:
	hX = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	z = hX
	goto bP
aB:
	hZ = m.Env.PyList_Append(m, g, z)
	a = m.M
	if hZ == -1 {
		b5 = d1
		b6 = z
		goto I
	}
	goto bR
bW:
	h2 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	az = h2
	goto bX
bY:
	h6 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	be = h6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d9 <= bf {
		goto aD
	}
	if bf <= d9>>1 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ea + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bf<<2))) = x
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto aE
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto bS
aD:
	h8 = m.Env.PyList_Append(m, h, x)
	a = m.M
	if h8 == -1 {
		an = bd
		goto d
	}
	goto b2
bk:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ef + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eg + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = h
	aP = s
	aQ = t
	aR = bg
	aS = p
	aT = e
	aU = h
	aV = g
	aW = l
	aX = k
	goto T
bi:
	ia = m.G26
	if bT != ia {
		goto b5
	}
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bh = id
aF:
	if bh == 0 {
		b2 = W
		b3 = v
		b4 = am
		goto J
	}
	S = bh
	goto aj
b5:
	ie = m.G10
	if bT == ie {
		ig = m.G10
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bh = ii
		goto aF
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[159])))
	il = m.Env.PyObject_Format(m, d, ik)
	a = m.M
	bh = il
	goto aF
bj:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = et + 1
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
b7:
	bV = 2
	bW = b + 72
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = aA
	bi = bV
	bj = bW
	aC = aB
	goto K
bg:
	iu = m.G26
	if bX != iu {
		goto b8
	}
	iv = m.G26
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
	ix = m.T0[iw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bk = ix
aG:
	if bk == 0 {
		goto ae
	}
	T = bk
	goto ah
b8:
	iy = m.G10
	if bX == iy {
		iz = m.G10
		iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
		iB = m.T0[iA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bk = iB
		goto aG
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[159])))
	iE = m.Env.PyObject_Format(m, d, iD)
	a = m.M
	bk = iE
	goto aG
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iL = m.G12
	if iK == iL {
		goto b9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = -2147483647
	b1 = iM
	eU = cQ
	aG = y
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aH = Fn10026(m, aG, eU, eT)
	a = m.M
	Fn10003(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	aI = 0
	if aH == aI {
		A = aw
		B = aI
		goto a
	}
	eZ = 0
	Fn10062(m, aH, eZ, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e0 {
		A = aw
		B = aI
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e1
	if e1 != 0 {
		A = aw
		B = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = aw
	B = aI
	goto a
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eP + 1
cb:
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eQ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eQ + 1
cc:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	eT = 2
	b1 = b0
	eU = b + 72
	aG = bZ
	goto ca
}
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, W, cz, J, ay, X, az, Y, aA, Z, aB, aa, aC, cA, cB int32
	var ab, aD, ac, aE, ad, aF, ae, aG, K, cC, cD, cE, cF, cG, aH, aI int32
	var af, aJ, ag, cH, aK, aL, ah, o, p, cI, cJ, cK, cL, aM, aN, aO int32
	var cM, cN, cO, cP, cQ, ai, cR, v, aP, aQ, cS, cT, cU, aR, g, aS int32
	var cV, aj, cW, w, aT, aU, cX, cY, cZ, aV, i, c0, c1, ak, al, aW int32
	var aX, aY, aZ, x, q, a0, a1, c, a2, a3, a4, a5, L, a6, c2, am int32
	var c3, y, a7, a8, c4, c5, c6, a9, j, c7, c8, an, ao, ba, bb, bc int32
	var bd, r, be, z, bf, h, bg, bh, bi, bj, ap, bk, c9, aq, da, A int32
	var bl, bm, db, dc, dd, bn, k, de, df, ar, as, bo, bp, bq, br, bs int32
	var B, s, bt, n, bu, bv, bw, bx, by, dg, at, dh, C, bz, bA, di int32
	var dj, dk, bB, l, dl, dm, au, av, bC, bD, bE, bF, D, t, bG, bH int32
	var E, bI, bJ, bK, bL, dn, do, aw, ax, bM, bN, bO, bP, F, bQ, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var d, e, f, b7, b8, b9, ca, cb, cc, cd, ce, cf, G, N, cg, ch int32
	var O, ci, cj, P, ck, cl, Q, cm, cn, H, R, dp, dq, dr, S, co int32
	var cp, T, cq, cr, U, cs, ct, V, cu, cv, cw, I int32
	var cx, ds, dt int64
	_, _ = cE, dr
	cy = m.G0
	b = cy - 112
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	ds = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dt
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 85785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, K+124398, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto h
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto i
	}
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cs {
		goto i
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ct
	if ct != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cu {
		goto j
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cv
	if cv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	cw = m.G1
	Fn10248(m, cw+85767, 280, cw+2765)
	a = m.M
	I = 0
f:
	m.G0 = b + 112
	return I
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto e
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 85785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, R+124398, b+32)
	a = m.M
	goto d
Z:
	H = p + 2
	goto c
aa:
	H = p + 3
	goto c
g:
	aO = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
	ai = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[166])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if v == 0 {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
	g = v
y:
	aS = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[165])))
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[167])))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cV, aj, cW)
	a = m.M
	if w == 0 {
		goto ac
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		i = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	i = w
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G12
	if c0 == c1 {
		goto ad
	}
	x = i
	q = 0
	a0 = b + 84
	a1 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	c = Fn10241(m, x, a0, a1)
	a = m.M
	if q == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	L = 0
	if c == L {
		b5 = L
		goto B
	}
	a6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[165])))
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[167])))
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c2, am, c3)
	a = m.M
	if y == 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		j = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a7 + 1
	j = y
C:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c8 = m.G12
	if c7 == c8 {
		goto ag
	}
	r = 0
	be = b + 84
	z = j
	bf = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = Fn10241(m, z, be, bf)
	a = m.M
	if r == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	ap = 0
	if h != 0 {
		goto ai
	}
	d = ap
	e = 0
	f = c
a:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b7 {
		goto E
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
	if b8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if f == 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto m
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ca
	if ca != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	cf = m.G1
	Fn10248(m, cf+85767, 281, cf+2765)
	a = m.M
	G = 0
aj:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto o
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto p
	}
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto p
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ck {
		goto q
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cl
	if cl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		I = G
		goto f
	}
	cm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cm {
		I = G
		goto f
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cn
	if cn != 0 {
		I = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = G
	goto f
F:
	aH = 0
	aI = (aH - l2) & 3
	if aI == aH {
		ah = l2
		goto ak
	}
	af = b + 64 + l2<<2
	aJ = aI
	ag = l2
al:
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if cH == 0 {
		H = ag
		goto c
	}
	aK = ag + 1
	aL = aJ + -1
	if aL != 0 {
		af = af + 4
		aJ = aL
		ag = aK
		goto al
	}
	ah = aK
ak:
	if uint32(l2+-1) < 3 {
		goto g
	}
	o = b + 64 + ah<<2
	p = ah
am:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if cI == 0 {
		H = p
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cJ != 0 {
		goto an
	}
	H = p + 1
	goto c
W:
	cF = m.G1
	cG = Fn10381(m, l3, ay, b+80, b+64, l2, J, cF+85785)
	a = m.M
	if cG < 0 {
		goto d
	}
	goto F
u:
	if l2 != 4 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	cA = m.G1
	cB = Fn10381(m, l3, ay, b+80, b+64, l2, J, cA+85785)
	a = m.M
	if cB < 0 {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto F
w:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	goto w
X:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto x
an:
	cK = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cK == 0 {
		goto Z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cL == 0 {
		goto aa
	}
	aM = 4
	aN = p + aM
	if aN != aM {
		o = o + 16
		p = aN
		goto am
	}
	goto g
ab:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto aw
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aQ, cT)
	a = m.M
	if cU == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aR = Fn10251(m, ai)
	a = m.M
	if aR == 0 {
		goto b
	}
	g = aR
	goto y
B:
	b6 = 0
	d = b5
	e = b6
	f = b6
	goto a
G:
	b5 = 0
	goto B
ac:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ax
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aU, cY)
	a = m.M
	if cZ == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	aV = Fn10251(m, aj)
	a = m.M
	if aV == 0 {
		goto G
	}
	i = aV
	goto z
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
az:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	x = ak
	q = al
	a0 = b + 80
	a1 = 2
	goto ae
af:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto I
	}
	c4 = m.G22
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_GivenExceptionMatches(m, a8, c5)
	a = m.M
	if c6 != 0 {
		goto aA
	}
	d = L
	e = 0
	f = c
	goto a
I:
	a9 = Fn10251(m, am)
	a = m.M
	if a9 != 0 {
		j = a9
		goto C
	}
	d = L
	e = 0
	f = c
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ag:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	r = ao
	be = b + 80
	z = an
	bf = 2
	goto ah
ai:
	bk = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[165])))
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[167])))
	da = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c9, aq, da)
	a = m.M
	if A == 0 {
		goto aD
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		k = A
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	k = A
K:
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	df = m.G12
	if de == df {
		goto aE
	}
	bs = b + 84
	B = k
	s = 0
	bt = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	n = Fn10241(m, B, bs, bt)
	a = m.M
	if s == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if n != 0 {
		goto aG
	}
	d = 0
	e = h
	f = c
	goto a
aD:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aH
	}
	db = m.G22
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bm, dc)
	a = m.M
	if dd == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bn = Fn10251(m, aq)
	a = m.M
	if bn == 0 {
		d = ap
		e = h
		f = c
		goto a
	}
	k = bn
	goto K
aE:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bo + 1
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	bs = b + 80
	B = ar
	s = as
	bt = 2
	goto aF
aG:
	by = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[165])))
	at = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[168])))
	dh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dg, at, dh)
	a = m.M
	if C == 0 {
		goto aK
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bz {
		l = C
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bz + 1
	l = C
N:
	dl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dm = m.G12
	if dl == dm {
		goto aL
	}
	D = l
	t = 0
	bG = b + 84
	bH = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	E = Fn10241(m, D, bG, bH)
	a = m.M
	if t == 0 {
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto s
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	if bJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if E == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	do = m.G12
	if dn == do {
		goto aN
	}
	F = g
	bQ = b + 80 | 4
	u = 0
	bR = -2147483644
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	bS = Fn10241(m, F, bQ, bR)
	a = m.M
	if u == 0 {
		goto t
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto t
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto P
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bX {
		goto Q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bY
	if bY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto S
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if bS != 0 {
		G = bS
		goto aj
	}
	goto b
aK:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aP
	}
	di = m.G22
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_GivenExceptionMatches(m, bA, dj)
	a = m.M
	if dk == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bB = Fn10251(m, at)
	a = m.M
	if bB == 0 {
		d = n
		e = h
		f = c
		goto a
	}
	l = bB
	goto N
aL:
	au = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bC {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bC + 1
aQ:
	bD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bD {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bD + 1
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto U
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	D = au
	t = av
	bG = b + 80
	bH = 2
	goto aM
aN:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bM + 1
aS:
	bN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bN {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bN + 1
aT:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	F = aw
	bQ = b + 80
	u = ax
	bR = 5
	goto aO
}
func Fn10732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fC, b, fD, bm, bn, bZ, bo, fE, fF, K, aP, fG, fH, fI, aQ int32
	var b0, d, aR, fJ, bp, fK, fL, fM, b1, fN, aS, fO, fP, fQ, b2, b3 int32
	var fR, k, b4, fS, fT, fU, fV, b5, b6, b7, b8, b9, ca, cb, cc, fW int32
	var fX, fY, fZ, cd, f0, f1, l, ce, bq, f2, f3, cf, cg, al, L, ch int32
	var ci, c, cj, f4, ck, f5, cl, f6, f7, f, aT, aU, f8, cm, f9, ga int32
	var gb, cn, gc, gd, co, ge, gf, cp, cq, br, N, cr, cs, gg, gh, bs int32
	var bt, ct, cu, gi, F, T, cv, gj, cw, gk, cx, gl, gm, g, G, aV int32
	var gn, cy, gp, gq, gr, cz, gs, gt, cA, gu, gv, cB, cC, bu, O, cD int32
	var cE, gw, gx, bv, bw, cF, cG, gy, H, U, B, cH, cI, cJ, aW, q int32
	var r, gz, gA, V, cK, cL, am, cM, cN, bx, cO, gB, by, gC, an, cP int32
	var cQ, gD, gE, gF, bz, cR, cS, I, gG, gH, aX, aY, cT, cU, cV, cW int32
	var ao, cX, W, cY, cZ, s, c0, c1, c2, c3, c4, gI, gJ, gK, gL, c5 int32
	var c6, c7, c8, gM, X, Y, c9, da, ap, db, dc, C, dd, de, df, aZ int32
	var n, o, gN, gO, Z, dg, dh, di, aa, dj, dk, dl, gP, bA, gQ, aq int32
	var dm, dn, gR, gS, gT, bB, ar, a0, do, dp, dq, dr, ds, gU, bC, gV int32
	var as, dt, du, gW, gX, gY, bD, J, gZ, g0, a1, a2, dv, dw, dx, dy int32
	var at, dz, ab, dA, dB, t, dC, dD, dE, dF, dG, g1, g2, g3, g4, dH int32
	var dI, dJ, dK, g5, dL, dM, dN, dO, dP, au, av, g6, g7, D, a3, g8 int32
	var dQ, g9, dR, ha, hb, P, dS, hc, dT, hd, dU, he, hf, Q, hg, hh int32
	var a4, bE, dV, dW, dX, dY, a5, aw, dZ, d0, hi, R, d1, e, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, hj, hk, ed, ee, ax, ef, hl int32
	var bF, a6, eg, hm, eh, bG, ei, ej, ay, hn, ho, hp, hq, bH, ek, el int32
	var em, hr, hs, ht, az, en, a7, eo, bI, ep, bJ, eq, er, es, aA, aB int32
	var aC, et, eu, h, ev, ew, hu, a8, bK, hv, ex, hw, a9, bL, hx, ey int32
	var hy, hz, ez, eA, i, S, ac, eB, hA, hB, hC, hD, eC, eD, eE, bM int32
	var hE, eF, hF, eG, hG, hH, p, eH, hI, hJ, ba, eI, bN, eJ, eK, eL int32
	var eM, eN, hK, ad, eO, hL, eP, hM, hN, eQ, bb, eR, eS, eT, eU, eV int32
	var eW, eX, bc, bd, bO, bP, be, eY, eZ, bf, e0, hO, hP, hQ, hR, hS int32
	var bQ, bR, e1, ae, aD, aE, aF, e2, e3, aG, e4, e5, u, v, w, x int32
	var j, y, z, e6, e7, aH, e8, e9, fa, fb, aI, aJ, aK, aL, fc, bg int32
	var bh, bS, bT, bU, bV, bW, bX, bi, fd, fe, ff, fg, fh, fi, aM, fj int32
	var bj, fk, fl, bk, fm, fn, fo, fp, fq, af, ag, ah, ai, aj, ak, fr int32
	var fs, ft, fu, fv, fw, fx, fy, E, A, bl, fz, fA, fB, aN, aO int32
	var hT int64
	_, _, _, _, _, _, _ = fI, fQ, gb, gr, hq, ht, hS
	bY = 0
	fC = m.G0
	b = fC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	fD = m.G1
	hT = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == bY {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto c
	}
	if bm == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 22748
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 124857
	fO = m.G15
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aS+124398, b+80)
	a = m.M
c:
	fB = m.G1
	Fn10566(m, fB+22724, 433, fB+2275)
	a = m.M
	aN = 0
	aO = b
j:
	m.G0 = aO + 192
	return aN
M:
	b4 = 0
	if k != 0 {
		goto aM
	}
	bg = 436
m:
	bh = 0
	bS = bh
	bT = bh
	bU = bh
	bV = b4
	bW = bg
	bX = bh
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bi == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	ff = bX
	fg = bS
	fh = bT
	fi = bU
	aM = bV
	fj = bW
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fm {
		goto p
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fn
	if fn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	if aM == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	fq = m.G1
	Fn10566(m, fq+22724, fj, fq+2275)
	a = m.M
	af = 0
	ag = ff
	ah = fg
	ai = b
	aj = fh
	ak = fi
O:
	if ah == 0 {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto r
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto t
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if ag == 0 {
		E = af
		A = ai
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fx {
		E = af
		A = ai
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fy
	if fy != 0 {
		E = af
		A = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = af
	A = ai
e:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+140))
	if bl == 0 {
		aN = E
		aO = A
		goto j
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		aN = E
		aO = A
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		aN = E
		aO = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aN = E
	aO = A
	goto j
P:
	fR = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = fR
	goto M
aO:
	if K == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
u:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	fJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[170])))
	fK = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+87)))
	if fL&16 == aR {
		goto P
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if b1 == 0 {
		goto P
	}
	fN = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = fN
	goto M
K:
	if l2 != 1 {
		goto aL
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	d = aQ
	goto u
L:
	bo = 0
	fE = m.G1
	fF = Fn10684(m, l3, l1+l2<<2, b+144, bo, b+140, l2, bm, fE+22748, bo)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fF < bo {
		goto aO
	}
	if l2 != 0 {
		d = K
		goto u
	}
	if K != 0 {
		d = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 22748
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP + 124857
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+124398, b+112)
	a = m.M
	goto c
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	goto L
aM:
	fS = m.G18
	if k == fS {
		goto Q
	}
	fT = m.G17
	if k == fT {
		goto Q
	}
	fU = m.G5
	if k != fU {
		goto aR
	}
Q:
	fV = m.G18
	b7 = base.B2i32(k == fV)
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if b7 == 0 {
		goto aT
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		E = ca
		A = b
		goto e
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	E = cc
	A = b
	goto e
f:
	fc = 0
	bS = aI
	bT = fc
	bU = fc
	bV = aJ
	bW = aK
	bX = aL
	goto N
S:
	if aH == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = e8
	aJ = b4
	aK = e9
	aL = 0
	goto f
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aH = x
	e8 = y
	e9 = z
	goto S
b:
	x = 0
	j = u
	y = v
	z = w
	goto a
aR:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aS
	}
	u = k
	v = b5
	w = 436
	goto b
aT:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[171])))
	fY = m.Env.PyObject_GetOptionalAttr(m, d, fX, b+144)
	a = m.M
	if fY != 0 {
		goto aU
	}
	fZ = m.G17
	cd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cd {
		goto aV
	}
	f0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(f0))) = cd + 1
aV:
	f1 = m.G17
	al = 0
	L = f1
k:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto aW
	}
	if c != 0 {
		goto aX
	}
	bg = 441
	goto m
aU:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		bg = 438
		goto m
	}
	ce = m.G18
	bq = base.B2i32(l == ce)
	if l == ce {
		al = bq
		L = l
		goto k
	}
	f2 = m.G17
	if l == f2 {
		al = bq
		L = l
		goto k
	}
	f3 = m.G5
	if l == f3 {
		al = bq
		L = l
		goto k
	}
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cf <= cg {
		al = cg
		L = l
		goto k
	}
	u = l
	v = cf
	w = 438
	goto b
V:
	if aE == 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e2 {
		goto w
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e3
	if e3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aG = 0
	if aD == aG {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e4 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	if e5 != 0 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	x = C
	j = c
	y = aG
	z = aF
	goto a
d:
	aD = aa
	aE = Z
	aF = ae
	goto V
W:
	ae = 444
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	goto W
g:
	Fn10537(m, av)
	a = m.M
	Fn10537(m, au)
	a = m.M
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[172])))
	D = Fn10555(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto aY
	}
	a3 = 0
	ff = a3
	fg = c
	fh = a3
	fi = a3
	aM = a3
	fj = 448
	goto aN
Y:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	au = dO
	av = dP
	goto g
Z:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	n = aZ
	o = aZ
x:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = Fn10716(m, C, gN, b+188, b+176, b+180, dd)
	a = m.M
	switch gO + 1 {
	case 0:
		aD = n
		aE = o
		aF = 443
		goto V
	case 1:
		goto aZ
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	dl = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[173])))
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[174])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bA, gQ)
	a = m.M
	if aq == 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	ar = aq
a2:
	a0 = 444
	do = m.Env.PyObject_IsInstance(m, aa, ar)
	a = m.M
	if do == -1 {
		ae = a0
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if do != 0 {
		n = aa
		o = Z
		goto x
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[173])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[175])))
	gV = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bC, gV)
	a = m.M
	if as == dr {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	J = as
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = m.G12
	if gZ == g0 {
		goto a6
	}
	at = J
	dz = -2147483646
	ab = 0
	dA = b + 148
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	dB = 0
	t = Fn10563(m, at, dA, dz, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if ab == dB {
		goto A
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	if t == dG {
		ae = a0
		goto d
	}
	g1 = m.G18
	if t == g1 {
		goto ad
	}
	g2 = m.G17
	if t == g2 {
		goto ad
	}
	g3 = m.G5
	if t != g3 {
		goto a8
	}
ad:
	g4 = m.G18
	dI = base.B2i32(t == g4)
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if dI != 0 {
		n = aa
		o = Z
		goto x
	}
	g5 = m.Env.PyDict_SetItem(m, c, Z, aa)
	a = m.M
	if g5 == 0 {
		n = aa
		o = Z
		goto x
	}
	ae = 442
	goto d
af:
	C = N
	dd = 0
	goto Z
aW:
	if c != 0 {
		goto ba
	}
	bg = 447
	goto m
aX:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	f4 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[176])))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cl == cj {
		goto bb
	}
	f6 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	f = f6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	aT = 443
	aU = 0
	if f == aU {
		u = c
		v = aU
		w = aT
		goto b
	}
	f8 = m.G5
	if f != f8 {
		goto bd
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 20011
	f9 = m.G4
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, cm+124562, b+64)
	a = m.M
	u = c
	v = aU
	w = aT
	goto b
bb:
	f7 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	f = f7
	goto bc
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gc = m.G16
	gd = m.G1
	if cn == gc {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[177])))
	ge = m.G35
	if cn != ge {
		goto bf
	}
be:
	gf = m.Env.PyDict_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gf
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		F = f
		T = 1
		goto h
	}
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	F = f
	T = cq
h:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	if F == 0 {
		u = c
		v = aU
		w = aT
		goto b
	}
	C = F
	dd = T
	goto Z
bf:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	if co == br {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	N = m.Env.PyObject_VectorcallMethod(m, co, b+144, int32(-2147483647), int32(0))
	a = m.M
	if N != 0 {
		goto bh
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	u = c
	v = cr
	w = aT
	goto b
bg:
	gi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	F = gi
	T = br
	goto h
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gg = m.G13
	if cs == gg {
		goto af
	}
	gh = m.G14
	if cs == gh {
		goto af
	}
	bs = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bt = 0
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		F = bs
		T = bt
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		F = bs
		T = bt
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = bs
	T = bt
	goto h
ba:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	gj = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[176])))
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cx == cv {
		goto bi
	}
	gl = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	g = gl
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	G = 447
	aV = 0
	if g == aV {
		u = c
		v = aV
		w = G
		goto b
	}
	gn = m.G5
	if g != gn {
		goto bk
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 20011
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cy+124562, b)
	a = m.M
	u = c
	v = aV
	w = G
	goto b
bi:
	gm = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	g = gm
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G16
	gt = m.G1
	if cz == gs {
		goto bl
	}
	cA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[177])))
	gu = m.G35
	if cz != gu {
		goto bm
	}
bl:
	gv = m.Env.PyDict_Size(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		H = g
		U = 1
		goto i
	}
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + cC
	H = g
	U = cC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H == 0 {
		u = c
		v = aV
		w = G
		goto b
	}
	B = H
	cH = U
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	q = aW
	r = aW
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gA = Fn10716(m, B, gz, b+184, b+172, b+180, cH)
	a = m.M
	switch gA + 1 {
	case 0:
		X = q
		Y = r
		goto ai
	case 1:
		goto bo
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bx
	cO = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[173])))
	by = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[175])))
	gC = *(*int32)(unsafe.Add(a, uint32(by)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gB, by, gC)
	a = m.M
	if an == bx {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	I = an
br:
	gG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = m.G12
	if gG == gH {
		goto bs
	}
	ao = I
	cX = -2147483646
	W = 0
	cY = b + 148
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	cZ = 0
	s = Fn10563(m, ao, cY, cX, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	if W == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	if s == c4 {
		goto l
	}
	gI = m.G18
	if s == gI {
		goto ak
	}
	gJ = m.G17
	if s == gJ {
		goto ak
	}
	gK = m.G5
	if s != gK {
		goto bu
	}
ak:
	gL = m.G18
	c6 = base.B2i32(s == gL)
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c6 != 0 {
		q = am
		r = V
		goto ah
	}
	gM = m.Env.PyDict_SetItem(m, c, V, am)
	a = m.M
	if gM == 0 {
		q = am
		r = V
		goto ah
	}
	X = am
	Y = V
ai:
	if Y == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ap = 0
	if X == ap {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = B
	j = c
	y = ap
	z = G
	goto a
am:
	B = O
	cH = 0
	goto bn
bm:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	if cA == bu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cA, b+144, int32(-2147483647), int32(0))
	a = m.M
	if O != 0 {
		goto bx
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	u = c
	v = cD
	w = G
	goto b
bw:
	gy = m.Env.PyObject_GetIter(m, g)
	a = m.M
	H = gy
	U = bu
	goto i
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gw = m.G13
	if cE == gw {
		goto am
	}
	gx = m.G14
	if cE == gx {
		goto am
	}
	bv = m.Env.PyObject_GetIter(m, O)
	a = m.M
	bw = 0
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		H = bv
		U = bw
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		H = bv
		U = bw
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	H = bv
	U = bw
	goto i
l:
	X = am
	Y = V
	goto ai
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		au = q
		av = r
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		au = q
		av = r
		goto g
	}
	dN = B
	dO = q
	dP = r
	goto Y
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto an
	}
	gD = m.G22
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, cQ, gE)
	a = m.M
	if gF != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto l
an:
	bz = Fn10572(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	if bz != 0 {
		I = bz
		goto br
	}
	goto l
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bs:
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	ao = aY
	cX = 3
	W = aX
	cY = b + 144
	goto bt
bu:
	c5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c5 < 0 {
		goto l
	}
	c6 = c5
	goto bv
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		au = n
		av = o
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		au = n
		av = o
		goto g
	}
	dN = C
	dO = n
	dP = o
	goto Y
a0:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ap
	}
	gR = m.G22
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dn, gS)
	a = m.M
	if gT != 0 {
		goto bB
	}
	e1 = b + 180
	goto X
ap:
	bB = Fn10572(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	if bB == 0 {
		goto W
	}
	ar = bB
	goto a2
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a3:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, du, gX)
	a = m.M
	if gY != 0 {
		goto bC
	}
	e1 = b + 172
	goto X
aq:
	bD = Fn10572(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	if bD == 0 {
		ae = a0
		goto d
	}
	J = bD
	goto a5
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dv + 1
bD:
	dw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	at = a2
	dz = 3
	ab = a1
	dA = b + 144
	goto a7
a8:
	dH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dH < 0 {
		ae = a0
		goto d
	}
	dI = dH
	goto a9
aY:
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[178])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dR == 0 {
		goto bF
	}
	ha = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	P = ha
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	dS = 0
	if P == dS {
		goto as
	}
	hc = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[179])))
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dU == 0 {
		goto bH
	}
	he = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	Q = he
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	if Q == 0 {
		goto as
	}
	hg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hh = m.G12
	if hg == hh {
		goto bJ
	}
	a5 = 0
	aw = D
	dZ = b + 144 | 4
	d0 = -2147483646
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	hi = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[180])))
	if R == 0 {
		eb = a5
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d1 + 1
bM:
	e = m.Env.PyObject_Vectorcall(m, aw, dZ, d0, R)
	a = m.M
	Fn10537(m, a5)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	if e != 0 {
		goto bN
	}
	eb = ea
bL:
	aH = eb
	e8 = c
	e9 = 448
	goto S
bF:
	hb = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	P = hb
	goto bG
as:
	aI = c
	aJ = 0
	aK = 448
	aL = dS
	goto f
bH:
	hf = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	Q = hf
	goto bI
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	a5 = bE
	aw = a4
	dZ = b + 144
	d0 = 3
	goto bK
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hj = m.G13
	if ec == hj {
		goto bQ
	}
	hk = m.G14
	if ec != hk {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != 3 {
		ay = ed
		goto ay
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		bF = ee
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = hl
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eg {
		eh = bF
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg + 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eh = hm
bT:
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ei <= 1073741823 {
		bJ = bG
		eq = ax
		er = a6
		es = ei
		goto az
	}
	aA = bG
	aB = ax
	aC = a6
aA:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = aA
	S = aB
	ac = aC
F:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	hA = m.G18
	if i == hA {
		goto aB
	}
	hB = m.G17
	if i == hB {
		goto aB
	}
	hC = m.G5
	if i != hC {
		goto bU
	}
aB:
	hD = m.G18
	eE = base.B2i32(i == hD)
bV:
	if eE == 0 {
		goto bW
	}
	bM = 0
	Fn10603(m, i, bM, bM)
	a = m.M
	bc = bM
	bd = 450
G:
	bS = c
	bT = S
	bU = ac
	bV = bc
	bW = bd
	bX = i
	goto N
H:
	x = bQ
	j = e
	y = c
	z = bR
	goto a
I:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	e0 = 448
	hO = Fn10717(m)
	a = m.M
	if hO == bf {
		goto bX
	}
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
bY:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	bK = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	hv = m.G1
	if bK != 0 {
		goto bZ
	}
	ex = 0
	bO = hv + 27538
	bP = ex
	be = ex
	goto I
aE:
	bQ = 0
	bR = 448
	goto H
bR:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if h != 0 {
		goto bY
	}
	goto aE
az:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = es + 1
	aA = bJ
	aB = eq
	aC = er
	goto aA
b0:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = en + 1
b1:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eo {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eo + 1
b2:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741824 <= ep {
		aA = bI
		aB = az
		aC = a7
		goto aA
	}
	bJ = bI
	eq = az
	er = a7
	es = ep
	goto az
ay:
	if ay < 4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	hn = m.G1
	ho = m.G9
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+124482, b+16)
	a = m.M
	goto aE
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ej == 3 {
		goto b0
	}
	ay = ej
	goto ay
b3:
	bH = 0
	ek = 448
	if ay < bH {
		bQ = bH
		bR = ek
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	el = m.G1
	if ay == 1 {
		goto b4
	}
	em = 27538
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	hr = m.G9
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, el+52812, b+32)
	a = m.M
	bQ = bH
	bR = ek
	goto H
b4:
	em = 124857
	goto b5
bZ:
	hw = m.G1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a9 == 0 {
		bO = hw + 124857
		bP = 1
		be = 0
		goto I
	}
	bL = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	hx = m.G1
	if bL == 0 {
		bO = hx + 27538
		bP = 2
		be = a9
		goto I
	}
	ey = 0
	hy = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hz = Fn10720(m, hy, 3)
	a = m.M
	if !(ey <= hz) {
		aI = c
		aJ = a9
		aK = 448
		aL = ey
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto aF
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = bL
	S = bK
	ac = a9
	goto F
bU:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bV
	}
	bc = eC
	bd = 449
	goto G
bW:
	hE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[176])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eG == 0 {
		goto b6
	}
	hG = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, eF)
	a = m.M
	p = hG
b7:
	if p == 0 {
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	ba = m.Env.PyObject_VectorcallMethod(m, hJ, b+144, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if eI < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
J:
	if ba == 0 {
		goto aG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	hK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[182])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	hL = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hL
	eP = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	eQ = 0
	bb = m.Env.PyObject_VectorcallMethod(m, hN, b+144, int32(-2147483644), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	if bb != 0 {
		goto cb
	}
	bc = eQ
	bd = 452
	goto G
b6:
	hH = m.Env.PyObject_GetAttr(m, d, eF)
	a = m.M
	p = hH
	goto b7
aG:
	bc = 0
	bd = 451
	goto G
b9:
	bN = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eK = bN
cd:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto J
cc:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto J
	}
	eK = eJ
	goto cd
cb:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		af = eV
		ag = i
		ah = c
		ai = b
		aj = S
		ak = ac
		goto O
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	af = eX
	ag = i
	ah = c
	ai = b
	aj = S
	ak = ac
	goto O
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	hP = m.G1
	hQ = m.G9
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, hP+52812, b+48)
	a = m.M
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
}
