//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p83"
	"unsafe"
)

func Fn292(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+97774)
	return b
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dU, b, V, aC, aD, a6, aE, dV, dW, a7, dX, a8, dY, a9, aF int32
	var ba, dZ, bb, d0, bc, aG, bd, d1, be, d2, bf, aH, bg, d3, bh, d4 int32
	var bi, aI, bj, d5, bk, d6, bl, aJ, bm, d7, bn, d8, bo, aK, d9, W int32
	var ea, eb, ec, X, bp, bq, aL, br, ed, Y, ee, bs, ef, eg, eh, E int32
	var ei, bt, bu, ej, bv, ek, el, bw, aM, em, en, J, bx, c, F, Z int32
	var aa, ab, ac, ad, by, bz, eo, aN, ep, K, bA, ae, eq, er, es, af int32
	var bB, bC, ag, bD, bE, ah, bF, bG, ai, bH, bI, aj, bJ, bK, ak, bL int32
	var bM, bN, bO, et, eu, ev, bP, r, ew, ex, aO, aP, bQ, bR, bS, bT int32
	var bU, o, y, bV, ey, z, bW, al, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, ez, eA, b7, b8, eB, eC, b9, aQ, eD, ca, cb, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cc, aR, cd, ce, cf, cg, eM, s, ch, ci, e int32
	var eN, cj, eO, ck, eP, eQ, g, cl, eR, eS, cm, cn, co, L, eT, cp int32
	var eU, am, aS, an, ao, cq, ap, d, N, cr, p, q, eV, eW, cs, eX int32
	var aT, ct, aU, cu, cv, aV, aW, cw, cx, eY, eZ, e0, cy, cz, cA, O int32
	var f, cB, cC, G, e1, e2, e3, cD, e4, A, cE, e5, e6, aq, cF, cG int32
	var cH, cI, e7, P, ar, e8, e9, fa, cJ, x, cK, fb, fc, fd, cL, H int32
	var cM, cN, fe, B, cO, ff, fg, as, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var fh, aX, fi, Q, cX, cY, fj, fk, fl, cZ, t, fm, fn, aY, aZ, c0 int32
	var c1, c2, c3, C, I, c4, c5, fo, D, c6, at, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, R, dl, dm, dn, do, dp, dq int32
	var a0, a1, a2, a3, dr, h, i, n, j, k, l, ds, dt, du, dv, dw int32
	var dx, dy, u, v, w, dz, S, T, au, dA, dB, dC, dD, av, dE, dF int32
	var aw, dG, dH, ax, dI, dJ, ay, dK, dL, az, dM, dN, aA, dO, dP, aB int32
	var dQ, dR, U int32
	var a4, fp, fq, fr, fs, ft, fu, dS, dT int64
	var fv float64
	_, _ = ec, es
	a5 = 0
	a4 = 0
	dU = m.G0
	b = dU - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	V = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	if l3 == a5 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto i
	}
	if aC == 0 {
		goto F
	}
	switch l2 {
	case 0:
		goto G
	case 1:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 60140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 107136
	eq = m.G16
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ae+106516, b)
	a = m.M
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if af == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aj == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bJ {
		goto n
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bK
	if bK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ak == 0 {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bL {
		goto o
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bM
	if bM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	bN = m.G1
	Fn277(m, bN+60136, 847, bN+2009)
	a = m.M
	U = 0
e:
	m.G0 = b + 144
	return U
H:
	if T == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
p:
	dC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dC {
		goto I
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dD
	if dD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == 0 {
		goto q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aw == 0 {
		goto r
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dG {
		goto r
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	if dH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax == 0 {
		goto s
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dI {
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ
	if dJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay == 0 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dK {
		goto t
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dL
	if dL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dM {
		goto u
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dN
	if dN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aA == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto v
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dP
	if dP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB == 0 {
		U = S
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		U = S
		goto e
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		U = S
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	U = S
	goto e
b:
	dz = m.G1
	Fn277(m, dz+60136, v, dz+2009)
	a = m.M
	S = 0
	T = u
	au = w
	goto H
J:
	u = 0
	v = dy
	w = c
	goto b
K:
	dy = 848
	goto J
w:
	ew = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ex = m.G32
	if ew == ex {
		goto an
	}
	bU = b + 96 | 4
	o = 0
	y = r
	bV = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	ey = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[4])))
	if z == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bW + 1
aq:
	al = m.Env.PyObject_Vectorcall(m, y, bU, bV, z)
	a = m.M
	if o == 0 {
		goto x
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto x
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	b3 = 0
	if al != 0 {
		goto ar
	}
	u = b3
	v = 848
	w = c
	goto b
as:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto at
	}
	et = m.G20
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_GivenExceptionMatches(m, bO, eu)
	a = m.M
	if ev == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bP = Fn278(m, aN)
	a = m.M
	if bP == 0 {
		goto K
	}
	r = bP
	goto w
y:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
au:
	bz = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	aN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[6])))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aN, ep)
	a = m.M
	if K == 0 {
		goto as
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		r = K
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bA + 1
	r = K
	goto w
F:
	if l2 != 1 {
		goto am
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	ed = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ed)))
	if Y < 1073741824 {
		goto aw
	}
	ee = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
N:
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eg
	eh = m.G14
	E = *(*int32)(unsafe.Add(a, uint32(eh)))
	if E < 1073741824 {
		goto ax
	}
	ei = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
ay:
	bu = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	ej = *(*int32)(unsafe.Add(a, uint32(bu)))
	aM = ej
az:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	if 1073741823 < aM {
		goto O
	}
	en = m.G14
	*(*int32)(unsafe.Add(a, uint32(en))) = aM + 1
O:
	J = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	bx = m.G5
	c = bx
	F = bx
	Z = J
	aa = J
	ab = J
	ac = J
	goto y
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bp {
		goto d
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bq
	if bq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
G:
	aE = 0
	dV = m.G1
	dW = Fn411(m, l3, l1+l2<<2, b+96, aE, b+64, l2, aC, dV+60140, aE)
	a = m.M
	if dW < aE {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a7 != 0 {
		aF = a7
		goto aA
	}
	dX = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < a8 {
		goto aB
	}
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = a8 + 1
aB:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	aF = a9
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ba != 0 {
		aG = ba
		goto aC
	}
	dZ = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < bb {
		goto aD
	}
	d0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb + 1
aD:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	aG = bc
aC:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bd != 0 {
		aH = bd
		goto aE
	}
	d1 = m.G14
	be = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < be {
		goto aF
	}
	d2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d2))) = be + 1
aF:
	bf = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	aH = bf
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bg != 0 {
		aI = bg
		goto aG
	}
	d3 = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < bh {
		goto aH
	}
	d4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d4))) = bh + 1
aH:
	bi = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	aI = bi
aG:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj != 0 {
		aJ = bj
		goto aI
	}
	d5 = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < bk {
		goto aJ
	}
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d6))) = bk + 1
aJ:
	bl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	aJ = bl
aI:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm != 0 {
		aK = bm
		goto aK
	}
	d7 = m.G14
	bn = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < bn {
		goto aL
	}
	d8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d8))) = bn + 1
aL:
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	aK = bo
aK:
	if l2 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d9 != 0 {
		c = aG
		F = aF
		Z = aH
		aa = aI
		ab = aJ
		ac = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 60140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 107136
	ea = m.G16
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, W+106516, b+32)
	a = m.M
	goto i
al:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	goto G
aw:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	if Y == 1073741823 {
		goto N
	}
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(ef))) = Y + 2
	goto N
aN:
	bv = m.G14
	*(*int32)(unsafe.Add(a, uint32(bv))) = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	if E < 1073741822 {
		goto aO
	}
	ek = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	goto O
ax:
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(bt))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if E != 1073741823 {
		goto aN
	}
	goto ay
aO:
	el = m.G14
	bw = E + 3
	*(*int32)(unsafe.Add(a, uint32(el))) = bw
	aM = bw
	goto az
an:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bQ + 1
aP:
	bR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bR {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bR + 1
aQ:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bS {
		goto P
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bT
	if bT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bU = b + 96
	o = aP
	y = aO
	bV = 2
	goto ao
a:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if h == 0 {
		goto z
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if j == 0 {
		u = i
		v = k
		w = l
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		u = i
		v = k
		w = l
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		u = i
		v = k
		w = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = i
	v = k
	w = l
	goto b
A:
	dr = 0
	h = dr
	i = a0
	n = a1
	j = dr
	k = a2
	l = a3
	goto a
R:
	a0 = f
	a1 = d
	a2 = 856
	a3 = e
	goto A
S:
	dn = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		dq = dn
		goto aR
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 1
	dq = dp
aR:
	S = dq
	T = dl
	au = dm
	goto H
f:
	eN = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[7])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if ck == 0 {
		goto aS
	}
	eP = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, ad, cj)
	a = m.M
	g = eP
aT:
	if g != 0 {
		goto aU
	}
	u = b3
	v = 852
	w = e
	goto b
c:
	if s != 0 {
		goto aV
	}
	dy = 851
	goto J
B:
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ca != 0 {
		goto aX
	}
	cg = cf
aY:
	eM = m.Env.PyLong_FromLong(m, cg+-1)
	a = m.M
	s = eM
	goto c
ap:
	cc = 848
	aR = 0
	if o == aR {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cd {
		goto B
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ce
	if ce != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a0 = aR
	a1 = y
	a2 = cc
	a3 = c
	goto A
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	b6 = m.G5
	if c == b6 {
		e = b6
		goto f
	}
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[8])))
	b7 = Fn469(m, c, eA)
	a = m.M
	if !(0 <= b7) {
		u = 0
		v = 849
		w = c
		goto b
	}
	if b7 == 0 {
		dl = 0
		dm = c
		goto S
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = m.G27
	eC = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[9])))
	if b8 != eB {
		goto aZ
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ&1 == 0 {
		goto a0
	}
	eD = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	s = eD
	goto c
aZ:
	eJ = m.G25
	if b8 != eJ {
		goto a1
	}
	fv = *(*float64)(unsafe.Add(a, uint32(c)+8))
	eK = m.Env.PyFloat_FromDouble(m, base.F64_add(fv, float64(-1)))
	a = m.M
	s = eK
	goto c
a0:
	ca = aQ & 2
	cb = int32(uint32(aQ) >> 3)
	if cb == 1 {
		goto aW
	}
	if cb != 2 {
		goto a2
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	dS = ft<<30 | fu
	if ca != 0 {
		goto a3
	}
	dT = dS
a4:
	eE = m.Env.PyLong_FromLongLong(m, dT+-1)
	a = m.M
	s = eE
	goto c
a2:
	eF = m.G27
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+48))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eI = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	s = eI
	goto c
a3:
	dT = 0 - dS
	goto a4
a1:
	eL = m.Env.PyNumber_Subtract(m, c, b9)
	a = m.M
	s = eL
	goto c
aX:
	cg = 0 - cf
	goto aY
aV:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		e = s
		goto f
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		e = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = s
	goto f
aS:
	eQ = m.Env.PyObject_GetAttr(m, ad, cj)
	a = m.M
	g = eQ
	goto aT
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eR = m.G11
	if cl == eR {
		goto a5
	}
	eS = m.G13
	if cl != eS {
		goto a6
	}
a5:
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm <= 1073741823 {
		goto a7
	}
	ap = 0
	d = g
	N = 0
C:
	cr = b + 100
	p = 0
	q = ap
g:
	if N != 0 {
		goto a8
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eW = m.G11
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eV != eW {
		goto a9
	}
	if cs <= q {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eX+q<<2)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ct < 1073741824 {
		cv = ct
		aV = aT
		goto U
	}
	aW = aT
V:
	O = q + 1
	f = aW
ba:
	if p == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	G = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[10])))
	e3 = m.Env.PyObject_HasAttrWithError(m, f, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		h = G
		i = f
		n = d
		j = G
		k = 853
		l = e
		goto a
	case 1:
		p = f
		q = O
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	e4 = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[11])))
	if A == cD {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cE + 1
bc:
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[12])))
	aq = m.Env.PyObject_Vectorcall(m, e6, cr, int32(-2147483648), A)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cF {
		goto W
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cG
	if cG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	if aq != 0 {
		goto bd
	}
bb:
	h = 0
	i = f
	n = d
	j = G
	k = 854
	l = e
	goto a
X:
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	dk = 852
	R = 0
	if L == R {
		u = R
		v = dk
		w = e
		goto b
	}
	h = R
	i = R
	n = L
	j = R
	k = dk
	l = e
	goto a
Z:
	if 1073741823 < aS {
		ap = am
		d = an
		N = ao
		goto C
	}
	cq = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		ap = am
		d = an
		N = ao
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ap = am
	d = an
	N = ao
	goto C
a6:
	L = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if L == 0 {
		goto X
	}
	eT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(eT)+112))
	if cp == 0 {
		goto X
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g)))
	am = -1
	aS = eU
	an = L
	ao = cp
	goto Z
a7:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cn
	co = 0
	am = co
	aS = cn
	an = g
	ao = co
	goto Z
h:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cz {
		goto aa
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cA
	if cA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	dl = p
	dm = e
	goto S
a8:
	cw = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if cw != 0 {
		O = q
		f = cw
		goto ba
	}
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto h
	}
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = Fn276(m, cx, eZ)
	a = m.M
	if e0 != 0 {
		goto be
	}
	cy = 0
	h = cy
	i = p
	n = d
	j = cy
	k = 852
	l = e
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(aV))) = cv + 1
	aW = aV
	goto V
a9:
	if cs <= q {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16+q<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cu {
		aW = aU
		goto V
	}
	cv = cu
	aV = aU
	goto U
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cH {
		goto ab
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cI
	if cI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	e7 = m.G1
	P = 855
	ar = m.Env.PyObject_Repr(m, f)
	a = m.M
	if ar == 0 {
		h = 0
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[13])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	fa = m.G33
	if e9 == fa {
		x = ar
		goto ac
	}
	cJ = Fn501(m, ar, e8)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto ac
	}
	h = 0
	i = f
	n = d
	j = G
	k = P
	l = e
	goto a
ac:
	cK = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	fd = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(x)+16))
	H = Fn462(m, b+132, 3, fd+16, cL<<25>>31+int32(uint32(cL)>>2)&7)
	a = m.M
	if H == 0 {
		h = x
		i = f
		n = d
		j = G
		k = P
		l = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ad
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	fe = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[11])))
	if B == 0 {
		h = 0
		i = f
		n = d
		j = H
		k = P
		l = e
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cO {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cO + 1
bf:
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[12])))
	as = m.Env.PyObject_Vectorcall(m, fg, cr, int32(-2147483647), B)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cP {
		goto ae
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cQ
	if cQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto af
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	if as == 0 {
		cT = 0
		h = cT
		i = f
		n = d
		j = cT
		k = P
		l = e
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto ag
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ag:
	cW = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[16])))
	fi = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fh, aX, fi)
	a = m.M
	if Q == 0 {
		goto bg
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		t = Q
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cX + 1
	t = Q
ah:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fn = m.G32
	if fm == fn {
		goto bh
	}
	C = 0
	I = t
	c4 = -2147483647
	c5 = b + 96 | 4
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	fo = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[17])))
	if D == 0 {
		de = C
		df = I
		goto bj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c6 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c6 + 1
bk:
	at = m.Env.PyObject_Vectorcall(m, I, c5, c4, D)
	a = m.M
	if C == 0 {
		goto E
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto E
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c9 {
		goto ai
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = da
	if da != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	db = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	if at != 0 {
		goto bl
	}
	dd = 0
	de = dd
	df = dd
bj:
	h = de
	i = f
	n = d
	j = df
	k = 856
	l = e
	goto a
bg:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bm
	}
	fj = m.G20
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cY, fk)
	a = m.M
	if fl == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	cZ = Fn278(m, aX)
	a = m.M
	if cZ == 0 {
		goto R
	}
	t = cZ
	goto ah
bh:
	aY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c0 + 1
bn:
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c1 + 1
bo:
	c2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c2 {
		goto ak
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c3
	if c3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	C = aZ
	I = aY
	c4 = 2
	c5 = b + 96
	goto bi
bl:
	dg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dg {
		p = f
		q = O
		goto g
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dh
	if dh != 0 {
		p = f
		q = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = f
	q = O
	goto g
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bu, eh, aS, aT, bv, aU, bw, aV, ei, ej, bx, ek, by, el int32
	var bz, aW, em, aw, en, eo, ep, ax, bA, bB, ay, bC, aX, aY, bD, eq int32
	var bE, er, bF, p, E, aZ, bG, es, z, bH, Y, et, bI, bJ, bK, eu int32
	var ev, ew, az, bL, bM, bN, bO, bP, ex, ey, d, bQ, bR, ez, bS, a0 int32
	var bT, bU, bV, eA, eB, a1, a2, e, eC, bW, eD, eE, eF, eG, eH, bX int32
	var bY, bZ, F, b0, eI, a3, b1, eJ, eK, a4, h, ac, ad, ae, eL, a5 int32
	var G, eM, b2, a6, b3, a7, b4, eN, H, t, q, b5, w, b6, b7, eO int32
	var eP, I, b8, a8, b9, ca, cb, cc, cd, eQ, eR, eS, a9, eT, eU, ce int32
	var eV, cf, eW, eX, eY, eZ, Z, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var x, A, aA, cp, e0, i, e1, J, e2, v, e3, e4, e5, af, ba, bb int32
	var cq, cr, bc, bd, cs, be, e6, bf, ct, e7, cu, bg, cv, bh, bi, cw int32
	var cx, bj, cy, e8, u, aB, e9, fa, cz, cA, ag, ah, cB, aC, cC, cD int32
	var cE, cF, fb, cG, cH, aD, cI, cJ, cK, aE, cL, cM, cN, aF, cO, cP int32
	var cQ, aG, cR, cS, cT, cU, cV, fc, fd, cW, cX, fe, cY, ff, cZ, c0 int32
	var fg, c1, c2, c3, c4, c5, f, g, B, C, c, K, fh, bk, L, fi int32
	var c6, bl, c7, bm, c8, fj, N, r, s, c9, fk, aa, da, fl, fm, db int32
	var O, dc, dd, fn, de, df, dg, dh, di, dj, dk, dl, dm, dn, fo, ab int32
	var bn, fp, fq, bo, do, dp, fr, aH, dq, dr, ds, aI, dt, du, bp, ai int32
	var fs, P, D, ft, dv, fu, fv, fw, fx, fy, bq, dw, br, dx, fz, dy int32
	var bs, dz, fA, fB, bt, fC, aJ, dA, aK, dB, dC, dD, dE, aL, dF, dG int32
	var dH, dI, dJ, dK, dL, aM, dM, dN, dO, dP, aj, ak, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j, k, l, n, o, aN, dY, dZ, aO, d0, d1, al int32
	var am, an, ao, ap, aP, d2, d3, fD, Q, R, S, T, aq, ar, as, at int32
	var d4, d5, U, y, V, W, X, d6, d7, d8, d9, ea, eb, aQ, ec, ed int32
	var aR, ee, ef, au, av int32
	var fE int64
	_, _, _ = ep, et, ew
	eg = m.G0
	b = eg - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bu = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eh
	fE = *(*int64)(unsafe.Add(a, uint32(bu)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	if l3 == 0 {
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aS < 0 {
		goto m
	}
	if aS == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 12494
	et = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto am
	}
	bI = Y + 7696
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	if l2 < 1 {
		goto ao
	}
	bJ = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	if l2 < 1 {
		goto aq
	}
	bK = Y + 29060
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK
	eu = m.G16
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_Format(m, ev, Y+106516, b)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if az == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
n:
	bN = m.G1
	Fn2591(m, bN+12472, 925, bN+2886)
	a = m.M
	au = b
	av = 0
g:
	m.G0 = au + 96
	return av
h:
	if U == 0 {
		goto o
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto o
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	if X == 0 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto p
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	if W == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+64))
	if aQ == 0 {
		goto r
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ec {
		goto r
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed
	if ed != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(y)+68))
	if aR == 0 {
		au = y
		av = V
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		au = y
		av = V
		goto g
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef
	if ef != 0 {
		au = y
		av = V
		goto g
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	au = y
	av = V
	goto g
s:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		U = aq
		y = b
		V = ar
		W = as
		X = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = aq
	y = b
	V = ar
	W = as
	X = at
	goto h
d:
	if z == 0 {
		U = Q
		y = b
		V = R
		W = S
		X = T
		goto h
	}
	aq = Q
	ar = R
	as = S
	at = T
	goto s
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	fD = m.G1
	Fn2591(m, fD+12472, ap, al)
	a = m.M
	Q = am
	R = 0
	S = an
	T = ao
	goto d
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	bP = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	d = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ez = m.G1
	bS = ez + 2886
	if d != 0 {
		goto au
	}
	a0 = 0
	j = bS
	k = a0
	l = a0
	n = a0
	o = 933
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto u
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dY {
		goto u
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dZ
	if dZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1
	if d1 != 0 {
		al = j
		am = k
		an = l
		ao = n
		ap = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	al = j
	am = k
	an = l
	ao = n
	ap = o
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[22])))
	z = Fn2583(m, es, b+76, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if z != 0 {
		goto as
	}
	bH = 0
	al = bG + 2886
	am = bH
	an = aZ
	ao = bH
	ap = 932
	goto e
T:
	switch l2 + -1 {
	case 0:
		aX = 0
		goto X
	case 1:
		goto av
	default:
		goto al
	}
m:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
U:
	aV = 0
	ei = m.G1
	ej = Fn2694(m, l3, l1+l2<<2, b+72, aV, b+64, l2, aS, ei+12494, aV)
	a = m.M
	if ej < aV {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bx != 0 {
		aW = bx
		goto aw
	}
	ek = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < by {
		goto ax
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = by + 1
ax:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	aW = bz
aw:
	if l2 != 0 {
		p = aW
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if em != 0 {
		p = aW
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw + 12494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw + 107136
	en = m.G16
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_Format(m, eo, aw+106516, b+32)
	a = m.M
	goto m
V:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bw {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bw + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	goto U
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bv {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bv + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	goto V
X:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bD {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bD + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	if aX != 0 {
		p = aX
		goto i
	}
	eq = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < bE {
		goto aB
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = bE + 1
aB:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	p = bF
	goto i
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	aX = ay
	goto X
am:
	bI = Y + 8377
	goto an
ao:
	bJ = 1
	goto ap
aq:
	bK = Y + 107136
	goto ar
au:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bT
	if d != z {
		goto aD
	}
	bU = 0
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if bV <= 1073741823 {
		goto aE
	}
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+87)))
	if eB&4 != 0 {
		goto aF
	}
	a1 = 0
	f = a1
	g = a1
	B = bT
	C = a1
	c = d
c:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bk = fh
aG:
	L = *(*int32)(unsafe.Add(a, uint32(bk)))
	if L == 0 {
		goto aH
	}
	fi = m.G5
	if L != fi {
		goto aI
	}
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c6 != 0 {
		bk = c6
		goto aG
	}
	bl = 0
	N = bl
	r = bl
	s = bl
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c9 {
		aa = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c9 + 1
	fk = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aa = fk
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	da = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[24])))
	db = 0
	O = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if aa == db {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dc {
		goto v
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dd
	if dd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	fn = m.G1
	if O == 0 {
		goto aL
	}
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	if r == dg {
		goto w
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto w
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	dj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dj {
		goto x
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dk
	if dk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if s == 0 {
		goto y
	}
	dl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dl {
		goto y
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dm
	if dm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		ab = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dn + 1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ab = fo
aM:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[25])))
	bo = m.Env.PyObject_VectorcallMethod(m, fq, b+72, int32(-2147483647), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	if ab == bn {
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < do {
		goto z
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dp
	if dp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fr = m.G1
	if bo != 0 {
		goto aN
	}
	j = fr + 2886
	k = c
	l = f
	n = g
	o = 953
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(p))) = bV + 1
	aq = d
	ar = p
	as = 0
	at = bU
	goto s
Z:
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	j = dS
	k = dT
	l = dU
	n = dV
	o = dW
	goto b
aF:
	a2 = 0
	e = Fn2708(m, d, a2, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	eC = m.G1
	bW = 938
	if e == 0 {
		j = eC + 2886
		k = d
		l = a2
		n = 0
		o = bW
		goto b
	}
	eD = m.G26
	if e == eD {
		goto aa
	}
	eE = m.G14
	if e == eE {
		goto aa
	}
	eF = m.G5
	if e != eF {
		goto aO
	}
aa:
	eG = m.G26
	bZ = base.B2i32(e == eG)
aP:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if bZ != 0 {
		goto aQ
	}
	if 1073741823 < F {
		goto ab
	}
	b0 = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b0
	if b0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eI = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[23])))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		a4 = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[23])))
	a4 = eK
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	h = a4
j:
	if d != 0 {
		goto aS
	}
	ac = 933
aT:
	if d != 0 {
		goto aU
	}
	ad = bS
aV:
	ae = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	a5 = eL
aW:
	G = *(*int32)(unsafe.Add(a, uint32(a5)))
	if G == 0 {
		goto aX
	}
	eM = m.G5
	if G != eM {
		goto aY
	}
aX:
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if b2 != 0 {
		a5 = b2
		goto aW
	}
	a6 = 0
	H = a6
	t = a6
	q = a6
aZ:
	b5 = 0
	w = Fn2708(m, d, 2, b5)
	a = m.M
	if w != 0 {
		goto a0
	}
	x = 0
	A = 943
ac:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if cp == aA {
		i = b5
		goto a1
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	i = e0
a1:
	e1 = m.G52
	J = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = m.G56
	if i == J {
		goto A
	}
	v = *(*int32)(unsafe.Add(a, uint32(e2)))
	if i == v {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+84))
	if -1 < e4 {
		goto ad
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if e5&64 == 0 {
		goto ad
	}
	if J == 0 {
		goto a2
	}
	af = 1
	if i == J {
		u = af
		goto a
	}
	if i == v {
		u = af
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ba != 0 {
		goto a3
	}
	bb = i
a4:
	if bb == 0 {
		goto a5
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if cq != J {
		bb = cq
		goto a4
	}
	u = af
a:
	aB = u
B:
	cz = aB
a6:
	if cz == 0 {
		ah = A
		goto a7
	}
A:
	cA = m.G1
	Fn2591(m, cA+12472, A, cA+2886)
	a = m.M
	Fn2705(m, ae, b+92, b+84, b+88)
	a = m.M
	ag = Fn2708(m, d, 2, 0)
	a = m.M
	if ag != 0 {
		goto a8
	}
	ah = 946
a7:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = H
	if aC == 0 {
		goto C
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto C
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	if cD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
C:
	if q == 0 {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	fb = m.G1
	if t != 0 {
		goto a9
	}
	j = fb + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
aO:
	eH = m.G1
	bX = 0
	bY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bX <= bY {
		bZ = bY
		goto aP
	}
	j = eH + 2886
	k = d
	l = bX
	n = 0
	o = bW
	goto b
aQ:
	if !(F < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if F == 1073741823 {
		h = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		h = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = e
	goto j
aS:
	ac = 0
	goto aT
aU:
	ad = 0
	goto aV
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = b3 + 1
ba:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
bb:
	eN = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	t = eN
	q = a7
	goto aZ
ae:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = c2
	g = h
	B = c3
	C = c4
	c = c5
	goto c
a0:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b6 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 + 1
bc:
	b7 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	I = m.Env.PyObject_VectorcallMethod(m, eP, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b8 < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
E:
	if I != 0 {
		goto be
	}
	x = 0
	A = 943
	goto ac
bd:
	a8 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = a8
bg:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto E
bf:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto E
	}
	ca = b9
	goto bg
be:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = b + 76
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[27])))
	eS = m.G33
	a9 = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	if eR != a9 {
		goto bh
	}
	ce = 24
bi:
	eV = m.G33
	cf = *(*int32)(unsafe.Add(a, uint32(eV+ce)))
	if cf == 0 {
		goto af
	}
	eW = m.G33
	eX = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, eW, cd, -2147483646, 0)
	a = m.M
	Z = eX
bj:
	if Z != 0 {
		goto bk
	}
	x = I
	A = 944
	goto ac
af:
	eY = m.G33
	eZ = m.Env.PyObject_VectorcallDict(m, eY, cd, int32(-2147483646), int32(0))
	a = m.M
	Z = eZ
	goto bj
bh:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+85)))
	if eT&8 == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ce = eU
	goto bi
bk:
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	if q == ci {
		goto F
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto F
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	if H == 0 {
		goto G
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if t == 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		f = I
		g = h
		B = ac
		C = ad
		c = Z
		goto c
	}
	c2 = I
	c3 = ac
	c4 = ad
	c5 = Z
	goto ae
a9:
	ff = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if cZ <= 1073741823 {
		goto bl
	}
	j = ff + 2886
	k = d
	l = x
	n = h
	o = ah
	goto b
a8:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ah
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD == 0 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
H:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aE == cK {
		goto I
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto I
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cM
	if cM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
I:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aF == cN {
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto J
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = H
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cR
	if aG == cR {
		goto K
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cS {
		goto K
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cT
	if cT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	if q == 0 {
		goto L
	}
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto L
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	fc = m.G1
	if t != 0 {
		goto bm
	}
	f = x
	g = h
	B = A
	C = fc + 2886
	c = ag
	goto c
ad:
	e9 = m.Env.PyErr_GivenExceptionMatches(m, i, J)
	a = m.M
	if e9 != 0 {
		goto A
	}
	fa = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	cz = fa
	goto a6
a2:
	cu = 1
	if i == v {
		u = cu
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if bg == 0 {
		goto bn
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if 1 <= cv {
		goto bo
	}
	aB = 0
	goto B
a5:
	e6 = m.G23
	if J == e6 {
		u = af
		goto a
	}
	bf = i
bp:
	if bf == 0 {
		goto bq
	}
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+128))
	if ct != v {
		bf = ct
		goto bp
	}
	u = af
	goto a
a3:
	cr = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if !(1 <= cr) {
		aB = 0
		goto B
	}
	bc = ba + 16
	bd = cr + -1
br:
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = base.B2i32(cs == J) | base.B2i32(cs == v)
	if be != 0 {
		u = be
		goto a
	}
	if bd != 0 {
		bc = bc + 4
		bd = bd + -1
		goto br
	}
	u = be
	goto a
bq:
	e7 = m.G23
	aB = base.B2i32(v == e7)
	goto B
bn:
	bj = i
bs:
	if bj == 0 {
		goto bt
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bj)+128))
	if cy != v {
		bj = cy
		goto bs
	}
	u = cu
	goto a
bo:
	bh = bg + 16
	bi = cv + -1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(bh)))
	cx = base.B2i32(cw == v)
	if cw == v {
		u = cx
		goto a
	}
	if bi != 0 {
		bh = bh + 4
		bi = bi + -1
		goto bu
	}
	u = cx
	goto a
bt:
	e8 = m.G23
	u = base.B2i32(v == e8)
	goto a
bm:
	fd = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(cW <= 1073741823) {
		f = x
		g = h
		B = A
		C = fd + 2886
		c = ag
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cX
	fe = m.G1
	cY = fe + 2886
	if cX == 0 {
		c2 = x
		c3 = A
		c4 = cY
		c5 = ag
		goto ae
	}
	f = x
	g = h
	B = A
	C = cY
	c = ag
	goto c
bl:
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	fg = m.G1
	c1 = fg + 2886
	if c0 != 0 {
		j = c1
		k = d
		l = x
		n = h
		o = ah
		goto b
	}
	dS = c1
	dT = d
	dU = x
	dV = h
	dW = ah
	dX = t
	goto Z
aI:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c7 + 1
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c8 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c8 + 1
bw:
	fj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	N = L
	r = bm
	s = fj
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Q = c
	R = bo
	S = f
	T = g
	goto d
aL:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aH == 0 {
		goto M
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == ds {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	ai = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fs = m.G56
	if ai == bp {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	D = *(*int32)(unsafe.Add(a, uint32(fs)))
	if P != D {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = 0
	aK = ai
by:
	dB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dB {
		goto O
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dD + 1
bz:
	dE = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = N
	if aL == 0 {
		goto P
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dF {
		goto P
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dG
	if dG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	if r == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	if s != 0 {
		goto bA
	}
	Q = c
	R = p
	S = f
	T = g
	goto d
k:
	dL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = N
	if aM == 0 {
		goto R
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	if r == 0 {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	if O != 0 {
		goto bB
	}
	aj = 949
bC:
	if O != 0 {
		goto bD
	}
	ak = fn + 2886
bE:
	if s != 0 {
		goto bF
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
bx:
	ft = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ft)+84))
	if dv&67108864 == 0 {
		goto bG
	}
	fu = Fn2704(m, P, D)
	a = m.M
	bt = fu
ai:
	if bt == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aJ = fC
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = dA
	if aJ == dA {
		goto O
	}
	aK = aJ
	goto by
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+84))
	if -1 < fw {
		goto l
	}
	if -1 < dv {
		goto l
	}
	fx = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if fx&1073741824 == 0 {
		goto l
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if fy&64 == 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)+172))
	if bq == 0 {
		goto bH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if dw < 1 {
		goto k
	}
	br = bq + 16
	dx = dw
bI:
	fz = *(*int32)(unsafe.Add(a, uint32(br)))
	if fz == D {
		aJ = ai
		goto aj
	}
	dy = dx + -1
	if dy == 0 {
		goto k
	}
	br = br + 4
	dx = dy
	goto bI
l:
	fB = m.Env.PyErr_GivenExceptionMatches(m, P, D)
	a = m.M
	bt = fB
	goto ai
bH:
	bs = P
bJ:
	if bs == 0 {
		goto bK
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dz != D {
		bs = dz
		goto bJ
	}
	aJ = ai
	goto aj
bK:
	fA = m.G23
	bt = base.B2i32(D == fA)
	goto ai
bA:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dJ <= 1073741823) {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dK
	if dK != 0 {
		Q = c
		R = p
		S = f
		T = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = c
	R = p
	S = f
	T = g
	goto d
bB:
	aj = B
	goto bC
bD:
	ak = C
	goto bE
bF:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(dQ <= 1073741823) {
		j = ak
		k = c
		l = f
		n = g
		o = aj
		goto b
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR == 0 {
		dS = ak
		dT = c
		dU = f
		dV = g
		dW = aj
		dX = s
		goto Z
	}
	j = ak
	k = c
	l = f
	n = g
	o = aj
	goto b
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, eF, b, eG, bj, bk, bQ, eH, eI, w, aL, eJ, eK, eL, aM, bR int32
	var q, bS, bT, eM, bl, eN, aa, bU, aN, eO, eP, eQ, bV, bW, bX, eR int32
	var eS, eT, bY, r, eU, eV, bm, bn, bZ, b0, b1, b2, J, ab, b3, b4 int32
	var l, b5, b6, b7, b8, b9, ca, cb, cc, eW, bo, cd, eX, eY, ac, ce int32
	var eZ, bp, e0, ad, cf, cg, e1, e2, e3, ch, s, e4, e5, bq, br, ci int32
	var cj, ck, cl, K, ae, cm, cn, n, co, cp, cq, cr, cs, e6, e7, ct int32
	var cu, cv, cw, aO, cx, e8, cy, e9, bs, aP, aQ, aR, cz, aS, g, af int32
	var cA, c, k, e, f, fa, fb, cB, fc, bt, cC, bu, cD, cE, bv, bw int32
	var cF, cG, fd, fe, ff, bx, cH, cI, fg, cJ, fh, cK, fi, fj, fk, fl int32
	var cL, fm, fn, fo, cM, cN, by, i, o, cO, fp, fq, cP, cQ, aT, cR int32
	var fr, cS, bz, cT, cU, ag, fs, ft, fu, fv, cV, cW, fw, fx, fy, aU int32
	var cX, bA, cY, bB, cZ, c0, ah, ai, c1, c2, p, c3, c4, fz, bC, t int32
	var aj, fA, fB, c5, c6, c7, c8, c9, d, j, da, db, dc, dd, fC, de int32
	var fD, fE, fF, fG, ak, bD, df, dg, fH, dh, fI, fJ, fK, fL, fM, di int32
	var fN, dj, fO, al, dk, fP, dl, dm, fQ, fR, L, bE, dn, do, dp, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, dq, dr, f3, N, am, ds int32
	var dt, f4, du, f5, f6, f7, an, bF, dv, dw, f8, dx, f9, ga, gb, gc int32
	var gd, dy, ge, dz, gf, ao, dA, gg, dB, dC, gh, gi, dD, bG, gj, dE int32
	var dF, gk, gl, gm, gn, gp, gq, gr, gs, dG, dH, gt, h, dI, dJ, gu int32
	var gv, O, gw, ap, bH, dK, bI, dL, dM, dN, dO, aq, dP, dQ, bJ, bK int32
	var bL, gx, gy, bM, dR, bN, gz, dS, gA, gB, ar, dT, aV, dU, gC, dV int32
	var gD, dW, gE, dX, gF, gG, as, at, au, dY, dZ, d0, d1, d2, d3, gH int32
	var d4, d5, gI, gJ, gK, P, u, Q, R, S, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, av, aw, ax, ay, az, aA, aB, aC, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, ef, eg, x, y, z, A, B, C, D, E, F int32
	var eh, ei, ej, ek, el, em, aD, aE, aF, aG, aH, aI, en, eo, bO, a6 int32
	var a7, a8, a9, ba, bb, ep, T, U, V, W, X, Y, bc, bd, be, bf int32
	var bg, bh, eq, er, G, Z, v, H, I, es, et, eu, ev, ew, ex, bi int32
	var ey, ez, eA, aJ, aK int32
	var gL, gM, gN, eB, eC, gO, gP, eD, eE int64
	var gQ, gR, gS float64
	_, _, _, _, _ = eL, eQ, fv, fy, gK
	bP = 0
	eF = m.G0
	b = eF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	eG = m.G1
	gL = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gL
	if l3 == bP {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto b
	}
	if bj == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN + 107136
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_Format(m, eP, aN+106516, b+48)
	a = m.M
b:
	eA = m.G1
	Fn3061(m, eA+22426, 193, eA+1860)
	a = m.M
	aJ = b
	aK = 0
g:
	m.G0 = aJ + 112
	return aK
h:
	if I == 0 {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto p
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if G == 0 {
		goto q
	}
	eu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eu {
		goto q
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ev
	if ev != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	ew = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bi == 0 {
		aJ = v
		aK = H
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ey {
		aJ = v
		aK = H
		goto g
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ez
	if ez != 0 {
		aJ = v
		aK = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aJ = v
	aK = H
	goto g
J:
	eq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eq {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = er
	if er != 0 {
		G = bc
		Z = bd
		v = be
		H = bg
		I = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	G = bc
	Z = bd
	v = be
	H = bg
	I = bh
	goto h
d:
	if W == 0 {
		G = T
		Z = U
		v = V
		H = X
		I = Y
		goto h
	}
	bc = T
	bd = U
	be = V
	bf = W
	bg = X
	bh = Y
	goto J
i:
	ep = m.G1
	Fn3061(m, ep+22426, ba, ep+1860)
	a = m.M
	T = a6
	U = a7
	V = a8
	W = a9
	X = 0
	Y = bb
	goto d
K:
	bO = 0
	a6 = bO
	a7 = q
	a8 = b
	a9 = bO
	ba = 195
	bb = bO
	goto i
r:
	eU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eV = m.G32
	if eU == eV {
		goto am
	}
	J = 0
	ab = r
	b3 = b + 108
	b4 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	l = Fn3059(m, ab, b3, b4)
	a = m.M
	if J == 0 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	b9 = 0
	if l != 0 {
		goto ao
	}
	ca = 0
	a6 = ca
	a7 = q
	a8 = b
	a9 = ca
	ba = 195
	bb = b9
	goto i
ap:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aq
	}
	eR = m.G20
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, bX, eS)
	a = m.M
	if eT == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	bY = Fn3064(m, bl)
	a = m.M
	if bY == 0 {
		goto K
	}
	r = bY
	goto r
ar:
	if w == 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
t:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bS + 1
as:
	bT = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[29])))
	bl = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[30])))
	eN = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eM, bl, eN)
	a = m.M
	if aa == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bU {
		r = aa
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bU + 1
	r = aa
	goto r
G:
	if l2 != 1 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	q = aM
	goto t
H:
	eH = m.G1
	eI = Fn3150(m, l3, l1+l2<<2, b+104, b+100, l2, bj, eH+22438)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eI < 0 {
		goto ar
	}
	if l2 != 0 {
		q = w
		goto t
	}
	if w != 0 {
		q = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 22438
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aL + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL + 107136
	eJ = m.G16
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_Format(m, eK, aL+106516, b+80)
	a = m.M
	goto b
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bQ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bQ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto H
am:
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
av:
	b0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b0 + 1
aw:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b1 {
		goto M
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b2
	if b2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	J = bn
	ab = bm
	b3 = b + 104
	b4 = 2
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cb {
		goto N
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cc
	if cc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	eW = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[31])))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		ac = bo
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[31])))
	ac = eY
ax:
	ce = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[29])))
	bp = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[32])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, eZ, bp, e0)
	a = m.M
	if ad == 0 {
		goto ay
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		s = ad
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	s = ad
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = m.G32
	if e4 == e5 {
		goto az
	}
	K = 0
	ae = s
	cm = b + 108
	cn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	n = Fn3059(m, ae, cm, cn)
	a = m.M
	if K == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto u
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		goto P
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	if n != 0 {
		goto aB
	}
	en = 198
	eo = 0
aC:
	a6 = 0
	a7 = l
	a8 = b
	a9 = ac
	ba = en
	bb = eo
	goto i
Q:
	en = 198
	eo = b9
	goto aC
ay:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aD
	}
	e1 = m.G20
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, cg, e2)
	a = m.M
	if e3 == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ch = Fn3064(m, bp)
	a = m.M
	if ch == 0 {
		goto Q
	}
	s = ch
	goto O
az:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aE:
	cj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cj {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cj + 1
aF:
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	K = br
	ae = bq
	cm = b + 104
	cn = 2
	goto aA
aB:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e6 = m.G11
	if cs == e6 {
		goto aG
	}
	e7 = m.G13
	if cs != e7 {
		goto aH
	}
aG:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if ct <= 1073741823 {
		goto aI
	}
	aS = 0
	g = n
	af = 0
v:
	cA = 0
	c = ac
	k = aS
	e = cA
	f = cA
a:
	if af != 0 {
		goto aJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fb = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa != fb {
		goto aK
	}
	if cB <= k {
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(fc+k<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cC < 1073741824 {
		cE = cC
		bv = bt
		goto S
	}
	bw = bt
T:
	i = bw
	o = k + 1
aL:
	cO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fp = m.G13
	if cO == fp {
		goto aM
	}
	fq = m.G11
	if cO != fq {
		goto aN
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cP != 2 {
		ag = cP
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cR {
		cS = cQ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cR + 1
	fr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cS = fr
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if cT <= 1073741823 {
		bB = bz
		cZ = cT
		c0 = aT
		goto V
	}
	ah = bz
	ai = aT
W:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		d = ah
		j = ai
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 == 0 {
		c7 = ah
		c8 = i
		c9 = ai
		goto X
	}
	d = ah
	j = ai
k:
	if e == 0 {
		goto w
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dc {
		goto x
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dd
	if dd != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	fC = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[33])))
	if d == de {
		goto y
	}
	fD = m.G5
	if d == fD {
		goto aP
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = m.G33
	if fE != fF {
		goto aQ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fG != 1 {
		goto Y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bD = ak & 32
	df = int32(uint32(ak)>>2) & 7
	if df == 1 {
		goto aR
	}
	if df != 2 {
		goto aS
	}
	if bD == 0 {
		goto aT
	}
	if ak&64 != 0 {
		goto aU
	}
	dg = 28
aV:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(d+dg))))
	al = fH
l:
	if al == 40 {
		goto y
	}
Y:
	f4 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[34])))
	if d == du {
		goto z
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f6 = m.G33
	if f5 != f6 {
		goto aW
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f7 != 1 {
		k = o
		e = j
		f = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = an & 32
	dv = int32(uint32(an)>>2) & 7
	if dv == 1 {
		goto aX
	}
	if dv != 2 {
		goto aY
	}
	if bF == 0 {
		goto aZ
	}
	if an&64 != 0 {
		goto a0
	}
	dw = 28
a1:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dw))))
	ao = f8
m:
	if ao != 41 {
		k = o
		e = j
		f = d
		goto a
	}
z:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = m.G27
	gi = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[35])))
	if dC != gh {
		goto a2
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG&1 == 0 {
		goto a3
	}
	gj = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	h = gj
e:
	if h != 0 {
		goto a4
	}
	as = c
	at = 202
	au = 0
n:
	dY = 0
	av = as
	aw = dY
	ax = at
	ay = j
	az = d
	aA = dY
	aB = g
	aC = au
A:
	if aB == 0 {
		x = av
		y = aw
		z = b
		A = ax
		B = ay
		C = az
		D = l
		E = aA
		F = aC
		goto B
	}
	aW = av
	aX = aw
	aY = b
	aZ = ax
	a0 = ay
	a1 = az
	a2 = l
	a3 = aA
	a4 = aB
	a5 = aC
a5:
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ef {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eg
	if eg != 0 {
		x = aW
		y = aX
		z = aY
		A = aZ
		B = a0
		C = a1
		D = a2
		E = a3
		F = a5
		goto B
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	x = aW
	y = aX
	z = aY
	A = aZ
	B = a0
	C = a1
	D = a2
	E = a3
	F = a5
B:
	if E == 0 {
		goto C
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto C
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if y == 0 {
		goto D
	}
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ej {
		goto D
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ek
	if ek != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if F == 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		aD = x
		aE = z
		aF = A
		aG = B
		aH = C
		aI = D
		goto o
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aD = x
	aE = z
	aF = A
	aG = B
	aH = C
	aI = D
o:
	a6 = aH
	a7 = aI
	a8 = aE
	a9 = aD
	ba = aF
	bb = aG
	goto i
Z:
	av = d8
	aw = d9
	ax = ea
	ay = eb
	az = ec
	aA = ed
	aB = ee
	aC = 0
	goto A
c:
	d6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d6 {
		goto aa
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d7
	if d7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	d8 = P
	d9 = 0
	ea = 198
	eb = Q
	ec = R
	ed = 0
	ee = S
	goto Z
ab:
	if 1073741823 < bs {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	cz = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cz
	if cz != 0 {
		aS = aP
		g = aQ
		af = aR
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = aP
	g = aQ
	af = aR
	goto v
aH:
	cw = 0
	aO = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aO != 0 {
		goto a6
	}
	cx = 0
	P = ac
	u = n
	Q = cw
	R = cx
	S = cx
	goto c
aI:
	cu = ct + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	cv = 0
	bs = cu
	aP = cv
	aQ = n
	aR = cv
	goto ab
a6:
	e8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(e8)+112))
	if cy == 0 {
		P = ac
		u = n
		Q = cw
		R = 0
		S = aO
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bs = e9
	aP = -1
	aQ = aO
	aR = cy
	goto ab
ac:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d0 {
		goto ad
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d1
	if d1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	d2 = 198
	d3 = 0
	gH = Fn3163(m)
	a = m.M
	if gH != 0 {
		d8 = c
		d9 = d3
		ea = d2
		eb = e
		ec = f
		ed = t
		ee = g
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dZ
	d4 = m.G1
	if t != 0 {
		goto a7
	}
	d5 = 29060
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4 + d5
	gI = m.G34
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, d4+55638, b+32)
	a = m.M
	av = c
	aw = d3
	ax = d2
	ay = e
	az = f
	aA = t
	aB = g
	aC = 0
	goto A
a9:
	gC = m.G14
	dV = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < dV {
		goto ba
	}
	gD = m.G14
	*(*int32)(unsafe.Add(a, uint32(gD))) = dV + 1
ba:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	gE = m.G14
	if dW <= 1073741823 {
		goto bb
	}
	T = d
	U = l
	V = b
	W = h
	X = gE
	Y = j
	goto d
j:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		goto ae
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	if cI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ae:
	fg = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[31])))
	fh = m.G26
	if c != cJ {
		goto bc
	}
	T = f
	U = l
	V = b
	W = c
	X = fh
	Y = e
	goto d
aJ:
	cF = m.T0[af].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cF != 0 {
		i = cF
		o = k
		goto aL
	}
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto j
	}
	fd = m.G15
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = Fn3083(m, cG, fe)
	a = m.M
	if ff != 0 {
		goto bd
	}
	bx = 0
	aW = c
	aX = bx
	aY = b
	aZ = 198
	a0 = e
	a1 = f
	a2 = l
	a3 = bx
	a4 = g
	a5 = bx
	goto a5
S:
	*(*int32)(unsafe.Add(a, uint32(bv))) = cE + 1
	bw = bv
	goto T
aK:
	if cB <= k {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+16+k<<2)))
	cD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cD {
		bw = bu
		goto T
	}
	cE = cD
	bv = bu
	goto S
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bc:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = m.G27
	if cK != fi {
		goto be
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	fk = m.G14
	fl = m.G26
	if fj&1 != 0 {
		goto bf
	}
	cL = fk
bg:
	by = cL
af:
	bc = f
	bd = l
	be = b
	bf = c
	bg = by
	bh = e
	goto J
bh:
	aD = c
	aE = b
	aF = 205
	aG = e
	aH = f
	aI = l
	goto o
be:
	fm = m.G25
	if cK != fm {
		goto bi
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fn = m.G14
	fo = m.G26
	if base.F64_eq(gQ, float64(0)) != 0 {
		goto bj
	}
	cM = fn
bk:
	by = cM
	goto af
bf:
	cL = fl
	goto bg
bi:
	cN = m.Env.PyObject_RichCompare(m, c, cJ, int32(2))
	a = m.M
	if cN == 0 {
		goto bh
	}
	by = cN
	goto af
bj:
	cM = fo
	goto bk
X:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c7
	j = c9
	goto k
aN:
	p = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if p == 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto ag
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	t = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if t != 0 {
		goto bl
	}
	dZ = 0
	goto ac
V:
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
	ah = bB
	ai = c0
	goto W
bm:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cX {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cX + 1
bn:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= cY {
		ah = bA
		ai = aU
		goto W
	}
	bB = bA
	cZ = cY
	c0 = aU
	goto V
U:
	if ag < 3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fs = m.G1
	ft = m.G34
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, fs+106600, b)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cU == 2 {
		goto bm
	}
	ag = cU
	goto U
bo:
	if ag < 0 {
		P = c
		u = i
		Q = e
		R = f
		S = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	cV = m.G1
	if ag == 1 {
		goto bp
	}
	cW = 29060
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV + cW
	fw = m.G34
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_Format(m, fx, cV+55638, b+16)
	a = m.M
	P = c
	u = i
	Q = e
	R = f
	S = g
	goto c
bp:
	cW = 107136
	goto bq
bl:
	aj = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aj == 0 {
		dZ = 1
		goto ac
	}
	fA = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fB = Fn3159(m, fA, 2)
	a = m.M
	if !(0 <= fB) {
		av = c
		aw = aj
		ax = 198
		ay = e
		az = f
		aA = t
		aB = g
		aC = p
		goto A
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		d = aj
		j = t
		goto k
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		d = aj
		j = t
		goto k
	}
	c7 = aj
	c8 = p
	c9 = t
	goto X
E:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dt
	if dt != 0 {
		c = am
		k = o
		e = j
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = am
	k = o
	e = j
	f = d
	goto a
f:
	if N != 0 {
		am = N
		goto E
	}
	as = c
	at = 200
	au = 0
	goto n
br:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if do != 0 {
		goto bs
	}
	dr = dq
bt:
	f3 = m.Env.PyLong_FromLong(m, dr+1)
	a = m.M
	N = f3
	goto f
aP:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[34])))
	f2 = m.G5
	if f1 != f2 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
y:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = m.G27
	fR = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[35])))
	if dm != fQ {
		goto bu
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bE&1 == 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dn {
		am = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dn + 1
	am = L
	goto E
aQ:
	dk = 0
	fP = m.Env.PyObject_RichCompare(m, d, de, int32(2))
	a = m.M
	dl = Fn3167(m, fP)
	a = m.M
	if dk <= dl {
		goto bw
	}
	as = c
	at = 199
	au = dk
	goto n
aS:
	if bD == 0 {
		goto bx
	}
	if ak&64 != 0 {
		goto by
	}
	di = 28
bz:
	dj = d + di
bA:
	fO = *(*int32)(unsafe.Add(a, uint32(dj)))
	al = fO
	goto l
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	al = fM
	goto l
aR:
	if bD == 0 {
		goto bB
	}
	if ak&64 != 0 {
		goto bC
	}
	dh = 28
bD:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(d+dh))))
	al = fI
	goto l
aU:
	dg = 20
	goto aV
bB:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	al = fK
	goto l
bC:
	dh = 20
	goto bD
bx:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dj = fN
	goto bA
by:
	di = 20
	goto bz
bw:
	if dl == 0 {
		goto Y
	}
	goto y
bu:
	fX = m.G25
	if dm != fX {
		goto bE
	}
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fY = m.Env.PyFloat_FromDouble(m, base.F64_add(gR, float64(1)))
	a = m.M
	N = fY
	goto f
bv:
	do = bE & 2
	dp = int32(uint32(bE) >> 3)
	if dp == 1 {
		goto br
	}
	if dp != 2 {
		goto bF
	}
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eB = gM<<30 | gN
	if do != 0 {
		goto bG
	}
	eC = eB
bH:
	fS = m.Env.PyLong_FromLongLong(m, eC+1)
	a = m.M
	N = fS
	goto f
bF:
	fT = m.G27
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+48))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	N = fW
	goto f
bG:
	eC = 0 - eB
	goto bH
bE:
	fZ = m.Env.PyNumber_InPlaceAdd(m, c, L)
	a = m.M
	N = fZ
	goto f
bs:
	dr = 0 - dq
	goto bt
aW:
	dA = 0
	gg = m.Env.PyObject_RichCompare(m, d, du, int32(2))
	a = m.M
	dB = Fn3167(m, gg)
	a = m.M
	if dA <= dB {
		goto bI
	}
	as = c
	at = 201
	au = dA
	goto n
aY:
	if bF == 0 {
		goto bJ
	}
	if an&64 != 0 {
		goto bK
	}
	dy = 28
bL:
	dz = d + dy
bM:
	gf = *(*int32)(unsafe.Add(a, uint32(dz)))
	ao = gf
	goto m
aZ:
	gc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(gc))))
	ao = gd
	goto m
aX:
	if bF == 0 {
		goto bN
	}
	if an&64 != 0 {
		goto bO
	}
	dx = 28
bP:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+dx))))
	ao = f9
	goto m
a0:
	dw = 20
	goto a1
bN:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+28))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	ao = gb
	goto m
bO:
	dx = 20
	goto bP
bJ:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dz = ge
	goto bM
bK:
	dy = 20
	goto bL
bI:
	if dB == 0 {
		k = o
		e = j
		f = d
		goto a
	}
	goto z
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dE != 0 {
		goto bR
	}
	dH = dG
bS:
	gt = m.Env.PyLong_FromLong(m, dH+-1)
	a = m.M
	h = gt
	goto e
a2:
	gq = m.G25
	if dC != gq {
		goto bT
	}
	gS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gr = m.Env.PyFloat_FromDouble(m, base.F64_add(gS, float64(-1)))
	a = m.M
	h = gr
	goto e
a3:
	dE = bG & 2
	dF = int32(uint32(bG) >> 3)
	if dF == 1 {
		goto bQ
	}
	if dF != 2 {
		goto bU
	}
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eD = gO<<30 | gP
	if dE != 0 {
		goto bV
	}
	eE = eD
bW:
	gk = m.Env.PyLong_FromLongLong(m, eE+-1)
	a = m.M
	h = gk
	goto e
bU:
	gl = m.G27
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+48))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	gp = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	h = gp
	goto e
bV:
	eE = 0 - eD
	goto bW
bT:
	gs = m.Env.PyNumber_InPlaceSubtract(m, c, dD)
	a = m.M
	h = gs
	goto e
bR:
	dH = 0 - dG
	goto bS
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	gu = m.G5
	gv = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[31])))
	if h == gu {
		goto ai
	}
	gw = m.G5
	if O == gw {
		goto ai
	}
	if h == O {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ap != bH {
		goto bX
	}
	aq = int32(uint32(ap) >> 3)
bY:
	if aq == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if aq == 1 {
		goto bZ
	}
	dP = aq << 2
	dQ = 8
	bJ = h + dP + dQ
	bK = aq
	bL = O + dP + dQ
b0:
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)))
	gy = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = gx - gy
	if uint32(bK) < 2 {
		ar = bM
		goto aj
	}
	dR = -4
	if bM == 0 {
		bJ = bJ + dR
		bK = bK + -1
		bL = bL + dR
		goto b0
	}
	ar = bM
aj:
	if ar == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	if ap&2 != 0 {
		goto b1
	}
	dT = ar
b2:
	aV = dT
F:
	dU = int32(uint32(aV) >> 31)
b3:
	if dU == 0 {
		c = h
		k = o
		e = j
		f = d
		goto a
	}
	goto a9
bZ:
	gA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ar = gA - gB
	goto aj
ai:
	bN = 0
	gz = m.Env.PyObject_RichCompare(m, h, O, bN)
	a = m.M
	dS = Fn3167(m, gz)
	a = m.M
	if bN <= dS {
		dU = dS
		goto b3
	}
	as = h
	at = 203
	au = bN
	goto n
bX:
	dK = 3
	bI = ap & dK
	dL = bH & dK
	if !(uint32(bI) <= uint32(dL)) {
		aV = -1
		goto F
	}
	if !(uint32(dL) <= uint32(bI)) {
		aV = 1
		goto F
	}
	dM = 3
	dN = int32(uint32(ap) >> (uint(dM) % 32))
	dO = (dN - int32(uint32(bH)>>(uint(dM)%32))) * (1 - bI)
	if dO != 0 {
		aV = dO
		goto F
	}
	aq = dN
	goto bY
b1:
	dT = 0 - ar
	goto b2
bb:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	gF = m.G14
	if dX != 0 {
		T = d
		U = l
		V = b
		W = h
		X = gF
		Y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	gG = m.G14
	T = d
	U = l
	V = b
	W = h
	X = gG
	Y = j
	goto d
a7:
	d5 = 107136
	goto a8
}
func Fn3203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, dI, b, bi, aM, aN, bj, aO, bk, aP, bl, dJ, dK, bm, dL, ah int32
	var bn, aQ, bo, dM, ai, bp, aR, dN, aj, dO, dP, dQ, ak, bq, br, al int32
	var bs, bt, am, bu, aS, aT, aU, bv, dR, an, bw, aV, dS, ao, bx, ap int32
	var L, f, A, dT, dU, S, dV, N, dW, by, bz, bA, dX, dY, dZ, aq int32
	var bB, bC, ar, bD, bE, bF, bG, bH, d0, aW, d1, T, bI, bJ, d2, d3 int32
	var d4, bK, aX, bL, d5, d6, bM, bN, as, bO, d7, aY, at, bP, d8, bQ int32
	var au, bR, bS, U, d9, ea, eb, ec, aZ, bT, bU, bV, ed, ee, ef, V int32
	var bW, W, bX, X, bY, av, g, eg, aw, Y, eh, Z, ei, aa, ej, bZ int32
	var ek, el, b0, b1, B, c, e, em, b2, en, b3, eo, b4, ep, h, b5 int32
	var eq, b6, er, es, a0, et, eu, b7, ev, b8, ew, ex, ey, ez, i, b9 int32
	var ca, O, eA, a1, C, eB, cb, a2, cc, a3, cd, eC, ax, j, k, eD int32
	var eE, ce, d, cf, eF, eG, ay, cg, ch, ci, cj, ck, eH, eI, eJ, a4 int32
	var eK, eL, cl, eM, cm, eN, eO, eP, eQ, P, cn, az, co, cp, cq, cr int32
	var cs, ct, cu, D, aA, cv, eR, E, w, eS, cw, eT, eU, eV, eW, eX int32
	var a5, cx, a6, cy, eY, cz, a7, cA, eZ, e0, a8, aB, e1, a9, e2, ab int32
	var cB, cC, e3, e4, e5, cD, n, e6, e7, ba, bb, cE, cF, cG, cH, cI int32
	var ac, Q, cJ, cK, cL, cM, cN, cO, bc, cP, cQ, bd, cR, cS, be, cT int32
	var cU, x, cV, aC, cW, cX, cY, cZ, ad, c0, c1, bf, bg, c2, c3, c4 int32
	var e8, e9, fa, fb, fc, y, fd, fe, aD, aE, c5, c6, c7, c8, c9, R int32
	var ae, da, bh, db, dc, dd, de, df, o, p, dg, dh, di, aF, F, G int32
	var H, l, I, J, K, aG, dj, dk, aH, dl, dm, aI, dn, do, dp, dq int32
	var dr, q, r, s, t, u, v, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, z, aJ, dC, dD, aK, dE, dF, aL, dG, dH, af int32
	var ff, fg int64
	_, _, _, _, _, _ = dQ, dW, dZ, ec, ef, fc
	ag = 0
	dI = m.G0
	b = dI - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bi = m.G1
	ff = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fg
	if l3 == ag {
		goto G
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aM < 0 {
		goto k
	}
	if aM == 0 {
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
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 60910
	dW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aj
	}
	by = N + 7696
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = by
	if l2 < 1 {
		goto al
	}
	bz = 3
am:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	if l2 < 1 {
		goto an
	}
	bA = N + 29060
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	dX = m.G16
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_Format(m, dY, N+106516, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aq == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar == 0 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto m
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	bF = m.G1
	Fn3061(m, bF+60898, 452, bF+1860)
	a = m.M
	af = 0
h:
	m.G0 = b + 160
	return af
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		af = z
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		af = z
		goto h
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		af = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	af = z
	goto h
c:
	if q == 0 {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dv
	if dv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto r
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto s
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if s == 0 {
		z = r
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		z = r
		goto d
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		z = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = r
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aG == 0 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto t
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aH == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dl {
		goto u
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dm
	if dm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aI == 0 {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dn {
		goto v
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = do
	if do != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto w
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	dr = m.G1
	Fn3061(m, dr+60898, I, dr+1860)
	a = m.M
	q = F
	r = 0
	s = G
	t = H
	u = J
	v = K
	goto c
K:
	aF = 0
	F = aF
	G = dg
	H = aF
	l = dh
	I = di
	J = aF
	K = aF
	goto b
a:
	dg = 0
	dh = o
	di = p
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fe = m.G32
	if fd == fe {
		goto ap
	}
	c9 = b + 132
	R = 0
	ae = y
	da = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	bh = Fn3059(m, ae, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	if R == 0 {
		goto x
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto x
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		goto M
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if bh != 0 {
		z = bh
		goto d
	}
	o = dd
	p = 455
	goto a
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d5 = m.G13
	if bL == d5 {
		goto as
	}
	d6 = m.G11
	if bL != d6 {
		goto at
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bM != 3 {
		U = bM
		goto N
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bO {
		aY = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bO + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = d7
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	at = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bP {
		bQ = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bP + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bQ = d8
av:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bR {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bR + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	B = as
	c = au
	e = at
e:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	em = m.G5
	if B != em {
		h = B
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b2 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b2 + 1
ay:
	en = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < b3 {
		goto O
	}
	eo = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = b4
	if b4 != 0 {
		goto O
	}
	ep = m.G5
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
O:
	h = L
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	b5 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eq
	b6 = b + 132
	er = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[39])))
	es = m.G42
	a0 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if er != a0 {
		goto az
	}
	b7 = 24
aA:
	ev = m.G42
	b8 = *(*int32)(unsafe.Add(a, uint32(ev+b7)))
	if b8 == 0 {
		goto P
	}
	ew = m.G42
	ex = m.T0[b8].(func(*base.Module, int32, int32, int32, int32) int32)(m, ew, b6, -2147483646, 0)
	a = m.M
	i = ex
aB:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	if i != 0 {
		goto aC
	}
	ca = 0
	F = h
	G = ca
	H = ca
	l = b9
	I = 464
	J = c
	K = e
	goto b
Q:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[29])))
	aW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[40])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aW, d1)
	a = m.M
	if T == bG {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bI + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	y = T
	goto L
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+87)))
	if dU&4 == A {
		goto Q
	}
	S = 0
	dV = m.Env.PyObject_Size(m, f)
	a = m.M
	switch dV + 1 {
	case 0:
		F = S
		G = S
		H = S
		l = A
		I = 454
		J = S
		K = S
		goto b
	default:
		goto Q
	case 4:
		goto ar
	}
G:
	switch l2 + -1 {
	case 0:
		aS = 0
		aT = ag
		goto R
	case 1:
		bt = ag
		goto S
	case 2:
		goto aF
	default:
		goto ai
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak == 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bq {
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = br
	if br != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto g
H:
	dJ = m.G1
	dK = Fn3150(m, l3, l1+l2<<2, b+128, b+112, l2, aM, dJ+60910)
	a = m.M
	if dK < 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bm != 0 {
		aQ = bm
		goto aG
	}
	dL = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[41])))
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bn {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bn + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aQ = ah
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bo != 0 {
		aR = bo
		goto aI
	}
	dM = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[42])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aR = ai
aI:
	if l2 != 0 {
		ap = aQ
		L = aR
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dN != 0 {
		ap = aQ
		L = aR
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj + 60910
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj + 107136
	dO = m.G16
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_Format(m, dP, aj+106516, b+80)
	a = m.M
	goto k
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bl {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bl + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto H
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bk {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bk + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto I
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bj {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bj + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto J
R:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	if aS != 0 {
		aV = aS
		goto aO
	}
	dR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[41])))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	aV = an
aO:
	if aT != 0 {
		ap = aV
		L = aT
		goto i
	}
	dS = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[42])))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bx + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	ap = aV
	L = ao
	goto i
S:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	aS = am
	aT = bt
	goto R
aF:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bs {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bs + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	bt = al
	goto S
aj:
	by = N + 8377
	goto ak
al:
	bz = 1
	goto am
an:
	bA = N + 107136
	goto ao
aD:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto T
	}
	d2 = m.G20
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bJ, d3)
	a = m.M
	if d4 != 0 {
		goto aT
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	o = bK
	p = 455
	goto a
T:
	aX = Fn3064(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if aX != 0 {
		y = aX
		goto L
	}
	o = 0
	p = 455
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
y:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	c4 = 0
	e8 = Fn3163(m)
	a = m.M
	if e8 != 0 {
		o = c4
		p = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	e9 = m.G1
	fa = m.G34
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, e9+55638, b+64)
	a = m.M
	o = c4
	p = av
	goto a
at:
	av = 459
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g == 0 {
		o = A
		p = av
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(eg)+112))
	Y = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	eh = m.G1
	if Y != 0 {
		goto aU
	}
	bf = 0
	bg = eh + 29060
	goto y
aV:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bW + 1
aW:
	W = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	bX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bX {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bX + 1
aX:
	X = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = X
	bY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bY {
		B = V
		c = X
		e = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bY + 1
	B = V
	c = X
	e = W
	goto e
N:
	if U < 4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	d9 = m.G1
	ea = m.G34
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+106600, b+32)
	a = m.M
	o = A
	p = 459
	goto a
as:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bS == 3 {
		goto aV
	}
	U = bS
	goto N
aY:
	aZ = 0
	bT = 459
	if U < aZ {
		o = aZ
		p = bT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	bU = m.G1
	if U == 1 {
		goto aZ
	}
	bV = 29060
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU + bV
	ed = m.G34
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_Format(m, ee, bU+55638, b+48)
	a = m.M
	o = aZ
	p = bT
	goto a
aZ:
	bV = 107136
	goto a0
aU:
	Z = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	ei = m.G1
	if Z == 0 {
		bf = 1
		bg = ei + 107136
		goto y
	}
	aa = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ej = m.G1
	if aa == 0 {
		bf = 2
		bg = ej + 29060
		goto y
	}
	bZ = 0
	ek = m.T0[aw].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	el = Fn3159(m, ek, 3)
	a = m.M
	if !(bZ <= el) {
		dg = bZ
		dh = g
		di = av
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		B = Y
		c = aa
		e = Z
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = Y
	c = aa
	e = Z
	goto e
P:
	ey = m.G42
	ez = m.Env.PyObject_VectorcallDict(m, ey, b6, int32(-2147483646), int32(0))
	a = m.M
	i = ez
	goto aB
az:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+85)))
	if et&8 == 0 {
		goto P
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	b7 = eu
	goto aA
aC:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(O)+92))
	a1 = eA
a1:
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	if C == 0 {
		goto a2
	}
	eB = m.G5
	if C != eB {
		goto a3
	}
a2:
	cb = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cb != 0 {
		a1 = cb
		goto a1
	}
	a2 = 0
	ax = a2
	j = a2
	k = a2
a4:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43])))
	ce = 0
	d = Fn3056(m, eE, ce, ce)
	a = m.M
	if d != 0 {
		goto a5
	}
	D = 468
V:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	cv = *(*int32)(unsafe.Add(a, uint32(O)+88))
	eR = m.G52
	if cv == aA {
		x = D
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	w = *(*int32)(unsafe.Add(a, uint32(eR)))
	if E == w {
		goto z
	}
	eS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(eS)+84))
	if cw&67108864 == 0 {
		goto a6
	}
	eT = Fn3151(m, E, w)
	a = m.M
	a8 = eT
W:
	if a8 == 0 {
		x = D
		goto f
	}
z:
	aB = m.G1
	Fn3061(m, aB+60898, D, aB+1860)
	a = m.M
	Fn3160(m, O, b+152, b+148, b+156)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a9, e2)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		n = ab
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB + 1
	n = ab
X:
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e7 = m.G32
	if e6 == e7 {
		goto a8
	}
	cI = -2147483647
	ac = n
	Q = 0
	cJ = b + 132
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	cK = Fn3059(m, ac, cJ, cI)
	a = m.M
	if Q == 0 {
		goto A
	}
	cL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cL {
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cM
	if cM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if cK == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cT {
		goto ab
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = cU
	if cU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn3156(m, O, j, ax, k)
	a = m.M
	q = h
	r = cK
	s = d
	t = i
	u = c
	v = e
	goto c
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cc {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cc + 1
ba:
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cd {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cd + 1
bb:
	eC = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	ax = C
	j = a3
	k = eC
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cf + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	eF = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, eG, b+128, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if ay == 0 {
		D = 469
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	ck = b + 128 | 4
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[39])))
	eJ = m.G33
	a4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	if eI != a4 {
		goto bd
	}
	cl = 24
be:
	eM = m.G33
	cm = *(*int32)(unsafe.Add(a, uint32(eM+cl)))
	if cm == 0 {
		goto ae
	}
	eN = m.G33
	eO = m.T0[cm].(func(*base.Module, int32, int32, int32, int32) int32)(m, eN, ck, -2147483645, 0)
	a = m.M
	P = eO
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if P != 0 {
		goto bg
	}
	D = 470
	goto V
ae:
	eP = m.G33
	eQ = m.Env.PyObject_VectorcallDict(m, eP, ck, int32(-2147483645), int32(0))
	a = m.M
	P = eQ
	goto bf
bd:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+85)))
	if eK&8 == 0 {
		goto ae
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+28))
	cl = eL
	goto be
bg:
	cn = *(*int32)(unsafe.Add(a, uint32(O)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ax
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
	if az == co {
		goto C
	}
	cp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cp {
		goto C
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	if cq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto D
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if k == 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ct {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cu
	if cu != 0 {
		q = h
		r = P
		s = d
		t = i
		u = c
		v = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = h
	r = P
	s = d
	t = i
	u = c
	v = e
	goto c
f:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ax
	if aC == 0 {
		goto E
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cW {
		goto E
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cX
	if cX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	ad = 0
	if k == ad {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c1
	if c1 != 0 {
		F = h
		G = d
		H = i
		l = ad
		I = x
		J = c
		K = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	F = h
	G = d
	H = i
	l = ad
	I = x
	J = c
	K = e
	goto b
a6:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+84))
	if -1 < eV {
		goto j
	}
	if -1 < cw {
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if eW&1073741824 == 0 {
		goto j
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if eX&64 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+172))
	if a5 == 0 {
		goto bh
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if cx < 1 {
		x = D
		goto f
	}
	a6 = a5 + 16
	cy = cx
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eY == w {
		goto z
	}
	cz = cy + -1
	if cz == 0 {
		x = D
		goto f
	}
	a6 = a6 + 4
	cy = cz
	goto bi
j:
	e0 = m.Env.PyErr_GivenExceptionMatches(m, E, w)
	a = m.M
	a8 = e0
	goto W
bh:
	a7 = E
bj:
	if a7 == 0 {
		goto bk
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a7)+128))
	if cA != w {
		a7 = cA
		goto bj
	}
	goto z
bk:
	eZ = m.G23
	a8 = base.B2i32(w == eZ)
	goto W
B:
	x = 473
	goto f
a7:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto bl
	}
	e3 = m.G20
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, cC, e4)
	a = m.M
	if e5 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cD = Fn3064(m, a9)
	a = m.M
	if cD == 0 {
		goto B
	}
	n = cD
	goto X
a8:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cE {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cE + 1
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cF {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto af
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cH
	if cH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	cI = 2
	ac = ba
	Q = bb
	cJ = b + 128
	goto a9
ap:
	aD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	c9 = b + 128
	R = aD
	ae = aE
	da = 2
	goto aq
}
func Fn3513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dt, b, du, am, an, aR, dv, dw, q, af, dx, dy, dz, ag, aS int32
	var x, aT, dA, ao, dB, G, aU, ah, dC, dD, dE, aV, aW, aX, dF, dG int32
	var dH, aY, k, dI, dJ, ap, aq, aZ, a0, a1, a2, a3, H, y, a4, d int32
	var a5, a6, a7, a8, a9, dK, ar, dL, I, ba, bb, bc, dM, dN, dO, as int32
	var dP, J, at, bd, be, dQ, au, dR, K, bf, bg, bh, dS, dT, dU, av int32
	var dV, L, aw, bi, bj, dW, ax, dX, N, bk, bl, dY, dZ, d0, bm, bn int32
	var l, d1, d2, ay, az, bo, bp, bq, br, O, z, bs, bt, j, bu, bv int32
	var bw, bx, by, ai, bz, d3, bA, bB, P, d4, d5, bC, bD, bE, bF, r int32
	var bG, d6, Q, d7, d8, d9, ea, eb, h, bH, bI, bJ, bK, ec, ed, bL int32
	var ee, ef, eg, R, bM, bN, bO, bP, bQ, eh, ei, bR, aj, bS, bT, bU int32
	var bV, bW, bX, bY, ej, aA, ek, S, bZ, b0, b1, el, em, en, aB, eo int32
	var T, aC, b2, b3, ep, aD, eq, U, b4, b5, er, es, et, b6, i, b7 int32
	var eu, aE, ev, V, b8, b9, ew, ex, ey, ca, n, ez, eA, aF, aG, cb int32
	var cc, cd, ce, W, A, cf, cg, B, ch, ci, cj, ck, cl, X, cm, cn int32
	var eB, eC, aH, aI, co, cp, cq, cr, C, cs, Y, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, eD, aJ, eE, Z, cD, cE, eF, eG, eH, cF, o int32
	var eI, eJ, aK, aL, cG, cH, cI, cJ, aa, cK, D, cL, e, cM, cN, cO int32
	var cP, eK, eL, eM, eN, cQ, cR, cS, s, cT, cU, eO, aM, eP, ab, cV int32
	var cW, eQ, eR, eS, cX, p, eT, eU, aN, aO, cY, cZ, c0, c1, E, ac int32
	var c2, c3, f, c4, c5, c6, c7, eV, eW, eX, eY, c8, c9, da, t, db int32
	var eZ, e0, e1, dc, dd, de, e2, e3, df, e4, e5, ad, dg, aP, u, v int32
	var ak, F, dh, di, dj, dk, dl, c, dm, g, dn, do, w, al, dp, dq int32
	var dr, ae int32
	var e6, ds int64
	_, _, _, _ = dz, dE, d4, ei
	aQ = 0
	dt = m.G0
	b = dt - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	du = m.G1
	e6 = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e6
	if l3 == aQ {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto d
	}
	if am == 0 {
		goto z
	}
	switch l2 {
	case 0:
		goto A
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 5050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 107136
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ah+106516, b)
	a = m.M
d:
	dr = m.G1
	Fn3396(m, dr+5027, 92, dr+2957)
	a = m.M
	ae = 0
f:
	m.G0 = b + 64
	return ae
g:
	al = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al == 0 {
		ae = w
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		ae = w
		goto f
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	ae = w
	goto f
b:
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		w = g
		goto g
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		w = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	w = g
	goto g
a:
	dm = m.G1
	Fn3396(m, dm+5027, c, dm+2957)
	a = m.M
	g = 0
	goto b
h:
	c = 94
	goto a
k:
	bY = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[46])))
	aA = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[48])))
	ek = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ej, aA, ek)
	a = m.M
	if S == 0 {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if bZ < 1073741824 {
		goto au
	}
	if d == S {
		goto l
	}
B:
	cC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[46])))
	aJ = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[49])))
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eD, aJ, eE)
	a = m.M
	if Z == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		o = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cD + 1
	o = Z
C:
	eI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eJ = m.G32
	if eI == eJ {
		goto aw
	}
	aa = o
	cK = b + 60
	D = 0
	cL = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	e = Fn3393(m, aa, cK, cL)
	a = m.M
	if D == 0 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto m
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	if e != 0 {
		goto ay
	}
	c = 101
	goto a
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d2 = m.G32
	if d1 == d2 {
		goto az
	}
	O = l
	z = 0
	bs = b + 60
	bt = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	j = Fn3393(m, O, bs, bt)
	a = m.M
	if z == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		goto E
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	if j != 0 {
		goto aB
	}
	c = 95
	goto a
p:
	bn = m.G1
	Fn3396(m, bn+5027, 93, bn+2957)
	a = m.M
	w = 0
	goto g
q:
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dJ = m.G32
	if dI == dJ {
		goto aC
	}
	a3 = b + 60
	H = k
	y = 0
	a4 = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	d = Fn3393(m, H, a3, a4)
	a = m.M
	if y == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if d == 0 {
		goto p
	}
	a9 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	ar = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	dL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dK, ar, dL)
	a = m.M
	if I == 0 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if ba < 1073741824 {
		goto aF
	}
	if d != I {
		goto s
	}
e:
	bj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[46])))
	ax = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, ax, dX)
	a = m.M
	if N == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		l = N
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bk + 1
	l = N
	goto n
aH:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto aI
	}
	dF = m.G20
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_GivenExceptionMatches(m, aX, dG)
	a = m.M
	if dH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aY = Fn3399(m, ao)
	a = m.M
	if aY == 0 {
		goto p
	}
	k = aY
	goto q
aJ:
	if q == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
t:
	aT = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[46])))
	ao = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	dB = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dA, ao, dB)
	a = m.M
	if G == 0 {
		goto aH
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		k = G
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aU + 1
	k = G
	goto q
z:
	if l2 != 1 {
		goto as
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aS {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aS + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	x = ag
	goto t
A:
	dv = m.G1
	dw = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, am, dv+5050)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dw < 0 {
		goto aJ
	}
	if l2 != 0 {
		x = q
		goto t
	}
	if q != 0 {
		x = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 5050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 107136
	dx = m.G16
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_Format(m, dy, af+106516, b+32)
	a = m.M
	goto d
ar:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aR {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aR + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	goto A
aC:
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aZ + 1
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a0 + 1
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	a3 = b + 56
	H = ap
	y = aq
	a4 = 2
	goto aD
s:
	be = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	dR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dQ, au, dR)
	a = m.M
	if K == 0 {
		goto aO
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if bf < 1073741824 {
		goto aP
	}
	if d == K {
		goto e
	}
	goto k
H:
	if 1073741823 < at {
		goto I
	}
	bd = at + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	if d != J {
		goto s
	}
	goto e
aE:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aQ
	}
	dM = m.G20
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_GivenExceptionMatches(m, bc, dN)
	a = m.M
	if dO == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	as = Fn3399(m, ar)
	a = m.M
	if as == 0 {
		goto h
	}
	dP = *(*int32)(unsafe.Add(a, uint32(as)))
	J = as
	at = dP
	goto H
aF:
	bb = ba + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	J = I
	at = bb
	goto H
I:
	if d == J {
		goto e
	}
	goto s
J:
	if 1073741823 < aw {
		goto K
	}
	bi = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	if d != L {
		goto k
	}
	goto e
aO:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aR
	}
	dS = m.G20
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_GivenExceptionMatches(m, bh, dT)
	a = m.M
	if dU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	av = Fn3399(m, au)
	a = m.M
	if av == 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	L = av
	aw = dV
	goto J
aP:
	bg = bf + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	L = K
	aw = bg
	goto J
K:
	if d != L {
		goto k
	}
	goto e
aG:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto L
	}
	dY = m.G20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, bl, dZ)
	a = m.M
	if d0 != 0 {
		goto aS
	}
	c = 95
	goto a
L:
	bm = Fn3399(m, ax)
	a = m.M
	if bm != 0 {
		l = bm
		goto n
	}
	c = 95
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
az:
	ay = *(*int32)(unsafe.Add(a, uint32(l)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
aT:
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
aU:
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto M
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	O = ay
	z = az
	bs = b + 56
	bt = 2
	goto aA
aB:
	by = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[53])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	if bz < 1 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if d3 != 16 {
		goto N
	}
	bA = m.G1
	bB = bz + -1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[54]))) = bB
	P = *(*int32)(unsafe.Add(a, uint32(bA+934708+bB<<2)+760))
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(P))) = ds
	d4 = m.Env.PyObject_Init(m, P, ai)
	a = m.M
	m.Env.PyObject_GC_Track(m, P)
	a = m.M
	r = P
aV:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bG + 1
aW:
	d6 = m.G2
	Q = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	ea = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59])))
	h = Fn3401(m, d7, d6+1755, d8, r, d9, ea, eb)
	a = m.M
	if h == 0 {
		R = r
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ed = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ed)
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	if ec == bL {
		goto aX
	}
	ee = m.G1
	ef = m.G34
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.Env.PyErr_SetString(m, eg, ee+58079)
	a = m.M
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto i
	}
	bW = h
aZ:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
i:
	bX = m.G1
	Fn3396(m, bX+5027, 95, bX+2957)
	a = m.M
	g = 0
	goto b
aX:
	eh = m.G5
	ei = Fn3414(m, h, eh, b+56)
	a = m.M
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(bR)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == bR {
		goto aY
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		g = aj
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bT
	if bT != 0 {
		g = aj
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = aj
	goto b
u:
	bM = m.G1
	Fn3396(m, bM+33642, 95, bM+2957)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto Q
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bP {
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ == 0 {
		bW = j
		goto aZ
	}
	goto i
N:
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+152))
	bC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, ai, 0)
	a = m.M
	if bC != 0 {
		r = bC
		goto aV
	}
	bD = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < bE {
		R = bD
		goto u
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE + 1
	R = bF
	goto u
j:
	dh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dh {
		goto R
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if v == 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dj {
		goto v
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dk
	if dk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	dl = m.G1
	Fn3396(m, dl+5027, ak, dl+2957)
	a = m.M
	g = 0
	goto b
l:
	b3 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[46])))
	aD = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[60])))
	eq = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ep, aD, eq)
	a = m.M
	if U == 0 {
		goto a0
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b4 {
		i = U
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b4 + 1
	i = U
S:
	b7 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[46])))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[51])))
	ev = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aE, ev)
	a = m.M
	if V == 0 {
		goto a1
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		n = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b8 + 1
	n = V
T:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eA = m.G32
	if ez == eA {
		goto a2
	}
	W = n
	A = 0
	cf = b + 60
	cg = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = Fn3393(m, W, cf, cg)
	a = m.M
	if A == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cj {
		goto U
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ck
	if ck != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	cl = 98
	if B == 0 {
		cB = cl
		goto V
	}
	X = Fn3508(m, B)
	a = m.M
	if X == 0 {
		v = B
		ak = cl
		F = i
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eC = m.G32
	if eB == eC {
		goto a4
	}
	C = 0
	cs = b + 60
	Y = i
	ct = -2147483647
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	cu = Fn3393(m, Y, cs, ct)
	a = m.M
	if C == 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
X:
	cz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cz {
		goto Y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cA
	if cA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Y:
	if cu != 0 {
		g = cu
		goto b
	}
	c = 98
	goto a
Z:
	if 1073741823 < aC {
		goto aa
	}
	b2 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	if d != T {
		goto B
	}
	goto l
at:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto ab
	}
	el = m.G20
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, b1, em)
	a = m.M
	if en != 0 {
		goto a6
	}
	c = 97
	goto a
au:
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = b0
	T = S
	aC = b0
	goto Z
ab:
	aB = Fn3399(m, aA)
	a = m.M
	if aB != 0 {
		goto a7
	}
	c = 97
	goto a
a6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(aB)))
	T = aB
	aC = eo
	goto Z
aa:
	if d != T {
		goto B
	}
	goto l
a0:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	er = m.G20
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = m.Env.PyErr_GivenExceptionMatches(m, b5, es)
	a = m.M
	if et != 0 {
		goto a8
	}
	c = 98
	goto a
ac:
	b6 = Fn3399(m, aD)
	a = m.M
	if b6 != 0 {
		i = b6
		goto S
	}
	c = 98
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
V:
	v = 0
	ak = cB
	F = i
	goto j
ad:
	cB = 98
	goto V
a1:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto a9
	}
	ew = m.G20
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, b9, ex)
	a = m.M
	if ey == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	ca = Fn3399(m, aE)
	a = m.M
	if ca == 0 {
		goto ad
	}
	n = ca
	goto T
a2:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cb {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cb + 1
ba:
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cc {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cc + 1
bb:
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	W = aF
	A = aG
	cf = b + 56
	cg = 2
	goto a3
a4:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	co = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = co + 1
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cp + 1
bd:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto af
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	C = aI
	cs = b + 56
	Y = aH
	ct = 2
	goto a5
av:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ag
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, cE, eG)
	a = m.M
	if eH != 0 {
		goto be
	}
	c = 101
	goto a
ag:
	cF = Fn3399(m, aJ)
	a = m.M
	if cF != 0 {
		o = cF
		goto C
	}
	c = 101
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aw:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cG {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG + 1
bf:
	cH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cH + 1
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		goto ah
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cJ
	if cJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	aa = aK
	cK = b + 56
	D = aL
	cL = 2
	goto ax
ay:
	eK = m.G26
	if e == eK {
		goto ai
	}
	eL = m.G14
	if e == eL {
		goto ai
	}
	eM = m.G5
	if e != eM {
		goto bh
	}
ai:
	eN = m.G26
	cS = base.B2i32(e == eN)
bi:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if cS != 0 {
		goto bj
	}
	if 1073741823 < s {
		goto aj
	}
	cT = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	cU = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[46])))
	aM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[49])))
	eP = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aM, eP)
	a = m.M
	if ab == 0 {
		goto bk
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cV {
		p = ab
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV + 1
	p = ab
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eU = m.G32
	if eT == eU {
		goto bl
	}
	E = 0
	ac = p
	c2 = b + 60
	c3 = -2147483647
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	f = Fn3393(m, ac, c2, c3)
	a = m.M
	if E == 0 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto al
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c7
	if c7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	if f != 0 {
		goto bn
	}
	c = 102
	goto a
bh:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cQ <= cR {
		cS = cR
		goto bi
	}
	v = cQ
	ak = 101
	F = e
	goto j
c:
	g = u
	goto b
am:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	u = aP
	goto c
bj:
	if 1073741823 < s {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	if s == 1073741823 {
		u = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		u = e
		goto c
	}
	aP = e
	goto am
bk:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto an
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, cW, eR)
	a = m.M
	if eS != 0 {
		goto bo
	}
	c = 102
	goto a
an:
	cX = Fn3399(m, aM)
	a = m.M
	if cX != 0 {
		p = cX
		goto ak
	}
	c = 102
	goto a
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bl:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cY {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cY + 1
bp:
	cZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cZ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cZ + 1
bq:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto ao
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	E = aO
	ac = aN
	c2 = b + 56
	c3 = 2
	goto bm
bn:
	eV = m.G26
	if f == eV {
		goto ap
	}
	eW = m.G14
	if f == eW {
		goto ap
	}
	eX = m.G5
	if f != eX {
		goto br
	}
ap:
	eY = m.G26
	da = base.B2i32(f == eY)
bs:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if da != 0 {
		goto bt
	}
	if 1073741823 < t {
		goto aq
	}
	db = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[61])))
	e1 = m.Env.PyObject_HasAttrWithError(m, d, e0)
	a = m.M
	switch e1 + 1 {
	case 0:
		c = 103
		goto a
	case 1:
		goto bu
	default:
	}
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		g = dc
		goto b
	}
	de = m.G26
	*(*int32)(unsafe.Add(a, uint32(de))) = dd + 1
	g = de
	goto b
br:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c8 <= c9 {
		da = c9
		goto bs
	}
	v = c8
	ak = 102
	F = f
	goto j
bu:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[62])))
	df = m.Env.PyObject_HasAttrWithError(m, d, e3)
	a = m.M
	if df != -1 {
		goto bv
	}
	c = 104
	goto a
bt:
	if 1073741823 < t {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	if t == 1073741823 {
		u = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t == 0 {
		aP = f
		goto am
	}
	u = f
	goto c
bv:
	e4 = m.G14
	e5 = m.G26
	if df != 0 {
		goto bw
	}
	ad = e4
bx:
	dg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dg {
		g = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dg + 1
	g = ad
	goto b
bw:
	ad = e5
	goto bx
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c4, b, aJ, c5, S, aK, ah, aL, ai, aM, c6, c7, aj, aN, ak, aO int32
	var T, c8, c9, da, db, dc, aP, al, am, aQ, dd, aR, aS, an, t, u int32
	var de, df, dg, dh, aT, di, aU, c, ao, dj, aV, dk, dl, k, aW, dm int32
	var aX, dn, aY, do, dp, d, aZ, a0, a1, dq, ap, dr, A, a2, a3, ds int32
	var dt, du, a4, f, a5, dv, aq, dw, B, a6, a7, dx, dy, dz, a8, v int32
	var dA, dB, ar, as, a9, ba, bb, bc, C, bd, w, be, bf, g, bg, bh int32
	var bi, bj, bk, bl, dC, dD, dE, dF, bm, bn, bo, bp, bq, U, dG, dH int32
	var V, br, bs, bt, bu, bv, dI, at, dJ, D, bw, bx, dK, dL, dM, by int32
	var bz, dN, au, dO, E, bA, bB, dP, dQ, dR, bC, h, bD, dS, av, dT int32
	var F, bE, bF, dU, dV, dW, bG, x, dX, dY, aw, ax, bH, bI, bJ, bK int32
	var G, bL, y, bM, bN, i, bO, bP, bQ, bR, bS, bT, dZ, d0, d1, d2 int32
	var bU, bV, bW, bX, bY, d3, d4, W, bZ, b0, b1, b2, b3, d5, ay, d6 int32
	var H, b4, b5, d7, d8, d9, b6, j, ea, eb, X, I, b7, b8, b9, ca int32
	var ec, cb, az, ed, cc, J, cd, p, K, ce, cf, Y, cg, ch, ci, cj int32
	var ck, cl, cm, cn, L, aA, aB, co, cp, l, ee, ef, aC, aD, cq, cr int32
	var cs, ct, q, cu, cv, z, eg, r, cw, Z, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, aE, cI, aF, aG, aH, cJ, aa, cK, cL, cM, N int32
	var O, P, cN, cO, ab, s, cP, cQ, cR, aI, e, cS, n, cT, cU, o int32
	var ac, cV, cW, ad, cX, cY, Q, ae, eh, ei, ej, af, cZ, c0, ag, c1 int32
	var c2, c3, R int32
	var ek int64
	_, _ = da, ej
	c4 = m.G0
	b = c4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aJ = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	ek = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ek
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
	aK = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto v
	case 2:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 76061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29060
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, T+106516, b)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn3552(m, c3+76042, 525, c3+3459)
	a = m.M
	R = 0
g:
	m.G0 = b + 80
	return R
e:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 76061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 29060
	eh = m.G16
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ae+106516, b+32)
	a = m.M
	goto e
aj:
	Q = t + 2
	goto d
ak:
	Q = t + 3
	goto d
h:
	di = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[65])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if aV == 0 {
		goto al
	}
	dk = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ao, aU)
	a = m.M
	k = dk
am:
	if k != 0 {
		goto an
	}
	aW = m.G1
	Fn3552(m, aW+76042, 528, aW+3459)
	a = m.M
	o = 0
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		R = o
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		R = o
		goto g
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		R = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	R = o
	goto g
w:
	aP = (2 - l2) & 3
	if aP == 0 {
		an = l2
		goto ao
	}
	al = l2
	am = b + 56 + l2<<2
	aQ = aP
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if dd == 0 {
		Q = al
		goto d
	}
	aR = al + 1
	aS = aQ + -1
	if aS != 0 {
		al = aR
		am = am + 4
		aQ = aS
		goto ap
	}
	an = aR
ao:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = an
	u = b + 56 + an<<2
aq:
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if de == 0 {
		Q = t
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if df != 0 {
		goto ar
	}
	Q = t + 1
	goto d
ag:
	db = m.G1
	dc = Fn3650(m, l3, aK, b+64, b+56, l2, S, db+76061)
	a = m.M
	if dc < 0 {
		goto e
	}
	goto w
u:
	if l2 != 2 {
		goto ai
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	c6 = m.G1
	c7 = Fn3650(m, l3, aK, b+64, b+56, l2, S, c6+76061)
	a = m.M
	if c7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	goto v
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if dg == 0 {
		goto aj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if dh == 0 {
		goto ak
	}
	aT = t + 4
	if aT != 2 {
		t = aT
		u = u + 16
		goto aq
	}
	goto h
al:
	dl = m.Env.PyObject_GetAttr(m, ao, aU)
	a = m.M
	k = dl
	goto am
an:
	dm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[66])))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(dn)+72))
	if aY == 0 {
		goto aw
	}
	do = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = do
ax:
	if d != 0 {
		goto ay
	}
	L = k
	aA = 528
	aB = 0
x:
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	aF = aB
	aG = aA
	aH = 0
az:
	if aF == 0 {
		ab = aG
		s = aH
		goto l
	}
	N = aF
	O = aG
	P = aH
z:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cN {
		ab = O
		s = P
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cO
	if cO != 0 {
		ab = O
		s = P
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ab = O
	s = P
l:
	if s == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cR = m.G1
	Fn3552(m, cR+76042, ab, cR+3459)
	a = m.M
	aI = 0
	if d == aI {
		o = aI
		goto i
	}
	n = aI
c:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		o = n
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cU
	if cU != 0 {
		o = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = n
	goto i
aw:
	dp = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = dp
	goto ax
a:
	cS = m.G1
	Fn3552(m, cS+76042, e, cS+3459)
	a = m.M
	n = 0
	goto c
n:
	e = 529
	goto a
A:
	N = f
	O = 529
	P = 0
	goto z
B:
	cK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cK {
		goto C
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	cM = m.G1
	Fn3552(m, cM+76042, cJ, cM+3459)
	a = m.M
	n = 0
	goto c
b:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cI + 1
	n = c
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto b
p:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ef = m.G32
	if ee == ef {
		goto aA
	}
	q = 0
	cu = b + 68
	cv = -2147483647
	z = l
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	eg = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[67])))
	if r == 0 {
		cE = q
		cF = z
		goto aC
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cw + 1
aD:
	Z = m.Env.PyObject_Vectorcall(m, z, cu, cv, r)
	a = m.M
	if q == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cz {
		goto D
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cA
	if cA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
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
	if Z != 0 {
		goto aE
	}
	cD = 0
	cE = cD
	cF = cD
aC:
	aF = cE
	aG = 533
	aH = cF
	goto az
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	a1 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[68])))
	ap = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[69])))
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, dq, ap, dr)
	a = m.M
	if A == 0 {
		goto aF
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		f = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a2 + 1
	f = A
G:
	a5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	aq = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[70])))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dv, aq, dw)
	a = m.M
	if B == 0 {
		goto aG
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		v = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a6 + 1
	v = B
H:
	dA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dB = m.G32
	if dA == dB {
		goto aH
	}
	C = f
	bd = b + 68
	w = 0
	be = -2147483646
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bf = 0
	g = Fn3548(m, C, bd, be, bf)
	a = m.M
	if w == bf {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if g == 0 {
		goto n
	}
	dC = m.G26
	if g == dC {
		goto K
	}
	dD = m.G14
	if g == dD {
		goto K
	}
	dE = m.G5
	if g != dE {
		goto aJ
	}
K:
	dF = m.G26
	bn = base.B2i32(g == dF)
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if bn == 0 {
		goto aL
	}
	bq = m.Env.PySequence_Contains(m, c, d)
	a = m.M
	if 0 <= bq {
		goto aM
	}
	e = 530
	goto a
aF:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aN
	}
	ds = m.G20
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, a3, dt)
	a = m.M
	if du == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	a4 = Fn3555(m, ap)
	a = m.M
	if a4 == 0 {
		goto n
	}
	f = a4
	goto G
aG:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto aO
	}
	dx = m.G20
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = m.Env.PyErr_GivenExceptionMatches(m, a7, dy)
	a = m.M
	if dz == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	a8 = Fn3555(m, aq)
	a = m.M
	if a8 == 0 {
		goto A
	}
	v = a8
	goto H
aH:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a9 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a9 + 1
aP:
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aQ:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto M
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	C = ar
	bd = b + 64
	w = as
	be = 3
	goto aI
aJ:
	bm = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= bm {
		bn = bm
		goto aK
	}
	cJ = 529
	aa = g
	goto B
aL:
	bz = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[68])))
	au = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[69])))
	dO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, dN, au, dO)
	a = m.M
	if E == 0 {
		goto aR
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		h = E
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bA + 1
	h = E
N:
	bD = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[68])))
	av = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[71])))
	dT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dS, av, dT)
	a = m.M
	if F == 0 {
		goto aS
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		x = F
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bE + 1
	x = F
O:
	dX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = m.G32
	if dX == dY {
		goto aT
	}
	G = h
	bL = b + 68
	y = 0
	bM = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	bN = 0
	i = Fn3548(m, G, bL, bM, bN)
	a = m.M
	if y == bN {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto P
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bR
	if bR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	bS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bS {
		goto Q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bT
	if bT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	if i != 0 {
		goto aV
	}
	e = 534
	goto a
aM:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq != 1 {
		goto aW
	}
	if 1073741823 < U {
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	n = c
	goto c
aW:
	if 1073741823 < U {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, dH, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto R
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if V == 0 {
		e = 532
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto S
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bu
	if bu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	bv = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[68])))
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[73])))
	dJ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dI, at, dJ)
	a = m.M
	if D == 0 {
		goto aY
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		l = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bw + 1
	l = D
	goto p
aY:
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		goto T
	}
	dK = m.G20
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bx, dL)
	a = m.M
	if dM != 0 {
		goto aZ
	}
	e = 533
	goto a
T:
	by = Fn3555(m, at)
	a = m.M
	if by != 0 {
		l = by
		goto p
	}
	e = 533
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aR:
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB == 0 {
		goto U
	}
	dP = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bB, dQ)
	a = m.M
	if dR != 0 {
		goto a0
	}
	e = 534
	goto a
U:
	bC = Fn3555(m, au)
	a = m.M
	if bC != 0 {
		h = bC
		goto N
	}
	e = 534
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
V:
	L = h
	aA = 534
	aB = 0
	goto x
aS:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto a1
	}
	dU = m.G20
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bF, dV)
	a = m.M
	if dW == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a1:
	bG = Fn3555(m, av)
	a = m.M
	if bG == 0 {
		goto V
	}
	x = bG
	goto O
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bH + 1
a2:
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bI + 1
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto W
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bK
	if bK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	G = aw
	bL = b + 64
	y = ax
	bM = 3
	goto aU
aV:
	dZ = m.G26
	if i == dZ {
		goto X
	}
	d0 = m.G14
	if i == d0 {
		goto X
	}
	d1 = m.G5
	if i != d1 {
		goto a4
	}
X:
	d2 = m.G26
	bV = base.B2i32(i == d2)
a5:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bW {
		goto Y
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bX
	if bX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if bV == 0 {
		goto a6
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	W = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto Z
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	if W != 0 {
		goto a8
	}
	e = 535
	goto a
a4:
	bU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bU {
		bV = bU
		goto a5
	}
	cJ = 534
	aa = i
	goto B
a6:
	b3 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[68])))
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, d5, ay, d6)
	a = m.M
	if H == 0 {
		goto a9
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		j = H
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b4 + 1
	j = H
aa:
	ea = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eb = m.G32
	if ea != eb {
		goto ba
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b7 + 1
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b8 + 1
bc:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ab
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	ec = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[67])))
	if cb == 0 {
		goto bd
	}
	J = I
	cd = b + 64
	p = cb
	K = X
	ce = 2
be:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bf:
	Y = m.Env.PyObject_Vectorcall(m, K, cd, ce, p)
	a = m.M
	if J == 0 {
		goto t
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto t
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto ac
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	if Y != 0 {
		goto bg
	}
	e = 537
	goto a
a8:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 == 0 {
		aE = W
		goto o
	}
	goto b
a9:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto ae
	}
	d7 = m.G20
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, b5, d8)
	a = m.M
	if d9 != 0 {
		goto bh
	}
	e = 537
	goto a
ae:
	b6 = Fn3555(m, ay)
	a = m.M
	if b6 != 0 {
		j = b6
		goto aa
	}
	e = 537
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bi:
	N = j
	O = 537
	P = 0
	goto z
bd:
	L = I
	aA = 537
	aB = X
	goto x
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ed = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[67])))
	if cc == az {
		goto bi
	}
	J = az
	cd = b + 68
	p = cc
	K = j
	ce = -2147483647
	goto be
bg:
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cm {
		goto b
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cn
	if cn != 0 {
		goto b
	}
	aE = Y
	goto o
aA:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cq + 1
bj:
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	q = aD
	cu = b + 64
	cv = 2
	z = aC
	goto aB
aE:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cG {
		goto b
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cH
	if cH != 0 {
		goto b
	}
	aE = Z
	goto o
}
func Fn5034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eZ, b, bX, e0, aL, bY, bh, bZ, bi, b0, e1, e2, bj, b1, bk, b2 int32
	var aM, e3, e4, e5, e6, e7, b3, bl, bm, b4, e8, b5, b6, bn, S, T int32
	var e9, fa, fb, fc, b7, U, aN, b8, e, b9, ca, fd, bo, fe, Z, cb int32
	var cc, ff, fg, fh, cd, s, fi, fj, bp, bq, ce, cf, cg, ch, aa, ci int32
	var cj, V, ck, i, cl, cm, cn, co, br, bs, cp, fk, fl, cq, cr, cs int32
	var aO, fm, ct, fn, bt, aP, aQ, aR, cu, aS, f, ab, bu, j, k, l int32
	var t, fo, fp, cv, fq, bv, cw, bw, cx, cy, bx, by, cz, cA, fr, fs int32
	var ft, ac, cB, cC, cD, cE, cF, cG, cH, cI, fu, D, cJ, fv, cK, fw int32
	var fx, fy, fz, fA, cL, cM, fB, fC, cN, fD, cO, fE, fF, p, cP, cQ int32
	var cR, fG, fH, q, cS, bz, cT, cU, cV, cW, fI, fJ, cX, cY, fK, fL int32
	var cZ, c0, c1, c2, c3, fM, fN, fO, fP, c4, c5, fQ, fR, ad, c6, c7 int32
	var aT, c8, aU, u, c9, da, db, fS, bA, fT, ae, dc, dd, fU, fV, fW int32
	var de, v, fX, fY, bB, bC, df, dg, dh, di, af, dj, dk, W, dl, n int32
	var dm, dn, do, dp, E, ag, dq, fZ, f0, dr, ds, dt, aV, du, f1, dv int32
	var f2, aW, aX, bD, aY, dw, aZ, c, ah, F, g, h, f3, f4, dx, f5 int32
	var bE, dy, bF, dz, bG, dA, bH, dB, dC, f6, f7, f8, dD, dE, dF, dG int32
	var d, dH, f9, ga, dI, dJ, a0, dK, gb, dL, bI, dM, dN, ai, gc, gd int32
	var ge, gf, bJ, dO, dP, gg, gh, gi, a1, dQ, bK, dR, dS, bL, dT, aj int32
	var ak, dU, dV, o, dW, dX, gj, bM, G, al, dY, gk, gl, dZ, d0, d1 int32
	var d2, d3, H, X, d4, d5, d6, d7, gm, a2, d8, d9, ea, gn, eb, ec int32
	var gp, gq, gr, am, an, ao, ap, aq, ed, ee, ef, eg, eh, ei, ej, ek int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, ar, as, at, au, av, aw, ax, ay int32
	var az, a3, a4, a5, a6, a7, a8, a9, ba, bb, el, em, I, J, K, L int32
	var N, O, P, Q, en, eo, aA, ep, eq, er, aB, aC, aD, aE, es, et int32
	var eu, ev, ew, ex, ey, bV, w, x, y, Y, z, R, aF, A, B, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, bW, aG int32
	var aH, eO, eP, C, r, bc, eQ, eR, bd, eS, eT, aI, be, gs, gt, gu int32
	var bf, eU, eV, bg, eW, eX, eY, aJ, aK int32
	var gv int64
	_, _, _, _, _, _ = e5, fz, gf, gi, gr, gu
	eZ = m.G0
	b = eZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e0
	gv = *(*int64)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	if l3 == 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto c
	}
	if aL == 0 {
		goto M
	}
	bY = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto N
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM + 78193
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM + 29060
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_Format(m, e4, aM+106516, b+64)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bg == 0 {
		goto o
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eW {
		goto o
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eX
	if eX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	eY = m.G1
	Fn4659(m, eY+78166, 1267, eY+1823)
	a = m.M
	aJ = 0
	aK = b
e:
	m.G0 = aK + 144
	return aJ
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bf == 0 {
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eV
	if eV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be + 78193
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be + 29060
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, be+106516, b+96)
	a = m.M
	goto c
ax:
	aI = S + 2
	goto a
ay:
	aI = S + 3
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b8 = 0
	e = m.Env.PySet_New(m, b8)
	a = m.M
	if e != 0 {
		goto az
	}
	b9 = m.G1
	Fn4659(m, b9+78166, 1272, b9+1823)
	a = m.M
	C = b8
	r = b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if bc == 0 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eQ {
		goto p
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eR
	if eR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+140))
	if bd == 0 {
		aJ = C
		aK = r
		goto e
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eS {
		aJ = C
		aK = r
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT
	if eT != 0 {
		aJ = C
		aK = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aJ = C
	aK = r
	goto e
O:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bn = l2
		goto aA
	}
	bl = l2
	bm = b + 136 + l2<<2
	b4 = b3
aB:
	e8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if e8 == 0 {
		aI = bl
		goto a
	}
	b5 = bl + 1
	b6 = b4 + -1
	if b6 != 0 {
		bl = b5
		bm = bm + 4
		b4 = b6
		goto aB
	}
	bn = b5
aA:
	if uint32(l2+1) < 3 {
		goto f
	}
	S = bn
	T = b + 136 + bn<<2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e9 == 0 {
		aI = S
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if fa != 0 {
		goto aD
	}
	aI = S + 1
	goto a
au:
	e6 = m.G1
	e7 = Fn4926(m, l3, bY, b+120, b+136, l2, aL, e6+78193)
	a = m.M
	if e7 < 0 {
		goto c
	}
	goto O
M:
	if l2 != 2 {
		goto aw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b1 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b1 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b2 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b2 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	goto f
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b0 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	e1 = m.G1
	e2 = Fn4926(m, l3, bY, b+120, b+136, l2, aL, e1+78193)
	a = m.M
	if e2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto O
av:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bZ + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bh
	goto N
aD:
	fb = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fb == 0 {
		goto ax
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fc == 0 {
		goto ay
	}
	b7 = S + 4
	if b7 != 2 {
		S = b7
		T = T + 16
		goto aC
	}
	goto f
az:
	ca = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[77])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[78])))
	fe = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fd, bo, fe)
	a = m.M
	if Z == 0 {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cb {
		s = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb + 1
	s = Z
P:
	fi = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fj = m.G32
	if fi == fj {
		goto aJ
	}
	aa = s
	ci = -2147483647
	cj = b + 124
	V = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	ck = 0
	i = Fn4655(m, aa, cj, ci, ck)
	a = m.M
	if V == ck {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto Q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Q:
	br = 1274
	bs = 0
	if i != 0 {
		goto aL
	}
	aB = 0
	aC = bs
	aD = e
	aE = br
h:
	es = 0
	et = aB
	eu = es
	ev = aC
	ew = aD
	ex = aE
	ey = es
aM:
	bV = 0
	w = bV
	x = et
	y = eu
	Y = ev
	z = bV
	R = ew
	aF = ex
	A = ey
	B = bV
i:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto R
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	if x == 0 {
		goto r
	}
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eB {
		goto r
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eC
	if eC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if y == 0 {
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eD {
		goto s
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eE
	if eE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if A == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eF {
		goto t
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eG
	if eG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto u
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eJ {
		goto v
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eK
	if eK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if B == 0 {
		goto w
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto w
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	eN = m.G1
	Fn4659(m, eN+78166, aF, eN+1823)
	a = m.M
	bW = 0
	if Y == bW {
		C = bW
		r = b
		goto g
	}
	aG = bW
	aH = Y
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eO {
		C = aG
		r = b
		goto g
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eP
	if eP != 0 {
		C = aG
		r = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	C = aG
	r = b
	goto g
T:
	er = 0
	aB = er
	aC = er
	aD = e
	aE = 1274
	goto h
aI:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto aN
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, cc, fg)
	a = m.M
	if fh == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	cd = Fn4666(m, bo)
	a = m.M
	if cd == 0 {
		goto T
	}
	s = cd
	goto P
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ce {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ce + 1
aO:
	cf = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf + 1
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		goto U
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	aa = bp
	ci = 2
	cj = b + 120
	V = bq
	goto aK
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fk = m.G11
	if cp == fk {
		goto aQ
	}
	fl = m.G13
	if cp != fl {
		goto aR
	}
aQ:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq <= 1073741823 {
		goto aS
	}
	aS = 0
	f = i
	ab = 0
x:
	bu = 0
	j = bu
	k = bu
	l = bu
	t = aS
y:
	if ab != 0 {
		goto aT
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fp = m.G11
	cv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fo != fp {
		goto aU
	}
	if cv <= t {
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(fq+t<<2)))
	cw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cw < 1073741824 {
		cy = cw
		bx = bv
		goto V
	}
	by = bv
W:
	aU = t + 1
	u = by
aV:
	if j == 0 {
		goto z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto z
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = da
	if da != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	db = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[77])))
	bA = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[79])))
	fT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bA, fT)
	a = m.M
	if ae == 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dc {
		v = ae
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dc + 1
	v = ae
X:
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G32
	if fX == fY {
		goto aX
	}
	af = v
	dj = b + 124
	dk = -2147483647
	W = 0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	dl = 0
	n = Fn4655(m, af, dj, dk, dl)
	a = m.M
	if W == dl {
		goto A
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dm {
		goto A
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dn
	if dn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	do = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	E = 0
	ag = 1275
	if n == E {
		ej = ag
		ek = E
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fZ = m.G11
	if dq == fZ {
		goto aZ
	}
	f0 = m.G13
	if dq != f0 {
		goto a0
	}
aZ:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	if dr <= 1073741823 {
		goto a1
	}
	aZ = 0
	c = n
	ah = 0
B:
	F = aZ
	g = k
	h = l
a2:
	if ah != 0 {
		goto a3
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f4 = m.G11
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f3 != f4 {
		goto a4
	}
	if dx <= F {
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f5+F<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dy < 1073741824 {
		bG = bE
		dA = dy
		goto aa
	}
	bH = bE
ab:
	dG = F + 1
	d = bH
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f9 = m.G13
	if dH == f9 {
		goto a6
	}
	ga = m.G11
	if dH != ga {
		goto a7
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dI != 2 {
		ai = dI
		goto ac
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dK {
		dL = dJ
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dK + 1
	gb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dL = gb
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dM <= 1073741823 {
		dS = a0
		bL = bI
		dT = dM
		goto ad
	}
	aj = a0
	ak = bI
ae:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dU {
		H = aj
		X = ak
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dV
	if dV == 0 {
		d1 = d
		d2 = aj
		d3 = ak
		goto af
	}
	H = aj
	X = ak
l:
	if g == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	gm = m.Env.PySet_Add(m, e, H)
	a = m.M
	if gm == 0 {
		F = dG
		g = H
		h = X
		goto a2
	}
	a2 = 0
	a3 = u
	a4 = c
	a5 = a2
	a6 = a2
	a7 = H
	a8 = X
	a9 = a2
	ba = 1273
	bb = a2
a9:
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		I = a3
		J = a4
		K = a5
		L = a6
		N = a7
		O = a9
		P = ba
		Q = bb
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	I = a3
	J = a4
	K = a5
	L = a6
	N = a7
	O = a9
	P = ba
	Q = bb
E:
	if N == 0 {
		goto F
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < en {
		goto F
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eo
	if eo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	aA = 0
	if I == aA {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		w = J
		x = K
		y = L
		Y = aA
		z = O
		R = e
		aF = P
		A = f
		B = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	w = J
	x = K
	y = L
	Y = aA
	z = O
	R = e
	aF = P
	A = f
	B = Q
	goto i
ag:
	if 1073741823 < bt {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	cu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		aS = aP
		f = aQ
		ab = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aS = aP
	f = aQ
	ab = aR
	goto x
aR:
	aO = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aO == 0 {
		aB = i
		aC = bs
		aD = e
		aE = br
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+112))
	if ct != 0 {
		goto ba
	}
	et = i
	eu = 0
	ev = bs
	ew = e
	ex = br
	ey = aO
	goto aM
aS:
	cr = cq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	cs = 0
	bt = cr
	aP = cs
	aQ = i
	aR = cs
	goto ag
ba:
	fn = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = fn
	aP = -1
	aQ = aO
	aR = ct
	goto ag
m:
	if aw == 0 {
		I = ar
		J = as
		K = at
		L = au
		N = av
		O = ax
		P = ay
		Q = az
		goto E
	}
	a3 = ar
	a4 = as
	a5 = at
	a6 = au
	a7 = av
	a8 = aw
	a9 = ax
	ba = ay
	bb = az
	goto a9
G:
	ar = u
	as = bO
	at = 0
	au = bP
	av = bQ
	aw = bR
	ax = bS
	ay = bT
	az = bU
	goto m
Z:
	bN = 0
	bO = bN
	bP = bN
	bQ = k
	bR = l
	bS = bN
	bT = ej
	bU = ek
	goto G
ah:
	ej = 1275
	ek = 0
	goto Z
ai:
	ar = u
	as = ed
	at = ee
	au = 0
	av = ef
	aw = eg
	ax = eh
	ay = ag
	az = ei
	goto m
b:
	ed = am
	ee = an
	ef = ao
	eg = ap
	eh = 0
	ei = aq
	goto ai
aj:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		goto ak
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ak:
	gn = Fn4931(m)
	a = m.M
	if gn != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	eb = m.G1
	if G != 0 {
		goto bc
	}
	ec = 29060
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb + ec
	gp = m.G34
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, eb+55638, b+32)
	a = m.M
bb:
	bO = c
	bP = G
	bQ = g
	bR = h
	bS = 0
	bT = ag
	bU = 0
	goto G
j:
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cB {
		goto al
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cC
	if cC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if l == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cD {
		goto H
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if k == 0 {
		goto I
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cF {
		goto I
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cG
	if cG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto J
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	fu = m.G1
	D = Fn5000(m, fu+944996, e, U)
	a = m.M
	if D != 0 {
		goto be
	}
	aT = 1278
K:
	c8 = m.G1
	Fn4659(m, c8+78166, aT, c8+1823)
	a = m.M
	aG = 0
	aH = e
	goto S
aT:
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if cz != 0 {
		aU = t
		u = cz
		goto aV
	}
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto j
	}
	fr = m.G15
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = Fn4694(m, cA, fs)
	a = m.M
	if ft != 0 {
		goto bf
	}
	ac = 0
	ar = j
	as = ac
	at = ac
	au = ac
	av = k
	aw = l
	ax = ac
	ay = 1274
	az = ac
	goto m
V:
	*(*int32)(unsafe.Add(a, uint32(bx))) = cy + 1
	by = bx
	goto W
aU:
	if cv <= t {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f+16+t<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cx {
		by = bw
		goto W
	}
	cy = cx
	bx = bw
	goto V
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
be:
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fv = m.G44
	if cJ != fv {
		cK = m.G1
		fw = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + 12900
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
		fx = m.G16
		fy = *(*int32)(unsafe.Add(a, uint32(fx)))
		fz = m.Env.PyErr_Format(m, fy, cK+28825, b+48)
		a = m.M
		aB = 0
		aC = e
		aD = D
		aE = 1278
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto am
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
am:
	fB = m.G26
	if fA != 0 {
		ad = fB
		goto an
	}
	fC = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[80])))
	fD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cO == 0 {
		goto bg
	}
	fE = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, aN, cN)
	a = m.M
	p = fE
bh:
	cP = 1279
	if p == 0 {
		aT = cP
		goto K
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cQ + 1
bi:
	cR = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	q = m.Env.PyObject_VectorcallMethod(m, fH, b+120, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto L
	}
	bz = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		cU = bz
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto L
	}
	cU = cT
bj:
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	if q == 0 {
		aT = cP
		goto K
	}
	cW = 0
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[83])))
	cX = Fn4981(m, q, fJ)
	a = m.M
	if cX < cW {
		c7 = cW
		goto ao
	}
	if cX != 0 {
		goto bk
	}
	cY = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[84])))
	cZ = Fn4981(m, q, fL)
	a = m.M
	if cZ < cY {
		c7 = cY
		goto ao
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c0 {
		goto ap
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c1
	if c1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	if cZ != 0 {
		goto n
	}
bl:
	fR = m.G14
	ad = fR
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c6 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6 + 1
bm:
	aG = ad
	aH = e
	goto S
ao:
	aB = c7
	aC = e
	aD = q
	aE = 1279
	goto h
bg:
	fF = m.Env.PyObject_GetAttr(m, aN, cN)
	a = m.M
	p = fF
	goto bh
n:
	fM = m.G26
	if U == fM {
		goto aq
	}
	fN = m.G14
	if U == fN {
		goto aq
	}
	fO = m.G5
	if U != fO {
		goto bn
	}
aq:
	fP = m.G26
	c5 = base.B2i32(U == fP)
bo:
	fQ = m.G26
	if c5 != 0 {
		ad = fQ
		goto an
	}
	goto bl
bk:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto n
bn:
	c4 = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= c4 {
		c5 = c4
		goto bo
	}
	aT = 1279
	goto K
aW:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bp
	}
	fU = m.G20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, dd, fV)
	a = m.M
	if fW == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	de = Fn4666(m, bA)
	a = m.M
	if de == 0 {
		goto ah
	}
	v = de
	goto X
aX:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < df {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = df + 1
bq:
	dg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dg {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dg + 1
br:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto ar
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	af = bB
	dj = b + 120
	dk = 2
	W = bC
	goto aY
as:
	if 1073741823 < bD {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	dw = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		aZ = aW
		c = aX
		ah = aY
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aZ = aW
	c = aX
	ah = aY
	goto B
a0:
	aV = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aV != 0 {
		goto bs
	}
	du = 0
	ed = du
	ee = n
	ef = k
	eg = l
	eh = du
	ei = E
	goto ai
a1:
	ds = dr + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	dt = 0
	aW = dt
	aX = n
	bD = ds
	aY = dt
	goto as
bs:
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	if dv == 0 {
		am = aV
		an = n
		ao = k
		ap = l
		aq = E
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = -1
	aX = aV
	bD = f2
	aY = dv
	goto as
k:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = u
		k = g
		l = h
		t = aU
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
	k = g
	l = h
	t = aU
	goto y
a3:
	dB = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if dB != 0 {
		dG = F
		d = dB
		goto a5
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = Fn4694(m, dC, f7)
	a = m.M
	if f8 != 0 {
		goto bt
	}
	dD = 0
	bO = c
	bP = dD
	bQ = g
	bR = h
	bS = dD
	bT = ag
	bU = E
	goto G
aa:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dA + 1
	bH = bG
	goto ab
a4:
	if dx <= F {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+16+F<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dz {
		bH = bF
		goto ab
	}
	bG = bF
	dA = dz
	goto aa
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
af:
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	H = d2
	X = d3
	goto l
a7:
	o = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if o == 0 {
		am = c
		an = d
		ao = g
		ap = h
		aq = E
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	gj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	G = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if G != 0 {
		goto bu
	}
	d8 = 0
	goto aj
ad:
	*(*int32)(unsafe.Add(a, uint32(bL))) = dT + 1
	aj = dS
	ak = bL
	goto ae
bv:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dQ + 1
bw:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741824 <= dR {
		aj = a1
		ak = bK
		goto ae
	}
	dS = a1
	bL = bK
	dT = dR
	goto ad
ac:
	if ai < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gc = m.G1
	gd = m.G34
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+106600, b)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = E
	goto b
a6:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dN == 2 {
		goto bv
	}
	ai = dN
	goto ac
bx:
	bJ = 0
	if ai < bJ {
		am = c
		an = d
		ao = g
		ap = h
		aq = bJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dO = m.G1
	if ai == 1 {
		goto by
	}
	dP = 29060
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dO + dP
	gg = m.G34
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dO+55638, b+16)
	a = m.M
	am = c
	an = d
	ao = g
	ap = h
	aq = bJ
	goto b
by:
	dP = 107136
	goto bz
bu:
	al = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if al == 0 {
		d8 = 1
		goto aj
	}
	dY = 0
	gk = m.T0[bM].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	gl = Fn4934(m, gk, 2)
	a = m.M
	if !(dY <= gl) {
		ar = u
		as = c
		at = dY
		au = G
		av = g
		aw = h
		ax = al
		ay = ag
		az = o
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dZ {
		H = G
		X = al
		goto l
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d0
	if d0 != 0 {
		H = G
		X = al
		goto l
	}
	d1 = o
	d2 = G
	d3 = al
	goto af
bc:
	ec = 107136
	goto bd
}
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, dz, b, c, dA, dB, ar, aX, dC, dD, dE, dF, dG, dH, aY, as int32
	var dI, aZ, dJ, dK, x, a0, a1, a2, a3, dL, dM, dN, dO, dP, a4, R int32
	var dQ, dR, dS, dT, a5, a6, at, au, av, aw, a7, a8, a9, ba, dU, ax int32
	var dV, S, bb, bc, dW, dX, dY, bd, ay, be, bf, dZ, az, d0, T, bg int32
	var bh, d1, d2, d3, bi, aA, bj, q, bk, d4, aB, d5, U, bl, bm, d6 int32
	var d7, d8, bn, r, d9, bo, aC, ea, bp, eb, ec, y, ed, ee, ac, ad int32
	var bq, br, bs, bt, V, K, bu, bv, ef, eg, z, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, aD, bI, bJ, ae, bK, bL, bM, bN, af int32
	var bO, bP, eh, aE, bQ, s, ei, bR, aF, ej, bS, ek, el, A, W, em int32
	var en, ag, aG, bT, bU, bV, bW, B, X, bX, bY, bZ, eo, C, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, ep, D, cc, cd, E, eq int32
	var ce, cf, er, es, cg, d, et, ch, ci, F, cj, ck, cl, ah, eu, G int32
	var cm, ev, ai, aH, cn, co, cp, cq, Y, L, cr, cs, aI, Z, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, ew, aJ, H, ex, cC, aK, cD, aL, cE int32
	var ey, k, l, n, ez, cF, aM, eA, cG, eB, eC, e, aj, eD, eE, eF int32
	var eG, eH, eI, eJ, cH, eK, eL, t, eM, cI, eN, cJ, eO, eP, aN, eQ int32
	var eR, eS, eT, aO, aa, cK, cL, cM, cN, cO, cP, cQ, cR, eU, ak, cS int32
	var cT, aP, aQ, o, N, O, cU, al, cV, cW, cX, cY, cZ, c0, c1, eV int32
	var c2, eW, c3, eX, c4, eY, eZ, e0, c5, e1, e2, e3, e4, P, c6, c7 int32
	var c8, c9, e5, e6, aR, da, db, I, u, i, v, w, aS, e7, e8, dc int32
	var e9, fa, fb, ab, p, dd, de, df, dg, fc, fd, fe, ff, fg, aT, dh int32
	var di, fh, fi, fj, fk, aU, fl, aV, fm, fn, dj, dk, fo, dl, aW, am int32
	var an, f, g, h, ao, dm, dn, do, dp, j, J, ap, dq, dr, aq, ds int32
	var dt, du, dv, fp, dw, fq, dx int32
	var dy int64
	Q = 0
	dz = m.G0
	b = dz - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dA {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		dx = Q
	}
ap:
	m.G0 = b + 32
	return dx
f:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dx = fq
	goto ap
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ap == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dr
	if dr != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aq == 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto h
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto i
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fp == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	dw = m.G1
	Fn6255(m, dw+48387, J, dw+2714)
	a = m.M
	goto d
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 0 {
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dm {
		goto j
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dn
	if dn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
j:
	if f == 0 {
		j = g
		J = h
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		j = g
		J = h
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		j = g
		J = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	J = h
	goto b
e:
	f = 0
	g = am
	h = an
	goto a
k:
	f = 0
	g = aW
	h = 409
	goto a
A:
	aW = 0
	goto k
l:
	dl = 0
	f = dl
	g = dl
	h = W
	goto a
c:
	Fn6160(m, I)
	a = m.M
	aS = 0
	Fn6160(m, aS)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6160(m, e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6160(m, e8)
	a = m.M
	dc = m.G1
	Fn6255(m, dc+48371, 410, dc+2714)
	a = m.M
	Fn6697(m, l1, b+16, b+20, b+24)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	ab = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if ab == aS {
		goto m
	}
	p = Fn6295(m, i, ab, 0)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto B
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	df = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if p == 0 {
		goto m
	}
	fc = m.G26
	if p == fc {
		goto D
	}
	fd = m.G14
	if p == fd {
		goto D
	}
	fe = m.G5
	if p != fe {
		goto aq
	}
D:
	ff = m.G26
	aT = base.B2i32(p == ff)
ar:
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if aT < 0 {
		goto m
	}
	if aT != 0 {
		goto as
	}
	fh = m.Env.PyThreadState_Get(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6286(m, fh, fi, fj, fk)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
m:
	Fn6707(m, l1, v, u, w)
	a = m.M
	aW = aS
	goto k
n:
	aR = 0
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		am = aR
		an = W
		goto e
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		am = aR
		an = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = 0
	g = aR
	h = W
	goto a
at:
	e5 = m.G4
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetObject(m, e6, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto n
o:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aQ
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	if al == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cW {
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	if o == c2 {
		goto s
	}
	eW = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[85])))
	eX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if c4 != 0 {
		goto au
	}
	eY = m.Env.PyObject_Call(m, o, c3, int32(0))
	a = m.M
	P = eY
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if P == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c8 {
		goto s
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c9
	if c9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eV
	goto d
H:
	ei = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[86])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bS == 0 {
		goto av
	}
	ek = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, aF, bR)
	a = m.M
	A = ek
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	W = 409
	if A == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = m.G32
	if em == en {
		goto ax
	}
	B = 0
	X = s
	bX = b + 4
	bY = -2147483648
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	bZ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eo
	C = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[88])))
	if C == 0 {
		cb = B
		goto az
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
aA:
	b1 = m.Env.PyObject_Vectorcall(m, X, bX, bY, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b1
	if B == 0 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b2 {
		goto t
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b3
	if b3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b4 {
		goto I
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b5
	if b5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto J
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	if b1 != 0 {
		goto aB
	}
	cb = ca
az:
	f = cb
	g = 0
	h = W
	goto a
L:
	bQ = 0
	f = bQ
	g = bQ
	h = 413
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	goto d
M:
	bk = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[89])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[90])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, d4, aB, d5)
	a = m.M
	if U == 0 {
		goto aC
	}
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bl {
		r = U
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bl + 1
	r = U
N:
	d9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[86])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bp == 0 {
		goto aD
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	y = eb
aE:
	if y != 0 {
		goto aF
	}
	f = 0
	g = r
	h = 413
	goto a
O:
	f = 0
	g = bj
	h = 412
	goto a
P:
	bj = 0
	goto O
Q:
	if a9 == 0 {
		goto aG
	}
	ba = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[89])))
	ax = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[91])))
	dV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, dU, ax, dV)
	a = m.M
	if S == 0 {
		goto aH
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	s = S
	goto H
ao:
	if l2 == 0 {
		goto P
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a8 {
		aE = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a8 + 1
	aE = l2
	goto u
an:
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = dy
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = dy
	if l2 != 0 {
		goto aJ
	}
	I = 0
	u = aw
	i = au
	v = at
	w = av
	goto c
am:
	dB = m.G5
	if l2 == dB {
		goto aK
	}
	ar = 0
	aX = 401
	if l2 == ar {
		am = ar
		an = aX
		goto e
	}
	dC = m.G1
	dD = m.G16
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	m.Env.PyErr_SetString(m, dE, dC+68209)
	a = m.M
	am = ar
	an = aX
	goto e
aK:
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[92])))
	if dG == 0 {
		goto R
	}
	dH = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[86])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if aZ == 0 {
		goto aL
	}
	dJ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, as, aY)
	a = m.M
	x = dJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	a0 = 406
	if x != 0 {
		goto aN
	}
	j = 0
	J = a0
	goto b
R:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dQ = m.G26
	if R == dQ {
		goto S
	}
	dR = m.G14
	if R == dR {
		goto S
	}
	dS = m.G5
	if R != dS {
		goto aO
	}
S:
	dT = m.G26
	a9 = base.B2i32(R == dT)
	goto Q
aL:
	dK = m.Env.PyObject_GetAttr(m, as, aY)
	a = m.M
	x = dK
	goto aM
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto T
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	dL = m.G5
	if x != dL {
		goto R
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[93])))
	dO = m.G12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	a4 = 0
	Fn6291(m, dP, dN, a4, a4)
	a = m.M
	j = a3
	J = a0
	goto b
aO:
	a5 = 0
	a6 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if a5 <= a6 {
		a9 = a6
		goto Q
	}
	f = 0
	g = a5
	h = 408
	goto a
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a7 {
		aP = l2
		aQ = aw
		o = au
		N = at
		O = av
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a7 + 1
	aP = l2
	aQ = aw
	o = au
	N = at
	O = av
	goto o
aG:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	bf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[89])))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[94])))
	d0 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, dZ, az, d0)
	a = m.M
	if T == be {
		goto aP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bg {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bg + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	q = T
	goto M
aH:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto U
	}
	dW = m.G20
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bc, dX)
	a = m.M
	if dY != 0 {
		goto aR
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	aW = bd
	goto k
U:
	ay = Fn6258(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	if ay != 0 {
		s = ay
		goto H
	}
	goto A
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aP:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto V
	}
	d1 = m.G20
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_GivenExceptionMatches(m, bh, d2)
	a = m.M
	if d3 != 0 {
		goto aS
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	bj = bi
	goto O
V:
	aA = Fn6258(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	if aA != 0 {
		q = aA
		goto M
	}
	goto P
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aC:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aT
	}
	d6 = m.G20
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_GivenExceptionMatches(m, bm, d7)
	a = m.M
	if d8 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	bn = Fn6258(m, aB)
	a = m.M
	if bn == 0 {
		goto L
	}
	r = bn
	goto N
aD:
	ec = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	y = ec
	goto aE
aF:
	ed = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ee = m.G32
	if ed == ee {
		goto aU
	}
	V = q
	K = 0
	bu = b | 4
	bv = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ef = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	eg = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[95])))
	if z == 0 {
		bI = y
		bJ = r
		goto aW
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bw + 1
aX:
	bx = m.Env.PyObject_Vectorcall(m, V, bu, bv, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	if K == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto W
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto X
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	bE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bE {
		goto Y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto Z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	if bx != 0 {
		goto aY
	}
	bI = aD
	bJ = aD
aW:
	f = bI
	g = bJ
	h = 412
	goto a
aU:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
aZ:
	br = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < br {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = br + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto aa
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	V = ad
	K = ac
	bu = b
	bv = 2
	goto aV
aY:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bK = Fn6701(m, l0, ae, b+28)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto ab
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bN
	if bK == 1 {
		goto a1
	}
	if bK != 0 {
		j = bN
		J = 412
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = eh
	goto u
a1:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bO {
		goto w
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bP
	if bP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
av:
	el = m.Env.PyObject_GetAttr(m, aF, bR)
	a = m.M
	A = el
	goto aw
ax:
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT + 1
a2:
	bU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bV {
		goto ac
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	if bW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	B = aG
	X = ag
	bX = b
	bY = 1
	goto ay
aB:
	ep = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[96])))
	E = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if E == 0 {
		goto a4
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(eq)+136))
	if ce != 0 {
		goto a5
	}
	cf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cf {
		d = E
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cf + 1
	d = E
ad:
	et = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[97])))
	F = m.Env.X_PyType_Lookup(m, ch, ci)
	a = m.M
	if F == 0 {
		goto at
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+136))
	if ck != 0 {
		goto a6
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cl + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	G = F
	cm = cj
a8:
	ev = m.G32
	if cm == ev {
		goto a9
	}
	Y = G
	L = 0
	cr = b + 4
	cs = -2147483648
ba:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Z = Fn6235(m, Y, cr, cs, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	if L == aI {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto x
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		goto ae
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	if Z == cx {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cy {
		goto af
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cz
	if cz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cA {
		goto ag
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cB
	if cB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ag:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aJ = ew
bb:
	H = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if H == 0 {
		goto bc
	}
	ex = m.G5
	if H != ex {
		goto bd
	}
bc:
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if cC != 0 {
		aJ = cC
		goto bb
	}
	aK = 0
	k = aK
	l = aK
	n = aK
be:
	ez = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[86])))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(eA)+72))
	if cG == 0 {
		goto bf
	}
	eB = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, aM, cF)
	a = m.M
	e = eB
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	if e != 0 {
		goto bh
	}
	I = 0
	u = k
	i = d
	v = l
	w = n
	goto c
a5:
	cg = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, E, D, cc)
	a = m.M
	if cg == 0 {
		goto l
	}
	d = cg
	goto ad
a4:
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetObject(m, es, cd)
	a = m.M
	goto l
a6:
	ah = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, F, D, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if ah == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	G = ah
	cm = eu
	goto a8
a9:
	ai = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cn {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cn + 1
bi:
	co = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < co {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = co + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	cp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ah:
	Y = ai
	L = aH
	cr = b
	cs = 1
	goto ba
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cD + 1
bk:
	aL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cE + 1
bl:
	ey = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	k = H
	l = aL
	n = ey
	goto be
bf:
	eC = m.Env.PyObject_GetAttr(m, aM, cF)
	a = m.M
	e = eC
	goto bg
bh:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eD = m.G5
	if aj == eD {
		eE = m.G1
		eF = m.G16
		eG = *(*int32)(unsafe.Add(a, uint32(eF)))
		m.Env.PyErr_SetString(m, eG, eE+67335)
		a = m.M
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eI = m.G9
	if eH != eI {
		goto bm
	}
	eJ = m.Env.PyDict_Copy(m, aj)
	a = m.M
	t = eJ
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	if t == 0 {
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eM = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[98])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(eN)+64))
	if cJ == 0 {
		goto bo
	}
	eO = m.G1
	eP = m.Env.Py_EnterRecursiveCall(m, eO+14034)
	a = m.M
	if eP != 0 {
		goto y
	}
	aN = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, e, cI, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aN == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	aa = aN
bq:
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto aj
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cO = Fn6701(m, l0, aa, b+28)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cR
	if cO == 1 {
		goto br
	}
	if cO != 0 {
		I = cR
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aP = eU
	aQ = k
	o = d
	N = l
	O = n
	goto o
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	eK = m.G9
	eL = Fn6235(m, eK, b+4, -2147483647, cH)
	a = m.M
	t = eL
	goto bn
bo:
	aO = m.Env.PyObject_Call(m, e, cI, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	if aO == 0 {
		I = e
		u = k
		i = d
		v = l
		w = n
		goto c
	}
	aa = aO
	goto bq
y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	I = e
	u = k
	i = d
	v = l
	w = n
	goto c
bp:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto y
	}
	eR = m.G1
	eS = m.G24
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+53068)
	a = m.M
	goto y
br:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
au:
	eZ = m.G1
	e0 = m.Env.Py_EnterRecursiveCall(m, eZ+14034)
	a = m.M
	if e0 != 0 {
		goto al
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, o, c3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		P = c5
		goto F
	}
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 != 0 {
		goto al
	}
	e2 = m.G1
	e3 = m.G24
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+53068)
	a = m.M
al:
	P = 0
	goto F
as:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6160(m, fl)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6160(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	fn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn6160(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	Fn6707(m, l1, v, u, w)
	a = m.M
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		goto d
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = dk + 1
	goto d
aq:
	fg = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	aT = fg
	goto ar
}
func Fn6812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, dy, b, d, dz, dA, aY, dB, dC, dD, aZ, dE, ak, dF, J, a0 int32
	var a1, dG, dH, dI, a2, f, dJ, dK, al, am, a3, a4, a5, a6, w, K int32
	var a7, a8, dL, a9, x, ba, bb, bc, bd, dM, dN, be, dO, bf, dP, dQ int32
	var y, dR, bg, bh, dS, bi, an, dT, bj, dU, dV, ao, dW, bk, ap, dX int32
	var bl, dY, dZ, ab, d0, d1, d2, d3, d4, aq, d5, bm, ar, d6, bn, d7 int32
	var d8, as, d9, bo, at, ea, bp, eb, ec, au, L, ed, ee, ef, eg, bq int32
	var br, av, bs, eh, ei, bt, ej, ek, el, n, aw, em, bu, bv, bw, ax int32
	var bx, en, eo, by, ep, eq, er, e, bz, es, N, et, eu, ay, ev, ew int32
	var ex, g, ey, ez, eA, eB, eC, az, bA, bB, bC, eD, O, bD, bE, eE int32
	var eF, eG, bF, bG, eH, aA, eI, P, bH, bI, eJ, eK, eL, bJ, eM, eN int32
	var eO, bK, eP, bL, eQ, eR, bM, Q, eS, eT, eU, bN, bO, eV, eW, aB int32
	var eX, eY, eZ, aC, aD, bP, bQ, ac, bR, e0, e1, e2, e3, e4, e5, e6 int32
	var bS, R, e7, e8, j, e9, fa, aE, aF, bT, bU, bV, bW, bX, S, o int32
	var bY, fb, bZ, fc, p, b0, T, b1, b2, b3, b4, aG, b5, b6, b7, fd int32
	var aH, fe, U, b8, b9, ff, fg, fh, ca, cb, aI, h, fi, fj, aJ, aK int32
	var cc, cd, ce, cf, z, q, cg, ch, fk, aL, fl, fm, r, ci, V, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, fn, k, fo, fp, aM, aN, ct int32
	var cu, cv, cw, aO, W, cx, cy, fq, fr, fs, X, cz, cA, cB, cC, cD int32
	var cE, aP, cF, cG, cH, cI, ft, i, fu, fv, aQ, aR, cJ, cK, cL, cM int32
	var Y, cN, A, cO, fw, cP, s, cQ, cR, cS, cT, cU, fx, fy, B, cV int32
	var cW, fz, fA, cX, cY, cZ, c0, aS, c1, fB, l, fC, fD, aT, aU, c2 int32
	var c3, c4, c5, C, Z, c6, c7, fE, fF, fG, c8, aa, c9, da, db, dc int32
	var dd, de, df, dg, aV, dh, di, dj, dk, fH, ad, dl, dm, dn, D, t int32
	var E, F, do, dp, ae, af, ag, aW, dq, dr, G, H, I, ah, ai, aj int32
	var ds, dt, u, v, du, dv, c, fI, dw, fJ, dx int32
	aX = 0
	dy = m.G0
	b = dy - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	default:
		dx = aX
	}
ae:
	m.G0 = b + 32
	return dx
l:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dx = fJ
	goto ae
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto l
a:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fI == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	dw = m.G1
	Fn6255(m, dw+71146, c, dw+2714)
	a = m.M
	goto b
g:
	if u == 0 {
		c = v
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		c = v
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = v
	goto a
v:
	ds = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ds {
		u = ah
		v = ai
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dt
	if dt != 0 {
		u = ah
		v = ai
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	u = ah
	v = ai
	goto g
c:
	if I == 0 {
		u = G
		v = H
		goto g
	}
	ah = G
	ai = H
	aj = I
	goto v
af:
	G = 0
	H = E
	I = F
	goto c
w:
	aW = 0
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		G = aW
		H = af
		I = ag
		goto c
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		G = aW
		H = af
		I = ag
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	G = aW
	H = af
	I = ag
	goto c
d:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto x
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if D == 0 {
		goto af
	}
	ae = D
	af = E
	ag = F
	goto w
y:
	D = dn
	t = e
	E = 1409
	F = 0
	goto d
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dl {
		goto m
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dm
	if dm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto l
h:
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < dk {
		goto b
	}
	fH = m.G5
	*(*int32)(unsafe.Add(a, uint32(fH))) = dk + 1
	goto b
e:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < c1 {
		l = aS
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = c1 + 1
	fB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = fB
ah:
	fC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fD = m.G32
	if fC == fD {
		goto ai
	}
	C = 0
	Z = l
	c6 = b | 4
	c7 = -2147483645
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	fE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fG
	c8 = 0
	aa = Fn6235(m, Z, c6, c7, c8)
	a = m.M
	if C == c8 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	db = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	dd = 1423
	if aa == 0 {
		c = dd
		goto a
	}
	de = Fn6701(m, l0, aa, b+28)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < df {
		goto A
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dg
	if dg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	if de == 1 {
		goto ag
	}
	if de != 0 {
		c = dd
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = di
	if di != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto h
o:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fv = m.G32
	if fu == fv {
		goto ak
	}
	Y = i
	cN = b + 4
	A = 0
	cO = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	fw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fw
	cP = 0
	s = Fn6235(m, Y, cN, cO, cP)
	a = m.M
	if A == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cQ {
		goto p
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cR
	if cR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cS {
		goto B
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cT
	if cT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if s != 0 {
		goto am
	}
	c = 1410
	goto a
an:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto l
i:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < cI {
		goto b
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = cI + 1
	goto b
q:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G32
	if dJ == dK {
		goto ao
	}
	w = 0
	K = f
	a7 = b + 4
	a8 = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	dL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	a9 = 0
	x = Fn6235(m, K, a7, a8, a9)
	a = m.M
	if w == a9 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto C
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
C:
	if x != 0 {
		goto aq
	}
	c = 1400
	goto a
ad:
	if l2 != 0 {
		goto h
	}
	c = 1423
	goto a
ac:
	if l2 != 0 {
		goto i
	}
	c = 1421
	goto a
ab:
	dA = m.G5
	if l2 == dA {
		goto ar
	}
	aY = 1399
	if l2 == 0 {
		c = aY
		goto a
	}
	dB = m.G1
	dC = m.G16
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+68209)
	a = m.M
	c = aY
	goto a
ar:
	aZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[89])))
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[99])))
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dE, ak, dF)
	a = m.M
	if J == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		f = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
	f = J
	goto q
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto D
	}
	dG = m.G20
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a1, dH)
	a = m.M
	if dI != 0 {
		goto at
	}
	c = 1400
	goto a
D:
	a2 = Fn6258(m, ak)
	a = m.M
	if a2 != 0 {
		f = a2
		goto q
	}
	c = 1400
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ao:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	w = am
	K = al
	a7 = b
	a8 = 2
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	dM = m.G5
	if x == dM {
		goto F
	}
	dN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[102])))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bf == 0 {
		goto aw
	}
	dP = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, x, be)
	a = m.M
	y = dP
ax:
	if y != 0 {
		goto ay
	}
	c = 1401
	goto a
s:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ed = m.G26
	if L == ed {
		goto G
	}
	ee = m.G14
	if L == ee {
		goto G
	}
	ef = m.G5
	if L != ef {
		goto az
	}
G:
	eg = m.G26
	br = base.B2i32(L == eg)
aA:
	if br == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	eh = m.G9
	ei = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[103])))
	if bs == eh {
		goto aB
	}
	ej = m.G10
	if bs != ej {
		goto aC
	}
aB:
	ek = Fn6799(m, av, bt)
	a = m.M
	n = ek
aD:
	if n != 0 {
		goto aE
	}
	c = 1408
	goto a
F:
	d5 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[100])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bn == 0 {
		goto aF
	}
	d7 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, ar, bm)
	a = m.M
	as = d7
aG:
	if as != 0 {
		goto aH
	}
	c = 1406
	goto a
aw:
	dQ = m.Env.PyObject_GetAttr(m, x, be)
	a = m.M
	y = dQ
	goto ax
ay:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if y != dR {
		goto F
	}
	dS = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[100])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bj == 0 {
		goto aI
	}
	dU = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, an, bi)
	a = m.M
	ao = dU
aJ:
	if ao != 0 {
		goto aK
	}
	c = 1402
	goto a
aI:
	dV = m.Env.PyObject_GetAttr(m, an, bi)
	a = m.M
	ao = dV
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ao
	dW = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[101])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bl == 0 {
		goto aL
	}
	dY = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, ap, bk)
	a = m.M
	ab = dY
aM:
	if ab != 0 {
		goto aN
	}
	c = 1403
	goto a
aL:
	dZ = m.Env.PyObject_GetAttr(m, ap, bk)
	a = m.M
	ab = dZ
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[92])))
	if d1 == 0 {
		goto s
	}
	d2 = m.G5
	if ab != d2 {
		goto s
	}
	d3 = m.G12
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aq = 0
	Fn6291(m, d4, aq, aq, aq)
	a = m.M
	c = 1404
	goto a
aF:
	d8 = m.Env.PyObject_GetAttr(m, ar, bm)
	a = m.M
	as = d8
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	d9 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[101])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if bp == 0 {
		goto aO
	}
	eb = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, at, bo)
	a = m.M
	au = eb
aP:
	if au != 0 {
		goto aQ
	}
	c = 1407
	goto a
aO:
	ec = m.Env.PyObject_GetAttr(m, at, bo)
	a = m.M
	au = ec
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = au
	goto s
az:
	bq = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aA
	}
	c = 1408
	goto a
aC:
	el = m.Env.PyObject_GetItem(m, av, bt)
	a = m.M
	n = el
	goto aD
aE:
	aw = 0
	em = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bu = m.Env.PySequence_Contains(m, em, n)
	a = m.M
	if !(aw <= bu) {
		D = aw
		t = n
		E = 1408
		F = 0
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if bu != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	en = m.G9
	eo = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[103])))
	if bx == en {
		goto aR
	}
	ep = m.G10
	if bx != ep {
		goto aS
	}
aR:
	eq = Fn6799(m, ax, by)
	a = m.M
	e = eq
aT:
	bz = 1409
	if e == 0 {
		c = bz
		goto a
	}
	es = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[104])))
	et = m.G5
	if N != et {
		goto aU
	}
	eu = m.G5
	if e != eu {
		goto j
	}
	O = 1
k:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if O == 0 {
		goto K
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eG = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[105])))
	bF = m.Env.PySequence_Contains(m, eF, eG)
	a = m.M
	if bF < 0 {
		c = bz
		goto a
	}
	if bF != 1 {
		goto K
	}
	bG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
	aA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[106])))
	eI = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aA, eI)
	a = m.M
	if P == 0 {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bH {
		i = P
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bH + 1
	i = P
	goto o
aS:
	er = m.Env.PyObject_GetItem(m, ax, by)
	a = m.M
	e = er
	goto aT
aW:
	eD = m.Env.PyUnicode_Equal(m, e, N)
	a = m.M
	O = base.B2i32(eD != 0)
	goto k
j:
	g = m.Env.PyObject_RichCompare(m, e, N, int32(2))
	a = m.M
	if g == 0 {
		dn = aw
		goto y
	}
	ey = m.G26
	if g == ey {
		goto L
	}
	ez = m.G14
	if g == ez {
		goto L
	}
	eA = m.G5
	if g != eA {
		goto aX
	}
L:
	eB = m.G26
	az = base.B2i32(g == eB)
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bC = 0
	if az < bC {
		dn = bC
		goto y
	}
	O = az
	goto k
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ev = m.G25
	if ay == ev {
		goto j
	}
	ew = m.G27
	if ay != ew {
		goto aZ
	}
	if e != N {
		goto j
	}
	O = 1
	goto k
aZ:
	ex = m.G33
	if ay != ex {
		goto j
	}
	if e != N {
		goto aW
	}
	O = 1
	goto k
aX:
	eC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	az = eC
	goto aY
K:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[107])))
	eO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bK = m.Env.PyUnicode_Join(m, eN, eO)
	a = m.M
	if bK != 0 {
		goto a0
	}
	c = 1412
	goto a
aV:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto N
	}
	eJ = m.G20
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, bI, eK)
	a = m.M
	if eL != 0 {
		goto a1
	}
	c = 1410
	goto a
N:
	bJ = Fn6258(m, aA)
	a = m.M
	if bJ != 0 {
		i = bJ
		goto o
	}
	c = 1410
	goto a
a1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	eP = m.G1
	bL = 1413
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[105])))
	bM = m.Env.PySequence_Contains(m, eQ, eR)
	a = m.M
	if bM < 0 {
		c = bL
		goto a
	}
	Q = d + 8
	if bM != 1 {
		goto f
	}
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[104])))
	bN = m.Env.PySequence_Contains(m, eT, eU)
	a = m.M
	if bN < 0 {
		c = bL
		goto a
	}
	if bN != 0 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	eV = m.G5
	eW = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[108])))
	if bO == eV {
		goto a2
	}
	eX = m.G5
	if aB != eX {
		goto a3
	}
a2:
	eY = m.Env.PyNumber_InPlaceAdd(m, bO, aB)
	a = m.M
	aC = eY
a4:
	if aC != 0 {
		goto a5
	}
	c = 1414
	goto a
f:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto a6
	}
	c = 1415
	goto a
a3:
	eZ = Fn6813(m, Q, aB)
	a = m.M
	aC = eZ
	goto a4
a5:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bP {
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bQ
	if bQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
a6:
	bR = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[109])))
	e2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	e3 = m.Env.PyDict_SetItem(m, ac, e1, e2)
	a = m.M
	if !(bR <= e3) {
		ae = ac
		af = 1415
		ag = bR
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e6 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[101])))
	bS = m.Env.PySequence_Contains(m, e5, e6)
	a = m.M
	if !(0 <= bS) {
		c = 1416
		goto a
	}
	if bS != 1 {
		goto a7
	}
	R = 1417
	e7 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[110])))
	j = Fn6228(m, e8)
	a = m.M
	if j == 0 {
		c = R
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fa = m.G32
	if e9 == fa {
		goto a8
	}
	bX = b + 4
	S = 0
	o = j
	bY = -2147483648
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	fb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fb
	bZ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	p = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[112])))
	if p == 0 {
		goto ba
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b0 + 1
bb:
	T = m.Env.PyObject_Vectorcall(m, o, bX, bY, p)
	a = m.M
	Fn6160(m, S)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if T == 0 {
		c = R
		goto a
	}
	aG = 0
	Fn6291(m, T, aG, aG, aG)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		c = R
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		c = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	c = R
	goto a
t:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G32
	if fi == fj {
		goto bc
	}
	z = h
	q = 0
	cg = b | 4
	ch = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	fk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fk
	aL = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fm
	r = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[112])))
	if r == 0 {
		cq = z
		cr = q
		goto be
	}
	ci = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ci + 1
bf:
	V = m.Env.PyObject_Vectorcall(m, z, cg, ch, r)
	a = m.M
	if q == 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cj {
		goto u
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	if V != 0 {
		goto bg
	}
	cp = 0
	cq = cp
	cr = cp
be:
	G = cq
	H = 1418
	I = cr
	goto c
ba:
	cb = 1417
	aI = 0
	if S == aI {
		ah = aI
		ai = cb
		aj = o
		goto v
	}
	D = aI
	t = S
	E = cb
	F = o
	goto d
a7:
	b7 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[89])))
	aH = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[114])))
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fd, aH, fe)
	a = m.M
	if U == 0 {
		goto bh
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b8 {
		h = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b8 + 1
	h = U
	goto t
a8:
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bT {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bT + 1
bi:
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bU + 1
bj:
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	bX = b
	S = aF
	o = aE
	bY = 1
	goto a9
bh:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto T
	}
	ff = m.G20
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, b9, fg)
	a = m.M
	if fh != 0 {
		goto bk
	}
	c = 1418
	goto a
T:
	ca = Fn6258(m, aH)
	a = m.M
	if ca != 0 {
		h = ca
		goto t
	}
	c = 1418
	goto a
bk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bc:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cc {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cc + 1
bl:
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cd + 1
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	z = aJ
	q = aK
	cg = b
	ch = 2
	goto bd
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = V
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cs {
		k = V
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cs + 1
	fn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	k = fn
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fp = m.G32
	if fo == fp {
		goto bo
	}
	aO = 0
	W = k
	cx = b | 4
	cy = -2147483645
bp:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	fq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs
	X = Fn6235(m, W, cx, cy, 0)
	a = m.M
	Fn6160(m, aO)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
V:
	cB = 1421
	if X == 0 {
		c = cB
		goto a
	}
	cC = Fn6701(m, l0, X, b+28)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cD {
		goto W
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if cC == 1 {
		goto an
	}
	if cC != 0 {
		c = cB
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cF {
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cG
	if cG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto i
bo:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ct {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ct + 1
bq:
	cu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cu + 1
br:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	aO = aN
	W = aM
	cx = b
	cy = 4
	goto bp
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cJ + 1
bs:
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	Y = aQ
	cN = b
	A = aR
	cO = 2
	goto al
am:
	cU = 1410
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[115])))
	B = Fn6228(m, fy)
	a = m.M
	if B == 0 {
		cV = 0
		D = cV
		t = s
		E = cU
		F = cV
		goto d
	}
	cW = 0
	fz = m.G26
	fA = m.Env.PyObject_SetItem(m, s, B, fz)
	a = m.M
	if fA < cW {
		D = B
		t = s
		E = cU
		F = cW
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto Z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < c2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = c2 + 1
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c3 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = c3 + 1
bv:
	c4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	C = aU
	Z = aT
	c6 = b
	c7 = 4
	goto aj
}
func Fn8132(m *base.Module) int32 {
	a := m.M
	var a0, b, V, c, o, a1, a2, a3, a4, a5, a6, a7, a8, a9, W, d int32
	var ba, bb, bc, bd, be, bf, bg, X, Y, bh, bi, bj, bk, bl, bm, bn int32
	var bo, Z, H, bp, bq, br, bs, bt, aa, p, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, ab, j, bD, bE, bF, bG, bH, ac, ad, bI, ae, bJ, bK int32
	var bL, bM, af, y, bN, bO, bP, bQ, bR, bS, ag, I, bT, bU, bV, bW int32
	var bX, ah, ai, S, bY, bZ, b0, b1, aj, s, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ak, z, ca, cb, cc, cd, ce, cf, al, f, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, am, cq, cr, cs, ct, an, J, cu, cv, cw int32
	var cx, cy, ao, v, cz, cA, cB, cC, cD, cE, cF, ap, K, cG, cH, cI int32
	var cJ, cK, aq, L, cL, cM, cN, cO, cP, ar, q, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, as, N, cZ, c0, c1, c2, c3, at, t, c4, c5, c6 int32
	var c7, c8, c9, da, au, O, db, dc, dd, de, df, av, A, dg, dh, di int32
	var dj, dk, dl, aw, B, dm, dn, do, dp, dq, ax, P, dr, ds, dt, du int32
	var dv, ay, n, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, az, C, dG int32
	var aA, dH, dI, dJ, dK, aB, Q, dL, dM, dN, dO, dP, aC, D, dQ, dR int32
	var dS, dT, dU, dV, aD, h, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, aE, g, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, aF, l, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, aG, E, eA, eB, eC, eD, eE, eF, aH, u, eG, eH, eI, aI int32
	var eJ, eK, eL, eM, aJ, r, eN, eO, eP, eQ, aK, eR, eS, eT, eU, aL int32
	var w, eV, eW, aM, eX, eY, eZ, e0, aN, x, e1, e2, e3, e4, e5, e6 int32
	var e7, aO, k, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var aP, e, fl, fm, fn, aQ, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, aR, i, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, aS, F, fO, fP, fQ, fR, fS, fT, aT, G, fU, fV, fW, fX int32
	var fY, fZ, aU, aV, aW, T, aX, U, aY, aZ, R int32
	var f0, f1 int64
	a0 = m.G0
	b = a0 - 224
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		R = V
		goto b
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	W = Fn8162(m, b+156, b+160, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125]))) = W
	if W == 0 {
		goto a
	}
	d = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bg
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Y
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	Z = Fn8162(m, b+152, b+160, bm, bn, bo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142]))) = Z
	if Z == 0 {
		goto a
	}
	H = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122])))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	aa = Fn8162(m, b+148, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	ab = Fn8162(m, b+144, b+160, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = ab
	if ab == 0 {
		goto a
	}
	j = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bH
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ad
	bI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	af = Fn8162(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160]))) = af
	if af == 0 {
		goto a
	}
	y = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[122])))
	bR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	ag = Fn8162(m, b+136, b+160, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[163]))) = ag
	if ag == 0 {
		goto a
	}
	I = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[122])))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	bX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	ah = Fn8162(m, b+132, b+160, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[166]))) = ah
	if ah == 0 {
		goto a
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	S = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[122])))
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[157])))
	b1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145])))
	aj = Fn8162(m, b+128, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[168]))) = aj
	if aj == ai {
		goto a
	}
	s = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[155])))
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	ak = Fn8162(m, b+124, b+160, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	ce = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172])))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[173])))
	al = Fn8162(m, b+120, b+160, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[174]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cp
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = am
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	an = Fn8162(m, b+116, b+160, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = an
	if an == 0 {
		goto a
	}
	J = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[187])))
	ao = Fn8162(m, b+112, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[188]))) = ao
	if ao == 0 {
		goto a
	}
	v = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[122])))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[192])))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[193])))
	ap = Fn8162(m, b+108, b+160, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[194]))) = ap
	if ap == 0 {
		goto a
	}
	K = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[122])))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[196])))
	aq = Fn8162(m, b+104, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[197]))) = aq
	if aq == 0 {
		goto a
	}
	L = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[122])))
	cO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	cP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[145])))
	ar = Fn8162(m, b+100, b+160, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200]))) = ar
	if ar == 0 {
		goto a
	}
	q = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	as = Fn8162(m, b+96, b+160, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[205]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
	c2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	c3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	at = Fn8162(m, b+92, b+160, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209]))) = at
	if at == 0 {
		goto a
	}
	t = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c7
	f0 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = base.I64_rotl(f0, int64(32))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[122])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	au = Fn8162(m, b+88, b+160, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[122])))
	de = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	df = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[219])))
	av = Fn8162(m, b+84, b+160, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[220]))) = av
	if av == 0 {
		goto a
	}
	A = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[122])))
	dk = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[207])))
	dl = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223])))
	aw = Fn8162(m, b+80, b+160, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[224]))) = aw
	if aw == 0 {
		goto a
	}
	B = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	f1 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(f1, int64(32))
	do = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122])))
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
	ax = Fn8162(m, b+76, b+160, do, dp, dq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[228]))) = ax
	if ax == 0 {
		goto a
	}
	P = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[122])))
	du = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[230])))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[219])))
	ay = Fn8162(m, b+72, b+160, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[231]))) = ay
	if ay == 0 {
		goto a
	}
	n = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	dE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	dF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	az = Fn8162(m, b+68, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236]))) = az
	if az == 0 {
		goto a
	}
	C = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	dH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[239])))
	dK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[240])))
	aB = Fn8162(m, b+64, b+160, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241]))) = aB
	if aB == 0 {
		goto a
	}
	Q = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	dO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	dP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[243])))
	aC = Fn8162(m, b+60, b+160, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[244]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[207])))
	dV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[247])))
	aD = Fn8162(m, b+56, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[248]))) = aD
	if aD == 0 {
		goto a
	}
	h = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	aE = Fn8162(m, b+52, b+160, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252]))) = aE
	if aE == 0 {
		goto a
	}
	g = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	aF = Fn8162(m, b+48, b+160, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ez
	aG = Fn8162(m, b+44, b+160, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	eE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	eF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[273])))
	aH = Fn8162(m, b+40, b+160, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[274]))) = aH
	if aH == 0 {
		goto a
	}
	u = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	aI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	eJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[122])))
	eL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	eM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[279])))
	aJ = Fn8162(m, b+36, b+160, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[280]))) = aJ
	if aJ == 0 {
		goto a
	}
	r = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eQ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	eR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[122])))
	eT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[283])))
	eU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[284])))
	aL = Fn8162(m, b+32, b+160, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[285]))) = aL
	if aL == 0 {
		goto a
	}
	w = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eW
	aM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	eX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	eZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	e0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	aN = Fn8162(m, b+28, b+160, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289]))) = aN
	if aN == 0 {
		goto a
	}
	x = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	e6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276])))
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	aO = Fn8162(m, b+24, b+160, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292]))) = aO
	if aO == 0 {
		goto a
	}
	k = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	fj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	fk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	aP = Fn8162(m, b+20, b+160, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300]))) = aP
	if aP == 0 {
		goto a
	}
	e = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fn
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aQ
	fo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	fz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	aR = Fn8162(m, b+16, b+160, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311]))) = aR
	if aR == 0 {
		goto a
	}
	i = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	fM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319])))
	fN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[320])))
	aS = Fn8162(m, b+12, b+160, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[321]))) = aS
	if aS == 0 {
		goto a
	}
	F = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	fS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[319])))
	fT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[323])))
	aT = Fn8162(m, b+8, b+160, fR, fS, fT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[324]))) = aT
	if aT == 0 {
		goto a
	}
	G = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[122])))
	fY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[328])))
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[329])))
	aU = Fn8162(m, b+4, b+160, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[330]))) = aU
	if aU == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		R = 0
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	T = 0
	if aW == T {
		aZ = T
		goto c
	}
	R = T
b:
	m.G0 = b + 224
	return R
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = aZ
	goto b
a:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		R = V
		goto b
	}
	U = -1
	aY = aX + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		R = U
		goto b
	}
	aZ = U
	goto c
}
func Fn8530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ee, b, bq, ef, aj, br, aR, bs, aS, bt, eg, eh, aT, bu, aU, bv int32
	var ak, ei, ej, ek, el, em, bw, aV, aW, bx, en, by, bz, aX, G, H int32
	var eo, ep, eq, er, bA, z, bB, I, bC, es, aY, et, N, bD, bE, eu int32
	var ev, ew, bF, r, ex, bG, ey, bH, ez, eA, g, aZ, bI, bJ, bK, eB int32
	var eC, d, bL, a0, bM, bN, bO, bP, bQ, bR, eD, a1, eE, O, bS, bT int32
	var eF, eG, eH, bU, s, eI, eJ, a2, a3, bV, bW, bX, bY, J, bZ, P int32
	var b0, c, b1, b2, b3, b4, b5, eK, a4, eL, Q, b6, b7, eM, eN, eO int32
	var b8, t, eP, b9, eQ, ca, eR, eS, u, cb, cc, cd, eT, a5, eU, R int32
	var ce, cf, eV, eW, eX, cg, K, ch, ci, cj, ck, cl, eY, a6, eZ, S int32
	var cm, cn, e0, e1, e2, co, v, e3, cp, e4, cq, e5, e6, w, a7, cr int32
	var cs, e7, e8, a8, a9, ct, cu, cv, cw, T, cx, L, cy, f, cz, cA int32
	var cB, cC, e9, fa, fb, cD, cE, cF, fc, ba, al, bb, cG, cH, e, cI int32
	var fd, fe, cJ, cK, am, ff, cL, cM, h, bc, x, k, fg, fh, cN, fi int32
	var bd, cO, be, cP, cQ, bf, bg, cR, cS, fj, fk, fl, cT, cU, cV, i int32
	var an, cW, cX, cY, cZ, fm, bh, fn, U, c0, c1, fo, fp, fq, c2, y int32
	var fr, c3, fs, c4, ft, fu, j, bi, c5, c6, c7, fv, fw, V, c8, bj int32
	var c9, da, db, fx, fy, W, X, dc, dd, bk, bl, de, df, ao, A, B int32
	var ap, Y, dg, dh, di, dj, dk, dl, dm, dn, do, fz, dp, aq, dq, fA int32
	var fB, dr, ds, dt, du, dv, dw, dx, bm, bn, dy, dz, dA, dB, dC, dD int32
	var dE, ar, as, Z, at, au, av, aw, ax, dF, dG, ay, az, aA, aB, aC int32
	var aD, aE, dH, dI, C, aa, ab, ac, aF, ad, dJ, dK, dL, dM, aG, aH int32
	var dN, dO, dP, dQ, ae, dR, dS, bo, bp, dT, dU, dV, l, n, o, p int32
	var q, dW, dX, D, E, af, ag, dY, dZ, d0, d1, aI, aJ, d2, aK, aL int32
	var d3, d4, F, aM, d5, d6, aN, d7, d8, ah, aO, fC, fD, fE, aP, d9 int32
	var ea, aQ, eb, ec, ed, ai int32
	var fF int64
	_, _ = ek, fE
	ee = m.G0
	b = ee - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	fF = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	if l3 == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto d
	}
	if aj == 0 {
		goto D
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto at
	case 1:
		goto E
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 65748
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak + 29060
	ei = m.G16
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, ak+106516, b)
	a = m.M
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ec
	if ec != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	ed = m.G1
	Fn8447(m, ed+65740, 70, ed+2696)
	a = m.M
	ai = 0
f:
	m.G0 = b + 80
	return ai
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == 0 {
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea
	if ea != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 65748
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO + 29060
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aO+106516, b+32)
	a = m.M
	goto d
aw:
	ah = G + 2
	goto b
ax:
	ah = G + 3
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bB + 1
ay:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[333])))
	aY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[334])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if N == 0 {
		goto az
	}
	bD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bD {
		r = N
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bD + 1
	r = N
F:
	ex = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[335])))
	ey = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bH == 0 {
		goto aA
	}
	ez = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	g = ez
aB:
	if g != 0 {
		goto aC
	}
	aZ = 0
	dy = aZ
	dz = r
	dA = aZ
	dB = aZ
	dC = 72
	dD = z
aD:
	dE = 0
	ar = dE
	as = dy
	Z = dz
	at = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
G:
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
	if ax == 0 {
		C = ar
		aa = as
		ab = at
		ac = au
		aF = av
		ad = aw
		goto k
	}
	ay = ar
	az = as
	aA = at
	aB = au
	aC = av
	aD = aw
	aE = ax
aE:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		C = ay
		aa = az
		ab = aA
		ac = aB
		aF = aC
		ad = aD
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	C = ay
	aa = az
	ab = aA
	ac = aB
	aF = aC
	ad = aD
k:
	if C == 0 {
		goto l
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto l
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	dL = m.G1
	Fn8447(m, dL+65740, aF, dL+2696)
	a = m.M
	dM = 0
	if aa != 0 {
		l = aa
		n = ab
		o = ac
		p = ad
		q = dM
		goto a
	}
	D = ab
	E = ac
	af = ad
	ag = dM
m:
	if D == 0 {
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d0 {
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d1
	if d1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if af == 0 {
		F = ag
		goto p
	}
	aK = af
	aL = ag
aF:
	d3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d3 {
		F = aL
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d4
	if d4 != 0 {
		F = aL
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	F = aL
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aM == 0 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d6
	if d6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		ai = F
		goto f
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d7 {
		ai = F
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d8
	if d8 != 0 {
		ai = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = F
	goto f
I:
	bw = (2 - l2) & 3
	if bw == 0 {
		aX = l2
		goto aG
	}
	aV = l2
	aW = b + 56 + l2<<2
	bx = bw
aH:
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if en == 0 {
		ah = aV
		goto b
	}
	by = aV + 1
	bz = bx + -1
	if bz != 0 {
		aV = by
		aW = aW + 4
		bx = bz
		goto aH
	}
	aX = by
aG:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aX
	H = b + 56 + aX<<2
aI:
	eo = *(*int32)(unsafe.Add(a, uint32(H)))
	if eo == 0 {
		ah = G
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ep != 0 {
		goto aJ
	}
	ah = G + 1
	goto b
at:
	el = m.G1
	em = Fn8523(m, l3, br, b+64, b+56, l2, aj, el+65748)
	a = m.M
	if em < 0 {
		goto d
	}
	goto I
D:
	if l2 != 2 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto g
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	eg = m.G1
	eh = Fn8523(m, l3, br, b+64, b+56, l2, aj, eg+65748)
	a = m.M
	if eh < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto I
au:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bs + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	goto E
aJ:
	eq = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if er == 0 {
		goto ax
	}
	bA = G + 4
	if bA != 2 {
		G = bA
		H = H + 16
		goto aI
	}
	goto g
h:
	d2 = m.G1
	Fn8447(m, d2+65740, aI, d2+2696)
	a = m.M
	aK = aJ
	aL = 0
	goto aF
r:
	aI = 72
	aJ = z
	goto h
az:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aO
	}
	eu = m.G20
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bE, ev)
	a = m.M
	if ew == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bF = Fn8453(m, aY)
	a = m.M
	if bF == 0 {
		goto r
	}
	r = bF
	goto F
aA:
	eA = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	g = eA
	goto aB
a:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		D = n
		E = o
		af = p
		ag = q
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = n
	E = o
	af = p
	ag = q
	goto m
J:
	dV = 0
	l = c
	n = dU
	o = dV
	p = d
	q = dV
	goto a
s:
	dT = m.G1
	Fn8447(m, dT+65740, bo, dT+2696)
	a = m.M
	dU = bp
	goto J
K:
	bo = dS
	bp = 0
	goto s
L:
	dS = 74
	goto K
c:
	dR = m.G1
	Fn8447(m, dR+65740, ae, dR+2696)
	a = m.M
	dU = 0
	goto J
M:
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ae = dQ
	goto c
N:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		ae = aH
		goto c
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		ae = aH
		goto c
	}
	dP = aG
	dQ = aH
	goto M
t:
	dS = 76
	goto K
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483646), int32(0))
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bL {
		goto u
	}
	a0 = bL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		bN = a0
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM
aQ:
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if d == 0 {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
P:
	bR = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[333])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[337])))
	eE = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, eD, a1, eE)
	a = m.M
	if O == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		s = O
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bS + 1
	s = O
Q:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eJ = m.G32
	if eI == eJ {
		goto aS
	}
	J = 0
	bZ = -2147483647
	P = s
	b0 = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn8446(m, P, b0, bZ)
	a = m.M
	if J == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if c != 0 {
		goto aU
	}
	aI = 73
	aJ = d
	goto h
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto S
	}
	eF = m.G20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_GivenExceptionMatches(m, bT, eG)
	a = m.M
	if eH != 0 {
		goto aV
	}
	aI = 73
	aJ = d
	goto h
S:
	bU = Fn8453(m, a1)
	a = m.M
	if bU != 0 {
		s = bU
		goto Q
	}
	aI = 73
	aJ = d
	goto h
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
aW:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	J = a3
	bZ = 2
	P = a2
	b0 = b + 64
	goto aT
aU:
	b5 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[333])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[334])))
	eL = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eK, a4, eL)
	a = m.M
	if Q == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b6 {
		t = Q
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6 + 1
	t = Q
U:
	eP = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[335])))
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ca == 0 {
		goto aZ
	}
	eR = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, t, b9)
	a = m.M
	u = eR
a0:
	if u != 0 {
		goto a1
	}
	aG = t
	aH = 74
	goto N
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto a2
	}
	eM = m.G20
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_GivenExceptionMatches(m, b7, eN)
	a = m.M
	if eO == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b8 = Fn8453(m, a4)
	a = m.M
	if b8 == 0 {
		goto L
	}
	t = b8
	goto U
aZ:
	eS = m.Env.PyObject_GetAttr(m, t, b9)
	a = m.M
	u = eS
	goto a0
a1:
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto V
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cc
	if cc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
V:
	cd = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[333])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[338])))
	eU = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eT, a5, eU)
	a = m.M
	if R == 0 {
		goto a3
	}
	ce = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ce {
		K = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ce + 1
	K = R
W:
	ch = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ch {
		goto X
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ci
	if ci != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto Y
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	if u != K {
		goto a4
	}
	cl = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[333])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[339])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a6, eZ)
	a = m.M
	if S == 0 {
		goto a5
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cm {
		v = S
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cm + 1
	v = S
Z:
	e3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[340])))
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if cq == 0 {
		goto a6
	}
	e5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, v, cp)
	a = m.M
	w = e5
a7:
	if w != 0 {
		goto a8
	}
	a7 = 0
	ay = a7
	az = c
	aA = a7
	aB = a7
	aC = 76
	aD = d
	aE = v
	goto aE
a9:
	dy = c
	dz = am
	dA = e
	dB = 0
	dC = 79
	dD = d
	goto aD
w:
	ar = bm
	as = c
	Z = h
	at = e
	au = i
	av = bn
	aw = d
	ax = c
	goto G
aa:
	bm = 0
	bn = 80
	goto w
ab:
	ar = 0
	as = c
	Z = h
	at = e
	au = dv
	av = dw
	aw = d
	ax = dx
	goto G
ac:
	dv = i
	dw = du
	dx = dm
	goto ab
ad:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		ae = 74
		goto c
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	dt = 74
	if ds != 0 {
		ae = dt
		goto c
	}
	dP = u
	dQ = dt
	goto M
a3:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto ba
	}
	eV = m.G20
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = m.Env.PyErr_GivenExceptionMatches(m, cf, eW)
	a = m.M
	if eX == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	cg = Fn8453(m, a5)
	a = m.M
	if cg == 0 {
		goto ad
	}
	K = cg
	goto W
a4:
	cH = 0
	e = m.Env.PyList_New(m, cH)
	a = m.M
	if e != 0 {
		goto bb
	}
	bo = 78
	bp = cH
	goto s
a5:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto bc
	}
	e0 = m.G20
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, cn, e1)
	a = m.M
	if e2 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	co = Fn8453(m, a6)
	a = m.M
	if co == 0 {
		goto t
	}
	v = co
	goto Z
a6:
	e6 = m.Env.PyObject_GetAttr(m, v, cp)
	a = m.M
	w = e6
	goto a7
a8:
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto ae
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e8 = m.G32
	if e7 == e8 {
		goto bd
	}
	T = w
	cx = b + 68
	L = 0
	cy = -2147483646
be:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	f = Fn8446(m, T, cx, cy)
	a = m.M
	if L == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cA
	if cA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if f == 0 {
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fa = m.G11
	if e9 != fa {
		goto ag
	}
	fb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, f)
	a = m.M
	if fb == 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)))
	if cD <= 1073741823 {
		goto bf
	}
	l = c
	n = 0
	o = 0
	p = d
	q = f
	goto a
bd:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ct {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ct + 1
bg:
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cu {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cu + 1
bh:
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cv {
		goto ah
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	if cw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	T = a8
	cx = b + 64
	L = a9
	cy = 3
	goto be
ai:
	bb = 0
	if ba <= 1073741823 {
		goto bi
	}
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
ag:
	cF = m.Env.PySequence_List(m, f)
	a = m.M
	if cF != 0 {
		goto bj
	}
	aG = f
	aH = 76
	goto N
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cE
	ba = cE
	al = f
	goto ai
bj:
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = fc
	al = cF
	goto ai
bi:
	cG = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cG
	if cG != 0 {
		l = c
		n = bb
		o = 0
		p = d
		q = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = c
	n = bb
	o = 0
	p = d
	q = al
	goto a
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fd = m.G11
	if cI == fd {
		goto bk
	}
	fe = m.G13
	if cI != fe {
		goto bl
	}
bk:
	cJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cJ {
		cK = 0
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cJ + 1
	cK = 0
bm:
	cM = 0
	h = I
	bc = cK
bn:
	x = cM
	k = 0
y:
	if bc != 0 {
		goto bo
	}
	fg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = m.G11
	cN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg != fh {
		goto bp
	}
	if cN <= x {
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(fi+x<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cO < 1073741824 {
		cQ = cO
		bf = bd
		goto aj
	}
	bg = bd
ak:
	i = bg
	an = x + 1
bq:
	if k == 0 {
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[333])))
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[334])))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fm, bh, fn)
	a = m.M
	if U == 0 {
		goto bs
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		y = U
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c0 + 1
	y = U
al:
	fr = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[335])))
	fs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if c4 == 0 {
		goto bt
	}
	ft = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, y, c3)
	a = m.M
	j = ft
bu:
	bi = 80
	if j == 0 {
		bm = y
		bn = bi
		goto w
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c7 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	V = m.Env.PyObject_VectorcallMethod(m, fw, b+64, int32(-2147483646), int32(0))
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto A
	}
	bj = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		da = bj
		goto bw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9
bw:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if V != 0 {
		goto bx
	}
	bm = 0
	bn = bi
	goto w
bl:
	am = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if am == 0 {
		bo = 79
		bp = e
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ff)+112))
	if cL == 0 {
		goto a9
	}
	cM = -1
	h = am
	bc = cL
	goto bn
an:
	du = 81
	goto ac
i:
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cT {
		goto ao
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cU
	if cU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	cV = *(*int32)(unsafe.Add(a, uint32(e)))
	if cV <= 1073741823 {
		goto by
	}
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bo:
	cR = m.T0[bc].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cR != 0 {
		i = cR
		an = x
		goto bq
	}
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto i
	}
	fj = m.G15
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = Fn8468(m, cS, fk)
	a = m.M
	if fl != 0 {
		goto bz
	}
	dv = k
	dw = 79
	dx = 0
	goto ab
aj:
	*(*int32)(unsafe.Add(a, uint32(bf))) = cQ + 1
	bg = bf
	goto ak
bp:
	if cN <= x {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+16+x<<2)))
	cP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cP {
		bg = be
		goto ak
	}
	cQ = cP
	bf = be
	goto aj
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
by:
	*(*int32)(unsafe.Add(a, uint32(e))) = cV + 1
	l = c
	n = e
	o = k
	p = d
	q = e
	goto a
bs:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto bA
	}
	fo = m.G20
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, c1, fp)
	a = m.M
	if fq == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	c2 = Fn8453(m, bh)
	a = m.M
	if c2 == 0 {
		goto aa
	}
	y = c2
	goto al
bt:
	fu = m.Env.PyObject_GetAttr(m, y, c3)
	a = m.M
	j = fu
	goto bu
bx:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G32
	if fx == fy {
		goto bB
	}
	ao = -2147483647
	A = 0
	B = c
	ap = b + 68
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	Y = Fn8446(m, B, ap, ao)
	a = m.M
	if A == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	di = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < di {
		goto ap
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dj
	if dj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto aq
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	dm = 0
	if Y == dm {
		du = bi
		goto ac
	}
	dn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	fz = m.G5
	if Y != fz {
		x = an
		k = i
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dp <= aq {
		goto as
	}
	if aq <= dp>>1 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aq + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+aq<<2))) = i
	x = an
	k = i
	goto y
bB:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dc {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dc + 1
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dd {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dd + 1
bE:
	bk = 2
	bl = b + 64
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	if df != 0 {
		ao = bk
		A = X
		B = W
		ap = bl
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bk
	A = X
	B = W
	ap = bl
	goto B
as:
	fB = m.Env.PyList_Append(m, e, i)
	a = m.M
	if fB != -1 {
		x = an
		k = i
		goto y
	}
	goto an
	goto an
}
func Fn9179(m *base.Module) int32 {
	a := m.M
	var aW, b, V, c, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, W, J, bc, bd, be, bf, bg, X, o, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, Y, f, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, Z, g, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, aa, B, bO, bP, bQ, bR, bS, bT, ab, C, bU, bV, bW, bX int32
	var bY, bZ, ac, t, b0, b1, b2, b3, b4, b5, ad, p, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, ae, h, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, af, z, cq, cr, cs, ct, cu, cv, cw, ag, K, cx, cy, cz int32
	var cA, cB, ah, q, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ai, j, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, aj, k, cW, cX, cY, cZ int32
	var c0, c1, ak, c2, c3, c4, c5, al, r, c6, c7, c8, c9, da, db, dc int32
	var dd, de, am, u, df, dg, dh, di, dj, dk, dl, dm, an, D, dn, do int32
	var dp, dq, dr, ds, ao, A, dt, du, dv, dw, dx, dy, dz, ap, E, dA int32
	var dB, dC, dD, dE, dF, aq, F, dG, dH, dI, dJ, dK, dL, ar, L, dM int32
	var dN, dO, dP, dQ, as, N, dR, dS, dT, dU, dV, at, G, dW, dX, dY int32
	var dZ, d0, d1, au, d, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, av, l, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aw, s, ev, ew, ex, ey, ez, eA, eB, eC, eD, ax int32
	var O, eE, eF, eG, eH, eI, ay, P, eJ, eK, eL, eM, eN, az, H, eO int32
	var eP, eQ, eR, eS, eT, aA, Q, eU, eV, eW, eX, eY, aB, v, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, aC, I, e7, aD, e8, e9, fa, aE, w, fb int32
	var fc, aF, fd, fe, ff, fg, aG, x, fh, fi, aH, fj, fk, fl, fm, aI int32
	var n, fn, fo, fp, fq, aJ, fr, fs, ft, fu, aK, i, fv, fw, fx, fy int32
	var fz, aL, aM, fA, fB, fC, fD, aN, y, fE, fF, fG, aO, fH, fI, fJ int32
	var fK, aP, R, fL, fM, fN, fO, fP, aQ, aR, aS, T, aT, U, aU, aV int32
	var S int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	aW = m.G0
	b = aW - 240
	m.G0 = b
	V = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		S = V
		goto b
	}
	e = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	W = Fn9207(m, b+156, b+160, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356]))) = W
	if W == 0 {
		goto a
	}
	J = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[353])))
	bf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[359])))
	bg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[360])))
	X = Fn9207(m, b+152, b+160, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[361]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[353])))
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[364])))
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	Y = Fn9207(m, b+148, b+160, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[366]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[372])))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[373])))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	Z = Fn9207(m, b+144, b+160, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[375]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	aa = Fn9207(m, b+140, b+160, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382]))) = aa
	if aa == 0 {
		goto a
	}
	B = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[353])))
	bS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[385])))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[386])))
	ab = Fn9207(m, b+136, b+160, bR, bS, bT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[387]))) = ab
	if ab == 0 {
		goto a
	}
	C = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[353])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[389])))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[390])))
	ac = Fn9207(m, b+132, b+160, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[391]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1
	fQ = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[353])))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[395])))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[396])))
	ad = Fn9207(m, b+128, b+160, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[397]))) = ad
	if ad == 0 {
		goto a
	}
	p = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[353])))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[402])))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[403])))
	ae = Fn9207(m, b+124, b+160, cc, cd, ce, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[404]))) = ae
	if ae == 0 {
		goto a
	}
	h = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	fS = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = fS
	ci = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[409])))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[410])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cp
	af = Fn9207(m, b+120, b+160, co, cn, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[412]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[353])))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[415])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[416])))
	ag = Fn9207(m, b+116, b+160, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[417]))) = ag
	if ag == 0 {
		goto a
	}
	K = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[353])))
	cA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[359])))
	cB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[360])))
	ah = Fn9207(m, b+112, b+160, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[419]))) = ah
	if ah == 0 {
		goto a
	}
	q = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[353])))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[421])))
	cK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[422])))
	ai = Fn9207(m, b+108, b+160, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[423]))) = ai
	if ai == 0 {
		goto a
	}
	j = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[425])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[426])))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	aj = Fn9207(m, b+104, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[428]))) = aj
	if aj == 0 {
		goto a
	}
	k = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ak
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[429])))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[430])))
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c5
	al = Fn9207(m, b+100, b+160, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[432]))) = al
	if al == 0 {
		goto a
	}
	r = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[353])))
	dd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[434])))
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[435])))
	am = Fn9207(m, b+96, b+160, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[436]))) = am
	if am == 0 {
		goto a
	}
	u = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[353])))
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[438])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[439])))
	an = Fn9207(m, b+92, b+160, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[440]))) = an
	if an == 0 {
		goto a
	}
	D = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[353])))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[442])))
	ds = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[443])))
	ao = Fn9207(m, b+88, b+160, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[444]))) = ao
	if ao == 0 {
		goto a
	}
	A = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[353])))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[447])))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[448])))
	ap = Fn9207(m, b+84, b+160, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[449]))) = ap
	if ap == 0 {
		goto a
	}
	E = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[353])))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[451])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[452])))
	aq = Fn9207(m, b+80, b+160, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[453]))) = aq
	if aq == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[353])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[456])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[457])))
	ar = Fn9207(m, b+76, b+160, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[458]))) = ar
	if ar == 0 {
		goto a
	}
	L = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[353])))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[460])))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[461])))
	as = Fn9207(m, b+72, b+160, dO, dP, dQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[462]))) = as
	if as == 0 {
		goto a
	}
	N = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[353])))
	dU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[464])))
	dV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[465])))
	at = Fn9207(m, b+68, b+160, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[466]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[353])))
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[469])))
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[470])))
	au = Fn9207(m, b+64, b+160, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[471]))) = au
	if au == 0 {
		goto a
	}
	d = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	fT = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fT
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[487])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[488])))
	av = Fn9207(m, b+60, b+160, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[489]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = el
	em = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	en = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[353])))
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[494])))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[495])))
	aw = Fn9207(m, b+56, b+160, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[496]))) = aw
	if aw == 0 {
		goto a
	}
	s = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[353])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[500])))
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[501])))
	ax = Fn9207(m, b+52, b+160, eB, eC, eD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[502]))) = ax
	if ax == 0 {
		goto a
	}
	O = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[353])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[504])))
	eI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[505])))
	ay = Fn9207(m, b+48, b+160, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[506]))) = ay
	if ay == 0 {
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[353])))
	eM = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[508])))
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[505])))
	az = Fn9207(m, b+44, b+160, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[509]))) = az
	if az == 0 {
		goto a
	}
	H = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[353])))
	eS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[512])))
	eT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[505])))
	aA = Fn9207(m, b+40, b+160, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[513]))) = aA
	if aA == 0 {
		goto a
	}
	Q = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[353])))
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[515])))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[505])))
	aB = Fn9207(m, b+36, b+160, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[516]))) = aB
	if aB == 0 {
		goto a
	}
	v = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[353])))
	e5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[519])))
	e6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[520])))
	aC = Fn9207(m, b+32, b+160, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[521]))) = aC
	if aC == 0 {
		goto a
	}
	I = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e7
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	e8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e8
	fU = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = base.I64_rotl(fU, int64(32))
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[353])))
	fa = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[524])))
	aE = Fn9207(m, b+28, b+160, e9, aD, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[525]))) = aE
	if aE == 0 {
		goto a
	}
	w = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fb
	fV = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fV
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[353])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[528])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[529])))
	aG = Fn9207(m, b+24, b+160, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[530]))) = aG
	if aG == 0 {
		goto a
	}
	x = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fh
	fW = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fW
	fi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fi
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	fj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[353])))
	fl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[532])))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[533])))
	aI = Fn9207(m, b+20, b+160, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[534]))) = aI
	if aI == 0 {
		goto a
	}
	n = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	fX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fX
	fo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fq
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aJ
	fr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[537])))
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[538])))
	aK = Fn9207(m, b+16, b+160, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[539]))) = aK
	if aK == 0 {
		goto a
	}
	i = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fv
	fY = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fY
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fz
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aM
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[542])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[543])))
	aN = Fn9207(m, b+12, b+160, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[544]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	fH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[353])))
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[508])))
	fK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[547])))
	aP = Fn9207(m, b+8, b+160, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[548]))) = aP
	if aP == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[353])))
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[515])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[550])))
	aQ = Fn9207(m, b+4, b+160, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[551]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		S = 0
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	T = 0
	if aS == T {
		aV = T
		goto c
	}
	S = T
b:
	m.G0 = b + 240
	return S
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = aV
	goto b
a:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		S = V
		goto b
	}
	U = -1
	aU = aT + U
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		S = U
		goto b
	}
	aV = U
	goto c
}
