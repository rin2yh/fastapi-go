//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p68"
	"unsafe"
)

func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn373(m, k)
	a = m.M
	Fn373(m, j)
	a = m.M
	Fn373(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+91022, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eb, b, aZ, aq, bs, a0, bt, a1, bu, a2, bv, a3, bw, a4, bx int32
	var a5, ec, ed, a6, by, a7, bz, a8, bA, a9, bB, ba, bC, ar, ee, ef int32
	var eg, bb, eh, ei, bD, bc, bE, bd, ej, bF, bG, be, K, L, ek, el int32
	var em, en, bH, A, u, eo, ep, eq, bf, er, bI, es, et, eu, ev, N int32
	var bg, ew, ex, V, bJ, bK, bL, bM, bN, bO, e, f, bP, ey, W, ez int32
	var bQ, bh, eA, eB, eC, eD, bR, v, eE, eF, eG, eH, eI, bi, bS, bT int32
	var bU, bV, bW, eJ, as, at, eK, eL, eM, bX, i, eN, X, au, eO, eP int32
	var eQ, bY, h, eR, eS, eT, j, eU, av, eV, eW, eX, bZ, x, bj, eY int32
	var eZ, e0, b0, b1, b2, Y, e1, e2, e3, e4, aw, ax, ay, b3, Z, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, e5, e6, aa, cc, cd, ce, cf, cg, ch int32
	var e7, ab, e8, ci, bk, e9, fa, fb, fc, cj, w, fd, fe, ff, fg, fh int32
	var bl, ck, cl, cm, cn, co, fi, az, aA, fj, fk, fl, cp, k, fm, aB int32
	var fn, fo, l, fp, aC, fq, fr, fs, cq, n, ft, aD, fu, fv, fw, cr int32
	var y, bm, fx, fy, fz, cs, ct, cu, ac, fA, fB, fC, fD, aE, aF, aG int32
	var cv, ad, cw, cx, cy, cz, cA, cB, cC, cD, fE, fF, ae, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, fG, cN, aH, fH, fI, fJ, cO, d, cP, fK int32
	var cQ, cR, cS, aI, fL, fM, cT, cU, fN, fO, fP, fQ, fR, O, cV, fS int32
	var fT, cW, cX, cY, B, fU, fV, g, cZ, c0, c1, fW, c2, c3, c4, aJ int32
	var fX, fY, c5, c6, bn, c7, fZ, f0, f1, f2, C, f3, f4, o, c8, c9 int32
	var bo, aK, f5, aL, f6, f7, f8, da, z, bp, f9, ga, gb, db, dc, dd int32
	var af, gc, gd, ge, gf, aM, aN, aO, de, ag, df, dg, dh, di, dj, dk int32
	var dl, dm, gg, gh, ah, dn, do, dp, dq, dr, ds, dt, P, Q, du, dv int32
	var dw, dx, D, E, F, dy, dz, dA, dB, dC, dD, dE, dF, R, S, T int32
	var U, bq, p, q, r, s, t, dG, dH, G, ai, H, aj, dI, dJ, dK int32
	var dL, I, J, dM, dN, ak, al, c, dO, gi, am, an, dP, dQ, aP, dR int32
	var dS, aQ, dT, dU, aR, dV, dW, aS, dX, dY, ao, aT, gj, gk, gl, aU int32
	var dZ, d0, aV, d1, d2, aW, d3, d4, aX, d5, d6, aY, d7, d8, d9, ap int32
	var ea, gm, gn, gp int64
	_, _ = eg, gl
	br = 0
	eb = m.G0
	b = eb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ea
	aZ = m.G1
	gm = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gp
	if l3 == br {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto h
	}
	if aq == 0 {
		goto H
	}
	bs = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 49210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 24710
	ee = m.G10
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, ar+98279, b)
	a = m.M
i:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		goto q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aW == 0 {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		goto r
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d4
	if d4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX == 0 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d5 {
		goto s
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d6
	if d6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aY == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	d9 = m.G1
	Fn393(m, d9+49191, 4005, d9+1936)
	a = m.M
	ap = 0
j:
	m.G0 = b + 128
	return ap
h:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU == 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dZ {
		goto i
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d0
	if d0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 49210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 24710
	gj = m.G10
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, aT+98279, b+32)
	a = m.M
	goto h
as:
	ao = L + 2
	goto c
at:
	ao = L + 3
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+87)))
	if ep&1 != 0 {
		goto au
	}
	eq = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[4])))
	er = m.G5
	if bf == er {
		goto av
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	es = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	et = m.G17
	if bI == et {
		goto M
	}
	if es&268435456 == 0 {
		goto M
	}
av:
	eu = m.Env.PyNumber_Remainder(m, bf, A)
	a = m.M
	N = eu
aw:
	bg = 4007
	if N == 0 {
		c = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	ew = m.G10
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	V = Fn404(m, ex, b+100, -2147483647)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto N
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bK
	if bK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if V == 0 {
		c = bg
		goto a
	}
	bL = 0
	Fn406(m, V, bL, bL)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bM {
		c = bg
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bN
	bO = 4007
	if bN == 0 {
		ak = V
		al = bO
		goto d
	}
	c = bO
a:
	dO = m.G1
	Fn393(m, dO+49191, c, dO+1936)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	am = 0
	an = gi
ax:
	if an == 0 {
		goto u
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dQ
	if dQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aP == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ == 0 {
		goto w
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto w
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dU
	if dU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dV {
		goto x
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dW
	if dW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS == 0 {
		ap = am
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		ap = am
		goto j
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		ap = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ap = am
	goto j
O:
	bD = (1 - l2) & 3
	if bD == 0 {
		be = l2
		goto ay
	}
	bc = b + 64 + l2<<2
	bE = bD
	bd = l2
az:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ej == 0 {
		ao = bd
		goto c
	}
	bF = bd + 1
	bG = bE + -1
	if bG != 0 {
		bc = bc + 4
		bE = bG
		bd = bF
		goto az
	}
	be = bF
ay:
	if uint32(l2+-2) < 3 {
		goto k
	}
	K = b + 64 + be<<2
	L = be
aA:
	ek = *(*int32)(unsafe.Add(a, uint32(K)))
	if ek == 0 {
		ao = L
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if el != 0 {
		goto aB
	}
	ao = L + 1
	goto c
ap:
	bb = 0
	eh = m.G1
	ei = Fn529(m, l3, bs, b+96, bb, b+64, l2, aq, eh+49210, bb)
	a = m.M
	if ei < bb {
		goto h
	}
	goto O
H:
	if l2 != 5 {
		goto ar
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = by + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bz {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bz + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	goto k
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bx {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bx + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = 0
	ec = m.G1
	ed = Fn529(m, l3, bs, b+96, a5, b+64, l2, aq, ec+49210, a5)
	a = m.M
	if ed < a5 {
		goto h
	}
	if 4 < uint32(l2) {
		goto k
	}
	goto O
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bw {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bw + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a3
	goto I
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bv {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bv + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	goto J
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	goto K
aq:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bt {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bt + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0
	goto L
aB:
	em = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if em == 0 {
		goto as
	}
	en = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if en == 0 {
		goto at
	}
	bH = L + 4
	if bH != 5 {
		K = K + 16
		L = bH
		goto aA
	}
	goto k
d:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = al
	goto a
au:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ey = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[5])))
	ez = m.G5
	if W != ez {
		goto aM
	}
	bQ = m.G5
	if f != bQ {
		goto l
	}
	bV = bQ
aN:
	bW = Fn564(m, u, e)
	a = m.M
	if 0 <= bW {
		goto aO
	}
	c = 4009
	goto a
M:
	ev = m.Env.PyUnicode_Format(m, bf, A)
	a = m.M
	N = ev
	goto aw
e:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		c = J
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		c = J
		goto a
	}
	ak = I
	al = J
	goto d
m:
	if G == 0 {
		goto y
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto y
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if ai == 0 {
		c = aj
		goto a
	}
	I = ai
	J = aj
	goto e
b:
	dG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dG {
		G = p
		ai = r
		H = s
		aj = t
		goto m
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dH
	if dH != 0 {
		G = p
		ai = r
		H = s
		aj = t
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = p
	ai = r
	H = s
	aj = t
	goto m
f:
	bq = 0
	if S == bq {
		G = R
		ai = bq
		H = T
		aj = U
		goto m
	}
	p = R
	q = S
	r = bq
	s = T
	t = U
	goto b
P:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	R = dB
	S = dC
	T = dE
	U = dF
	goto f
g:
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if dy <= 1073741823 {
		goto aP
	}
	R = D
	S = E
	T = F
	U = 4010
	goto f
Q:
	dx = 0
	D = dx
	E = dx
	F = X
	goto g
n:
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du <= 1073741823 {
		goto aQ
	}
	R = P
	S = Q
	T = l
	U = 4013
	goto f
A:
	P = 0
	Q = aB
	goto n
o:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[6])))
	g = m.Env.PyObject_Format(m, B, fV)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto R
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if g != 0 {
		goto aR
	}
	I = d
	J = 4016
	goto e
B:
	fR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[7])))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	cW = m.Env.PyObject_VectorcallMethod(m, fT, b+96, int32(-2147483644), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	if cW != 0 {
		am = cW
		an = bP
		goto ax
	}
	c = 4017
	goto a
aT:
	e7 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	e8 = m.G5
	if ab != e8 {
		goto aU
	}
	ci = m.G5
	if e != ci {
		goto p
	}
	cn = ci
aV:
	co = Fn578(m, u, f)
	a = m.M
	if 0 <= co {
		goto aW
	}
	c = 4012
	goto a
C:
	bV = f
	goto aN
T:
	if bU == 0 {
		goto aT
	}
	goto C
l:
	bR = 4008
	v = m.Env.PyObject_RichCompare(m, f, W, int32(2))
	a = m.M
	if v == 0 {
		c = bR
		goto a
	}
	eE = m.G31
	if v == eE {
		goto U
	}
	eF = m.G30
	if v == eF {
		goto U
	}
	eG = m.G5
	if v != eG {
		goto aX
	}
U:
	eH = m.G31
	bi = base.B2i32(v == eH)
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bS {
		goto V
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bT
	if bT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if bi < 0 {
		c = bR
		goto a
	}
	bU = bi
	goto T
aM:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eA = m.G35
	if bh == eA {
		goto l
	}
	eB = m.G36
	if bh != eB {
		goto aZ
	}
	if f == W {
		goto C
	}
	goto l
aZ:
	eC = m.G17
	if bh != eC {
		goto l
	}
	if f == W {
		goto C
	}
	eD = m.Env.PyUnicode_Equal(m, f, W)
	a = m.M
	bU = base.B2i32(eD != 0)
	goto T
aX:
	eI = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bi = eI
	goto aY
aO:
	if bW == 0 {
		goto B
	}
	eJ = m.G1
	as = 4010
	at = m.Env.PyObject_Str(m, A)
	a = m.M
	if at == 0 {
		c = as
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[10])))
	eL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	eM = m.G17
	if eL == eM {
		i = at
		goto a0
	}
	bX = Fn802(m, at, eK)
	a = m.M
	if bX == 0 {
		c = as
		goto a
	}
	i = bX
a0:
	eN = m.G1
	X = 0
	au = m.Env.PyObject_Str(m, bV)
	a = m.M
	if au == X {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[10])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eQ = m.G17
	if eP == eQ {
		h = au
		goto a1
	}
	bY = Fn802(m, au, eO)
	a = m.M
	if bY == 0 {
		goto Q
	}
	h = bY
a1:
	eR = m.G1
	eS = Fn803(m, e)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[6])))
	j = Fn802(m, eS, eT)
	a = m.M
	if j == 0 {
		D = 0
		E = h
		F = X
		goto g
	}
	eU = m.G1
	av = m.Env.PyObject_Str(m, u)
	a = m.M
	if av == 0 {
		D = j
		E = h
		F = X
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[10])))
	eW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eX = m.G17
	if eW == eX {
		x = av
		goto a2
	}
	bZ = Fn802(m, av, eV)
	a = m.M
	if bZ == 0 {
		D = j
		E = h
		F = X
		goto g
	}
	x = bZ
a2:
	bj = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	Y = 7
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aw = 25
	ax = 31
	ay = 2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Z = Fn556(m, b+96, Y, e1+e2+e3+e4+23, b1<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b1)>>(uint(ay)%32))&Y|(b0<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b0)>>(uint(ay)%32))&Y)|(b2<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b2)>>(uint(ay)%32))&Y)|(b3<<(uint(aw)%32)>>(uint(ax)%32)+int32(uint32(b3)>>(uint(ay)%32))&Y))
	a = m.M
	if Z == 0 {
		D = j
		E = h
		F = x
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aa = Fn404(m, e6, b+92, -2147483647)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aa:
	if aa == 0 {
		c = as
		goto a
	}
	ce = 0
	Fn406(m, aa, ce, ce)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		c = as
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg
	ch = 4010
	if cg == 0 {
		ak = aa
		al = ch
		goto d
	}
	c = ch
	goto a
a3:
	cK = 4015
	cL = Fn578(m, u, f)
	a = m.M
	if cL < 0 {
		c = cK
		goto a
	}
	if cL != 0 {
		goto a4
	}
	cM = Fn564(m, u, e)
	a = m.M
	if cM < 0 {
		c = cK
		goto a
	}
	if cM == 0 {
		goto B
	}
a4:
	fG = m.G1
	cN = 4016
	aH = m.Env.PyObject_Str(m, A)
	a = m.M
	if aH == 0 {
		c = cN
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[10])))
	fI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fJ = m.G17
	if fI == fJ {
		d = aH
		goto a5
	}
	cO = Fn802(m, aH, fH)
	a = m.M
	if cO == 0 {
		c = cN
		goto a
	}
	d = cO
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+87)))
	if fK&1 == 0 {
		goto a6
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cQ {
		B = f
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cQ + 1
	B = f
	goto o
D:
	cn = e
	goto aV
ab:
	if cm == 0 {
		goto a3
	}
	goto D
p:
	cj = 4011
	w = m.Env.PyObject_RichCompare(m, e, ab, int32(2))
	a = m.M
	if w == 0 {
		c = cj
		goto a
	}
	fd = m.G31
	if w == fd {
		goto ac
	}
	fe = m.G30
	if w == fe {
		goto ac
	}
	ff = m.G5
	if w != ff {
		goto a7
	}
ac:
	fg = m.G31
	bl = base.B2i32(w == fg)
a8:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	if bl < 0 {
		c = cj
		goto a
	}
	cm = bl
	goto ab
aU:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e9 = m.G35
	if bk == e9 {
		goto p
	}
	fa = m.G36
	if bk != fa {
		goto a9
	}
	if e == ab {
		goto D
	}
	goto p
a9:
	fb = m.G17
	if bk != fb {
		goto p
	}
	if e == ab {
		goto D
	}
	fc = m.Env.PyUnicode_Equal(m, e, ab)
	a = m.M
	cm = base.B2i32(fc != 0)
	goto ab
a7:
	fh = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bl = fh
	goto a8
aW:
	if co == 0 {
		goto B
	}
	fi = m.G1
	az = 4013
	aA = m.Env.PyObject_Str(m, A)
	a = m.M
	if aA == 0 {
		c = az
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[10])))
	fk = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fl = m.G17
	if fk == fl {
		k = aA
		goto ba
	}
	cp = Fn802(m, aA, fj)
	a = m.M
	if cp == 0 {
		c = az
		goto a
	}
	k = cp
ba:
	fm = m.G1
	aB = 0
	fn = Fn803(m, f)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[6])))
	l = Fn802(m, fn, fo)
	a = m.M
	if l == aB {
		goto A
	}
	fp = m.G1
	aC = m.Env.PyObject_Str(m, cn)
	a = m.M
	if aC == 0 {
		goto A
	}
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[10])))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fs = m.G17
	if fr == fs {
		n = aC
		goto bb
	}
	cq = Fn802(m, aC, fq)
	a = m.M
	if cq == 0 {
		goto A
	}
	n = cq
bb:
	ft = m.G1
	aD = m.Env.PyObject_Str(m, u)
	a = m.M
	if aD == 0 {
		P = n
		Q = aB
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[10])))
	fv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fw = m.G17
	if fv == fw {
		y = aD
		goto bc
	}
	cr = Fn802(m, aD, fu)
	a = m.M
	if cr == 0 {
		P = n
		Q = aB
		goto n
	}
	y = cr
bc:
	bm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fz
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	cs = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	cu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = y
	ac = 7
	fA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aE = 25
	aF = 31
	aG = 2
	cv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ad = Fn556(m, b+96, ac, fA+fB+fC+fD+23, ct<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(ct)>>(uint(aG)%32))&ac|(cs<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cs)>>(uint(aG)%32))&ac)|(cu<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cu)>>(uint(aG)%32))&ac)|(cv<<(uint(aE)%32)>>(uint(aF)%32)+int32(uint32(cv)>>(uint(aG)%32))&ac))
	a = m.M
	if ad == 0 {
		P = n
		Q = y
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cw {
		goto ae
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cx
	if cx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	fE = m.G25
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	ae = Fn404(m, fF, b+92, -2147483647)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	if ae == 0 {
		c = az
		goto a
	}
	cG = 0
	Fn406(m, ae, cG, cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		c = az
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	cJ = 4013
	if cI == 0 {
		ak = ae
		al = cJ
		goto d
	}
	c = cJ
	goto a
a6:
	cR = *(*int32)(unsafe.Add(a, uint32(cP)+48))
	if cR == 0 {
		goto E
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+64))
	if cS == 0 {
		goto E
	}
	aI = m.T0[cS].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aI == 0 {
		goto E
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	fM = m.G36
	if fL == fM {
		B = aI
		goto o
	}
	cT = Fn804(m, aI)
	a = m.M
	if cT != 0 {
		B = cT
		goto o
	}
	I = d
	J = 4016
	goto e
E:
	cU = 4016
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN != 0 {
		I = d
		J = cU
		goto e
	}
	fO = m.G1
	fP = m.G10
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetString(m, fQ, fO+73213)
	a = m.M
	I = d
	J = cU
	goto e
aR:
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+87)))
	if fW&1 == 0 {
		goto bd
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		C = e
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c2 + 1
	C = e
F:
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[6])))
	o = m.Env.PyObject_Format(m, C, f4)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto aj
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	bo = 0
	aK = 4016
	if o != 0 {
		goto be
	}
	p = 0
	q = g
	r = d
	s = bo
	t = aK
	goto b
bd:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+48))
	if c3 == 0 {
		goto G
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+64))
	if c4 == 0 {
		goto G
	}
	aJ = m.T0[c4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aJ == 0 {
		goto G
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fY = m.G36
	if fX == fY {
		C = aJ
		goto F
	}
	c5 = Fn804(m, aJ)
	a = m.M
	if c5 != 0 {
		C = c5
		goto F
	}
	c6 = 0
	p = c6
	q = g
	r = d
	s = c6
	t = 4016
	goto b
G:
	bn = 0
	c7 = 4016
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ != bn {
		p = 0
		q = g
		r = d
		s = bn
		t = c7
		goto b
	}
	f0 = m.G1
	f1 = m.G10
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	m.Env.PyErr_SetString(m, f2, f0+73213)
	a = m.M
	p = 0
	q = g
	r = d
	s = bn
	t = c7
	goto b
be:
	f5 = m.G1
	aL = m.Env.PyObject_Str(m, u)
	a = m.M
	if aL == 0 {
		p = o
		q = g
		r = d
		s = bo
		t = aK
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[10])))
	f7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	f8 = m.G17
	if f7 == f8 {
		z = aL
		goto bf
	}
	da = Fn802(m, aL, f6)
	a = m.M
	if da == 0 {
		p = o
		q = g
		r = d
		s = bo
		t = aK
		goto b
	}
	z = da
bf:
	bp = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	db = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	dc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	dd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	af = 7
	gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aM = 25
	aN = 31
	aO = 2
	de = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ag = Fn556(m, b+96, af, gc+gd+ge+gf+22, dc<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dc)>>(uint(aO)%32))&af|(db<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(db)>>(uint(aO)%32))&af)|(dd<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(dd)>>(uint(aO)%32))&af)|(de<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(de)>>(uint(aO)%32))&af))
	a = m.M
	if ag == 0 {
		p = o
		q = g
		r = d
		s = z
		t = aK
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	gg = m.G25
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ah = Fn404(m, gh, b+92, -2147483647)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	dp = 4016
	if ah == 0 {
		c = dp
		goto a
	}
	dq = 0
	Fn406(m, ah, dq, dq)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dr {
		c = dp
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ds
	dt = 4016
	if ds == 0 {
		ak = ah
		al = dt
		goto d
	}
	c = dt
	goto a
aQ:
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dv
	dw = 4013
	if dv != 0 {
		R = P
		S = Q
		T = l
		U = dw
		goto f
	}
	dB = P
	dC = Q
	dD = k
	dE = l
	dF = dw
	goto P
aP:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	dA = 4010
	if dz != 0 {
		R = D
		S = E
		T = F
		U = dA
		goto f
	}
	dB = D
	dC = E
	dD = i
	dE = F
	dF = dA
	goto P
}
func Fn3763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, dH, c, dI, ao, ap, aJ, dJ, dK, u, ab, dL, dM, dN, ac, aK int32
	var b, dO, aL, dP, aM, dQ, ad, dR, dS, dT, aN, aO, dU, r, aP, dV int32
	var aq, dW, O, aQ, aR, dX, dY, dZ, aS, i, d0, aT, d1, aU, d2, d3 int32
	var B, aV, aW, aX, aY, aZ, a0, a1, d4, d5, a2, d6, d7, P, a3, a4 int32
	var a5, a6, d8, a7, d9, a8, ea, eb, j, a9, ec, ar, ed, Q, ba, bb int32
	var ee, ef, eg, bc, k, eh, bd, ei, be, ej, ek, C, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, el, bp, em, bq, en, eo, D, br, bs, ep int32
	var bt, eq, as, er, R, bu, bv, es, et, eu, bw, bx, by, ev, ew, v int32
	var bz, bA, ex, bB, ey, bC, ez, eA, bD, bE, bF, bG, l, eB, bH, eC int32
	var bI, eD, eE, n, bJ, bK, eF, eG, at, au, bL, bM, bN, bO, S, E int32
	var bP, bQ, bR, w, bS, bT, bU, bV, eH, bW, eI, bX, eJ, eK, bY, bZ int32
	var b0, b1, eL, b2, eM, b3, eN, eO, f, eP, eQ, eR, eS, b4, b5, b6 int32
	var b7, b8, b9, eT, av, eU, T, ca, cb, eV, eW, eX, cc, o, eY, cd int32
	var eZ, ce, e0, e1, g, cf, cg, e2, ch, e3, ci, e4, e5, F, e6, e7 int32
	var aw, ax, cj, ck, cl, cm, U, G, cn, co, ae, cp, cq, cr, cs, ct int32
	var cu, cv, cw, e8, cx, e9, cy, fa, fb, fc, fd, cz, fe, cA, ff, cB int32
	var fg, fh, H, cC, cD, fi, fj, cE, fk, cF, fl, fm, e, cG, fn, cH int32
	var fo, cI, fp, fq, I, fr, fs, af, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, ft, ay, fu, V, cS, cT, fv, fw, fx, cU, h, fy, cV, fz, cW int32
	var fA, fB, p, ag, cX, fC, fD, az, aA, cY, cZ, c0, c1, J, W, c2 int32
	var c3, c4, x, c5, c6, c7, c8, fE, c9, fF, da, fG, fH, db, aB, dc int32
	var dd, de, fI, aC, fJ, X, df, dg, fK, fL, fM, dh, di, dj, q, fN int32
	var dk, fO, dl, fP, fQ, s, dm, dn, fR, do, fS, dp, fT, fU, dq, dr int32
	var ds, dt, du, dv, dw, ah, ai, aj, ak, al, K, am, dx, dy, aD, aE int32
	var aF, y, z, A, dz, dA, Y, Z, L, N, dB, dC, aG, aH, d, dD int32
	var t, an, dE, dF, dG, aa int32
	var fV int64
	_, _ = dN, dT
	aI = 0
	dH = m.G0
	c = dH - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aI
	dI = m.G1
	fV = *(*int64)(unsafe.Add(a, uint32(dI)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fV
	if l3 == aI {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto b
	}
	if ao == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 12067
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad + 98896
	dR = m.G10
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, ad+98279, c)
	a = m.M
b:
	dG = m.G1
	Fn3649(m, dG+12044, 141, dG+1173)
	a = m.M
	aa = 0
d:
	m.G0 = c + 64
	return aa
s:
	if r != 0 {
		goto al
	}
	d = 142
a:
	dD = m.G1
	Fn3649(m, dD+12044, d, dD+1173)
	a = m.M
	t = 0
e:
	an = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if an == 0 {
		aa = t
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		aa = t
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dF
	if dF != 0 {
		aa = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	aa = t
	goto d
am:
	dU = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	r = dU
	goto s
an:
	if u == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	dO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[16])))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if aM == 0 {
		goto am
	}
	dQ = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	r = dQ
	goto s
q:
	if l2 != 1 {
		goto ak
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ac
	b = ac
	goto i
r:
	dJ = m.G1
	dK = Fn3737(m, l3, l1+l2<<2, c+56, c+52, l2, ao, dJ+12067)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dK < 0 {
		goto an
	}
	if l2 != 0 {
		b = u
		goto i
	}
	if u != 0 {
		b = u
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab + 12067
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ab + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab + 98896
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ab+98279, c+32)
	a = m.M
	goto b
aj:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	goto r
al:
	aP = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
	aq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[18])))
	dW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aq, dW)
	a = m.M
	if O == 0 {
		goto aq
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		i = O
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
	i = O
t:
	d0 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[19])))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d1)+72))
	if aU == 0 {
		goto ar
	}
	d2 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	B = d2
as:
	if B != 0 {
		goto at
	}
	ak = 142
	al = 0
	K = r
	am = i
j:
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dx {
		goto u
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dy
	if dy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	aD = ak
	aE = al
	aF = am
au:
	if aF == 0 {
		Y = aD
		Z = aE
		goto k
	}
	y = aD
	z = aE
	A = aF
f:
	dz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dz {
		Y = y
		Z = z
		goto k
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dA
	if dA != 0 {
		Y = y
		Z = z
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	Y = y
	Z = z
k:
	if Z == 0 {
		d = Y
		goto a
	}
	L = Y
	N = Z
l:
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		d = L
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		d = L
		goto a
	}
	aG = L
	aH = N
v:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = aG
	goto a
g:
	ak = ah
	al = ai
	K = aj
	am = 0
	goto j
w:
	ah = 142
	ai = 0
	aj = r
	goto g
aq:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto av
	}
	dX = m.G11
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, aR, dY)
	a = m.M
	if dZ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aS = Fn3651(m, aq)
	a = m.M
	if aS == 0 {
		goto w
	}
	i = aS
	goto t
ar:
	d3 = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	B = d3
	goto as
at:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	if r != B {
		goto aw
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a1
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5
	a2 = 143
	d6 = m.G6
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	P = Fn3652(m, d7, c+60, -2147483647)
	a = m.M
	if P == a1 {
		d = a2
		goto a
	}
	a3 = 0
	Fn3681(m, P, a3, a3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a4 {
		d = a2
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a5
	a6 = 143
	if a5 == 0 {
		aG = a6
		aH = P
		goto v
	}
	d = a6
	goto a
aw:
	d8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[16])))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if a8 == 0 {
		goto ax
	}
	ea = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, b, a7)
	a = m.M
	j = ea
ay:
	if j != 0 {
		goto az
	}
	d = 144
	goto a
ax:
	eb = m.Env.PyObject_GetAttr(m, b, a7)
	a = m.M
	j = eb
	goto ay
az:
	a9 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[17])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[18])))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, ec, ar, ed)
	a = m.M
	if Q == 0 {
		goto aA
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ba {
		k = Q
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba + 1
	k = Q
A:
	eh = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[20])))
	ei = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if be == 0 {
		goto aB
	}
	ej = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	C = ej
aC:
	bf = 0
	if C != 0 {
		goto aD
	}
	ak = 144
	al = j
	K = k
	am = bf
	goto j
aA:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto B
	}
	ee = m.G11
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_GivenExceptionMatches(m, bb, ef)
	a = m.M
	if eg != 0 {
		goto aE
	}
	L = 144
	N = j
	goto l
B:
	bc = Fn3651(m, ar)
	a = m.M
	if bc != 0 {
		k = bc
		goto A
	}
	L = 144
	N = j
	goto l
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
aB:
	ek = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	C = ek
	goto aC
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto D
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto E
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	if j != C {
		goto aF
	}
	bm = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bn {
		t = bm
		goto e
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = bn + 1
	t = bo
	goto e
aF:
	el = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[21])))
	em = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(em)+72))
	if bq == 0 {
		goto aG
	}
	en = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, b, bp)
	a = m.M
	D = en
aH:
	if D != 0 {
		goto aI
	}
	d = 146
	goto a
aG:
	eo = m.Env.PyObject_GetAttr(m, b, bp)
	a = m.M
	D = eo
	goto aH
aI:
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	ep = m.G5
	if D != ep {
		goto aJ
	}
	bt = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[27])))
	er = *(*int32)(unsafe.Add(a, uint32(as)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eq, as, er)
	a = m.M
	if R == 0 {
		goto aK
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		l = R
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bu + 1
	l = R
G:
	eB = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[28])))
	eC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bI == 0 {
		goto aL
	}
	eD = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	n = eD
aM:
	if n != 0 {
		goto aN
	}
	ah = 147
	ai = 0
	aj = l
	goto g
c:
	fe = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[23])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cB == 0 {
		goto aO
	}
	fg = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, b, cA)
	a = m.M
	H = fg
aP:
	if H != 0 {
		goto aQ
	}
	d = 155
	goto a
aJ:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bx + 1
aR:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = by
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	v = m.Env.PyObject_VectorcallMethod(m, ew, c+56, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	if v != 0 {
		goto aS
	}
	d = 154
	goto a
aK:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto I
	}
	es = m.G11
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, bv, et)
	a = m.M
	if eu != 0 {
		goto aT
	}
	d = 147
	goto a
I:
	bw = Fn3651(m, as)
	a = m.M
	if bw != 0 {
		l = bw
		goto G
	}
	d = 147
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aS:
	ex = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[22])))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ey)+76))
	if bC == 0 {
		goto aU
	}
	ez = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, b, bB, v)
	a = m.M
	bD = ez
aV:
	bE = 0
	if bE <= bD {
		goto aW
	}
	y = 154
	z = bE
	A = v
	goto f
aU:
	eA = m.Env.PyObject_SetAttr(m, b, bB, v)
	a = m.M
	bD = eA
	goto aV
aW:
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bG
	if bG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
aL:
	eE = m.Env.PyObject_GetAttr(m, l, bH)
	a = m.M
	n = eE
	goto aM
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eG = m.G43
	if eF == eG {
		goto aX
	}
	S = n
	E = 0
	bP = c + 60
	bQ = -2147483648
aY:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	w = Fn3652(m, S, bP, bQ)
	a = m.M
	if E == bR {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	if w != 0 {
		goto aZ
	}
	d = 147
	goto a
aX:
	at = *(*int32)(unsafe.Add(a, uint32(n)+8))
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bL {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bL + 1
a0:
	bM = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bM + 1
a1:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	S = at
	E = au
	bP = c + 56
	bQ = 1
	goto aY
aZ:
	eH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[22])))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eI)+76))
	if bX == 0 {
		goto a2
	}
	eJ = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, bW, w)
	a = m.M
	bY = eJ
a3:
	bZ = 0
	if bZ <= bY {
		goto a4
	}
	y = 147
	z = bZ
	A = w
	goto f
a2:
	eK = m.Env.PyObject_SetAttr(m, b, bW, w)
	a = m.M
	bY = eK
	goto a3
a4:
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	eL = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[29])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b3 == 0 {
		goto a5
	}
	eN = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	f = eN
a6:
	if f != 0 {
		goto a7
	}
	d = 148
	goto a
a5:
	eO = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	f = eO
	goto a6
a7:
	eP = m.G31
	if f == eP {
		goto N
	}
	eQ = m.G30
	if f == eQ {
		goto N
	}
	eR = m.G5
	if f != eR {
		goto a8
	}
N:
	eS = m.G31
	b6 = base.B2i32(f == eS)
a9:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	if b6 != 0 {
		goto c
	}
	b9 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[17])))
	av = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[27])))
	eU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eT, av, eU)
	a = m.M
	if T == 0 {
		goto ba
	}
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		o = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ca + 1
	o = T
P:
	eY = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[30])))
	eZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if ce == 0 {
		goto bb
	}
	e0 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, o, cd)
	a = m.M
	g = e0
bc:
	if g != 0 {
		goto bd
	}
	L = 151
	N = o
	goto l
a8:
	b4 = 0
	b5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if b4 <= b5 {
		b6 = b5
		goto a9
	}
	aD = 148
	aE = b4
	aF = f
	goto au
ba:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto Q
	}
	eV = m.G11
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cb, eW)
	a = m.M
	if eX != 0 {
		goto be
	}
	d = 151
	goto a
Q:
	cc = Fn3651(m, av)
	a = m.M
	if cc != 0 {
		o = cc
		goto P
	}
	d = 151
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bb:
	e1 = m.Env.PyObject_GetAttr(m, o, cd)
	a = m.M
	g = e1
	goto bc
bd:
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	e2 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[22])))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ci == 0 {
		goto bf
	}
	e4 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	F = e4
bg:
	if F != 0 {
		goto bh
	}
	ah = 151
	ai = 0
	aj = g
	goto g
bf:
	e5 = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	F = e5
	goto bg
bh:
	e6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e7 = m.G43
	if e6 == e7 {
		goto bi
	}
	U = g
	G = 0
	cn = c + 60
	co = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	ae = Fn3652(m, U, cn, co)
	a = m.M
	if G == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto S
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto T
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	if ae != 0 {
		goto bk
	}
	d = 151
	goto a
bi:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj + 1
bl:
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ck {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck + 1
bm:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	U = aw
	G = ax
	cn = c + 56
	co = 2
	goto bj
bk:
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	e8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[29])))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if cy == 0 {
		goto bn
	}
	fa = m.G31
	fb = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, fa)
	a = m.M
	cz = fb
bo:
	if 0 <= cz {
		goto c
	}
	d = 152
	goto a
bn:
	fc = m.G31
	fd = m.Env.PyObject_SetAttr(m, b, cx, fc)
	a = m.M
	cz = fd
	goto bo
aO:
	fh = m.Env.PyObject_GetAttr(m, b, cA)
	a = m.M
	H = fh
	goto aP
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
W:
	fi = m.G5
	if H == fi {
		goto h
	}
	fj = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[22])))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if cF == 0 {
		goto bp
	}
	fl = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, b, cE)
	a = m.M
	e = fl
bq:
	if e != 0 {
		goto br
	}
	d = 156
	goto a
h:
	cR = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[17])))
	ay = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[24])))
	fu = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, ft, ay, fu)
	a = m.M
	if V == 0 {
		goto bs
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cS {
		h = V
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cS + 1
	h = V
X:
	fy = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[25])))
	fz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cW == 0 {
		goto bt
	}
	fA = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, h, cV)
	a = m.M
	p = fA
bu:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if p == 0 {
		goto bv
	}
	if 1073741823 < ag {
		goto Y
	}
	cX = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	fC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fD = m.G43
	if fC == fD {
		goto bw
	}
	J = 0
	W = p
	c2 = c + 60
	c3 = -2147483648
bx:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = J
	x = Fn3652(m, W, c2, c3)
	a = m.M
	if J == c4 {
		goto o
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto o
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	c7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	if x != 0 {
		goto by
	}
	d = 157
	goto a
bp:
	fm = m.Env.PyObject_GetAttr(m, b, cE)
	a = m.M
	e = fm
	goto bq
br:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cG + 1
bz:
	fn = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[23])))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if cI == 0 {
		goto bA
	}
	fp = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, b, cH)
	a = m.M
	I = fp
bB:
	if I != 0 {
		goto bC
	}
	ak = 156
	al = e
	K = e
	am = bf
	goto j
bA:
	fq = m.Env.PyObject_GetAttr(m, b, cH)
	a = m.M
	I = fq
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	af = m.Env.PyObject_VectorcallMethod(m, fs, c+56, int32(-2147483646), int32(0))
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto ac
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	if af == 0 {
		d = 156
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		goto h
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cQ
	if cQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto h
bs:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ad
	}
	fv = m.G11
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cT, fw)
	a = m.M
	if fx != 0 {
		goto bD
	}
	d = 157
	goto a
ad:
	cU = Fn3651(m, ay)
	a = m.M
	if cU != 0 {
		h = cU
		goto X
	}
	d = 157
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bt:
	fB = m.Env.PyObject_GetAttr(m, h, cV)
	a = m.M
	p = fB
	goto bu
p:
	fN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[20])))
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dl == 0 {
		goto bE
	}
	fP = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, q, dk)
	a = m.M
	s = fP
bF:
	if s != 0 {
		goto bG
	}
	y = 158
	z = aB
	A = q
	goto f
bv:
	if ag <= 1073741823 {
		goto bH
	}
	d = 157
	goto a
bw:
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cY {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY + 1
bI:
	cZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cZ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cZ + 1
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	J = aA
	W = az
	c2 = c + 56
	c3 = 1
	goto bx
by:
	fE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[32])))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fF)+76))
	if da == 0 {
		goto bK
	}
	fG = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, b, c9, x)
	a = m.M
	db = fG
bL:
	aB = 0
	if aB <= db {
		goto bM
	}
	y = 157
	z = aB
	A = x
	goto f
bK:
	fH = m.Env.PyObject_SetAttr(m, b, c9, x)
	a = m.M
	db = fH
	goto bL
bM:
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto af
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	de = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[17])))
	aC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[18])))
	fJ = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fI, aC, fJ)
	a = m.M
	if X == 0 {
		goto bN
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < df {
		q = X
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = df + 1
	q = X
	goto p
bN:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto ag
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, dg, fL)
	a = m.M
	if fM != 0 {
		goto bO
	}
	d = 158
	goto a
ag:
	dh = Fn3651(m, aC)
	a = m.M
	if dh != 0 {
		q = dh
		goto p
	}
	d = 158
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bH:
	di = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	dj = 157
	if di != 0 {
		d = dj
		goto a
	}
	aG = dj
	aH = h
	goto v
bE:
	fQ = m.Env.PyObject_GetAttr(m, q, dk)
	a = m.M
	s = fQ
	goto bF
bG:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	fR = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[16])))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if dp == 0 {
		goto bP
	}
	fT = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, b, do, s)
	a = m.M
	dq = fT
bQ:
	dr = 0
	if dr <= dq {
		goto bR
	}
	ah = 158
	ai = dr
	aj = s
	goto g
bP:
	fU = m.Env.PyObject_SetAttr(m, b, do, s)
	a = m.M
	dq = fU
	goto bQ
bR:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		goto ai
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	du = m.G5
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < dv {
		t = du
		goto e
	}
	dw = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw))) = dv + 1
	t = dw
	goto e
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, eH, b, eI, aH, aI, bv, eJ, eK, E, ag, eL, eM, eN, ah, bw int32
	var c, y, eO, bx, eP, by, eQ, ai, eR, eS, eT, bz, bA, eU, t, eV int32
	var eW, eX, eY, bB, bC, bD, bE, bF, bG, bH, bI, z, eZ, aJ, F, e0 int32
	var bJ, aK, bK, aL, bL, e1, G, i, j, e2, bM, e3, bN, e4, e5, e int32
	var bO, e6, bP, e7, bQ, e8, e9, H, fa, fb, d, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, fc, fd, fe, ff, b5, aM, b6 int32
	var b7, b8, b9, aN, aj, ca, cb, cc, R, fg, f, fh, I, fi, u, fj int32
	var fk, fl, S, aO, aP, cd, ce, aQ, aR, cf, aS, fm, aT, cg, fn, ch int32
	var aU, ci, aV, aW, cj, ck, aX, cl, fo, o, ak, fp, fq, fr, fs, al int32
	var cm, J, cn, co, cp, ft, cq, fu, fv, g, fw, K, fx, v, fy, fz int32
	var fA, T, aY, aZ, cr, cs, a0, a1, ct, a2, fB, a3, cu, fC, cv, a4 int32
	var cw, a5, a6, cx, cy, a7, cz, fD, p, am, fE, fF, cA, cB, cC, Q int32
	var an, ao, fG, fH, ap, cD, cE, cF, cG, aq, ar, as, at, cH, cI, fI int32
	var fJ, fK, cJ, q, cK, cL, cM, fL, fM, au, cN, cO, cP, cQ, fN, cR int32
	var fO, a8, cS, cT, cU, cV, a9, cW, cX, cY, cZ, c0, av, c1, c2, c3 int32
	var c4, fP, c5, fQ, c6, fR, fS, aw, c7, c8, fT, fU, fV, fW, fX, fY int32
	var ba, U, V, W, X, bb, Y, c9, ax, da, db, dc, dd, bc, de, df int32
	var bd, dg, dh, di, fZ, f0, Z, dj, dk, dl, dm, dn, do, dp, L, f1 int32
	var be, N, f2, dq, bf, dr, bg, ds, f3, O, A, B, f4, dt, f5, du int32
	var f6, f7, w, dv, f8, f9, ay, dw, bh, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, aa, dK, ga, h, gb, P, gc, x, gd, ge int32
	var gf, ab, bi, bj, dL, dM, bk, bl, dN, bm, gg, bn, dO, gh, dP, bo int32
	var dQ, bp, bq, dR, dS, br, dT, gi, r, az, gj, gk, dU, dV, dW, dX int32
	var dY, gl, gm, gn, gp, gq, gr, gs, dZ, s, d0, d1, d2, gt, gu, aA int32
	var d3, d4, d5, d6, d7, d8, gv, d9, ea, eb, gw, aB, ec, ed, gx, gy int32
	var gz, gA, gB, gC, bs, ee, ef, eg, eh, bt, ac, ei, aC, ej, ek, el int32
	var em, en, eo, ep, eq, er, k, l, aD, es, et, ad, ae, aE, eu, ev int32
	var aF, ew, ex, ey, ez, eA, eB, C, D, eC, eD, n, aG, eE, eF, eG int32
	var af int32
	var gD int64
	_, _, _ = eN, eT, fH
	bu = 0
	eH = m.G0
	b = eH - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	eI = m.G1
	gD = *(*int64)(unsafe.Add(a, uint32(eI)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gD
	if l3 == bu {
		goto M
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto f
	}
	if aH == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 72078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 98896
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, ai+98279, b)
	a = m.M
f:
	eG = m.G1
	Fn3792(m, eG+72029, 1014, eG+969)
	a = m.M
	af = 0
j:
	m.G0 = b + 112
	return af
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	if t != 0 {
		goto at
	}
	ad = 1015
	ae = 0
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aF == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	ey = m.G1
	Fn3792(m, ey+72029, ad, ey+969)
	a = m.M
	C = 0
	D = ae
l:
	if D == 0 {
		n = C
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		n = C
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		n = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = C
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		af = n
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eE {
		af = n
		goto j
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eF
	if eF != 0 {
		af = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	af = n
	goto j
au:
	eU = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	t = eU
	goto O
av:
	if E == 0 {
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
p:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	eO = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[34])))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if by == y {
		goto au
	}
	eQ = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	t = eQ
	goto O
M:
	if l2 != 1 {
		goto as
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bw + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	c = ah
	goto p
N:
	eJ = m.G1
	eK = Fn3958(m, l3, l1+l2<<2, b+64, b+60, l2, aH, eJ+72078)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eK < 0 {
		goto av
	}
	if l2 != 0 {
		c = E
		goto p
	}
	if E != 0 {
		c = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 72078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 98896
	eL = m.G10
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, ag+98279, b+32)
	a = m.M
	goto f
ar:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bv + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto N
g:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		C = ez
		D = d
		goto l
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	C = eB
	D = d
	goto l
at:
	eV = m.G31
	if t == eV {
		goto P
	}
	eW = m.G30
	if t == eW {
		goto P
	}
	eX = m.G5
	if t != eX {
		goto ay
	}
P:
	eY = m.G31
	bD = base.B2i32(t == eY)
az:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if bD == 0 {
		goto aA
	}
	bG = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < bH {
		n = bG
		goto e
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = bH + 1
	n = bI
	goto e
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD == 0 {
		ad = k
		ae = l
		goto k
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		ad = k
		ae = l
		goto k
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		ad = k
		ae = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ad = k
	ae = l
	goto k
ay:
	bB = 0
	bC = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bB <= bC {
		bD = bC
		goto az
	}
	k = 1015
	l = bB
	goto d
aA:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aJ = eZ
aB:
	F = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if F == 0 {
		goto aC
	}
	e0 = m.G5
	if F != e0 {
		goto aD
	}
aC:
	bJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bJ != 0 {
		aJ = bJ
		goto aB
	}
	aK = 0
	G = aK
	i = aK
	j = aK
aE:
	e2 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bN == 0 {
		goto aF
	}
	e4 = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, c, bM)
	a = m.M
	e = e4
aG:
	if e == 0 {
		goto R
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
aH:
	e6 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[36])))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if bQ == 0 {
		goto aI
	}
	e8 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	H = e8
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if H == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto U
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
U:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	if d == bX {
		goto R
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	if j == bY {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bZ {
		goto q
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b0
	if b0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if G == 0 {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto r
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	fc = m.G31
	if d == fc {
		goto V
	}
	fd = m.G30
	if d == fd {
		goto V
	}
	fe = m.G5
	if d != fe {
		goto aL
	}
V:
	ff = m.G31
	dg = base.B2i32(d == ff)
aM:
	if dg != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
aO:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, f0, b+64, int32(-2147483647), di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto W
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if Z != 0 {
		goto aP
	}
	k = 1028
	l = d
	goto d
aD:
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bK {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bK + 1
aQ:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bL {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bL + 1
aR:
	e1 = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = e1
	j = aL
	goto aE
aF:
	e5 = m.Env.PyObject_GetAttr(m, c, bM)
	a = m.M
	e = e5
	goto aG
X:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	k = ep
	l = eq
	goto d
h:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aj == aN {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ca {
		goto t
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cb
	if cb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	R = *(*int32)(unsafe.Add(a, uint32(z)+88))
	if R == cc {
		f = aN
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = fg
aS:
	fh = m.G77
	I = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = m.G76
	if f == I {
		J = R
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(fi)))
	if f == u {
		J = R
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if -1 < fk {
		goto Y
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fl&64 == 0 {
		goto Y
	}
	if I == 0 {
		goto aT
	}
	S = 1
	if f == I {
		o = S
		goto a
	}
	if f == u {
		o = S
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aO != 0 {
		goto aU
	}
	aP = f
aV:
	if aP == 0 {
		goto aW
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)+128))
	if cd != I {
		aP = cd
		goto aV
	}
	o = S
a:
	ak = o
v:
	al = R
	cm = ak
aX:
	if cm == 0 {
		goto aY
	}
	J = al
u:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = cn
	if J == cn {
		goto w
	}
	co = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < co {
		goto w
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cp
	if cp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ft = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < cq {
		goto m
	}
	fu = m.G5
	*(*int32)(unsafe.Add(a, uint32(fu))) = cq + 1
m:
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	av = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = G
	if av == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	fP = m.G5
	if i == 0 {
		n = fP
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	fQ = m.G5
	if 1073741823 < c5 {
		n = fQ
		goto e
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	fR = m.G5
	if c6 != 0 {
		n = fR
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	fS = m.G5
	n = fS
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto h
aI:
	e9 = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	H = e9
	goto aJ
aL:
	b9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b9 {
		dg = b9
		goto aM
	}
	k = 1027
	l = d
	goto d
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto h
	}
	aM = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		b7 = aM
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto h
	}
	b7 = b6
aZ:
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
Z:
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = G
	if ax == 0 {
		goto z
	}
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < da {
		goto z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = db
	if db != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
z:
	if j == 0 {
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dc {
		goto A
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dd
	if dd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bc = 0
	if i == bc {
		k = Y
		l = bc
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		k = Y
		l = bc
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	bd = 0
	if df == bd {
		ep = Y
		eq = bd
		er = i
		goto X
	}
	k = Y
	l = bd
	goto d
i:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	Y = U
	goto Z
a0:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn3987(m, aw, b+84, b+80, b+76)
	a = m.M
	Fn3793(m, aw, b+96, b+92, b+88)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c7 {
		goto aa
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c8
	if c8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3794(m, aw, fT, fU, fV)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3838(m, aw, fW, fX, fY)
	a = m.M
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	U = 1024
	V = b + 76
	W = b + 80
	X = b + 84
	goto i
aY:
	if al != 0 {
		goto a1
	}
	g = 0
a2:
	fw = m.G64
	K = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = m.G65
	if g == K {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(fx)))
	if g == v {
		goto B
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+84))
	if -1 < fz {
		goto ab
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fA&64 == 0 {
		goto ab
	}
	if K == 0 {
		goto a3
	}
	T = 1
	if g == K {
		p = T
		goto b
	}
	if g == v {
		p = T
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aY != 0 {
		goto a4
	}
	aZ = g
a5:
	if aZ == 0 {
		goto a6
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	if cr != K {
		aZ = cr
		goto a5
	}
	p = T
b:
	am = p
C:
	cA = am
a7:
	if cA == 0 {
		goto a8
	}
B:
	cB = m.G1
	Fn3792(m, cB+72029, 1018, cB+969)
	a = m.M
	Fn3793(m, z, b+108, b+104, b+100)
	a = m.M
	cC = m.Env.PyThreadState_Get(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto ac
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if fG == Q {
		goto ac
	}
	fH = m.Env.PyException_SetTraceback(m, ao, Q)
	a = m.M
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(cC)+88))
	*(*int32)(unsafe.Add(a, uint32(cC)+88)) = ao
	if ap == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	if an == 0 {
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cF {
		goto E
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	aq = 1022
	ar = b + 100
	as = b + 104
	at = b + 108
	if Q == 0 {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cH {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cI
	if cI != 0 {
		U = aq
		V = ar
		W = as
		X = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	U = aq
	V = ar
	W = as
	X = at
	goto i
Y:
	fp = m.Env.PyErr_GivenExceptionMatches(m, f, I)
	a = m.M
	if fp == 0 {
		goto a9
	}
	fq = *(*int32)(unsafe.Add(a, uint32(z)+88))
	J = fq
	goto u
aT:
	ch = 1
	if f == u {
		o = ch
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if aU == 0 {
		goto ba
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= ci {
		goto bb
	}
	ak = 0
	goto v
aW:
	fm = m.G14
	if I == fm {
		o = S
		goto a
	}
	aT = f
bc:
	if aT == 0 {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	if cg != u {
		aT = cg
		goto bc
	}
	o = S
	goto a
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if !(1 <= ce) {
		ak = 0
		goto v
	}
	aQ = aO + 16
	aR = ce + -1
be:
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = base.B2i32(cf == I) | base.B2i32(cf == u)
	if aS != 0 {
		o = aS
		goto a
	}
	if aR != 0 {
		aQ = aQ + 4
		aR = aR + -1
		goto be
	}
	o = aS
	goto a
bd:
	fn = m.G14
	ak = base.B2i32(u == fn)
	goto v
ba:
	aX = f
bf:
	if aX == 0 {
		goto bg
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if cl != u {
		aX = cl
		goto bf
	}
	o = ch
	goto a
bb:
	aV = aU + 16
	aW = ci + -1
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	ck = base.B2i32(cj == u)
	if cj == u {
		o = ck
		goto a
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto bh
	}
	o = ck
	goto a
bg:
	fo = m.G14
	o = base.B2i32(u == fo)
	goto a
a9:
	fr = m.Env.PyErr_GivenExceptionMatches(m, f, u)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(z)+88))
	al = fs
	cm = fr
	goto aX
a1:
	fv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	g = fv
	goto a2
a8:
	fI = m.G71
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = Fn3791(m, z, fJ)
	a = m.M
	if fK != 0 {
		goto bi
	}
	Y = 1018
	goto Z
ab:
	fE = m.Env.PyErr_GivenExceptionMatches(m, g, K)
	a = m.M
	if fE != 0 {
		goto B
	}
	fF = m.Env.PyErr_GivenExceptionMatches(m, g, v)
	a = m.M
	cA = fF
	goto a7
a3:
	cv = 1
	if g == v {
		p = cv
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if a4 == 0 {
		goto bj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if 1 <= cw {
		goto bk
	}
	am = 0
	goto C
a6:
	fB = m.G14
	if K == fB {
		p = T
		goto b
	}
	a3 = g
bl:
	if a3 == 0 {
		goto bm
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cu != v {
		a3 = cu
		goto bl
	}
	p = T
	goto b
a4:
	cs = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if !(1 <= cs) {
		am = 0
		goto C
	}
	a0 = aY + 16
	a1 = cs + -1
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = base.B2i32(ct == K) | base.B2i32(ct == v)
	if a2 != 0 {
		p = a2
		goto b
	}
	if a1 != 0 {
		a0 = a0 + 4
		a1 = a1 + -1
		goto bn
	}
	p = a2
	goto b
bm:
	fC = m.G14
	am = base.B2i32(v == fC)
	goto C
bj:
	a7 = g
bo:
	if a7 == 0 {
		goto bp
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cz != v {
		a7 = cz
		goto bo
	}
	p = cv
	goto b
bk:
	a5 = a4 + 16
	a6 = cw + -1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(a5)))
	cy = base.B2i32(cx == v)
	if cx == v {
		p = cy
		goto b
	}
	if a6 != 0 {
		a5 = a5 + 4
		a6 = a6 + -1
		goto bq
	}
	p = cy
	goto b
bp:
	fD = m.G14
	p = base.B2i32(v == fD)
	goto b
bi:
	cJ = m.G1
	Fn3792(m, cJ+72029, 1018, cJ+969)
	a = m.M
	Fn3793(m, z, b+100, b+104, b+108)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cK + 1
br:
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cL {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cL + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	cM = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	au = m.Env.PyObject_VectorcallMethod(m, fM, b+64, int32(-2147483645), int32(0))
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto ad
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if au == 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	fN = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < cR {
		goto bt
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = cR + 1
bt:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto m
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto m
aN:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+92))
	be = f1
bu:
	N = *(*int32)(unsafe.Add(a, uint32(be)))
	if N == 0 {
		goto bv
	}
	f2 = m.G5
	if N != f2 {
		goto bw
	}
bv:
	dq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if dq != 0 {
		be = dq
		goto bu
	}
	bf = 0
	O = bf
	A = bf
	B = bf
bx:
	f4 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[41])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if du == 0 {
		goto by
	}
	f6 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	w = f6
bz:
	if w == 0 {
		goto ai
	}
	dv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dv {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dv + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	ay = m.Env.PyObject_VectorcallMethod(m, f9, b+64, int32(-2147483646), int32(0))
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(w)))
	if dw < 1073741824 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
F:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	if ay == dA {
		goto ai
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aj:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dD
	if A == dD {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto G
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if O == 0 {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	if B == 0 {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto g
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto g
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto ak
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		C = dn
		D = d
		goto l
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	C = dp
	D = d
	goto l
bw:
	dr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dr {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dr + 1
bC:
	bg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ds {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ds + 1
bD:
	f3 = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	A = bg
	B = f3
	goto bx
by:
	f7 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	w = f7
	goto bz
ai:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	dK = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if dK == aa {
		h = aa
		goto bE
	}
	ga = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	h = ga
bE:
	gb = m.G64
	P = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = m.G65
	if h == P {
		goto I
	}
	x = *(*int32)(unsafe.Add(a, uint32(gc)))
	if h == x {
		goto I
	}
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if -1 < ge {
		goto al
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gf&64 == 0 {
		goto al
	}
	if P == 0 {
		goto bF
	}
	ab = 1
	if h == P {
		r = ab
		goto c
	}
	if h == x {
		r = ab
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bi != 0 {
		goto bG
	}
	bj = h
bH:
	if bj == 0 {
		goto bI
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if dL != P {
		bj = dL
		goto bH
	}
	r = ab
c:
	az = r
J:
	dU = az
bJ:
	if dU == 0 {
		goto bK
	}
I:
	dV = m.G1
	Fn3792(m, dV+72029, 1032, dV+969)
	a = m.M
	dW = b + 108
	dX = b + 100
	dY = b + 104
	Fn3793(m, L, dW, dX, dY)
	a = m.M
	gl = m.Env.PyThreadState_Get(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3838(m, gl, gm, gn, gp)
	a = m.M
	ee = 1034
	ef = dY
	eg = dX
	eh = dW
bL:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(eg))) = bt
	*(*int32)(unsafe.Add(a, uint32(eh))) = bt
	*(*int32)(unsafe.Add(a, uint32(ef))) = bt
	ac = ee
bM:
	ei = *(*int32)(unsafe.Add(a, uint32(L)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = O
	if aC == 0 {
		goto K
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ej {
		goto K
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ek
	if ek != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		k = ac
		l = d
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < en {
		k = ac
		l = d
		goto d
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eo
	if eo != 0 {
		k = ac
		l = d
		goto d
	}
	ep = ac
	eq = d
	er = B
	goto X
bB:
	bh = dw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dy = bh
bO:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dz
	if dz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
bN:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dx {
		goto F
	}
	dy = dx
	goto bO
bK:
	gq = m.G71
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = Fn3791(m, L, gr)
	a = m.M
	if gs != 0 {
		goto bP
	}
	ac = 1032
	goto bM
al:
	gj = m.Env.PyErr_GivenExceptionMatches(m, h, P)
	a = m.M
	if gj != 0 {
		goto I
	}
	gk = m.Env.PyErr_GivenExceptionMatches(m, h, x)
	a = m.M
	dU = gk
	goto bJ
bF:
	dP = 1
	if h == x {
		r = dP
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bo == 0 {
		goto bQ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if 1 <= dQ {
		goto bR
	}
	az = 0
	goto J
bI:
	gg = m.G14
	if P == gg {
		r = ab
		goto c
	}
	bn = h
bS:
	if bn == 0 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if dO != x {
		bn = dO
		goto bS
	}
	r = ab
	goto c
bG:
	dM = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if !(1 <= dM) {
		az = 0
		goto J
	}
	bk = bi + 16
	bl = dM + -1
bU:
	dN = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = base.B2i32(dN == P) | base.B2i32(dN == x)
	if bm != 0 {
		r = bm
		goto c
	}
	if bl != 0 {
		bk = bk + 4
		bl = bl + -1
		goto bU
	}
	r = bm
	goto c
bT:
	gh = m.G14
	az = base.B2i32(x == gh)
	goto J
bQ:
	br = h
bV:
	if br == 0 {
		goto bW
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br)+128))
	if dT != x {
		br = dT
		goto bV
	}
	r = dP
	goto c
bR:
	bp = bo + 16
	bq = dQ + -1
bX:
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	dS = base.B2i32(dR == x)
	if dR == x {
		r = dS
		goto c
	}
	if bq != 0 {
		bp = bp + 4
		bq = bq + -1
		goto bX
	}
	r = dS
	goto c
bW:
	gi = m.G14
	r = base.B2i32(x == gi)
	goto c
bP:
	dZ = m.G1
	Fn3792(m, dZ+72029, 1032, dZ+969)
	a = m.M
	Fn3793(m, L, b+104, b+100, b+108)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d0 + 1
bY:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	d2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, gu, b+64, int32(-2147483645), int32(0))
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d3 {
		goto am
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d4
	if d4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if aA == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d5 {
		goto an
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3770(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto ap
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ea
	if ea != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
	gw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3770(m, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	Fn3794(m, L, A, O, B)
	a = m.M
	goto g
b0:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Fn3987(m, aB, b+88, b+92, b+96)
	a = m.M
	Fn3793(m, aB, b+76, b+80, b+84)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3794(m, aB, gx, gy, gz)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3838(m, aB, gA, gB, gC)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	ee = 1036
	ef = b + 96
	eg = b + 92
	eh = b + 88
	goto bL
}
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, eq, b, er, aJ, aK, bh, es, et, F, am, eu, ev, ew, an, bi int32
	var c, ex, aL, bj, ey, ez, q, eA, aM, bk, eB, eC, w, ao, aN, eD int32
	var eE, P, bl, bm, ap, eF, eG, eH, bn, bo, eI, eJ, r, bp, bq, br int32
	var bs, bt, bu, bv, bw, aq, eK, eL, bx, eM, aO, eN, d, x, eO, aP int32
	var G, eP, by, aQ, bz, aR, bA, eQ, H, k, n, eR, bB, eS, bC, eT int32
	var eU, s, bD, bE, eV, eW, t, bF, aS, bG, bH, bI, bJ, bK, eX, eY int32
	var bL, bM, bN, bO, bP, bQ, bR, f, K, bS, eZ, ar, e0, bT, e1, e2 int32
	var h, bU, e3, e4, e5, bV, bW, e6, bX, bY, e7, e8, e9, bZ, fa, b0 int32
	var b1, fb, fc, fd, fe, i, b2, aT, ff, b3, Q, fg, R, b4, b5, fh int32
	var fi, y, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, fj, fk, cg, as int32
	var ch, ci, cj, fl, ck, fm, fn, j, aU, cl, fo, cm, fp, cn, fq, fr int32
	var L, fs, ft, S, co, cp, cq, cr, cs, ct, cu, cv, cw, T, U, cx int32
	var cy, cz, cA, cB, cC, aV, cD, aW, cE, fu, fv, fw, fx, fy, cF, aX int32
	var cG, at, aY, aZ, cH, au, a0, av, aw, cI, I, J, cJ, cK, z, o int32
	var p, A, B, cL, cM, N, cN, V, cO, u, e, cP, fz, a1, fA, W int32
	var cQ, cR, fB, fC, fD, cS, g, fE, fF, fG, fH, cT, fI, cU, a2, cV int32
	var a3, a4, cW, cX, a5, cY, fJ, X, cZ, a6, a7, c0, fK, c1, a8, O int32
	var fL, fM, fN, ax, a9, c2, ba, c3, fO, c4, bb, c5, fP, c6, Y, bc int32
	var fQ, ay, c7, c8, fR, fS, az, c9, da, db, dc, dd, de, aA, aB, df int32
	var dg, dh, di, aC, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aD, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, v, l, dC, fT, fU, dD, dE, fV int32
	var fW, dF, aE, dG, dH, dI, dJ, fX, fY, fZ, f0, dK, dL, dM, dN, bd int32
	var f1, f2, aF, dO, dP, dQ, dR, dS, be, f3, f4, aG, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, Z, aa, d1, bf, d2, d3, d4, d5, d6, C, ab, D int32
	var ac, ad, ae, E, af, aH, d7, d8, d9, ea, eb, ec, ed, ee, ef, ag int32
	var ah, ai, aj, ak, eg, eh, ei, ej, ek, el, em, en, aI, eo, ep, al int32
	var f5 int64
	_, _, _, _ = ew, eH, fy, fS
	bg = 0
	eq = m.G0
	b = eq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	er = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(er)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f5
	if l3 == bg {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto d
	}
	if aJ == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 73298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 98896
	eF = m.G10
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, ap+98279, b+16)
	a = m.M
d:
	d2 = m.G1
	Fn4117(m, d2+73269, 757, d2+1880)
	a = m.M
	al = 0
j:
	m.G0 = b + 96
	return al
R:
	if ag == 0 {
		goto p
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eg {
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eh
	if eh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
p:
	if aj == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	if ai == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		al = ah
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		al = ah
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ep
	if ep != 0 {
		al = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	al = ah
	goto j
f:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	if C == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if D == 0 {
		goto v
	}
	eb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eb {
		goto v
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ec
	if ec != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if E == 0 {
		goto w
	}
	ed = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ed {
		goto w
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ee
	if ee != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	ef = m.G1
	Fn4117(m, ef+73269, ae, ef+1880)
	a = m.M
	ag = ab
	ah = 0
	ai = ac
	aj = ad
	ak = af
	goto R
S:
	d6 = 0
	C = d3
	ab = q
	D = d4
	ac = d6
	ad = w
	ae = 761
	E = d5
	af = d6
	goto f
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	eI = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	r = m.Env.PyObject_VectorcallMethod(m, eJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	br = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < br {
		goto U
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bs
	if bs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	bt = 0
	if r != 0 {
		goto aH
	}
	bu = 0
	d3 = bu
	d4 = bt
	d5 = bu
	goto S
aI:
	if F == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ex = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[46])))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		q = aL
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[46])))
	q = ez
aJ:
	eA = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[47])))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		w = aM
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[47])))
	w = eC
aK:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
	if ao == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 2
V:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	P = m.Env.PyObject_VectorcallMethod(m, eE, b+80, int32(-2147483647), aN)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto W
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if P != 0 {
		goto aG
	}
	d3 = c
	d4 = aN
	d5 = 0
	goto S
P:
	if l2 != 1 {
		goto aF
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bi {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	c = an
	goto x
Q:
	es = m.G1
	et = Fn4188(m, l3, l1+l2<<2, b+80, b+76, l2, aJ, es+73298)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if et < 0 {
		goto aI
	}
	if l2 != 0 {
		c = F
		goto x
	}
	if F != 0 {
		c = F
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am + 73298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am + 98896
	eu = m.G10
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, am+98279, b+48)
	a = m.M
	goto d
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bh + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	goto Q
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bv = 762
	bw = m.Env.PyObject_Size(m, r)
	a = m.M
	if bw == -1 {
		goto X
	}
	aq = m.Env.PyLong_FromSsize_t(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	if aq == 0 {
		goto X
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eL = m.G36
	if eK == eL {
		d = aq
		goto Y
	}
	bx = 0
	eM = Fn4284(m, b+92)
	a = m.M
	if bx <= eM {
		goto aN
	}
	aO = 0
	C = aO
	ab = q
	D = aO
	ac = bx
	ad = w
	ae = bv
	E = aO
	af = r
	goto f
X:
	bf = 0
	C = bf
	ab = q
	D = bt
	ac = bf
	ad = w
	ae = bv
	E = bf
	af = r
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aP = eO
aO:
	G = *(*int32)(unsafe.Add(a, uint32(aP)))
	if G == 0 {
		goto aP
	}
	eP = m.G5
	if G != eP {
		goto aQ
	}
aP:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto aO
	}
	aQ = 0
	H = aQ
	k = aQ
	n = aQ
aR:
	eR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[49])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bC == 0 {
		goto aS
	}
	eT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	s = eT
aT:
	bD = 765
	if s != 0 {
		goto aU
	}
	o = q
	p = w
	A = bD
b:
	B = *(*int32)(unsafe.Add(a, uint32(x)+88))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cL
	if B != 0 {
		goto aV
	}
	cM = 0
	u = cM
	e = cM
y:
	cP = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[50])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[51])))
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fz, a1, fA)
	a = m.M
	if W == 0 {
		goto aW
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cQ {
		g = W
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
	g = W
Z:
	if e == g {
		ay = 1
		goto z
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+84))
	if -1 < fF {
		goto A
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if fG&64 == 0 {
		goto A
	}
	fH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	if -1 < cT {
		goto aa
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fI&64 == 0 {
		goto aa
	}
	cU = 1
	if e == g {
		X = cU
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a2 == 0 {
		goto aX
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if 1 <= cV {
		goto aY
	}
	cZ = 0
aZ:
	ay = cZ
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c7 {
		goto ab
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c8
	if c8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	if B == 0 {
		goto ac
	}
	fR = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if fR == u {
		goto ac
	}
	fS = m.Env.PyException_SetTraceback(m, B, u)
	a = m.M
ac:
	az = *(*int32)(unsafe.Add(a, uint32(x)+88))
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = B
	if az == 0 {
		goto B
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c9 {
		goto B
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = da
	if da != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < db {
		goto C
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if u == 0 {
		goto D
	}
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto D
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	if ay == aA {
		dp = aA
		dq = A
		dr = aA
		goto ad
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)+88))
	df = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = df
	if aB == df {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aC == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if n == 0 {
		v = o
		l = p
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dn {
		v = o
		l = p
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = do
	if do == 0 {
		dA = o
		dB = p
		goto ae
	}
	v = o
	l = p
e:
	dC = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[46])))
	dD = Fn4292(m, v, fU)
	a = m.M
	if dC <= dD {
		goto a0
	}
	Z = dC
	aa = 779
k:
	d1 = 0
	C = d1
	ab = v
	D = Z
	ac = d
	ad = l
	ae = aa
	E = d1
	af = r
	goto f
aN:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = eN
	goto Y
aQ:
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bz + 1
a1:
	aR = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
a2:
	eQ = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	k = aR
	n = eQ
	goto aR
aS:
	eU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	s = eU
	goto aT
ae:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	v = dA
	l = dB
	goto e
aU:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bE + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = m.Env.PyObject_VectorcallMethod(m, eW, b+80, int32(-2147483645), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto H
	}
	aS = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		bH = aS
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto H
	}
	bH = bG
a4:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	if t == 0 {
		o = q
		p = w
		A = bD
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto af
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[46])))
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = Fn4292(m, t, eY)
	a = m.M
	if !(bL <= bM) {
		o = q
		p = t
		A = 767
		goto b
	}
	if bM == 0 {
		T = q
		U = t
		goto ag
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bN + 1
a5:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto ah
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	bQ = 769
	bR = Fn4285(m, t, d)
	a = m.M
	if 0 <= bR {
		goto a6
	}
	o = t
	p = t
	A = bQ
	goto b
a:
	o = f
	p = K
	A = z
	goto b
ai:
	z = 770
	goto a
l:
	if I == 0 {
		z = J
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		z = J
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cK
	if cK != 0 {
		z = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = J
	goto a
I:
	cI = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cI
	if cI != 0 {
		I = av
		J = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	I = av
	J = aw
	goto l
aj:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		I = aY
		J = aZ
		goto l
	}
	au = at
	a0 = cH
	av = aY
	aw = aZ
	goto I
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cF {
		I = i
		J = 770
		goto l
	}
	aX = cF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	cG = 770
	if aX != 0 {
		au = h
		a0 = aX
		av = i
		aw = cG
		goto I
	}
	at = h
	aY = i
	aZ = cG
	goto aj
ak:
	fu = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	fv = m.G1
	fw = m.G10
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, fv+67404, b)
	a = m.M
	goto m
a7:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cD {
		z = aU
		goto a
	}
	aW = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aW
	cE = 776
	if aW == 0 {
		at = j
		aY = aV
		aZ = cE
		goto aj
	}
	au = j
	a0 = aW
	av = aV
	aw = cE
	goto I
ag:
	if k == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto J
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	if H == 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cz {
		goto K
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	if cA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	if n == 0 {
		v = T
		l = U
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		v = T
		l = U
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		v = T
		l = U
		goto e
	}
	dA = T
	dB = U
	goto ae
a6:
	f = t
	K = t
	bS = bR
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if bS == 0 {
		goto a9
	}
	e0 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[49])))
	if ar == 0 {
		goto ba
	}
	e1 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	h = e1
bb:
	if h == 0 {
		goto ai
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
bc:
	e3 = m.G5
	if d == e3 {
		goto bd
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e5 = m.G36
	if e4 != e5 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bV) {
		goto be
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(bW) {
		goto al
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bX = e6 * (1 - bW&3)
	if bX != 0 {
		goto bf
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
	i = d
c:
	if i == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	if aT == 0 {
		goto ak
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if ff == 0 {
		goto ak
	}
	b3 = m.G5
	Q = m.Env.PySlice_New(m, f, b3, b3)
	a = m.M
	if Q == 0 {
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	R = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, r, Q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b4 {
		goto am
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b5
	if b5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	y = m.Env.PyObject_VectorcallMethod(m, fi, b+80, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b6 {
		goto an
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto ao
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	ca = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ca {
		goto ap
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cb
	if cb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cc {
		goto aq
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	if cd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if y == 0 {
		goto ai
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		goto ar
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[46])))
	cg = Fn4292(m, y, fk)
	a = m.M
	if 0 <= cg {
		goto bg
	}
	o = f
	p = y
	A = 771
	goto b
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	T = f
	U = cw
	goto ag
a9:
	fl = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[53])))
	if ar == 0 {
		goto bh
	}
	fm = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	j = fm
bi:
	aU = 776
	if j == 0 {
		z = aU
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cl + 1
bj:
	fo = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[54])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cn == 0 {
		goto bk
	}
	fq = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, c, cm)
	a = m.M
	L = fq
bl:
	if L == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	S = m.Env.PyObject_VectorcallMethod(m, ft, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto at
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	cq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cq {
		goto au
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	if S == 0 {
		z = aU
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto aw
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	cw = K
	goto as
bm:
	o = as
	p = y
	A = bQ
	goto b
ba:
	e2 = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	h = e2
	goto bb
bd:
	fd = m.G5
	fe = m.Env.PyNumber_Subtract(m, fd, f)
	a = m.M
	i = fe
	goto c
L:
	fc = Fn4275(m, d, f, 0)
	a = m.M
	i = fc
	goto c
al:
	fa = m.G36
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+48))
	if b0 == 0 {
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 == 0 {
		goto L
	}
	fb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	i = fb
	goto c
be:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if e9&1 == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ + 1
	i = d
	goto c
bf:
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = m.Env.PyLong_FromSsize_t(m, e7*(1-bV&3)-bX)
	a = m.M
	i = e8
	goto c
bg:
	if cg == 0 {
		cw = y
		goto as
	}
	as = Fn4293(m, f, y, 1)
	a = m.M
	if as == 0 {
		o = f
		p = y
		A = 772
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto ax
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	cj = Fn4285(m, as, d)
	a = m.M
	if 0 <= cj {
		f = as
		K = y
		bS = cj
		goto a8
	}
	goto bm
bh:
	fn = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	j = fn
	goto bi
bk:
	fr = m.Env.PyObject_GetAttr(m, c, cm)
	a = m.M
	L = fr
	goto bl
aV:
	N = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cN + 1
bn:
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V == 0 {
		u = 0
		e = N
		goto y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cO {
		u = V
		e = N
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cO + 1
	u = V
	e = N
	goto y
ad:
	ds = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = H
	if aD == 0 {
		goto M
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dt {
		goto M
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	if du != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
M:
	if k == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto N
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	dx = 0
	if n == dx {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	C = dx
	ab = o
	D = dp
	ac = d
	ad = p
	ae = dq
	E = dr
	af = r
	goto f
aW:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto bo
	}
	fB = m.G11
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, cR, fC)
	a = m.M
	if fD == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cS = Fn4133(m, a1)
	a = m.M
	if cS != 0 {
		g = cS
		goto Z
	}
bp:
	dp = u
	dq = 777
	dr = B
	goto ad
A:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, e, g)
	a = m.M
	ay = fQ
	goto z
aa:
	if cT&67108864 == 0 {
		goto A
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= a6 {
		goto bq
	}
	bc = 0
ay:
	ay = bc
	goto z
g:
	cZ = X
	goto aZ
aX:
	a5 = e
br:
	if a5 == 0 {
		goto bs
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a5)+128))
	if cY != g {
		a5 = cY
		goto br
	}
	X = cU
	goto g
aY:
	a3 = a2 + 16
	a4 = cV + -1
bt:
	cW = *(*int32)(unsafe.Add(a, uint32(a3)))
	cX = base.B2i32(cW == g)
	if cW == g {
		X = cX
		goto g
	}
	if a4 != 0 {
		a3 = a3 + 4
		a4 = a4 + -1
		goto bt
	}
	X = cX
	goto g
bs:
	fJ = m.G14
	X = base.B2i32(g == fJ)
	goto g
bq:
	a7 = g + 16
	c0 = a6
bu:
	fK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if e == fK {
		goto bv
	}
	c1 = c0 + -1
	if c1 != 0 {
		a7 = a7 + 4
		c0 = c1
		goto bu
	}
	a8 = 0
bw:
	O = *(*int32)(unsafe.Add(a, uint32(g+16+a8<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if -1 < fM {
		goto h
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if fN&64 == 0 {
		goto h
	}
	ax = 1
	if e == O {
		Y = ax
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if a9 == 0 {
		goto bx
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if c2 < 1 {
		goto h
	}
	ba = a9 + 16
	c3 = c2
by:
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fO == O {
		Y = ax
		goto i
	}
	c4 = c3 + -1
	if c4 == 0 {
		goto h
	}
	ba = ba + 4
	c3 = c4
	goto by
bv:
	bc = 1
	goto ay
i:
	bc = Y
	goto ay
bz:
	Y = 0
	goto i
h:
	c6 = a8 + 1
	if c6 != a6 {
		a8 = c6
		goto bw
	}
	goto bz
bx:
	bb = e
bA:
	if bb == 0 {
		goto bB
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if c5 != O {
		bb = c5
		goto bA
	}
	Y = ax
	goto i
bB:
	fP = m.G14
	if O == fP {
		Y = ax
		goto i
	}
	goto h
a0:
	if dD == 0 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	dF = 0
	aE = m.Env.PyObject_VectorcallMethod(m, fW, b+80, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aE != 0 {
		goto bD
	}
	Z = dF
	aa = 780
	goto k
n:
	fX = m.G31
	if l == fX {
		goto aA
	}
	fY = m.G30
	if l == fY {
		goto aA
	}
	fZ = m.G5
	if l != fZ {
		goto bE
	}
aA:
	f0 = m.G31
	dM = base.B2i32(l == f0)
bF:
	if dM != 0 {
		goto o
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dN + 1
bG:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, f2, b+80, int32(-2147483647), bd)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto aB
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	if aF != 0 {
		goto bH
	}
	Z = bd
	aa = 783
	goto k
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto n
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto n
bE:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bF
	}
	Z = dK
	aa = 781
	goto k
o:
	dX = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		d0 = dX
		goto bI
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = dY + 1
	d0 = dZ
bI:
	ag = v
	ah = d0
	ai = d
	aj = l
	ak = r
	goto R
bH:
	dQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dQ {
		goto aC
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dR
	if dR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dS + 1
bJ:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483647), be)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto aD
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if aG == 0 {
		Z = be
		aa = 784
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto o
}
func Fn4502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, ev, b, c, ew, ex, bj, ey, ez, eA, eB, bk, aG, eC, bl, eD int32
	var eE, k, bm, bn, bo, eF, eG, aH, bp, aI, bq, br, bs, bt, eH, aJ int32
	var D, eI, bu, aK, bv, aL, bw, eJ, d, e, f, eK, eL, eM, bx, aM int32
	var eN, by, eO, eP, r, bz, bA, eQ, eR, eS, al, bB, aN, bC, bD, bE int32
	var bF, bG, T, eT, eU, eV, eW, bH, bI, bJ, bK, bL, bM, eX, aO, eY int32
	var U, bN, bO, eZ, e0, e1, aP, E, e2, bP, e3, bQ, e4, e5, j, V int32
	var bR, bS, e6, bT, J, e7, e8, K, W, bU, bV, aQ, bW, bX, am, B int32
	var an, F, e9, fa, fb, bY, X, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var fc, b8, aR, fd, b9, fe, ff, s, ca, cb, cc, fg, fh, L, cd, aS int32
	var ce, cf, cg, ch, ci, cj, ck, ao, cl, cm, aT, cn, co, Y, Z, aa int32
	var cp, cq, cr, cs, ct, cu, ap, cv, cw, u, v, w, x, cx, aq, cy int32
	var cz, cA, aU, cB, cC, aV, cD, l, N, O, n, aW, cE, fi, i, fj int32
	var G, fk, t, fl, fm, fn, ab, aX, aY, cF, cG, aZ, a0, cH, a1, fo int32
	var a2, cI, fp, cJ, a3, cK, a4, a5, cL, cM, a6, cN, fq, o, ar, fr int32
	var fs, cO, cP, a7, cQ, ac, ft, fu, fv, fw, cR, cS, cT, cU, fx, a8 int32
	var fy, ad, cV, cW, fz, fA, fB, cX, y, fC, cY, fD, cZ, fE, fF, z int32
	var c0, c1, c2, fG, fH, a9, ba, c3, c4, c5, c6, P, c7, ae, c8, fI int32
	var fJ, fK, fL, c9, as, da, db, dc, dd, de, df, bb, dg, dh, di, at int32
	var dj, dk, dl, au, dm, dn, do, av, dp, dq, dr, aw, ds, dt, du, dv int32
	var dw, dx, dy, dz, af, fM, fN, fO, fP, dA, dB, dC, dD, fQ, bc, fR int32
	var ag, dE, dF, fS, fT, fU, bd, H, fV, dG, fW, dH, fX, fY, A, dI int32
	var dJ, dK, fZ, f0, ax, be, dL, dM, dN, dO, dP, dQ, ah, dR, f1, f2 int32
	var f3, dS, f4, ay, dT, dU, dV, dW, az, dX, dY, f5, dZ, bf, f6, d0 int32
	var f7, f8, p, d1, d2, d3, f9, ga, ai, d4, bg, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, gb, aA, aB, aj, C, bh, ed, ee, I, gc, gd, ge, gf int32
	var gg, gh, Q, ak, ef, aC, eg, eh, ei, ej, ek, el, g, h, aD, em int32
	var en, R, S, aE, eo, ep, aF, eq, er, gi, es, bi, gj, et, eu int32
	q = 0
	ev = m.G0
	b = ev - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ew {
	case 0:
		goto am
	case 1:
		goto an
	default:
		et = b
		eu = q
	}
ao:
	m.G0 = et + 64
	return eu
I:
	gj = *(*int32)(unsafe.Add(a, uint32(bi)+60))
	et = bi
	eu = gj
	goto ao
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4355(m, l0)
	a = m.M
	bi = b
	goto I
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE == 0 {
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto k
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ep
	if ep != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aF == 0 {
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eq {
		goto l
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = er
	if er != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	gi = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if gi == 0 {
		goto h
	}
	es = m.G1
	Fn4495(m)
	a = m.M
	Fn4344(m, es+42653, S, es+1095)
	a = m.M
	goto h
a:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		R = g
		S = h
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < em {
		R = g
		S = h
		goto e
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = en
	if en != 0 {
		R = g
		S = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	R = g
	S = h
	goto e
J:
	ef = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = O
	if aC == 0 {
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eg {
		goto m
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eh
	if eh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ei {
		goto n
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ej
	if ej != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		g = Q
		h = ak
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		g = Q
		h = ak
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		g = Q
		h = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = Q
	h = ak
	goto a
i:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	Fn4317(m, aA)
	a = m.M
	Fn4317(m, C)
	a = m.M
	Fn4317(m, C)
	a = m.M
	Fn4503(m, aj, b+32, b+28, b+24)
	a = m.M
	Fn4497(m, aj, b+44, b+40, b+36)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
K:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	gc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4504(m, aj, gc, gd, ge)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4372(m, aj, gf, gg, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Q = aj
	ak = aB
	goto J
L:
	aA = 0
	aB = 162
	goto i
d:
	af = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = m.G31
	if af == fM {
		goto M
	}
	fN = m.G30
	if af == fN {
		goto M
	}
	fO = m.G5
	if af != fO {
		goto ap
	}
M:
	fP = m.G31
	dB = base.B2i32(af == fP)
aq:
	if dB == 0 {
		goto ar
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	dD = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[59])))
	bc = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[60])))
	fR = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bc, fR)
	a = m.M
	if ag == dC {
		goto as
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	H = ag
au:
	fV = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[61])))
	fW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dH == 0 {
		goto av
	}
	fX = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, H, dG)
	a = m.M
	A = fX
aw:
	dI = 165
	if A == 0 {
		g = l1
		h = dI
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f0 = m.G43
	if fZ == f0 {
		goto ax
	}
	dP = -2147483646
	dQ = 0
	ah = A
	dR = b + 4
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = dQ
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f1
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f3
	dS = 0
	f4 = Fn4341(m, ah, dR, dP, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f4
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == dS {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dV {
		goto O
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dW
	if dW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if az == 0 {
		g = l1
		h = dI
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dX {
		goto P
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dY
	if dY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
ar:
	f5 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[63])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if d0 == 0 {
		goto az
	}
	f7 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, bf, dZ)
	a = m.M
	p = f7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d1 = 166
	if p == 0 {
		g = l1
		h = d1
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d2 + 1
aB:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d3
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ai = m.Env.PyObject_VectorcallMethod(m, ga, b, int32(-2147483647), d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto p
	}
	bg = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		d6 = bg
		goto aC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto p
	}
	d6 = d5
aC:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d7
	if d7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	if ai == d8 {
		g = l1
		h = d1
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto Q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		goto h
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ec + 1
	goto h
R:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	goto d
f:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cE == aW {
		i = aW
		goto aD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	i = fi
aD:
	fj = m.G81
	G = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = m.G80
	if i == G {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(fk)))
	if i == t {
		goto q
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+84))
	if -1 < fm {
		goto S
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if fn&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aE
	}
	ab = 1
	if i == G {
		o = ab
		goto b
	}
	if i == t {
		o = ab
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if aX != 0 {
		goto aF
	}
	aY = i
aG:
	if aY == 0 {
		goto aH
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aY)+128))
	if cF != G {
		aY = cF
		goto aG
	}
	o = ab
b:
	ar = o
r:
	cO = ar
aI:
	if cO == 0 {
		Q = l1
		ak = N
		goto J
	}
q:
	cP = m.G1
	Fn4344(m, cP+42626, N, cP+1095)
	a = m.M
	Fn4497(m, l1, b+56, b+52, b+48)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = m.G31
	if ac == ft {
		goto T
	}
	fu = m.G30
	if ac == fu {
		goto T
	}
	fv = m.G5
	if ac != fv {
		goto aK
	}
T:
	fw = m.G31
	cT = base.B2i32(ac == fw)
aL:
	if cT == 0 {
		goto j
	}
	cU = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[59])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[60])))
	fy = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fx, a8, fy)
	a = m.M
	if ad == 0 {
		goto aM
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cV {
		y = ad
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cV + 1
	y = ad
U:
	fC = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[61])))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cZ == 0 {
		goto aN
	}
	fE = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, y, cY)
	a = m.M
	z = fE
aO:
	c0 = 162
	if z == 0 {
		aA = y
		aB = c0
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	fG = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fH = m.G43
	if fG == fH {
		goto aP
	}
	P = 0
	c7 = b | 4
	ae = z
	c8 = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	fI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	c9 = 0
	as = Fn4341(m, ae, c7, c8, c9)
	a = m.M
	if P == c9 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	if as != 0 {
		goto aR
	}
	aA = 0
	aB = c0
	goto i
t:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	l = d
	N = aV
	O = e
	n = f
	goto f
X:
	aV = 154
	goto t
Y:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	aU = 155
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		l = d
		N = aU
		O = e
		n = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = d
	N = aU
	O = e
	n = f
	goto f
c:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cx
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aq == cx {
		goto u
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cy {
		goto u
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cz
	if cz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	l = u
	N = v
	O = w
	n = x
	goto f
aS:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ap == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cv {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cw
	if cw != 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	u = d
	v = V
	w = e
	x = f
	goto c
Z:
	if Y == 0 {
		goto v
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cp {
		goto v
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cq
	if cq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto w
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if aa == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu == 0 {
		dz = aa
		goto R
	}
	goto d
g:
	fc = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[63])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if b9 == 0 {
		goto aT
	}
	fe = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, aR, b8)
	a = m.M
	s = fe
aU:
	ca = 157
	if s == 0 {
		aV = ca
		goto t
	}
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cb + 1
aV:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	L = m.Env.PyObject_VectorcallMethod(m, fh, b, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd < 1073741824 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
x:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if L == ch {
		aV = ca
		goto t
	}
	ci = Fn4494(m, l0, L, b+60)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto aa
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ck
	if ck != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if ci == 1 {
		goto aX
	}
	if ci == 0 {
		goto aY
	}
	u = d
	v = 157
	w = e
	x = f
	goto c
ab:
	if bL == 0 {
		goto g
	}
	bM = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[59])))
	aO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[60])))
	eY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aO, eY)
	a = m.M
	if U == 0 {
		goto aZ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bN {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bN + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	E = U
a1:
	e2 = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[61])))
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bQ == 0 {
		goto a2
	}
	e4 = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, E, bP)
	a = m.M
	j = e4
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	V = 154
	if j == 0 {
		u = d
		v = V
		w = e
		x = f
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = m.Env.PyObject_Size(m, e6)
	a = m.M
	if bT == -1 {
		goto Y
	}
	J = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		goto Y
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e8 = m.G43
	if e7 == e8 {
		goto a4
	}
	am = b | 4
	B = 0
	an = -2147483645
	F = j
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e9
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fb
	bY = 0
	X = Fn4341(m, F, am, an, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if B == bY {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b0
	if b0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto ad
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto ae
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	if X == b5 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b6 {
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b7
	if b7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto g
an:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	if l2 != 0 {
		Y = bJ
		Z = bI
		aa = bK
		goto Z
	}
	u = bJ
	v = 157
	w = bI
	x = bK
	goto c
am:
	ex = m.G5
	if l2 == ex {
		goto a5
	}
	bj = 148
	if l2 == 0 {
		g = l1
		h = bj
		goto a
	}
	ey = m.G1
	ez = m.G10
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	m.Env.PyErr_SetString(m, eA, ey+64609)
	a = m.M
	g = l1
	h = bj
	goto a
a5:
	eB = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[68])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bl == 0 {
		goto a6
	}
	eD = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, aG, bk)
	a = m.M
	k = eD
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	bm = 149
	if k == 0 {
		g = l1
		h = bm
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bn + 1
a8:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aH = m.Env.PyObject_VectorcallMethod(m, eG, b, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto A
	}
	aI = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		br = aI
		goto a9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto A
	}
	br = bq
a9:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	if aH == bt {
		g = l1
		h = bm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = eH
ba:
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if D == 0 {
		goto bb
	}
	eI = m.G5
	if D != eI {
		goto bc
	}
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bu != 0 {
		aJ = bu
		goto ba
	}
	aK = 0
	d = aK
	e = aK
	f = aK
bd:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eL = m.G5
	if eK == eL {
		goto g
	}
	eM = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[63])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if by == 0 {
		goto be
	}
	eO = m.T0[by].(func(*base.Module, int32, int32) int32)(m, aM, bx)
	a = m.M
	r = eO
bf:
	bz = 152
	if r == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bA + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	al = m.Env.PyObject_VectorcallMethod(m, eS, b, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
B:
	if al == 0 {
		u = d
		v = bz
		w = e
		x = f
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bF {
		goto af
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	if bG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eT = m.G31
	if T == eT {
		goto ag
	}
	eU = m.G30
	if T == eU {
		goto ag
	}
	eV = m.G5
	if T != eV {
		goto bi
	}
ag:
	eW = m.G31
	bL = base.B2i32(T == eW)
	goto ab
a6:
	eE = m.Env.PyObject_GetAttr(m, aG, bk)
	a = m.M
	k = eE
	goto a7
bc:
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bv + 1
bj:
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
bk:
	eJ = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	d = aL
	e = D
	f = eJ
	goto bd
be:
	eP = m.Env.PyObject_GetAttr(m, aM, bx)
	a = m.M
	r = eP
	goto bf
bh:
	aN = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN == 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bD = aN
bm:
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto B
bl:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto B
	}
	bD = bC
	goto bm
bi:
	bH = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if 0 <= bH {
		bL = bH
		goto ab
	}
	u = d
	v = 153
	w = e
	x = f
	goto c
aZ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto bn
	}
	eZ = m.G11
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bO, e0)
	a = m.M
	if e1 == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	aP = Fn4347(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	if aP == 0 {
		goto X
	}
	E = aP
	goto a1
a2:
	e5 = m.Env.PyObject_GetAttr(m, E, bP)
	a = m.M
	j = e5
	goto a3
a4:
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bU + 1
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bV {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bV + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	aQ = 4
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		am = b
		B = W
		an = aQ
		F = K
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = b
	B = W
	an = aQ
	F = K
	goto y
aT:
	ff = m.Env.PyObject_GetAttr(m, aR, b8)
	a = m.M
	s = ff
	goto aU
aW:
	aS = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	cf = aS
br:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto x
bq:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto x
	}
	cf = ce
	goto br
aY:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cn {
		goto ah
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = co
	if co != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Y = d
	Z = e
	aa = f
	goto Z
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cl {
		goto C
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cm
	if cm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bi = b
	goto I
S:
	fr = m.Env.PyErr_GivenExceptionMatches(m, i, G)
	a = m.M
	if fr != 0 {
		goto q
	}
	fs = m.Env.PyErr_GivenExceptionMatches(m, i, t)
	a = m.M
	cO = fs
	goto aI
aE:
	cJ = 1
	if i == t {
		o = cJ
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if a3 == 0 {
		goto bs
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if 1 <= cK {
		goto bt
	}
	ar = 0
	goto r
aH:
	fo = m.G14
	if G == fo {
		o = ab
		goto b
	}
	a2 = i
bu:
	if a2 == 0 {
		goto bv
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	if cI != t {
		a2 = cI
		goto bu
	}
	o = ab
	goto b
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if !(1 <= cG) {
		ar = 0
		goto r
	}
	aZ = aX + 16
	a0 = cG + -1
bw:
	cH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = base.B2i32(cH == G) | base.B2i32(cH == t)
	if a1 != 0 {
		o = a1
		goto b
	}
	if a0 != 0 {
		aZ = aZ + 4
		a0 = a0 + -1
		goto bw
	}
	o = a1
	goto b
bv:
	fp = m.G14
	ar = base.B2i32(t == fp)
	goto r
bs:
	a6 = i
bx:
	if a6 == 0 {
		goto by
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a6)+128))
	if cN != t {
		a6 = cN
		goto bx
	}
	o = cJ
	goto b
bt:
	a4 = a3 + 16
	a5 = cK + -1
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	cM = base.B2i32(cL == t)
	if cL == t {
		o = cM
		goto b
	}
	if a5 != 0 {
		a4 = a4 + 4
		a5 = a5 + -1
		goto bz
	}
	o = cM
	goto b
by:
	fq = m.G14
	o = base.B2i32(t == fq)
	goto b
aK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if cR <= cS {
		cT = cS
		goto aL
	}
	aA = cR
	aB = 161
	goto i
j:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ai:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == di {
		goto D
	}
	dj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
D:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == dl {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	av = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if av == do {
		goto F
	}
	dp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = O
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ds
	if aw == ds {
		goto G
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dt {
		goto G
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = du
	if du != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if n == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto d
	}
	dz = n
	goto R
aM:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bA
	}
	fz = m.G11
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cW, fA)
	a = m.M
	if fB == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cX = Fn4347(m, a8)
	a = m.M
	if cX == 0 {
		goto L
	}
	y = cX
	goto U
aN:
	fF = m.Env.PyObject_GetAttr(m, y, cY)
	a = m.M
	z = fF
	goto aO
aP:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c3 + 1
bB:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c4 + 1
bC:
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c5 {
		goto aj
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c6
	if c6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	P = ba
	c7 = b
	ae = a9
	c8 = 4
	goto aQ
aR:
	de = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto j
ap:
	dA = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= dA {
		dB = dA
		goto aq
	}
	g = l1
	h = 164
	goto a
as:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ak
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dF, fT)
	a = m.M
	if fU != 0 {
		goto bD
	}
	R = l1
	S = 165
	goto e
ak:
	bd = Fn4347(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	if bd != 0 {
		H = bd
		goto au
	}
	R = l1
	S = 165
	goto e
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
av:
	fY = m.Env.PyObject_GetAttr(m, H, dG)
	a = m.M
	A = fY
	goto aw
ax:
	ax = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL + 1
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bF:
	dN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dN {
		goto al
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dO
	if dO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dP = 3
	dQ = ax
	ah = be
	dR = b
	goto ay
az:
	f8 = m.Env.PyObject_GetAttr(m, bf, dZ)
	a = m.M
	p = f8
	goto aA
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, d1, c, e, d2, d3, a6, d4, d5, d6, a7, d7, aA, d8, H, a8 int32
	var a9, d9, ea, eb, ba, bb, o, ec, bc, ed, bd, ee, ef, p, be, bf int32
	var eg, eh, aB, aC, bg, bh, bi, bj, I, bk, bl, C, ei, bm, g, bn int32
	var bo, bp, bq, aD, ej, ek, el, em, br, bs, bt, bu, bv, bw, en, aE int32
	var eo, J, bx, by, ep, eq, er, bz, q, es, bA, et, bB, eu, ev, r int32
	var bC, bD, ew, ex, aF, aG, bE, bF, bG, bH, K, bI, bJ, D, ey, bK int32
	var h, bL, bM, bN, bO, ez, eA, eB, eC, bP, bQ, bR, bS, bT, L, eD int32
	var eE, eF, eG, eH, bU, eI, aH, eJ, bV, eK, eL, f, aI, eM, bW, bX int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, al, eY, aJ, am, bY int32
	var v, eZ, e0, N, bZ, b0, b1, e1, e2, O, b2, b3, an, aK, b4, b5 int32
	var b6, b7, aL, e3, e4, ao, e5, e6, P, aM, b8, b9, aN, ca, e7, d int32
	var cb, e8, aO, e9, Q, cc, cd, fa, fb, fc, ce, w, x, cf, cg, ch int32
	var ci, fd, aP, fe, R, cj, ck, ff, fg, fh, cl, y, cm, cn, co, cp int32
	var cq, cr, fi, aQ, fj, S, cs, ct, fk, fl, fm, cu, z, cv, cw, cx int32
	var cy, cz, fn, cA, A, aR, fo, cB, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, T, E, fB, fC, U, cC, cD, cE, fD, fE, V, cF int32
	var cG, ap, aS, cH, cI, aT, cJ, cK, cL, aq, aU, cM, fF, cN, cO, W int32
	var fG, fH, cP, cQ, cR, cS, B, cT, fI, X, fJ, fK, fL, fM, fN, i int32
	var cU, cV, fO, fP, aV, cW, fQ, fR, fS, fT, cX, Y, ar, cY, cZ, c0 int32
	var as, fU, fV, j, c1, c2, fW, fX, fY, fZ, c3, c4, c5, c6, aW, f0 int32
	var f1, at, f2, f3, Z, aX, c7, c8, c9, f4, aY, f5, aa, da, db, f6 int32
	var f7, f8, dc, s, f9, dd, ga, de, gb, gc, t, df, dg, gd, ge, aZ int32
	var a0, dh, di, dj, dk, F, ab, dl, dm, a1, dn, do, dp, dq, dr, ds int32
	var gf, a2, gg, ac, dt, du, gh, gi, gj, dv, u, gk, gl, a3, a4, dw int32
	var dx, dy, dz, G, ad, dA, dB, gm, gn, dC, ae, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, au, dL, dM, dN, af, ag, dO, dP, dQ, dR, k, l, n int32
	var av, aw, ax, dS, dT, ah, ai, aj, ak, dU, dV, ay, az, dW, dX, b int32
	var gp, dY, gq, dZ int32
	var d0, gr int64
	_, _ = fG, fV
	a5 = 0
	d1 = m.G0
	c = d1 - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch d2 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		dZ = a5
	}
ar:
	m.G0 = c + 32
	return dZ
p:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dZ = gq
	goto ar
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4723(m, l0)
	a = m.M
	goto p
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto c
	}
	dY = m.G1
	Fn4925(m)
	a = m.M
	Fn4709(m, dY+13557, b, dY+1425)
	a = m.M
	goto c
e:
	ec = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[73])))
	ed = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bd == 0 {
		goto as
	}
	ee = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, o, bc)
	a = m.M
	p = ee
at:
	if p != 0 {
		goto au
	}
	ay = o
	az = 428
av:
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		b = az
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		b = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = az
	goto a
aq:
	if l2 != 0 {
		goto aw
	}
	b = 441
	goto a
ap:
	d3 = m.G5
	if l2 == d3 {
		goto ax
	}
	a6 = 414
	if l2 == 0 {
		b = a6
		goto a
	}
	d4 = m.G1
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	m.Env.PyErr_SetString(m, d6, d4+64609)
	a = m.M
	b = a6
	goto a
ax:
	a7 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	aA = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[72])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d7, aA, d8)
	a = m.M
	if H == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		o = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	o = H
	goto e
ay:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto q
	}
	d9 = m.G11
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_GivenExceptionMatches(m, a9, ea)
	a = m.M
	if eb != 0 {
		goto az
	}
	b = 428
	goto a
q:
	ba = Fn4712(m, aA)
	a = m.M
	if ba != 0 {
		o = ba
		goto e
	}
	b = 428
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l2
	goto c
as:
	ef = m.Env.PyObject_GetAttr(m, o, bc)
	a = m.M
	p = ef
	goto at
au:
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eh = m.G43
	if eg == eh {
		goto aB
	}
	I = p
	bk = c + 4
	bl = -2147483647
	C = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	ei = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ei
	bm = 0
	g = Fn4697(m, I, bk, bl, bm)
	a = m.M
	if C == bm {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	aD = 428
	if g == 0 {
		b = aD
		goto a
	}
	ej = m.G31
	if g == ej {
		goto t
	}
	ek = m.G30
	if g == ek {
		goto t
	}
	el = m.G5
	if g != el {
		goto aD
	}
t:
	em = m.G31
	bt = base.B2i32(g == em)
aE:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if bt != 0 {
		goto v
	}
	bw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	aE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[77])))
	eo = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, en, aE, eo)
	a = m.M
	if J == 0 {
		goto aF
	}
	bx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bx {
		q = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bx + 1
	q = J
w:
	es = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[78])))
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bB == 0 {
		goto aG
	}
	eu = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	r = eu
aH:
	if r != 0 {
		goto aI
	}
	af = 428
	ag = q
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dO {
		b = af
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dP
	if dP != 0 {
		b = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	b = af
	goto a
aB:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bg {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bg + 1
aJ:
	bh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bh {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bh + 1
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	I = aB
	bk = c
	bl = 2
	C = aC
	goto aC
g:
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dU {
		b = ak
		goto a
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dV
	if dV != 0 {
		b = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	b = ak
	goto a
d:
	if ah == 0 {
		b = ai
		goto a
	}
	aj = ah
	ak = ai
	goto g
z:
	dS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dS {
		ah = av
		ai = ax
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT
	if dT != 0 {
		ah = av
		ai = ax
		goto d
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ah = av
	ai = ax
	goto d
b:
	if l == 0 {
		ah = k
		ai = n
		goto d
	}
	av = k
	aw = l
	ax = n
	goto z
A:
	k = dQ
	l = dR
	n = 428
	goto b
aD:
	br = 0
	bs = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if bs < br {
		dQ = br
		dR = g
		goto A
	}
	bt = bs
	goto aE
B:
	if b7 != 0 {
		goto aL
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e4
	ao = 431
	e5 = m.G25
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	P = Fn4697(m, e6, c+4, -2147483647, aL)
	a = m.M
	if P == aL {
		b = ao
		goto a
	}
	aM = 0
	Fn4743(m, P, aM, aM, aM)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		b = ao
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		b = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = ao
	goto a
aM:
	b6 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= b6 {
		b7 = b6
		goto B
	}
	b = 430
	goto a
v:
	eH = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[74])))
	eI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eJ)+72))
	if bV == 0 {
		goto aN
	}
	eK = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aH, bU)
	a = m.M
	f = eK
aO:
	if f != 0 {
		goto aP
	}
	b = 429
	goto a
aF:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto aQ
	}
	ep = m.G11
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, by, eq)
	a = m.M
	if er == 0 {
		b = aD
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bz = Fn4712(m, aE)
	a = m.M
	if bz == 0 {
		b = aD
		goto a
	}
	q = bz
	goto w
aG:
	ev = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	r = ev
	goto aH
aI:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G43
	if ew == ex {
		goto aR
	}
	K = r
	bI = c + 4
	bJ = -2147483647
	D = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	ey = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ey
	bK = 0
	h = Fn4697(m, K, bI, bJ, bK)
	a = m.M
	if D == bK {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if h != 0 {
		goto aT
	}
	b = 428
	goto a
aR:
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bE {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bE + 1
aU:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bF + 1
aV:
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	K = aF
	bI = c
	bJ = 2
	D = aG
	goto aS
aT:
	ez = m.G31
	if h == ez {
		goto F
	}
	eA = m.G30
	if h == eA {
		goto F
	}
	eB = m.G5
	if h != eB {
		goto aW
	}
F:
	eC = m.G31
	bR = base.B2i32(h == eC)
aX:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		goto G
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if bR != 0 {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = m.G31
	if L == eD {
		goto H
	}
	eE = m.G30
	if L == eE {
		goto H
	}
	eF = m.G5
	if L != eF {
		goto aM
	}
H:
	eG = m.G31
	b7 = base.B2i32(L == eG)
	goto B
aW:
	bP = 0
	bQ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bQ < bP {
		dQ = bP
		dR = h
		goto A
	}
	bR = bQ
	goto aX
aN:
	eL = m.Env.PyObject_GetAttr(m, aH, bU)
	a = m.M
	f = eL
	goto aO
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eM = m.G17
	if aI != eM {
		goto aY
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if bW <= 1073741823 {
		goto aZ
	}
	v = f
i:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[76])))
	N = m.Env.PyUnicode_Concat(m, e0, v)
	a = m.M
	if N != 0 {
		goto a0
	}
	af = 429
	ag = v
	goto x
I:
	if 1073741823 < aJ {
		v = am
		goto i
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		v = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = am
	goto i
aY:
	eN = m.G36
	if aI != eN {
		goto a1
	}
	eO = m.G36
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+44))
	eQ = m.T0[eP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	al = eQ
J:
	if al != 0 {
		goto a2
	}
	aj = f
	ak = 429
	goto g
aZ:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	aJ = bX
	am = f
	goto I
a1:
	eR = m.G35
	if aI == eR {
		eS = m.G35
		eT = *(*int32)(unsafe.Add(a, uint32(eS)+44))
		eU = m.T0[eT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		al = eU
		goto J
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[75])))
	eX = m.Env.PyObject_Format(m, f, eW)
	a = m.M
	al = eX
	goto J
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = eY
	am = al
	goto I
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	e1 = m.G10
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	O = Fn4697(m, e2, c+4, -2147483647, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	an = 429
	if O == 0 {
		b = an
		goto a
	}
	aK = 0
	Fn4743(m, O, aK, aK, aK)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		b = an
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		b = an
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b = an
	goto a
aL:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ca {
		d = aN
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = e7
a3:
	cb = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[71])))
	aO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[80])))
	e9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, e8, aO, e9)
	a = m.M
	if Q == 0 {
		goto a4
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		w = Q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cc + 1
	w = Q
M:
	x = 432
	cf = Fn4922(m, d, w)
	a = m.M
	if cf < 0 {
		k = w
		l = d
		n = x
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
N:
	if cf == 0 {
		goto a5
	}
	ci = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[71])))
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[81])))
	fe = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aP, fe)
	a = m.M
	if R == 0 {
		goto a6
	}
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		y = R
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cj + 1
	y = R
O:
	cm = Fn4922(m, d, y)
	a = m.M
	if cm < 0 {
		k = y
		l = d
		n = x
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto P
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if cm != 0 {
		goto a7
	}
a5:
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = m.Env.PySet_New(m, fn)
	a = m.M
	if cA != 0 {
		goto a8
	}
	b = 435
	goto a
Q:
	k = 0
	l = d
	n = 432
	goto b
a4:
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		goto a9
	}
	fa = m.G11
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_GivenExceptionMatches(m, cd, fb)
	a = m.M
	if fc == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ce = Fn4712(m, aO)
	a = m.M
	if ce == 0 {
		goto Q
	}
	w = ce
	goto M
a8:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cA
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cJ {
		goto R
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cK
	if cK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	cL = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[82])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[83])))
	if cM < 1 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fF != 16 {
		goto S
	}
	cN = m.G1
	cO = cM + -1
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[83]))) = cO
	W = *(*int32)(unsafe.Add(a, uint32(cN+810052+cO<<2)+2168))
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(W))) = d0
	fG = m.Env.PyObject_Init(m, W, aq)
	a = m.M
	m.Env.PyObject_GC_Track(m, W)
	a = m.M
	B = W
ba:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aU
	cT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cT + 1
bb:
	fI = m.G2
	X = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84])))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[85])))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[86])))
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[87])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	i = Fn4921(m, fJ, fI+2695, fK, B, fL, fM, fN)
	a = m.M
	if i == 0 {
		Y = B
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+60)))
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(fP)
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if fO == aV {
		goto bc
	}
	cW = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[89])))
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = m.G25
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	if fR == fQ {
		goto bd
	}
	cX = 51657
be:
	m.Env.PyErr_SetString(m, fT, cW+cX)
	a = m.M
	dN = aV
bf:
	av = dN
	aw = i
	ax = 437
	goto z
bg:
	A = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fo = m.G17
	if aR != fo {
		goto bh
	}
	cB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cB {
		E = A
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cB + 1
	fp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	T = fp
l:
	if T != 0 {
		E = T
		goto U
	}
	b = 433
	goto a
a7:
	cr = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[71])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aQ, fj)
	a = m.M
	if S == 0 {
		goto bi
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		z = S
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cs + 1
	z = S
V:
	cv = Fn4922(m, d, z)
	a = m.M
	if cv < 0 {
		k = z
		l = d
		n = x
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cw {
		goto W
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cx
	if cx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	if cv != 0 {
		goto bg
	}
	goto j
a6:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto Y
	}
	ff = m.G11
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, ck, fg)
	a = m.M
	if fh != 0 {
		goto bj
	}
	k = 0
	l = d
	n = x
	goto b
Y:
	cl = Fn4712(m, aP)
	a = m.M
	if cl != 0 {
		y = cl
		goto O
	}
	k = 0
	l = d
	n = x
	goto b
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bi:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto Z
	}
	fk = m.G11
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, ct, fl)
	a = m.M
	if fm != 0 {
		goto bk
	}
	k = 0
	l = d
	n = x
	goto b
Z:
	cu = Fn4712(m, aQ)
	a = m.M
	if cu != 0 {
		z = cu
		goto V
	}
	k = 0
	l = d
	n = x
	goto b
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
U:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[91])))
	U = m.Env.PyUnicode_Concat(m, fC, E)
	a = m.M
	if U != 0 {
		goto bl
	}
	ay = E
	az = 433
	goto av
bh:
	fq = m.G36
	if aR == fq {
		fr = m.G36
		fs = *(*int32)(unsafe.Add(a, uint32(fr)+44))
		ft = m.T0[fs].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = ft
		goto l
	}
	fu = m.G35
	if aR == fu {
		fv = m.G35
		fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
		fx = m.T0[fw].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		T = fx
		goto l
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[75])))
	fA = m.Env.PyObject_Format(m, A, fz)
	a = m.M
	T = fA
	goto l
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	V = Fn4697(m, fE, c+4, -2147483647, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cF {
		goto ab
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cG
	if cG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ab:
	ap = 433
	if V == 0 {
		b = ap
		goto a
	}
	aS = 0
	Fn4743(m, V, aS, aS, aS)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		b = ap
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cI
	if cI != 0 {
		b = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	b = ap
	goto a
bc:
	as = 0
	fU = m.G5
	fV = Fn4731(m, i, fU, c, as)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(i)+60)) = uint8(as)
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == as {
		dN = as
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto ac
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fW = m.G31
	if j == fW {
		goto ad
	}
	fX = m.G30
	if j == fX {
		goto ad
	}
	fY = m.G5
	if j != fY {
		goto bm
	}
ad:
	fZ = m.G31
	c4 = base.B2i32(j == fZ)
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if c4 == 0 {
		goto bo
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f1
	at = 438
	f2 = m.G10
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	Z = Fn4697(m, f3, c+4, -2147483647, aW)
	a = m.M
	if Z == aW {
		b = at
		goto a
	}
	aX = 0
	Fn4743(m, Z, aX, aX, aX)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c7 {
		b = at
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c8
	if c8 != 0 {
		b = at
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	b = at
	goto a
k:
	ar = 437
	cY = m.G1
	Fn4709(m, cY+27633, ar, cY+1425)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		b = ar
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		b = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	b = ar
	goto a
S:
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+152))
	cP = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, aq, 0)
	a = m.M
	if cP != 0 {
		B = cP
		goto ba
	}
	cQ = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < cR {
		Y = cQ
		goto k
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR + 1
	Y = cS
	goto k
bd:
	cX = 51685
	goto be
bm:
	c3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= c3 {
		c4 = c3
		goto bn
	}
	af = 437
	ag = j
	goto x
bo:
	c9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[71])))
	aY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[93])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f4, aY, f5)
	a = m.M
	if aa == 0 {
		goto bp
	}
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		s = aa
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + 1
	s = aa
af:
	f9 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[94])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if de == 0 {
		goto bq
	}
	gb = m.T0[de].(func(*base.Module, int32, int32) int32)(m, s, dd)
	a = m.M
	t = gb
br:
	if t != 0 {
		goto bs
	}
	aj = s
	ak = 440
	goto g
bp:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto ag
	}
	f6 = m.G11
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, db, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	b = 440
	goto a
ag:
	dc = Fn4712(m, aY)
	a = m.M
	if dc != 0 {
		s = dc
		goto af
	}
	b = 440
	goto a
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bq:
	gc = m.Env.PyObject_GetAttr(m, s, dd)
	a = m.M
	t = gc
	goto br
bs:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ah
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ge = m.G43
	if gd == ge {
		goto bu
	}
	F = 0
	ab = t
	dl = -2147483648
	dm = c + 4
bv:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	dn = Fn4697(m, ab, dm, dl, a1)
	a = m.M
	if F == a1 {
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < do {
		goto m
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dp
	if dp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	dq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	if dn != 0 {
		goto bw
	}
	b = 440
	goto a
bu:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dh {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dh + 1
bx:
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
by:
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto aj
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	F = a0
	ab = aZ
	dl = 1
	dm = c
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dn
	ds = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[71])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95])))
	gg = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gf, a2, gg)
	a = m.M
	if ac == 0 {
		goto bz
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		u = ac
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dt + 1
	u = ac
ak:
	gk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gl = m.G43
	if gk == gl {
		goto bA
	}
	G = 0
	ad = u
	dA = -2147483644
	dB = c | 4
bB:
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	gm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gm
	gr = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(gr, int64(32))
	dC = 0
	ae = Fn4697(m, ad, dB, dA, dC)
	a = m.M
	if G == dC {
		goto n
	}
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto n
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	dF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dF {
		goto al
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dG
	if dG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dH = 441
	if ae == 0 {
		b = dH
		goto a
	}
	dI = Fn4924(m, l0, ae, c+28)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dJ {
		goto am
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dK
	if dK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	if dI == 1 {
		goto bC
	}
	if dI != 0 {
		b = dH
		goto a
	}
	goto c
bz:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto an
	}
	gh = m.G11
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, du, gi)
	a = m.M
	if gj != 0 {
		goto bD
	}
	b = 441
	goto a
an:
	dv = Fn4712(m, a2)
	a = m.M
	if dv != 0 {
		u = dv
		goto ak
	}
	b = 441
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bA:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dw + 1
bE:
	dx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dx + 1
bF:
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dy {
		goto ao
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ao:
	G = a4
	ad = a3
	dA = 5
	dB = c
	goto bB
bC:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dL {
		goto o
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dM
	if dM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, dW, c, dX, aV, aW, bi, aX, dY, dZ, z, au, d0, d1, d2, av int32
	var bj, d, d3, bk, d4, bl, d5, aw, d6, d7, d8, bm, bn, d9, p, bo int32
	var ea, bp, eb, bq, ec, ed, ax, br, bs, b, ee, ef, bt, eg, bu, eh int32
	var ei, P, bv, bw, ej, bx, ay, ek, az, by, el, em, en, bz, eo, bA int32
	var ep, eq, n, er, es, et, eu, bB, bC, bD, bE, bF, aA, ev, aB, bG int32
	var ew, ex, ey, bH, ez, bI, eA, eB, h, aY, eC, bJ, bK, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, aC, eO, aD, aZ, bL, w, eP, eQ int32
	var q, bM, bN, bO, aE, bP, eR, eS, bQ, bR, eT, bS, eU, bT, eV, eW int32
	var A, aF, bU, eX, eY, eZ, e0, bV, e1, e2, bW, e, bX, bY, e3, bZ int32
	var e4, b0, e5, e6, Q, b1, b2, e7, e8, b3, e9, a0, fa, ae, b4, b5 int32
	var fb, fc, fd, b6, r, fe, b7, ff, b8, fg, fh, o, b9, ca, fi, cb int32
	var fj, cc, fk, fl, x, a1, cd, fm, a2, fn, af, ce, cf, fo, fp, fq int32
	var cg, s, fr, ch, fs, ci, ft, fu, R, cj, ck, fv, fw, a3, a4, cl int32
	var cm, cn, co, cp, ag, S, cq, cr, f, cs, ct, cu, cv, cw, cx, cy int32
	var cz, a5, fx, fy, fz, fA, cA, fB, cB, fC, cC, fD, fE, T, cD, cE int32
	var cF, U, cG, fF, fG, aG, cH, fH, cI, fI, fJ, aH, cJ, fK, cK, fL int32
	var cL, cM, cN, cO, aI, cP, fM, aJ, cQ, fN, fO, aK, cR, fP, cS, a6 int32
	var a7, fQ, cT, a8, fR, fS, g, cU, cV, a9, fT, cW, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, aL, B, f5, f6, t, cX, cY, cZ, aM int32
	var c0, f7, f8, c1, c2, u, v, f9, C, c3, ga, gb, ah, gc, gd, ai int32
	var c4, c5, c6, c7, c8, ge, c9, da, gf, gg, gh, gi, db, dc, dd, de int32
	var df, dg, dh, aN, di, dj, dk, ba, bb, bc, bd, be, aj, ak, al, am int32
	var an, dl, dm, D, E, F, G, dn, do, V, W, X, ao, bf, i, j int32
	var k, l, dp, dq, dr, ds, dt, aO, aP, aQ, aR, aS, du, dv, H, I int32
	var J, dw, dx, dy, Y, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var aT, ap, aq, ar, as, dK, bg, Z, aa, ab, ac, ad, dL, dM, K, L int32
	var N, O, dN, dO, dP, dQ, dR, dS, y, aU, dT, dU, dV, at int32
	var gj int64
	_, _, _ = d2, d8, gi
	bh = 0
	dW = m.G0
	c = dW - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bh
	dX = m.G1
	gj = *(*int64)(unsafe.Add(a, uint32(dX)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = gj
	if l3 == bh {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto b
	}
	if aV == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw + 98896
	d6 = m.G10
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, aw+98279, c+16)
	a = m.M
b:
	dV = m.G1
	Fn5456(m, dV+84349, 682, dV+939)
	a = m.M
	at = 0
e:
	m.G0 = c + 96
	return at
u:
	if p != 0 {
		goto an
	}
	bo = m.G1
	Fn5456(m, bo+84349, 683, bo+939)
	a = m.M
	y = 0
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aU == 0 {
		at = y
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dT {
		at = y
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dU
	if dU != 0 {
		at = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	at = y
	goto e
ao:
	d9 = m.Env.PyObject_GetAttr(m, d, bk)
	a = m.M
	p = d9
	goto u
ap:
	if z == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
j:
	d3 = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[97])))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bl == 0 {
		goto ao
	}
	d5 = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, d, bk)
	a = m.M
	p = d5
	goto u
s:
	if l2 != 1 {
		goto am
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = av
	d = av
	goto j
t:
	aX = 0
	dY = m.G1
	dZ = Fn5575(m, l3, l1+l2<<2, c+80, aX, c+76, l2, aV, dY+85637, aX)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if dZ < aX {
		goto ap
	}
	if l2 != 0 {
		d = z
		goto j
	}
	if z != 0 {
		d = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au + 85637
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au + 98896
	d0 = m.G10
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, au+98279, c+48)
	a = m.M
	goto b
al:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bi + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aW
	goto t
an:
	ea = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[98])))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if bq == 0 {
		goto as
	}
	ec = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, bp)
	a = m.M
	ax = ec
at:
	if ax != 0 {
		goto au
	}
	H = 683
	I = 0
	J = p
g:
	dw = *(*int32)(unsafe.Add(a, uint32(J)))
	if dw <= 1073741823 {
		goto av
	}
	dx = 0
	aT = H
	ap = I
	aq = dx
	ar = 0
	as = dx
k:
	dK = m.G1
	Fn5456(m, dK+84349, aT, dK+939)
	a = m.M
	bg = 0
	if ap == bg {
		K = aq
		L = ar
		N = as
		O = bg
		goto l
	}
	Z = ap
	aa = aq
	ab = ar
	ac = as
	ad = bg
m:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dL {
		K = aa
		L = ab
		N = ac
		O = ad
		goto l
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dM
	if dM != 0 {
		K = aa
		L = ab
		N = ac
		O = ad
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = aa
	L = ab
	N = ac
	O = ad
l:
	if N == 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dN {
		goto n
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dO
	if dO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	if K == 0 {
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto o
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	if L == 0 {
		y = O
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dR {
		y = O
		goto f
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dS
	if dS != 0 {
		y = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = O
	goto f
as:
	ed = m.Env.PyObject_GetAttr(m, p, bp)
	a = m.M
	ax = ed
	goto at
v:
	aT = dF
	ap = dG
	aq = dJ
	ar = dI
	as = dH
	goto k
w:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	dF = dz
	dG = dA
	dH = dC
	dI = dD
	dJ = dE
	goto v
au:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	b = m.Env.PyList_New(m, int32(1))
	a = m.M
	if b != 0 {
		goto aw
	}
	dq = 683
	dr = ax
	ds = 0
ax:
	dt = 0
	aO = dq
	aP = dr
	aQ = dt
	aR = ds
	aS = dt
ay:
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		dF = aO
		dG = b
		dH = aQ
		dI = aR
		dJ = aS
		goto v
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dv
	if dv == 0 {
		dz = aO
		dA = b
		dB = aP
		dC = aQ
		dD = aR
		dE = aS
		goto w
	}
	aT = aO
	ap = b
	aq = aS
	ar = aR
	as = aQ
	goto k
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ax
	ef = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[99])))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bu == 0 {
		goto az
	}
	eh = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	P = eh
aA:
	if P != 0 {
		goto aB
	}
	ao = 684
h:
	bf = 0
	i = ao
	j = bf
	k = bf
	l = bf
a:
	dp = m.G1
	Fn5456(m, dp+84349, i, dp+939)
	a = m.M
	Z = b
	aa = j
	ab = k
	ac = l
	ad = 0
	goto m
az:
	ei = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	P = ei
	goto aA
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	ej = m.G5
	if P != ej {
		goto aC
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[106])))
	if bx <= ay {
		goto z
	}
	if ay <= bx>>1 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < by {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = by + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(el+ay<<2))) = az
i:
	ey = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[101])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bI == 0 {
		goto aE
	}
	eA = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, bH)
	a = m.M
	h = eA
aF:
	if h != 0 {
		goto aG
	}
	ao = 688
	goto h
aC:
	en = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[100])))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bA == 0 {
		goto aH
	}
	ep = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	n = ep
aI:
	if n != 0 {
		goto aJ
	}
	ao = 686
	goto h
z:
	em = m.Env.PyList_Append(m, b, az)
	a = m.M
	if em != -1 {
		goto i
	}
	ao = 685
	goto h
aH:
	eq = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	n = eq
	goto aI
aJ:
	er = m.G31
	if n == er {
		goto A
	}
	es = m.G30
	if n == es {
		goto A
	}
	et = m.G5
	if n != et {
		goto aK
	}
A:
	eu = m.G31
	bC = base.B2i32(n == eu)
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto B
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if bC == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ev = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[110])))
	if bF <= aA {
		goto C
	}
	if aA <= bF>>1 {
		goto C
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bG {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bG + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA + 1
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ew+aA<<2))) = aB
	goto i
aK:
	bB = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aL
	}
	H = 686
	I = b
	J = n
	goto g
C:
	ex = m.Env.PyList_Append(m, b, aB)
	a = m.M
	if ex != -1 {
		goto i
	}
	ao = 687
	goto h
aE:
	eB = m.Env.PyObject_GetAttr(m, d, bH)
	a = m.M
	h = eB
	goto aF
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eC = m.G17
	if aY != eC {
		goto aN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ <= 1073741823 {
		goto aO
	}
	w = h
p:
	eP = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[103])))
	q = m.Env.PyUnicode_Concat(m, eQ, w)
	a = m.M
	if q != 0 {
		goto aP
	}
	dq = 688
	dr = w
	ds = 0
	goto ax
D:
	if 1073741823 < aZ {
		w = aD
		goto p
	}
	bL = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		w = aD
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	w = aD
	goto p
aN:
	eD = m.G36
	if aY != eD {
		goto aQ
	}
	eE = m.G36
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
	eG = m.T0[eF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aC = eG
E:
	if aC != 0 {
		goto aR
	}
	H = 688
	I = b
	J = h
	goto g
aO:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	aD = h
	aZ = bK
	goto D
aQ:
	eH = m.G35
	if aY == eH {
		eI = m.G35
		eJ = *(*int32)(unsafe.Add(a, uint32(eI)+44))
		eK = m.T0[eJ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aC = eK
		goto E
	}
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[102])))
	eN = m.Env.PyObject_Format(m, h, eM)
	a = m.M
	aC = eN
	goto E
aR:
	eO = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = aC
	aZ = eO
	goto D
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto F
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bO <= aE {
		goto G
	}
	if aE <= bO>>1 {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE + 1
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(eR+aE<<2))) = q
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bQ {
		goto H
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	if bR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	eT = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[104])))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bT == 0 {
		goto aU
	}
	eV = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	A = eV
aV:
	aF = 0
	if A != 0 {
		goto aW
	}
	bU = 0
	i = 689
	j = aF
	k = bU
	l = bU
	goto a
G:
	eS = m.Env.PyList_Append(m, b, q)
	a = m.M
	if eS != -1 {
		goto aT
	}
	H = 688
	I = b
	J = q
	goto g
aU:
	eW = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	A = eW
	goto aV
aW:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[105])))
	eZ = m.Env.PyObject_GetOptionalAttr(m, A, eY, c+80)
	a = m.M
	if eZ != 0 {
		goto aX
	}
	e0 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bV {
		goto aY
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bV + 1
aY:
	e2 = m.G5
	e = e2
aZ:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto I
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bY
	if bY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	e3 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[99])))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if b0 == 0 {
		goto a0
	}
	e5 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, d, bZ)
	a = m.M
	Q = e5
a1:
	if Q != 0 {
		goto a2
	}
	i = 690
	j = aF
	k = 0
	l = e
	goto a
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bW != 0 {
		e = bW
		goto aZ
	}
	H = 689
	I = b
	J = A
	goto g
a0:
	e6 = m.Env.PyObject_GetAttr(m, d, bZ)
	a = m.M
	Q = e6
	goto a1
a2:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		goto J
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	e7 = m.G5
	if e == e7 {
		goto K
	}
	e8 = m.G5
	if Q == e8 {
		goto K
	}
	b3 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[112])))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a0, fa)
	a = m.M
	if ae == 0 {
		goto a3
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		r = ae
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4 + 1
	r = ae
L:
	fe = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[113])))
	ff = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if b8 == 0 {
		goto a4
	}
	fg = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, r, b7)
	a = m.M
	o = fg
a5:
	if o != 0 {
		goto a6
	}
	df = 691
	dg = r
a7:
	dh = df
	aN = dg
	di = 0
a8:
	dj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	ba = dh
	bb = 0
	bc = o
	bd = 0
	be = di
a9:
	if bc == 0 {
		D = ba
		E = bb
		F = bd
		G = be
		goto q
	}
	aj = ba
	ak = bb
	al = bc
	am = bd
	an = be
N:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		D = aj
		E = ak
		F = am
		G = an
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		D = aj
		E = ak
		F = am
		G = an
		goto q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	D = aj
	E = ak
	F = am
	G = an
q:
	if G == 0 {
		V = D
		W = E
		X = F
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dn {
		V = D
		W = E
		X = F
		goto c
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = do
	if do != 0 {
		V = D
		W = E
		X = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	V = D
	W = E
	X = F
c:
	i = V
	j = W
	k = X
	l = e
	goto a
O:
	i = 691
	j = aF
	k = 0
	l = e
	goto a
P:
	df = 692
	dg = x
	goto a7
Q:
	aO = db
	aP = dc
	aQ = e
	aR = de
	aS = dd
	goto ay
d:
	f9 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[107])))
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c3 + 1
ba:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[108])))
	ah = m.Env.PyUnicode_Join(m, gb, b)
	a = m.M
	if ah != 0 {
		goto bb
	}
	db = 704
	dc = C
	dd = u
	de = v
	goto Q
R:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = base.B2i32(aI < cO) & base.B2i32(cO>>1 < aI)
	if cN == 0 {
		goto bc
	}
	fM = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[114])))
	if cP == 0 {
		goto bd
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= cQ {
		a7 = aJ
		goto S
	}
	cS = cQ
	a6 = aJ
be:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cS + 1
	a7 = a6
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fQ+aI<<2))) = a7
T:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
bf:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a8
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	g = m.Env.PyObject_VectorcallMethod(m, fS, c+80, int32(-2147483647), a8)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto U
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
	if cV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if g != 0 {
		goto bg
	}
	i = 698
	j = f
	k = a8
	l = e
	goto a
K:
	fB = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[99])))
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if cC == 0 {
		goto bh
	}
	fD = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, d, cB)
	a = m.M
	T = fD
bi:
	if T != 0 {
		goto bj
	}
	i = 700
	j = aF
	k = 0
	l = e
	goto a
a3:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto bk
	}
	fb = m.G11
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, b5, fc)
	a = m.M
	if fd == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	b6 = Fn5459(m, a0)
	a = m.M
	if b6 == 0 {
		goto O
	}
	r = b6
	goto L
a4:
	fh = m.Env.PyObject_GetAttr(m, r, b7)
	a = m.M
	o = fh
	goto a5
a6:
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto V
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	fi = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[101])))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cc == 0 {
		goto bl
	}
	fk = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, d, cb)
	a = m.M
	x = fk
bm:
	if x != 0 {
		goto bn
	}
	a1 = 0
	aj = 692
	ak = a1
	al = o
	am = a1
	an = a1
	goto N
bl:
	fl = m.Env.PyObject_GetAttr(m, d, cb)
	a = m.M
	x = fl
	goto bm
bn:
	cd = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[111])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[116])))
	fn = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fm, a2, fn)
	a = m.M
	if af == 0 {
		goto bo
	}
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ce {
		s = af
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ce + 1
	s = af
W:
	fr = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[117])))
	fs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if ci == 0 {
		goto bp
	}
	ft = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, s, ch)
	a = m.M
	R = ft
bq:
	if R != 0 {
		goto br
	}
	dh = 692
	aN = x
	di = s
	goto a8
bo:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bs
	}
	fo = m.G11
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cf, fp)
	a = m.M
	if fq == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cg = Fn5459(m, a2)
	a = m.M
	if cg == 0 {
		goto P
	}
	s = cg
	goto W
bp:
	fu = m.Env.PyObject_GetAttr(m, s, ch)
	a = m.M
	R = fu
	goto bq
br:
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = m.G43
	if fv == fw {
		goto bt
	}
	cp = c + 80 | 4
	ag = o
	S = 0
	cq = -2147483645
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = S
	cr = 0
	f = Fn5445(m, ag, cp, cq, cr)
	a = m.M
	if S == cr {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto r
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto Z
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto aa
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	a5 = 0
	if f != 0 {
		goto bv
	}
	i = 691
	j = 0
	k = a5
	l = e
	goto a
bt:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cl + 1
bw:
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cm + 1
bx:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto ab
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	cp = c + 80
	ag = a3
	S = a4
	cq = 4
	goto bu
bv:
	fx = m.G31
	if f == fx {
		goto ac
	}
	fy = m.G30
	if f == fy {
		goto ac
	}
	fz = m.G5
	if f != fz {
		goto by
	}
ac:
	fA = m.G31
	cN = base.B2i32(f == fA)
	goto R
by:
	cA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cA {
		cN = cA
		goto R
	}
	i = 693
	j = f
	k = 0
	l = e
	goto a
bh:
	fE = m.Env.PyObject_GetAttr(m, d, cB)
	a = m.M
	T = fE
	goto bi
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cG = base.B2i32(U < cF) & base.B2i32(cF>>1 < U)
	fF = m.G5
	if T == fF {
		goto bz
	}
	fG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[118])))
	if cG == 0 {
		goto bA
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + 1
	fH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fH+U<<2))) = aG
bC:
	cM = 0
	u = cM
	v = cM
	goto d
bD:
	i = 703
	j = cK
	k = 0
	l = e
	goto a
ae:
	u = cL
	v = 0
	goto d
bz:
	fJ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[106])))
	if cG == 0 {
		goto bE
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cJ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U + 1
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fK+U<<2))) = aH
	goto bC
bA:
	cI = 0
	fI = m.Env.PyList_Append(m, b, aG)
	a = m.M
	if fI != -1 {
		cL = cI
		goto ae
	}
	i = 701
	j = cI
	k = 0
	l = e
	goto a
bE:
	cK = 0
	fL = m.Env.PyList_Append(m, b, aH)
	a = m.M
	if fL == -1 {
		goto bD
	}
	cL = cK
	goto ae
bc:
	fO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[119])))
	if cP == 0 {
		goto bG
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cR < 1073741824 {
		cS = cR
		a6 = aK
		goto be
	}
	a7 = aK
	goto S
bd:
	fN = m.Env.PyList_Append(m, b, aJ)
	a = m.M
	if fN != -1 {
		goto T
	}
	i = 694
	j = f
	k = a5
	l = e
	goto a
bG:
	fP = m.Env.PyList_Append(m, b, aK)
	a = m.M
	if fP != -1 {
		goto T
	}
	i = 696
	j = f
	k = a5
	l = e
	goto a
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fT = m.G17
	if a9 != fT {
		goto bH
	}
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		B = g
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cW + 1
	B = g
af:
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[120])))
	t = m.Env.PyUnicode_Concat(m, f6, B)
	a = m.M
	if t != 0 {
		goto bI
	}
	db = 699
	dc = B
	dd = f
	de = g
	goto Q
bH:
	fU = m.G36
	if a9 != fU {
		goto bJ
	}
	fV = m.G36
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+44))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aL = fX
ag:
	if aL != 0 {
		B = aL
		goto af
	}
	V = 699
	W = f
	X = g
	goto c
bJ:
	fY = m.G35
	if a9 == fY {
		fZ = m.G35
		f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+44))
		f1 = m.T0[f0].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aL = f1
		goto ag
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[102])))
	f4 = m.Env.PyObject_Format(m, g, f3)
	a = m.M
	aL = f4
	goto ag
bI:
	cX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cZ <= aM {
		goto ai
	}
	if aM <= cZ>>1 {
		goto ai
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c0 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM + 1
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(f7+aM<<2))) = t
bL:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		u = f
		v = g
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		u = f
		v = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = f
	v = g
	goto d
ai:
	f8 = m.Env.PyList_Append(m, b, t)
	a = m.M
	if f8 != -1 {
		goto bL
	}
	aj = 699
	ak = f
	al = t
	am = g
	an = 0
	goto N
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ah
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = C
	ai = m.Env.PyObject_VectorcallMethod(m, gd, c+80, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c6 {
		goto ak
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c7
	if c7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	if ai == 0 {
		V = 704
		W = u
		X = v
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ge = m.G17
	if c8 == ge {
		Z = b
		aa = u
		ab = v
		ac = e
		ad = ai
		goto m
	}
	c9 = m.G5
	if ai == c9 {
		Z = b
		aa = u
		ab = v
		ac = e
		ad = c9
		goto m
	}
	da = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 24846
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gf
	gg = m.G10
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, da+24481, c)
	a = m.M
	ba = 704
	bb = u
	bc = ai
	bd = v
	be = 0
	goto a9
av:
	dy = dw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	Y = 0
	if dy != 0 {
		aT = H
		ap = I
		aq = Y
		ar = Y
		as = Y
		goto k
	}
	dz = H
	dA = I
	dB = J
	dC = Y
	dD = Y
	dE = Y
	goto w
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fT, b, cs, ct, bj, bk, cu, bl, cv, bm, cw, bn, fU, fV, cx int32
	var au, cy, av, fW, bo, fX, aw, cz, bp, bq, cA, br, cB, ax, cC, ag int32
	var fY, cD, cE, fZ, f0, f1, f, ah, g, t, c, cF, f2, f3, cG, cH int32
	var cI, cJ, cK, ay, bs, f4, cL, k, bt, az, w, l, f5, f6, cM, f7 int32
	var bu, cN, bv, cO, cP, bw, bx, cQ, cR, f8, f9, ga, cS, cT, cU, cV int32
	var x, gb, by, E, gc, cW, bz, cX, bA, cY, gd, aA, h, i, bB, ge int32
	var gf, u, cZ, c0, c1, c2, gg, c3, gh, gi, gj, aB, aC, c4, c5, aD int32
	var c6, c7, c8, c9, da, db, dc, dd, ai, gk, F, y, gl, de, gm, gn int32
	var gp, gq, gr, bC, df, dg, bD, gs, dh, bE, di, gt, gu, bF, gv, aE int32
	var dj, aF, dk, dl, dm, aG, dn, do, dp, dq, dr, ds, dt, du, aH, bG int32
	var gw, dv, aI, dw, dx, dy, dz, dA, dB, dC, dD, dE, aj, gx, gy, dF int32
	var dG, gz, gA, j, dH, gB, gC, dI, dJ, dK, aJ, ak, gD, dL, dM, gE int32
	var bH, aK, aL, aM, dN, aN, e, al, dO, o, G, p, gF, gG, dP, gH int32
	var bI, dQ, bJ, dR, bK, dS, bL, dT, dU, gI, gJ, gK, dV, dW, dX, dY int32
	var dZ, d, d0, d1, gL, gM, d2, d3, aO, d4, gN, d5, bM, d6, d7, am int32
	var gO, gP, gQ, gR, bN, d8, d9, ea, gS, gT, gU, aP, eb, bO, ec, bP int32
	var ed, ee, an, ao, ef, eg, aQ, n, eh, ei, gV, bQ, z, ap, ej, gW int32
	var gX, ek, el, em, en, eo, r, s, ep, eq, er, es, gY, gZ, et, eu int32
	var ev, g0, bR, aR, ew, N, ex, ey, ez, eA, eB, eC, O, v, P, eD int32
	var eE, eF, eG, eH, eI, g1, eJ, eK, g2, g3, g4, Q, R, S, bS, bT int32
	var bU, bV, bW, bX, T, eL, eM, eN, g5, g6, aq, ar, eO, eP, bY, bZ int32
	var eQ, eR, A, H, aS, aT, eS, I, eT, eU, eV, eW, g7, b0, g8, g9 int32
	var eX, eY, eZ, aU, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, fb, ce, aV, cf int32
	var cg, ch, ci, cj, ck, cl, fc, fd, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, fe, ff, U, V, W, J, X, Y, Z, K, L, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var aa, ab, ac, ad, ae, af, fz, cm, a6, cn, co, cp, ha, cq, a7, a8 int32
	var cr, a9, ba, fA, B, q, C, D, fB, fC, fD, fE, bb, fF, fG, bc int32
	var fH, fI, bd, fJ, fK, fL, be, hb, hc, hd, bf, fM, fN, bg, fO, fP int32
	var bh, fQ, fR, fS, as, at int32
	var he, hf int64
	_, _, _, _, _, _ = fY, f1, gR, gU, g4, hd
	bi = 0
	fT = m.G0
	b = fT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cs = m.G1
	he = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bi {
		goto T
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto p
	}
	if bj == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 66114
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 24710
	fY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cD = ag + 5792
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	if l2 < 2 {
		goto aM
	}
	cE = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	fZ = m.G10
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ag+98279, b)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bg == 0 {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	fS = m.G1
	Fn7225(m, fS+66109, 180, fS+772)
	a = m.M
	as = b
	at = 0
e:
	m.G0 = as + 144
	return at
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf == 0 {
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fM {
		goto d
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fN
	if fN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 66114
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 24710
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, be+98279, b+80)
	a = m.M
	goto p
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	t = 0
	c = m.Env.PyList_New(m, t)
	a = m.M
	if c != 0 {
		goto aO
	}
	e3 = 0
	e4 = 181
aP:
	e5 = 0
	aa = e5
	ab = e3
	ac = e5
	ad = b
	ae = t
	af = e4
c:
	fz = m.G1
	Fn7225(m, fz+66109, af, fz+772)
	a = m.M
	cm = aa
	a6 = ab
	cn = ac
	co = ad
	cp = ae
aQ:
	if a6 != 0 {
		goto aR
	}
	B = cm
	q = co
	C = cp
	D = cn
f:
	if D == 0 {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	if fC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if bb == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if bc == 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		goto v
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if bd == 0 {
		as = q
		at = C
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		as = q
		at = C
		goto e
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		as = q
		at = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	as = q
	at = C
	goto e
T:
	switch l2 + -2 {
	case 0:
		bp = bi
		goto Y
	case 1:
		goto aS
	default:
		goto aJ
	}
U:
	bn = 0
	fU = m.G1
	fV = Fn7273(m, l3, l1+l2<<2, b+112, bn, b+128, l2, bj, fU+66114, bn)
	a = m.M
	if fV < bn {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cx != 0 {
		av = cx
		goto aT
	}
	au = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cy + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = au
aT:
	if 1 < uint32(l2) {
		f = av
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fW == 0 {
		fL = l2
		goto X
	}
	bo = l2 + 1
	if bo == 2 {
		f = av
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b+128+bo<<2)))
	if fX == 0 {
		fL = bo
		goto X
	}
	f = av
	goto b
V:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	goto U
W:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cv {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	goto V
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	goto W
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	if bp != 0 {
		f = bp
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	f = ax
	goto b
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	bp = aw
	goto Y
aK:
	cD = ag + 6863
	goto aL
aM:
	cE = 2
	goto aN
Z:
	if 1073741823 < cq {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	fA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fA
	if fA != 0 {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	B = a7
	q = a8
	C = a9
	D = ba
	goto f
aa:
	aa = fw
	ab = ft
	ac = fu
	ad = fv
	ae = fx
	af = fy
	goto c
ab:
	ft = Z
	fu = U
	fv = V
	fw = W
	fx = X
	fy = Y
	goto aa
ac:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	ft = fm
	fu = fn
	fv = fo
	fw = fp
	fx = fr
	fy = fs
	goto aa
g:
	if K == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if J == 0 {
		goto ab
	}
	fk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	if fl != 0 {
		aa = W
		ab = Z
		ac = U
		ad = V
		ae = X
		af = Y
		goto c
	}
	fm = Z
	fn = U
	fo = V
	fp = W
	fq = J
	fr = X
	fs = Y
	goto ac
ad:
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	U = aX
	V = aY
	W = aZ
	J = a0
	X = a1
	Y = a2
	Z = a3
	K = a4
	L = a5
	goto g
ae:
	fc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fc {
		goto af
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fd
	if fd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	if ce == 0 {
		U = cf
		V = b
		W = cg
		J = ch
		X = t
		Y = ci
		Z = cj
		K = ck
		L = cl
		goto g
	}
	aW = ce
	aX = cf
	aY = b
	aZ = cg
	a0 = ch
	a1 = t
	a2 = ci
	a3 = cj
	a4 = ck
	a5 = cl
	goto ad
y:
	fb = 0
	ce = b7
	aV = b8
	cf = b9
	cg = ca
	ch = fb
	ci = cb
	cj = cc
	ck = cd
	cl = fb
	goto ae
z:
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
	cd = 0
	goto y
ag:
	fa = 0
	b1 = e7
	b2 = c
	b3 = fa
	b4 = fa
	b5 = e8
	b6 = e9
	goto z
A:
	e6 = 0
	b7 = k
	b8 = c
	b9 = e6
	ca = e6
	cb = 181
	cc = 0
	cd = e0
	goto y
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G20
	if cF == f2 {
		goto a2
	}
	f3 = m.G21
	if cF != f3 {
		goto a3
	}
a2:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		k = g
		bt = cG
		az = cG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
	cI = 0
	k = g
	bt = cI
	az = cI
ah:
	w = bt
	l = 0
ai:
	if az != 0 {
		goto a4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f6 = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != f6 {
		goto a5
	}
	if cM <= w {
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(f7+w<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cN < 1073741824 {
		cP = cN
		bw = bu
		goto aj
	}
	bx = bu
ak:
	bX = w + 1
	T = bx
a6:
	if l == 0 {
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto B
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eN + 1
a7:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g6 = m.G43
	if g5 == g6 {
		goto a8
	}
	A = 0
	H = f
	aS = -2147483646
	aT = b + 116
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eS = 0
	I = Fn7227(m, H, aT, aS, eS)
	a = m.M
	if A == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto al
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	if I == 0 {
		eZ = T
		goto am
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g7 <= b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g8+b0<<2))) = I
	w = bX
	l = T
	goto ai
a3:
	cJ = 181
	cK = 0
	ay = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ay == 0 {
		bs = 0
		b1 = bs
		b2 = c
		b3 = bs
		b4 = bs
		b5 = cJ
		b6 = cK
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	if cL == 0 {
		e7 = ay
		e8 = cJ
		e9 = cK
		goto ag
	}
	k = ay
	bt = -1
	az = cL
	goto ah
an:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto A
am:
	aU = eZ
	e0 = 0
	goto an
i:
	cm = da
	a6 = c
	cn = 0
	co = b
	cp = aB
	goto aQ
E:
	b1 = bS
	b2 = bV
	b3 = bT
	b4 = bU
	b5 = bW
	b6 = c
	goto z
a:
	b7 = Q
	b8 = e
	b9 = p
	ca = o
	cb = R
	cc = c
	cd = S
	goto y
ao:
	eG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	eI = 0
	g1 = Fn7295(m)
	a = m.M
	if g1 != 0 {
		Q = eI
		R = aQ
		S = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	eJ = m.G1
	if z != 0 {
		goto ba
	}
	eK = 24710
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	g2 = m.G25
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eJ+49421, b+64)
	a = m.M
	Q = eI
	R = aQ
	S = z
	goto a
bc:
	e7 = k
	e8 = 181
	e9 = c3
	goto ag
j:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+88))
	gk = m.G54
	if ai == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gk)))
	if F != y {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = 0
	aF = ai
be:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aA
	if aG == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto H
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dt = b + 116
	du = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[123])))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[124])))
	if bG != gw {
		goto bf
	}
	dF = 24
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	if dG == 0 {
		goto aq
	}
	gz = m.T0[dG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, dt, -2147483646, 0)
	a = m.M
	j = gz
bh:
	if j != 0 {
		goto bi
	}
	e3 = c
	e4 = 188
	goto aP
J:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		goto bj
	}
	if 1073741823 < aC {
		goto ar
	}
	c4 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aA
	if aD == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	da = 0
	if i == da {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
as:
	if c0 == 0 {
		goto at
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if gh == 0 {
		goto at
	}
	gi = Fn7282(m, ah, u)
	a = m.M
	aB = gi
	goto J
bk:
	c3 = 0
	if l == c3 {
		goto bc
	}
	eZ = l
	goto am
h:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if l == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = gb
bl:
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	if E == 0 {
		goto bm
	}
	gc = m.G5
	if E != gc {
		goto bn
	}
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cW != 0 {
		by = cW
		goto bl
	}
	bz = 0
	aA = bz
	h = bz
	i = bz
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[125])))
	u = Fn7227(m, gf, b+116, -2147483647, bB)
	a = m.M
	if u == bB {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	if c1 == 0 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 == 0 {
		goto as
	}
	gg = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, ah, u)
	a = m.M
	aB = gg
	goto J
a4:
	cQ = m.T0[az].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cQ != 0 {
		bX = w
		T = cQ
		goto a6
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto h
	}
	f8 = m.G22
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn7289(m, cR, f9)
	a = m.M
	if ga == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP + 1
	bx = bw
	goto ak
a5:
	if cM <= w {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+16+w<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		bx = bv
		goto ak
	}
	cP = cO
	bw = bv
	goto aj
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bp:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY + 1
bq:
	gd = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aA = E
	h = bA
	i = gd
	goto bo
at:
	gj = Fn7283(m, ah, u)
	a = m.M
	aB = gj
	goto J
bj:
	if 1073741823 < aC {
		goto j
	}
	dd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto j
aq:
	gA = m.Env.PyObject_VectorcallDict(m, aH, dt, int32(-2147483646), int32(0))
	a = m.M
	j = gA
	goto bh
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+85)))
	if gx&8 == 0 {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	dF = gy
	goto bg
k:
	dv = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aA
	if aI == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dA = 185
	dB = 0
	if i != 0 {
		goto br
	}
	aa = 0
	ab = c
	ac = dB
	ad = b
	ae = t
	af = dA
	goto c
bd:
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if de&67108864 == 0 {
		goto bs
	}
	gm = Fn7293(m, F, y)
	a = m.M
	bF = gm
av:
	if bF == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aE = gv
aw:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = dj
	if aE == dj {
		goto F
	}
	aF = aE
	goto be
bs:
	gn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto l
	}
	if -1 < de {
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if gq&1073741824 == 0 {
		goto l
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if gr&64 == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if bC == 0 {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if df < 1 {
		goto k
	}
	dg = df
	bD = bC + 16
bu:
	gs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gs == y {
		aE = ai
		goto aw
	}
	dh = dg + -1
	if dh == 0 {
		goto k
	}
	dg = dh
	bD = bD + 4
	goto bu
l:
	gu = m.Env.PyErr_GivenExceptionMatches(m, F, y)
	a = m.M
	bF = gu
	goto av
bt:
	bE = F
bv:
	if bE == 0 {
		goto bw
	}
	di = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if di != y {
		bE = di
		goto bv
	}
	aE = ai
	goto aw
bw:
	gt = m.G14
	bF = base.B2i32(y == gt)
	goto av
br:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dC <= 1073741823) {
		aa = 0
		ab = c
		ac = dB
		ad = b
		ae = t
		af = dA
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	dE = 185
	aj = 0
	if dD == aj {
		fm = c
		fn = aj
		fo = b
		fp = aj
		fq = i
		fr = t
		fs = dE
		goto ac
	}
	aa = aj
	ab = c
	ac = aj
	ad = b
	ae = t
	af = dE
	goto c
bi:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G20
	if dH == gB {
		goto bx
	}
	gC = m.G21
	if dH != gC {
		goto by
	}
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI <= 1073741823 {
		goto bz
	}
	aN = 0
	e = j
	al = 0
P:
	dO = 0
	o = dO
	G = aN
	p = dO
bA:
	if al != 0 {
		goto bB
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF != gG {
		goto bC
	}
	if dP <= G {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(gH+G<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dQ < 1073741824 {
		bK = bI
		dS = dQ
		goto ax
	}
	bL = bI
ay:
	d = bL
	d0 = G + 1
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = m.G21
	if d1 == gL {
		goto bE
	}
	gM = m.G20
	if d1 != gM {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d2 != 2 {
		am = d2
		goto az
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		d5 = d3
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = gN
bG:
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if d6 <= 1073741823 {
		bP = bM
		ed = aO
		ee = d6
		goto aA
	}
	an = bM
	ao = aO
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		r = an
		s = ao
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg == 0 {
		em = d
		en = an
		eo = ao
		goto aC
	}
	r = an
	s = ao
n:
	if p == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if s == r {
		o = r
		G = d0
		p = s
		goto bA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G21
	if gY != gZ {
		goto bH
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if et <= 1073741823 {
		goto bI
	}
	N = c
S:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		O = r
		v = N
		P = s
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		O = r
		v = N
		P = s
		goto o
	}
	ez = r
	eA = e
	eB = N
	eC = s
bJ:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	O = ez
	v = eB
	P = eC
o:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if eD <= 1073741823 {
		goto bK
	}
	B = O
	q = b
	C = v
	D = P
	goto f
aD:
	if 1073741823 < bH {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	dN = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aN = aK
	e = aL
	al = aM
	goto P
by:
	aJ = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aJ != 0 {
		goto bL
	}
	ak = 0
	aW = j
	aX = ak
	aY = b
	aZ = ak
	a0 = ak
	a1 = t
	a2 = 188
	a3 = c
	a4 = ak
	a5 = ak
	goto ad
bz:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	dK = 0
	bH = dJ
	aK = dK
	aL = j
	aM = dK
	goto aD
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if dL == 0 {
		dM = 0
		bS = j
		bT = dM
		bU = dM
		bV = aJ
		bW = 188
		goto E
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = gE
	aK = -1
	aL = aJ
	aM = dL
	goto aD
m:
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY <= 1073741823 {
		goto bN
	}
	O = o
	v = g
	P = p
	goto o
bB:
	dT = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dT != 0 {
		d = dT
		d0 = G
		goto bD
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto m
	}
	gI = m.G22
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn7289(m, dU, gJ)
	a = m.M
	if gK != 0 {
		goto bO
	}
	bS = 0
	bT = p
	bU = o
	bV = e
	bW = 188
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dS + 1
	bL = bK
	goto ay
bC:
	if dP <= G {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16+G<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dR {
		bL = bJ
		goto ay
	}
	bK = bJ
	dS = dR
	goto ax
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bN:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		O = o
		v = g
		P = p
		goto o
	}
	ez = o
	eA = c
	eB = g
	eC = p
	goto bJ
aC:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	r = en
	s = eo
	goto n
bF:
	aQ = 188
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto bP
	}
	Q = d
	R = aQ
	S = 0
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(bP))) = ee + 1
	an = bP
	ao = ed
	goto aB
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= ec {
		an = bO
		ao = aP
		goto aB
	}
	bP = bO
	ed = aP
	ee = ec
	goto aA
az:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gO = m.G1
	gP = m.G25
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+98363, b+32)
	a = m.M
	Q = d
	R = 188
	S = 0
	goto a
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d7 == 2 {
		goto bQ
	}
	am = d7
	goto az
bS:
	bN = 0
	d8 = 188
	if am < bN {
		Q = d
		R = d8
		S = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	d9 = m.G1
	if am == 1 {
		goto bT
	}
	ea = 24710
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9 + ea
	gS = m.G25
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, d9+49421, b+48)
	a = m.M
	Q = d
	R = d8
	S = bN
	goto a
bT:
	ea = 98896
	goto bU
bP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	z = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if z == 0 {
		eF = 0
		goto ao
	}
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		eF = 1
		goto ao
	}
	ej = 0
	gW = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gX = Fn7294(m, gW)
	a = m.M
	if !(ej <= gX) {
		ce = ej
		aV = e
		cf = p
		cg = o
		ch = ap
		ci = aQ
		cj = c
		ck = z
		cl = n
		goto ae
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		r = ap
		s = z
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		r = ap
		s = z
		goto n
	}
	em = n
	en = ap
	eo = z
	goto aC
aG:
	if 1073741823 < bR {
		N = aR
		goto S
	}
	ew = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		N = aR
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aR
	goto S
bH:
	ev = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ev != 0 {
		goto bV
	}
	bS = 0
	bT = s
	bU = r
	bV = e
	bW = 190
	goto E
bI:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	bR = eu
	aR = c
	goto aG
bV:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = g0
	aR = ev
	goto aG
bK:
	eE = eD + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	cq = eE
	a7 = O
	a8 = b
	cr = v
	a9 = v
	ba = P
	goto Z
ba:
	eK = 98896
	goto bb
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eO + 1
bW:
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
bX:
	bY = 3
	bZ = b + 112
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = ar
	H = aq
	aS = bY
	aT = bZ
	goto C
a9:
	g9 = m.Env.PyList_Append(m, c, I)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aH:
	if g9 == 0 {
		w = bX
		l = T
		goto ai
	}
	aU = T
	e0 = I
	goto an
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = ha
	a7 = cm
	a8 = co
	cr = a6
	a9 = cp
	ba = cn
	goto Z
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, eT, b, bK, aB, bL, a8, bM, a9, bN, ba, bO, bb, eU, eV, bc int32
	var bP, bd, bQ, be, bR, aC, eW, eX, eY, bf, eZ, e0, bS, bT, bg, bh int32
	var e1, bi, bj, af, ag, e2, e3, e4, e5, bU, e6, e7, e, bV, e8, e9 int32
	var bW, bk, fa, bX, fb, fc, p, fd, am, bY, fe, ff, bZ, b0, b1, fg int32
	var aD, fh, b2, fi, b3, b4, aE, fj, bl, aF, aG, aH, b5, aI, d, an int32
	var fk, ao, l, h, i, f, g, Q, c, fl, fm, b6, fn, bm, b7, bn int32
	var b8, b9, bo, bp, ca, cb, fo, fp, fq, cc, cd, ce, fr, cf, fs, cg int32
	var ft, fu, R, bq, fv, ch, ci, cj, fw, ck, fx, cl, fy, fz, x, cm int32
	var cn, co, cp, fA, fB, fC, fD, fE, fF, fG, ah, cq, cr, cs, ct, fH int32
	var fI, ap, cu, cv, cw, j, cx, cy, cz, fJ, cA, fK, cB, fL, fM, S int32
	var ai, cC, cD, cE, fN, cF, fO, cG, fP, fQ, y, cH, cI, cJ, cK, fR int32
	var fS, fT, fU, aJ, cL, cM, cN, cO, fV, cP, fW, cQ, fX, fY, k, cR int32
	var cS, cT, aK, fZ, f0, cU, cV, o, cW, cX, f1, f2, f3, f4, cY, cZ int32
	var c0, P, c1, c2, f5, f6, aL, c3, c4, c5, n, c6, c7, f7, c8, f8 int32
	var c9, f9, da, ga, aj, gb, db, gc, dc, gd, ge, T, dd, de, df, dg int32
	var dh, gf, aM, gg, aN, gh, gi, z, br, di, dj, dk, dl, dm, gj, gk int32
	var gl, gm, aq, dn, do, dp, dq, gn, gp, U, dr, ds, dt, du, dv, dw int32
	var gq, dx, gr, dy, gs, gt, A, dz, dA, dB, dC, dD, dE, gu, gv, gw int32
	var gx, aO, dF, dG, dH, dI, gy, dJ, gz, dK, gA, gB, B, dL, dM, dN int32
	var gC, dO, gD, dP, gE, gF, V, dQ, dR, dS, dT, dU, gG, dV, gH, dW int32
	var gI, gJ, C, bs, dX, dY, dZ, d0, d1, gK, gL, gM, gN, aP, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, aQ, aR, eb, ec, D, E, F, G, bt int32
	var bu, bv, bw, bx, by, ak, ar, as, at, au, av, aw, ax, ay, ed, ee int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, W, X, Y, Z, aa, ab, ac, ad, ae, al, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, q, r, s, t, u int32
	var v, w, et, H, I, J, K, L, N, O, eu, ev, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, a1, eG, eH, a2, eI, eJ, a3, eK, eL, az int32
	var a4, gO, gP, gQ, a5, eM, eN, a6, eO, eP, a7, eQ, eR, eS, aA int32
	var gR, gS int64
	_, _ = eY, gQ
	bJ = 0
	eT = m.G0
	b = eT - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bK = m.G1
	gR = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gS
	if l3 == bJ {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < 0 {
		goto f
	}
	if aB == 0 {
		goto J
	}
	bL = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 33746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 24710
	eW = m.G10
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, aC+98279, b)
	a = m.M
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto m
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eO {
		goto m
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eP
	if eP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == 0 {
		goto n
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto n
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	eS = m.G1
	Fn8843(m, eS+33710, 40, eS+1735)
	a = m.M
	aA = 0
h:
	m.G0 = b + 96
	return aA
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == 0 {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eM {
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eN
	if eN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 33746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4 + 24710
	gO = m.G10
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, a4+98279, b+32)
	a = m.M
	goto f
ax:
	az = ag + 2
	goto c
ay:
	az = ag + 3
	goto c
az:
	az = l2 + bh
	goto c
i:
	e6 = m.G5
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bV {
		goto aA
	}
	e8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e8))) = bV + 1
aA:
	e9 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[128])))
	bk = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bX == 0 {
		goto aB
	}
	fb = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, bk, bW)
	a = m.M
	p = fb
aC:
	fd = m.G5
	if p != 0 {
		goto aD
	}
	am = 0
	q = fd
	r = 42
	s = am
	t = am
	u = am
	v = am
	w = am
a:
	et = m.G1
	Fn8843(m, et+33710, r, et+1735)
	a = m.M
	H = q
	I = 0
	J = s
	K = t
	L = u
	N = v
	O = w
d:
	if H == 0 {
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto o
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ew {
		goto p
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ex
	if ex != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ey {
		goto q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ez
	if ez != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto r
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eC {
		goto s
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eD
	if eD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if J == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eE {
		goto t
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eF
	if eF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 == 0 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		goto u
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eH
	if eH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a2 == 0 {
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eI {
		goto v
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eJ
	if eJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a3 == 0 {
		aA = I
		goto h
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eK {
		aA = I
		goto h
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eL
	if eL != 0 {
		aA = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	aA = I
	goto h
M:
	bS = 3
	bT = l2 & bS
	if bT == bS {
		bj = l2
		goto aE
	}
	bg = b + 80 + l2<<2
	bh = 0
aF:
	e1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if e1 == 0 {
		goto az
	}
	bi = bh + 1
	if bT^bi != 3 {
		bg = bg + 4
		bh = bi
		goto aF
	}
	bj = l2 + bi
aE:
	if uint32(l2) < 3 {
		goto i
	}
	af = b + 80 + bj<<2
	ag = bj
aG:
	e2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if e2 == 0 {
		az = ag
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if e3 != 0 {
		goto aH
	}
	az = ag + 1
	goto c
au:
	bf = 0
	eZ = m.G1
	e0 = Fn8889(m, l3, bL, b+64, bf, b+80, l2, aB, eZ+33746, bf)
	a = m.M
	if e0 < bf {
		goto f
	}
	goto M
J:
	if l2 != 3 {
		goto aw
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bP {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bP + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bR {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bR + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be
	goto i
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bO {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bO + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = 0
	eU = m.G1
	eV = Fn8889(m, l3, bL, b+64, bb, b+80, l2, aB, eU+33746, bb)
	a = m.M
	if eV < bb {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto M
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	goto K
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	goto L
aH:
	e4 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	if e4 == 0 {
		goto ax
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if e5 == 0 {
		goto ay
	}
	bU = ag + 4
	if bU != 3 {
		af = af + 16
		ag = bU
		goto aG
	}
	goto i
aB:
	fc = m.Env.PyObject_GetAttr(m, bk, bW)
	a = m.M
	p = fc
	goto aC
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fe = m.G20
	if bY == fe {
		goto aO
	}
	ff = m.G21
	if bY != ff {
		goto aP
	}
aO:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if bZ <= 1073741823 {
		goto aQ
	}
	aI = 0
	d = p
	an = 0
w:
	fk = m.G5
	ao = 0
	l = ao
	h = ao
	i = ao
	f = ao
	g = fk
	Q = aI
	c = ao
aR:
	if an != 0 {
		goto aS
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = m.G20
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fl != fm {
		goto aT
	}
	if b6 <= Q {
		goto j
	}
	fn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(fn+Q<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if b7 < 1073741824 {
		b9 = b7
		bo = bm
		goto N
	}
	bp = bm
O:
	j = bp
	cx = Q + 1
aU:
	if l == 0 {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cz
	if cz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	fJ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[129])))
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cB == 0 {
		goto aV
	}
	fL = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, e, cA)
	a = m.M
	S = fL
aW:
	ai = 0
	if S != 0 {
		goto aX
	}
	aS = ai
	aT = j
	aU = g
	aV = 43
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
y:
	bz = 0
	bA = aS
	bB = aT
	bC = aU
	bD = aV
	bE = aW
	bF = aX
	bG = aY
	bH = aZ
	bI = a0
P:
	W = bz
	X = bA
	Y = bC
	Z = bD
	aa = bE
	ab = bF
	ac = bG
	ad = bH
	ae = bB
	al = bI
z:
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto Q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	if W == 0 {
		goto A
	}
	eh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eh {
		goto A
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ei
	if ei != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	if X == 0 {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		q = Y
		r = Z
		s = aa
		t = ab
		u = ac
		v = ad
		w = ae
		goto a
	}
	el = X
	em = Y
	en = Z
	eo = aa
	ep = ab
	eq = ac
	er = ad
	es = ae
aY:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	q = em
	r = en
	s = eo
	t = ep
	u = eq
	v = er
	w = es
	goto a
k:
	ed = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	if ay != 0 {
		goto aZ
	}
	q = as
	r = at
	s = au
	t = av
	u = aw
	v = ax
	w = ar
	goto a
S:
	if 1073741823 < bl {
		aI = aF
		d = aG
		an = aH
		goto w
	}
	b5 = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		aI = aF
		d = aG
		an = aH
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aI = aF
	d = aG
	an = aH
	goto w
aP:
	fg = m.G5
	aD = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aD != 0 {
		goto a0
	}
	b3 = fg
	b4 = 0
a1:
	aE = 0
	ak = p
	ar = aE
	as = b3
	at = 42
	au = 0
	av = aE
	aw = aE
	ax = aE
	ay = b4
	goto k
aQ:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	b1 = 0
	bl = b0
	aF = b1
	aG = p
	aH = b1
	goto S
a2:
	fj = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = fj
	aF = -1
	aG = aD
	aH = b2
	goto S
a0:
	fh = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	fi = m.G5
	if b2 != 0 {
		goto a2
	}
	b3 = fi
	b4 = aD
	goto a1
B:
	H = g
	I = aJ
	J = c
	K = f
	L = h
	N = i
	O = j
	goto d
C:
	bz = bt
	bA = bu
	bB = j
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = o
	bH = k
	bI = d
	goto P
b:
	bt = D
	bu = E
	bv = aj
	bw = F
	bx = G
	by = n
	goto C
T:
	D = 0
	E = eb
	F = ec
	G = c
	goto b
l:
	H = aj
	I = aQ
	J = aR
	K = n
	L = o
	N = k
	O = j
	goto d
U:
	aQ = aq
	aR = c
	goto l
D:
	aQ = aO
	aR = c
	goto l
V:
	D = 0
	E = d9
	F = ea
	G = B
	goto b
W:
	D = d6
	E = d7
	F = d8
	G = B
	goto b
a3:
	gG = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[129])))
	gH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dW == 0 {
		goto a4
	}
	gI = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, e, dV)
	a = m.M
	C = gI
a5:
	bs = 0
	dX = 56
	if C == bs {
		d9 = bs
		ea = dX
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+52))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY)+56))
	if d0 == 0 {
		goto X
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if d1 == 0 {
		goto X
	}
	gK = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, C, B)
	a = m.M
	aP = gK
Y:
	if aP == 0 {
		d6 = C
		d7 = bs
		d8 = dX
		goto W
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		goto aa
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	aQ = aP
	aR = B
	goto l
j:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto ab
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fr = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[129])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cg == 0 {
		goto a6
	}
	ft = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	R = ft
a7:
	if R != 0 {
		goto a8
	}
	q = g
	r = 57
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
aS:
	ca = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ca != 0 {
		j = ca
		cx = Q
		goto aU
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto j
	}
	fo = m.G22
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = Fn8910(m, cb, fp)
	a = m.M
	if fq != 0 {
		goto a9
	}
	cc = 0
	W = cc
	X = cc
	Y = g
	Z = 42
	aa = c
	ab = f
	ac = h
	ad = i
	ae = l
	al = d
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
	bp = bo
	goto O
aT:
	if b6 <= Q {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d+16+Q<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b8 {
		bp = bn
		goto O
	}
	b9 = b8
	bo = bn
	goto N
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a6:
	fu = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	R = fu
	goto a7
a8:
	bq = 0
	fv = m.G5
	ch = m.Env.PySequence_Contains(m, R, fv)
	a = m.M
	if !(bq <= ch) {
		W = 0
		X = bq
		Y = g
		Z = 57
		aa = c
		ab = f
		ac = h
		ad = i
		ae = l
		al = R
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	if ch != 1 {
		goto ba
	}
	fw = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[129])))
	fx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cl == 0 {
		goto bb
	}
	fy = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, e, ck)
	a = m.M
	x = fy
bc:
	if x != 0 {
		goto bd
	}
	q = g
	r = 58
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = 59
	fH = m.G54
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	ap = Fn8842(m, fI, b+68, -2147483647)
	a = m.M
	if ap == cs {
		q = g
		r = ct
		s = c
		t = f
		u = h
		v = i
		w = l
		goto a
	}
	Fn8899(m, ap, 0)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		q = g
		r = ct
		s = c
		t = f
		u = h
		v = i
		w = l
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	cw = 59
	if cv == 0 {
		el = ap
		em = g
		en = cw
		eo = c
		ep = f
		eq = h
		er = i
		es = l
		goto aY
	}
	q = g
	r = cw
	s = c
	t = f
	u = h
	v = i
	w = l
	goto a
bb:
	fz = m.Env.PyObject_GetAttr(m, e, ck)
	a = m.M
	x = fz
	goto bc
bd:
	cm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+52))
	co = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if co == 0 {
		goto ad
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto ad
	}
	fA = m.G5
	fB = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, x, fA)
	a = m.M
	ah = fB
ae:
	if ah != 0 {
		goto be
	}
	W = 0
	X = bq
	Y = g
	Z = 58
	aa = c
	ab = f
	ac = h
	ad = i
	ae = l
	al = x
	goto z
ad:
	if cn == 0 {
		goto bf
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if fC != 0 {
		fD = m.G5
		fE = Fn8897(m, x, fD)
		a = m.M
		ah = fE
		goto ae
	}
bf:
	fF = m.G5
	fG = Fn8898(m, x, fF)
	a = m.M
	ah = fG
	goto ae
be:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(cq <= 1073741823) {
		H = g
		I = ah
		J = c
		K = f
		L = h
		N = i
		O = l
		goto d
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		H = g
		I = ah
		J = c
		K = f
		L = h
		N = i
		O = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	H = g
	I = ah
	J = c
	K = f
	L = h
	N = i
	O = l
	goto d
aV:
	fM = m.Env.PyObject_GetAttr(m, e, cA)
	a = m.M
	S = fM
	goto aW
aX:
	cC = m.Env.PySequence_Contains(m, S, j)
	a = m.M
	if !(0 <= cC) {
		ak = S
		ar = j
		as = g
		at = 43
		au = c
		av = f
		aw = h
		ax = i
		ay = d
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
af:
	if cC != 1 {
		goto bg
	}
	fN = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[129])))
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cG == 0 {
		goto bh
	}
	fP = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, e, cF)
	a = m.M
	y = fP
bi:
	if y != 0 {
		goto bj
	}
	aS = ai
	aT = j
	aU = g
	aV = 44
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
	goto y
bg:
	fV = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[130])))
	fW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cQ == 0 {
		goto bk
	}
	fX = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, j, cP)
	a = m.M
	k = fX
bl:
	if k != 0 {
		goto bm
	}
	aS = ai
	aT = j
	aU = g
	aV = 45
	aW = c
	aX = f
	aY = h
	aZ = i
	a0 = d
	goto y
bh:
	fQ = m.Env.PyObject_GetAttr(m, e, cF)
	a = m.M
	y = fQ
	goto bi
bj:
	cH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(cH)+56))
	if cJ == 0 {
		goto ag
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if cK == 0 {
		goto ag
	}
	fR = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, y, j)
	a = m.M
	aJ = fR
ah:
	if aJ != 0 {
		goto bn
	}
	ak = y
	ar = j
	as = g
	at = 44
	au = c
	av = f
	aw = h
	ax = i
	ay = d
	goto k
ag:
	if cI == 0 {
		goto bo
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if fS != 0 {
		fT = Fn8897(m, y, j)
		a = m.M
		aJ = fT
		goto ah
	}
bo:
	fU = Fn8898(m, y, j)
	a = m.M
	aJ = fU
	goto ah
bn:
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto B
bk:
	fY = m.Env.PyObject_GetAttr(m, j, cP)
	a = m.M
	k = fY
	goto bl
bm:
	if i == 0 {
		goto E
	}
	cR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	cT = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[131])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[132])))
	f0 = m.Env.PyObject_GetOptionalAttr(m, j, fZ, b+64)
	a = m.M
	if f0 != 0 {
		goto bp
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cU {
		o = aK
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cU + 1
	o = aK
aj:
	if h == 0 {
		goto F
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	f1 = m.G31
	if o == f1 {
		goto ak
	}
	f2 = m.G30
	if o == f2 {
		goto ak
	}
	f3 = m.G5
	if o != f3 {
		goto bq
	}
ak:
	f4 = m.G31
	c0 = base.B2i32(o == f4)
br:
	if c0 == 0 {
		goto bs
	}
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if P != 0 {
		goto bt
	}
	bt = 0
	bu = ai
	bv = g
	bw = 47
	bx = c
	by = f
	goto C
bp:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cV != 0 {
		o = cV
		goto aj
	}
	bz = 0
	bA = ai
	bB = j
	bC = g
	bD = 46
	bE = c
	bF = f
	bG = h
	bH = k
	bI = d
	goto P
bq:
	cY = 0
	cZ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cY <= cZ {
		c0 = cZ
		goto br
	}
	bt = cY
	bu = 0
	bv = g
	bw = 47
	bx = c
	by = f
	goto C
e:
	if f == 0 {
		goto G
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	f7 = m.G5
	if g != f7 {
		aj = g
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c8 + 1
bu:
	f8 = m.G5
	c9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < c9 {
		aj = n
		goto H
	}
	f9 = m.G5
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = da
	if da != 0 {
		aj = n
		goto H
	}
	ga = m.G5
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	aj = n
H:
	gb = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[129])))
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if dc == 0 {
		goto bv
	}
	gd = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, e, db)
	a = m.M
	T = gd
bw:
	dd = 50
	if T == 0 {
		eb = ai
		ec = dd
		goto T
	}
	de = 0
	df = m.Env.PySequence_Contains(m, T, n)
	a = m.M
	if df < de {
		D = T
		E = de
		F = dd
		G = c
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		goto al
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dh
	if dh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	gf = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[129])))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if df != 1 {
		goto bx
	}
	if aN == 0 {
		goto by
	}
	gh = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	z = gh
bz:
	br = 0
	di = 51
	if z == br {
		eb = br
		ec = di
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+56))
	if dl == 0 {
		goto am
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if dm == 0 {
		goto am
	}
	gj = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, z, n)
	a = m.M
	aq = gj
an:
	if aq == 0 {
		D = z
		E = br
		F = di
		G = c
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto U
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aQ = aq
	aR = c
	goto l
bs:
	c5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c5 {
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c5 + 1
	n = k
	goto e
bt:
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c1 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = o
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = c2 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = k
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[133])))
	aL = m.Env.PyUnicode_Join(m, f6, P)
	a = m.M
	if aL == 0 {
		ak = P
		ar = j
		as = g
		at = 47
		au = c
		av = f
		aw = o
		ax = k
		ay = d
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		n = aL
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		n = aL
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = aL
	goto e
bv:
	ge = m.Env.PyObject_GetAttr(m, e, db)
	a = m.M
	T = ge
	goto bw
bx:
	if aN == 0 {
		goto bC
	}
	gn = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	U = gn
bD:
	dr = 52
	if U != 0 {
		goto bE
	}
	ds = 0
	D = ds
	E = ds
	F = dr
	G = c
	goto b
by:
	gi = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	z = gi
	goto bz
am:
	if dk == 0 {
		goto bF
	}
	gk = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if gk != 0 {
		gl = Fn8897(m, z, n)
		a = m.M
		aq = gl
		goto an
	}
bF:
	gm = Fn8898(m, z, n)
	a = m.M
	aq = gm
	goto an
bC:
	gp = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	U = gp
	goto bD
bE:
	dt = 0
	du = m.Env.PySequence_Contains(m, U, k)
	a = m.M
	if du < dt {
		D = dt
		E = U
		F = dr
		G = c
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	if du != 1 {
		goto bG
	}
	gq = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[129])))
	gr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if dy == 0 {
		goto bH
	}
	gs = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, e, dx)
	a = m.M
	A = gs
bI:
	dz = 0
	dA = 53
	if A != 0 {
		goto bJ
	}
	D = dz
	E = 0
	F = dA
	G = c
	goto b
bG:
	gy = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[134])))
	gz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dK == 0 {
		goto bK
	}
	gA = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, dJ)
	a = m.M
	B = gA
bL:
	dL = 0
	if B != 0 {
		goto bM
	}
	D = 0
	E = dL
	F = 54
	G = c
	goto b
bH:
	gt = m.Env.PyObject_GetAttr(m, e, dx)
	a = m.M
	A = gt
	goto bI
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(dB)+56))
	if dD == 0 {
		goto aq
	}
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dE == 0 {
		goto aq
	}
	gu = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, A, k)
	a = m.M
	aO = gu
ar:
	if aO == 0 {
		D = dz
		E = A
		F = dA
		G = c
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dF {
		goto as
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dG
	if dG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto D
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	if dI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto D
aq:
	if dC == 0 {
		goto bN
	}
	gv = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	if gv != 0 {
		gw = Fn8897(m, A, k)
		a = m.M
		aO = gw
		goto ar
	}
bN:
	gx = Fn8898(m, A, k)
	a = m.M
	aO = gx
	goto ar
bK:
	gB = m.Env.PyObject_GetAttr(m, j, dJ)
	a = m.M
	B = gB
	goto bL
bM:
	if c == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	gC = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[129])))
	gD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dP == 0 {
		goto bO
	}
	gE = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, e, dO)
	a = m.M
	V = gE
bP:
	dQ = 55
	if V == 0 {
		d9 = dL
		ea = dQ
		goto V
	}
	dR = 0
	dS = m.Env.PySequence_Contains(m, V, B)
	a = m.M
	if dS < dR {
		d6 = V
		d7 = dR
		d8 = dQ
		goto W
	}
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	if dS != 1 {
		l = j
		h = o
		i = k
		f = n
		g = aj
		Q = cx
		c = B
		goto aR
	}
	goto a3
bO:
	gF = m.Env.PyObject_GetAttr(m, e, dO)
	a = m.M
	V = gF
	goto bP
a4:
	gJ = m.Env.PyObject_GetAttr(m, e, dV)
	a = m.M
	C = gJ
	goto a5
X:
	if dZ == 0 {
		goto bQ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	if gL != 0 {
		gM = Fn8897(m, C, B)
		a = m.M
		aP = gM
		goto Y
	}
bQ:
	gN = Fn8898(m, C, B)
	a = m.M
	aP = gN
	goto Y
aZ:
	aS = 0
	aT = ar
	aU = as
	aV = at
	aW = au
	aX = av
	aY = aw
	aZ = ax
	a0 = ay
	goto y
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, b, bg, eA, ay, bK, bh, bL, bi, bM, bj, bN, bk, bO, eB, eC int32
	var bl, bP, bm, bQ, bn, bR, bo, bS, az, eD, eE, eF, eG, eH, bT, bU int32
	var bp, bV, bq, eI, bW, bX, br, S, T, eJ, eK, eL, eM, bY, bZ, eN int32
	var b0, b1, b2, c, q, eO, b3, eP, eQ, U, b4, b5, eR, b6, eS, b7 int32
	var eT, b8, eU, eV, V, W, eW, eX, aA, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, bs, eY, eZ, af, ck, cl, aB, e0, e1, d, cm, cn int32
	var co, cp, bt, bu, bv, bw, X, e2, bx, w, e3, cq, by, cr, bz, cs int32
	var e4, x, y, z, e5, e6, e7, bA, e8, e9, fa, fb, fc, fd, fe, e int32
	var ff, fg, fh, aC, ct, cu, cv, fi, cw, fj, fk, cx, cy, cz, cA, cB int32
	var cC, fl, cD, fm, fn, cE, aD, cF, cG, cH, cI, cJ, Y, fo, bB, A int32
	var fp, cK, bC, cL, bD, cM, fq, B, C, D, fr, fs, cN, ft, cO, fu int32
	var fv, fw, fx, h, fy, fz, fA, aE, cP, cQ, cR, fB, cS, fC, fD, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, aF, fE, fF, aG, c3, c4, c5 int32
	var c6, fG, c7, fH, c8, fI, fJ, i, c9, fK, da, fL, db, fM, fN, Z int32
	var dc, fO, fP, aH, dd, de, df, dg, dh, di, dj, dk, dl, dm, fQ, fR int32
	var dn, do, dp, aI, fS, dq, bE, f, aJ, r, t, fT, fU, dr, fV, bF int32
	var ds, bG, dt, du, bH, bI, dv, dw, fW, fX, fY, dx, dy, dz, dA, dB int32
	var u, aK, dC, dD, fZ, dE, f0, dF, f1, f2, g, aL, dG, dH, f3, dI int32
	var f4, dJ, f5, f6, E, s, dK, dL, f7, f8, dM, aM, dN, f9, dO, ga int32
	var gb, gc, dP, aN, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, bJ, aa int32
	var ab, ac, ad, ae, F, d0, d1, ag, ah, ai, aj, ak, al, am, an, d2 int32
	var d3, ao, ap, aq, ar, as, at, au, aO, aP, aQ, aR, aS, aT, aU, d4 int32
	var d5, G, H, I, J, K, L, d6, d7, k, l, n, o, p, d8, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d9, ea, N, O, P int32
	var Q, R, eb, ec, ed, ee, ef, eg, j, v, a7, eh, ei, a8, ej, ek int32
	var a9, el, em, ba, en, eo, av, bb, gd, ge, gf, bc, ep, eq, bd, er int32
	var es, be, et, eu, bf, ev, ew, ex, aw, ax int32
	var ey, gg, gh int64
	_, _ = eF, gf
	ez = m.G0
	b = ez - 112
	m.G0 = b
	ey = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ey
	bg = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eA
	gg = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	if l3 == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ay < 0 {
		goto e
	}
	if ay == 0 {
		goto H
	}
	bK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 74001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az + 24710
	eD = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, az+98279, b)
	a = m.M
f:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto p
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ev {
		goto p
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ew
	if ew != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
p:
	ex = m.G1
	Fn9254(m, ex+73901, 447, ex+1766)
	a = m.M
	aw = b
	ax = 0
g:
	m.G0 = aw + 112
	return ax
e:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ep {
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eq
	if eq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + 74001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bb + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb + 24710
	gd = m.G10
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, bb+98279, b+32)
	a = m.M
	goto e
as:
	av = T + 2
	goto b
at:
	av = T + 3
	goto b
h:
	eN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[138])))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b3 == 0 {
		goto au
	}
	eP = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, q, b0)
	a = m.M
	U = eP
av:
	if U != 0 {
		goto aw
	}
	bu = 0
	bv = 453
L:
	bw = 0
	k = bu
	l = bv
	n = bw
	o = bw
	p = bw
a:
	d8 = m.G1
	Fn9254(m, d8+73901, l, d8+1766)
	a = m.M
	aV = k
	aW = b
	aX = 0
	aY = n
	aZ = o
	a0 = p
M:
	if a0 == 0 {
		N = aV
		O = aW
		P = aX
		Q = aY
		R = aZ
		goto q
	}
	a1 = aV
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
	a6 = a0
ax:
	d9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d9 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ea
	if ea != 0 {
		N = a1
		O = a2
		P = a3
		Q = a4
		R = a5
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	N = a1
	O = a2
	P = a3
	Q = a4
	R = a5
q:
	if R == 0 {
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		goto r
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ec
	if ec != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if Q == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ed {
		goto s
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ee
	if ee != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	if N == 0 {
		j = O
		v = P
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		j = O
		v = P
		goto c
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		j = O
		v = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	j = O
	v = P
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if a7 == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if a8 == 0 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ej {
		goto u
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ek
	if ek != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if a9 == 0 {
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < el {
		goto v
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = em
	if em != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+108))
	if ba == 0 {
		aw = j
		ax = v
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < en {
		aw = j
		ax = v
		goto g
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eo
	if eo != 0 {
		aw = j
		ax = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aw = j
	ax = v
	goto g
N:
	bT = 0
	bU = (bT - l2) & 3
	if bU == bT {
		br = l2
		goto ay
	}
	bp = b + 96 + l2<<2
	bV = bU
	bq = l2
az:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if eI == 0 {
		av = bq
		goto b
	}
	bW = bq + 1
	bX = bV + -1
	if bX != 0 {
		bp = bp + 4
		bV = bX
		bq = bW
		goto az
	}
	br = bW
ay:
	if uint32(l2+-1) < 3 {
		goto h
	}
	S = b + 96 + br<<2
	T = br
aA:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if eJ == 0 {
		av = T
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if eK != 0 {
		goto aB
	}
	av = T + 1
	goto b
ap:
	eG = m.G1
	eH = Fn9343(m, l3, bK, b+64, b+96, l2, ay, eG+74001)
	a = m.M
	if eH < 0 {
		goto e
	}
	goto N
H:
	if l2 != 4 {
		goto ar
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bP {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bP + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bQ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bQ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bR + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	goto h
I:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bO + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	eB = m.G1
	eC = Fn9343(m, l3, bK, b+64, b+96, l2, ay, eB+74001)
	a = m.M
	if eC < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto N
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bj
	goto I
K:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bM + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	goto J
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	goto K
aB:
	eL = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if eL == 0 {
		goto as
	}
	eM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if eM == 0 {
		goto at
	}
	bY = 4
	bZ = T + bY
	if bZ != bY {
		S = S + 16
		T = bZ
		goto aA
	}
	goto h
au:
	eQ = m.Env.PyObject_GetAttr(m, q, b0)
	a = m.M
	U = eQ
	goto av
i:
	if I == 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		k = G
		l = H
		n = J
		o = K
		p = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = G
	l = H
	n = J
	o = K
	p = L
	goto a
O:
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d5
	if d5 != 0 {
		G = aP
		H = aQ
		I = aR
		J = aS
		K = aT
		L = aU
		goto i
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	G = aP
	H = aQ
	I = aR
	J = aS
	K = aT
	L = aU
	goto i
j:
	if ao == 0 {
		G = ap
		H = aq
		I = ar
		J = as
		K = at
		L = au
		goto i
	}
	aO = ao
	aP = ap
	aQ = aq
	aR = ar
	aS = as
	aT = at
	aU = au
	goto O
w:
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d2 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d3
	if d3 != 0 {
		ao = ag
		ap = ah
		aq = aj
		ar = ak
		as = al
		at = am
		au = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ao = ag
	ap = ah
	aq = aj
	ar = ak
	as = al
	at = am
	au = an
	goto j
aK:
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bx = e2
aL:
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	if w == 0 {
		goto aM
	}
	e3 = m.G5
	if w != e3 {
		goto aN
	}
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if cq != 0 {
		bx = cq
		goto aL
	}
	by = 0
	x = by
	y = by
	z = by
aO:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e6 = m.G20
	e7 = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[139])))
	if e5 != e6 {
		goto aP
	}
	e8 = Fn9365(m, d, bA)
	a = m.M
	e = e8
P:
	if e != 0 {
		goto aQ
	}
	ff = m.G45
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = Fn9388(m, X, fg)
	a = m.M
	if fh == 0 {
		goto aR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(X)+88))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(X)+88)) = ct
	if aC == ct {
		goto x
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cu {
		goto x
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cv
	if cv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
x:
	fi = m.G5
	cw = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < cw {
		goto aS
	}
	fj = m.G5
	*(*int32)(unsafe.Add(a, uint32(fj))) = cw + 1
aS:
	Fn9362(m, X, x, y, z)
	a = m.M
	fk = m.G5
	cT = fk
	cU = 0
aT:
	cV = 0
	a1 = cV
	a2 = b
	a3 = cT
	a4 = cV
	a5 = cU
	a6 = d
	goto ax
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		goto Q
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b5
	if b5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	eR = m.G5
	if U != eR {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
aV:
	eS = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[140])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b8 == 0 {
		goto aW
	}
	eU = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, c, b7)
	a = m.M
	V = eU
aX:
	if V != 0 {
		goto aY
	}
	W = 0
	ag = W
	ah = W
	ai = c
	aj = 454
	ak = W
	al = W
	am = W
	an = W
	goto w
aU:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ci + 1
aZ:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a0:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = m.Env.PyObject_VectorcallMethod(m, eZ, b+64, int32(-2147483647), bs)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if af != 0 {
		goto a1
	}
	aB = 0
	aO = q
	aP = aB
	aQ = 463
	aR = aB
	aS = aB
	aT = aB
	aU = bs
	goto O
aW:
	eV = m.Env.PyObject_GetAttr(m, c, b7)
	a = m.M
	V = eV
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, eX, b+64, int32(-2147483644), int32(0))
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto S
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto T
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if aA == 0 {
		bu = 0
		bv = 454
		goto L
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto U
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce
	if ce != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	cf = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < cg {
		j = b
		v = cf
		goto c
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg + 1
	j = b
	v = ch
	goto c
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	d = m.Env.PyObject_VectorcallMethod(m, e1, b+64, int32(-2147483645), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto V
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		goto W
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	bt = 0
	if d != 0 {
		goto aK
	}
	bu = bt
	bv = 463
	goto L
aN:
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	bz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cs + 1
a3:
	e4 = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = bz
	y = w
	z = e4
	goto aO
aP:
	e9 = m.G5
	if bA == e9 {
		fa = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		fb = Fn9366(m, d, fa)
		a = m.M
		e = fb
		goto P
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = fe
	goto P
a4:
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		goto X
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	fG = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[145])))
	fH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if c8 == 0 {
		goto a5
	}
	fI = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	i = fI
a6:
	if i != 0 {
		goto a7
	}
	k = aF
	l = 479
	n = h
	o = e
	p = d
	goto a
a8:
	Fn9362(m, Y, B, C, D)
	a = m.M
	k = bt
	l = 474
	n = 0
	o = e
	p = d
	goto a
a9:
	if B == 0 {
		goto y
	}
	cW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cW {
		goto y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cX
	if cX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cY {
		goto z
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if D == 0 {
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c0 {
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c1
	if c1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
ba:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	fE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, fF, b+64, int32(-2147483647), aF)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto Y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	if c4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if aG != 0 {
		goto a4
	}
	k = aF
	l = 478
	n = h
	o = e
	p = d
	goto a
k:
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	bB = fo
bb:
	A = *(*int32)(unsafe.Add(a, uint32(bB)))
	if A == 0 {
		goto bc
	}
	fp = m.G5
	if A != fp {
		goto bd
	}
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if cK != 0 {
		bB = cK
		goto bb
	}
	bC = 0
	B = bC
	C = bC
	D = bC
be:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = m.G20
	if fr != fs {
		goto bf
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cN <= ft>>1 {
		goto bg
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cO
	fu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+cO<<2)))
	h = fv
Z:
	if h != 0 {
		goto a9
	}
	fy = m.G45
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = Fn9388(m, Y, fz)
	a = m.M
	if fA == 0 {
		goto a8
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = cP
	if aE == cP {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	fB = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cS {
		goto bh
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cS + 1
bh:
	Fn9362(m, Y, B, C, D)
	a = m.M
	fD = m.G5
	cT = fD
	cU = e
	goto aT
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
aR:
	Fn9362(m, X, x, y, z)
	a = m.M
	cH = 0
	k = bt
	l = 467
	n = cH
	o = cH
	p = d
	goto a
aQ:
	if x == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if z == 0 {
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fl = m.G5
	if e == fl {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cE = 0
	aD = m.Env.PyObject_VectorcallMethod(m, fn, b+64, int32(-2147483645), cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto aa
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aD != 0 {
		goto bi
	}
	k = 0
	l = 472
	n = cE
	o = e
	p = d
	goto a
bd:
	cL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cL {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cL + 1
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cM {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cM + 1
bl:
	fq = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	B = bD
	C = A
	D = fq
	goto be
bf:
	fx = Fn9397(m, d)
	a = m.M
	h = fx
	goto Z
bg:
	fw = Fn9396(m, d)
	a = m.M
	h = fw
	goto Z
a5:
	fJ = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	i = fJ
	goto a6
a7:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c9 + 1
bm:
	fK = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[148])))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if db == 0 {
		goto bn
	}
	fM = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	Z = fM
bo:
	if Z != 0 {
		goto bp
	}
	dc = 0
	ag = i
	ah = dc
	ai = i
	aj = 479
	ak = dc
	al = h
	am = e
	an = d
	goto w
bn:
	fN = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	Z = fN
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aH = m.Env.PyObject_VectorcallMethod(m, fP, b+64, int32(-2147483645), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	dj = 0
	if aH == 0 {
		k = dj
		l = 479
		n = h
		o = e
		p = d
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ae:
	dm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fQ = m.G20
	if dm == fQ {
		goto bq
	}
	fR = m.G21
	if dm != fR {
		goto br
	}
bq:
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		bE = dn
		f = d
		aJ = dn
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
	dp = 0
	bE = dp
	f = d
	aJ = dp
af:
	r = 0
	t = bE
F:
	if aJ != 0 {
		goto bs
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fU = m.G20
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fT != fU {
		goto bt
	}
	if dr <= t {
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(fV+t<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ds < 1073741824 {
		du = ds
		bH = bF
		goto ag
	}
	bI = bF
ah:
	u = bI
	aK = t + 1
bu:
	if r == 0 {
		goto G
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto G
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	fZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[150])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if dF == 0 {
		goto bv
	}
	f1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, c, dE)
	a = m.M
	g = f1
bw:
	aL = 482
	dG = 0
	if g != 0 {
		goto bx
	}
	dH = 0
	aa = dH
	ab = u
	ac = dH
	ad = aL
	ae = dG
	F = f
m:
	d0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	if ac == 0 {
		ao = aa
		ap = ab
		aq = ad
		ar = ae
		as = h
		at = e
		au = d
		goto j
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = h
	am = e
	an = d
	goto w
aj:
	bJ = 0
	aa = bJ
	ab = dX
	ac = bJ
	ad = dY
	ae = bJ
	F = dZ
	goto m
br:
	aI = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aI == 0 {
		k = dj
		l = 481
		n = h
		o = e
		p = d
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(fS)+112))
	if dq != 0 {
		bE = -1
		f = aI
		aJ = dq
		goto af
	}
	dX = 0
	dY = 481
	dZ = aI
	goto aj
l:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto ak
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	dz = m.G5
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < dA {
		aV = r
		aW = b
		aX = dz
		aY = h
		aZ = e
		a0 = d
		goto M
	}
	dB = m.G5
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA + 1
	aV = r
	aW = b
	aX = dB
	aY = h
	aZ = e
	a0 = d
	goto M
bs:
	dv = m.T0[aJ].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dv != 0 {
		u = dv
		aK = t
		goto bu
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto l
	}
	fW = m.G22
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn9276(m, dw, fX)
	a = m.M
	if fY != 0 {
		goto by
	}
	dX = r
	dY = 481
	dZ = f
	goto aj
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = du + 1
	bI = bH
	goto ah
bt:
	if dr <= t {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dt {
		bI = bG
		goto ah
	}
	du = dt
	bH = bG
	goto ag
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bv:
	f2 = m.Env.PyObject_GetAttr(m, c, dE)
	a = m.M
	g = f2
	goto bw
bx:
	f3 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[148])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if dJ == 0 {
		goto bz
	}
	f5 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	E = f5
bA:
	if E != 0 {
		goto bB
	}
	aa = g
	ab = u
	ac = 0
	ad = aL
	ae = dG
	F = f
	goto m
bz:
	f6 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	E = f6
	goto bA
bB:
	s = Fn9364(m, E, u, 0)
	a = m.M
	if s == 0 {
		aa = g
		ab = u
		ac = 0
		ad = aL
		ae = E
		F = f
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto al
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f8 = m.G20
	if f7 != f8 {
		goto bC
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dM <= aM {
		goto am
	}
	if aM <= dM>>1 {
		goto am
	}
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dN + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(f9+aM<<2))) = s
d:
	dT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dV {
		r = u
		t = aK
		goto F
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dW
	if dW != 0 {
		r = u
		t = aK
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = u
	t = aK
	goto F
bE:
	dR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dR {
		goto d
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dS
	if dS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
ao:
	aa = g
	ab = u
	ac = s
	ad = aL
	ae = dQ
	F = f
	goto m
bC:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	dP = 0
	aN = m.Env.PyObject_VectorcallMethod(m, gc, b+64, int32(-2147483646), dP)
	a = m.M
	if aN != 0 {
		goto bE
	}
	dQ = dP
	goto ao
am:
	dO = 0
	ga = m.Env.PyList_Append(m, g, s)
	a = m.M
	if ga < dO {
		dQ = dO
		goto ao
	}
	goto d
	goto d
}
func Fn9952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, fz, b, cf, aP, cg, bD, ch, bE, ci, bF, cj, bG, fA, fB, bH int32
	var ck, bI, cl, bJ, cm, aQ, fC, fD, fE, bK, fF, fG, cn, co, bL, bM int32
	var fH, bN, bO, Y, Z, fI, fJ, fK, fL, cp, q, aR, fM, n, cq, fN int32
	var fO, i, cr, cs, ct, cu, fP, cv, fQ, cw, fR, fS, C, cx, aj, cy int32
	var cz, cA, ak, fT, aa, cB, cC, fU, cD, fV, cE, fW, fX, ab, al, cF int32
	var cG, aS, bP, fY, fZ, f0, cH, cI, f1, f2, k, cJ, cK, cL, cM, cN int32
	var f3, f4, cO, cP, cQ, cR, cS, aT, aU, f5, cT, bQ, f6, bR, aV, aW int32
	var aX, cU, c, aY, am, bS, d, D, h, e, f7, f8, cV, f9, bT, cW int32
	var bU, cX, bV, cY, bW, cZ, c0, ga, gb, gc, c1, c2, c3, c4, c5, gd int32
	var ge, an, c6, c7, c8, c9, g, da, db, gf, gg, dc, dd, aZ, de, gh int32
	var df, bX, dg, dh, ao, gi, gj, gk, gl, bY, di, dj, dk, gm, gn, gp int32
	var a0, dl, bZ, dm, dn, b0, do, ap, aq, dp, dq, o, dr, ds, gq, b1 int32
	var s, ar, gr, gs, dt, du, dv, dw, dx, f, l, dy, dz, dA, gt, gu int32
	var dB, dC, a1, dD, gv, dE, b2, dF, dG, as, gw, gx, gy, gz, b3, dH int32
	var dI, gA, gB, gC, a2, dJ, b4, dK, dL, dM, b5, at, au, dN, dO, p int32
	var dP, dQ, gD, b6, t, av, gE, gF, dR, dS, dT, dU, dV, j, u, dW int32
	var dX, dY, dZ, d0, d1, gG, gH, ac, d2, d3, d4, d5, d6, d7, gI, d8 int32
	var gJ, d9, gK, gL, r, ea, eb, gM, gN, ec, E, ed, b7, ee, ef, eg int32
	var b8, b9, gO, eh, gP, ei, gQ, gR, F, ej, gS, ca, cb, cc, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, gT, ey, ez, gU int32
	var gV, gW, a3, eA, a4, eB, eC, eD, eE, eF, eG, eH, eI, eJ, gX, eK int32
	var eL, gY, gZ, g0, v, ad, ae, af, ag, ah, ai, eM, eN, aw, ax, ay int32
	var az, aA, aB, aC, a5, a6, a7, a8, a9, ba, bb, eO, eP, G, H, I int32
	var J, K, L, aD, bc, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bd, be int32
	var bf, bg, bh, bi, bj, aE, aF, aG, aH, aI, aJ, aK, eZ, e0, N, O int32
	var P, Q, R, S, T, U, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, w, V, x, y, z, A, fc, cd, bk, bl, bm, bn, bo, bp, fd int32
	var fe, bq, br, W, bs, X, ff, fg, fh, fi, bt, bu, fj, bv, aL, B int32
	var fk, fl, bw, fm, fn, bx, fo, fp, by, fq, fr, aM, bz, g1, g2, g3 int32
	var bA, fs, ft, bB, fu, fv, bC, fw, fx, fy, aN, aO int32
	var g4, g5 int64
	_, _, _, _, _, _, _, _ = fE, gl, gp, gz, gC, gW, g0, g3
	ce = 0
	fz = m.G0
	b = fz - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	cf = m.G1
	g4 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(cf)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	if l3 == ce {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto e
	}
	if aP == 0 {
		goto D
	}
	cg = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ + 35883
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aQ + 24710
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aQ+98279, b+96)
	a = m.M
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == 0 {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
n:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bC == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	fy = m.G1
	Fn9771(m, fy+35861, 589, fy+2156)
	a = m.M
	aN = 0
	aO = b
g:
	m.G0 = aO + 192
	return aN
e:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bA == 0 {
		goto f
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fs {
		goto f
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ft
	if ft != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bz + 35883
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bz + 24710
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, bz+98279, b+128)
	a = m.M
	goto e
az:
	aM = Z + 2
	goto c
aA:
	aM = Z + 3
	goto c
aB:
	aM = l2 + bM
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	if aR == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 2
G:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	n = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cq
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	i = m.Env.PyObject_VectorcallMethod(m, fO, b+160, int32(-2147483647), cq)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cr {
		goto H
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if i != 0 {
		goto aC
	}
	bt = q
	bu = 596
p:
	fj = m.G1
	Fn9771(m, fj+35861, bu, fj+2156)
	a = m.M
	bv = bt
	aL = 0
	B = b
aD:
	fk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
I:
	bw = *(*int32)(unsafe.Add(a, uint32(B)+176))
	if bw == 0 {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fm {
		goto q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fn
	if fn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+180))
	if bx == 0 {
		goto r
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fo {
		goto r
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fp
	if fp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
r:
	by = *(*int32)(unsafe.Add(a, uint32(B)+184))
	if by == 0 {
		aN = aL
		aO = B
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fq {
		aN = aL
		aO = B
		goto g
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fr
	if fr != 0 {
		aN = aL
		aO = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aN = aL
	aO = B
	goto g
J:
	cn = 3
	co = l2 & cn
	if co == cn {
		bO = l2
		goto aE
	}
	bL = b + 176 + l2<<2
	bM = 0
aF:
	fH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if fH == 0 {
		goto aB
	}
	bN = bM + 1
	if co^bN != 3 {
		bL = bL + 4
		bM = bN
		goto aF
	}
	bO = l2 + bN
aE:
	if uint32(l2) < 3 {
		goto h
	}
	Y = b + 176 + bO<<2
	Z = bO
aG:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fI == 0 {
		aM = Z
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if fJ != 0 {
		goto aH
	}
	aM = Z + 1
	goto c
aw:
	bK = 0
	fF = m.G1
	fG = Fn9873(m, l3, cg, b+160, bK, b+176, l2, aP, fF+35883, bK)
	a = m.M
	if fG < bK {
		goto e
	}
	goto J
D:
	if l2 != 3 {
		goto ay
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ck {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ck + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	goto h
E:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = 0
	fA = m.G1
	fB = Fn9873(m, l3, cg, b+160, bG, b+176, l2, aP, fA+35883, bG)
	a = m.M
	if fB < bG {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto J
F:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ci {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ci + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	goto E
ax:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ch {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ch + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	goto F
aH:
	fK = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if fK == 0 {
		goto az
	}
	fL = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if fL == 0 {
		goto aA
	}
	cp = Z + 4
	if cp != 3 {
		Y = Y + 16
		Z = cp
		goto aG
	}
	goto h
aC:
	ct = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	fP = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[155])))
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cw == 0 {
		goto aO
	}
	fR = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, n, cv)
	a = m.M
	C = fR
aP:
	if C == 0 {
		goto L
	}
	cx = m.Env.PyObject_Size(m, C)
	a = m.M
	if cx != -1 {
		goto aQ
	}
	aj = 0
	aE = aj
	aF = C
	aG = 597
	aH = aj
	aI = aj
	aJ = aj
	aK = aj
M:
	eZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eZ {
		N = aE
		O = b
		P = aG
		Q = aH
		R = i
		S = aI
		T = aJ
		U = aK
		goto s
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e0
	if e0 != 0 {
		N = aE
		O = b
		P = aG
		Q = aH
		R = i
		S = aI
		T = aJ
		U = aK
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	N = aE
	O = b
	P = aG
	Q = aH
	R = i
	S = aI
	T = aJ
	U = aK
s:
	if U == 0 {
		goto t
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e1 {
		goto t
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e2
	if e2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	if N == 0 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		w = O
		V = P
		x = Q
		y = R
		z = S
		A = T
		goto a
	}
	e5 = N
	e6 = O
	e7 = P
	e8 = Q
	e9 = R
	fa = S
	fb = T
aR:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	w = e6
	V = e7
	x = e8
	y = e9
	z = fa
	A = fb
a:
	fc = m.G1
	Fn9771(m, fc+35861, V, fc+2156)
	a = m.M
	cd = 0
	if z == cd {
		bq = cd
		br = w
		W = x
		bs = y
		X = A
		goto u
	}
	bk = cd
	bl = w
	bm = x
	bn = y
	bo = z
	bp = A
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fd {
		bq = bk
		br = bl
		W = bm
		bs = bn
		X = bp
		goto u
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fe
	if fe != 0 {
		bq = bk
		br = bl
		W = bm
		bs = bn
		X = bp
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	bq = bk
	br = bl
	W = bm
	bs = bn
	X = bp
u:
	if W == 0 {
		goto v
	}
	ff = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ff {
		goto v
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fg
	if fg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	if X == 0 {
		goto w
	}
	fh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fh {
		goto w
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fi
	if fi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	bv = bs
	aL = bq
	B = br
	goto aD
aO:
	fS = m.Env.PyObject_GetAttr(m, n, cv)
	a = m.M
	C = fS
	goto aP
L:
	bt = i
	bu = 597
	goto p
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	cA = 597
	ak = m.Env.PyLong_FromSsize_t(m, cx)
	a = m.M
	if ak == 0 {
		bt = i
		bu = cA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	fT = m.G53
	aa = Fn9763(m, fT, b+164, -2147483647)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
O:
	if aa == 0 {
		bt = i
		bu = cA
		goto p
	}
	fU = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[155])))
	fV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cE == 0 {
		goto aT
	}
	fW = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, n, cD)
	a = m.M
	ab = fW
aU:
	if ab != 0 {
		goto aV
	}
	al = 0
	a5 = al
	a6 = al
	a7 = 597
	a8 = aa
	a9 = al
	ba = al
	bb = al
aW:
	eO = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eO {
		G = a5
		H = a6
		I = a7
		J = a9
		K = ba
		L = bb
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eP
	if eP != 0 {
		G = a5
		H = a6
		I = a7
		J = a9
		K = ba
		L = bb
		goto d
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	G = a5
	H = a6
	I = a7
	J = a9
	K = ba
	L = bb
d:
	aD = 0
	if G == aD {
		bd = aD
		be = H
		bf = I
		bg = J
		bh = K
		bi = L
		bj = aD
		goto P
	}
	bc = G
	eQ = H
	eR = I
	eS = J
	eT = K
	eU = L
	eV = aD
	eW = aD
aX:
	eX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eX {
		goto Q
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eY
	if eY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Q:
	bd = eW
	be = eQ
	bf = eR
	bg = eS
	bh = eT
	bi = eU
	bj = eV
P:
	if be == 0 {
		N = bd
		O = b
		P = bf
		Q = bg
		R = i
		S = bh
		T = bi
		U = bj
		goto s
	}
	aE = bd
	aF = be
	aG = bf
	aH = bg
	aI = bh
	aJ = bi
	aK = bj
	goto M
aT:
	fX = m.Env.PyObject_GetAttr(m, n, cD)
	a = m.M
	ab = fX
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	cF = b + 164
	cG = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[156])))
	bP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[157])))
	if bP != fY {
		goto aY
	}
	cH = 24
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(aS+cH)))
	if cI == 0 {
		goto R
	}
	f1 = m.T0[cI].(func(*base.Module, int32, int32, int32, int32) int32)(m, aS, cF, -2147483646, 0)
	a = m.M
	k = f1
a0:
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cJ {
		goto S
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cK
	if cK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto T
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
T:
	if k == 0 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f3 = m.G20
	if cN == f3 {
		goto a1
	}
	f4 = m.G21
	if cN != f4 {
		goto a2
	}
a1:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if cO <= 1073741823 {
		goto a3
	}
	c = k
	aY = 0
	am = 0
x:
	bS = 0
	d = bS
	D = aY
	h = bS
	e = bS
a4:
	if am != 0 {
		goto a5
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f8 = m.G20
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f7 != f8 {
		goto a6
	}
	if cV <= D {
		goto i
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f9+D<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if cW < 1073741824 {
		bV = bT
		cY = cW
		goto U
	}
	bW = bT
V:
	g = bW
	da = D + 1
a7:
	db = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G21
	if db == gf {
		goto a8
	}
	gg = m.G20
	if db != gg {
		goto a9
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dc != 2 {
		ao = dc
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < de {
		df = dd
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = de + 1
	gh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	df = gh
ba:
	bX = *(*int32)(unsafe.Add(a, uint32(df)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dg <= 1073741823 {
		dn = dg
		b0 = bX
		do = aZ
		goto X
	}
	ap = bX
	aq = aZ
Y:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		f = ap
		l = aq
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq == 0 {
		dv = g
		dw = ap
		dx = aq
		goto Z
	}
	f = ap
	l = aq
j:
	if h == 0 {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = m.G21
	if dA == gt {
		goto bb
	}
	gu = m.G20
	if dA != gu {
		goto bc
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dB != 2 {
		as = dB
		goto aa
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		dE = dC
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dD + 1
	gv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dE = gv
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dF <= 1073741823 {
		dL = dF
		dM = a1
		b5 = b2
		goto ab
	}
	at = a1
	au = b2
ac:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dN {
		j = at
		u = au
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dO
	if dO == 0 {
		dT = at
		dU = f
		dV = au
		goto ad
	}
	j = at
	u = au
k:
	if d == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto z
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto A
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d0 + 1
be:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	ac = m.Env.PyObject_VectorcallMethod(m, gH, b+160, int32(-2147483647), d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d2 {
		goto ae
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	if d3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if ac != 0 {
		goto bf
	}
	b8 = 598
	b9 = 0
af:
	bd = 0
	be = c
	bf = b8
	bg = j
	bh = l
	bi = u
	bj = b9
	goto P
R:
	f2 = m.Env.PyObject_VectorcallDict(m, aS, cF, int32(-2147483646), int32(0))
	a = m.M
	k = f2
	goto a0
aY:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+85)))
	if fZ&8 == 0 {
		goto R
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)+28))
	cH = f0
	goto aZ
l:
	if az == 0 {
		G = aw
		H = ax
		I = ay
		J = aA
		K = aB
		L = aC
		goto d
	}
	a5 = aw
	a6 = ax
	a7 = ay
	a8 = az
	a9 = aA
	ba = aB
	bb = aC
	goto aW
b:
	eM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eM {
		goto ag
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eN
	if eN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	aw = 0
	ax = ad
	ay = ae
	az = ai
	aA = af
	aB = ag
	aC = ah
	goto l
ah:
	if 1073741823 < bR {
		c = aV
		aY = aW
		am = aX
		goto x
	}
	cU = bR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cU
	if cU != 0 {
		c = aV
		aY = aW
		am = aX
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = aV
	aY = aW
	am = aX
	goto x
a2:
	cR = 597
	cS = 0
	aT = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aT != 0 {
		goto bg
	}
	aU = 0
	v = k
	ad = aU
	ae = cR
	af = aU
	ag = cS
	ah = aU
	ai = aU
	goto b
a3:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	cQ = 0
	bR = cP
	aV = k
	aW = cQ
	aX = cQ
	goto ah
bg:
	f5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(f5)+112))
	if cT == 0 {
		bQ = 0
		v = k
		ad = aT
		ae = cR
		af = bQ
		ag = cS
		ah = bQ
		ai = bQ
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)))
	bR = f6
	aV = aT
	aW = -1
	aX = cT
	goto ah
ai:
	eG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eG {
		goto aj
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eH
	if eH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	eI = 0
	eJ = 597
	gX = Fn9908(m)
	a = m.M
	if gX != 0 {
		aw = eI
		ax = c
		ay = eJ
		az = s
		aA = d
		aB = h
		aC = e
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eF
	eK = m.G1
	if s != 0 {
		goto bh
	}
	eL = 24710
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eK + eL
	gY = m.G25
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, eK+49421, b+80)
	a = m.M
	aw = eI
	ax = c
	ay = eJ
	az = s
	aA = d
	aB = h
	aC = e
	goto l
ak:
	eD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eD {
		goto al
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eE
	if eE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
al:
	aw = eA
	ax = c
	ay = 597
	az = eC
	aA = d
	aB = eB
	aC = e
	goto l
m:
	eA = 0
	a4 = f
	eB = l
	eC = a3
	goto ak
am:
	ev = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ev {
		goto an
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ew
	if ew != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	ex = 597
	gT = Fn9908(m)
	a = m.M
	if gT == 0 {
		goto bj
	}
	G = t
	H = c
	I = ex
	J = d
	K = l
	L = e
	goto d
bk:
	ek = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ek {
		goto ao
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = el
	if el != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto ap
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		goto aq
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	if ep != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	eq = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < er {
		et = eq
		goto bl
	}
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(es))) = er + 1
	et = es
bl:
	bk = et
	bl = b
	bm = j
	bn = i
	bo = l
	bp = u
	goto aS
B:
	v = ca
	ad = c
	ae = cb
	af = j
	ag = l
	ah = u
	ai = cc
	goto b
bm:
	gO = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[155])))
	gP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if ei == 0 {
		goto bn
	}
	gQ = m.T0[ei].(func(*base.Module, int32, int32) int32)(m, n, eh)
	a = m.M
	F = gQ
bo:
	ej = 599
	if F != 0 {
		goto bp
	}
	ca = E
	cb = ej
	cc = 0
	goto B
bq:
	gI = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[158])))
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if d9 == 0 {
		goto br
	}
	gK = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, n, d8)
	a = m.M
	r = gK
bs:
	ea = 599
	if r != 0 {
		goto bt
	}
	b8 = ea
	b9 = 0
	goto af
i:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto ar
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	if c3 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = 602
	gd = m.G54
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	an = Fn9763(m, ge, b+164, -2147483647)
	a = m.M
	if an == c4 {
		w = b
		V = c5
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	c6 = 0
	Fn9806(m, an, c6, c6)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c7 {
		w = b
		V = c5
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c8
	c9 = 602
	if c8 != 0 {
		w = b
		V = c9
		x = d
		y = i
		z = h
		A = e
		goto a
	}
	e5 = an
	e6 = b
	e7 = c9
	e8 = d
	e9 = i
	fa = h
	fb = e
	goto aR
a5:
	cZ = m.T0[am].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cZ != 0 {
		g = cZ
		da = D
		goto a7
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto i
	}
	ga = m.G22
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = Fn9795(m, c0, gb)
	a = m.M
	if gc != 0 {
		goto bu
	}
	c1 = 0
	aE = c1
	aF = c
	aG = 597
	aH = d
	aI = h
	aJ = e
	aK = c1
	goto M
U:
	*(*int32)(unsafe.Add(a, uint32(bV))) = cY + 1
	bW = bV
	goto V
a6:
	if cV <= D {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+16+D<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cX {
		bW = bU
		goto V
	}
	bV = bU
	cY = cX
	goto U
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
Z:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	f = dw
	l = dx
	goto j
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
as:
	gq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(gq)+112))
	s = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if s != 0 {
		goto bw
	}
	eF = 0
	goto ai
at:
	v = g
	ad = c
	ae = 597
	af = d
	ag = h
	ah = e
	ai = 0
	goto b
a9:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o != 0 {
		goto bv
	}
	goto at
X:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dn + 1
	ap = b0
	aq = do
	goto Y
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dl + 1
by:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741824 <= dm {
		ap = bZ
		aq = a0
		goto Y
	}
	dn = dm
	b0 = bZ
	do = a0
	goto X
W:
	if ao < 3 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gi = m.G1
	gj = m.G25
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_Format(m, gk, gi+98363, b+48)
	a = m.M
	goto at
a8:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dh == 2 {
		goto bx
	}
	ao = dh
	goto W
bz:
	bY = 0
	di = 597
	if ao < bY {
		v = g
		ad = c
		ae = di
		af = d
		ag = h
		ah = e
		ai = bY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	dj = m.G1
	if ao == 1 {
		goto bA
	}
	dk = 24710
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj + dk
	gm = m.G25
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, dj+49421, b+64)
	a = m.M
	v = g
	ad = c
	ae = di
	af = d
	ag = h
	ah = e
	ai = bY
	goto b
bA:
	dk = 98896
	goto bB
bw:
	ar = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ar == 0 {
		eF = 1
		goto ai
	}
	gr = m.T0[b1].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gs = Fn9907(m, gr, 2)
	a = m.M
	if !(0 <= gs) {
		eA = o
		a4 = ar
		eB = h
		eC = s
		goto ak
	}
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		f = ar
		l = s
		goto j
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		f = ar
		l = s
		goto j
	}
	dv = o
	dw = ar
	dx = s
	goto Z
ad:
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	j = dT
	u = dV
	goto k
bc:
	p = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if p != 0 {
		goto bC
	}
	a3 = 0
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dL + 1
	at = dM
	au = b5
	goto ac
bD:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dJ + 1
bE:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dK {
		at = a2
		au = b4
		goto ac
	}
	dL = dK
	dM = a2
	b5 = b4
	goto ab
aa:
	if as < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+98363, b)
	a = m.M
	a3 = 0
	goto m
bb:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dG == 2 {
		goto bD
	}
	as = dG
	goto aa
bF:
	b3 = 0
	if as < b3 {
		a3 = b3
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	dH = m.G1
	if as == 1 {
		goto bG
	}
	dI = 24710
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	gA = m.G25
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, dH+49421, b+16)
	a = m.M
	a3 = b3
	goto m
bG:
	dI = 98896
	goto bH
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto au
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dQ
	if dQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	gD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	t = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t == 0 {
		eu = 0
		goto am
	}
	av = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if av == 0 {
		eu = 1
		goto am
	}
	gE = m.T0[b6].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gF = Fn9907(m, gE, 2)
	a = m.M
	if !(0 <= gF) {
		bc = t
		eQ = c
		eR = 597
		eS = d
		eT = l
		eU = e
		eV = av
		eW = p
		goto aX
	}
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		j = t
		u = av
		goto k
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		j = t
		u = av
		goto k
	}
	dT = t
	dU = p
	dV = av
	goto ad
bf:
	d4 = 0
	d5 = Fn9895(m, ac, i)
	a = m.M
	if !(d4 <= d5) {
		ca = ac
		cb = 598
		cc = d4
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	if d5 == 0 {
		d = j
		D = da
		h = l
		e = u
		goto a4
	}
	goto bq
br:
	gL = m.Env.PyObject_GetAttr(m, n, d8)
	a = m.M
	r = gL
	goto bs
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	ec = 0
	E = m.Env.PyObject_VectorcallMethod(m, gN, b+160, int32(-2147483645), ec)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ed {
		goto C
	}
	b7 = ed + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b7
	if b7 != 0 {
		ef = b7
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ee {
		goto C
	}
	ef = ee
bJ:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if E != 0 {
		goto bm
	}
	b8 = ea
	b9 = ec
	goto af
bn:
	gR = m.Env.PyObject_GetAttr(m, n, eh)
	a = m.M
	F = gR
	goto bo
bp:
	gS = m.Env.PyObject_SetItem(m, F, l, E)
	a = m.M
	if 0 <= gS {
		goto bk
	}
	ca = E
	cb = ej
	cc = F
	goto B
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	ey = m.G1
	if t != 0 {
		goto bK
	}
	ez = 24710
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ey + ez
	gU = m.G25
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, ey+49421, b+32)
	a = m.M
	G = t
	H = c
	I = ex
	J = d
	K = l
	L = e
	goto d
bK:
	ez = 98896
	goto bL
bh:
	eL = 98896
	goto bi
}
