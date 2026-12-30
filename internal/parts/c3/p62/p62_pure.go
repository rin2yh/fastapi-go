//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p61"
	"unsafe"
)

func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, aZ, d1, az, aA, a0, aB, d2, d3, a1, d4, Y, a2, aC, d5 int32
	var Z, d6, d7, d8, aa, a3, a4, aD, a5, d9, ab, a6, d, c, a7, a8 int32
	var a9, ba, ea, aE, eb, P, bb, ac, ec, ed, ee, ad, bc, bd, be, bf int32
	var ef, eg, eh, ei, ej, bg, bh, s, ek, bi, el, bj, em, en, r, eo int32
	var bk, bl, ep, eq, ae, af, bm, bn, bo, bp, Q, E, bq, br, er, es int32
	var et, eu, bs, F, bt, bu, bv, bw, bx, ev, by, bz, bA, ew, ex, ey int32
	var bB, G, ez, bC, eA, eB, bD, aF, eC, bE, bF, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, bG, bH, eL, l, eM, eN, bI, bJ, bK, bL, bM, bN, bO int32
	var eO, eP, bP, aG, eQ, bQ, bR, eR, eS, eT, eU, eV, eW, eX, eY, bS int32
	var R, eZ, aH, y, e0, bT, aI, bU, aJ, bV, e1, z, j, k, bW, bX int32
	var e2, e3, A, bY, bZ, e4, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, aK, e5, cb, e6, ag, ah, B, x, e7, cc, e8, e9, fa, fb, fc int32
	var aL, fd, cd, aM, ce, fe, cf, aN, cg, ff, fg, aO, ch, ci, fh, cj int32
	var ck, fi, cl, fj, fk, n, fl, cm, cn, fm, fn, S, co, aP, cp, cq int32
	var cr, fo, cs, ct, ai, cu, cv, cw, aj, cx, cy, cz, ak, cA, cB, cC int32
	var al, cD, cE, cF, cG, cH, cI, cJ, cK, i, fp, cL, C, fq, fr, cM int32
	var cN, cO, cP, cQ, fs, ft, cR, aQ, fu, cS, cT, fv, fw, fx, fy, fz int32
	var fA, fB, fC, cU, cV, fD, o, fE, cW, aR, fF, cX, T, fG, H, cY int32
	var cZ, fH, fI, fJ, fK, fL, fM, c0, fN, c1, c2, c3, c4, c5, fO, aS int32
	var c6, c7, c8, c9, I, da, db, dc, dd, de, t, u, df, am, dg, dh int32
	var di, dj, U, dk, dl, p, fP, an, J, dm, aT, fQ, fR, dn, V, fS int32
	var K, do, dp, fT, dq, dr, ds, fU, q, dt, du, dv, dw, fV, fW, aU int32
	var dx, aV, dy, dz, dA, dB, fX, fY, dC, fZ, f0, f1, dD, e, f, g int32
	var h, dE, ao, ap, aq, ar, as, dF, dG, L, v, N, O, at, dH, dI int32
	var dJ, dK, au, dL, dM, f2, aW, dN, dO, f3, aX, av, aY, aw, dP, D int32
	var w, ax, dQ, dR, ay, dS, dT, W, X int32
	var f4, f5, f6, dU, dV, f7, f8, dW, dX, f9, ga, dY, dZ int64
	var gb, gc, gd float64
	_, _, _, _ = d8, ee, fM, f1
	d0 = m.G0
	b = d0 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	aZ = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d1
	f4 = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f4
	if l3 == 0 {
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto m
	}
	if az == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + 44666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac + 89434
	ec = m.G13
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, ac+88888, b+32)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ad == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	be = m.G1
	Fn956(m, be+44609, 141, be+1451)
	a = m.M
	W = 0
	X = b
i:
	m.G0 = X + 128
	return W
j:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if ax == 0 {
		goto o
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dQ {
		goto o
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if ay == 0 {
		W = D
		X = w
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		W = D
		X = w
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		W = D
		X = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	W = D
	X = w
	goto i
I:
	if 1073741823 < aY {
		D = av
		w = aw
		goto j
	}
	dP = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dP
	if dP != 0 {
		D = av
		w = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	D = av
	w = aw
	goto j
J:
	f3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = aW
	av = dN
	aY = f3
	aw = dO
	goto I
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if at == 0 {
		goto p
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	if v == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if au == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
r:
	f2 = m.G1
	Fn956(m, f2+44609, N, O)
	a = m.M
	aW = L
	dN = 0
	dO = b
	goto J
K:
	dF = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dF {
		L = ao
		v = aq
		N = ar
		O = as
		goto c
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dG
	if dG != 0 {
		L = ao
		v = aq
		N = ar
		O = as
		goto c
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	L = ao
	v = aq
	N = ar
	O = as
	goto c
a:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dE == 0 {
		L = e
		v = f
		N = g
		O = h
		goto c
	}
	ao = e
	ap = dE
	aq = f
	ar = g
	as = h
	goto K
s:
	ek = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[2])))
	el = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if bj == 0 {
		goto am
	}
	em = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	r = em
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	eo = m.G1
	if r != 0 {
		goto ao
	}
	e = c
	f = s
	g = 145
	h = eo + 1451
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto L
	}
	ef = m.G1
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bf, eh)
	a = m.M
	if ei != 0 {
		goto aq
	}
	bh = ef + 1451
ar:
	e = c
	f = 0
	g = 145
	h = bh
	goto a
t:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
as:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	ba = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[3])))
	aE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[4])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aE, eb)
	a = m.M
	if P == a9 {
		goto ap
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bb {
		s = P
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bb + 1
	s = P
	goto s
G:
	if l2 != 1 {
		goto al
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	d9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[5])))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a6 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	d = ab
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a3 {
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4
	if a4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
H:
	aB = 0
	d2 = m.G1
	d3 = Fn1094(m, l3, l1+l2<<2, b+104, aB, b+96, l2, az, d2+44666, aB)
	a = m.M
	if d3 < aB {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a1 != 0 {
		aC = a1
		goto av
	}
	d4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[5])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a2 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	aC = Y
av:
	if l2 != 0 {
		d = aC
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d5 != 0 {
		d = aC
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z + 44666
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z + 89434
	d6 = m.G13
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, Z+88888, b+64)
	a = m.M
	goto m
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	goto H
L:
	ej = m.G1
	bg = Fn959(m, aE)
	a = m.M
	if bg != 0 {
		s = bg
		goto s
	}
	bh = ej + 1451
	goto ar
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
am:
	en = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	r = en
	goto an
ao:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto M
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eq = m.G28
	if ep == eq {
		goto ay
	}
	Q = r
	E = 0
	bq = b + 108
	br = -2147483646
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	er = m.G44
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eu
	bs = 0
	F = Fn949(m, Q, bq, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	if E == bs {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ev = m.G1
	if F != 0 {
		goto aA
	}
	e = c
	f = bv
	g = 145
	h = ev + 1451
	goto a
ay:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bm + 1
aB:
	bn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto O
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	Q = af
	E = ae
	bq = b + 104
	br = 3
	goto az
aA:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
P:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew)+87)))
	if ex&16 == bA {
		goto Q
	}
	ey = m.G1
	bB = m.Env.PyObject_Size(m, c)
	a = m.M
	if bB != -1 {
		goto aD
	}
	dD = ey + 1451
aE:
	e = c
	f = 0
	g = 146
	h = dD
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	fP = m.G1
	an = 0
	J = 148
	if p != 0 {
		goto aF
	}
	e = c
	f = an
	g = J
	h = fP + 1451
	goto a
e:
	df = *(*int32)(unsafe.Add(a, uint32(R)+92))
	am = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = z
	if am == 0 {
		goto v
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		goto v
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dh
	if dh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if j == 0 {
		goto w
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	U = 0
	if k == U {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dk {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dl
	if dl != 0 {
		e = c
		f = U
		g = t
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = c
	f = U
	g = t
	h = u
	goto a
b:
	fp = m.G1
	cL = m.Env.PyObject_Size(m, i)
	a = m.M
	if cL != -1 {
		goto aG
	}
	e = i
	f = 0
	g = 153
	h = fp + 1451
	goto a
R:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = cK
	goto b
k:
	cj = m.G1
	Fn956(m, cj+44609, ag, ah)
	a = m.M
	Fn1097(m, R, b+116, b+120, b+124)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	fi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cl == 0 {
		goto aH
	}
	fj = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	n = fj
aI:
	fl = m.G1
	cm = 152
	if n != 0 {
		goto aJ
	}
	t = cm
	u = fl + 1451
	goto e
aK:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bQ != 0 {
		goto aL
	}
	ci = ch
aM:
	fh = m.Env.PyLong_FromLong(m, ci+-3)
	a = m.M
	p = fh
	goto d
Q:
	if F != 0 {
		goto aN
	}
	bS = 145
aO:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(R)+92))
	aH = eZ
aP:
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	if y == 0 {
		goto aQ
	}
	e0 = m.G5
	if y != e0 {
		goto aR
	}
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if bT != 0 {
		aH = bT
		goto aP
	}
	aI = 0
	z = aI
	j = aI
	k = aI
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
aT:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	A = m.Env.PyObject_VectorcallMethod(m, e3, b+104, int32(-2147483647), bX)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	e4 = m.G1
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	if A == b0 {
		goto aU
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	if j == b3 {
		goto x
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b6 {
		goto y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b7
	if b7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	if k == 0 {
		i = A
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		i = A
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 == 0 {
		cK = A
		goto R
	}
	i = A
	goto b
aD:
	G = m.Env.PyLong_FromSsize_t(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	ez = m.G1
	if G == 0 {
		L = c
		v = 0
		N = 146
		O = ez + 1451
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eA = m.G26
	eB = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[9])))
	if bC != eA {
		goto aV
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aF&1 == 0 {
		goto aW
	}
	eC = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	l = eC
f:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	eM = m.G1
	if l != 0 {
		goto aX
	}
	e = c
	f = 0
	g = 146
	h = eM + 1451
	goto a
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE != 0 {
		goto aZ
	}
	bH = bG
a0:
	eL = m.Env.PyLong_FromLong(m, bH+-2)
	a = m.M
	l = eL
	goto f
aV:
	eI = m.G27
	if bC != eI {
		goto a1
	}
	gb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(gb, float64(-2)))
	a = m.M
	l = eJ
	goto f
aW:
	bE = aF & 2
	bF = int32(uint32(aF) >> 3)
	if bF == 1 {
		goto aY
	}
	if bF != 2 {
		goto a2
	}
	f5 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dU = f5<<30 | f6
	if bE != 0 {
		goto a3
	}
	dV = dU
a4:
	eD = m.Env.PyLong_FromLongLong(m, dV+-2)
	a = m.M
	l = eD
	goto f
a2:
	eE = m.G26
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	l = eH
	goto f
a3:
	dV = 0 - dU
	goto a4
a1:
	eK = m.Env.PyNumber_Subtract(m, d, bD)
	a = m.M
	l = eK
	goto f
aZ:
	bH = 0 - bG
	goto a0
aX:
	eN = m.G1
	bI = Fn1109(m, G, l)
	a = m.M
	if !(0 <= bI) {
		dD = eN + 1451
		goto aE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
V:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	if bI == bN {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eO = m.G26
	eP = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[10])))
	if bO != eO {
		goto a5
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG&1 == 0 {
		goto a6
	}
	eQ = m.Env.PyLong_FromLong(m, int32(-3))
	a = m.M
	p = eQ
	goto d
a5:
	eW = m.G27
	if bO != eW {
		goto a7
	}
	gc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	eX = m.Env.PyFloat_FromDouble(m, base.F64_add(gc, float64(-3)))
	a = m.M
	p = eX
	goto d
a6:
	bQ = aG & 2
	bR = int32(uint32(aG) >> 3)
	if bR == 1 {
		goto aK
	}
	if bR != 2 {
		goto a8
	}
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dW = f7<<30 | f8
	if bQ != 0 {
		goto a9
	}
	dX = dW
ba:
	eR = m.Env.PyLong_FromLongLong(m, dX+-3)
	a = m.M
	p = eR
	goto d
a8:
	eS = m.G26
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+48))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eV = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, d, bP)
	a = m.M
	p = eV
	goto d
a9:
	dX = 0 - dW
	goto ba
a7:
	eY = m.Env.PyNumber_Subtract(m, d, bP)
	a = m.M
	p = eY
	goto d
aN:
	bS = 0
	goto aO
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bU + 1
bb:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bV {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV + 1
bc:
	e1 = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	z = y
	j = aJ
	k = e1
	goto aS
aU:
	ca = 150
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	e5 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(R)+88))
	e6 = m.G13
	if cb == 0 {
		t = ca
		u = e5 + 1451
		goto e
	}
	if A != 0 {
		goto bd
	}
	ag = 150
be:
	if A != 0 {
		goto bf
	}
	ah = e4 + 1451
bg:
	B = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e6)))
	if B == x {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(e7)+84))
	if cc&67108864 == 0 {
		goto bh
	}
	e8 = Fn1102(m, B, x)
	a = m.M
	aO = e8
W:
	if aO != 0 {
		goto k
	}
	t = ag
	u = ah
	goto e
bd:
	ag = bS
	goto be
bf:
	ah = 0
	goto bg
bh:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+84))
	if -1 < fa {
		goto l
	}
	if -1 < cc {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if fb&1073741824 == 0 {
		goto l
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if fc&64 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aL == 0 {
		goto bi
	}
	fd = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if 1 <= cd {
		goto bj
	}
	t = ca
	u = fd + 1451
	goto e
l:
	fg = m.Env.PyErr_GivenExceptionMatches(m, B, x)
	a = m.M
	aO = fg
	goto W
bi:
	aN = B
bk:
	if aN == 0 {
		goto bl
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aN)+128))
	if cg == x {
		goto k
	}
	aN = cg
	goto bk
bj:
	aM = aL + 16
	ce = cd
bm:
	fe = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fe == x {
		goto k
	}
	cf = ce + -1
	if cf != 0 {
		aM = aM + 4
		ce = cf
		goto bm
	}
	t = ag
	u = ah
	goto e
bl:
	ff = m.G18
	aO = base.B2i32(x == ff)
	goto W
aL:
	ci = 0 - ch
	goto aM
aH:
	fk = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	n = fk
	goto aI
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cn {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cn + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	S = m.Env.PyObject_VectorcallMethod(m, fn, b+104, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		goto z
	}
	aP = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		cq = aP
		goto bo
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp
bo:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fo = m.G1
	if S == 0 {
		t = cm
		u = fo + 1451
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cw
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aj == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cz
	ak = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ak == cz {
		goto C
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cA {
		goto C
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB
	if cB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	cC = *(*int32)(unsafe.Add(a, uint32(R)+92))
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = z
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cD
	if al == cD {
		goto D
	}
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	if k == 0 {
		i = S
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		i = S
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		i = S
		goto b
	}
	cK = S
	goto R
aG:
	C = m.Env.PyLong_FromSsize_t(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	fq = m.G1
	if C != 0 {
		goto bp
	}
	dd = 153
	de = fq + 1451
bq:
	L = i
	v = 0
	N = dd
	O = de
	goto c
bp:
	fr = m.G1
	cM = 0
	cN = Fn1109(m, C, d)
	a = m.M
	if !(cM <= cN) {
		ao = i
		ap = C
		aq = cM
		ar = 153
		as = fr + 1451
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cO {
		goto Y
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cP
	if cP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cN != 0 {
		goto br
	}
	I = i
bs:
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if da <= 1073741823 {
		goto bt
	}
	D = I
	w = b
	goto j
Z:
	dd = 154
	de = dc
	goto bq
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = m.G26
	ft = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[11])))
	if cQ != fs {
		goto bu
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aQ&1 == 0 {
		goto bv
	}
	fu = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = fu
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o
	fE = m.G1
	if o != 0 {
		goto bw
	}
	dc = fE + 1451
	goto Z
bx:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cS != 0 {
		goto by
	}
	cV = cU
bz:
	fD = m.Env.PyLong_FromLong(m, cV+-1)
	a = m.M
	o = fD
	goto g
bu:
	fA = m.G27
	if cQ != fA {
		goto bA
	}
	gd = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fB = m.Env.PyFloat_FromDouble(m, base.F64_add(gd, float64(-1)))
	a = m.M
	o = fB
	goto g
bv:
	cS = aQ & 2
	cT = int32(uint32(aQ) >> 3)
	if cT == 1 {
		goto bx
	}
	if cT != 2 {
		goto bB
	}
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	dY = f9<<30 | ga
	if cS != 0 {
		goto bC
	}
	dZ = dY
bD:
	fv = m.Env.PyLong_FromLongLong(m, dZ+-1)
	a = m.M
	o = fv
	goto g
bB:
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	fz = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, cR)
	a = m.M
	o = fz
	goto g
bC:
	dZ = 0 - dY
	goto bD
bA:
	fC = m.Env.PyNumber_Subtract(m, d, cR)
	a = m.M
	o = fC
	goto g
by:
	cV = 0 - cU
	goto bz
bw:
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cW)+56))
	if aR == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if fF == 0 {
		goto aa
	}
	cX = m.G5
	T = m.Env.PySlice_New(m, cX, o, cX)
	a = m.M
	if T == 0 {
		goto ab
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	H = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, i, T)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto ac
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	fH = m.G1
	if H != 0 {
		goto bE
	}
	c1 = 0
	c2 = fH + 1451
bF:
	e = i
	f = c1
	g = 154
	h = c2
	goto a
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c4
	if c4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	c5 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[12])))
	aS = m.Env.PyNumber_Add(m, H, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	if aS != 0 {
		goto bG
	}
	dc = c5 + 1451
	goto Z
ab:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	fN = m.G1
	c1 = c0
	c2 = fN + 1451
	goto bF
aa:
	fI = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	fJ = m.G1
	fK = m.G13
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, fJ+52105, b)
	a = m.M
	goto ab
bG:
	c6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c6 {
		goto ae
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c7
	if c7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = aS
	goto bs
bt:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	aX = I
	av = I
	aY = db
	aw = b
	goto I
aF:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(dm)+56))
	if aT == 0 {
		goto ag
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if fQ == 0 {
		goto ag
	}
	fR = m.G1
	dn = m.G5
	V = m.Env.PySlice_New(m, dn, p, dn)
	a = m.M
	if V != 0 {
		goto bH
	}
	e = c
	f = an
	g = J
	h = fR + 1451
	goto a
ag:
	fY = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fY
	dC = m.G1
	fZ = m.G13
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, dC+52105, b+16)
	a = m.M
	e = c
	f = an
	g = J
	h = dC + 1451
	goto a
bH:
	fS = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dp
	if dp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	fT = m.G1
	if K == 0 {
		e = c
		f = an
		g = J
		h = fT + 1451
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dq {
		goto ai
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dr
	if dr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	ds = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[12])))
	q = m.Env.PyNumber_Add(m, K, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q == 0 {
		e = c
		f = K
		g = J
		h = ds + 1451
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dt {
		goto aj
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = du
	if du != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dv {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dv + 1
bI:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	aU = m.Env.PyObject_VectorcallMethod(m, fW, b+104, int32(-2147483647), dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	dx = *(*int32)(unsafe.Add(a, uint32(q)))
	if dx < 1073741824 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
F:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dB
	fX = m.G1
	if aU != 0 {
		goto bK
	}
	e = c
	f = dB
	g = J
	h = fX + 1451
	goto a
bJ:
	aV = dx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = aV
bM:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto F
bL:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto F
	}
	dz = dy
	goto bM
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aW = c
	dN = aU
	dO = b
	goto J
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, eo, b, aJ, aK, aL, bj, aM, bk, aN, bl, aO, bm, aP, bn, ep int32
	var eq, bo, er, ai, bp, H, es, aQ, et, aR, eu, aS, ev, aj, bq, aT int32
	var aU, br, aV, bs, aW, bt, aX, bu, ew, ak, bv, V, ex, bw, bx, ey int32
	var ez, eA, f, eB, eC, eD, I, z, by, eE, bz, eF, x, al, eG, eH int32
	var eI, bA, A, eJ, eK, W, am, bB, bC, eL, eM, X, bD, bE, bF, bG int32
	var bH, bI, eN, aY, eO, Y, bJ, bK, eP, eQ, eR, bL, bM, q, eS, eT int32
	var aZ, a0, bN, bO, bP, bQ, Z, J, bR, bS, bT, i, bU, bV, bW, bX int32
	var bY, bZ, eU, eV, a1, l, b0, b1, a2, eW, eX, eY, b2, eZ, K, b3 int32
	var b4, b5, e0, e1, b6, an, e2, e3, ao, e4, e5, aa, ab, b7, b8, e6 int32
	var e7, e8, e9, fa, b9, fb, ca, fc, cb, fd, h, fe, a3, cc, ff, fg int32
	var cd, ce, r, o, c, cf, cg, ch, p, ci, cj, fh, ck, cl, ap, a4 int32
	var cm, k, cn, co, fi, fj, cp, cq, cr, a5, a6, aq, cs, e, ct, cu int32
	var cv, fk, fl, j, cw, cx, cy, cz, cA, fm, fn, ar, cB, cC, cD, cE int32
	var cF, cG, g, fo, fp, cH, fq, cI, cJ, cK, fr, cL, cM, fs, ft, cN int32
	var fu, cO, cP, fv, fw, cQ, cR, fx, cS, fy, cT, fz, cU, fA, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, d, cV, cW, cX, cY, a7, cZ, s int32
	var fL, fM, c0, fN, as, a8, c1, c2, c3, c4, c5, ac, c6, c7, a9, ba int32
	var bb, fO, fP, c8, c9, da, db, dc, fQ, fR, B, dd, de, fS, fT, df int32
	var fU, at, bc, dg, dh, di, dj, dk, ad, dl, bd, be, bf, fV, fW, bg int32
	var dm, fX, fY, fZ, f0, bh, f1, f2, bi, au, dn, do, f3, f4, av, dp int32
	var dq, dr, ds, dt, du, dv, ae, L, N, O, P, dw, dx, dy, dz, dA int32
	var dB, dC, dD, t, u, v, w, dE, dF, af, ag, dG, dH, dI, dJ, C int32
	var D, E, F, G, dK, dL, dM, dN, dO, Q, R, S, T, U, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, n, d0, y, aw, d1, d2, ax int32
	var d3, d4, ay, d5, d6, az, d7, d8, aA, d9, ea, aB, aC, f5, f6, f7 int32
	var aD, eb, ec, aE, ed, ee, aF, ef, eg, aG, eh, ei, aH, ej, ek, el int32
	var ah int32
	var em, f8, f9, ga int64
	var en float64
	_, _, _, _ = ex, eA, fI, f7
	aI = 0
	eo = m.G0
	b = eo - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	em = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = em
	aJ = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ga
	if l3 == aI {
		goto H
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto o
	}
	if aK == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 35412
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 18628
	ex = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto at
	}
	bw = V + 4318
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	if l2 < 4 {
		goto av
	}
	bx = 5
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	ey = m.G13
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_Format(m, ez, V+88888, b)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == 0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto p
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aF == 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto q
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG == 0 {
		goto r
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eh {
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ei
	if ei != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto s
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ej {
		goto s
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ek
	if ek != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	el = m.G1
	Fn2215(m, el+35385, 2184, el+741)
	a = m.M
	ah = 0
j:
	m.G0 = b + 144
	return ah
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD == 0 {
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eb {
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ec
	if ec != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC + 35412
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC + 18628
	f5 = m.G13
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, aC+88888, b+48)
	a = m.M
	goto o
d:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	by = 0
	eE = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[16])))
	bz = Fn2409(m, f, eE)
	a = m.M
	if by <= bz {
		goto ax
	}
	n = 2204
a:
	d0 = m.G1
	Fn2215(m, d0+35385, n, d0+741)
	a = m.M
	y = by
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto t
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto t
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax == 0 {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d3 {
		goto u
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d4
	if d4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d5 {
		goto v
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d6
	if d6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		goto w
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		goto w
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d8
	if d8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aA == 0 {
		ah = y
		goto j
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d9 {
		ah = y
		goto j
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ea
	if ea != 0 {
		ah = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ah = y
	goto j
H:
	switch l2 + -4 {
	case 0:
		aT = aI
		goto N
	case 1:
		goto ay
	default:
		goto as
	}
I:
	ep = m.G1
	eq = Fn2322(m, l3, l1+l2<<2, b+80, b+112, l2, aK, ep+35412)
	a = m.M
	if eq < 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bo != 0 {
		H = bo
		goto az
	}
	er = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	bp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bp {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bp + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	H = ai
az:
	if 3 < uint32(l2) {
		f = H
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if es != 0 {
		goto aB
	}
	aB = l2
	goto k
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	goto I
K:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bm + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	goto J
L:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bl {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bl + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aN
	goto K
M:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	goto L
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	goto M
aB:
	aQ = l2 + 1
	if aQ == 4 {
		f = H
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+112+aQ<<2)))
	if et == 0 {
		aB = aQ
		goto k
	}
	aR = l2 + 2
	if aR == 4 {
		f = H
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b+112+aR<<2)))
	if eu == 0 {
		aB = aR
		goto k
	}
	aS = l2 + 3
	if aS == 4 {
		f = H
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b+112+aS<<2)))
	if ev == 0 {
		aB = aS
		goto k
	}
	f = H
	goto d
N:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < br {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = br + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bs + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bu {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bu + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	if aT != 0 {
		f = aT
		goto d
	}
	ew = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[17])))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	f = ak
	goto d
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	aT = aj
	goto N
at:
	bw = V + 5029
	goto au
av:
	bx = 4
	goto aw
ax:
	if bz == 0 {
		goto aN
	}
	eF = m.G1
	x = 2205
	al = m.Env.PyObject_Repr(m, f)
	a = m.M
	if al == 0 {
		n = x
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[18])))
	eH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eI = m.G10
	if eH == eI {
		A = al
		goto aO
	}
	bA = Fn2362(m, al, eG)
	a = m.M
	if bA == 0 {
		n = x
		goto a
	}
	A = bA
aO:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[19])))
	W = m.Env.PyUnicode_Concat(m, eK, A)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if W == 0 {
		goto aP
	}
	if 1073741823 < am {
		goto O
	}
	bB = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	eL = m.G38
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	X = Fn2205(m, eM, b+84, -2147483647, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
P:
	if X == 0 {
		n = x
		goto a
	}
	bF = 0
	Fn2252(m, X, bF, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bG {
		n = x
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bH
	if bH != 0 {
		n = x
		goto a
	}
	dZ = X
aQ:
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	n = x
	goto a
x:
	eS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eT = m.G28
	if eS == eT {
		goto aR
	}
	Z = q
	J = 0
	bR = b + 80 | 4
	bS = -2147483645
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bT = 0
	i = Fn2205(m, Z, bR, bS, bT)
	a = m.M
	if J == bT {
		goto y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	if i != 0 {
		goto aT
	}
	n = 2208
	goto a
aP:
	if 1073741823 < am {
		n = x
		goto a
	}
	bM = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bM
	if bM == 0 {
		dZ = A
		goto aQ
	}
	n = x
	goto a
aN:
	bI = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[20])))
	aY = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[21])))
	eO = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eN, aY, eO)
	a = m.M
	if Y == 0 {
		goto aU
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bJ {
		q = Y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bJ + 1
	q = Y
	goto x
aU:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto R
	}
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bK, eQ)
	a = m.M
	if eR != 0 {
		goto aV
	}
	n = 2208
	goto a
R:
	bL = Fn2218(m, aY)
	a = m.M
	if bL != 0 {
		q = bL
		goto x
	}
	n = 2208
	goto a
aV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aR:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
aW:
	bO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bO + 1
aX:
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	Z = aZ
	J = a0
	bR = b + 80
	bS = 4
	goto aS
aT:
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bY + 1
aY:
	bZ = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	a1 = 0
	l = m.Env.PyObject_VectorcallMethod(m, eV, b+80, int32(-2147483646), a1)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if l != 0 {
		goto aZ
	}
	a2 = 0
	C = a2
	D = 2212
	E = a2
	F = a1
	G = a2
f:
	dK = m.G1
	Fn2215(m, dK+35385, D, dK+741)
	a = m.M
	dL = C
	dM = E
	dN = F
	dO = G
a0:
	Q = dL
	R = 0
	S = dM
	T = dN
	U = dO
U:
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if U == 0 {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto z
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	if Q == 0 {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		goto A
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if S == 0 {
		goto B
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dV {
		goto B
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dW
	if dW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	if T == 0 {
		y = R
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dX {
		y = R
		goto l
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dY
	if dY != 0 {
		y = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	y = R
	goto l
aZ:
	eW = m.G5
	if l == eW {
		goto a1
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = m.G26
	if eX != eY {
		goto a2
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		K = l
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = b2 + 1
	K = l
W:
	if K != 0 {
		goto a3
	}
	dH = 2214
	dI = l
a4:
	dJ = 0
	C = dJ
	D = dH
	E = dJ
	F = a1
	G = dI
	goto f
g:
	dG = 0
	C = dG
	D = af
	E = dG
	F = ag
	G = K
	goto f
X:
	dH = 2218
	dI = dF
	goto a4
Y:
	fe = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[24])))
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cc {
		cd = a3
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc + 1
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[24])))
	cd = fg
a5:
	ce = 0
	r = ce
	o = ce
	c = cd
a6:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cf {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cf + 1
a7:
	cg = 0
	ch = 2223
	p = Fn2447(m, h, c)
	a = m.M
	if p != 0 {
		goto a8
	}
	ae = f
	L = r
	N = o
	O = cg
	P = ch
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	if O == 0 {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dz
	if dz != 0 {
		t = c
		u = L
		v = N
		w = P
		goto c
	}
	dA = L
	dB = N
	dC = O
	dD = P
a9:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	t = c
	u = dA
	v = dB
	w = dD
c:
	dE = m.G1
	Fn2215(m, dE+35385, w, dE+741)
	a = m.M
	dL = t
	dM = u
	dN = v
	dO = h
	goto a0
a1:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[25])))
	en = Fn2208(m, e7)
	a = m.M
	if base.F64_ne(en, float64(-1)) != 0 {
		goto ba
	}
	e8 = m.G5
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 != 0 {
		dF = e8
		goto X
	}
ba:
	fa = m.G5
	b9 = m.Env.PyFloat_FromDouble(m, en)
	a = m.M
	if b9 == 0 {
		dF = fa
		goto X
	}
	fb = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ca {
		goto ab
	}
	fc = m.G5
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = cb
	if cb != 0 {
		goto ab
	}
	fd = m.G5
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ab:
	h = b9
	goto Y
a2:
	eZ = m.Env.PyNumber_Long(m, l)
	a = m.M
	K = eZ
	goto W
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	b5 = 0
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[24])))
	b6 = Fn2409(m, K, e1)
	a = m.M
	if !(b5 <= b6) {
		af = 2215
		ag = b5
		goto g
	}
	if b6 == 0 {
		h = K
		goto Y
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e3
	ao = 2216
	e4 = m.G38
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aa = Fn2205(m, e5, b+84, -2147483647, an)
	a = m.M
	if aa == an {
		af = ao
		ag = an
		goto g
	}
	ab = 0
	Fn2252(m, aa, ab, ab)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b7 {
		af = ao
		ag = ab
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b8
	if b8 != 0 {
		af = ao
		ag = ab
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	af = ao
	ag = ab
	goto g
ad:
	ae = g
	L = e
	N = j
	O = cg
	P = 2228
	goto Z
bb:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dn + 1
bc:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = do
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	av = m.Env.PyObject_VectorcallMethod(m, f4, b+80, int32(-2147483647), do)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto ae
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if av != 0 {
		goto bd
	}
	C = d
	D = 2236
	E = e
	F = j
	G = h
	goto f
a8:
	ci = Fn2421(m, f, p)
	a = m.M
	if !(0 <= ci) {
		ae = f
		L = r
		N = o
		O = p
		P = ch
		goto Z
	}
	if ci == 0 {
		goto be
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
bf:
	fh = *(*int32)(unsafe.Add(a, uint32(p)))
	ap = f
	a4 = fh
bg:
	if 1073741823 < a4 {
		k = ap
		goto C
	}
	cm = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		k = ap
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = ap
C:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto af
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G26
	if fi != fj {
		goto bh
	}
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp <= 1073741823 {
		goto bi
	}
	e = k
D:
	if r == 0 {
		goto E
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto E
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	if cu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cv {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cv + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	j = m.Env.PyObject_VectorcallMethod(m, fl, b+80, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cw {
		goto ag
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cx
	if cx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	if j != 0 {
		goto bk
	}
	t = c
	u = e
	v = o
	w = 2224
	goto c
be:
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(ck <= 1073741823) {
		k = p
		goto C
	}
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	ap = p
	a4 = cl
	goto bg
e:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if B == 0 {
		goto h
	}
	fS = m.G5
	if d != fS {
		goto bl
	}
	fT = m.G5
	if h == fT {
		goto h
	}
bm:
	f1 = m.Env.PyObject_RichCompare(m, d, h, int32(2))
	a = m.M
	f2 = Fn2338(m, f1)
	a = m.M
	bi = f2
bn:
	if 0 <= bi {
		au = bi
		goto m
	}
	t = d
	u = e
	v = j
	w = a7
	goto c
bo:
	fQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = base.B2i32(fQ-fR == 0)
	goto e
bp:
	if a5 <= 1073741823 {
		goto bq
	}
	dc = 2223
br:
	t = c
	u = r
	v = o
	w = dc
	goto c
ai:
	if 1073741823 < a6 {
		e = aq
		goto D
	}
	cs = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		e = aq
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = aq
	goto D
bh:
	cr = m.Env.PyNumber_Long(m, k)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if cr == 0 {
		goto bp
	}
	a6 = a5
	aq = cr
	goto ai
bi:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cq
	a6 = cq
	aq = k
	goto ai
bk:
	if o == 0 {
		goto F
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cA {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cA + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ar = m.Env.PyObject_VectorcallMethod(m, fn, b+80, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto aj
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	if ar == 0 {
		C = c
		D = 2227
		E = e
		F = j
		G = h
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cD {
		goto ak
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cE
	if cE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ak:
	cF = 2228
	cG = m.Env.PyObject_Size(m, j)
	a = m.M
	if cG == -1 {
		C = c
		D = cF
		E = e
		F = j
		G = h
		goto f
	}
	g = m.Env.PyLong_FromSsize_t(m, cG)
	a = m.M
	if g == 0 {
		C = c
		D = cF
		E = e
		F = j
		G = h
		goto f
	}
	fo = m.G5
	if c == fo {
		goto bt
	}
	fp = m.G5
	if g == fp {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cH) {
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cI = fq * (1 - cH&3)
	if cI != 0 {
		goto bv
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ + 1
	d = g
b:
	if d == 0 {
		goto ad
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cV {
		goto al
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cW
	if cW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto am
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	a7 = 2232
	cZ = m.Env.PyObject_Size(m, j)
	a = m.M
	if cZ != -1 {
		goto bw
	}
	t = d
	u = e
	v = j
	w = a7
	goto c
bt:
	fJ = m.G5
	fK = m.Env.PyNumber_InPlaceAdd(m, fJ, g)
	a = m.M
	d = fK
	goto b
G:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fw)+48))
	if cQ == 0 {
		goto n
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR == 0 {
		goto n
	}
	fx = m.G43
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	if fx != cS {
		d = cS
		goto b
	}
	fy = m.G43
	cT = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < cT {
		goto n
	}
	fz = m.G43
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = cU
	if cU != 0 {
		goto n
	}
	fA = m.G43
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 15659
	fB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	fF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, fF+89279, b+32)
	a = m.M
	goto ad
an:
	fu = m.G26
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	if cO == 0 {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP == 0 {
		goto G
	}
	fv = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	d = fv
	goto b
bu:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ft&1 == 0 {
		goto an
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
	d = c
	goto b
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(cK) {
		goto an
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cL = fr * (1 - cK&3)
	if cL != 0 {
		goto bx
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cM + 1
	d = c
	goto b
bx:
	fs = m.Env.PyLong_FromSsize_t(m, cL+cI)
	a = m.M
	d = fs
	goto b
bw:
	s = m.Env.PyLong_FromSsize_t(m, cZ)
	a = m.M
	if s == 0 {
		t = d
		u = e
		v = j
		w = a7
		goto c
	}
	fL = m.G5
	if s != fL {
		goto by
	}
	fM = m.G5
	if e != fM {
		B = 0
		goto e
	}
ao:
	B = 1
	goto e
by:
	c0 = 0
	fN = m.G5
	if e == fN {
		B = c0
		goto e
	}
	if s == e {
		goto ao
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as != a8 {
		goto bz
	}
	ac = int32(uint32(as) >> 3)
bA:
	if ac == 0 {
		goto ao
	}
	if ac == 1 {
		goto bo
	}
	c6 = ac << 2
	c7 = 8
	a9 = ac
	ba = s + c6 + c7
	bb = e + c6 + c7
bB:
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	fP = *(*int32)(unsafe.Add(a, uint32(bb)))
	c8 = fO - fP
	if uint32(a9) < 2 {
		goto bC
	}
	c9 = -4
	if c8 == 0 {
		a9 = a9 + -1
		ba = ba + c9
		bb = bb + c9
		goto bB
	}
bC:
	B = base.B2i32(c8 == 0)
	goto e
bz:
	c1 = 3
	c2 = as & c1
	if c2 != a8&c1 {
		B = c0
		goto e
	}
	c3 = 0
	c4 = 3
	c5 = int32(uint32(as) >> (uint(c4) % 32))
	if base.B2i32(c5-int32(uint32(a8)>>(uint(c4)%32)) != c3)&base.B2i32(c2 != 1) != 0 {
		B = c3
		goto e
	}
	ac = c5
	goto bA
bq:
	da = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	db = 2223
	if da == 0 {
		dA = r
		dB = o
		dC = k
		dD = db
		goto a9
	}
	dc = db
	goto br
h:
	goto bb
m:
	if au == 0 {
		r = e
		o = j
		c = d
		goto a6
	}
	goto h
bl:
	if d == h {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fU = m.G26
	if df != fU {
		goto bD
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if at != bc {
		goto bE
	}
	ad = int32(uint32(at) >> 3)
bF:
	if ad == 0 {
		goto h
	}
	if ad == 1 {
		goto bG
	}
	dl = ad << 2
	bd = ad
	be = h + 8 + dl
	bf = d + dl + 8
bH:
	fV = *(*int32)(unsafe.Add(a, uint32(bf)))
	fW = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = fV - fW
	if uint32(bd) < 2 {
		bh = bg
		goto ap
	}
	dm = -4
	if bg == 0 {
		bd = bd + -1
		be = be + dm
		bf = bf + dm
		goto bH
	}
	bh = bg
ap:
	au = base.B2i32(bh == 0)
	goto m
bG:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = fZ - f0
	goto ap
bD:
	fX = m.G27
	if df != fX {
		goto bm
	}
	fY = Fn2399(m, d, h)
	a = m.M
	bi = fY
	goto bn
bE:
	dg = 3
	dh = at & dg
	if dh != bc&dg {
		au = 0
		goto m
	}
	di = 0
	dj = 3
	dk = int32(uint32(at) >> (uint(dj) % 32))
	if base.B2i32(dk-int32(uint32(bc)>>(uint(dj)%32)) != di)&base.B2i32(dh != 1) != 0 {
		au = di
		goto m
	}
	ad = dk
	goto bF
bd:
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	dt = m.G5
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if !(du <= 1073741823) {
		Q = d
		R = dt
		S = e
		T = j
		U = h
		goto U
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = du + 1
	Q = d
	R = dv
	S = e
	T = j
	U = h
	goto U
}
func Fn2589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dN, b, aD, dO, al, am, aE, an, aF, dP, dQ, aG, dR, aH, dS, aI int32
	var ao, dT, U, dU, dV, dW, V, aJ, aK, W, aL, ap, aq, aM, dX, aN int32
	var dY, aO, s, c, ar, dZ, aP, d0, aQ, d1, D, d2, aR, aS, aT, d3 int32
	var d4, d5, X, aU, aV, aW, d6, o, d7, aX, aY, u, d8, aZ, a0, a1 int32
	var d, d9, a2, a3, v, a4, a5, a6, Y, ea, w, a7, eb, Z, as, a8 int32
	var a9, ba, bb, N, E, bc, bd, be, O, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, aa, ec, at, x, ed, bo, au, bp, av, bq, ee, y, f, g int32
	var ef, br, eg, bs, eh, ei, ej, ek, bt, el, em, en, eo, ep, bu, eq int32
	var er, es, aw, bv, bw, et, eu, bx, by, bz, ev, ew, p, bA, bB, bC int32
	var ex, ey, ez, eA, bD, bE, bF, bG, bH, bI, eB, eC, ab, bJ, bK, bL int32
	var bM, eD, bN, eE, bO, eF, eG, z, eH, eI, bP, bQ, bR, eJ, bS, eK int32
	var bT, eL, eM, e, bU, eN, eO, bV, ax, eP, bW, bX, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, bY, eY, bZ, eZ, b0, e0, e1, h, b1, b2, b3, e2 int32
	var e3, P, b4, ay, b5, b6, b7, b8, b9, ca, cb, cc, e4, i, cd, ce int32
	var e5, cf, e6, cg, e7, e8, ch, ci, cj, e9, ck, fa, cl, fb, fc, k int32
	var cm, cn, co, fd, fe, Q, cp, az, cq, cr, cs, ct, cu, cv, ff, cw int32
	var fg, cx, fh, fi, j, cy, cz, cA, fj, fk, R, cB, aA, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fl, cP, fm, cQ, fn, fo int32
	var fp, cR, fq, fr, fs, ft, F, cS, cT, cU, cV, G, S, cW, cX, q int32
	var fu, ac, aB, A, B, cY, cZ, c0, H, ad, c1, c2, c3, I, r, J int32
	var K, fv, c4, fw, fx, fy, c5, fz, fA, fB, fC, l, c6, c7, c8, c9 int32
	var fD, fE, fF, fG, fH, aC, da, db, fI, ae, C, dc, af, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, ag, dq, dr, ds, dt, du int32
	var dv, dw, n, ah, dx, dy, t, ai, dz, dA, dB, dC, dD, dE, dF, dG int32
	var L, aj, dH, dI, ak, dJ, dK, T int32
	var fJ, fK, fL, dL, dM int64
	var fM float64
	_, _, _ = dW, d2, d5
	dN = m.G0
	b = dN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	fJ = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fJ
	if l3 == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto as
	default:
	}
at:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 30924
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto au
	}
	aR = D + 4318
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto aw
	}
	aS = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto ay
	}
	aT = D + 18628
az:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, D+88888, b)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
l:
	aW = m.G1
	Fn2503(m, aW+30912, 233, aW+2152)
	a = m.M
	T = 0
g:
	m.G0 = b + 96
	return T
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o != 0 {
		goto aA
	}
	t = 0
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dz {
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dA
	if dA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dB {
		goto n
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dC
	if dC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	dD = m.G1
	Fn2503(m, dD+30912, 245, dD+2152)
	a = m.M
	L = 0
O:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dH {
		goto o
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dI
	if dI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		T = L
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dJ {
		T = L
		goto g
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dK
	if dK != 0 {
		T = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	T = L
	goto g
aB:
	d6 = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	o = d6
	goto N
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	dZ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[32])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if aQ == ar {
		goto aB
	}
	d1 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	o = d1
	goto N
K:
	switch l2 + -1 {
	case 0:
		ap = 0
		goto P
	case 1:
		goto aC
	default:
		goto at
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto f
L:
	dP = m.G1
	dQ = Fn2558(m, l3, l1+l2<<2, b+72, b+64, l2, al, dP+30924)
	a = m.M
	if dQ < 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG != 0 {
		ao = aG
		goto aD
	}
	dR = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < aH {
		goto aE
	}
	dS = m.G12
	*(*int32)(unsafe.Add(a, uint32(dS))) = aH + 1
aE:
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	ao = aI
aD:
	if l2 != 0 {
		s = ao
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dT != 0 {
		s = ao
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 30924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 89434
	dU = m.G13
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, U+88888, b+32)
	a = m.M
	goto k
M:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aF + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	goto L
as:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aE {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	goto M
P:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aM {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	if ap != 0 {
		s = ap
		goto i
	}
	dX = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < aN {
		goto aI
	}
	dY = m.G12
	*(*int32)(unsafe.Add(a, uint32(dY))) = aN + 1
aI:
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	s = aO
	goto i
aC:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ap = W
	goto P
au:
	aR = D + 5029
	goto av
aw:
	aS = 1
	goto ax
ay:
	aT = D + 89434
	goto az
c:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		L = dE
		goto O
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	L = dG
	goto O
aA:
	d7 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[33])))
	u = m.Env.X_PyType_Lookup(m, aX, aY)
	a = m.M
	if u == 0 {
		goto aK
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(d8)+136))
	if aZ != 0 {
		goto aL
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		d = u
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
	d = u
Q:
	d9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[34])))
	v = m.Env.X_PyType_Lookup(m, a2, a3)
	a = m.M
	if v == 0 {
		goto aM
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+136))
	if a5 != 0 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a6 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = v
	a7 = a4
aP:
	eb = m.G28
	if a7 == eb {
		goto aQ
	}
	N = w
	E = 0
	bc = b + 76
	bd = -2147483648
aR:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	O = Fn2517(m, N, bc, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if E == be {
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto R
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	if O == bj {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto S
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto T
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	at = ec
aS:
	x = *(*int32)(unsafe.Add(a, uint32(at)))
	if x == 0 {
		goto aT
	}
	ed = m.G5
	if x != ed {
		goto aU
	}
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bo != 0 {
		at = bo
		goto aS
	}
	au = 0
	y = au
	f = au
	g = au
aV:
	ef = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[35])))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eg)+76))
	if bs == 0 {
		goto aW
	}
	eh = m.G11
	ei = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, eh)
	a = m.M
	bt = ei
aX:
	if 0 <= bt {
		goto aY
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = el
	B = 246
r:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	if A == cY {
		H = B
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		H = B
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		H = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	H = B
e:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad == 0 {
		goto s
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c1 {
		goto s
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c2
	if c2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	c3 = m.G1
	Fn2503(m, c3+30912, H, c3+2152)
	a = m.M
	Fn2504(m, aa, b+88, b+84, b+92)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if K == 0 {
		C = r
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fv)+64))
	if c4 != 0 {
		goto aZ
	}
	fw = m.Env.PyObject_Call(m, d, K, int32(0))
	a = m.M
	l = fw
U:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c8 {
		goto W
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c9
	if c9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	if l == 0 {
		C = r
		goto t
	}
	fD = m.G11
	if l == fD {
		goto X
	}
	fE = m.G12
	if l == fE {
		goto X
	}
	fF = m.G5
	if l != fF {
		goto a0
	}
X:
	fG = m.G11
	aC = base.B2i32(l == fG)
a1:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	if aC < 0 {
		C = r
		goto t
	}
	if aC != 0 {
		goto a2
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2556(m, fI, I, r, J)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	C = ae
t:
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	af = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = y
	if af == 0 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto u
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto v
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		n = C
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dh {
		n = C
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = di
	if di != 0 {
		n = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = C
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah == 0 {
		t = n
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		t = n
		goto h
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dy
	if dy != 0 {
		t = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	t = n
	goto h
Z:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	A = ac
	B = aB
	goto r
a:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = fu
	B = q
	goto r
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		q = S
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		q = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = S
	goto a
y:
	n = 0
	goto b
aa:
	if bx == 0 {
		goto ab
	}
j:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
a3:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	p = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto ac
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bC = 0
	if p != 0 {
		goto a4
	}
	ac = bC
	aB = 248
	goto w
aK:
	et = m.G4
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	m.Env.PyErr_SetObject(m, eu, aY)
	a = m.M
	goto y
aL:
	a1 = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, u, o, aX)
	a = m.M
	if a1 == 0 {
		goto y
	}
	d = a1
	goto Q
q:
	aw = 0
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		n = aw
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		n = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = aw
	goto b
aM:
	er = m.G4
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	m.Env.PyErr_SetObject(m, es, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aN:
	Y = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, v, o, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	if Y == 0 {
		goto q
	}
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = Y
	a7 = ea
	goto aP
aQ:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a8 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a8 + 1
a5:
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto ad
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	N = Z
	E = as
	bc = b + 72
	bd = 1
	goto aR
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
a7:
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
a8:
	ee = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	f = ee
	g = av
	goto aV
aW:
	ej = m.G11
	ek = m.Env.PyObject_SetAttr(m, c, br, ej)
	a = m.M
	bt = ek
	goto aX
aY:
	em = m.G11
	if s == em {
		goto ae
	}
	en = m.G12
	if s == en {
		goto ae
	}
	eo = m.G5
	if s != eo {
		goto a9
	}
ae:
	ep = m.G11
	bx = base.B2i32(s == ep)
	goto aa
a9:
	bu = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto aa
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	A = eq
	B = 247
	goto r
ab:
	e9 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[37])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cl == 0 {
		goto ba
	}
	fb = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, c, ck)
	a = m.M
	k = fb
bb:
	cm = 255
	if k == 0 {
		q = cm
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cn + 1
bc:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	Q = m.Env.PyObject_VectorcallMethod(m, fe, b+72, int32(-2147483647), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	if cp < 1073741824 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
z:
	if Q == 0 {
		q = cm
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ct {
		goto af
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	if cu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	ff = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[39])))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cx == cv {
		goto be
	}
	fh = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, c, cw)
	a = m.M
	j = fh
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	cy = 256
	if j == 0 {
		q = cy
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cz + 1
bg:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	R = m.Env.PyObject_VectorcallMethod(m, fk, b+72, int32(-2147483647), cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if cB < 1073741824 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
A:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	if R == cF {
		q = cy
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cI
	if g == cI {
		goto B
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	fl = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[40])))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fm)+64))
	if cQ != 0 {
		goto bi
	}
	fn = m.Env.PyObject_Call(m, d, cP, int32(0))
	a = m.M
	F = fn
ah:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto ai
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if F == 0 {
		goto y
	}
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto c
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto c
	}
	dw = F
	goto Z
a4:
	ex = m.G11
	if p == ex {
		goto aj
	}
	ey = m.G12
	if p == ey {
		goto aj
	}
	ez = m.G5
	if p != ez {
		goto bj
	}
aj:
	eA = m.G11
	bE = base.B2i32(p == eA)
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bF {
		goto ak
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	if bG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	if bE == 0 {
		goto bl
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
bm:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eC, b+72, int32(-2147483647), bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto al
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if ab != 0 {
		goto bn
	}
	ac = bC
	aB = 249
	goto w
bj:
	bD = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bD {
		bE = bD
		goto bk
	}
	G = p
	S = 248
	goto x
d:
	if i != 0 {
		goto bo
	}
	G = e
	S = 251
	goto x
bp:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bW != 0 {
		goto bq
	}
	cc = cb
br:
	e4 = m.Env.PyLong_FromLong(m, cc+-1)
	a = m.M
	i = e4
	goto d
bl:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	eY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[42])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if b0 == bY {
		goto bs
	}
	e0 = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	h = e0
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	b1 = 253
	if h == 0 {
		q = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b2 + 1
bu:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	P = m.Env.PyObject_VectorcallMethod(m, e3, b+72, int32(-2147483647), b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4 < 1073741824 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
E:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	if P == b8 {
		q = b1
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b9 {
		goto am
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ca
	if ca != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ab
bn:
	bL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bL {
		goto an
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bM
	if bM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
an:
	eD = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[43])))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eE)+72))
	if bO == 0 {
		goto bw
	}
	eF = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	z = eF
bx:
	if z != 0 {
		goto by
	}
	H = 250
	goto e
bw:
	eG = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	z = eG
	goto bx
by:
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
	bP = Fn2577(m, z, eI)
	a = m.M
	if !(0 <= bP) {
		G = z
		S = 250
		goto x
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto ao
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	if bP == 0 {
		goto j
	}
	eJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[43])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if bT == 0 {
		goto bz
	}
	eL = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	e = eL
bA:
	if e != 0 {
		goto bB
	}
	H = 251
	goto e
bz:
	eM = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	e = eM
	goto bA
bB:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = m.G26
	eO = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[45])))
	if bU != eN {
		goto bC
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax&1 == 0 {
		goto bD
	}
	eP = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	i = eP
	goto d
bC:
	eV = m.G27
	if bU != eV {
		goto bE
	}
	fM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	eW = m.Env.PyFloat_FromDouble(m, base.F64_add(fM, float64(-1)))
	a = m.M
	i = eW
	goto d
bD:
	bW = ax & 2
	bX = int32(uint32(ax) >> 3)
	if bX == 1 {
		goto bp
	}
	if bX != 2 {
		goto bF
	}
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	dL = fK<<30 | fL
	if bW != 0 {
		goto bG
	}
	dM = dL
bH:
	eQ = m.Env.PyLong_FromLongLong(m, dM+-1)
	a = m.M
	i = eQ
	goto d
bF:
	eR = m.G26
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+48))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eU = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, bV)
	a = m.M
	i = eU
	goto d
bG:
	dM = 0 - dL
	goto bH
bE:
	eX = m.Env.PyNumber_InPlaceSubtract(m, e, bV)
	a = m.M
	i = eX
	goto d
bs:
	e1 = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	h = e1
	goto bt
bv:
	ay = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b6 = ay
bJ:
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto E
bI:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5
	goto bJ
bq:
	cc = 0 - cb
	goto br
bo:
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	e5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[43])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e6)+76))
	if cg == 0 {
		goto bK
	}
	e7 = m.T0[cg].(func(*base.Module, int32, int32, int32) int32)(m, c, cf, i)
	a = m.M
	ch = e7
bL:
	if 0 <= ch {
		goto bM
	}
	ac = i
	aB = 251
	goto w
bK:
	e8 = m.Env.PyObject_SetAttr(m, c, cf, i)
	a = m.M
	ch = e8
	goto bL
bM:
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto j
ba:
	fc = m.Env.PyObject_GetAttr(m, c, ck)
	a = m.M
	k = fc
	goto bb
bd:
	az = cp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cr = az
bO:
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto z
bN:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq
	goto bO
be:
	fi = m.Env.PyObject_GetAttr(m, c, cw)
	a = m.M
	j = fi
	goto bf
bh:
	aA = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cD = aA
bQ:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto A
bP:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
	goto bQ
bi:
	fo = m.G1
	fp = m.Env.Py_EnterRecursiveCall(m, fo+9520)
	a = m.M
	if fp != 0 {
		goto aq
	}
	cR = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, d, cP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cR != 0 {
		F = cR
		goto ah
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto aq
	}
	fr = m.G1
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+36487)
	a = m.M
aq:
	F = 0
	goto ah
a2:
	if I == 0 {
		goto F
	}
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		goto F
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	if J == 0 {
		goto H
	}
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dn {
		goto H
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = do
	if do != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = y
	if ag == 0 {
		goto I
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto I
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dr
	if dr != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if g == 0 {
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto J
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if f == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto c
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto c
	}
	dw = f
	goto Z
aZ:
	fx = m.G1
	fy = m.Env.Py_EnterRecursiveCall(m, fx+9520)
	a = m.M
	if fy != 0 {
		goto ar
	}
	c5 = m.T0[c4].(func(*base.Module, int32, int32, int32) int32)(m, d, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c5 != 0 {
		l = c5
		goto U
	}
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz != 0 {
		goto ar
	}
	fA = m.G1
	fB = m.G16
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.Env.PyErr_SetString(m, fC, fA+36487)
	a = m.M
ar:
	l = 0
	goto U
a0:
	fH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aC = fH
	goto a1
}
func Fn3083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, eO, b, az, ba, bb, b5, bc, b6, bd, b7, be, b8, bf, b9, bg int32
	var ca, bh, cb, eP, eQ, cc, eR, aA, cd, x, eS, bi, eT, bj, eU, bk int32
	var eV, bl, eW, bm, eX, aB, ce, bn, bo, cf, bp, cg, bq, ch, br, ci int32
	var bs, cj, bt, ck, eY, aC, cl, Q, eZ, cm, cn, e0, e1, e2, i, co int32
	var f, cp, cq, e3, r, g, aD, cr, aE, e4, e5, cs, e6, ct, e7, cu int32
	var e8, e9, bu, bv, cv, cw, fa, fb, cx, bw, fc, cy, cz, fd, fe, ff int32
	var fg, fh, fi, fj, fk, cA, cB, fl, e, fm, cC, fn, cD, fo, fp, c int32
	var R, S, T, cE, d, cF, fq, bx, fr, U, cG, cH, fs, ft, fu, cI int32
	var u, fv, fw, by, bz, cJ, cK, cL, cM, K, V, cN, cO, j, cP, cQ int32
	var cR, cS, bA, aF, cT, fx, fy, cU, cV, cW, aG, fz, cX, fA, bB, aH int32
	var aI, aJ, cY, h, aK, W, E, n, fB, fC, cZ, fD, bC, c0, bD, c1 int32
	var c2, bE, bF, c3, c4, fE, fF, fG, c5, c6, c7, c8, L, c9, bG, da int32
	var db, dc, fH, dd, fI, de, fJ, fK, s, df, aL, dg, fL, fM, dh, di int32
	var dj, fN, fO, v, dk, dl, fP, fQ, fR, fS, dm, dn, fT, do, fU, dp int32
	var fV, fW, N, dq, dr, fX, aM, ds, dt, bH, du, X, dv, dw, dx, fY int32
	var fZ, Y, Z, dy, dz, bI, bJ, dA, dB, y, F, aN, aO, G, dC, dD int32
	var dE, dF, f0, bK, f1, bL, dG, dH, aP, aa, ab, bM, dI, dJ, o, k int32
	var p, l, q, f2, aQ, f3, f4, f5, dK, t, f6, bN, bO, aR, f7, f8 int32
	var f9, dL, w, ga, aS, gb, gc, gd, dM, z, dN, dO, ge, gf, gg, bP int32
	var bQ, bR, bS, dP, dQ, dR, dS, dT, dU, dV, dW, bT, bU, bV, bW, bX int32
	var bY, dX, ac, ad, ae, dY, dZ, d0, af, ag, ah, ai, aj, ak, al, am int32
	var an, O, ao, H, ap, aq, ar, I, aT, d1, d2, d3, d4, d5, d6, d7 int32
	var bZ, as, at, au, av, aw, ax, d8, d9, b0, b1, b2, b3, ea, A, J int32
	var B, C, D, eb, ec, ed, ee, ef, eg, eh, ei, aU, ej, ek, aV, el int32
	var em, aW, en, eo, aX, ep, eq, aY, er, es, aZ, et, eu, a0, ev, ew int32
	var P, a1, gh, gi, gj, a2, ex, ey, a3, ez, eA, a4, eB, eC, a5, eD int32
	var eE, a6, eF, eG, a7, eH, eI, a8, eJ, eK, eL, ay int32
	var b4, gk, gl, gm, gn, gp, gq, eM, eN int64
	var gr float64
	_, _, _ = eZ, e2, gj
	a9 = 0
	b4 = 0
	eO = m.G0
	b = eO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b4
	az = m.G1
	gk = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gn
	if l3 == a9 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto n
	}
	if ba == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 51964
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 18628
	eZ = base.B2i32(l2 < 6)
	if l2 < 6 {
		goto aB
	}
	cm = Q + 4318
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 6 {
		goto aD
	}
	cn = 7
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	e0 = m.G13
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, Q+88888, b)
	a = m.M
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == 0 {
		goto o
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ez {
		goto o
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eA
	if eA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a4 == 0 {
		goto p
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eB {
		goto p
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eC
	if eC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto q
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eD {
		goto q
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eE
	if eE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 == 0 {
		goto r
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto r
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a7 == 0 {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto s
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a8 == 0 {
		goto t
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto t
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
t:
	eL = m.G1
	Fn2990(m, eL+51951, 113, eL+2285)
	a = m.M
	ay = 0
h:
	m.G0 = b + 128
	return ay
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a2 == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + 51964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1 + 18628
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, a1+88888, b+32)
	a = m.M
	goto n
a:
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + 1
aF:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = m.Env.PyObject_Size(m, co)
	a = m.M
	if aD != -1 {
		goto aG
	}
	cr = 0
	R = cr
	S = 114
	T = cr
i:
	b0 = R
	b1 = S
	b2 = T
	b3 = 0
X:
	ea = m.G1
	Fn2990(m, ea+51951, b1, ea+2285)
	a = m.M
	A = b0
	J = f
	B = 0
	C = b2
	D = b3
j:
	if C == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto u
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	if A == 0 {
		goto v
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto v
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ef {
		goto w
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eg
	if eg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	eh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eh {
		goto Y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ei
	if ei != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aU == 0 {
		goto x
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ej {
		goto x
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ek
	if ek != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aV == 0 {
		goto y
	}
	el = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < el {
		goto y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = em
	if em != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aW == 0 {
		goto z
	}
	en = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < en {
		goto z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eo
	if eo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
z:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aX == 0 {
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ep {
		goto A
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eq
	if eq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto B
	}
	er = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < er {
		goto B
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = es
	if es != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto C
	}
	et = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < et {
		goto C
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eu
	if eu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == 0 {
		ay = B
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ev {
		ay = B
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ew
	if ew != 0 {
		ay = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = B
	goto h
P:
	switch l2 + -6 {
	case 0:
		bn = a9
		goto Z
	case 1:
		goto aH
	default:
		goto aA
	}
Q:
	eP = m.G1
	eQ = Fn3045(m, l3, l1+l2<<2, b+64, b+96, l2, ba, eP+51964)
	a = m.M
	if eQ < 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cc != 0 {
		x = cc
		goto aI
	}
	eR = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[50])))
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cd {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	x = aA
aI:
	if 5 < uint32(l2) {
		i = x
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if eS != 0 {
		goto aK
	}
	P = l2
	goto c
R:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cb {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cb + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	goto Q
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ca + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto R
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b9 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b9 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	goto S
U:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	goto T
V:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	goto U
W:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b6 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	goto V
az:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	goto W
aK:
	bi = l2 + 1
	if bi == 6 {
		i = x
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+96+bi<<2)))
	if eT == 0 {
		P = bi
		goto c
	}
	bj = l2 + 2
	if bj == 6 {
		i = x
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b+96+bj<<2)))
	if eU == 0 {
		P = bj
		goto c
	}
	bk = l2 + 3
	if bk == 6 {
		i = x
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b+96+bk<<2)))
	if eV == 0 {
		P = bk
		goto c
	}
	bl = l2 + 4
	if bl == 6 {
		i = x
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b+96+bl<<2)))
	if eW == 0 {
		P = bl
		goto c
	}
	bm = l2 + 5
	if bm == 6 {
		i = x
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b+96+bm<<2)))
	if eX == 0 {
		P = bm
		goto c
	}
	i = x
	goto a
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ci {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ci + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bn != 0 {
		i = bn
		goto a
	}
	eY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[50])))
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cl + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	i = aC
	goto a
aH:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	bn = aB
	goto Z
aB:
	cm = Q + 5029
	goto aC
aD:
	cn = 6
	goto aE
D:
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d8 {
		A = as
		J = au
		B = av
		C = aw
		D = ax
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d9
	if d9 != 0 {
		A = as
		J = au
		B = av
		C = aw
		D = ax
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	A = as
	J = au
	B = av
	C = aw
	D = ax
	goto j
k:
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d1 {
		goto aa
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d2
	if d2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	if I == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto E
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d5 {
		goto F
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d6
	if d6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	d7 = m.G1
	Fn2990(m, d7+51951, aT, d7+2285)
	a = m.M
	bZ = 0
	if ao == bZ {
		A = an
		J = ap
		B = bZ
		C = aq
		D = ar
		goto j
	}
	as = an
	at = ao
	au = ap
	av = bZ
	aw = aq
	ax = ar
	goto D
d:
	an = af
	O = ag
	ao = ah
	H = 0
	ap = ai
	aq = aj
	ar = ak
	I = al
	aT = am
	goto k
ab:
	d0 = 0
	af = c
	ag = d
	ah = dY
	ai = f
	aj = e
	ak = d0
	al = d0
	am = dZ
	goto d
ac:
	dY = 0
	dZ = 120
	goto ab
e:
	an = c
	O = d
	ao = ac
	H = ad
	ap = f
	aq = e
	ar = 0
	I = ae
	aT = bA
	goto k
G:
	dX = m.G1
	Fn2990(m, dX+51951, bY, dX+2285)
	a = m.M
	as = bT
	at = bV
	au = bW
	av = 0
	aw = bX
	ax = bU
	goto D
b:
	f2 = m.G1
	aQ = m.Env.PyObject_Str(m, e3)
	a = m.M
	if aQ == 0 {
		goto ad
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	f5 = m.G10
	if f4 == f5 {
		t = aQ
		goto a0
	}
	dK = Fn3072(m, aQ, f3)
	a = m.M
	if dK == 0 {
		goto ad
	}
	t = dK
a0:
	f6 = m.G1
	bN = 0
	bO = 126
	aR = m.Env.PyObject_Str(m, l)
	a = m.M
	if aR == bN {
		goto ae
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[51])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f9 = m.G10
	if f8 == f9 {
		w = aR
		goto a1
	}
	dL = Fn3072(m, aR, f7)
	a = m.M
	if dL == 0 {
		goto ae
	}
	w = dL
a1:
	ga = m.G1
	aS = m.Env.PyObject_Str(m, k)
	a = m.M
	if aS == 0 {
		goto af
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[51])))
	gc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gd = m.G10
	if gc == gd {
		z = aS
		goto a2
	}
	dM = Fn3072(m, aS, gb)
	a = m.M
	if dM == 0 {
		goto af
	}
	z = dM
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	dN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	dO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	ge = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bP = 25
	bQ = 31
	bR = 2
	bS = 7
	dP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dQ = Fn3073(m, b+64, 3, ge+gf+gg, dO<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dO)>>(uint(bR)%32))&bS|(dN<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dN)>>(uint(bR)%32))&bS)|(dP<<(uint(bP)%32)>>(uint(bQ)%32)+int32(uint32(dP)>>(uint(bR)%32))&bS))
	a = m.M
	if dQ != 0 {
		goto a3
	}
	an = o
	O = t
	ao = l
	H = w
	ap = k
	aq = q
	ar = p
	I = z
	aT = bO
	goto k
a4:
	cE = 0
	d = m.Env.PyList_New(m, cE)
	a = m.M
	if d != 0 {
		goto a5
	}
	b0 = c
	b1 = 120
	b2 = e
	b3 = cE
	goto X
aG:
	aE = 0
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[52])))
	cs = Fn3084(m, r, e5)
	a = m.M
	if !(aE <= cs) {
		R = aE
		S = 115
		T = 0
		goto i
	}
	if aD == 0 {
		goto ag
	}
	if cs == 0 {
		goto ag
	}
	e6 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[53])))
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(e7)+72))
	if cu == 0 {
		goto a6
	}
	e8 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, g, ct)
	a = m.M
	bu = e8
a7:
	bv = 0
	if bu == bv {
		goto a8
	}
	cv = 0
	o = cv
	k = f
	p = cv
	l = bu
	q = bv
	goto b
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fa = m.G26
	fb = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[54])))
	if cw != fa {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bw&1 == 0 {
		goto ba
	}
	fc = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = fc
f:
	if e != 0 {
		goto bb
	}
	R = aE
	S = 118
	T = 0
	goto i
a6:
	e9 = m.Env.PyObject_GetAttr(m, g, ct)
	a = m.M
	bu = e9
	goto a7
a8:
	R = 0
	S = 116
	T = bv
	goto i
bc:
	cA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cy != 0 {
		goto bd
	}
	cB = cA
be:
	fl = m.Env.PyLong_FromLong(m, cB+-1)
	a = m.M
	e = fl
	goto f
a9:
	fi = m.G27
	if cw != fi {
		goto bf
	}
	gr = *(*float64)(unsafe.Add(a, uint32(r)+8))
	fj = m.Env.PyFloat_FromDouble(m, base.F64_add(gr, float64(-1)))
	a = m.M
	e = fj
	goto f
ba:
	cy = bw & 2
	cz = int32(uint32(bw) >> 3)
	if cz == 1 {
		goto bc
	}
	if cz != 2 {
		goto bg
	}
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	eM = gp<<30 | gq
	if cy != 0 {
		goto bh
	}
	eN = eM
bi:
	fd = m.Env.PyLong_FromLongLong(m, eN+-1)
	a = m.M
	e = fd
	goto f
bg:
	fe = m.G26
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+48))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	fh = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, r, cx)
	a = m.M
	e = fh
	goto f
bh:
	eN = 0 - eM
	goto bi
bf:
	fk = m.Env.PyNumber_Subtract(m, r, cx)
	a = m.M
	e = fk
	goto f
bd:
	cB = 0 - cA
	goto be
bb:
	fm = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[55])))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cD == 0 {
		goto bj
	}
	fo = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, g, cC)
	a = m.M
	c = fo
bk:
	if c != 0 {
		goto a4
	}
	R = aE
	S = 119
	T = e
	goto i
bj:
	fp = m.Env.PyObject_GetAttr(m, g, cC)
	a = m.M
	c = fp
	goto bk
a5:
	cF = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[56])))
	bx = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[57])))
	fr = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bx, fr)
	a = m.M
	if U == 0 {
		goto bl
	}
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cG {
		u = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cG + 1
	u = U
ah:
	fv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fw = m.G28
	if fv == fw {
		goto bm
	}
	K = 0
	V = u
	cN = b + 68
	cO = -2147483646
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	j = Fn2989(m, V, cN, cO)
	a = m.M
	if K == 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto H
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cQ
	if cQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		goto ai
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cS
	if cS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	bA = 120
	aF = 0
	if j == aF {
		dY = aF
		dZ = bA
		goto ab
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fx = m.G20
	if cT == fx {
		goto bo
	}
	fy = m.G21
	if cT != fy {
		goto bp
	}
bo:
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if cU <= 1073741823 {
		goto bq
	}
	h = j
	aK = 0
	W = 0
I:
	E = aK
	n = 0
br:
	if W != 0 {
		goto bs
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fC = m.G20
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fB != fC {
		goto bt
	}
	if cZ <= E {
		goto l
	}
	fD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(fD+E<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if c0 < 1073741824 {
		c2 = c0
		bE = bC
		goto aj
	}
	bF = bC
ak:
	du = E + 1
	X = bF
bu:
	if n == 0 {
		goto J
	}
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
bv:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = m.G28
	if fY == fZ {
		goto bw
	}
	y = 0
	F = c
	aN = b + 68
	aO = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	G = Fn2989(m, F, aN, aO)
	a = m.M
	if y == 0 {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dC {
		goto L
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dD
	if dD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	if G != 0 {
		goto bx
	}
	aa = 0
	ab = X
am:
	bM = 0
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		ac = bM
		ad = h
		ae = aa
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dJ
	if dJ != 0 {
		ac = bM
		ad = h
		ae = aa
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = bM
	ad = h
	ae = aa
	goto e
bl:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto by
	}
	fs = m.G15
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_GivenExceptionMatches(m, cH, ft)
	a = m.M
	if fu == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	cI = Fn2997(m, bx)
	a = m.M
	if cI == 0 {
		goto ac
	}
	u = cI
	goto ah
bm:
	by = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cJ + 1
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cK + 1
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto an
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	K = bz
	V = by
	cN = b + 64
	cO = 3
	goto bn
ao:
	if 1073741823 < bB {
		h = aH
		aK = aI
		W = aJ
		goto I
	}
	cY = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cY
	if cY != 0 {
		h = aH
		aK = aI
		W = aJ
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = aH
	aK = aI
	W = aJ
	goto I
bp:
	aG = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aG != 0 {
		goto bB
	}
	af = c
	ag = d
	ah = aF
	ai = f
	aj = e
	ak = 0
	al = j
	am = bA
	goto d
bq:
	cV = cU + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cV
	cW = 0
	bB = cV
	aH = j
	aI = cW
	aJ = cW
	goto ao
bB:
	fz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fz)+112))
	if cX == 0 {
		ac = aF
		ad = aG
		ae = j
		goto e
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = fA
	aH = aG
	aI = -1
	aJ = cX
	goto ao
bC:
	aa = G
	ab = X
	goto am
M:
	b0 = c
	b1 = bH
	b2 = e
	b3 = d
	goto X
bD:
	bG = 0
	da = Fn3085(m, L, cq)
	a = m.M
	if bG <= da {
		goto bE
	}
	af = c
	ag = L
	ah = bG
	ai = f
	aj = e
	ak = d
	al = 0
	am = 121
	goto d
bF:
	c9 = 0
	if n != 0 {
		aa = c9
		ab = n
		goto am
	}
	ac = 0
	ad = h
	ae = c9
	goto e
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ap:
	if n == 0 {
		goto N
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	L = m.Env.PyLong_FromSsize_t(m, aD)
	a = m.M
	if L != 0 {
		goto bD
	}
	bH = 121
	goto M
bs:
	c3 = m.T0[W].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if c3 != 0 {
		du = E
		X = c3
		goto bu
	}
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto l
	}
	fE = m.G37
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = Fn3082(m, c4, fF)
	a = m.M
	if fG == 0 {
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
aj:
	*(*int32)(unsafe.Add(a, uint32(bE))) = c2 + 1
	bF = bE
	goto ak
bt:
	if cZ <= E {
		goto l
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h+16+E<<2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c1 {
		bF = bD
		goto ak
	}
	c2 = c1
	bE = bD
	goto aj
bE:
	db = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	if da == 0 {
		goto m
	}
	fH = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[53])))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if de == 0 {
		goto bG
	}
	fJ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, g, dd)
	a = m.M
	s = fJ
bH:
	if s != 0 {
		goto bI
	}
	bH = 122
	goto M
m:
	dj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dj {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dj + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	v = m.Env.PyObject_VectorcallMethod(m, fO, b+64, int32(-2147483645), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dk {
		goto ar
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	if v != 0 {
		goto bK
	}
	bH = 123
	goto M
bG:
	fK = m.Env.PyObject_GetAttr(m, g, dd)
	a = m.M
	s = fK
	goto bH
bI:
	df = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if df <= aL {
		goto as
	}
	if aL <= df>>1 {
		goto as
	}
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dg + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL + 1
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(fL+aL<<2))) = s
bM:
	dh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dh {
		goto m
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = di
	if di != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto m
as:
	fM = m.Env.PyList_Append(m, d, s)
	a = m.M
	if fM != -1 {
		goto bM
	}
	af = c
	ag = s
	ah = bG
	ai = f
	aj = e
	ak = d
	al = 0
	am = 122
	goto d
bK:
	if aD != 1 {
		o = c
		k = f
		p = d
		l = v
		q = e
		goto b
	}
	fP = m.G11
	if i == fP {
		goto at
	}
	fQ = m.G12
	if i == fQ {
		goto at
	}
	fR = m.G5
	if i != fR {
		goto bN
	}
at:
	fS = m.G11
	dn = base.B2i32(i == fS)
bO:
	if dn != 0 {
		goto bP
	}
	o = c
	k = f
	p = d
	l = v
	q = e
	goto b
au:
	bT = c
	bU = d
	bV = v
	bW = f
	bX = e
	bY = 124
	goto G
bN:
	dm = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dm < 0 {
		goto au
	}
	dn = dm
	goto bO
bP:
	fT = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[59])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if dp == 0 {
		goto bQ
	}
	fV = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, g, do)
	a = m.M
	N = fV
bR:
	if N == 0 {
		goto au
	}
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto av
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dr
	if dr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	fX = m.G5
	if N == fX {
		goto bS
	}
	o = c
	k = f
	p = d
	l = v
	q = e
	goto b
bQ:
	fW = m.Env.PyObject_GetAttr(m, g, do)
	a = m.M
	N = fW
	goto bR
bS:
	aM = Fn3086(m, i, f)
	a = m.M
	if aM == 0 {
		bT = c
		bU = d
		bV = v
		bW = f
		bX = e
		bY = 125
		goto G
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ds {
		o = c
		k = aM
		p = d
		l = v
		q = e
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt != 0 {
		o = c
		k = aM
		p = d
		l = v
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = c
	k = aM
	p = d
	l = v
	q = e
	goto b
bw:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dy + 1
bT:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dz + 1
bU:
	bI = 3
	bJ = b + 64
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		y = Z
		F = Y
		aN = bJ
		aO = bI
		goto K
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if dB != 0 {
		y = Z
		F = Y
		aN = bJ
		aO = bI
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = Z
	F = Y
	aN = bJ
	aO = bI
	goto K
bx:
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f0 <= bK {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f1+bK<<2))) = G
	aP = 0
O:
	if aP == 0 {
		E = du
		n = X
		goto br
	}
	goto bC
bV:
	bL = m.Env.PyList_Append(m, d, G)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dG {
		aP = bL
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	if dH != 0 {
		aP = bL
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aP = bL
	goto O
ad:
	bT = o
	bU = p
	bV = l
	bW = k
	bX = q
	bY = 126
	goto G
ae:
	af = o
	ag = t
	ah = l
	ai = k
	aj = q
	ak = p
	al = bN
	am = bO
	goto d
af:
	an = o
	O = t
	ao = l
	H = w
	ap = k
	aq = q
	ar = p
	I = bN
	aT = bO
	goto k
a3:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto ax
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ay
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	as = o
	at = l
	au = k
	av = dQ
	aw = q
	ax = p
	goto D
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, fE, b, fF, bj, bk, b4, fG, fH, J, fI, bl, b5, fJ, bm, b6 int32
	var K, fK, b7, b8, fL, fM, fN, b9, ca, bn, cb, bo, at, U, l, au int32
	var V, fO, fP, c, cc, cd, ce, cf, cg, fQ, fR, fS, fT, ch, ci, cj int32
	var ck, bp, cl, av, fU, W, fV, fW, bq, fX, fY, fZ, f0, cm, r, f1 int32
	var f2, f3, f4, f5, br, cn, co, cp, cq, f6, f7, X, f8, f9, bs, ga int32
	var gb, gc, cr, s, gd, ge, gf, gg, gh, bt, cs, ct, cu, gi, Y, cv int32
	var cw, cx, bu, bv, aw, Z, cy, cz, gj, bw, gk, aa, cA, cB, gl, gm int32
	var gn, cC, t, gp, gq, bx, by, cD, cE, cF, cG, L, ab, cH, cI, cJ int32
	var ax, cK, cL, cM, cN, cO, cP, n, u, gr, bz, B, gs, cQ, bA, cR int32
	var bB, cS, gt, C, k, o, cT, gu, bC, gv, ac, cU, cV, gw, gx, gy int32
	var cW, v, gz, gA, bD, bE, cX, cY, cZ, c0, c1, ad, N, c2, e, c3 int32
	var c4, c5, c6, c7, gB, gC, c8, c9, ay, da, gD, bF, az, db, gE, dc int32
	var bG, dd, de, ae, gF, gG, gH, gI, df, dg, gJ, gK, gL, aA, dh, aB int32
	var di, bH, dj, dk, dl, bI, dm, af, ag, ah, dn, do, i, dp, dq, gM int32
	var gN, aC, x, dr, gO, O, gP, D, gQ, gR, ds, dt, du, dv, dw, dx int32
	var d, p, h, dy, dz, gS, gT, dA, aD, dB, dC, dD, dE, dF, gU, gV int32
	var dG, dH, dI, dJ, aE, gW, dK, dL, dM, dN, dO, bJ, j, aF, E, y int32
	var gX, gY, dP, gZ, bK, dQ, bL, dR, bM, dS, bN, dT, dU, g0, g1, g2 int32
	var dV, dW, dX, dY, dZ, d0, F, d1, d2, d3, g3, g4, d4, d5, d6, d7 int32
	var d8, z, d9, ea, eb, ec, ed, ee, aG, aH, aI, aJ, bO, bP, ef, eg int32
	var g5, g6, g7, g8, g9, aK, eh, ei, G, ej, ek, el, em, en, A, eo int32
	var ai, ep, aj, eq, f, q, er, ha, bQ, hb, ak, es, et, hc, hd, he int32
	var eu, g, hf, hg, hh, hi, ev, hj, ew, bR, ex, bS, bT, ey, ez, bU int32
	var eA, hk, al, eB, bV, bW, eC, hl, eD, bX, P, hm, hn, ho, aL, bY int32
	var eE, bZ, eF, hp, eG, b0, eH, hq, eI, am, b1, hr, aM, eJ, eK, hs int32
	var ht, aN, eL, eM, eN, eO, eP, eQ, aO, aP, eR, eS, eT, eU, aQ, eV int32
	var eW, eX, eY, eZ, e0, e1, Q, e2, e3, e4, e5, e6, w, R, S, T int32
	var e7, e8, e9, fa, fb, fc, fd, aR, aS, aT, aU, aV, aW, aX, aY, fe int32
	var aZ, ff, fg, fh, fi, fj, fk, a0, a1, a2, a3, a4, a5, a6, a7, fl int32
	var fm, a8, a9, ba, bb, bc, H, I, fn, fo, fp, fq, b2, fr, bd, be int32
	var bf, bg, bh, fs, an, ao, ap, aq, ar, ft, fu, fv, fw, fx, fy, fz int32
	var fA, bi, fB, fC, fD, as int32
	var hu int64
	_, _, _, _, _ = fN, gI, gL, g9, ht
	b3 = 0
	fE = m.G0
	b = fE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	fF = m.G1
	hu = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	if l3 == b3 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj <= -1 {
		goto c
	}
	if bj == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 35229
	fK = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fK
	if -1 < l2 {
		goto aV
	}
	b7 = K + 5029
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if -1 < l2 {
		goto aX
	}
	b8 = K + 18628
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	fL = m.G13
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, K+88888, b)
	a = m.M
c:
	fD = m.G1
	Fn3895(m, fD+35222, 812, fD+820)
	a = m.M
	as = 0
h:
	m.G0 = b + 96
	return as
Y:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
	if au == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 2
Z:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = m.Env.PyObject_VectorcallMethod(m, fP, b+80, int32(-2147483647), V)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if c != 0 {
		goto aZ
	}
	ce = 0
	bd = l
	be = ce
	bf = V
	bg = 822
	bh = ce
t:
	fs = m.G1
	Fn3895(m, fs+35222, bg, fs+820)
	a = m.M
	an = 0
	ao = bd
	ap = be
	aq = bf
	ar = bh
a0:
	if ar == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
u:
	if ap == 0 {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fv {
		goto v
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fw
	if fw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if aq == 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fx {
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fy
	if fy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
w:
	if ao == 0 {
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto x
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		as = an
		goto h
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fB {
		as = an
		goto h
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fC
	if fC != 0 {
		as = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	as = an
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	l = U
	goto Y
y:
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
	U = at
	goto i
a1:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741824 <= cb {
		U = bn
		goto i
	}
	bo = cb
	at = bn
	goto y
a2:
	if J == 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b9 {
		goto c
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ca
	if ca != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto c
W:
	switch l2 {
	case 0:
		goto a3
	case 1:
		goto a1
	default:
		goto aU
	}
X:
	fG = m.G1
	fH = Fn3974(m, l3, l1+l2<<2, b+80, b+76, l2, bj, fG+35229)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fH < 0 {
		goto a2
	}
	if J != 0 {
		l = J
		goto Y
	}
	fI = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[62])))
	b5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if b5 < 1073741824 {
		bo = b5
		at = bl
		goto y
	}
	U = bl
	goto i
aT:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b4 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto X
a3:
	fJ = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[62])))
	b6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if b6 < 1073741824 {
		bo = b6
		at = bm
		goto y
	}
	U = bm
	goto i
aV:
	b7 = K + 4318
	goto aW
aX:
	b8 = K + 89434
	goto aY
aZ:
	cf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cf {
		goto ab
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	fQ = m.G11
	if c == fQ {
		goto ac
	}
	fR = m.G12
	if c == fR {
		goto ac
	}
	fS = m.G5
	if c != fS {
		goto a5
	}
ac:
	fT = m.G11
	ck = base.B2i32(c == fT)
a6:
	if ck == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		av = bp
		goto a7
	}
	cl = bp + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	av = cl
a7:
	fU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[63])))
	fV = m.G5
	if W != fV {
		goto a8
	}
	fW = m.G5
	if c != fW {
		goto k
	}
	Z = av
z:
	if 1073741823 < Z {
		goto j
	}
	cy = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cy
	if cy != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	cz = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[64])))
	bw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[65])))
	gk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bw, gk)
	a = m.M
	if aa == 0 {
		goto a9
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cA {
		t = aa
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA + 1
	t = aa
ad:
	gp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gq = m.G28
	if gp == gq {
		goto ba
	}
	L = 0
	ab = t
	cH = b + 84
	cI = -2147483648
bb:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	ax = Fn3901(m, ab, cH, cI)
	a = m.M
	if L == cJ {
		goto A
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto A
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	if ax != 0 {
		goto bc
	}
	b2 = 0
af:
	fr = 0
	bd = c
	be = fr
	bf = b2
	bg = 824
	bh = fr
	goto t
a5:
	ch = 0
	ci = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ch <= ci {
		ck = ci
		goto a6
	}
	cj = 0
	bd = c
	be = ch
	bf = cj
	bg = 823
	bh = cj
	goto t
l:
	if I == 0 {
		goto B
	}
	fn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fn {
		goto B
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fo
	if fo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	if H == 0 {
		goto C
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto C
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fq
	if fq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	bd = a8
	be = a9
	bf = ba
	bg = bb
	bh = bc
	goto t
ag:
	fl = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fl {
		a8 = a0
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		H = a6
		I = a7
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fm
	if fm != 0 {
		a8 = a0
		a9 = a2
		ba = a3
		bb = a4
		bc = a5
		H = a6
		I = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a8 = a0
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	H = a6
	I = a7
	goto l
m:
	u = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(u)+92))
	bz = gr
bd:
	B = *(*int32)(unsafe.Add(a, uint32(bz)))
	if B == 0 {
		goto be
	}
	gs = m.G5
	if B != gs {
		goto bf
	}
be:
	cQ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if cQ != 0 {
		bz = cQ
		goto bd
	}
	bA = 0
	C = bA
	k = bA
	o = bA
bg:
	cT = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[64])))
	bC = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[66])))
	gv = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bC, gv)
	a = m.M
	if ac == 0 {
		goto bh
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		v = ac
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cU + 1
	v = ac
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gA = m.G28
	if gz == gA {
		goto bi
	}
	c1 = -2147483647
	ad = v
	N = 0
	c2 = b + 84
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	e = Fn3901(m, ad, c2, c1)
	a = m.M
	if N == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ai:
	if e == 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = m.G21
	if c7 == gB {
		goto bk
	}
	gC = m.G20
	if c7 != gC {
		goto bl
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c8 != 3 {
		ae = c8
		goto aj
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < da {
		bF = c9
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = da + 1
	gD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = gD
bm:
	az = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		dc = bF
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
	gE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dc = gE
bn:
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dd <= 1073741823 {
		dk = dd
		dl = az
		bI = bG
		dm = ay
		goto ak
	}
	af = az
	ag = bG
	ah = ay
al:
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dn {
		d = af
		p = ag
		h = ah
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = do
	if do == 0 {
		du = e
		dv = af
		dw = ag
		dx = ah
		goto am
	}
	d = af
	p = ag
	h = ah
n:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dy + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	dz = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	dA = 0
	aD = m.Env.PyObject_VectorcallMethod(m, gT, b+80, int32(-2147483645), dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	if aD != 0 {
		goto bp
	}
	aG = 0
	aH = n
	aI = 830
E:
	aR = aH
	aS = aG
	aT = d
	aU = p
	aV = aI
	aW = h
	aX = 0
	aY = dA
ao:
	fe = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = C
	if aZ == 0 {
		goto F
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ff {
		goto F
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fg
	if fg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto H
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if aS == 0 {
		a8 = aR
		a9 = aT
		ba = aU
		bb = aV
		bc = aW
		H = aX
		I = aY
		goto l
	}
	a0 = aR
	a1 = aS
	a2 = aT
	a3 = aU
	a4 = aV
	a5 = aW
	a6 = aX
	a7 = aY
	goto ag
I:
	aw = 0
	a0 = c
	a1 = c
	a2 = aw
	a3 = aw
	a4 = bu
	a5 = bv
	a6 = aw
	a7 = aw
	goto ag
ap:
	bu = cx
	bv = 0
	goto I
aq:
	if cq == 0 {
		goto bq
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = f6
	goto z
k:
	cm = 823
	r = m.Env.PyObject_RichCompare(m, c, W, int32(2))
	a = m.M
	if r == 0 {
		cx = cm
		goto ap
	}
	f1 = m.G11
	if r == f1 {
		goto ar
	}
	f2 = m.G12
	if r == f2 {
		goto ar
	}
	f3 = m.G5
	if r != f3 {
		goto br
	}
ar:
	f4 = m.G11
	br = base.B2i32(r == f4)
bs:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cn {
		goto as
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = co
	if co != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	cp = 0
	if br < cp {
		bu = cm
		bv = cp
		goto I
	}
	cq = br
	goto aq
a8:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G27
	if bq == fX {
		goto k
	}
	fY = m.G26
	if bq != fY {
		goto bt
	}
	if c == W {
		Z = av
		goto z
	}
	goto k
bt:
	fZ = m.G10
	if bq != fZ {
		goto k
	}
	if c == W {
		Z = av
		goto z
	}
	f0 = m.Env.PyUnicode_Equal(m, c, W)
	a = m.M
	cq = base.B2i32(f0 != 0)
	goto aq
br:
	f5 = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	br = f5
	goto bs
bq:
	f7 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[69])))
	f8 = m.G5
	if X != f8 {
		goto bu
	}
	f9 = m.G5
	if c != f9 {
		goto o
	}
	Y = 1
p:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto at
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	if cw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	if Y != 0 {
		goto j
	}
	n = c
	goto m
bv:
	gi = m.Env.PyUnicode_Equal(m, c, X)
	a = m.M
	Y = base.B2i32(gi != 0)
	goto p
o:
	cr = 823
	s = m.Env.PyObject_RichCompare(m, c, X, int32(2))
	a = m.M
	if s == 0 {
		cx = cr
		goto ap
	}
	gd = m.G11
	if s == gd {
		goto au
	}
	ge = m.G12
	if s == ge {
		goto au
	}
	gf = m.G5
	if s != gf {
		goto bw
	}
au:
	gg = m.G11
	bt = base.B2i32(s == gg)
bx:
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cs {
		goto av
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ct
	if ct != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	cu = 0
	if bt < cu {
		bu = cr
		bv = cu
		goto I
	}
	Y = bt
	goto p
bu:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G27
	if bs == ga {
		goto o
	}
	gb = m.G26
	if bs != gb {
		goto by
	}
	if c != X {
		goto o
	}
	Y = 1
	goto p
by:
	gc = m.G10
	if bs != gc {
		goto o
	}
	if c != X {
		goto bv
	}
	Y = 1
	goto p
bw:
	gh = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bt = gh
	goto bx
a9:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bz
	}
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cB, gm)
	a = m.M
	if gn == 0 {
		b2 = V
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cC = Fn3919(m, bw)
	a = m.M
	if cC == 0 {
		b2 = V
		goto af
	}
	t = cC
	goto ad
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cD + 1
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cE + 1
bB:
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cF {
		goto aw
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cG
	if cG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	L = by
	ab = bx
	cH = b + 80
	cI = 1
	goto bb
bc:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		n = ax
		goto m
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		n = ax
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = ax
	goto m
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cR + 1
bC:
	bB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cS {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cS + 1
bD:
	gt = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	k = bB
	o = gt
	goto bg
ax:
	fd = 0
	aR = n
	aS = e8
	aT = fd
	aU = e9
	aV = fa
	aW = fd
	aX = fb
	aY = fc
	goto ao
ay:
	e8 = f
	e9 = 0
	fa = 827
	fb = A
	fc = q
	goto ax
b:
	e7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e7 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = e7 + 1
bE:
	an = w
	ao = w
	ap = R
	aq = S
	ar = T
	goto a0
az:
	e6 = 0
	w = n
	R = e6
	S = eZ
	T = e6
	goto b
aA:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	w = e2
	R = e3
	S = e4
	T = e5
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = 0
	if A != 0 {
		goto bF
	}
	eo = 0
	f = eo
	q = eo
J:
	er = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[64])))
	bQ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[70])))
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, ha, bQ, hb)
	a = m.M
	if ak == 0 {
		goto bG
	}
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < es {
		g = ak
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = es + 1
	g = ak
aB:
	if f == g {
		aM = 1
		goto K
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+84))
	if -1 < hg {
		goto L
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if hh&64 == 0 {
		goto L
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hi)+84))
	if -1 < ev {
		goto aC
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hj&64 == 0 {
		goto aC
	}
	ew = 1
	if f == g {
		al = ew
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bR == 0 {
		goto bH
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if 1 <= ex {
		goto bI
	}
	eB = 0
bJ:
	aM = eB
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto aD
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	if A == 0 {
		goto aE
	}
	hs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hs == q {
		goto aE
	}
	ht = m.Env.PyException_SetTraceback(m, A, q)
	a = m.M
aE:
	aN = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = A
	if aN == 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto N
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eO
	if eO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if q == 0 {
		goto O
	}
	eP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eP {
		goto O
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eQ
	if eQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if aM != 0 {
		goto bK
	}
	aO = 0
	e8 = aO
	e9 = aO
	fa = 826
	fb = aO
	fc = aO
	goto ax
bh:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bL
	}
	gw = m.G15
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cV, gx)
	a = m.M
	if gy == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cW = Fn3919(m, bC)
	a = m.M
	if cW == 0 {
		goto a
	}
	v = cW
	goto ah
bi:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cX + 1
bM:
	cY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cY {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cY + 1
bN:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto aF
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	c1 = 2
	ad = bD
	N = bE
	c2 = b + 80
	goto bj
aG:
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	goto a
q:
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < el {
		goto a
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = em
	if em != 0 {
		goto a
	}
	en = e
	goto aG
r:
	if G == 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto a
	}
	en = G
	goto aG
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		G = aK
		goto r
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		G = aK
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	G = aK
	goto r
P:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	g5 = Fn3998(m)
	a = m.M
	if g5 != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	g6 = m.G1
	g7 = m.G38
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+37992, b+64)
	a = m.M
bO:
	if x == 0 {
		G = aJ
		goto r
	}
	aK = aJ
	goto aH
Q:
	E = bJ
	y = n
bP:
	if aF != 0 {
		goto bQ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gY = m.G20
	dP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gX != gY {
		goto bR
	}
	if dP <= E {
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(gZ+E<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dQ < 1073741824 {
		bM = bK
		dS = dQ
		goto aJ
	}
	bN = bK
aK:
	d0 = E + 1
	F = bN
bS:
	d1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d1 {
		goto aL
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d2
	if d2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	d3 = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[71])))
	d4 = m.Env.PySequence_Contains(m, F, g4)
	a = m.M
	if d4 < d3 {
		goto bT
	}
	if d4 == 1 {
		goto bU
	}
	E = d0
	y = F
	goto bP
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dL {
		goto aM
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dM
	if dM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aM:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto aN
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aN:
	aK = O
	goto aH
am:
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	d = dv
	p = dw
	h = dx
	goto n
bl:
	i = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if i == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto aO
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(gN)+112))
	x = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if x != 0 {
		goto bW
	}
	dr = 0
	aJ = dr
	bO = gM + 18628
	bP = dr
	goto P
ak:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dk + 1
	af = dl
	ag = bI
	ah = dm
	goto al
bX:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dh + 1
bY:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	di = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < di {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = di + 1
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dj {
		af = aB
		ag = bH
		ah = aA
		goto al
	}
	dk = dj
	dl = aB
	bI = bH
	dm = aA
	goto ak
aj:
	if ae < 4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	gF = m.G1
	gG = m.G38
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, gF+88972, b+32)
	a = m.M
	goto q
bk:
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if de == 3 {
		goto bX
	}
	ae = de
	goto aj
b0:
	if ae < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	df = m.G1
	if ae == 1 {
		goto b1
	}
	dg = 18628
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df + dg
	gJ = m.G38
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_Format(m, gK, df+37992, b+48)
	a = m.M
	goto q
b1:
	dg = 89434
	goto b2
bW:
	gO = m.G1
	O = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if O == 0 {
		aJ = 0
		bO = gO + 89434
		bP = 1
		goto P
	}
	gP = m.G1
	D = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if D == 0 {
		aJ = O
		bO = gP + 18628
		bP = 2
		goto P
	}
	gQ = m.T0[aC].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	gR = Fn3997(m, gQ, 3)
	a = m.M
	if gR < 0 {
		goto bV
	}
	ds = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ds {
		d = O
		p = D
		h = x
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dt
	if dt != 0 {
		d = O
		p = D
		h = x
		goto n
	}
	du = i
	dv = O
	dw = D
	dx = x
	goto am
bp:
	dD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dD {
		goto aP
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dE
	if dE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aP:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = m.G20
	if dF == gU {
		goto b3
	}
	gV = m.G21
	if dF != gV {
		goto b4
	}
b3:
	dG = 0
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		bJ = dG
		j = d
		aF = dG
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
	dI = 0
	bJ = dI
	j = d
	aF = dI
	goto Q
b4:
	dJ = 831
	aE = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aE == 0 {
		aG = 0
		aH = n
		aI = dJ
		goto E
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	if dK != 0 {
		bJ = -1
		j = aE
		aF = dK
		goto Q
	}
	aG = aE
	aH = n
	aI = dJ
	goto E
e:
	if k == 0 {
		goto R
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if C == 0 {
		goto S
	}
	eb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eb {
		goto S
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if o == 0 {
		w = z
		R = d
		S = p
		T = h
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ed {
		w = z
		R = d
		S = p
		T = h
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ee
	if ee == 0 {
		e2 = z
		e3 = d
		e4 = p
		e5 = h
		goto aA
	}
	w = z
	R = d
	S = p
	T = h
	goto b
aQ:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	z = d7
	goto e
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		z = F
		goto e
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		z = F
		goto e
	}
	d7 = F
	d8 = j
	goto aQ
bT:
	aR = F
	aS = j
	aT = d
	aU = p
	aV = 832
	aW = h
	aX = d3
	aY = 0
	goto ao
s:
	dV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dV {
		goto aR
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dW
	if dW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dX + 1
b5:
	dY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dY {
		z = h
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dZ
	if dZ == 0 {
		d7 = h
		d8 = y
		goto aQ
	}
	z = h
	goto e
bQ:
	dT = m.T0[aF].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if dT != 0 {
		d0 = E
		F = dT
		goto bS
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto s
	}
	g0 = m.G37
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn3971(m, dU, g1)
	a = m.M
	if g2 != 0 {
		goto b6
	}
	aG = j
	aH = y
	aI = 831
	goto E
aJ:
	*(*int32)(unsafe.Add(a, uint32(bM))) = dS + 1
	bN = bM
	goto aK
bR:
	if dP <= E {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j+16+E<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dR {
		bN = bL
		goto aK
	}
	bM = bL
	dS = dR
	goto aJ
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ep {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ep + 1
b7:
	aj = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aj == 0 {
		f = ai
		q = 0
		goto J
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eq {
		f = ai
		q = aj
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq + 1
	f = ai
	q = aj
	goto J
bG:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto b8
	}
	hc = m.G15
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_GivenExceptionMatches(m, et, hd)
	a = m.M
	if he == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	eu = Fn3919(m, bQ)
	a = m.M
	if eu == 0 {
		goto ay
	}
	g = eu
	goto aB
L:
	hr = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	aM = hr
	goto K
aC:
	if ev&67108864 == 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bV {
		goto b9
	}
	b1 = 0
aS:
	aM = b1
	goto K
d:
	eB = al
	goto bJ
bH:
	bU = f
ca:
	if bU == 0 {
		goto cb
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bU)+128))
	if eA != g {
		bU = eA
		goto ca
	}
	al = ew
	goto d
bI:
	bS = bR + 16
	bT = ex + -1
cc:
	ey = *(*int32)(unsafe.Add(a, uint32(bS)))
	ez = base.B2i32(ey == g)
	if ey == g {
		al = ez
		goto d
	}
	if bT != 0 {
		bS = bS + 4
		bT = bT + -1
		goto cc
	}
	al = ez
	goto d
cb:
	hk = m.G18
	al = base.B2i32(g == hk)
	goto d
b9:
	bW = g + 16
	eC = bV
cd:
	hl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if f == hl {
		goto ce
	}
	eD = eC + -1
	if eD != 0 {
		bW = bW + 4
		eC = eD
		goto cd
	}
	bX = 0
cf:
	P = *(*int32)(unsafe.Add(a, uint32(g+16+bX<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if -1 < hn {
		goto f
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if ho&64 == 0 {
		goto f
	}
	aL = 1
	if f == P {
		am = aL
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bY == 0 {
		goto cg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if eE < 1 {
		goto f
	}
	bZ = bY + 16
	eF = eE
ch:
	hp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if hp == P {
		am = aL
		goto g
	}
	eG = eF + -1
	if eG == 0 {
		goto f
	}
	bZ = bZ + 4
	eF = eG
	goto ch
ce:
	b1 = 1
	goto aS
g:
	b1 = am
	goto aS
ci:
	am = 0
	goto g
f:
	eI = bX + 1
	if eI != bV {
		bX = eI
		goto cf
	}
	goto ci
cg:
	b0 = f
cj:
	if b0 == 0 {
		goto ck
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	if eH != P {
		b0 = eH
		goto cj
	}
	am = aL
	goto g
ck:
	hq = m.G18
	if P == hq {
		am = aL
		goto g
	}
	goto f
bK:
	aP = *(*int32)(unsafe.Add(a, uint32(u)+88))
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = eR
	if aP == eR {
		goto T
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eS {
		goto T
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eT
	if eT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	eU = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = C
	if aQ == 0 {
		goto U
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
U:
	if k == 0 {
		goto V
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eZ = 0
	if o == eZ {
		goto az
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e0 {
		goto az
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e1
	Q = 0
	if e1 != 0 {
		w = n
		R = Q
		S = Q
		T = Q
		goto b
	}
	e2 = n
	e3 = Q
	e4 = Q
	e5 = Q
	goto aA
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ei, b, c, ej, ek, bk, aJ, el, em, en, eo, bl, aK, ep, bm int32
	var eq, er, D, bn, bo, es, bp, bq, et, eu, aL, E, ev, br, aM, bs int32
	var aN, bt, ew, j, k, l, bu, ex, aO, ey, ae, bv, bw, ez, eA, eB int32
	var aP, F, eC, bx, eD, by, eE, eF, d, bz, bA, bB, bC, eG, aQ, eH int32
	var af, bD, bE, eI, eJ, eK, bF, aR, aS, aT, aU, bG, bH, G, eL, bI int32
	var eM, bJ, eN, eO, H, bK, bL, eP, bM, aV, eQ, bN, eR, eS, I, eT int32
	var eU, R, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, eV, ao int32
	var b0, b1, aW, S, T, U, b2, b3, b4, b5, b6, b7, b8, b9, ca, eW int32
	var aX, eX, ag, cb, cc, eY, eZ, e0, aY, J, e1, cd, e2, ce, e3, e4 int32
	var q, cf, cg, e5, ch, aZ, e6, ci, e7, e8, ap, cj, e9, fa, aq, a0 int32
	var ck, cl, cm, cn, co, ah, cp, cq, fb, ar, cr, cs, a1, ct, cu, cv int32
	var cw, cx, v, fc, fd, fe, ff, cy, cz, cA, cB, cC, cD, fg, a2, fh int32
	var ai, cE, cF, fi, fj, fk, a3, K, fl, cG, fm, cH, fn, fo, r, cI int32
	var cJ, fp, cK, a4, fq, cL, fr, fs, L, ft, fu, as, a5, cM, cN, cO int32
	var cP, cQ, aj, V, cR, s, cS, cT, cU, cV, cW, cX, cY, cZ, c0, fv int32
	var fw, fx, fy, a6, c1, c2, c3, c4, c5, fz, c6, a7, fA, c7, fB, fC int32
	var e, a8, c8, c9, a9, fD, da, db, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, at, fP, ba, au, dc, t, dd, fQ, fR, fS, de, W, df int32
	var dg, av, fT, fU, X, dh, di, aw, bb, dj, dk, dl, dm, fV, A, B int32
	var dn, Y, do, dp, Z, aa, ab, dq, N, ax, O, P, ay, dr, ds, dt int32
	var az, du, dv, dw, dx, dy, dz, fW, aA, ac, Q, C, fX, dA, fY, fZ int32
	var f0, f1, f2, bc, dB, dC, bd, f3, dD, be, dE, f4, f5, bf, bg, dF int32
	var bh, f6, dG, f7, f8, f, aB, bi, f9, dH, dI, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, aC, gl, bj, aD, dJ, u, dK, gm, gn, gp int32
	var dL, ak, dM, dN, dO, gq, gr, al, dP, dQ, am, dR, dS, aE, n, o int32
	var p, dT, aF, dU, dV, dW, dX, dY, dZ, w, x, y, an, aG, d0, d1 int32
	var d2, d3, d4, d5, g, z, h, i, aH, d6, d7, aI, d8, d9, ea, eb int32
	var ec, ed, ee, ef, gs, eg, gt, eh int32
	ad = 0
	ei = m.G0
	b = ei - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ej {
	case 0:
		goto as
	case 1:
		goto at
	default:
		eh = ad
	}
au:
	m.G0 = b + 48
	return eh
F:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eh = gt
	goto au
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6691(m, l0)
	a = m.M
	goto F
a:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d6 {
		goto j
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d7
	if d7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d8 {
		goto k
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d9
	if d9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto l
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ec {
		goto m
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ed
	if ed != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ee {
		goto n
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ef
	if ef != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gs == 0 {
		goto d
	}
	eg = m.G1
	Fn6802(m)
	a = m.M
	Fn6677(m, eg+40133, z, eg+1615)
	a = m.M
	goto d
G:
	d5 = 0
	g = d3
	z = d4
	h = d5
	i = d5
	goto a
H:
	d3 = 0
	d4 = d2
	goto G
e:
	an = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG == an {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		g = an
		z = w
		h = x
		i = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = an
	z = w
	h = x
	i = y
	goto a
g:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay == 0 {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
o:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dt
	az = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if az == dt {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < du {
		goto p
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dv
	if dv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
p:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dw
	if N == dw {
		goto q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dx {
		goto q
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dy
	if dy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fW = m.G62
	aA = 205
	ac = 0
	if dz != 0 {
		goto av
	}
	n = aA
	o = 0
	p = ac
c:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = ax
	if aF == 0 {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dU {
		goto r
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dV
	if dV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
r:
	if O == 0 {
		goto s
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dW {
		goto s
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dX
	if dX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if P == 0 {
		w = n
		x = o
		y = p
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dY {
		w = n
		x = o
		y = p
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	if dZ != 0 {
		w = n
		x = o
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	w = n
	x = o
	y = p
	goto e
f:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dq
	N = dq
	ax = Z
	O = aa
	P = ab
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		N = Y
		ax = j
		O = k
		P = l
		goto g
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		N = Y
		ax = j
		O = k
		P = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = Y
	ax = j
	O = k
	P = l
	goto g
I:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dn
	d3 = dn
	d4 = 208
	goto G
t:
	d2 = 208
	goto H
b:
	w = A
	x = B
	y = 0
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	if T == b2 {
		goto v
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto v
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	if S == 0 {
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto w
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	if U == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	ca = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[72])))
	aX = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[73])))
	eX = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aX, eX)
	a = m.M
	if ag == b9 {
		goto aw
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	J = ag
ay:
	e1 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[74])))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if ce == 0 {
		goto az
	}
	e3 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, J, cd)
	a = m.M
	q = e3
aA:
	if q != 0 {
		goto aB
	}
	A = 208
	B = 0
	goto b
J:
	eL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[73])))
	eM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if bJ == 0 {
		goto aC
	}
	eN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, G, bI)
	a = m.M
	H = eN
aD:
	if H != 0 {
		goto aE
	}
	Y = 0
	goto h
at:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	if l2 == bG {
		Z = aS
		aa = aT
		ab = aU
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bH {
		aW = l2
		S = aS
		T = aT
		U = aU
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bH + 1
	aW = l2
	S = aS
	T = aT
	U = aU
	goto u
as:
	ek = m.G5
	if l2 == ek {
		goto aF
	}
	bk = 195
	aJ = 0
	if l2 == aJ {
		A = bk
		B = aJ
		goto b
	}
	el = m.G1
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	m.Env.PyErr_SetString(m, en, el+48817)
	a = m.M
	A = bk
	B = aJ
	goto b
aF:
	eo = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[75])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bm == 0 {
		goto aG
	}
	eq = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aK, bl)
	a = m.M
	D = eq
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if D != 0 {
		goto aI
	}
	d2 = 201
	goto H
aG:
	er = m.Env.PyObject_GetAttr(m, aK, bl)
	a = m.M
	D = er
	goto aH
aI:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto K
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	es = m.G5
	if D != es {
		goto aJ
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		goto d
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = bq + 1
	goto d
aJ:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aL = eu
aK:
	E = *(*int32)(unsafe.Add(a, uint32(aL)))
	if E == 0 {
		goto aL
	}
	ev = m.G5
	if E != ev {
		goto aM
	}
aL:
	br = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if br != 0 {
		aL = br
		goto aK
	}
	aM = 0
	j = aM
	k = aM
	l = aM
aN:
	bu = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[72])))
	aO = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[76])))
	ey = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, ex, aO, ey)
	a = m.M
	if ae == 0 {
		goto aO
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bv {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bv + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	F = ae
aQ:
	eC = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[77])))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if by == 0 {
		goto aR
	}
	eE = m.T0[by].(func(*base.Module, int32, int32) int32)(m, F, bx)
	a = m.M
	d = eE
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	if d == 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aT:
	bC = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[72])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[78])))
	eH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eG, aQ, eH)
	a = m.M
	if af == 0 {
		goto aU
	}
	bD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bD {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bD + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	G = af
	goto J
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bs + 1
aW:
	aN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bt + 1
aX:
	ew = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	j = E
	k = aN
	l = ew
	goto aN
aO:
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		goto M
	}
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_GivenExceptionMatches(m, bw, eA)
	a = m.M
	if eB != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	Z = j
	aa = k
	ab = l
	goto f
M:
	aP = Fn6680(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	if aP == 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	F = aP
	goto aQ
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aR:
	eF = m.Env.PyObject_GetAttr(m, F, bx)
	a = m.M
	d = eF
	goto aS
aU:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto N
	}
	eI = m.G15
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_GivenExceptionMatches(m, bE, eJ)
	a = m.M
	if eK != 0 {
		goto aZ
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	Y = bF
	goto h
N:
	aR = Fn6680(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	if aR != 0 {
		G = aR
		goto J
	}
	Y = 0
	goto h
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aC:
	eO = m.Env.PyObject_GetAttr(m, G, bI)
	a = m.M
	H = eO
	goto aD
aE:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		goto O
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bL
	if bL != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	eP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[75])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bN == 0 {
		goto a0
	}
	eR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, aV, bM)
	a = m.M
	I = eR
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if I == 0 {
		Y = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	R = m.Env.PyObject_VectorcallMethod(m, eU, b+20, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bW
	if R == bW {
		Z = j
		aa = k
		ab = l
		goto f
	}
	bX = Fn6801(m, l0, R, b+44)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto T
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
T:
	if bX == 1 {
		goto a2
	}
	if bX != 0 {
		Z = j
		aa = k
		ab = l
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aW = eV
	S = j
	T = k
	U = l
	goto u
a0:
	eS = m.Env.PyObject_GetAttr(m, aV, bM)
	a = m.M
	I = eS
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ao == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b0 {
		goto y
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1
	if b1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto F
aw:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a3
	}
	eY = m.G15
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, cc, eZ)
	a = m.M
	if e0 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	aY = Fn6680(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	if aY == 0 {
		goto t
	}
	J = aY
	goto ay
az:
	e4 = m.Env.PyObject_GetAttr(m, J, cd)
	a = m.M
	q = e4
	goto aA
aB:
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cf {
		goto U
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cg
	if cg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
U:
	e5 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[80])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if ci == 0 {
		goto a4
	}
	e7 = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, aZ, ch)
	a = m.M
	ap = e7
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	if ap != 0 {
		goto a6
	}
	cj = 0
	g = q
	z = 208
	h = cj
	i = cj
	goto a
a4:
	e8 = m.Env.PyObject_GetAttr(m, aZ, ch)
	a = m.M
	ap = e8
	goto a5
a6:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fa = m.G28
	if e9 == fa {
		goto a7
	}
	co = 0
	ah = q
	cp = b + 24
	cq = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = co
	fb = Fn6683(m, ah, cp, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cv {
		goto W
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	if cw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
W:
	cx = 208
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto X
	}
	fc = m.G11
	if v == fc {
		goto Y
	}
	fd = m.G12
	if v == fd {
		goto Y
	}
	fe = m.G5
	if v != fe {
		goto a9
	}
Y:
	ff = m.G11
	cA = base.B2i32(v == ff)
ba:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto Z
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if cA != 0 {
		goto aa
	}
	cD = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[72])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[73])))
	fh = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fg, a2, fh)
	a = m.M
	if ai == 0 {
		goto bb
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	K = ai
bd:
	fl = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[81])))
	fm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cH == 0 {
		goto be
	}
	fn = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, K, cG)
	a = m.M
	r = fn
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	if r == 0 {
		goto X
	}
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cI {
		goto ab
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cJ
	if cJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ab:
	fp = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[80])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cL == 0 {
		goto bg
	}
	fr = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, a4, cK)
	a = m.M
	L = fr
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto t
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fu = m.G28
	if ft == fu {
		goto bi
	}
	cQ = b + 24
	aj = r
	V = 0
	cR = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	s = Fn6683(m, aj, cQ, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if V == 0 {
		goto A
	}
	cS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cS {
		goto A
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cT
	if cT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
A:
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cX {
		goto ad
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cY
	if cY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ad:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	c0 = 208
	if s == cZ {
		A = c0
		B = cW
		goto b
	}
	fv = m.G11
	if s == fv {
		goto ae
	}
	fw = m.G12
	if s == fw {
		goto ae
	}
	fx = m.G5
	if s != fx {
		goto bk
	}
ae:
	fy = m.G11
	c2 = base.B2i32(s == fy)
bl:
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if c2 != 0 {
		goto aa
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	fz = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[75])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if c7 == c5 {
		goto bm
	}
	fB = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, a7, c6)
	a = m.M
	e = fB
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a8 = 209
	c8 = 0
	if e != 0 {
		goto bo
	}
	c9 = 0
	g = c9
	z = a8
	h = c9
	i = c8
	goto a
a7:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ck + 1
bp:
	cl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cl {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cl + 1
bq:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	co = aq
	ah = a0
	cp = b + 20
	cq = 2
	goto a8
X:
	A = cx
	B = 0
	goto b
a9:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cz < cy {
		A = cx
		B = cy
		goto b
	}
	cA = cz
	goto ba
aa:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		goto d
	}
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(fV))) = dm + 1
	goto d
bb:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto br
	}
	fi = m.G15
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_GivenExceptionMatches(m, cF, fj)
	a = m.M
	if fk == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	a3 = Fn6680(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		goto t
	}
	K = a3
	goto bd
be:
	fo = m.Env.PyObject_GetAttr(m, K, cG)
	a = m.M
	r = fo
	goto bf
bg:
	fs = m.Env.PyObject_GetAttr(m, a4, cK)
	a = m.M
	L = fs
	goto bh
bi:
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cM + 1
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cN {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cN + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cO {
		goto ah
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	if cP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	cQ = b + 20
	aj = as
	V = a5
	cR = 2
	goto bj
bk:
	a6 = 0
	c1 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c1 < a6 {
		w = c0
		x = a6
		y = a6
		goto e
	}
	c2 = c1
	goto bl
bm:
	fC = m.Env.PyObject_GetAttr(m, a7, c6)
	a = m.M
	e = fC
	goto bn
bo:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fD = m.G10
	if a9 != fD {
		goto bu
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if da <= 1073741823 {
		goto bv
	}
	t = e
B:
	dd = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	fS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	de = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = Fn6793(m, b+20, 3, fS+39, de<<25>>31+int32(uint32(de)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W != 0 {
		goto bw
	}
	g = t
	z = a8
	h = 0
	i = c8
	goto a
ai:
	if 1073741823 < ba {
		t = au
		goto B
	}
	dc = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dc
	if dc != 0 {
		t = au
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = au
	goto B
bu:
	fE = m.G26
	if a9 != fE {
		goto bx
	}
	fF = m.G26
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+44))
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	at = fH
aj:
	if at != 0 {
		goto by
	}
	A = 209
	B = 0
	goto b
bv:
	db = da + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	ba = db
	au = e
	goto ai
bx:
	fI = m.G27
	if a9 == fI {
		fJ = m.G27
		fK = *(*int32)(unsafe.Add(a, uint32(fJ)+44))
		fL = m.T0[fK].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		at = fL
		goto aj
	}
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[84])))
	fO = m.Env.PyObject_Format(m, e, fN)
	a = m.M
	at = fO
	goto aj
by:
	fP = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = fP
	au = at
	goto ai
bw:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	fT = m.G6
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	X = Fn6683(m, fU, b+16, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Fn6657(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto al
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	if X == aw {
		g = av
		z = a8
		h = aw
		i = aw
		goto a
	}
	bb = 0
	Fn6713(m, X, bb, bb)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	A = 209
	B = bb
	goto b
av:
	Q = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	C = *(*int32)(unsafe.Add(a, uint32(fW)))
	if Q == C {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if dA&67108864 == 0 {
		goto bz
	}
	fY = Fn6809(m, Q, C)
	a = m.M
	bf = fY
an:
	if bf == 0 {
		n = aA
		o = 0
		p = ac
		goto c
	}
C:
	bg = m.G1
	Fn6677(m, bg+40099, 205, bg+1615)
	a = m.M
	Fn6804(m, l1, b+40, b+32, b+36)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[75])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dG == 0 {
		goto bA
	}
	f7 = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bh, dF)
	a = m.M
	f = f7
bB:
	aB = 207
	if f != 0 {
		goto bC
	}
	n = aB
	o = 0
	p = ac
	goto c
bz:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto i
	}
	if -1 < dA {
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if f1&1073741824 == 0 {
		goto i
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if f2&64 == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if bc == 0 {
		goto bD
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if 1 <= dB {
		goto bE
	}
	n = aA
	o = 0
	p = ac
	goto c
i:
	f5 = m.Env.PyErr_GivenExceptionMatches(m, Q, C)
	a = m.M
	bf = f5
	goto an
bD:
	be = Q
bF:
	if be == 0 {
		goto bG
	}
	dE = *(*int32)(unsafe.Add(a, uint32(be)+128))
	if dE == C {
		goto C
	}
	be = dE
	goto bF
bE:
	dC = dB
	bd = bc + 16
bH:
	f3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if f3 == C {
		goto C
	}
	dD = dC + -1
	if dD != 0 {
		dC = dD
		bd = bd + 4
		goto bH
	}
	n = aA
	o = 0
	p = ac
	goto c
bG:
	f4 = m.G18
	bf = base.B2i32(C == f4)
	goto an
bA:
	f8 = m.Env.PyObject_GetAttr(m, bh, dF)
	a = m.M
	f = f8
	goto bB
bC:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f9 = m.G10
	if bi != f9 {
		goto bI
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if dH <= 1073741823 {
		goto bJ
	}
	u = f
D:
	dK = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	gp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ak = Fn6793(m, b+20, 3, gp+40, dL<<25>>31+int32(uint32(dL)>>2)&7)
	a = m.M
	if ak != 0 {
		goto bK
	}
	n = aB
	o = 0
	p = u
	goto c
ao:
	if 1073741823 < bj {
		u = aD
		goto D
	}
	dJ = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ
	if dJ != 0 {
		u = aD
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = aD
	goto D
bI:
	ga = m.G26
	if bi != ga {
		goto bL
	}
	gb = m.G26
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+44))
	gd = m.T0[gc].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aC = gd
ap:
	if aC == 0 {
		n = aB
		o = f
		p = ac
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = gl
	aD = aC
	goto ao
bJ:
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	bj = dI
	aD = f
	goto ao
bL:
	ge = m.G27
	if bi == ge {
		gf = m.G27
		gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
		gh = m.T0[gg].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aC = gh
		goto ap
	}
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[84])))
	gk = m.Env.PyObject_Format(m, f, gj)
	a = m.M
	aC = gk
	goto ap
bK:
	dM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	gq = m.G6
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	al = Fn6683(m, gr, b+16, -2147483647)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto ar
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	if al == 0 {
		aE = dO
		goto E
	}
	am = 0
	Fn6713(m, al, am, am)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dR {
		aE = am
		goto E
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dS
	if dS != 0 {
		aE = am
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aE = am
E:
	n = aB
	o = aE
	p = 0
	goto c
}
func Fn8077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, b, a3, dP, aG, aH, a4, aI, a5, aJ, dQ, dR, a6, dS, a7, dT int32
	var a8, aK, dU, R, dV, dW, dX, S, a9, ba, T, bb, aL, aM, bc, dY int32
	var bd, dZ, be, z, d, A, bf, bg, d0, d1, j, bh, bi, B, d2, bj int32
	var bk, bl, d3, d4, d5, U, bm, bn, bo, d6, d7, d8, d9, bp, bq, br int32
	var bs, bt, bu, ea, eb, V, ec, ed, H, bv, W, bw, bx, by, ee, aN int32
	var ef, I, bz, bA, eg, eh, ei, bB, p, ej, ek, aO, aP, bC, bD, bE int32
	var bF, bG, J, C, bH, bI, c, bJ, bK, bL, bM, bN, X, el, em, Y int32
	var bO, bP, bQ, bR, en, bS, eo, bT, ep, eq, f, er, es, bU, Z, bV int32
	var et, eu, ev, ew, aa, bW, bX, bY, bZ, b0, aQ, ex, ey, g, b1, b2 int32
	var ez, b3, eA, eB, b4, b5, eC, eD, ab, b6, b7, b8, b9, eE, ca, eF int32
	var eG, cb, eH, eI, cc, cd, eJ, eK, ce, ac, eL, eM, eN, ad, cf, cg int32
	var eO, ch, eP, ci, eQ, eR, eS, ae, cj, ck, eT, cl, eU, cm, aR, eV int32
	var e, cn, co, eW, eX, af, cp, cq, cr, cs, eY, eZ, e0, e1, ct, cu int32
	var D, e2, aS, v, e3, cv, aT, cw, aU, cx, e4, ag, K, ah, e5, cy int32
	var e6, cz, e7, e8, h, cA, e9, fa, ai, cB, aV, cC, cD, cE, cF, cG int32
	var fb, fc, fd, aj, cH, cI, cJ, ak, E, cK, q, aW, fe, cL, cM, aX int32
	var cN, L, cO, aY, cP, r, s, aZ, cQ, ff, fg, al, cR, cS, cT, cU int32
	var F, fh, cV, fi, cW, fj, fk, i, cX, fl, fm, am, cY, a0, cZ, c0 int32
	var c1, c2, c3, fn, a1, fo, fp, fq, fr, fs, an, c4, c5, c6, ft, fu int32
	var fv, c7, ao, c8, c9, da, db, dc, dd, G, ap, aq, fw, fx, ar, de int32
	var df, dg, dh, di, dj, a2, fy, fz, fA, fB, dk, dl, as, dm, dn, do int32
	var dp, dq, dr, at, ds, dt, du, au, dv, dw, dx, av, dy, dz, fC, N int32
	var O, P, dA, dB, t, u, dC, k, l, n, o, dD, aw, ax, ay, az int32
	var aA, aB, aC, aD, dE, dF, w, x, y, dG, dH, dI, dJ, aE, dK, dL int32
	var aF, dM, dN, Q int32
	var fD int64
	_, _, _, _ = dX, d2, d5, fx
	dO = m.G0
	b = dO - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a3 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dP
	fD = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fD
	if l3 == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aG < 0 {
		goto i
	}
	if aG == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 8255
	d2 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ar
	}
	bj = B + 4318
as:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	if l2 < 1 {
		goto at
	}
	bk = 2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if l2 < 1 {
		goto av
	}
	bl = B + 18628
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	d3 = m.G13
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, B+88888, b)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	bo = m.G1
	Fn7925(m, bo+8235, 331, bo+2114)
	a = m.M
	Q = 0
e:
	m.G0 = b + 112
	return Q
f:
	if x == 0 {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dG {
		goto k
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dH
	if dH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dI {
		goto l
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dJ
	if dJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE == 0 {
		goto m
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto m
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dL
	if dL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		Q = y
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dM {
		Q = y
		goto e
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dN
	if dN != 0 {
		Q = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	Q = y
	goto e
N:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		w = aB
		x = aC
		y = aD
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		w = aB
		x = aC
		y = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	w = aB
	x = aC
	y = aD
	goto f
n:
	if aw == 0 {
		w = ax
		x = ay
		y = az
		goto f
	}
	aA = aw
	aB = ax
	aC = ay
	aD = az
	goto N
a:
	dD = m.G1
	Fn7925(m, dD+8235, o, dD+2114)
	a = m.M
	aw = k
	ax = l
	ay = n
	az = 0
	goto n
b:
	dC = 0
	k = t
	l = dC
	n = dC
	o = u
	goto a
ax:
	d6 = m.G11
	if j == d6 {
		goto O
	}
	d7 = m.G12
	if j == d7 {
		goto O
	}
	d8 = m.G5
	if j != d8 {
		goto ay
	}
O:
	d9 = m.G11
	br = base.B2i32(j == d9)
az:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if br != 0 {
		goto aA
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eb
	V = 355
	ec = m.G6
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	H = Fn7937(m, ed, b+76, -2147483647)
	a = m.M
	if H != 0 {
		goto aB
	}
	bv = 0
	k = bv
	l = bu
	n = bv
	o = V
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
aC:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	d0 = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	j = m.Env.PyObject_VectorcallMethod(m, d1, b+72, int32(-2147483647), bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	if j != 0 {
		goto ax
	}
	t = 0
	u = 354
	goto b
K:
	switch l2 + -1 {
	case 0:
		aL = 0
		goto R
	case 1:
		goto aD
	default:
		goto aq
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if S == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
L:
	aJ = 0
	dQ = m.G1
	dR = Fn8017(m, l3, l1+l2<<2, b+72, aJ, b+64, l2, aG, dQ+8255, aJ)
	a = m.M
	if dR < aJ {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a6 != 0 {
		aK = a6
		goto aE
	}
	dS = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < a7 {
		goto aF
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = a7 + 1
aF:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	aK = a8
aE:
	if l2 != 0 {
		z = aK
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dU != 0 {
		z = aK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 89434
	dV = m.G13
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, R+88888, b+32)
	a = m.M
	goto i
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	goto L
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = a4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto M
R:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bc {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bc + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aL != 0 {
		z = aL
		goto g
	}
	dY = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < bd {
		goto aJ
	}
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bd + 1
aJ:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	z = be
	goto g
aD:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bb {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bb + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	aL = T
	goto R
ar:
	bj = B + 5029
	goto as
at:
	bk = 1
	goto au
av:
	bl = B + 89434
	goto aw
o:
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		t = N
		u = P
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		t = N
		u = P
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	t = N
	u = P
	goto b
ay:
	bp = 0
	bq = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bp <= bq {
		br = bq
		goto az
	}
	N = bp
	O = j
	P = 354
	goto o
aA:
	by = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[91])))
	aN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	ef = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ee, aN, ef)
	a = m.M
	if I == 0 {
		goto aL
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		p = I
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bz + 1
	p = I
S:
	ej = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ek = m.G28
	if ej == ek {
		goto aM
	}
	bG = b + 76
	J = p
	C = 0
	bH = -2147483648
aN:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	c = Fn7937(m, J, bG, bH)
	a = m.M
	if C == bI {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto T
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
T:
	if c == 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
aO:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, em, b+72, int32(-2147483647), X)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if Y != 0 {
		goto aP
	}
	k = c
	l = 0
	n = X
	o = 357
	goto a
aB:
	W = 0
	Fn8051(m, H, W)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		t = W
		u = V
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bx
	if bx != 0 {
		t = W
		u = V
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	t = W
	u = V
	goto b
q:
	t = 0
	u = 356
	goto b
aL:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aQ
	}
	eg = m.G15
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_GivenExceptionMatches(m, bA, eh)
	a = m.M
	if ei == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bB = Fn7944(m, aN)
	a = m.M
	if bB == 0 {
		goto q
	}
	p = bB
	goto S
aM:
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bC {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC + 1
aR:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bD {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bD + 1
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto V
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	bG = b + 72
	J = aO
	C = aP
	bH = 1
	goto aN
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	en = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[94])))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bT == 0 {
		goto aT
	}
	ep = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, d, bS)
	a = m.M
	f = ep
aU:
	if f != 0 {
		goto aV
	}
	k = c
	l = 0
	n = X
	o = 358
	goto a
aT:
	eq = m.Env.PyObject_GetAttr(m, d, bS)
	a = m.M
	f = eq
	goto aU
aV:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	es = m.G20
	if er != es {
		goto aW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU <= Z {
		goto X
	}
	if Z <= bU>>1 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Z + 1
	et = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(et+Z<<2))) = c
h:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto Y
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Y:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aY:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	g = m.Env.PyObject_VectorcallMethod(m, ey, b+72, int32(-2147483647), aQ)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto Z
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Z:
	if g != 0 {
		goto aZ
	}
	k = c
	l = aQ
	n = 0
	o = 359
	goto a
aW:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aa = m.Env.PyObject_VectorcallMethod(m, ew, b+72, int32(-2147483646), int32(0))
	a = m.M
	if aa != 0 {
		goto a0
	}
	N = c
	O = f
	P = 358
	goto o
X:
	eu = m.Env.PyList_Append(m, f, c)
	a = m.M
	if 0 <= eu {
		goto h
	}
	N = c
	O = f
	P = 358
	goto o
a0:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto h
aZ:
	ez = m.G12
	b3 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < b3 {
		goto a1
	}
	eA = m.G12
	*(*int32)(unsafe.Add(a, uint32(eA))) = b3 + 1
a1:
	eB = m.G5
	if z != eB {
		goto a2
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
a3:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	eC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, eD, b+72, int32(-2147483647), b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto aa
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if ab != 0 {
		goto a4
	}
	ak = 363
r:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(E)+92))
	q = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	if q == aW {
		goto a5
	}
	fe = m.G5
	if q != fe {
		goto a6
	}
a5:
	if q == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	cP = 0
	r = cP
	s = cP
	aZ = aW
a7:
	Fn7926(m, E, b+108, b+104, b+100)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	al = m.Env.PyObject_VectorcallMethod(m, fg, b+72, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	if al != 0 {
		goto a9
	}
	dk = 373
ba:
	dl = *(*int32)(unsafe.Add(a, uint32(E)+92))
	as = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aZ
	if as == 0 {
		goto t
	}
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		goto t
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	if dn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		goto u
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		goto v
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = du
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if au == du {
		goto x
	}
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto x
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dw
	if dw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == dx {
		goto y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dy {
		goto y
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fC = m.G12
	k = c
	l = fC
	n = g
	o = dk
	goto a
c:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cn + 1
bb:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	af = m.Env.PyObject_VectorcallMethod(m, eX, b+72, int32(-2147483646), int32(0))
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if af != 0 {
		goto bd
	}
	k = c
	l = e
	n = g
	o = 373
	goto a
z:
	eV = m.G12
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	e = aR
	goto c
a2:
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[98])))
	ce = Fn8078(m, z, eK)
	a = m.M
	if 0 <= ce {
		goto be
	}
	ak = 366
	goto r
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ad:
	eE = m.G11
	ca = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ca {
		goto bf
	}
	eF = m.G11
	*(*int32)(unsafe.Add(a, uint32(eF))) = ca + 1
bf:
	eG = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = m.G11
	if 1073741823 < cb {
		e = eH
		goto c
	}
	eI = m.G12
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = cc
	cd = m.G11
	if cc == 0 {
		aR = cd
		goto z
	}
	e = cd
	goto c
be:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ce == 0 {
		goto bg
	}
	if 1073741823 < ac {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bh:
	eL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, eN, b+72, int32(-2147483646), int32(0))
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ae
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if ad != 0 {
		goto bi
	}
	ak = 367
	goto r
bg:
	if 1073741823 < ac {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	eQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ae = m.Env.PyObject_VectorcallMethod(m, eS, b+72, int32(-2147483645), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if ae != 0 {
		goto bk
	}
	ak = 370
	goto r
bi:
	eO = m.G12
	ch = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ch {
		e = ad
		goto c
	}
	eP = m.G12
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ci
	if ci == 0 {
		aR = ad
		goto z
	}
	e = ad
	goto c
bk:
	eT = m.G12
	cl = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < cl {
		e = ae
		goto c
	}
	eU = m.G12
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = cm
	if cm != 0 {
		e = ae
		goto c
	}
	aR = ae
	goto z
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	eY = m.G11
	if e == eY {
		goto ah
	}
	eZ = m.G12
	if e == eZ {
		goto ah
	}
	e0 = m.G5
	if e != e0 {
		goto bl
	}
ah:
	e1 = m.G11
	cu = base.B2i32(e == e1)
bm:
	if cu == 0 {
		goto bn
	}
	aA = c
	aB = e
	aC = g
	aD = e
	goto N
bl:
	ct = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto bm
	}
	k = c
	l = e
	n = g
	o = 374
	goto a
bn:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	aS = e2
bo:
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto bp
	}
	e3 = m.G5
	if v != e3 {
		goto bq
	}
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if cv != 0 {
		aS = cv
		goto bo
	}
	aT = 0
	ag = aT
	K = aT
	ah = aT
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	e5 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[94])))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cz == 0 {
		goto bs
	}
	e7 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, d, cy)
	a = m.M
	h = e7
bt:
	if h == 0 {
		goto ai
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cA {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cA + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ai = m.Env.PyObject_VectorcallMethod(m, fa, b+72, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cB {
		goto A
	}
	aV = cB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		cD = aV
		goto bv
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto A
	}
	cD = cC
bv:
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if ai == 0 {
		goto ai
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cF {
		goto aj
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cG
	if cG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aj:
	Fn7909(m, ah)
	a = m.M
	Fn7909(m, ag)
	a = m.M
	Fn7909(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aw = c
	ax = e
	ay = g
	az = e
	goto n
bq:
	cw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cw + 1
bw:
	aU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cx {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cx + 1
bx:
	e4 = m.Env.PyException_GetTraceback(m, v)
	a = m.M
	ag = v
	K = e4
	ah = aU
	goto br
bs:
	e8 = m.Env.PyObject_GetAttr(m, d, cy)
	a = m.M
	h = e8
	goto bt
ai:
	fb = m.G38
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = Fn7924(m, D, fc)
	a = m.M
	if fd == 0 {
		goto by
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+88))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = cH
	if aj == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	Fn7927(m, D, ah, ag, K)
	a = m.M
	aw = c
	ax = e
	ay = g
	az = e
	goto n
by:
	Fn7927(m, D, ah, ag, K)
	a = m.M
	k = c
	l = e
	n = g
	o = 376
	goto a
a6:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cN {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cN + 1
bz:
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L != 0 {
		goto bA
	}
	aY = 0
ak:
	r = aY
	s = aX
	aZ = q
	goto a7
bA:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cO {
		aY = L
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cO + 1
	aY = L
	goto ak
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cT {
		goto al
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cU
	if cU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7923(m, F, b+96, b+92, b+88)
	a = m.M
	fh = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[94])))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fi)+72))
	if cW == 0 {
		goto bB
	}
	fj = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, d, cV)
	a = m.M
	i = fj
bC:
	if i == 0 {
		goto am
	}
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cX + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fm, b+72, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cY {
		goto C
	}
	a0 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		c0 = a0
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ
bE:
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if am == 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn7909(m, fn)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	fo = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn7909(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	fp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7909(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
bF:
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aZ
	if ao == 0 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if s == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if r == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto ao
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if fw == G {
		goto ao
	}
	fx = m.Env.PyException_SetTraceback(m, aq, G)
	a = m.M
ao:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = aq
	if ar == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if ap == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		goto H
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dh
	if dh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < di {
		goto I
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dj
	if dj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	fy = m.G12
	k = c
	l = fy
	n = g
	o = ak
	goto a
bB:
	fk = m.Env.PyObject_GetAttr(m, d, cV)
	a = m.M
	i = fk
	goto bC
bG:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7927(m, F, fz, fA, fB)
	a = m.M
	dk = 376
	goto ba
am:
	fq = m.G38
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = Fn7924(m, F, fr)
	a = m.M
	if fs == 0 {
		goto bG
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+88))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = c4
	if an == c4 {
		goto J
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto J
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7927(m, F, ft, fu, fv)
	a = m.M
	goto bF
}
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eW, c, bP, eX, a5, a6, bQ, a7, bR, eY, eZ, P, e0, bS, e1, bT int32
	var aU, bU, e2, bV, e3, aV, bW, a8, Y, bX, e4, bY, e5, bZ, a9, e6 int32
	var b0, e7, Z, e8, b1, b2, e9, fa, fb, b3, b4, aW, b5, b6, b7, aX int32
	var b8, v, w, b9, ca, aY, fc, fd, y, cb, ba, fe, ff, i, cc, cd int32
	var fg, fh, fi, ce, bb, cf, cg, ch, fj, fk, fl, fm, fn, fo, ci, bc int32
	var cj, ck, fp, cl, aa, E, fq, fr, x, Q, cm, cn, co, fs, bd, ft int32
	var ab, cp, fu, cq, cr, fv, fw, fx, be, fy, ac, bf, cs, fz, fA, ct int32
	var fB, bg, fC, ad, cu, cv, fD, fE, fF, cw, F, cx, cy, cz, cA, cB int32
	var fG, bh, fH, ae, cC, cD, fI, fJ, fK, cE, u, cF, fL, fM, R, bi int32
	var cG, cH, cI, fN, fO, fP, fQ, fR, fS, fT, fU, cJ, cK, fV, S, bj int32
	var cL, cM, cN, cO, b, cP, cQ, fW, fX, fY, fZ, f0, f1, bk, f2, z int32
	var cR, cS, f3, f4, cT, cU, cV, cW, f5, f6, cX, f7, cY, f8, d, e int32
	var f9, ga, gb, cZ, bl, c0, c1, c2, gc, gd, ge, gf, gg, c3, bm, gh int32
	var gi, af, G, c4, gj, gk, f, bn, c5, c6, gl, gm, c7, c8, c9, da int32
	var gn, gp, gq, gr, bo, g, gs, gt, db, dc, dd, de, gu, gv, gw, gx int32
	var bp, df, h, gy, dg, gz, bq, gA, ag, dh, di, gB, gC, gD, gE, gF int32
	var dj, A, gG, gH, br, bs, dk, dl, dm, dn, ah, T, do, dp, dq, dr int32
	var ds, dt, du, dv, gI, gJ, dw, gK, dx, gL, t, gM, gN, H, gO, gP int32
	var U, I, dy, dz, dA, dB, gQ, gR, V, J, dC, dD, dE, dF, gS, gT int32
	var W, K, dG, dH, dI, dJ, dK, gU, bt, gV, ai, dL, dM, gW, gX, gY int32
	var dN, L, aj, dO, dP, dQ, dR, dS, gZ, bu, g0, ak, dT, dU, g1, g2 int32
	var g3, dV, B, g4, dW, g5, dX, g6, g7, C, dY, dZ, g8, g9, bv, bw int32
	var d0, d1, d2, d3, d4, al, X, d5, d6, d7, d8, d9, ea, aZ, a0, a1 int32
	var eb, ec, bx, ed, ee, a2, am, an, ao, ap, aq, ar, as, at, au, av int32
	var ef, eg, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, eh, ei, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, ej, aG, aH, aI, aJ, bI, bJ, bK int32
	var bL, bM, ek, el, em, en, eo, ep, eq, j, k, l, n, o, p, q int32
	var r, s, er, aK, aL, aM, aN, aO, aP, aQ, aR, aS, es, et, eu, ev int32
	var ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, D, N, O, eI int32
	var eJ, eK, eL, a3, eM, eN, a4, eO, eP, aT int32
	var ha, hb, hc, eQ, bN, eR, eS, hd, he, eT, eU, hf, hg, eV, bO int64
	var hh float64
	_, _ = e8, fb
	eW = m.G0
	c = eW - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	bP = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eX
	ha = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ha
	if l3 == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 <= -1 {
		goto b
	}
	if a5 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 81906
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z + 18628
	e8 = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto aC
	}
	b1 = Z + 4318
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b1
	if l2 < 0 {
		goto aE
	}
	b2 = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	e9 = m.G13
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, Z+88888, c)
	a = m.M
b:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aW == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	b7 = m.G1
	Fn8860(m, b7+81901, 796, b7+2241)
	a = m.M
	aT = 0
d:
	m.G0 = c + 48
	return aT
m:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b9 + 1
aG:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ca + 1
aH:
	aY = 0
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[102])))
	y = Fn8846(m, fd, aY, aY)
	a = m.M
	if y == aY {
		goto aI
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cb + 1
aJ:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	i = m.Env.PyObject_VectorcallMethod(m, ff, c+24, int32(-2147483647), ba)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if i != 0 {
		goto aK
	}
	ej = 807
aL:
	aG = ba
	aH = v
	aI = ej
	aJ = 0
e:
	bI = aG
	bJ = aH
	bK = aI
	bL = aJ
	bM = 0
G:
	ek = bI
	el = bJ
	em = bK
	en = bL
	eo = 0
	ep = bM
aM:
	eq = 0
	j = ek
	k = el
	l = w
	n = eq
	o = em
	p = en
	q = eq
	r = eo
	s = ep
a:
	er = m.G1
	Fn8860(m, er+81901, o, er+2241)
	a = m.M
	aK = j
	aL = 0
	aM = k
	aN = l
	aO = n
	aP = p
	aQ = q
	aR = r
	aS = s
aN:
	es = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < es {
		goto H
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = et
	if et != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	if i == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if aK == 0 {
		goto o
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto o
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		goto p
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eA {
		goto q
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eB
	if eB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aR == 0 {
		goto r
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eC {
		goto r
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eD
	if eD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
r:
	if aQ == 0 {
		goto s
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto s
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
s:
	if aO == 0 {
		D = aL
		N = aM
		O = aN
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		D = aL
		N = aM
		O = aN
		goto f
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		D = aL
		N = aM
		O = aN
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	D = aL
	N = aM
	O = aN
f:
	eI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	eK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eK {
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if a3 == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a4 == 0 {
		aT = D
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eO {
		aT = D
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	if eP != 0 {
		aT = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	aT = D
	goto d
g:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b8
	v = b8
	w = aX
	goto m
aO:
	if P == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto b
C:
	switch l2 {
	case 0:
		goto aP
	case 1:
		a8 = 0
		goto K
	case 2:
		goto aQ
	default:
		goto aB
	}
D:
	eY = m.G1
	eZ = Fn8960(m, l3, l1+l2<<2, c+24, c+40, l2, a5, eY+81906)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eZ < 0 {
		goto aO
	}
	if P != 0 {
		aU = P
		goto aR
	}
	e0 = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bS {
		goto aS
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bS + 1
aS:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bT
	aU = bT
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bU != 0 {
		v = bU
		w = aU
		goto m
	}
	e2 = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bV {
		aX = aU
		goto g
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = bV + 1
	aX = aU
	goto g
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	goto D
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bQ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bQ + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	goto E
L:
	e6 = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < b0 {
		aX = a9
		goto g
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = b0 + 1
	aX = a9
	goto g
aP:
	e4 = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < bY {
		goto aV
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = bY + 1
aV:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bZ
	a9 = bZ
	goto L
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bX + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Y
	if a8 != 0 {
		v = a8
		w = Y
		goto m
	}
	a9 = Y
	goto L
aQ:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aV
	a8 = aV
	goto K
aC:
	b1 = Z + 5029
	goto aD
aE:
	b2 = 0
	goto aF
u:
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[105])))
	x = Fn9080(m, E, fr)
	a = m.M
	if x != 0 {
		goto aY
	}
	Q = 0
	aw = Q
	ax = E
	ay = v
	az = w
	aA = Q
	aB = 810
	aC = Q
	aD = Q
	aE = Q
	aF = Q
M:
	eh = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eh {
		j = aw
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		goto a
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ei
	if ei != 0 {
		j = aw
		k = ay
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		goto a
	}
	by = aw
	bz = ax
	bA = ay
	bB = az
	bC = aA
	bD = aB
	bE = aC
	bF = aD
	bG = aE
	bH = aF
N:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	j = by
	k = bA
	l = bB
	n = bC
	o = bD
	p = bE
	q = bF
	r = bG
	s = bH
	goto a
h:
	if aa != 0 {
		E = aa
		goto u
	}
	ej = 810
	goto aL
aI:
	cl = m.G1
	Fn8860(m, cl+81901, 806, cl+2241)
	a = m.M
	D = aY
	N = v
	O = w
	goto f
aK:
	fg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fh = m.G26
	fi = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[104])))
	if fg != fh {
		goto aZ
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bb&1 == 0 {
		goto a0
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		E = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cf + 1
	E = i
	goto u
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cg != 0 {
		goto a2
	}
	bc = ci
a3:
	cj = 100
	ck = base.I32_div_s(bc, cj)
	fp = m.Env.PyLong_FromLong(m, ck-base.B2i32(bc < ck*cj))
	a = m.M
	aa = fp
	goto h
aZ:
	fo = m.Env.PyNumber_FloorDivide(m, i, ce)
	a = m.M
	aa = fo
	goto h
a0:
	cg = bb & 2
	ch = int32(uint32(bb) >> 3)
	if ch == 1 {
		goto a1
	}
	if ch != 2 {
		goto a4
	}
	hb = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hc = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	eQ = hb<<30 | hc
	if cg != 0 {
		goto a5
	}
	bN = eQ
a6:
	eR = 100
	eS = base.I64_div_s(bN, eR)
	fj = m.Env.PyLong_FromLongLong(m, eS-base.I64_extend_i32_u(base.B2i32(bN < eS*eR)))
	a = m.M
	aa = fj
	goto h
a4:
	fk = m.G26
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+48))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+116))
	fn = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, i, ce)
	a = m.M
	aa = fn
	goto h
a5:
	bN = 0 - eQ
	goto a6
a2:
	bc = 0 - ci
	goto a3
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cm {
		goto O
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cn
	if cn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	co = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[106])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[107])))
	ft = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fs, bd, ft)
	a = m.M
	if ab == 0 {
		goto a7
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cp < 1073741824 {
		goto a8
	}
	fu = m.G5
	if ab != fu {
		goto v
	}
	b = x
i:
	cP = 0
	cQ = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[106])))
	fX = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[107])))
	fY = m.Env.PyDict_SetItem(m, fW, fX, b)
	a = m.M
	if cP <= fY {
		goto a9
	}
	aG = b
	aH = v
	aI = 813
	aJ = cP
	goto e
j:
	aG = x
	aH = v
	aI = 811
	aJ = 0
	goto e
w:
	ef = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ef {
		j = am
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = au
		s = av
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eg
	if eg == 0 {
		by = am
		bz = an
		bA = ao
		bB = ap
		bC = aq
		bD = ar
		bE = as
		bF = at
		bG = au
		bH = av
		goto N
	}
	j = am
	k = ao
	l = ap
	n = aq
	o = ar
	p = as
	q = at
	r = au
	s = av
	goto a
P:
	a2 = 0
	am = x
	an = ed
	ao = v
	ap = w
	aq = cx
	ar = ee
	as = a2
	at = a2
	au = a2
	av = a2
	goto w
Q:
	aG = x
	aH = v
	aI = 812
	aJ = 0
	goto e
v:
	ct = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[107])))
	fC = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fB, bg, fC)
	a = m.M
	if ad == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		F = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu + 1
	F = ad
R:
	cx = 0
	cy = Fn8975(m, x, F)
	a = m.M
	if cx <= cy {
		goto bb
	}
	ed = F
	ee = 811
	goto P
S:
	if 1073741823 < bf {
		goto T
	}
	cs = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cs
	if cs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	fz = m.G5
	if ac != fz {
		goto v
	}
	b = x
	goto i
a7:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bc
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cr, fw)
	a = m.M
	if fx == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	be = Fn8866(m, bd)
	a = m.M
	if be == 0 {
		goto j
	}
	fy = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = be
	bf = fy
	goto S
a8:
	cq = cp + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	ac = ab
	bf = cq
	goto S
T:
	fA = m.G5
	if ac == fA {
		b = x
		goto i
	}
	goto v
ba:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bd
	}
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_GivenExceptionMatches(m, cv, fE)
	a = m.M
	if fF == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cw = Fn8866(m, bg)
	a = m.M
	if cw == 0 {
		goto j
	}
	F = cw
	goto R
bb:
	cz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	if cy == 0 {
		b = x
		goto i
	}
	cB = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[106])))
	bh = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[107])))
	fH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bh, fH)
	a = m.M
	if ae == 0 {
		goto be
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		u = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC + 1
	u = ae
V:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fL = m.G26
	fM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[116])))
	if cF != fL {
		goto bf
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bi&1 == 0 {
		goto bg
	}
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		bj = R
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cG + 1
	bj = R
W:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto X
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	cN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	b = bj
	goto i
be:
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		goto bh
	}
	fI = m.G15
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cD, fJ)
	a = m.M
	if fK == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cE = Fn8866(m, bh)
	a = m.M
	if cE == 0 {
		goto Q
	}
	u = cE
	goto V
c:
	if S != 0 {
		bj = S
		goto W
	}
	ed = u
	ee = 812
	goto P
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cH != 0 {
		goto bj
	}
	cK = cJ
bk:
	fV = m.Env.PyLong_FromLong(m, cK+1)
	a = m.M
	S = fV
	goto c
bf:
	fS = m.G27
	if cF != fS {
		goto bl
	}
	hh = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fT = m.Env.PyFloat_FromDouble(m, base.F64_add(hh, float64(1)))
	a = m.M
	S = fT
	goto c
bg:
	cH = bi & 2
	cI = int32(uint32(bi) >> 3)
	if cI == 1 {
		goto bi
	}
	if cI != 2 {
		goto bm
	}
	hd = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	he = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	eT = hd<<30 | he
	if cH != 0 {
		goto bn
	}
	eU = eT
bo:
	fN = m.Env.PyLong_FromLongLong(m, eU+1)
	a = m.M
	S = fN
	goto c
bm:
	fO = m.G26
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+48))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, u, R)
	a = m.M
	S = fR
	goto c
bn:
	eU = 0 - eT
	goto bo
bl:
	fU = m.Env.PyNumber_Add(m, u, R)
	a = m.M
	S = fU
	goto c
bj:
	cK = 0 - cJ
	goto bk
a9:
	fZ = m.G5
	if v != fZ {
		d = v
		e = 0
		goto Z
	}
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[117])))
	bk = 0
	f2 = m.G5
	z = Fn8846(m, f1, bk, bk)
	a = m.M
	if z != 0 {
		goto bp
	}
	aG = b
	aH = f2
	aI = 815
	aJ = bk
	goto e
Z:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ga = m.G26
	gb = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[108])))
	if f9 != ga {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bl&1 == 0 {
		goto bq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c0 {
		G = b
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c0 + 1
	G = b
aa:
	c4 = 0
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[109])))
	f = Fn9046(m, G, gk, c4)
	a = m.M
	if f != 0 {
		goto br
	}
	bn = 0
	aw = b
	ax = G
	ay = d
	az = w
	aA = c4
	aB = 817
	aC = e
	aD = bn
	aE = bn
	aF = bn
	goto M
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cR {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cR + 1
bs:
	cS = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	cT = 0
	cU = m.Env.PyObject_VectorcallMethod(m, f4, c+24, int32(-2147483646), cT)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	f5 = m.G5
	if cU == 0 {
		bI = b
		bJ = f5
		bK = 816
		bL = z
		bM = cT
		goto G
	}
	f6 = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < cX {
		goto ac
	}
	f7 = m.G5
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = cY
	if cY != 0 {
		goto ac
	}
	f8 = m.G5
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ac:
	d = cU
	e = z
	goto Z
k:
	if af != 0 {
		G = af
		goto aa
	}
	bI = b
	bJ = d
	bK = 817
	bL = e
	bM = 0
	goto G
bt:
	gi = m.Env.PyLong_FromLong(m, int32(uint32(bm)>>12))
	a = m.M
	af = gi
	goto k
x:
	gh = m.Env.PyNumber_Rshift(m, b, cZ)
	a = m.M
	af = gh
	goto k
bq:
	c1 = bl & 2
	c2 = int32(uint32(bl) >> 3)
	if c2 == 1 {
		goto bu
	}
	if c2 != 2 {
		goto bv
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eV = hf<<30 | hg
	if c1 != 0 {
		goto bw
	}
	bO = eV
bx:
	if bO < 0 {
		goto x
	}
	gc = m.Env.PyLong_FromLongLong(m, int64(uint64(bO)>>12))
	a = m.M
	af = gc
	goto k
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c1 != 0 {
		goto by
	}
	bm = c3
bz:
	if 0 <= bm {
		goto bt
	}
	goto x
bv:
	gd = m.G26
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+48))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+48))
	gg = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, b, cZ)
	a = m.M
	af = gg
	goto k
bw:
	bO = 0 - eV
	goto bx
by:
	bm = 0 - c3
	goto bz
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c5 {
		goto ad
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c6
	if c6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = m.G26
	if gl != gm {
		goto bA
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c7&1 == 0 {
		goto bB
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		g = b
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c8 + 1
	g = b
ae:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G26
	if gs != gt {
		goto bC
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if db&1 == 0 {
		goto bD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dc {
		h = d
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dc + 1
	h = d
af:
	gy = m.G5
	if w != gy {
		t = w
		goto bE
	}
	dg = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[106])))
	bq = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[120])))
	gA = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bq, gA)
	a = m.M
	if ag == 0 {
		goto bF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dh {
		A = ag
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dh + 1
	A = ag
ag:
	gG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gH = m.G28
	if gG == gH {
		goto bG
	}
	ah = A
	T = 0
	do = c + 28
	dp = -2147483648
bH:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	dr = Fn8850(m, ah, do, dp)
	a = m.M
	if T == dq {
		goto y
	}
	ds = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ds {
		goto y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dt
	if dt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto ah
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	gI = m.G5
	if dr == 0 {
		bx = gI
		goto z
	}
	gJ = m.G5
	dw = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < dw {
		goto ai
	}
	gK = m.G5
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = dx
	if dx != 0 {
		goto ai
	}
	gL = m.G5
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
ai:
	t = dr
bE:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[112])))
	H = m.Env.PyNumber_Lshift(m, f, gN)
	a = m.M
	if H != 0 {
		goto bI
	}
	j = b
	k = d
	l = t
	n = 0
	o = 824
	p = e
	q = h
	r = g
	s = f
	goto a
aj:
	if bo != 0 {
		g = bo
		goto ae
	}
	ek = b
	el = d
	em = 818
	en = e
	eo = 0
	ep = f
	goto aM
bA:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[110])))
	gr = m.Env.PyNumber_And(m, b, gq)
	a = m.M
	bo = gr
	goto aj
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c7&2 == 0 {
		da = c9
		goto bJ
	}
	da = 1073741824 - c9
bJ:
	gn = m.Env.PyLong_FromLong(m, da&4095)
	a = m.M
	bo = gn
	goto aj
ak:
	if bp != 0 {
		h = bp
		goto af
	}
	df = 0
	j = b
	k = d
	l = w
	n = df
	o = 819
	p = e
	q = df
	r = g
	s = f
	goto a
bC:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[111])))
	gx = m.Env.PyNumber_And(m, d, gw)
	a = m.M
	bp = gx
	goto ak
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if db&2 == 0 {
		de = dd
		goto bK
	}
	de = 1073741824 - dd
bK:
	gu = m.Env.PyLong_FromLong(m, de&16383)
	a = m.M
	bp = gu
	goto ak
z:
	j = b
	k = d
	l = bx
	n = 0
	o = 821
	p = e
	q = h
	r = g
	s = f
	goto a
bF:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bL
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.G5
	gE = m.Env.PyErr_GivenExceptionMatches(m, di, gC)
	a = m.M
	if gE == 0 {
		bx = gD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	gF = m.G5
	dj = Fn8866(m, bq)
	a = m.M
	if dj == 0 {
		bx = gF
		goto z
	}
	A = dj
	goto ag
bG:
	br = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dk {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dk + 1
bM:
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dl {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dl + 1
bN:
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	ah = br
	T = bs
	do = c + 24
	dp = 1
	goto bH
bI:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[113])))
	U = m.Env.PyNumber_Lshift(m, g, gP)
	a = m.M
	if U == 0 {
		j = b
		k = d
		l = t
		n = H
		o = 825
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	I = Fn8974(m, H, U, 1)
	a = m.M
	if I == 0 {
		am = b
		an = U
		ao = d
		ap = t
		aq = H
		ar = 825
		as = e
		at = h
		au = g
		av = f
		goto w
	}
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[114])))
	V = Fn8973(m, h, gR, 48)
	a = m.M
	if V == 0 {
		j = b
		k = d
		l = t
		n = I
		o = 826
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	J = Fn8974(m, I, V, 1)
	a = m.M
	if J != 0 {
		goto bO
	}
	aZ = V
	a0 = I
	a1 = 826
bP:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		j = b
		k = d
		l = t
		n = a0
		o = a1
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ec
	if ec != 0 {
		j = b
		k = d
		l = t
		n = a0
		o = a1
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	by = b
	bz = aZ
	bA = d
	bB = t
	bC = a0
	bD = a1
	bE = e
	bF = h
	bG = g
	bH = f
	goto N
bO:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto ao
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ao:
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[109])))
	W = Fn9046(m, t, gT, 0)
	a = m.M
	if W == 0 {
		j = b
		k = d
		l = t
		n = J
		o = 827
		p = e
		q = h
		r = g
		s = f
		goto a
	}
	K = Fn8974(m, J, W, 1)
	a = m.M
	if K == 0 {
		am = b
		an = W
		ao = d
		ap = t
		aq = J
		ar = 827
		as = e
		at = h
		au = g
		av = f
		goto w
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto aq
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	dI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dI {
		goto ar
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dJ
	if dJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	dK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[106])))
	bt = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[115])))
	gV = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bt, gV)
	a = m.M
	if ai == 0 {
		goto bQ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dL {
		L = ai
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dL + 1
	L = ai
as:
	aj = Fn8974(m, K, L, 1)
	a = m.M
	if aj != 0 {
		goto bR
	}
	aZ = L
	a0 = K
	a1 = 829
	goto bP
at:
	j = b
	k = d
	l = t
	n = K
	o = 829
	p = e
	q = h
	r = g
	s = f
	goto a
bQ:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto bS
	}
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dM, gX)
	a = m.M
	if gY == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dN = Fn8866(m, bt)
	a = m.M
	if dN == 0 {
		goto at
	}
	L = dN
	goto as
bR:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dQ {
		goto av
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dR
	if dR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	dS = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[106])))
	bu = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[121])))
	g0 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, gZ, bu, g0)
	a = m.M
	if ak == 0 {
		goto bT
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dT {
		B = ak
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dT + 1
	B = ak
aw:
	g4 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[122])))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dX == 0 {
		goto bU
	}
	g6 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, B, dW)
	a = m.M
	C = g6
bV:
	if C != 0 {
		goto bW
	}
	aw = b
	ax = B
	ay = d
	az = t
	aA = aj
	aB = 830
	aC = e
	aD = h
	aE = g
	aF = f
	goto M
A:
	j = b
	k = d
	l = t
	n = aj
	o = 830
	p = e
	q = h
	r = g
	s = f
	goto a
bT:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bX
	}
	g1 = m.G15
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_GivenExceptionMatches(m, dU, g2)
	a = m.M
	if g3 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dV = Fn8866(m, bu)
	a = m.M
	if dV == 0 {
		goto A
	}
	B = dV
	goto aw
bU:
	g7 = m.Env.PyObject_GetAttr(m, B, dW)
	a = m.M
	C = g7
	goto bV
bW:
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto ax
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dZ
	if dZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	g8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bY
	}
	d4 = c + 28
	al = C
	X = 0
	d5 = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	d6 = Fn8850(m, al, d4, d5)
	a = m.M
	if X == 0 {
		goto B
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d7 {
		goto B
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d8
	if d8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	if d6 != 0 {
		aK = b
		aL = d6
		aM = d
		aN = t
		aO = aj
		aP = e
		aQ = h
		aR = g
		aS = f
		goto aN
	}
	goto A
bY:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < d0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = d0 + 1
b0:
	d1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < d1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = d1 + 1
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	d4 = c + 24
	al = bv
	X = bw
	d5 = 2
	goto bZ
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bO, b, bP, P, Q, am, bQ, bR, q, E, bS, bT, bU, F, an int32
	var d, bV, ao, bW, ap, bX, G, bY, bZ, b0, aq, ar, b1, f, as, at int32
	var au, b2, b3, h, av, R, aw, ax, ay, b4, b5, b6, b7, az, aA, aB int32
	var aC, S, aD, aE, b8, T, b9, y, aF, aG, ca, cb, cc, aH, i, cd int32
	var aI, ce, aJ, cf, cg, j, aK, aL, ch, aM, ci, aN, cj, ck, g, U int32
	var aO, aP, cl, cm, cn, co, aQ, aR, aS, aT, cp, aU, cq, aV, cr, cs int32
	var c, aW, aX, aY, ct, V, cu, z, aZ, a0, cv, cw, cx, a1, k, cy int32
	var a2, cz, a3, cA, cB, l, a4, a5, cC, a6, cD, a7, cE, cF, p, a8 int32
	var a9, ba, cG, W, cH, A, bb, bc, cI, cJ, cK, bd, n, cL, be, cM int32
	var bf, cN, cO, o, bg, bh, cP, bi, cQ, bj, cR, cS, H, bk, bl, r int32
	var cT, cU, bm, bn, bo, bp, bq, br, bs, X, bt, bu, Y, I, J, K int32
	var L, N, O, bv, Z, aa, ab, ac, ad, ae, bw, bx, af, ag, ah, ai int32
	var aj, by, s, t, u, v, bz, bA, bB, bC, bD, bE, B, C, bF, bG int32
	var bH, bI, e, bJ, ak, bK, w, x, bL, bM, bN, D int32
	var cV int64
	_, _ = bU, b0
	al = 0
	bO = m.G0
	b = bO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	bP = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cV
	if l3 == al {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 26210
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 89434
	bY = m.G13
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, G+88888, b)
	a = m.M
b:
	bN = m.G1
	Fn9467(m, bN+26168, 687, bN+2593)
	a = m.M
	D = 0
c:
	m.G0 = b + 64
	return D
o:
	as = 689
	if f == 0 {
		e = as
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
O:
	au = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	h = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto h
	}
	R = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		ax = R
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw
P:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		e = as
		goto a
	}
	b4 = m.G11
	if h == b4 {
		goto p
	}
	b5 = m.G12
	if h == b5 {
		goto p
	}
	b6 = m.G5
	if h != b6 {
		goto Q
	}
p:
	b7 = m.G11
	aA = base.B2i32(h == b7)
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aA == 0 {
		goto S
	}
	S = m.G11
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD < 1073741824 {
		bu = aD
		Y = S
		goto r
	}
	w = d
	x = S
d:
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bL {
		D = x
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bM
	if bM != 0 {
		D = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	D = x
	goto c
T:
	b1 = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	f = b1
	goto o
U:
	if q == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	bV = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[124])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ap == 0 {
		goto T
	}
	bX = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	f = bX
	goto o
m:
	if l2 != 1 {
		goto N
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
n:
	bQ = m.G1
	bR = Fn9620(m, l3, l1+l2<<2, b+56, b+52, l2, P, bQ+26210)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR < 0 {
		goto U
	}
	if l2 != 0 {
		d = q
		goto i
	}
	if q != 0 {
		d = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 26210
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, E+88888, b+32)
	a = m.M
	goto b
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto n
a:
	bJ = m.G1
	Fn9467(m, bJ+26168, e, bJ+2593)
	a = m.M
	ak = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK == ak {
		D = ak
		goto c
	}
	w = bK
	x = ak
	goto d
s:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = bI
	goto a
j:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		e = C
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		e = C
		goto a
	}
	bH = B
	bI = C
	goto s
Q:
	az = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= az {
		aA = az
		goto R
	}
	B = h
	C = 689
	goto j
e:
	if v == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto l
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bC
	if bC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if s == 0 {
		e = u
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		e = u
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		e = u
		goto a
	}
	bH = s
	bI = u
	goto s
t:
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		s = ag
		t = ah
		u = ai
		v = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	s = ag
	t = ah
	u = ai
	v = aj
	goto e
u:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		s = ab
		t = ac
		u = ad
		v = ae
		goto e
	}
	bx = bw
	af = aa
	ag = ab
	ah = ac
	ai = ad
	aj = ae
	goto t
v:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		s = L
		t = N
		u = 696
		v = O
		goto e
	}
	Z = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		bx = Z
		af = c
		ag = L
		ah = N
		ai = 696
		aj = O
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = c
	ab = L
	ac = N
	ad = 696
	ae = O
	goto u
f:
	L = 0
	N = J
	O = K
	goto v
g:
	J = 0
	K = I
	goto f
w:
	I = 0
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = bu + 1
	w = d
	x = Y
	goto d
S:
	aE = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[127])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[128])))
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b8, T, b9)
	a = m.M
	if y == 0 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		i = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
	i = y
x:
	cd = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aJ == 0 {
		goto Y
	}
	cf = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cf
Z:
	if j != 0 {
		goto aa
	}
	B = i
	C = 695
	goto j
X:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto y
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, aG, cb)
	a = m.M
	if cc != 0 {
		goto ab
	}
	e = 695
	goto a
y:
	aH = Fn9486(m, T)
	a = m.M
	if aH != 0 {
		i = aH
		goto x
	}
	e = 695
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	cg = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cg
	goto Z
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ch = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[130])))
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aN == 0 {
		goto ac
	}
	cj = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, j, aM)
	a = m.M
	g = cj
ad:
	if g != 0 {
		goto ae
	}
	U = 0
	aa = j
	ab = U
	ac = U
	ad = 695
	ae = U
	goto u
ac:
	ck = m.Env.PyObject_GetAttr(m, j, aM)
	a = m.M
	g = ck
	goto ad
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	cl = m.G11
	if g == cl {
		goto B
	}
	cm = m.G12
	if g == cm {
		goto B
	}
	cn = m.G5
	if g != cn {
		goto af
	}
B:
	co = m.G11
	aR = base.B2i32(g == co)
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if aR == 0 {
		goto ah
	}
	cp = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[124])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aV == 0 {
		goto ai
	}
	cr = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cr
aj:
	aW = 696
	if c == 0 {
		e = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ak:
	aY = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[127])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[128])))
	cu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, ct, V, cu)
	a = m.M
	if z == 0 {
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		k = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ + 1
	k = z
D:
	cy = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[129])))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a3 == 0 {
		goto am
	}
	cA = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cA
an:
	if l == 0 {
		I = k
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cC = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[131])))
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if a7 == 0 {
		goto ao
	}
	cE = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	p = cE
ap:
	if p != 0 {
		goto aq
	}
	J = l
	K = 0
	goto f
af:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aQ {
		aR = aQ
		goto ag
	}
	B = g
	C = 695
	goto j
ah:
	X = m.G12
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741824 <= bt {
		w = d
		x = X
		goto d
	}
	bu = bt
	Y = X
	goto r
ai:
	cs = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cs
	goto aj
al:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto ar
	}
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a0, cw)
	a = m.M
	if cx == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	a1 = Fn9486(m, V)
	a = m.M
	if a1 == 0 {
		goto w
	}
	k = a1
	goto D
am:
	cB = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = cB
	goto an
ao:
	cF = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	p = cF
	goto ap
aq:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	ba = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[127])))
	W = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[128])))
	cH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cG, W, cH)
	a = m.M
	if A == 0 {
		goto as
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		n = A
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	n = A
G:
	cL = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[129])))
	cM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bf == 0 {
		goto at
	}
	cN = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, n, be)
	a = m.M
	o = cN
au:
	if o == 0 {
		J = n
		K = p
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	cP = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[130])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bj == 0 {
		goto av
	}
	cR = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, o, bi)
	a = m.M
	H = cR
aw:
	if H != 0 {
		goto ax
	}
	L = o
	N = 0
	O = p
	goto v
as:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto ay
	}
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, bc, cJ)
	a = m.M
	if cK == 0 {
		I = p
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	bd = Fn9486(m, W)
	a = m.M
	if bd == 0 {
		I = p
		goto g
	}
	n = bd
	goto G
at:
	cO = m.Env.PyObject_GetAttr(m, n, be)
	a = m.M
	o = cO
	goto au
av:
	cS = m.Env.PyObject_GetAttr(m, o, bi)
	a = m.M
	H = cS
	goto aw
ax:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		J = H
		K = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bm = m.Env.PyObject_VectorcallMethod(m, cU, b+56, int32(-2147483646), int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto J
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto L
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if bm != 0 {
		w = d
		x = bm
		goto d
	}
	e = aW
	goto a
}
func Fn9748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, ee, b, aZ, aC, aD, a0, aE, a1, aF, a2, ef, eg, a3, eh, W int32
	var a4, X, ei, aG, ej, Y, a5, aH, aI, a6, aJ, a7, ek, Z, a8, L int32
	var el, a9, ba, em, en, eo, C, bb, c, aa, ep, bc, eq, bd, er, es int32
	var j, aK, et, be, bf, u, eu, bg, bh, bi, f, ev, bj, bk, v, bl int32
	var bm, bn, ab, ew, bo, w, ex, ac, aL, bp, bq, br, bs, D, N, bt int32
	var bu, bv, O, bw, bx, by, bz, bA, bB, bC, bD, bE, P, ey, aM, x int32
	var ez, bF, aN, bG, aO, bH, eA, ad, h, i, bI, Q, eB, eC, p, bJ int32
	var bK, eD, eE, eF, eG, bL, eH, eI, bM, bN, eJ, eK, bO, bP, bQ, bR int32
	var bS, bT, ae, eL, eM, eN, eO, R, bU, af, bV, bW, bX, bY, bZ, eP int32
	var aP, eQ, S, b0, b1, eR, eS, eT, b2, q, eU, b3, eV, b4, eW, eX int32
	var y, b5, b6, b7, b8, b9, ca, cb, eY, ag, eZ, ah, e0, e1, g, cc int32
	var e2, cd, e3, ce, e4, e5, z, cf, cg, E, ch, ci, e6, e7, T, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, e8, e9, l, cs, ct, fa, fb, U int32
	var cu, aQ, cv, cw, cx, aR, cy, cz, cA, cB, fc, cC, fd, cD, fe, ff int32
	var k, aS, cE, cF, fg, fh, A, cG, aT, cH, cI, cJ, aU, fi, cK, fj int32
	var cL, fk, fl, cM, aV, cN, cO, fm, cP, fn, cQ, fo, fp, F, cR, ai int32
	var cS, cT, cU, cV, cW, cX, cY, fq, cZ, fr, c0, fs, ft, fu, c1, fv int32
	var fw, fx, fy, G, c2, c3, c4, c5, aW, aX, aj, ak, al, c6, c7, c8 int32
	var c9, da, d, e, am, db, dc, H, r, dd, an, de, df, dg, dh, di int32
	var ao, dj, dk, dl, I, s, J, K, fz, dm, fA, fB, fC, dn, fD, fE int32
	var fF, fG, n, do, dp, dq, dr, fH, fI, fJ, fK, fL, aY, ds, dt, fM int32
	var ap, B, du, aq, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, ar, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, o, as, dT int32
	var dU, dV, dW, at, dX, dY, dZ, t, au, d0, d1, av, d2, d3, aw, d4 int32
	var d5, d6, ax, fN, fO, fP, ay, d7, d8, az, d9, ea, aA, eb, ec, ed int32
	var V int32
	var fQ, fR int64
	_, _, _ = el, eo, fP
	aB = 0
	ee = m.G0
	b = ee - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aZ = m.G1
	fQ = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fR
	if l3 == aB {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto j
	}
	if aC == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 37643
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 18628
	el = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ay
	}
	a9 = L + 4318
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	if l2 < 2 {
		goto aA
	}
	ba = 3
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	em = m.G13
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, L+88888, b)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if az == 0 {
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d9 {
		goto k
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ea
	if ea != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aA == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l:
	ed = m.G1
	Fn9467(m, ed+37582, 913, ed+2593)
	a = m.M
	V = 0
i:
	m.G0 = b + 112
	return V
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto h
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d7 {
		goto h
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d8
	if d8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 37643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 18628
	fN = m.G13
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, ax+88888, b+32)
	a = m.M
	goto j
c:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ep = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[134])))
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)+72))
	if bd == aa {
		goto aC
	}
	er = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	j = er
aD:
	aK = 0
	if j == aK {
		o = aK
		goto b
	}
	et = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[135])))
	u = m.Env.X_PyType_Lookup(m, be, bf)
	a = m.M
	if u == 0 {
		goto aE
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(eu)+136))
	if bg != 0 {
		goto aF
	}
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		f = u
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	f = u
Q:
	ev = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[136])))
	v = m.Env.X_PyType_Lookup(m, bj, bk)
	a = m.M
	if v == 0 {
		goto aG
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+136))
	if bm != 0 {
		goto aH
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bo = bl
	w = v
aJ:
	ex = m.G28
	if bo == ex {
		goto aK
	}
	D = 0
	N = w
	bt = b + 68
	bu = -2147483648
aL:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	O = Fn9476(m, N, bt, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	if D == bv {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto R
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if O == bA {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto T
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aM = ey
aM:
	x = *(*int32)(unsafe.Add(a, uint32(aM)))
	if x == 0 {
		goto aN
	}
	ez = m.G5
	if x != ez {
		goto aO
	}
aN:
	bF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bF != 0 {
		aM = bF
		goto aM
	}
	aN = 0
	ad = aN
	h = aN
	i = aN
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aQ:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	p = m.Env.PyObject_VectorcallMethod(m, eC, b+64, int32(-2147483647), Q)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if p != 0 {
		goto aR
	}
	d = 915
	e = Q
a:
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am == 0 {
		H = d
		r = e
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		H = d
		r = e
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dc
	if dc != 0 {
		H = d
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	H = d
	r = e
d:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an == dd {
		goto o
	}
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto o
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dg
	if r == dg {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dh {
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	if di != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao == 0 {
		goto q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dj {
		goto q
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk
	if dk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
q:
	dl = m.G1
	Fn9467(m, dl+37582, H, dl+2593)
	a = m.M
	Fn9468(m, P, b+108, b+104, b+100)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if K == 0 {
		B = s
		goto r
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fz)+64))
	if dm != 0 {
		goto aS
	}
	fA = m.Env.PyObject_Call(m, f, K, int32(0))
	a = m.M
	n = fA
V:
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	if n == 0 {
		B = s
		goto r
	}
	fH = m.G11
	if n == fH {
		goto Y
	}
	fI = m.G12
	if n == fI {
		goto Y
	}
	fJ = m.G5
	if n != fJ {
		goto aT
	}
Y:
	fK = m.G11
	aY = base.B2i32(n == fK)
aU:
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if aY < 0 {
		B = s
		goto r
	}
	if aY != 0 {
		goto aV
	}
	fM = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9508(m, fM, I, s, J)
	a = m.M
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	B = ap
r:
	du = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aq = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ad
	if aq == 0 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if h == 0 {
		o = B
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		o = B
		goto b
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA == 0 {
		dR = h
		dS = B
		goto aa
	}
	o = B
b:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as == 0 {
		goto u
	}
	dT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dT {
		goto u
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dU
	if dU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
u:
	if o == 0 {
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dV {
		goto v
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dW
	if dW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if at == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dX {
		goto w
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dY
	if dY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	dZ = m.G1
	Fn9467(m, dZ+37582, 914, dZ+2593)
	a = m.M
	t = 0
e:
	au = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if au == 0 {
		goto x
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto x
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av == 0 {
		goto y
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto y
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw == 0 {
		V = t
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		V = t
		goto i
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		V = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	V = t
	goto i
L:
	switch l2 + -2 {
	case 0:
		aH = aB
		goto ab
	case 1:
		goto aW
	default:
		goto ax
	}
M:
	ef = m.G1
	eg = Fn9620(m, l3, l1+l2<<2, b+64, b+88, l2, aC, ef+37643)
	a = m.M
	if eg < 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a3 != 0 {
		X = a3
		goto aX
	}
	eh = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[138])))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a4 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = W
aX:
	if 1 < uint32(l2) {
		C = X
		goto c
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if ei == 0 {
		d6 = l2
		goto P
	}
	aG = l2 + 1
	if aG == 2 {
		C = X
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b+88+aG<<2)))
	if ej == 0 {
		d6 = aG
		goto P
	}
	C = X
	goto c
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < a2 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = a2 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	goto M
O:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a1 + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	goto N
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a0 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	goto O
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a6 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a6 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a7 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a7 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	if aH != 0 {
		C = aH
		goto c
	}
	ek = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[138])))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a8 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	C = Z
	goto c
aW:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	aH = Y
	goto ab
ay:
	a9 = L + 5029
	goto az
aA:
	ba = 2
	goto aB
aC:
	es = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	j = es
	goto aD
aa:
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	o = dS
	goto b
ac:
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	d = c9
	e = da
	goto a
ad:
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		d = ak
		e = al
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		d = ak
		e = al
		goto a
	}
	c8 = aj
	c9 = ak
	da = al
	goto ac
z:
	aj = aW
	ak = aX
	al = 0
	goto ad
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	if bR == 0 {
		goto a6
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	eN = m.G38
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	R = Fn9476(m, eO, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	bU = 916
	if R == ae {
		d = bU
		e = ae
		goto a
	}
	af = 0
	Fn9517(m, R, af, af, af)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		d = bU
		e = af
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	bX = 916
	bY = 0
	if bW != 0 {
		d = bX
		e = bY
		goto a
	}
	c8 = R
	c9 = bX
	da = bY
	goto ac
f:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		o = aK
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	bQ = 0
	if bP != 0 {
		o = bQ
		goto b
	}
	dR = j
	dS = bQ
	goto aa
aE:
	eJ = m.G4
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	m.Env.PyErr_SetObject(m, eK, bf)
	a = m.M
	goto f
aF:
	bi = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, u, j, be)
	a = m.M
	if bi == 0 {
		goto f
	}
	f = bi
	goto Q
n:
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto f
aG:
	eH = m.G4
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	m.Env.PyErr_SetObject(m, eI, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto n
aH:
	ab = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, v, j, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	if ab == 0 {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bo = ew
	w = ab
	goto aJ
aK:
	ac = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
a7:
	bq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bq {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bq + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto ag
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	D = aL
	N = ac
	bt = b + 64
	bu = 1
	goto aL
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bG {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bG + 1
a9:
	aO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bH {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bH + 1
ba:
	eA = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	ad = x
	h = eA
	i = aO
	goto aP
aR:
	eD = m.G11
	if p == eD {
		goto ah
	}
	eE = m.G12
	if p == eE {
		goto ah
	}
	eF = m.G5
	if p != eF {
		goto bb
	}
ah:
	eG = m.G11
	bR = base.B2i32(p == eG)
	goto ae
bb:
	bL = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bL {
		bR = bL
		goto ae
	}
	aW = p
	aX = 915
	goto z
a6:
	bZ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[127])))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[128])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eP, aP, eQ)
	a = m.M
	if S == 0 {
		goto bc
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		q = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b0 + 1
	q = S
ai:
	eU = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[140])))
	eV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if b4 == 0 {
		goto bd
	}
	eW = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, q, b3)
	a = m.M
	y = eW
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	if y != 0 {
		goto bf
	}
	aW = q
	aX = 919
	goto z
bc:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto aj
	}
	eR = m.G15
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_GivenExceptionMatches(m, b1, eS)
	a = m.M
	if eT != 0 {
		goto bg
	}
	d = 919
	e = Q
	goto a
aj:
	b2 = Fn9486(m, aP)
	a = m.M
	if b2 != 0 {
		q = b2
		goto ai
	}
	d = 919
	e = Q
	goto a
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bd:
	eX = m.Env.PyObject_GetAttr(m, q, b3)
	a = m.M
	y = eX
	goto be
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto ak
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	b7 = 0
	b8 = Fn9641(m, C, y)
	a = m.M
	if !(b7 <= b8) {
		d = 919
		e = b7
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto al
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	eY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[141])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if b8 == cb {
		goto bh
	}
	if ah == 0 {
		goto bi
	}
	e0 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = e0
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	if g != 0 {
		goto bk
	}
	d = 920
	e = 0
	goto a
g:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	fc = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[141])))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fd)+72))
	if cD == cB {
		goto bl
	}
	fe = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	k = fe
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	aS = 923
	if k != 0 {
		goto bn
	}
	d = aS
	e = 0
	goto a
am:
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	goto g
bh:
	if ah == 0 {
		goto bo
	}
	e8 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	l = e8
bp:
	cs = 922
	if l != 0 {
		goto bq
	}
	H = cs
	r = 0
	goto d
bi:
	e1 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = e1
	goto bj
bk:
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cc {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cc + 1
br:
	e2 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[142])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if ce == 0 {
		goto bs
	}
	e4 = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, c, cd)
	a = m.M
	z = e4
bt:
	cf = 920
	if z == 0 {
		aW = g
		aX = cf
		goto z
	}
	cg = 0
	E = Fn9667(m, z, bb, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	if E == cg {
		aj = g
		ak = cf
		al = z
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto an
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	T = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto ao
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto ap
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		goto aq
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if T != 0 {
		goto bu
	}
	d = 920
	e = cn
	goto a
bs:
	e5 = m.Env.PyObject_GetAttr(m, c, cd)
	a = m.M
	z = e5
	goto bt
bu:
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr == 0 {
		cA = T
		goto am
	}
	goto g
bo:
	e9 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	l = e9
	goto bp
bq:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ct + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	U = m.Env.PyObject_VectorcallMethod(m, fb, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
A:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	if U == aR {
		H = cs
		r = aR
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cz
	if cz != 0 {
		goto g
	}
	cA = U
	goto am
bw:
	aQ = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cw = aQ
by:
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto A
bx:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv
	goto by
bl:
	ff = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	k = ff
	goto bm
bn:
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cE {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cE + 1
bz:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cF
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	A = m.Env.PyObject_VectorcallMethod(m, fh, b+64, int32(-2147483647), cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if cG < 1073741824 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	if A == aU {
		d = aS
		e = aU
		goto a
	}
	fi = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[142])))
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fj)+76))
	if cL == 0 {
		goto bB
	}
	fk = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, A)
	a = m.M
	cM = fk
bC:
	aV = 0
	if cM < aV {
		d = aS
		e = aV
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto ar
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ar:
	fm = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[142])))
	fn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cQ == 0 {
		goto bD
	}
	fo = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	F = fo
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	if F != 0 {
		goto bF
	}
	d = 924
	e = aV
	goto a
bA:
	aT = cG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT == 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cI = aT
bH:
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto B
bG:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto B
	}
	cI = cH
	goto bH
bB:
	fl = m.Env.PyObject_SetAttr(m, c, cK, A)
	a = m.M
	cM = fl
	goto bC
bD:
	fp = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	F = fp
	goto bE
bF:
	cR = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ad
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	if ai == cS {
		goto C
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cT {
		goto C
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if i == 0 {
		goto D
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cV {
		goto D
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if h == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cX {
		goto E
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cY
	if cY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	fq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[145])))
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fr)+64))
	if c0 != 0 {
		goto bI
	}
	fs = m.Env.PyObject_Call(m, f, cZ, int32(0))
	a = m.M
	G = fs
as:
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto at
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
at:
	if G != 0 {
		goto bJ
	}
	o = 0
	goto b
bI:
	ft = m.G1
	fu = m.Env.Py_EnterRecursiveCall(m, ft+9520)
	a = m.M
	if fu != 0 {
		goto au
	}
	c1 = m.T0[c0].(func(*base.Module, int32, int32, int32) int32)(m, f, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c1 != 0 {
		G = c1
		goto as
	}
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv != 0 {
		goto au
	}
	fw = m.G1
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+36487)
	a = m.M
au:
	G = 0
	goto as
bJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c4 {
		t = F
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c5
	if c5 != 0 {
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = F
	goto e
aV:
	if I == 0 {
		goto F
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dB {
		goto F
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	if s == 0 {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	if J == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dF {
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	if dG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dH = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = ad
	if ar == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	dO = m.G5
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < dP {
		t = dO
		goto e
	}
	dQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP + 1
	t = dQ
	goto e
aS:
	fB = m.G1
	fC = m.Env.Py_EnterRecursiveCall(m, fB+9520)
	a = m.M
	if fC != 0 {
		goto av
	}
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, f, K, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dn != 0 {
		n = dn
		goto V
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD != 0 {
		goto av
	}
	fE = m.G1
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	m.Env.PyErr_SetString(m, fG, fE+36487)
	a = m.M
av:
	n = 0
	goto V
aT:
	fL = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	aY = fL
	goto aU
}
func Fn9765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e1, c, bN, e2, a0, bO, bg, bP, bh, bQ, e3, e4, bi, bR, bj, bS int32
	var a1, e5, e6, e7, e8, e9, bT, bk, bl, bU, fa, bV, bW, bm, ag, ah int32
	var fb, fc, fd, fe, bX, b, d, bY, ff, bn, fg, fh, bZ, fi, b0, fj int32
	var b1, fk, fl, t, fm, b2, fn, b3, fo, fp, I, aK, b4, b5, bo, fq int32
	var b6, b7, aL, fr, i, b8, b9, ca, cb, cc, cd, ce, cf, cg, fs, ch int32
	var ft, fu, ci, cj, ck, cl, cm, fv, cn, fw, fx, co, cp, u, fy, cq int32
	var fz, cr, fA, fB, k, fC, fD, fE, fF, cs, ct, cu, cv, cw, cx, fG int32
	var cy, fH, cz, fI, fJ, ai, cA, fK, fL, j, cB, cC, cD, cE, cF, cG int32
	var fM, fN, fO, fP, cH, cI, cJ, a2, cK, cL, J, aM, cM, cN, fQ, cO int32
	var fR, cP, fS, fT, N, cQ, e, cR, cS, cT, fU, cU, fV, cV, fW, fX int32
	var O, cW, cX, cY, aj, bp, cZ, c0, c1, fY, a3, fZ, a4, f0, f1, l int32
	var f2, c2, f3, c3, f4, f5, w, bq, c4, br, bs, f6, c5, f7, aN, f8 int32
	var P, c6, c7, c8, c9, da, db, f9, dc, ga, dd, gb, gc, de, df, dg int32
	var dh, gd, ge, Q, di, dj, dk, ak, dl, g, dm, dn, do, dp, dq, dr int32
	var ds, dt, gf, du, gg, dv, gh, gi, x, gj, dw, gk, dx, gl, gm, R int32
	var dy, dz, bt, gn, bu, dA, dB, aO, gp, h, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, gq, dL, gr, gs, dM, dN, dO, dP, dQ, gt, dR, gu, gv int32
	var dS, dT, dU, gw, gx, dV, y, gy, dW, gz, dX, gA, gB, n, gC, gD int32
	var gE, gF, dY, dZ, d0, d1, d2, d3, gG, gH, f, d4, d5, d6, d7, d8 int32
	var d9, al, ea, eb, ec, ed, gI, ee, gJ, ef, gK, gL, eg, gM, eh, gN int32
	var ei, gO, gP, ej, am, an, a5, ek, el, em, en, gQ, gR, gS, gT, eo int32
	var ep, a6, eq, er, es, o, K, et, eu, gU, gV, gW, gX, gY, ao, bv int32
	var bw, bx, by, bz, bA, ev, bB, bC, bD, bE, ew, ex, S, T, U, V int32
	var W, ey, bF, bG, bH, bI, bJ, bK, bL, gZ, g0, g1, g2, g3, ez, X int32
	var L, Y, Z, aa, ab, ac, ad, eA, eB, ap, aq, ar, as, at, au, av int32
	var eC, eD, aw, ax, ay, az, aA, aB, aP, aQ, aR, aS, aT, aU, eE, eF int32
	var p, q, r, v, s, eG, eH, eI, eJ, bM, g4, aV, aC, aD, aE, aF int32
	var aW, eK, z, A, B, C, D, eL, eM, E, F, G, eN, aG, aH, aI int32
	var aJ, a7, a8, a9, ba, eO, eP, ae, H, af, eQ, eR, bb, eS, eT, bc int32
	var eU, eV, aX, bd, g5, g6, g7, be, eW, eX, bf, eY, eZ, e0, aY, aZ int32
	var g8 int64
	_, _, _, _ = e7, gY, g3, g7
	e1 = m.G0
	c = e1 - 128
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = 0
	bN = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = e2
	g8 = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = g8
	if l3 == 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto j
	}
	if a0 == 0 {
		goto B
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto C
	case 2:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1 + 82569
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a1 + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a1 + 18628
	e5 = m.G13
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, a1+88888, c+32)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bf == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eY {
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eZ
	if eZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	e0 = m.G1
	Fn9467(m, e0+82550, 1134, e0+2593)
	a = m.M
	aY = 0
	aZ = c
l:
	m.G0 = aZ + 128
	return aY
j:
	be = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if be == 0 {
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eW {
		goto k
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eX
	if eX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bd + 82569
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bd + 2681
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bd + 18628
	g5 = m.G13
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bd+88888, c+64)
	a = m.M
	goto j
ar:
	aX = ag + 2
	goto h
as:
	aX = ag + 3
	goto h
m:
	b = *(*int32)(unsafe.Add(a, uint32(c)+112))
	d = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bY + 1
at:
	ff = m.G5
	if d == ff {
		goto D
	}
	bn = 0
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[138])))
	bZ = Fn9673(m, d, fh)
	a = m.M
	if bn <= bZ {
		goto au
	}
	E = 1137
	F = bn
	G = d
b:
	eN = m.G1
	Fn9467(m, eN+82550, E, eN+2593)
	a = m.M
	aG = 0
	aH = c
	aI = F
	aJ = G
n:
	if aI == 0 {
		ae = aG
		H = aH
		af = aJ
		goto s
	}
	a7 = aG
	a8 = aH
	a9 = aI
	ba = aJ
av:
	eO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eO {
		ae = a7
		H = a8
		af = ba
		goto s
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eP
	if eP != 0 {
		ae = a7
		H = a8
		af = ba
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	ae = a7
	H = a8
	af = ba
s:
	if af == 0 {
		goto t
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto t
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+112))
	if bb == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if bc == 0 {
		aY = ae
		aZ = H
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		aY = ae
		aZ = H
		goto l
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		aY = ae
		aZ = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aY = ae
	aZ = H
	goto l
E:
	bT = (2 - l2) & 3
	if bT == 0 {
		bm = l2
		goto aw
	}
	bk = l2
	bl = c + 112 + l2<<2
	bU = bT
ax:
	fa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fa == 0 {
		aX = bk
		goto h
	}
	bV = bk + 1
	bW = bU + -1
	if bW != 0 {
		bk = bV
		bl = bl + 4
		bU = bW
		goto ax
	}
	bm = bV
aw:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bm
	ah = c + 112 + bm<<2
ay:
	fb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fb == 0 {
		aX = ag
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if fc != 0 {
		goto az
	}
	aX = ag + 1
	goto h
ao:
	e8 = m.G1
	e9 = Fn9620(m, l3, bO, c+96, c+112, l2, a0, e8+82569)
	a = m.M
	if e9 < 0 {
		goto j
	}
	goto E
B:
	if l2 != 2 {
		goto aq
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bS {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bS + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bj
	goto m
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bQ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bQ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bh
	e3 = m.G1
	e4 = Fn9620(m, l3, bO, c+96, c+112, l2, a0, e3+82569)
	a = m.M
	if e4 < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto E
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bP {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bP + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bg
	goto C
az:
	fd = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if fd == 0 {
		goto ar
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if fe == 0 {
		goto as
	}
	bX = ag + 4
	if bX != 2 {
		ag = bX
		ah = ah + 16
		goto ay
	}
	goto m
d:
	if B == 0 {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		aG = z
		aH = A
		aI = C
		aJ = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aG = z
	aH = A
	aI = C
	aJ = D
	goto n
aE:
	z = 0
	A = c
	B = p
	C = q
	D = r
	goto d
o:
	if 1073741823 < aV {
		z = aC
		A = c
		B = aD
		C = aE
		D = aF
		goto d
	}
	eK = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eK
	if eK != 0 {
		z = aC
		A = c
		B = aD
		C = aE
		D = aF
		goto d
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	z = aC
	A = c
	B = aD
	C = aE
	D = aF
	goto d
F:
	g4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	aV = g4
	aC = 0
	aD = eH
	aE = eI
	aF = eJ
	aW = bM
	goto o
a:
	eG = m.G1
	Fn9467(m, eG+82550, v, eG+2593)
	a = m.M
	if s == 0 {
		goto aE
	}
	eH = p
	eI = q
	eJ = r
	bM = s
	goto F
v:
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eE {
		p = aQ
		q = aR
		r = aS
		v = aT
		s = aU
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF
	if eF != 0 {
		p = aQ
		q = aR
		r = aS
		v = aT
		s = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	p = aQ
	q = aR
	r = aS
	v = aT
	s = aU
	goto a
i:
	if aw == 0 {
		p = ax
		q = ay
		r = az
		v = aA
		s = aB
		goto a
	}
	aP = aw
	aQ = ax
	aR = ay
	aS = az
	aT = aA
	aU = aB
	goto v
p:
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		aw = ap
		ax = ar
		ay = as
		az = at
		aA = au
		aB = av
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		aw = ap
		ax = ar
		ay = as
		az = at
		aA = au
		aB = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aw = ap
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
	goto i
e:
	eA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eA {
		goto G
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	if eB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if Y == 0 {
		aw = X
		ax = Z
		ay = aa
		az = ab
		aA = ac
		aB = ad
		goto i
	}
	ap = X
	aq = Y
	ar = Z
	as = aa
	at = ab
	au = ac
	av = ad
	goto p
w:
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	g0 = m.G1
	g1 = m.G13
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+52105, c)
	a = m.M
	ez = 0
	X = bG
	L = bH
	Y = bI
	Z = ez
	aa = bK
	ab = d
	ac = bL
	ad = ez
	goto e
H:
	bG = b4
	bH = t
	bI = I
	bJ = b5
	bK = 0
	bL = 1138
	goto w
I:
	bF = 0
	X = bF
	L = t
	Y = I
	Z = b6
	aa = bF
	ab = d
	ac = 1138
	ad = bF
	goto e
c:
	ey = m.G1
	Fn9467(m, ey+82550, S, ey+2593)
	a = m.M
	eH = T
	eI = U
	eJ = V
	bM = W
	goto F
J:
	S = ew
	T = 0
	U = ex
	V = d
	W = i
	goto c
aF:
	fQ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[148])))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cP == 0 {
		goto aG
	}
	fS = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	N = fS
aH:
	if N != 0 {
		goto aI
	}
	E = 1148
	F = bn
	G = d
	goto b
D:
	fi = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[149])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if b1 == 0 {
		goto aJ
	}
	fk = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, b, b0)
	a = m.M
	t = fk
aK:
	if t != 0 {
		goto aL
	}
	E = 1138
	F = 0
	G = d
	goto b
au:
	if bZ == 0 {
		goto aF
	}
	goto D
aJ:
	fl = m.Env.PyObject_GetAttr(m, b, b0)
	a = m.M
	t = fl
	goto aK
aL:
	fm = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[148])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if b3 == 0 {
		goto aM
	}
	fo = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, b, b2)
	a = m.M
	I = fo
aN:
	if I != 0 {
		goto aO
	}
	aK = 0
	X = aK
	L = t
	Y = aK
	Z = aK
	aa = aK
	ab = d
	ac = 1138
	ad = aK
	goto e
aM:
	fp = m.Env.PyObject_GetAttr(m, b, b2)
	a = m.M
	I = fp
	goto aN
aO:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(b5)+56))
	if bo == b4 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if fq == 0 {
		goto H
	}
	b6 = 0
	b7 = m.G5
	aL = m.Env.PySlice_New(m, I, b7, b7)
	a = m.M
	if aL == b6 {
		goto I
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	i = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, t, aL)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b8 {
		goto K
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = b9
	if b9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	if i == 0 {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto L
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[150])))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[149])))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if ch == 0 {
		goto aP
	}
	ft = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, b, cg, cf)
	a = m.M
	ci = ft
aQ:
	cj = 0
	if cj <= ci {
		goto aR
	}
	ew = 1139
	ex = cj
	goto J
aP:
	fu = m.Env.PyObject_SetAttr(m, b, cg, cf)
	a = m.M
	ci = fu
	goto aQ
aR:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[138])))
	cm = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[148])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cn == 0 {
		goto aS
	}
	fw = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, b, cm, cl)
	a = m.M
	co = fw
aT:
	cp = 0
	if cp <= co {
		goto aU
	}
	ew = 1140
	ex = cp
	goto J
aS:
	fx = m.Env.PyObject_SetAttr(m, b, cm, cl)
	a = m.M
	co = fx
	goto aT
aU:
	u = 0
aV:
	fy = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[151])))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cr == 0 {
		goto aW
	}
	fA = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, b, cq)
	a = m.M
	k = fA
aX:
	if k != 0 {
		goto aY
	}
	p = u
	q = 0
	r = d
	v = 1141
	s = i
	goto a
q:
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if cM <= 1073741823 {
		goto aZ
	}
	z = J
	A = c
	B = aM
	C = 0
	D = d
	goto d
a0:
	a2 = Fn9667(m, i, j, 1)
	a = m.M
	if a2 != 0 {
		goto a1
	}
	S = 1144
	T = j
	U = 0
	V = d
	W = i
	goto c
aW:
	fB = m.Env.PyObject_GetAttr(m, b, cq)
	a = m.M
	k = fB
	goto aX
aY:
	fC = m.G11
	if k == fC {
		goto N
	}
	fD = m.G12
	if k == fD {
		goto N
	}
	fE = m.G5
	if k != fE {
		goto a2
	}
N:
	fF = m.G11
	cu = base.B2i32(k == fF)
a3:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	if cu == 0 {
		goto a4
	}
	J = i
	aM = u
	goto q
a2:
	cs = 0
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cs <= ct {
		cu = ct
		goto a3
	}
	aw = k
	ax = u
	ay = cs
	az = d
	aA = 1141
	aB = i
	goto i
a4:
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cx {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cx + 1
a5:
	fG = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[152])))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cz == 0 {
		goto a6
	}
	fI = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, b, cy)
	a = m.M
	ai = fI
a7:
	if ai != 0 {
		goto a8
	}
	cA = 0
	ap = cA
	aq = b
	ar = u
	as = cA
	at = d
	au = 1142
	av = i
	goto p
a6:
	fJ = m.Env.PyObject_GetAttr(m, b, cy)
	a = m.M
	ai = fJ
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ai
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	j = m.Env.PyObject_VectorcallMethod(m, fL, c+96, int32(-2147483646), int32(0))
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	if cC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cD {
		goto Q
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cE
	if cE != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	if j == 0 {
		p = u
		q = 0
		r = d
		v = 1142
		s = i
		goto a
	}
	if u == 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cF {
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cG
	if cG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	fM = m.G11
	if j == fM {
		goto R
	}
	fN = m.G12
	if j == fN {
		goto R
	}
	fO = m.G5
	if j != fO {
		goto a9
	}
R:
	fP = m.G11
	cJ = base.B2i32(j == fP)
ba:
	if cJ == 0 {
		u = j
		goto aV
	}
	goto a0
a9:
	cH = 0
	cI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if cH <= cI {
		cJ = cI
		goto ba
	}
	p = j
	q = cH
	r = d
	v = 1143
	s = i
	goto a
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cK {
		J = a2
		aM = j
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cL
	if cL != 0 {
		J = a2
		aM = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	J = a2
	aM = j
	goto q
aZ:
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	aV = cN
	aC = J
	aD = aM
	aE = 0
	aF = d
	aW = J
	goto o
aG:
	fT = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	N = fT
	goto aH
aI:
	cQ = 0
	e = Fn9667(m, d, N, cQ)
	a = m.M
	if e == 0 {
		cR = 0
		aP = N
		aQ = cR
		aR = cR
		aS = d
		aT = 1148
		aU = cQ
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		goto S
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	fU = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[149])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if cV == 0 {
		goto bb
	}
	fW = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, b, cU)
	a = m.M
	O = fW
bc:
	if O != 0 {
		goto bd
	}
	E = 1149
	F = e
	G = d
	goto b
bb:
	fX = m.Env.PyObject_GetAttr(m, b, cU)
	a = m.M
	O = fX
	goto bc
bd:
	cW = m.Env.PyObject_Size(m, O)
	a = m.M
	if cW != -1 {
		goto be
	}
	bB = O
	bC = 1149
	bD = 0
T:
	bE = 0
	X = bE
	L = bB
	Y = bE
	Z = bE
	aa = e
	ab = d
	ac = bC
	ad = bD
	goto e
be:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	aj = m.Env.PyLong_FromSsize_t(m, cW)
	a = m.M
	if aj == 0 {
		E = 1149
		F = e
		G = d
		goto b
	}
	bp = 0
	cZ = Fn9673(m, e, aj)
	a = m.M
	if !(bp <= cZ) {
		bB = aj
		bC = 1149
		bD = bp
		goto T
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	fY = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[149])))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cZ == 0 {
		goto bf
	}
	if a4 == 0 {
		goto bg
	}
	f0 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	l = f0
bh:
	if l != 0 {
		goto bi
	}
	E = 1150
	F = e
	G = d
	goto b
W:
	ev = 0
	X = w
	L = l
	Y = ev
	Z = c5
	aa = e
	ab = d
	ac = 1150
	ad = ev
	goto e
bf:
	if a4 == 0 {
		goto bj
	}
	gd = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, b, a3)
	a = m.M
	Q = gd
bk:
	if Q != 0 {
		goto bl
	}
	E = 1154
	F = e
	G = d
	goto b
bg:
	f1 = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	l = f1
	goto bh
bi:
	f2 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[148])))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if c3 == 0 {
		goto bm
	}
	f4 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, b, c2)
	a = m.M
	w = f4
bn:
	if w != 0 {
		goto bo
	}
	bB = l
	bC = 1150
	bD = bp
	goto T
bm:
	f5 = m.Env.PyObject_GetAttr(m, b, c2)
	a = m.M
	w = f5
	goto bn
bo:
	bq = 0
	c4 = 1150
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+56))
	if bs == bq {
		bG = w
		bH = l
		bI = bq
		bJ = br
		bK = e
		bL = c4
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if f6 == 0 {
		bG = w
		bH = l
		bI = bq
		bJ = br
		bK = e
		bL = c4
		goto w
	}
	c5 = 0
	f7 = m.G5
	aN = m.Env.PySlice_New(m, w, e, f7)
	a = m.M
	if aN == c5 {
		goto W
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	P = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, l, aN)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c6 {
		goto X
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = c7
	if c7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	if P == 0 {
		goto W
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c8 {
		goto Y
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c9
	if c9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto Z
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Z:
	f9 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[148])))
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ga)+76))
	if dd == 0 {
		goto bp
	}
	gb = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, b, dc, e)
	a = m.M
	de = gb
bq:
	df = 0
	if df <= de {
		goto br
	}
	S = 1151
	T = df
	U = e
	V = d
	W = P
	goto c
bp:
	gc = m.Env.PyObject_SetAttr(m, b, dc, e)
	a = m.M
	de = gc
	goto bq
br:
	dg = *(*int32)(unsafe.Add(a, uint32(P)))
	if !(dg <= 1073741823) {
		a7 = P
		a8 = c
		a9 = e
		ba = d
		goto av
	}
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = dh
	aV = dh
	aC = P
	aD = 0
	aE = e
	aF = d
	aW = P
	goto o
bj:
	ge = m.Env.PyObject_GetAttr(m, b, a3)
	a = m.M
	Q = ge
	goto bk
bl:
	di = m.Env.PyObject_Size(m, Q)
	a = m.M
	if di != -1 {
		goto bs
	}
	dm = 0
	dn = Q
	do = 1154
bt:
	dp = 0
	ap = dm
	aq = dn
	ar = dp
	as = e
	at = d
	au = do
	av = dp
	goto p
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dq {
		goto aa
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr
	if dr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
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
	gf = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[149])))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dv == 0 {
		goto bv
	}
	gh = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, b, du)
	a = m.M
	x = gh
bw:
	if x != 0 {
		goto bx
	}
	E = 1155
	F = e
	G = g
	goto b
bs:
	dj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dj {
		goto ac
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk
	if dk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	ak = m.Env.PyLong_FromSsize_t(m, di)
	a = m.M
	if ak == 0 {
		E = 1154
		F = e
		G = d
		goto b
	}
	dl = 0
	g = Fn9761(m, e, ak, dl)
	a = m.M
	if g != 0 {
		goto bu
	}
	dm = dl
	dn = ak
	do = 1154
	goto bt
bv:
	gi = m.Env.PyObject_GetAttr(m, b, du)
	a = m.M
	x = gi
	goto bw
bx:
	gj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[148])))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if dx == 0 {
		goto by
	}
	gl = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, b, dw)
	a = m.M
	R = gl
bz:
	if R != 0 {
		goto bA
	}
	dy = 0
	aP = x
	aQ = dy
	aR = e
	aS = g
	aT = 1155
	aU = dy
	goto v
by:
	gm = m.Env.PyObject_GetAttr(m, b, dw)
	a = m.M
	R = gm
	goto bz
bA:
	dz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(dz)+56))
	if bt == 0 {
		goto ad
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if gn == 0 {
		goto ad
	}
	bu = 0
	dA = 1155
	dB = m.G5
	aO = m.Env.PySlice_New(m, R, dB, dB)
	a = m.M
	if aO == bu {
		bz = bu
		bA = dA
		goto y
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	h = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, x, aO)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dC {
		goto ae
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dD
	if dD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ae:
	if h == 0 {
		bz = bu
		bA = dA
		goto y
	}
	dE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dE {
		goto af
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dF
	if dF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		goto ag
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[150])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[149])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if dL == 0 {
		goto bB
	}
	gr = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, b, dK, dJ)
	a = m.M
	dM = gr
bC:
	dN = 0
	if dN <= dM {
		goto bD
	}
	S = 1156
	T = dN
	U = e
	V = g
	W = h
	goto c
y:
	ap = x
	aq = R
	ar = bz
	as = e
	at = g
	au = bA
	av = 0
	goto p
z:
	X = bv
	L = bw
	Y = 0
	Z = bx
	aa = e
	ab = g
	ac = by
	ad = h
	goto e
f:
	p = f
	q = e
	r = g
	v = ao
	s = h
	goto a
ad:
	gU = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gU
	gV = m.G1
	gW = m.G13
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, gV+52105, c+16)
	a = m.M
	bz = 0
	bA = 1155
	goto y
bB:
	gs = m.Env.PyObject_SetAttr(m, b, dK, dJ)
	a = m.M
	dM = gs
	goto bC
bD:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[138])))
	dQ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[148])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if dR == 0 {
		goto bE
	}
	gu = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, b, dQ, dP)
	a = m.M
	dS = gu
bF:
	dT = 0
	if dT <= dS {
		goto bG
	}
	S = 1157
	T = dT
	U = e
	V = g
	W = h
	goto c
bE:
	gv = m.Env.PyObject_SetAttr(m, b, dQ, dP)
	a = m.M
	dS = gv
	goto bF
bG:
	dU = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[138])))
	dV = Fn9666(m, g, gx)
	a = m.M
	if !(dU <= dV) {
		S = 1158
		T = dU
		U = e
		V = g
		W = h
		goto c
	}
	if dV != 0 {
		goto bH
	}
	o = h
	K = 0
g:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if et <= 1073741823 {
		goto bI
	}
	z = o
	A = c
	B = K
	C = e
	D = g
	goto d
bH:
	y = 0
bJ:
	gy = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[151])))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dX == 0 {
		goto bK
	}
	gA = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, b, dW)
	a = m.M
	n = gA
bL:
	if n != 0 {
		goto bM
	}
	p = y
	q = e
	r = g
	v = 1159
	s = h
	goto a
ah:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = es
	K = f
	goto g
bN:
	a6 = Fn9667(m, h, f, 1)
	a = m.M
	if a6 != 0 {
		goto bO
	}
	S = 1167
	T = f
	U = e
	V = g
	W = h
	goto c
bK:
	gB = m.Env.PyObject_GetAttr(m, b, dW)
	a = m.M
	n = gB
	goto bL
bM:
	gC = m.G11
	if n == gC {
		goto ai
	}
	gD = m.G12
	if n == gD {
		goto ai
	}
	gE = m.G5
	if n != gE {
		goto bP
	}
ai:
	gF = m.G11
	d0 = base.B2i32(n == gF)
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto aj
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	if d0 == 0 {
		goto bR
	}
	o = h
	K = y
	goto g
bP:
	dY = 0
	dZ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dY <= dZ {
		d0 = dZ
		goto bQ
	}
	bv = dY
	bw = n
	bx = y
	by = 1159
	goto z
bR:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = g
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = b
	f = m.Env.PyObject_VectorcallMethod(m, gH, c+96, int32(-2147483646), int32(0))
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d4 {
		goto ak
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	if d5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ak:
	if f == 0 {
		p = y
		q = e
		r = g
		v = 1160
		s = h
		goto a
	}
	if y == 0 {
		goto A
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d6 {
		goto A
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d7
	if d7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	d8 = 1161
	d9 = m.Env.PyObject_Size(m, f)
	a = m.M
	if d9 == -1 {
		ao = d8
		goto f
	}
	al = m.Env.PyLong_FromSsize_t(m, d9)
	a = m.M
	if al == 0 {
		ao = d8
		goto f
	}
	ea = 0
	eb = Fn9673(m, g, al)
	a = m.M
	if !(ea <= eb) {
		bv = ea
		bw = al
		bx = f
		by = 1161
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ec {
		goto al
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ed
	if ed != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	if eb == 0 {
		goto bT
	}
	gI = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[149])))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gJ)+76))
	if ef == 0 {
		goto bU
	}
	gK = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, b, ee, f)
	a = m.M
	eg = gK
bV:
	if 0 <= eg {
		goto bW
	}
	ao = 1162
	goto f
bT:
	gQ = m.G11
	if f == gQ {
		goto am
	}
	gR = m.G12
	if f == gR {
		goto am
	}
	gS = m.G5
	if f != gS {
		goto bX
	}
am:
	gT = m.G11
	ep = base.B2i32(f == gT)
bY:
	if ep == 0 {
		y = f
		goto bJ
	}
	goto bN
bU:
	gL = m.Env.PyObject_SetAttr(m, b, ee, f)
	a = m.M
	eg = gL
	goto bV
bW:
	gM = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[148])))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(gN)+76))
	if ei == 0 {
		goto bZ
	}
	gO = m.T0[ei].(func(*base.Module, int32, int32, int32) int32)(m, b, eh, g)
	a = m.M
	ej = gO
b0:
	if 0 <= ej {
		goto b1
	}
	ao = 1163
	goto f
bZ:
	gP = m.Env.PyObject_SetAttr(m, b, eh, g)
	a = m.M
	ej = gP
	goto b0
b1:
	am = 0
	an = Fn9629(m, f, am, am, am, c+124, am, am, am)
	a = m.M
	if an == 0 {
		ao = 1164
		goto f
	}
	a5 = Fn9667(m, h, an, 1)
	a = m.M
	if a5 == 0 {
		bv = 0
		bw = an
		bx = f
		by = 1164
		goto z
	}
	ek = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ek {
		goto an
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = el
	if el != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
an:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		o = a5
		K = f
		goto g
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	if en == 0 {
		es = a5
		goto ah
	}
	o = a5
	K = f
	goto g
bX:
	eo = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eo {
		ep = eo
		goto bY
	}
	ao = 1166
	goto f
bO:
	eq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eq {
		o = a6
		K = f
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = er
	if er != 0 {
		o = a6
		K = f
		goto g
	}
	es = a6
	goto ah
bI:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	aV = eu
	aC = o
	aD = K
	aE = e
	aF = g
	aW = o
	goto o
}
